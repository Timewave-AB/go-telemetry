package core

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"time"
)

// valueForm says how a built-in format writes a value's text. Each format
// maps the three forms to its own syntax, so a kind is classified once, in
// valueText, for both.
type valueForm int

const (
	// formQuoted is any text: it may hold a separator, so both formats quote
	// it. It is the zero value, so a kind added later is quoted.
	formQuoted valueForm = iota
	// formBare is text that holds no separator but isn't a JSON literal: text
	// writes it bare, and JSON as a string.
	formBare
	// formLiteral is a number or a boolean that JSON has a literal for: both
	// formats write it bare.
	formLiteral
)

// valueText returns a value's text and the form to write it in.
func valueText(v slog.Value) (string, valueForm) {
	switch v.Kind() {
	case slog.KindInt64:
		return strconv.FormatInt(v.Int64(), 10), formLiteral
	case slog.KindUint64:
		return strconv.FormatUint(v.Uint64(), 10), formLiteral
	case slog.KindBool:
		return strconv.FormatBool(v.Bool()), formLiteral
	case slog.KindFloat64:
		f := v.Float64()
		text := strconv.FormatFloat(f, 'g', -1, 64)
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return text, formBare // JSON has no number for these
		}
		return text, formLiteral
	case slog.KindDuration:
		return v.Duration().String(), formBare
	case slog.KindTime:
		return v.Time().UTC().Format(time.RFC3339Nano), formBare
	case slog.KindString:
		return v.String(), formQuoted
	default:
		return fmt.Sprint(v.Any()), formQuoted
	}
}
