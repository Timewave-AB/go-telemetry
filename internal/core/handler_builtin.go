package core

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
// enables every level: multiHandler applies Options.Level before it.
type builtinHandler struct {
	writer io.Writer
	render func(b *strings.Builder, r slog.Record, attrs []groupedAttr)
	mu     *sync.Mutex // never nil; shared across all derived handlers so writes don't interleave
	attrs  []groupedAttr
	groups []string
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
	// The IDs take no group prefix: they name the record's span, not a value
	// the caller grouped.
	var ids []groupedAttr
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		ids = []groupedAttr{
			{key: "span_id", value: slog.StringValue(sc.SpanID().String())},
			{key: "trace_id", value: slog.StringValue(sc.TraceID().String())},
		}
	}
	collected := make([]groupedAttr, 0, len(h.attrs)+r.NumAttrs()+len(ids))
	collected = append(collected, h.attrs...)
	r.Attrs(func(a slog.Attr) bool {
		collected = appendAttr(collected, h.groups, a)
		return true
	})
	collected = append(collected, ids...)
	sort.SliceStable(collected, func(i, j int) bool { return collected[i].key < collected[j].key })

	var b strings.Builder
	h.render(&b, r, collected)
	b.WriteByte('\n')

	h.mu.Lock() // held across the write: a stalled writer stalls every goroutine logging to it
	defer h.mu.Unlock()
	_, err := io.WriteString(h.writer, b.String())
	return err
}

func (h *builtinHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	out := h.clone()
	for _, a := range attrs {
		out.attrs = appendAttr(out.attrs, h.groups, a)
	}
	return out
}

func (h *builtinHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	out := h.clone()
	out.groups = append(append([]string{}, h.groups...), name)
	return out
}

func (h *builtinHandler) clone() *builtinHandler {
	return &builtinHandler{
		writer: h.writer,
		render: h.render,
		mu:     h.mu,
		attrs:  append([]groupedAttr{}, h.attrs...),
		groups: append([]string{}, h.groups...),
	}
}

// appendAttr flattens groups into dotted prefixes and skips empty/zero attrs.
func appendAttr(dst []groupedAttr, groups []string, a slog.Attr) []groupedAttr {
	a.Value = a.Value.Resolve() // first: a LogValuer may return a group
	if a.Equal(slog.Attr{}) {
		return dst
	}
	if a.Value.Kind() == slog.KindGroup {
		// Copy: groups may be h.groups, which concurrent Handle calls share and
		// which can have spare capacity that an append would write into.
		nested := append([]string{}, groups...)
		if a.Key != "" { // slog inlines a group without a key
			nested = append(nested, a.Key)
		}
		for _, sub := range a.Value.Group() {
			dst = appendAttr(dst, nested, sub)
		}
		return dst
	}
	key := a.Key
	if len(groups) > 0 {
		key = strings.Join(groups, ".") + "." + a.Key
	}
	return append(dst, groupedAttr{key: key, value: a.Value})
}
