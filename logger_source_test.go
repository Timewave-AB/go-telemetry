package telemetry

import (
	"context"
	"runtime"
	"strings"
	"testing"
)

// A record's source must be the line that logged, not a frame inside the facade,
// so a handler with AddSource prints the caller's file and function.
func TestRecordSourceIsTheCaller(t *testing.T) {
	tr, h := newTestTracer()
	_, span := tr.Start(context.Background(), "boot")
	defer span.Span().End()
	ctx := context.Background()

	calls := map[string]func(){
		"Logger.Debug":              func() { span.logger.Debug("m") },
		"Logger.Verbose":            func() { span.logger.Verbose("m") },
		"Logger.Info":               func() { span.logger.Info("m") },
		"Logger.Warn":               func() { span.logger.Warn("m") },
		"Logger.Error":              func() { span.logger.Error("m") },
		"Logger.DebugContext":       func() { span.logger.DebugContext(ctx, "m") },
		"Logger.VerboseContext":     func() { span.logger.VerboseContext(ctx, "m") },
		"Logger.InfoContext":        func() { span.logger.InfoContext(ctx, "m") },
		"Logger.WarnContext":        func() { span.logger.WarnContext(ctx, "m") },
		"Logger.ErrorContext":       func() { span.logger.ErrorContext(ctx, "m") },
		"SpanLogger.Debug":          func() { span.Debug("m") },
		"SpanLogger.Verbose":        func() { span.Verbose("m") },
		"SpanLogger.Info":           func() { span.Info("m") },
		"SpanLogger.Warn":           func() { span.Warn("m") },
		"SpanLogger.Error":          func() { span.Error("m") },
		"SpanLogger.With().Info":    func() { span.With("k", "v").Info("m") },
		"Logger.With().InfoContext": func() { span.logger.With("k", "v").InfoContext(ctx, "m") },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			before := len(h.records())
			call()
			recs := h.records()
			if len(recs) != before+1 {
				t.Fatalf("expected one new record, got %d", len(recs)-before)
			}
			frame, _ := runtime.CallersFrames([]uintptr{recs[len(recs)-1].rec.PC}).Next()
			if !strings.HasSuffix(frame.File, "logger_source_test.go") ||
				!strings.Contains(frame.Function, "TestRecordSourceIsTheCaller") {
				t.Errorf("source = %s in %s, want the closure in logger_source_test.go", frame.Function, frame.File)
			}
		})
	}
}
