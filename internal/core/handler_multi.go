package core

import (
	"context"
	"errors"
	"log/slog"
)

// multiHandler fans a record out to all child handlers. Errors are joined,
// never short-circuited: a failing OTLP exporter must not suppress stdout.
// onError, when non-nil, receives the joined error each Handle call —
// without it, slog discards the error from Handler.Handle. It runs on the
// logging goroutine, so Options.OnError's rule against logging from it holds.
type multiHandler struct {
	handlers []slog.Handler
	onError  func(error)
}

func (m *multiHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	for _, h := range m.handlers {
		if h.Enabled(ctx, lvl) {
			return true
		}
	}
	return false
}

func (m *multiHandler) Handle(ctx context.Context, r slog.Record) error {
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
	if joined != nil && m.onError != nil {
		m.onError(joined)
	}
	return joined
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{handlers: out, onError: m.onError}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithGroup(name)
	}
	return &multiHandler{handlers: out, onError: m.onError}
}
