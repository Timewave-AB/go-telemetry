// Package telemetry is an opinionated OpenTelemetry bootstrap for Go
// services. One [Init] call wires logs, traces, and metrics against the
// same OTLP collector and returns a bundle of handles.
//
// The implementation lives in internal/core; this file re-exports the
// public surface via type aliases so callers depend only on this package.
package telemetry

import (
	"context"
	"io"
	"log/slog"

	"github.com/Timewave-AB/go-telemetry/internal/core"
)

// Type aliases preserve methods, field access, and identity — callers
// see exactly the types they had before the impl moved under internal/.
type (
	Logger      = core.Logger
	OTelHandles = core.OTelHandles
	Options     = core.Options
	SpanLogger  = core.SpanLogger
	Telemetry   = core.Telemetry
	Tracer      = core.Tracer
	Transport   = core.Transport
)

// Transport selects the OTLP wire protocol.
const (
	TransportGRPC = core.TransportGRPC
	TransportHTTP = core.TransportHTTP
)

// Log levels. Five levels in slog's "higher value = more important" ordering.
const (
	LevelDebug   = core.LevelDebug
	LevelVerbose = core.LevelVerbose
	LevelInfo    = core.LevelInfo
	LevelWarning = core.LevelWarning
	LevelError   = core.LevelError
)

// Init bootstraps logs, traces, and metrics. See [Options] for configuration.
func Init(ctx context.Context, opts Options) (*Telemetry, error) {
	return core.Init(ctx, opts)
}

// NewTextHandler returns the built-in plain-text log handler, writing to w.
// Init uses NewTextHandler(os.Stdout) when [Options.LogHandlers] is empty.
func NewTextHandler(w io.Writer) slog.Handler {
	return core.NewTextHandler(w)
}

// NewJSONHandler returns the built-in JSON log handler, writing one object
// per line to w. Set it in [Options.LogHandlers].
func NewJSONHandler(w io.Writer) slog.Handler {
	return core.NewJSONHandler(w)
}
