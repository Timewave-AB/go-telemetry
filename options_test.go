package telemetry

import (
	"context"
	"slices"
	"testing"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestTransportDefaultIsGRPC(t *testing.T) {
	// Zero value of Options.Transport must be TransportGRPC so the
	// caller can omit the field for the common case.
	var opts Options
	if opts.Transport != TransportGRPC {
		t.Errorf("zero-value Options.Transport = %v, want TransportGRPC", opts.Transport)
	}
}

func TestResolveOTLPEndpointAutofillsPort(t *testing.T) {
	cases := []struct {
		name      string
		endpoint  string
		transport Transport
		want      string
	}{
		{"empty stays empty", "", TransportGRPC, ""},
		{"empty stays empty (http)", "", TransportHTTP, ""},
		{"grpc default port", "collector", TransportGRPC, "collector:4317"},
		{"http default port", "collector", TransportHTTP, "collector:4318"},
		{"explicit port preserved (grpc)", "collector:9000", TransportGRPC, "collector:9000"},
		{"explicit port preserved (http)", "collector:8080", TransportHTTP, "collector:8080"},
		{"hostname with dots", "otel.svc.cluster.local", TransportGRPC, "otel.svc.cluster.local:4317"},
		{"ipv4 no port", "10.0.0.1", TransportHTTP, "10.0.0.1:4318"},
		{"ipv4 with port", "10.0.0.1:4318", TransportHTTP, "10.0.0.1:4318"},
		{"bracketed ipv6 no port", "[::1]", TransportGRPC, "[::1]:4317"},
		{"bracketed ipv6 with port", "[::1]:9000", TransportGRPC, "[::1]:9000"},
		{"bare ipv6 gets brackets", "2001:db8::1", TransportHTTP, "[2001:db8::1]:4318"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := resolveOTLPEndpoint(c.endpoint, c.transport)
			if got != c.want {
				t.Errorf("resolveOTLPEndpoint(%q, %v) = %q, want %q", c.endpoint, c.transport, got, c.want)
			}
		})
	}
}

func TestExporterEndpoint(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		path string
		want []string
	}{
		{"TLS unless OTLPInsecure", Options{OTLPEndpoint: "collector"}, "/v1/traces", []string{"https://collector:4317/v1/traces"}},
		{"no TLS with OTLPInsecure", Options{OTLPEndpoint: "collector:4318", OTLPInsecure: true, Transport: TransportHTTP}, "/v1/logs", []string{"http://collector:4318/v1/logs", "no TLS"}},
		{"an IPv6 host keeps its brackets", Options{OTLPEndpoint: "::1"}, "/v1/metrics", []string{"https://[::1]:4317/v1/metrics"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			collector, err := collectorURL(c.opts)
			if err != nil {
				t.Fatalf("collectorURL: %v", err)
			}
			s := settings{collector: collector}
			if got := exporterOptions(s, c.path, func(url string) string { return url }, "no TLS"); !slices.Equal(got, c.want) {
				t.Errorf("exporter options = %q, want %q", got, c.want)
			}
		})
	}
}

func TestSignalsOn(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		want signals
	}{
		{"no endpoint, no signal", Options{}, signals{}},
		{"an endpoint exports all three", Options{OTLPEndpoint: "c"}, signals{logs: true, traces: true, metrics: true}},
		{"an empty list exports all three", Options{OTLPEndpoint: "c", OTLPSignals: []Signal{}}, signals{logs: true, traces: true, metrics: true}},
		{"logs only", Options{OTLPEndpoint: "c", OTLPSignals: []Signal{SignalLogs}}, signals{logs: true}},
		{"traces only", Options{OTLPEndpoint: "c", OTLPSignals: []Signal{SignalTraces}}, signals{traces: true}},
		{"logs and metrics", Options{OTLPEndpoint: "c", OTLPSignals: []Signal{SignalLogs, SignalMetrics}}, signals{logs: true, metrics: true}},
		{"a repeated signal counts once", Options{OTLPEndpoint: "c", OTLPSignals: []Signal{SignalLogs, SignalLogs}}, signals{logs: true}},
		{"without an endpoint the list has no effect", Options{OTLPSignals: []Signal{SignalLogs}}, signals{}},
		{"an exporter override turns on a signal the list leaves out", Options{OTLPEndpoint: "c", OTLPSignals: []Signal{SignalLogs}, TraceExporter: noopSpanExporter{}}, signals{logs: true, traces: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			collector, err := collectorURL(c.opts)
			if err != nil {
				t.Fatalf("collectorURL: %v", err)
			}
			if got := signalsOn(c.opts, collector != nil); got != c.want {
				t.Errorf("signalsOn = %+v, want %+v", got, c.want)
			}
		})
	}
}

type noopSpanExporter struct{}

func (noopSpanExporter) ExportSpans(context.Context, []sdktrace.ReadOnlySpan) error { return nil }
func (noopSpanExporter) Shutdown(context.Context) error                             { return nil }
