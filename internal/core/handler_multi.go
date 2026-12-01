package core

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
)

// multiHandler fans a record out to all child handlers. Errors are joined,
// never short-circuited: a failing OTLP exporter must not suppress stdout.
type multiHandler struct {
	handlers []slog.Handler
	reporter *errorReporter // nil when Options.OnError is unset
}

// errorReporter hands each log call's write errors to Options.OnError,
// which slog would otherwise discard. One reporter serves a bundle's logger
// and every logger derived from it.
type errorReporter struct {
	onError func(error)
	busy    atomic.Bool
}

// report calls onError on the logging goroutine. While one call runs, an
// error from any other log call is dropped: that lets onError log through
// its own bundle without recursing when that log call fails too.
func (r *errorReporter) report(err error) {
	if r == nil || err == nil || !r.busy.CompareAndSwap(false, true) {
		return
	}
	defer r.busy.Store(false)
	r.onError(err)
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
	m.reporter.report(joined)
	return joined
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{handlers: out, reporter: m.reporter}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithGroup(name)
	}
	return &multiHandler{handlers: out, reporter: m.reporter}
}
