package core

import (
	"strings"
	"testing"
)

func TestSamplerAlwaysSamplesAtZeroAndOneAndByRatioBetween(t *testing.T) {
	cases := map[float64]string{
		0:   "AlwaysOnSampler",
		1:   "AlwaysOnSampler",
		0.5: "TraceIDRatioBased{0.5}",
	}
	for ratio, want := range cases {
		if got := sampler(ratio).Description(); !strings.Contains(got, want) {
			t.Errorf("sampler(%v) is %q, want it to hold %q", ratio, got, want)
		}
	}
}
