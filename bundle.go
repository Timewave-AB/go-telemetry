package telemetry

import (
	"context"
	"errors"
	"sync"

	logsapi "go.opentelemetry.io/otel/log"
	metricapi "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	traceapi "go.opentelemetry.io/otel/trace"
)

// Telemetry is the bundle returned by Init.
//
// The day-to-day handles are Logger, Tracer, and Meter. Tracer.Start
// returns a *SpanLogger so logs in that scope correlate to the span
// without the caller having to thread a context through every log call:
//
//	ctx, log := tel.Tracer.Start(ctx, "boot")
//	defer log.Span().End()
//	log.Info("connected to the boot span")
//
// The OTel providers and propagator are reachable via OTel() for wiring
// third-party instrumentation libraries (otelhttp, otelgrpc, …).
type Telemetry struct {
	Logger *Logger
	Tracer *Tracer
	Meter  metricapi.Meter

	loggerProvider logsapi.LoggerProvider
	meterProvider  metricapi.MeterProvider
	propagator     propagation.TextMapPropagator
	tracerProvider traceapi.TracerProvider

	started providers
}

// OTelHandles bundles the OpenTelemetry providers and propagator. Returned
// by (*Telemetry).OTel(). Use these when wiring third-party
// instrumentation libraries that take a provider/propagator directly.
type OTelHandles struct {
	LoggerProvider logsapi.LoggerProvider
	MeterProvider  metricapi.MeterProvider
	Propagator     propagation.TextMapPropagator
	TracerProvider traceapi.TracerProvider
}

// OTel returns the bundle's OpenTelemetry providers and propagator.
// Use these when wiring third-party instrumentation libraries (otelhttp,
// otelgrpc, otelsql, …). Most callers never need this.
func (t *Telemetry) OTel() OTelHandles {
	if t == nil {
		return OTelHandles{}
	}
	return OTelHandles{
		LoggerProvider: t.loggerProvider,
		MeterProvider:  t.meterProvider,
		Propagator:     t.propagator,
		TracerProvider: t.tracerProvider,
	}
}

// Flush forces all enabled exporters to flush their pending data. Useful
// for short-lived jobs, k8s preStop hooks, or post-crash diagnostics that
// need data on the wire before continuing.
func (t *Telemetry) Flush(ctx context.Context) error {
	if t == nil {
		return nil
	}
	return t.started.flush(ctx)
}

// Shutdown flushes exporters and tears down providers. Honours the
// caller's ctx — pick the deadline that matches your environment (a few
// seconds for a sidecar, longer for k8s preStop). Safe to call multiple
// times; a later call doesn't shut anything down again and returns the first call's
// error.
func (t *Telemetry) Shutdown(ctx context.Context) error {
	if t == nil {
		return nil
	}
	return t.started.shutdown(ctx)
}

// sdkProvider is what Flush and Shutdown need from an SDK provider.
type sdkProvider interface {
	ForceFlush(context.Context) error
	Shutdown(context.Context) error
}

// providers holds the SDK providers Init started, in start order. Its zero
// value, for a bundle with no OTLP signal, doesn't flush or shut down anything.
type providers struct {
	list         []sdkProvider
	shutdownOnce sync.Once
	shutdownErr  error
}

func (p *providers) add(provider sdkProvider) {
	p.list = append(p.list, provider)
}

func (p *providers) flush(ctx context.Context) error {
	var errs []error
	for _, provider := range p.list {
		errs = append(errs, provider.ForceFlush(ctx))
	}
	return errors.Join(errs...)
}

// shutdown runs every provider's Shutdown once, last started first, and
// joins the errors. Each later call returns the first call's result.
func (p *providers) shutdown(ctx context.Context) error {
	p.shutdownOnce.Do(func() {
		var errs []error
		for i := len(p.list) - 1; i >= 0; i-- {
			errs = append(errs, p.list[i].Shutdown(ctx))
		}
		p.shutdownErr = errors.Join(errs...)
	})
	return p.shutdownErr
}
