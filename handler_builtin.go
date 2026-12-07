package telemetry

import (
	"context"
	"io"
	"log/slog"
	"sort"
	"strings"
	"sync"

	"go.opentelemetry.io/otel/trace"
)

// builtinHandler writes each record as one line in a built-in format. It
// enables every level: in a bundle, multiHandler applies the levelGate before it.
type builtinHandler struct {
	writer io.Writer
	render func(b *strings.Builder, r slog.Record, attrs []groupedAttr)
	mu     *sync.Mutex // never nil; shared across all derived handlers so writes don't interleave
	attrs  []groupedAttr
	prefix string // the open groups, each followed by a dot
}

// newBuiltinHandler builds a root builtinHandler. A struct literal would leave
// mu nil, and Handle would panic on it.
func newBuiltinHandler(writer io.Writer, render func(*strings.Builder, slog.Record, []groupedAttr)) *builtinHandler {
	return &builtinHandler{writer: writer, render: render, mu: &sync.Mutex{}}
}

type groupedAttr struct {
	key   string // already group-prefixed
	value slog.Value
}

func (h *builtinHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *builtinHandler) Handle(ctx context.Context, r slog.Record) error {
	line := h.line(trace.SpanContextFromContext(ctx), r)
	h.mu.Lock() // held across the write: a stalled writer stalls every goroutine logging to it
	defer h.mu.Unlock()
	_, err := io.WriteString(h.writer, line)
	return err
}

// line renders r as one line, with its attributes sorted by key and the span
// IDs of sc among them when sc is valid.
func (h *builtinHandler) line(sc trace.SpanContext, r slog.Record) string {
	// The IDs take no group prefix: they name the record's span, not a value
	// the caller grouped.
	var ids []groupedAttr
	if sc.IsValid() {
		ids = []groupedAttr{
			{key: "span_id", value: slog.StringValue(sc.SpanID().String())},
			{key: "trace_id", value: slog.StringValue(sc.TraceID().String())},
		}
	}
	collected := make([]groupedAttr, 0, len(h.attrs)+r.NumAttrs()+len(ids))
	collected = append(collected, h.attrs...)
	r.Attrs(func(a slog.Attr) bool {
		collected = appendAttr(collected, h.prefix, a)
		return true
	})
	collected = append(collected, ids...)
	sort.SliceStable(collected, func(i, j int) bool { return collected[i].key < collected[j].key })

	var b strings.Builder
	h.render(&b, r, collected)
	b.WriteByte('\n')
	return b.String()
}

func (h *builtinHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	out := h.clone()
	for _, a := range attrs {
		out.attrs = appendAttr(out.attrs, h.prefix, a)
	}
	return out
}

func (h *builtinHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	out := h.clone()
	out.prefix = h.prefix + name + "."
	return out
}

func (h *builtinHandler) clone() *builtinHandler {
	return &builtinHandler{
		writer: h.writer,
		render: h.render,
		mu:     h.mu,
		attrs:  append([]groupedAttr{}, h.attrs...),
		prefix: h.prefix,
	}
}

// appendAttr flattens groups into dotted prefixes and skips empty/zero attrs.
func appendAttr(dst []groupedAttr, prefix string, a slog.Attr) []groupedAttr {
	a.Value = a.Value.Resolve() // first: a LogValuer may return a group
	if a.Equal(slog.Attr{}) {
		return dst
	}
	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" { // slog inlines a group without a key
			prefix += a.Key + "."
		}
		for _, sub := range a.Value.Group() {
			dst = appendAttr(dst, prefix, sub)
		}
		return dst
	}
	return append(dst, groupedAttr{key: prefix + a.Key, value: a.Value})
}
