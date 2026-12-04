package telemetry

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"time"
)

// NewJSONHandler returns the built-in JSON handler, which writes each record
// to w as one JSON object on a line:
//
//	{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"...","key":"value"}
//
// time, level and msg come first, then the attributes that NewTextHandler
// writes, under the same keys and in the same order. time keeps the
// fraction of a second, up to nine digits, without trailing zeros.
func NewJSONHandler(w io.Writer) slog.Handler {
	return newBuiltinHandler(w, renderJSON)
}

func renderJSON(b *strings.Builder, r slog.Record, attrs []groupedAttr) {
	b.WriteByte('{')
	if !r.Time.IsZero() { // slog's contract: a zero time is left out
		b.WriteString(`"time":`)
		writeJSONString(b, r.Time.UTC().Format(time.RFC3339Nano))
		b.WriteByte(',')
	}
	b.WriteString(`"level":`)
	writeJSONString(b, levelName(r.Level))
	b.WriteString(`,"msg":`)
	writeJSONString(b, r.Message)
	for _, a := range attrs {
		b.WriteByte(',')
		writeJSONString(b, a.key)
		b.WriteByte(':')
		writeJSONValue(b, a.value)
	}
	b.WriteByte('}')
}

// writeJSONValue writes a formLiteral value as JSON's own literal, and every
// other value as a string.
func writeJSONValue(b *strings.Builder, v slog.Value) {
	text, form := valueText(v)
	if form == formLiteral {
		b.WriteString(text)
		return
	}
	writeJSONString(b, text)
}

func writeJSONString(b *strings.Builder, s string) {
	var encoded bytes.Buffer
	enc := json.NewEncoder(&encoded)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes; invalid UTF-8 becomes U+FFFD
	// Encode ends with a newline, which would end the log line early.
	b.Write(bytes.TrimSuffix(encoded.Bytes(), []byte("\n")))
}
