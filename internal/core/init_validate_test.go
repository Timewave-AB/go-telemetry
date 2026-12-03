package core

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"
)

func TestInitRejectsEmptyServiceName(t *testing.T) {
	opts := baseOpts()
	opts.ServiceName = ""
	_, err := Init(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for empty ServiceName")
	}
}

func TestInitRejectsUnknownLevel(t *testing.T) {
	for _, level := range []string{"louder-than-shouting", "   "} {
		t.Run(level, func(t *testing.T) {
			opts := baseOpts()
			opts.Level = level
			_, err := Init(context.Background(), opts)
			if err == nil {
				t.Fatal("expected an error for an unknown Level")
			}
			if want := fmt.Sprintf("Level %q", level); !strings.Contains(err.Error(), want) {
				t.Errorf("error %q does not hold %s", err, want)
			}
		})
	}
}

func TestInitRejectsUnknownTransport(t *testing.T) {
	opts := baseOpts()
	opts.Transport = Transport(99)
	_, err := Init(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for unknown Transport value")
	}
	if !strings.Contains(err.Error(), "Transport") {
		t.Errorf("error should mention Transport, got %q", err.Error())
	}
}

func TestInitRejectsTraceSampleRatioOutsideZeroToOne(t *testing.T) {
	for _, ratio := range []float64{-0.1, 1.1, math.NaN()} {
		t.Run(fmt.Sprint(ratio), func(t *testing.T) {
			opts := baseOpts()
			opts.TraceSampleRatio = ratio
			_, err := Init(context.Background(), opts)
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(err.Error(), "TraceSampleRatio") {
				t.Errorf("error %q does not name TraceSampleRatio", err)
			}
		})
	}
}

func TestInitAcceptsTraceSampleRatioFromZeroToOne(t *testing.T) {
	for _, ratio := range []float64{0, 0.5, 1} {
		t.Run(fmt.Sprint(ratio), func(t *testing.T) {
			opts := baseOpts()
			opts.TraceSampleRatio = ratio
			tel, err := Init(context.Background(), opts)
			if err != nil {
				t.Fatal(err)
			}
			_ = tel.Shutdown(context.Background())
		})
	}
}

func TestInitRejectsEndpointWithScheme(t *testing.T) {
	opts := baseOpts()
	opts.OTLPEndpoint = "http://user:hunter2@collector:4318"
	_, err := Init(context.Background(), opts)
	if err == nil {
		t.Fatal("expected an error for an OTLPEndpoint with a scheme")
	}
	if !strings.Contains(err.Error(), "OTLPEndpoint") {
		t.Errorf("error %q does not name OTLPEndpoint", err)
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error %q repeats the endpoint's password", err)
	}
}

func TestInitRejectsNegativeMetricExportInterval(t *testing.T) {
	opts := baseOpts()
	opts.MetricExportInterval = -5 * time.Second
	_, err := Init(context.Background(), opts)
	if err == nil {
		t.Fatal("expected an error")
	}
	if want := "telemetry: MetricExportInterval -5s is negative"; err.Error() != want {
		t.Errorf("error = %q, want %q", err, want)
	}
}

func TestInitRejectsOTLPEndpointWithPath(t *testing.T) {
	for _, endpoint := range []string{"collector:4318/v1/logs", "collector/", "collector:4318/secret-token"} {
		t.Run(endpoint, func(t *testing.T) {
			opts := baseOpts()
			opts.OTLPEndpoint = endpoint
			_, err := Init(context.Background(), opts)
			if err == nil {
				t.Fatal("expected an error")
			}
			if want := "telemetry: OTLPEndpoint must be host[:port], without a path such as /v1/logs"; err.Error() != want {
				t.Errorf("error = %q, want %q", err, want)
			}
		})
	}
}

// An endpoint the exporters can't parse would leave the address and TLS to
// the OTEL_EXPORTER_OTLP_* variables.
func TestInitRejectsOTLPEndpointThatIsNoHostAndPort(t *testing.T) {
	for _, endpoint := range []string{"collector:abc", "col lector", "collector\n", "fe80::1%eth0", "user:pw@collector", "collector?x"} {
		t.Run(endpoint, func(t *testing.T) {
			opts := baseOpts()
			opts.OTLPEndpoint = endpoint
			_, err := Init(context.Background(), opts)
			if err == nil {
				t.Fatal("expected an error")
			}
			if want := "telemetry: OTLPEndpoint is not a valid host[:port]"; err.Error() != want {
				t.Errorf("error = %q, want %q", err, want)
			}
		})
	}
}
