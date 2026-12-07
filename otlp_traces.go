package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/grpc/credentials/insecure"
)

func newTracerProvider(ctx context.Context, s settings, res *resource.Resource) (*sdktrace.TracerProvider, error) {
	exp, err := newTraceExporter(ctx, s)
	if err != nil {
		return nil, err
	}
	return sdktrace.NewTracerProvider(
		// Ending a span never waits for the collector: the batcher queues
		// the span and drops it when the queue is full.
		sdktrace.WithBatcher(exp),
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sampler(s.traceSampleRatio)),
	), nil
}

func newTraceExporter(ctx context.Context, s settings) (sdktrace.SpanExporter, error) {
	if s.traceExporter != nil {
		return s.traceExporter, nil
	}
	if s.transport == TransportHTTP {
		return otlptracehttp.New(ctx, exporterOptions(s, "/v1/traces", otlptracehttp.WithEndpointURL, otlptracehttp.WithTLSClientConfig(nil))...)
	}
	return otlptracegrpc.New(ctx, exporterOptions(s, "/v1/traces", otlptracegrpc.WithEndpointURL, otlptracegrpc.WithTLSCredentials(insecure.NewCredentials()))...)
}

// sampler expects a ratio from 0 to 1.
func sampler(ratio float64) sdktrace.Sampler {
	if ratio == 0 || ratio == 1 {
		return sdktrace.ParentBased(sdktrace.AlwaysSample())
	}
	return sdktrace.ParentBased(sdktrace.TraceIDRatioBased(ratio))
}
