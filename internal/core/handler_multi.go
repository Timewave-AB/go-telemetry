package core

import (
	"context"
	"errors"
	"log/slog"
	"sync/atomic"
)

// multiHandler fans a record at or above level out to all child handlers.
// Errors are joined, never short-circuited: one failing handler must not
// suppress the others.
type multiHandler struct {
	level    slog.Level // Options.Level, the gate in front of every handler
	handlers []slog.Handler
	reporter *errorReporter // nil when Options.OnError is unset
}

// errorReporter is the one caller of Options.OnError. It serves the SDK's
// error handler, and a bundle's logger with every logger derived from it.
//
// running guards one loop: onError logs through the bundle, that log call
// fails, and its write error calls onError again. Only writeError, on the
// logging goroutine, can recurse that way, so only it drops. sdkError never
// does: the SDK reports each error once and has no guard of its own, and the
// bundle's batching providers report on SDK goroutines, never inside onError.
// A provider the caller built with a simple span processor does report inside
// onError; Options.OnError documents that limit.
type errorReporter struct {
	onError func(error)
	running atomic.Int32 // the onError calls in progress, on any goroutine
}

// sdkError hands onError an error from the OTel SDK.
func (r *errorReporter) sdkError(err error) {
	r.running.Add(1)
	defer r.running.Add(-1)
	r.onError(err)
}

// writeError hands onError a log call's write errors, which slog would
// otherwise discard. While any onError call runs, the error is dropped: a
// write error from an unrelated goroutine is lost too, as running can't tell
// which goroutine called onError.
func (r *errorReporter) writeError(err error) {
	if r == nil || err == nil {
		return
	}
	defer r.running.Add(-1)
	if r.running.Add(1) > 1 {
		return
	}
	r.onError(err)
}

func (m *multiHandler) Enabled(ctx context.Context, lvl slog.Level) bool {
	if lvl < m.level {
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
	if r.Level < m.level {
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
	m.reporter.writeError(joined)
	return joined
}

func (m *multiHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithAttrs(attrs)
	}
	return &multiHandler{level: m.level, handlers: out, reporter: m.reporter}
}

func (m *multiHandler) WithGroup(name string) slog.Handler {
	out := make([]slog.Handler, len(m.handlers))
	for i, h := range m.handlers {
		out[i] = h.WithGroup(name)
	}
	return &multiHandler{level: m.level, handlers: out, reporter: m.reporter}
}
