package telemetry

import (
	"io"
	"log/slog"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"
)

// keysOnly renders only the keys, in the order line hands them over.
func keysOnly(b *strings.Builder, _ slog.Record, attrs []groupedAttr) {
	for _, a := range attrs {
		b.WriteString(a.key + " ")
	}
}

func TestLineSortsKeysAndLeavesSpanIDsOutsideGroups(t *testing.T) {
	h := newBuiltinHandler(io.Discard, keysOnly).
		WithAttrs([]slog.Attr{slog.Int("zeta", 1)}).
		WithGroup("req").(*builtinHandler)
	r := slog.NewRecord(fixedTime, LevelInfo, "m", 0)
	r.AddAttrs(slog.Int("b", 1), slog.Int("a", 2), slog.Int("a", 3))

	cases := []struct {
		name string
		sc   trace.SpanContext
		want string
	}{
		{"in a span", trace.SpanContextFromContext(spanCtx(t)), "req.a req.a req.b span_id trace_id zeta \n"},
		{"outside a span", trace.SpanContext{}, "req.a req.a req.b zeta \n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := h.line(c.sc, r); got != c.want {
				t.Errorf("line = %q, want %q", got, c.want)
			}
		})
	}
}

func TestLineKeepsAttrsWithOneKeyInTheOrderLogged(t *testing.T) {
	h := newBuiltinHandler(io.Discard, renderText)
	r := slog.NewRecord(fixedTime, LevelInfo, "m", 0)
	r.AddAttrs(slog.Int("a", 2), slog.Int("a", 1))
	want := `2026-05-24T14:02:11Z [INFO] msg="m" a=2 a=1` + "\n"
	if got := h.line(trace.SpanContext{}, r); got != want {
		t.Errorf("line = %q, want %q", got, want)
	}
}
