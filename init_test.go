package telemetry

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"runtime/debug"
	"strings"
	"testing"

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

func TestServiceVersion(t *testing.T) {
	build := func(version string) *debug.BuildInfo {
		return &debug.BuildInfo{Main: debug.Module{Version: version}}
	}
	cases := []struct {
		name     string
		explicit string
		info     *debug.BuildInfo
		ok       bool
		want     string
	}{
		{"the explicit value wins over the build's", "1.2.3", build("v9.9.9"), true, "1.2.3"},
		{"the build's version when none is given", "", build("v0.4.0"), true, "v0.4.0"},
		{"unknown for a development build", "", build("(devel)"), true, "unknown"},
		{"unknown when the build names no version", "", build(""), true, "unknown"},
		{"unknown without build info", "", nil, false, "unknown"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := serviceVersion(c.explicit, c.info, c.ok); got != c.want {
				t.Errorf("serviceVersion = %q, want %q", got, c.want)
			}
		})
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
	withSDKProviders := baseOpts()
	withSDKProviders.LogExporter = discardLogExporter{}
	withSDKProviders.TraceExporter = discardSpanExporter{}
	withSDKProviders.MetricExporter = discardMetricExporter{}
	cases := []struct {
		name string
		opts Options
	}{
		{"without OTLP", baseOpts()},
		{"with an SDK provider for each signal", withSDKProviders},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			beforeT := getDefaultTracerProvider()
			beforeM := getDefaultMeterProvider()
			beforeL := getDefaultLoggerProvider()
			beforeP := getDefaultPropagator()

			c.opts.LogHandlers = discardLogs()
			tel, err := Init(context.Background(), c.opts)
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
			if getDefaultLoggerProvider() != beforeL {
				t.Error("global LoggerProvider was modified")
			}
			if getDefaultPropagator() != beforeP {
				t.Error("global TextMapPropagator was modified")
			}
		})
	}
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

// The exporters decide whether a cancelled ctx fails Init: only the OTLP/HTTP
// trace exporter checks it. An OpenTelemetry Go upgrade that changes this
// fails here, so the documented contract can follow it.
func TestInitWithACancelledCtx(t *testing.T) {
	cases := []struct {
		transport Transport
		signal    Signal
		wantErr   bool
	}{
		{TransportHTTP, SignalLogs, false},
		{TransportHTTP, SignalTraces, true},
		{TransportHTTP, SignalMetrics, false},
		{TransportGRPC, SignalLogs, false},
		{TransportGRPC, SignalTraces, false},
		{TransportGRPC, SignalMetrics, false},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%v %d", c.transport, c.signal), func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			opts := baseOpts()
			opts.LogHandlers = discardLogs()
			opts.OTLPEndpoint = "localhost"
			opts.OTLPInsecure = true
			opts.Transport = c.transport
			opts.OTLPSignals = []Signal{c.signal}

			tel, err := Init(ctx, opts)
			if tel != nil {
				_ = tel.Shutdown(ctx)
			}

			if c.wantErr && !errors.Is(err, context.Canceled) {
				t.Errorf("Init = %v, want an error that wraps context.Canceled", err)
			}
			if !c.wantErr && err != nil {
				t.Errorf("Init = %v, want no error", err)
			}
		})
	}
}
