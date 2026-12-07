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
//
// A list of signals, not a bit set or one boolean per signal, because a panel
// of readers from the README's audience wrote and read it right most often.
type Signal int

const (
	_ Signal = iota // the zero value, which is not a signal

	// SignalLogs is the log records.
	SignalLogs
	// SignalTraces is the spans.
	SignalTraces
	// SignalMetrics is the metrics.
	SignalMetrics
)

func (s Signal) String() string {
	switch s {
	case SignalLogs:
		return "logs"
	case SignalTraces:
		return "traces"
	case SignalMetrics:
		return "metrics"
	default:
		return "unknown"
	}
}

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

	// OnError, if set, receives async errors from the OTel SDK (exporter
	// failures, dropped batches) and the write errors of each log output,
	// LogHandlers included. When nil, a write error is dropped, and an SDK
	// error goes to OpenTelemetry's own error handler, which by default prints
	// it to stderr through Go's log package.
	//
	// Setting OnError causes Init to install otel.SetErrorHandler — the
	// only OTel global Init ever touches, and only on opt-in. The SDK has
	// one such handler per process, so the last Init that sets OnError
	// receives the SDK errors of every bundle.
	//
	// OnError must be safe for concurrent calls: a write error calls it on
	// the goroutine that logged, before the log call returns, and an SDK
	// error calls it on the goroutine that raised it, usually the SDK's own.
	//
	// OnError may log through the same bundle: while any OnError call runs,
	// the write errors of other log calls are dropped. SDK errors never are,
	// so OnError must not end a span of a provider you built with a simple
	// span processor (sdktrace.WithSyncer): when its export fails, OnError
	// runs on the goroutine that ended the span, while the processor holds
	// its export lock, so ending another span of it there deadlocks.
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

	// OTLPSignals lists the signals OTLPEndpoint exports, such as
	// []Signal{SignalLogs} to send only logs. Empty means all three. A signal
	// left out gets a noop provider, as when OTLPEndpoint is empty, and its
	// exporter override (LogExporter, TraceExporter or MetricExporter) still
	// turns it on. With an empty OTLPEndpoint it has no effect. Init returns
	// an error for a value that isn't one of the Signal constants.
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
