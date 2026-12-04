package telemetry

import (
	"context"
	"log/slog"
)

// Logger is a thin facade over *slog.Logger. It is the top-level logger
// returned as Telemetry.Logger. Debug, Verbose, Info, Warn and Error emit
// with context.Background(); the *Context variants emit with the ctx you pass.
//
// To correlate to a span, either pass a ctx that holds it to a *Context
// method, or use Tracer.Start, which returns a [SpanLogger] bound to the
// new span's context.
//
// Use Slog() to reach the underlying *slog.Logger when interfacing with
// libraries that expect stdlib slog.
type Logger struct {
	log *slog.Logger
}

func newLogger(log *slog.Logger) *Logger {
	return &Logger{log: log}
}

func (l *Logger) Debug(msg string, args ...any) {
	l.DebugContext(context.Background(), msg, args...)
}
func (l *Logger) Verbose(msg string, args ...any) {
	l.VerboseContext(context.Background(), msg, args...)
}
func (l *Logger) Info(msg string, args ...any) {
	l.InfoContext(context.Background(), msg, args...)
}
func (l *Logger) Warn(msg string, args ...any) {
	l.WarnContext(context.Background(), msg, args...)
}
func (l *Logger) Error(msg string, args ...any) {
	l.ErrorContext(context.Background(), msg, args...)
}

// DebugContext logs at debug level with ctx, so the record correlates to the span in it.
func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.log.DebugContext(ctx, msg, args...)
}

// VerboseContext logs at verbose level with ctx, so the record correlates to the span in it.
func (l *Logger) VerboseContext(ctx context.Context, msg string, args ...any) {
	l.log.Log(ctx, LevelVerbose, msg, args...)
}

// InfoContext logs at info level with ctx, so the record correlates to the span in it.
func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.log.InfoContext(ctx, msg, args...)
}

// WarnContext logs at warn level with ctx, so the record correlates to the span in it.
func (l *Logger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.log.WarnContext(ctx, msg, args...)
}

// ErrorContext logs at error level with ctx, so the record correlates to the span in it.
func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...any) {
	l.log.ErrorContext(ctx, msg, args...)
}

// With returns a new *Logger whose every record carries the given attrs.
func (l *Logger) With(args ...any) *Logger {
	return &Logger{log: l.log.With(args...)}
}

// Slog returns the underlying *slog.Logger. Escape hatch for libraries
// that take a stdlib logger directly.
func (l *Logger) Slog() *slog.Logger {
	return l.log
}
