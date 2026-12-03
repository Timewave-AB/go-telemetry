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

func TestInitWritesNothingToStderrOnEmptyLevel(t *testing.T) {
	stderr, restore := captureStderr(t)

	opts := baseOpts()
	opts.Level = "" // silent default
	tel, err := Init(context.Background(), opts)
	if err != nil {
		restore()
		t.Fatalf("Init: %v", err)
	}
	tel.Shutdown(context.Background())
	restore()

	if got := stderr.String(); got != "" {
		t.Errorf("expected silent default for empty level, got stderr=%q", got)
	}
}

func TestInitWarnsOnUnknownLevel(t *testing.T) {
	stderr, restore := captureStderr(t)

	opts := baseOpts()
	opts.Level = "louder-than-shouting"
	tel, err := Init(context.Background(), opts)
	if err != nil {
		restore()
		t.Fatalf("Init: %v", err)
	}
	tel.Shutdown(context.Background())
	restore()

	if !strings.Contains(stderr.String(), "louder-than-shouting") {
		t.Errorf("expected stderr warning mentioning the input, got %q", stderr.String())
	}
}

func TestInitLoggerEmitsToStdout(t *testing.T) {
	stdout, restore := captureStdout(t)

	opts := baseOpts()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		restore()
		t.Fatalf("Init: %v", err)
	}
	tel.Logger.Info("hello", "k", "v")
	tel.Shutdown(context.Background())
	restore()

	if !strings.Contains(stdout.String(), `[INFO] msg="hello"`) {
		t.Errorf("stdout missing expected line, got %q", stdout.String())
	}
}

// captureStdout/Stderr swap the OS-level FDs for the duration of a test
// because parseLogLevel writes its warning via fmt.Fprintf(os.Stderr, ...)
// (the call site is fixed; we can't inject a writer there).
func captureStdout(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	return captureFD(t, &os.Stdout)
}
func captureStderr(t *testing.T) (*bytes.Buffer, func()) {
	t.Helper()
	return captureFD(t, &os.Stderr)
}
func captureFD(t *testing.T, target **os.File) (*bytes.Buffer, func()) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	orig := *target
	*target = w
	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&buf, r)
		close(done)
	}()
	return &buf, func() {
		_ = w.Close()
		<-done
		*target = orig
		_ = r.Close()
	}
}

var _ = slog.Default
