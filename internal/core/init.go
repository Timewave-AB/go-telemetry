package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime/debug"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	logsapi "go.opentelemetry.io/otel/log"
	logsnoop "go.opentelemetry.io/otel/log/noop"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

// Init builds a Telemetry bundle. Init never reads or writes OTel globals
// unless Options.OnError is set (in which case otel.SetErrorHandler is
// installed so SDK errors reach the caller).
//
// Call (*Telemetry).Shutdown to flush exporters; it is idempotent and
// respects the caller's ctx for its timeout budget.
func Init(ctx context.Context, opts Options) (*Telemetry, error) {
	return initWith(ctx, opts, os.Stdout, hostAndProcess()...)
}

// initWith is Init with stdout and the resource detectors as arguments, so a
// test can read the default output and pass a detector that fails.
func initWith(ctx context.Context, opts Options, stdout io.Writer, detectors ...resource.Option) (*Telemetry, error) {
	level, err := validate(opts)
	if err != nil {
		return nil, err
	}
	build, hasBuild := debug.ReadBuildInfo()
	version := serviceVersion(opts.ServiceVersion, build, hasBuild)
	res, resErr := buildResource(ctx, opts.ServiceName, version, detectors...)

	tel := &Telemetry{
		loggerProvider: logsnoop.NewLoggerProvider(),
		meterProvider:  metricnoop.NewMeterProvider(),
		propagator: propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
		tracerProvider: tracenoop.NewTracerProvider(),
	}
	// Whether logs go to OTLP is decided here and nowhere else: it picks
	// the provider below and tells logOutputs to add the OTLP export.
	logsOn := signalOn(opts, opts.LogExporter != nil)
	if err := tel.startProviders(ctx, opts, res, level, logsOn); err != nil {
		_ = tel.started.shutdown(ctx)
		return nil, err
	}

	tel.Meter = tel.meterProvider.Meter(opts.ServiceName)
	var reporter *errorReporter
	if opts.OnError != nil {
		reporter = &errorReporter{onError: opts.OnError}
		otel.SetErrorHandler(otel.ErrorHandlerFunc(reporter.sdkError))
	}
	outputs := logOutputs(opts, stdout, tel.loggerProvider, logsOn)
	tel.Logger = newLogger(slog.New(&multiHandler{level: level, handlers: outputs, reporter: reporter}))
	tel.Tracer = newTracer(tel.tracerProvider.Tracer(opts.ServiceName), tel.Logger, tel.propagator)

	// OnError may use the bundle, which the caller doesn't hold yet, so this
	// record must not call it: it gets no reporter, and skips the OTLP export,
	// whose failure would reach OnError. logOutputs always leaves another output.
	if resErr != nil {
		local := outputs
		if logsOn {
			local = outputs[:len(outputs)-1] // logOutputs adds the OTLP export last
		}
		unreported := slog.New(&multiHandler{level: level, handlers: local})
		unreported.WarnContext(ctx, "telemetry: resource attributes missing", "error", resErr)
	}
	return tel, nil
}

// validate rejects invalid options, and returns the level that Options.Level names.
func validate(opts Options) (slog.Level, error) {
	if opts.ServiceName == "" {
		return 0, errors.New("telemetry: ServiceName is required")
	}
	if opts.Transport != TransportGRPC && opts.Transport != TransportHTTP {
		return 0, fmt.Errorf("telemetry: unknown Transport value %d", opts.Transport)
	}
	for i, h := range opts.LogHandlers {
		if h == nil {
			return 0, fmt.Errorf("telemetry: LogHandlers[%d] is nil", i)
		}
	}
	// Written as a negation so NaN, which fails every comparison, is rejected too.
	if !(opts.TraceSampleRatio >= 0 && opts.TraceSampleRatio <= 1) {
		return 0, fmt.Errorf("telemetry: TraceSampleRatio %v is outside 0 to 1", opts.TraceSampleRatio)
	}
	if opts.MetricExportInterval < 0 {
		return 0, fmt.Errorf("telemetry: MetricExportInterval %v is negative; use zero for the SDK's default", opts.MetricExportInterval)
	}
	if err := validateOTLPEndpoint(opts); err != nil {
		return 0, err
	}
	return parseLogLevel(opts.Level)
}

// signalOn reports whether a signal is exported: OTLPEndpoint turns on all
// three, and a signal's exporter override turns on that one alone, so a
// test can enable a single signal without a collector.
func signalOn(opts Options, hasOverride bool) bool {
	return opts.OTLPEndpoint != "" || hasOverride
}

// startProviders replaces the noop provider of each signal that is on with
// an SDK one. On an error, the caller shuts down those already in t.started.
func (t *Telemetry) startProviders(ctx context.Context, opts Options, res *resource.Resource, level slog.Level, logsOn bool) error {
	if logsOn {
		lp, err := newLoggerProvider(ctx, opts, res, level)
		if err != nil {
			return fmt.Errorf("telemetry: logs: %w", err)
		}
		t.loggerProvider = lp
		t.started.add(lp)
	}
	if signalOn(opts, opts.TraceExporter != nil) {
		tp, err := newTracerProvider(ctx, opts, res)
		if err != nil {
			return fmt.Errorf("telemetry: traces: %w", err)
		}
		t.tracerProvider = tp
		t.started.add(tp)
	}
	if signalOn(opts, opts.MetricExporter != nil) {
		mp, err := newMeterProvider(ctx, opts, res)
		if err != nil {
			return fmt.Errorf("telemetry: metrics: %w", err)
		}
		t.meterProvider = mp
		t.started.add(mp)
	}
	return nil
}

// logOutputs returns the outputs behind every log call: opts.LogHandlers, or
// plain text on stdout when there are none. The OTLP export is added last
// when logsOn, so every other output has the record before OTLP sees it.
func logOutputs(opts Options, stdout io.Writer, lp logsapi.LoggerProvider, logsOn bool) []slog.Handler {
	outputs := append([]slog.Handler{}, opts.LogHandlers...)
	if len(outputs) == 0 {
		outputs = append(outputs, NewTextHandler(stdout))
	}
	if logsOn {
		outputs = append(outputs, otelslog.NewHandler(opts.ServiceName, otelslog.WithLoggerProvider(lp)))
	}
	return outputs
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
