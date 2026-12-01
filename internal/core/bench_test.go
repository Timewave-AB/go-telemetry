package core

import (
	"context"
	"log/slog"
	"os"
	"testing"

	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Each benchmark logs one record with three attributes and writes stdout to
// the null device, so the figures count formatting and fan-out, not a
// terminal. The OTLP legs use exporters that discard what they receive: the
// figures count the SDK's work on the caller's goroutine, not the network.
// The README quotes them; rerun with
// `go test -run '^$' -bench . -benchmem ./internal/core`.

type discardLogExporter struct{}

func (discardLogExporter) Export(context.Context, []sdklog.Record) error { return nil }
func (discardLogExporter) Shutdown(context.Context) error                { return nil }
func (discardLogExporter) ForceFlush(context.Context) error              { return nil }

type discardSpanExporter struct{}

func (discardSpanExporter) ExportSpans(context.Context, []sdktrace.ReadOnlySpan) error { return nil }
func (discardSpanExporter) Shutdown(context.Context) error                             { return nil }

type discardMetricExporter struct{}

func (discardMetricExporter) Temporality(metric.InstrumentKind) metricdata.Temporality {
	return metricdata.CumulativeTemporality
}
func (discardMetricExporter) Aggregation(k metric.InstrumentKind) metric.Aggregation {
	return metric.DefaultAggregationSelector(k)
}
func (discardMetricExporter) Export(context.Context, *metricdata.ResourceMetrics) error { return nil }
func (discardMetricExporter) ForceFlush(context.Context) error                          { return nil }
func (discardMetricExporter) Shutdown(context.Context) error                            { return nil }

// nullStdout points os.Stdout at the null device until the benchmark ends,
// since Init captures os.Stdout when it builds the logger.
func nullStdout(b *testing.B) *os.File {
	b.Helper()
	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		b.Fatalf("open %s: %v", os.DevNull, err)
	}
	orig := os.Stdout
	os.Stdout = null
	b.Cleanup(func() {
		os.Stdout = orig
		_ = null.Close()
	})
	return null
}

func benchInit(b *testing.B, withOTLP bool) *Telemetry {
	b.Helper()
	nullStdout(b)
	opts := Options{ServiceName: "bench-svc", ServiceVersion: "0.0.0"}
	if withOTLP {
		opts.LogExporter = discardLogExporter{}
		opts.TraceExporter = discardSpanExporter{}
		opts.MetricExporter = discardMetricExporter{}
	}
	tel, err := Init(context.Background(), opts)
	if err != nil {
		b.Fatalf("Init: %v", err)
	}
	b.Cleanup(func() { _ = tel.Shutdown(context.Background()) })
	return tel
}

func BenchmarkSlogTextHandler(b *testing.B) {
	null := nullStdout(b)
	log := slog.New(slog.NewTextHandler(null, nil))
	b.ReportAllocs()
	for b.Loop() {
		log.Info("started", "workers", 4, "region", "eu", "ok", true)
	}
}

func BenchmarkLoggerStdout(b *testing.B) {
	tel := benchInit(b, false)
	b.ReportAllocs()
	for b.Loop() {
		tel.Logger.Info("started", "workers", 4, "region", "eu", "ok", true)
	}
}

func BenchmarkLoggerStdoutAndOTLP(b *testing.B) {
	tel := benchInit(b, true)
	b.ReportAllocs()
	for b.Loop() {
		tel.Logger.Info("started", "workers", 4, "region", "eu", "ok", true)
	}
}

func BenchmarkSpanLoggerStdout(b *testing.B) {
	tel := benchInit(b, false)
	_, spanLog := tel.Tracer.Start(context.Background(), "bench-span")
	b.ReportAllocs()
	for b.Loop() {
		spanLog.Info("started", "workers", 4, "region", "eu", "ok", true)
	}
	spanLog.Span().End()
}

func BenchmarkSpanLoggerStdoutAndOTLP(b *testing.B) {
	tel := benchInit(b, true)
	_, spanLog := tel.Tracer.Start(context.Background(), "bench-span")
	b.ReportAllocs()
	for b.Loop() {
		spanLog.Info("started", "workers", 4, "region", "eu", "ok", true)
	}
	spanLog.Span().End()
}
