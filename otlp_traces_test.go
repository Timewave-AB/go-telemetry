package telemetry

import (
	"context"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func TestSamplerSamplesRootSpansByRatio(t *testing.T) {
	highID := trace.TraceID{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}
	lowID := trace.TraceID{}
	cases := []struct {
		name    string
		ratio   float64
		traceID trace.TraceID
		want    sdktrace.SamplingDecision
	}{
		{"0 samples a high trace ID", 0, highID, sdktrace.RecordAndSample},
		{"1 samples a high trace ID", 1, highID, sdktrace.RecordAndSample},
		{"0.5 samples a low trace ID", 0.5, lowID, sdktrace.RecordAndSample},
		{"0.5 drops a high trace ID", 0.5, highID, sdktrace.Drop},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := sampler(c.ratio).ShouldSample(sdktrace.SamplingParameters{
				ParentContext: context.Background(),
				TraceID:       c.traceID,
			})
			if got.Decision != c.want {
				t.Errorf("decision %v, want %v", got.Decision, c.want)
			}
		})
	}
}
