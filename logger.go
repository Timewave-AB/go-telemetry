package telemetry

import (
	"context"
	"log/slog"
	"runtime"
	"time"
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
	l.emit(context.Background(), 0, LevelDebug, msg, args)
}
func (l *Logger) Verbose(msg string, args ...any) {
	l.emit(context.Background(), 0, LevelVerbose, msg, args)
}
func (l *Logger) Info(msg string, args ...any) {
	l.emit(context.Background(), 0, LevelInfo, msg, args)
}
func (l *Logger) Warn(msg string, args ...any) {
	l.emit(context.Background(), 0, LevelWarn, msg, args)
}
func (l *Logger) Error(msg string, args ...any) {
	l.emit(context.Background(), 0, LevelError, msg, args)
}

// DebugContext logs at debug level with ctx, so the record correlates to the span in it.
func (l *Logger) DebugContext(ctx context.Context, msg string, args ...any) {
	l.emit(ctx, 0, LevelDebug, msg, args)
}

// VerboseContext logs at verbose level with ctx, so the record correlates to the span in it.
func (l *Logger) VerboseContext(ctx context.Context, msg string, args ...any) {
	l.emit(ctx, 0, LevelVerbose, msg, args)
}

// InfoContext logs at info level with ctx, so the record correlates to the span in it.
func (l *Logger) InfoContext(ctx context.Context, msg string, args ...any) {
	l.emit(ctx, 0, LevelInfo, msg, args)
}

// WarnContext logs at warn level with ctx, so the record correlates to the span in it.
func (l *Logger) WarnContext(ctx context.Context, msg string, args ...any) {
	l.emit(ctx, 0, LevelWarn, msg, args)
}

// ErrorContext logs at error level with ctx, so the record correlates to the span in it.
func (l *Logger) ErrorContext(ctx context.Context, msg string, args ...any) {
	l.emit(ctx, 0, LevelError, msg, args)
}

// emit builds the record as slog.Logger.Log does, except that its source is the
// caller of the public method that called emit, so a handler with AddSource
// names the line that logged. extra counts the wrapper frames between that
// method and the caller, such as SpanLogger's.
func (l *Logger) emit(ctx context.Context, extra int, level slog.Level, msg string, args []any) {
	if !l.log.Enabled(ctx, level) {
		return
	}
	var pcs [1]uintptr
	// Skip runtime.Callers, emit and the public method.
	runtime.Callers(3+extra, pcs[:])
	r := slog.NewRecord(time.Now(), level, msg, pcs[0])
	r.Add(args...)
	_ = l.log.Handler().Handle(ctx, r)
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
