package telemetry

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Tracer wraps an OTel trace.Tracer so that Start returns, alongside the
// child context, a *SpanLogger pre-bound to the new span. Logs written
// through that SpanLogger correlate to the span automatically.
type Tracer struct {
	tr     trace.Tracer
	logger *Logger
	prop   propagation.TextMapPropagator
}

func newTracer(tr trace.Tracer, logger *Logger, prop propagation.TextMapPropagator) *Tracer {
	return &Tracer{tr: tr, logger: logger, prop: prop}
}

// Start begins a new span and returns the child context and a
// *SpanLogger bound to it. End the span via spanLogger.Span().End().
func (t *Tracer) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, *SpanLogger) {
	ctx, span := t.tr.Start(ctx, name, opts...)
	return ctx, &SpanLogger{logger: t.logger, ctx: ctx, span: span}
}

// Extract reads incoming W3C trace-context (traceparent/tracestate) from
// carrier and returns a context whose active span context is the remote
// parent. Feed the result to Start so the service's span joins the
// caller's trace — e.g. a reverse-proxy's server span. A missing or
// invalid header leaves ctx unchanged, so Start opens a fresh root span;
// it never errors.
//
// Wrap an http.Header with propagation.HeaderCarrier:
//
//	ctx = tel.Tracer.Extract(ctx, propagation.HeaderCarrier(req.Header))
//	ctx, log := tel.Tracer.Start(ctx, "handle")
//	defer log.Span().End()
func (t *Tracer) Extract(ctx context.Context, carrier propagation.TextMapCarrier) context.Context {
	return t.prop.Extract(ctx, carrier)
}

// OTel returns the underlying trace.Tracer. Escape hatch for callers
// that need to hand the raw tracer to a library expecting it.
func (t *Tracer) OTel() trace.Tracer { return t.tr }

// SpanLogger is the bundle's [Logger] bound to the span that Tracer.Start
// opened: every record it logs carries that span's context. The built-in
// handlers and the OTLP export write the span's trace_id and span_id from it.
type SpanLogger struct {
	logger *Logger
	ctx    context.Context
	span   trace.Span
}

func (s *SpanLogger) Debug(msg string, args ...any) {
	s.logger.emit(s.ctx, 1, LevelDebug, msg, args)
}
func (s *SpanLogger) Verbose(msg string, args ...any) {
	s.logger.emit(s.ctx, 1, LevelVerbose, msg, args)
}
func (s *SpanLogger) Info(msg string, args ...any) {
	s.logger.emit(s.ctx, 1, LevelInfo, msg, args)
}
func (s *SpanLogger) Warn(msg string, args ...any) {
	s.logger.emit(s.ctx, 1, LevelWarn, msg, args)
}
func (s *SpanLogger) Error(msg string, args ...any) {
	s.logger.emit(s.ctx, 1, LevelError, msg, args)
}

// With returns a new SpanLogger bound to the same span whose every
// record carries the given attrs.
func (s *SpanLogger) With(args ...any) *SpanLogger {
	return &SpanLogger{logger: s.logger.With(args...), ctx: s.ctx, span: s.span}
}

// Span returns the underlying trace.Span. Use it to End the span,
// RecordError, SetAttributes, etc.
func (s *SpanLogger) Span() trace.Span { return s.span }

// Slog returns the underlying *slog.Logger. Note: callers passing this
// to libraries lose the span binding unless they also pass the ctx.
func (s *SpanLogger) Slog() *slog.Logger { return s.logger.Slog() }
