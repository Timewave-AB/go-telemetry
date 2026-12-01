package core

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// textHandler renders a slog.Record as a single human-readable line:
//
//	2026-05-24 14:02:11 [INFO] msg="..." key=value key2="value 2"
//
// Timestamps are always UTC. Attributes are sorted alphabetically per record.
// Groups become dotted key prefixes (group.subgroup.key).
type textHandler struct {
	level  slog.Level
	writer io.Writer
	mu     *sync.Mutex // never nil; shared across all derived handlers so writes don't interleave
	attrs  []groupedAttr
	groups []string
}

// newTextHandler is the only way to build a textHandler: it creates the mutex
// that every handler derived from this one shares.
func newTextHandler(level slog.Level, writer io.Writer) *textHandler {
	return &textHandler{level: level, writer: writer, mu: &sync.Mutex{}}
}

type groupedAttr struct {
	key   string // already group-prefixed
	value slog.Value
}

func (h *textHandler) Enabled(_ context.Context, lvl slog.Level) bool {
	return lvl >= h.level
}

func (h *textHandler) Handle(_ context.Context, r slog.Record) error {
	collected := make([]groupedAttr, 0, len(h.attrs)+r.NumAttrs())
	collected = append(collected, h.attrs...)
	r.Attrs(func(a slog.Attr) bool {
		collected = appendAttr(collected, h.groups, a)
		return true
	})
	sort.Slice(collected, func(i, j int) bool { return collected[i].key < collected[j].key })

	var b strings.Builder
	b.WriteString(r.Time.UTC().Format("2006-01-02 15:04:05"))
	b.WriteString(" [")
	b.WriteString(levelName(r.Level))
	b.WriteString(`] msg=`)
	writeValue(&b, slog.StringValue(r.Message))
	for _, a := range collected {
		b.WriteByte(' ')
		b.WriteString(a.key)
		b.WriteByte('=')
		writeValue(&b, a.value)
	}
	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.writer, b.String())
	return err
}

func (h *textHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	if len(attrs) == 0 {
		return h
	}
	out := h.clone()
	for _, a := range attrs {
		out.attrs = appendAttr(out.attrs, h.groups, a)
	}
	return out
}

func (h *textHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	out := h.clone()
	out.groups = append(append([]string{}, h.groups...), name)
	return out
}

func (h *textHandler) clone() *textHandler {
	return &textHandler{
		level:  h.level,
		writer: h.writer,
		mu:     h.mu,
		attrs:  append([]groupedAttr{}, h.attrs...),
		groups: append([]string{}, h.groups...),
	}
}

// appendAttr flattens groups into dotted prefixes and skips empty/zero attrs.
func appendAttr(dst []groupedAttr, groups []string, a slog.Attr) []groupedAttr {
	if a.Equal(slog.Attr{}) {
		return dst
	}
	if a.Value.Kind() == slog.KindGroup {
		// Copy: groups may be h.groups, which concurrent Handle calls share and
		// which can have spare capacity that an append would write into.
		nested := append(append([]string{}, groups...), a.Key)
		for _, sub := range a.Value.Group() {
			dst = appendAttr(dst, nested, sub)
		}
		return dst
	}
	key := a.Key
	if len(groups) > 0 {
		key = strings.Join(groups, ".") + "." + a.Key
	}
	return append(dst, groupedAttr{key: key, value: a.Value.Resolve()})
}

// writeValue writes a value so it can never run into the next field. Only kinds
// whose rendering cannot contain a separator go out bare; everything else is
// quoted, which keeps a kind added later safe without revisiting this.
func writeValue(b *strings.Builder, v slog.Value) {
	switch v.Kind() {
	case slog.KindInt64:
		b.WriteString(strconv.FormatInt(v.Int64(), 10))
	case slog.KindUint64:
		b.WriteString(strconv.FormatUint(v.Uint64(), 10))
	case slog.KindBool:
		b.WriteString(strconv.FormatBool(v.Bool()))
	case slog.KindFloat64:
		b.WriteString(strconv.FormatFloat(v.Float64(), 'g', -1, 64))
	case slog.KindDuration:
		b.WriteString(v.Duration().String())
	case slog.KindTime:
		b.WriteString(v.Time().UTC().Format(time.RFC3339Nano))
	case slog.KindString:
		b.WriteString(strconv.Quote(v.String()))
	default:
		b.WriteString(strconv.Quote(fmt.Sprint(v.Any())))
	}
}
