package telemetry

import (
	"context"
	"runtime"
	"strings"
	"testing"
)

// here returns the line of its caller.
func here() int {
	_, _, line, _ := runtime.Caller(1)
	return line
}

// A record's source must be the line that logged, not a frame inside the facade,
// so a handler with AddSource prints the caller's file and function.
func TestRecordSourceIsTheCaller(t *testing.T) {
	tr, h := newTestTracer()
	_, span := tr.Start(context.Background(), "boot")
	defer span.Span().End()
	ctx := context.Background()

	calls := map[string]func(line *int){
		"Logger.Debug":              func(line *int) { *line = here(); span.logger.Debug("m") },
		"Logger.Verbose":            func(line *int) { *line = here(); span.logger.Verbose("m") },
		"Logger.Info":               func(line *int) { *line = here(); span.logger.Info("m") },
		"Logger.Warn":               func(line *int) { *line = here(); span.logger.Warn("m") },
		"Logger.Error":              func(line *int) { *line = here(); span.logger.Error("m") },
		"Logger.DebugContext":       func(line *int) { *line = here(); span.logger.DebugContext(ctx, "m") },
		"Logger.VerboseContext":     func(line *int) { *line = here(); span.logger.VerboseContext(ctx, "m") },
		"Logger.InfoContext":        func(line *int) { *line = here(); span.logger.InfoContext(ctx, "m") },
		"Logger.WarnContext":        func(line *int) { *line = here(); span.logger.WarnContext(ctx, "m") },
		"Logger.ErrorContext":       func(line *int) { *line = here(); span.logger.ErrorContext(ctx, "m") },
		"SpanLogger.Debug":          func(line *int) { *line = here(); span.Debug("m") },
		"SpanLogger.Verbose":        func(line *int) { *line = here(); span.Verbose("m") },
		"SpanLogger.Info":           func(line *int) { *line = here(); span.Info("m") },
		"SpanLogger.Warn":           func(line *int) { *line = here(); span.Warn("m") },
		"SpanLogger.Error":          func(line *int) { *line = here(); span.Error("m") },
		"SpanLogger.With().Info":    func(line *int) { *line = here(); span.With("k", "v").Info("m") },
		"Logger.With().InfoContext": func(line *int) { *line = here(); span.logger.With("k", "v").InfoContext(ctx, "m") },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			before := len(h.records())
			var line int
			call(&line)
			recs := h.records()
			if len(recs) != before+1 {
				t.Fatalf("expected one new record, got %d", len(recs)-before)
			}
			frame, _ := runtime.CallersFrames([]uintptr{recs[len(recs)-1].rec.PC}).Next()
			if !strings.HasSuffix(frame.File, "logger_source_test.go") || frame.Line != line {
				t.Errorf("source = %s:%d, want logger_source_test.go:%d, the line of the log call", frame.File, frame.Line, line)
			}
		})
	}
}

// slog puts context.Background() in place of a nil ctx, and a handler may read the ctx.
func TestLoggerReadsANilCtxAsBackground(t *testing.T) {
	tr, h := newTestTracer()
	_, span := tr.Start(context.Background(), "boot")
	defer span.Span().End()
	var nilCtx context.Context

	span.logger.InfoContext(nilCtx, "m")

	recs := h.records()
	if len(recs) != 1 || recs[0].ctx == nil {
		t.Fatalf("records = %v, want one record with a non-nil ctx", recs)
	}
}
