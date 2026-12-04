package telemetry

import (
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"time"
)

// valueForm says how the two built-in formats, text and JSON, write a value.
// Each format maps the three forms to its own syntax, so valueText classifies
// a kind once for both.
type valueForm int

const (
	// formQuoted is a value that may hold a separator, so both formats quote
	// it. valueText gives it to every kind it doesn't name, so a kind added
	// later is quoted.
	formQuoted valueForm = iota
	// formBare is a value that holds no separator but isn't a JSON literal:
	// the text format writes it bare, and JSON as a string.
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
