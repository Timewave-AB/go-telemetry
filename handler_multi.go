package telemetry

import (
	"context"
	"errors"
	"log/slog"
)

// multiHandler fans a record that passes gate out to each handler that
// enables its level, in the order of handlers. Where the OTLP export is among
// them, logOutputs has put it last. Errors are joined, never short-circuited:
// one failing handler must not suppress the others.
type multiHandler struct {
	gate     levelGate
	handlers []slog.Handler
	reporter *errorReporter // nil when Options.OnError is unset
}

func (m *multiHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	if !m.gate.passes(lvl) {
		return false
	}
	for _, h := range m.handlers {
		if h.Enabled(ctx, lvl) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
	if !m.gate.passes(r.Level) {
		return nil // a caller of Slog().Handler() may skip Enabled
	}
	var errs []error
	for _, h := range m.handlers {
		if !h.Enabled(ctx, r.Level) {
			continue
		}
		if err := h.Handle(ctx, r.Clone()); err != nil {
			errs = append(errs, err)
		}
	}
	joined := errors.Join(errs...)
	m.reporter.writeError(joined) // does nothing on a nil reporter
	return joined
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{gate: m.gate, handlers: out, reporter: m.reporter}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithGroup(name)
	}
	return &multiHandler{gate: m.gate, handlers: out, reporter: m.reporter}
}
