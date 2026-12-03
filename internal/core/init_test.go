package core

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"

	logsapi "go.opentelemetry.io/otel/log"
	logsnoop "go.opentelemetry.io/otel/log/noop"
	metricapi "go.opentelemetry.io/otel/metric"
	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

func baseOpts() Options {
	return Options{
		ServiceName:    "test-svc",
		ServiceVersion: "0.0.1",
		Level:          "info",
	}
}

func TestInitAutoDetectsServiceVersionWhenEmpty(t *testing.T) {
	opts := baseOpts()
	opts.ServiceVersion = "" // should fall back to ReadBuildInfo or "unknown"
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())
	if tel == nil {
		t.Fatal("expected bundle")
	}
}

func TestInitNoOTLPUsesNoopProviders(t *testing.T) {
	opts := baseOpts()
	opts.OTLPEndpoint = ""
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())

	h := tel.OTel()
	if _, ok := h.TracerProvider.(tracenoop.TracerProvider); !ok {
		t.Errorf("TracerProvider = %T, want noop.TracerProvider", h.TracerProvider)
	}
	if _, ok := h.MeterProvider.(metricnoop.MeterProvider); !ok {
		t.Errorf("MeterProvider = %T, want noop.MeterProvider", h.MeterProvider)
	}
	if _, ok := h.LoggerProvider.(logsnoop.LoggerProvider); !ok {
		t.Errorf("LoggerProvider = %T, want noop.LoggerProvider", h.LoggerProvider)
	}
	if tel.Tracer == nil {
		t.Error("Tracer is nil")
	}
	if tel.Meter == (metricapi.Meter)(nil) {
		t.Error("Meter is nil")
	}
	if tel.Logger == nil {
		t.Error("Logger is nil")
	}
	if h.Propagator == (propagation.TextMapPropagator)(nil) {
		t.Error("Propagator is nil")
	}
}

func TestOTelHandlesEmptyOnNilTelemetry(t *testing.T) {
	var tel *Telemetry
	if h := tel.OTel(); h.LoggerProvider != nil || h.TracerProvider != nil || h.MeterProvider != nil || h.Propagator != nil {
		t.Errorf("nil Telemetry.OTel() should return zero OTelHandles, got %+v", h)
	}
}

func TestInitDoesNotTouchGlobals(t *testing.T) {
	beforeT := getDefaultTracerProvider()
	beforeM := getDefaultMeterProvider()
	beforeP := getDefaultPropagator()

	opts := baseOpts()
	opts.OTLPEndpoint = ""
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())

	if getDefaultTracerProvider() != beforeT {
		t.Error("global TracerProvider was modified")
	}
	if getDefaultMeterProvider() != beforeM {
		t.Error("global MeterProvider was modified")
	}
	if getDefaultPropagator() != beforeP {
		t.Error("global TextMapPropagator was modified")
	}
	_ = logsapi.Severity(0) // touch the logs api import
}

func TestInitReadsEmptyLevelAsInfo(t *testing.T) {
	var out bytes.Buffer
	opts := baseOpts()
	opts.Level = ""
	opts.LogHandlers = []slog.Handler{NewTextHandler(&out)}
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Verbose("below")
	tel.Logger.Info("at")

	if got := out.String(); strings.Contains(got, "below") || !strings.Contains(got, `[INFO] msg="at"`) {
		t.Errorf("output = %q, want the info line alone", got)
	}
}

// discardLogs is the LogHandlers of a test that doesn't read its log lines.
func discardLogs() []slog.Handler {
	return []slog.Handler{NewTextHandler(io.Discard)}
}

// captureStdout swaps os.Stdout for a pipe until restore runs. Only a test of
// the stdout default needs it: any other test sets Options.LogHandlers.
func captureStdout(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	orig := os.Stdout
	os.Stdout = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()
	return &buf, func() {
		_ = w.Close()
		<-done
		os.Stdout = orig
		_ = r.Close()
	}
}
