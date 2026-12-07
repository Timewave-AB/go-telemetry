package telemetry

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"runtime/debug"
	"slices"
	"time"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	logsapi "go.opentelemetry.io/otel/log"
	logsnoop "go.opentelemetry.io/otel/log/noop"
	metricapi "go.opentelemetry.io/otel/metric"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	traceapi "go.opentelemetry.io/otel/trace"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

// Init builds a Telemetry bundle. Init never waits for the collector. An error
// means invalid Options, a ctx cancelled or past its deadline when Init is
// called (one that ends while Init runs can fail it too), or a failure in the
// SDK's own setup, such as its experimental self-observability
// (OTEL_GO_X_OBSERVABILITY=true): treat it as a startup error and stop.
//
// Errors after startup go to Options.OnError where it is set, as the README's
// "OnError" section says. Init sets an OTel global only when OnError is set.
// With OTEL_GO_X_OBSERVABILITY=true the SDK also reads the global meter
// provider.
//
// Call (*Telemetry).Shutdown to flush exporters; it is idempotent and
// respects the caller's ctx for its timeout budget.
func Init(ctx context.Context, opts Options) (*Telemetry, error) {
	return initWith(ctx, opts, os.Stdout, hostAndProcess()...)
}

// initWith is Init with stdout and the resource detectors as arguments, so a
// test can read the default output and pass a detector that fails.
//
// The order of its steps:
//
//  1. The ctx check, so a cancelled ctx fails Init whatever the exporters do
//     with one. Then resolve, before anything is started, so a bad option is
//     found while nothing is running. Resolve also decides once which signals
//     are exported, so the logger provider and the log outputs can't disagree.
//  2. The resource, which every provider needs. A failed detector doesn't stop
//     Init: step 5 warns of it.
//  3. The providers, before the error handler: where one fails to start, Init
//     returns the error, and has not replaced the process's error handler for
//     a bundle that doesn't exist.
//  4. The error handler, then the logger and tracer, which need the providers
//     and the reporter.
//  5. The resource warning, last, since it is logged through the outputs.
func initWith(ctx context.Context, opts Options, stdout io.Writer, detectors ...resource.Option) (*Telemetry, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("telemetry: Init's ctx is already done: %w", err)
	}
	s, err := resolve(opts)
	if err != nil {
		return nil, err
	}
	build, hasBuild := debug.ReadBuildInfo()
	version := serviceVersion(opts.ServiceVersion, build, hasBuild)
	res, resErr := buildResource(ctx, opts.ServiceName, version, detectors...)

	sp, err := startProviders(ctx, s, res)
	if err != nil {
		return nil, err
	}

	var reporter *errorReporter
	if opts.OnError != nil {
		reporter = &errorReporter{onError: opts.OnError}
		otel.SetErrorHandler(otel.ErrorHandlerFunc(opts.OnError))
	}
	local, all := logOutputs(opts, stdout, sp.logger, s.on.logs)
	logger := newLogger(slog.New(&multiHandler{gate: s.gate, handlers: all, reporter: reporter}))
	propagator := propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{})
	tel := &Telemetry{
		Logger: logger,
		Tracer: newTracer(sp.tracer.Tracer(opts.ServiceName), logger, propagator),
		Meter:  sp.meter.Meter(opts.ServiceName),

		loggerProvider: sp.logger,
		meterProvider:  sp.meter,
		propagator:     propagator,
		tracerProvider: sp.tracer,

		started: providers{list: sp.list},
	}

	// OnError may use the bundle, which the caller doesn't hold yet, so this
	// record must not call it: it gets no reporter, and goes to the local
	// outputs only, since a failed OTLP export would reach OnError.
	if resErr != nil {
		unreported := slog.New(&multiHandler{gate: s.gate, handlers: local})
		unreported.WarnContext(ctx, "telemetry: resource attributes missing", "error", resErr)
	}
	return tel, nil
}

// settings is what the providers build from: resolve's reading of Options. Of
// the endpoint, OTLPInsecure, Level and OTLPSignals it holds only the read
// form (collector, gate and on), so no provider reads the raw one.
type settings struct {
	gate levelGate
	on   signals
	// collector is nil when no collector is set. Its scheme decides TLS. A
	// signal that is on has a collector or its exporter override.
	collector *url.URL

	transport            Transport
	traceSampleRatio     float64
	metricExportInterval time.Duration
	logExporter          sdklog.Exporter
	traceExporter        sdktrace.SpanExporter
	metricExporter       sdkmetric.Exporter
}

// resolve rejects invalid options, and derives the settings Init builds from.
func resolve(opts Options) (settings, error) {
	if err := checkNames(opts); err != nil {
		return settings{}, err
	}
	if err := checkNumbers(opts); err != nil {
		return settings{}, err
	}
	collector, err := collectorURL(opts)
	if err != nil {
		return settings{}, err
	}
	level, err := ParseLevel(opts.Level)
	if err != nil {
		return settings{}, err
	}
	return settings{
		gate:                 levelGate(level),
		on:                   signalsOn(opts, collector != nil),
		collector:            collector,
		transport:            opts.Transport,
		traceSampleRatio:     opts.TraceSampleRatio,
		metricExportInterval: opts.MetricExportInterval,
		logExporter:          opts.LogExporter,
		traceExporter:        opts.TraceExporter,
		metricExporter:       opts.MetricExporter,
	}, nil
}

// checkNames rejects a missing service name, an unknown transport, a nil log
// handler and an unknown signal.
func checkNames(opts Options) error {
	if opts.ServiceName == "" {
		return errors.New("telemetry: ServiceName is required")
	}
	if opts.Transport != TransportGRPC && opts.Transport != TransportHTTP {
		return fmt.Errorf("telemetry: unknown Transport value %d", opts.Transport)
	}
	for i, h := range opts.LogHandlers {
		if h == nil {
			return fmt.Errorf("telemetry: LogHandlers[%d] is nil", i)
		}
	}
	for i, s := range opts.OTLPSignals {
		if s < SignalLogs || s > SignalMetrics {
			return fmt.Errorf("telemetry: OTLPSignals[%d] is not one of SignalLogs, SignalTraces or SignalMetrics", i)
		}
	}
	return nil
}

// checkNumbers rejects a sample ratio or an export interval out of range.
func checkNumbers(opts Options) error {
	// Written as a negation so NaN, which fails every comparison, is rejected too.
	if !(opts.TraceSampleRatio >= 0 && opts.TraceSampleRatio <= 1) {
		return fmt.Errorf("telemetry: TraceSampleRatio %v is outside 0 to 1", opts.TraceSampleRatio)
	}
	if opts.MetricExportInterval < 0 {
		return fmt.Errorf("telemetry: MetricExportInterval %v is negative; use zero for the SDK's default", opts.MetricExportInterval)
	}
	return nil
}

// signals says which of the three signals are exported.
type signals struct {
	logs, traces, metrics bool
}

// signalsOn decides which signals are exported. An exporter override turns on
// its own signal without a collector, so a test can enable one signal.
func signalsOn(opts Options, hasCollector bool) signals {
	viaEndpoint := func(s Signal) bool {
		return hasCollector && (len(opts.OTLPSignals) == 0 || slices.Contains(opts.OTLPSignals, s))
	}
	return signals{
		logs:    viaEndpoint(SignalLogs) || opts.LogExporter != nil,
		traces:  viaEndpoint(SignalTraces) || opts.TraceExporter != nil,
		metrics: viaEndpoint(SignalMetrics) || opts.MetricExporter != nil,
	}
}

// startedProviders holds the provider of each signal: an SDK one where the
// signal is on, else a noop one. list holds the SDK ones, in start order.
type startedProviders struct {
	logger logsapi.LoggerProvider
	tracer traceapi.TracerProvider
	meter  metricapi.MeterProvider
	list   []sdkProvider
}

// startProviders starts an SDK provider for each signal that is on. Where one
// fails to start, it shuts down those already started, and returns the start
// error alone, since a failed shutdown of a half-started set doesn't tell the
// caller anything more. The shutdown ignores ctx's cancellation: ctx may have
// been cancelled while Init ran, and a provider shut down with a cancelled ctx
// doesn't stop anything.
func startProviders(ctx context.Context, s settings, res *resource.Resource) (startedProviders, error) {
	sp := startedProviders{
		logger: logsnoop.NewLoggerProvider(),
		tracer: tracenoop.NewTracerProvider(),
		meter:  metricnoop.NewMeterProvider(),
	}
	var started providers
	fail := func(signal string, err error) (startedProviders, error) {
		_ = started.shutdown(context.WithoutCancel(ctx))
		return startedProviders{}, fmt.Errorf("telemetry: %s: %w", signal, err)
	}
	if s.on.logs {
		lp, err := newLoggerProvider(ctx, s, res)
		if err != nil {
			return fail("logs", err)
		}
		sp.logger = lp
		started.add(lp)
	}
	if s.on.traces {
		tp, err := newTracerProvider(ctx, s, res)
		if err != nil {
			return fail("traces", err)
		}
		sp.tracer = tp
		started.add(tp)
	}
	if s.on.metrics {
		mp, err := newMeterProvider(ctx, s, res)
		if err != nil {
			return fail("metrics", err)
		}
		sp.meter = mp
		started.add(mp)
	}
	sp.list = started.list
	return sp, nil
}

// logOutputs returns two lists of log outputs. local holds opts.LogHandlers,
// or plain text on stdout when there are none, so it is never empty; the
// startup warning goes to it alone. all is behind every log call: local,
// followed by the OTLP export when logsOn, so every other output has the
// record before OTLP sees it.
func logOutputs(opts Options, stdout io.Writer, lp logsapi.LoggerProvider, logsOn bool) (local, all []slog.Handler) {
	local = append([]slog.Handler{}, opts.LogHandlers...)
	if len(local) == 0 {
		local = append(local, NewTextHandler(stdout))
	}
	if !logsOn {
		return local, local
	}
	otlp := otelslog.NewHandler(opts.ServiceName, otelslog.WithLoggerProvider(lp))
	return local, append(slices.Clone(local), otlp)
}

// serviceVersion returns explicit when set, or else the version of the
// build, or else "unknown", so that the SDK never sees an empty version.
func serviceVersion(explicit string, build *debug.BuildInfo, hasBuild bool) string {
	if explicit != "" {
		return explicit
	}
	if hasBuild && build.Main.Version != "" && build.Main.Version != "(devel)" {
		return build.Main.Version
	}
	return "unknown"
}
