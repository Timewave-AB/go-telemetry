package telemetry

import (
	"log/slog"
	"time"

	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// Transport selects the wire protocol used to ship OTLP signals to the
// collector. The zero value is TransportGRPC.
type Transport int

const (
	// TransportGRPC sends OTLP over gRPC. Collector default port: 4317.
	TransportGRPC Transport = iota
	// TransportHTTP sends OTLP over HTTP/protobuf. Collector default port: 4318.
	TransportHTTP
)

func (t Transport) String() string {
	switch t {
	case TransportGRPC:
		return "grpc"
	case TransportHTTP:
		return "http"
	default:
		return "unknown"
	}
}

// Signal names one of the three OpenTelemetry signals, for Options.OTLPSignals.
// The zero value is not a signal, so Init refuses it.
type Signal int

// The three signals.
const (
	_ Signal = iota

	SignalLogs
	SignalTraces
	SignalMetrics
)

// Options configures Init. Only ServiceName is required. OTLPEndpoint being
// empty disables OTLP entirely — logs still reach LogHandlers, traces and
// metrics fall through to noop providers. A per-signal exporter override
// (LogExporter/TraceExporter/MetricExporter) enables that signal even
// when OTLPEndpoint is empty.
type Options struct {
	// Level is the minimum log level. Accepted (case-insensitive): error,
	// warn/warning, info, verbose, debug. Empty means info. Init returns an
	// error for any other value.
	Level string

	// LogExporter overrides the OTLP log exporter. Set this to plug in a
	// test exporter or a non-OTLP backend. When set, OTLPEndpoint /
	// Transport / OTLPInsecure are ignored for logs.
	LogExporter sdklog.Exporter

	// LogHandlers are the outputs every log call writes to, in order,
	// beside the OTLP export. Empty means one: NewTextHandler(os.Stdout).
	// Use NewTextHandler or NewJSONHandler for a built-in format, or any
	// slog.Handler of your own. A record below Level reaches no handler; at
	// or above it, a handler's own Enabled still decides. One handler
	// failing doesn't stop the others, and its error reaches OnError.
	LogHandlers []slog.Handler

	// MetricExporter overrides the OTLP metric exporter. Same semantics
	// as LogExporter.
	MetricExporter sdkmetric.Exporter

	// MetricExportInterval controls how often metrics are pushed to the
	// collector. Zero uses the SDK default (60s). Init returns an error for
	// a negative value.
	MetricExportInterval time.Duration

	// OnError, if set, receives SDK errors and log write errors, and Init sets
	// it as OTel's global error handler. It must be safe for concurrent calls,
	// and must not end a span of a provider built with sdktrace.WithSyncer: that
	// deadlocks. It must not hold a lock across a log call: a failed write calls
	// it again on the same goroutine. The README's "OnError" section has the rest.
	OnError func(error)

	// OTLPEndpoint is the host[:port] of the collector, without a scheme or
	// a path: Init returns an error for either. Init also returns an error
	// for a value that isn't a valid host and port: an empty host, as in
	// ":4317", an empty port, as in "collector:", a port that isn't a number
	// from 1 to 65535, and an IPv6 address with a zone, such as fe80::1%eth0.
	// An IPv6 host goes in brackets when it has a port. When the port is
	// omitted, it defaults to 4317 for TransportGRPC and 4318 for
	// TransportHTTP. Empty disables OTLP export.
	OTLPEndpoint string

	// OTLPInsecure sends to the collector without TLS, as a collector on
	// localhost or in the same pod usually expects. The zero value uses TLS,
	// so that an Options that leaves this out is safe.
	OTLPInsecure bool

	// A list, not a bit set or one boolean per signal: two of three readers from
	// the README's audience ranked the list first, for needing no operator, and
	// all three ranked the booleans last, for their double negatives. Valid
	// while a signal is chosen per bundle, not per exporter.

	// OTLPSignals lists the signals OTLPEndpoint exports, such as
	// []Signal{SignalLogs} to send only logs. Empty means all three. A signal
	// left out gets a noop provider, as when OTLPEndpoint is empty, and its
	// exporter override (LogExporter, TraceExporter or MetricExporter) still
	// turns it on. An empty OTLPEndpoint disables OTLP whatever OTLPSignals
	// holds. Init returns an error for a value that isn't one of the Signal
	// constants, even then.
	OTLPSignals []Signal

	// ServiceName is required.
	ServiceName string

	// ServiceVersion is the version reported as service.version on every
	// signal. Empty triggers a debug.ReadBuildInfo() lookup; if that also
	// yields nothing, the final value is "unknown".
	ServiceVersion string

	// TraceExporter overrides the OTLP trace exporter. Same semantics as
	// LogExporter.
	TraceExporter sdktrace.SpanExporter

	// TraceSampleRatio: 0 and 1 mean ParentBased(AlwaysOn). A value between
	// them means ParentBased(TraceIDRatioBased(ratio)). Init returns an
	// error for any other value.
	TraceSampleRatio float64

	// Transport selects the OTLP wire protocol. Defaults to gRPC.
	Transport Transport
}
