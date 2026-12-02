package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"strconv"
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

// writeJSONValue writes numbers and booleans as JSON's own, and every other
// kind as a string holding what writeValue writes, without its quoting.
func writeJSONValue(b *strings.Builder, v slog.Value) {
	switch v.Kind() {
	case slog.KindInt64:
		b.WriteString(strconv.FormatInt(v.Int64(), 10))
	case slog.KindUint64:
		b.WriteString(strconv.FormatUint(v.Uint64(), 10))
	case slog.KindBool:
		b.WriteString(strconv.FormatBool(v.Bool()))
	case slog.KindFloat64:
		f := v.Float64()
		text := strconv.FormatFloat(f, 'g', -1, 64)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			writeJSONString(b, text) // JSON has no number for these
			return
		}
		b.WriteString(text)
	case slog.KindDuration:
		writeJSONString(b, v.Duration().String())
	case slog.KindTime:
		writeJSONString(b, v.Time().UTC().Format(time.RFC3339Nano))
	case slog.KindString:
		writeJSONString(b, v.String())
	default:
		writeJSONString(b, fmt.Sprint(v.Any()))
	}
}

func writeJSONString(b *strings.Builder, s string) {
	var encoded bytes.Buffer
	enc := json.NewEncoder(&encoded)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s) // a string always encodes; invalid UTF-8 becomes U+FFFD
	// Encode ends with a newline, which would end the log line early.
	b.Write(bytes.TrimSuffix(encoded.Bytes(), []byte("\n")))
}
