package core

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// NewTextHandler returns the built-in plain-text handler, which writes each
// record to w as a single human-readable line:
//
//	2026-05-24 14:02:11 [INFO] msg="..." key=value key2="value 2"
//
// Timestamps are always UTC. Attributes are sorted alphabetically per record.
// Groups become dotted key prefixes (group.subgroup.key). A record whose
// context holds a valid span carries span_id and trace_id among the attributes.
// A key that could forge a field or a line, such as one holding a space or a
// newline, is quoted like a value.
func NewTextHandler(w io.Writer) slog.Handler {
	return newBuiltinHandler(w, renderText)
}

func renderText(b *strings.Builder, r slog.Record, attrs []groupedAttr) {
	if !r.Time.IsZero() { // slog's contract: a zero time is left out
		b.WriteString(r.Time.UTC().Format("2006-01-02 15:04:05"))
		b.WriteByte(' ')
	}
	b.WriteByte('[')
	b.WriteString(levelName(r.Level))
	b.WriteString(`] msg=`)
	writeValue(b, slog.StringValue(r.Message))
	for _, a := range attrs {
		b.WriteByte(' ')
		writeKey(b, a.key)
		b.WriteByte('=')
		writeValue(b, a.value)
	}
}

// writeKey writes a key bare unless it could forge a field or a line: it is
// quoted like a value when it is empty, is not valid UTF-8, or holds a space,
// `=`, `"` or a character that strconv.IsPrint rejects, such as a newline.
func writeKey(b *strings.Builder, key string) {
	if key != "" && utf8.ValidString(key) && !strings.ContainsFunc(key, isUnsafeKeyRune) {
		b.WriteString(key)
		return
	}
	b.WriteString(strconv.Quote(key))
}

func isUnsafeKeyRune(r rune) bool {
	return r == ' ' || r == '=' || r == '"' || !strconv.IsPrint(r)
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
