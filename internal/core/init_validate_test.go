package core

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestInitRejectsEmptyServiceName(t *testing.T) {
	opts := baseOpts()
	opts.ServiceName = ""
	_, err := Init(context.Background(), opts)
	if err == nil {
		t.Fatal("expected error for empty ServiceName")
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
