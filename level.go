package telemetry

import (
	"fmt"
	"log/slog"
	"strings"

	logsapi "go.opentelemetry.io/otel/log"
)

// The five log levels, as slog orders them: a higher value is more important.
const (
	LevelDebug   = slog.LevelDebug // -4
	LevelVerbose = slog.Level(-2)
	LevelInfo    = slog.LevelInfo  // 0
	LevelWarn    = slog.LevelWarn  // 4
	LevelError   = slog.LevelError // 8
)

// levelGate is Options.Level: a record below it is not logged. It is the one
// rule for that, and two places apply it, since records arrive on two paths:
//
//   - multiHandler applies it to every record logged through the bundle's
//     Logger, in front of all outputs. The built-in handlers behind it enable
//     every level for that reason.
//   - levelProcessor applies it again in front of the OTLP export. A caller
//     reaches the logger provider past multiHandler, through
//     Telemetry.OTel().LoggerProvider, and such a record meets only this gate.
//
// The zero value passes info and above.
type levelGate slog.Level

// passes reports whether a record logged at lvl is kept.
func (g levelGate) passes(lvl slog.Level) bool {
	return lvl >= slog.Level(g)
}

// passesSeverity reports whether a record with an OTel severity is kept. An
// unset severity passes: the SDK documents it as indeterminate, so the gate
// can't tell that the record is below the level.
func (g levelGate) passesSeverity(sev logsapi.Severity) bool {
	// The otelslog bridge stamps a slog level onto a record as a severity at
	// this offset, so the gate must use the same one.
	// TestOTLPExportShipsExactSeveritiesPerLevel fails if the bridge's offset moves.
	const bridgeOffset = slog.Level(logsapi.SeverityDebug) - slog.LevelDebug

	return sev == logsapi.SeverityUndefined || sev >= logsapi.Severity(slog.Level(g)+bridgeOffset)
}

// ParseLevel maps a level name to its level by the rules Init applies to
// Options.Level: any letter case, "warning" for "warn", and empty for "info".
// It lets a program check a name of its own, such as one read from LOG_LEVEL.
func ParseLevel(s string) (slog.Level, error) {
	switch strings.ToLower(s) {
	case "error":
		return LevelError, nil
	case "warn", "warning":
		return LevelWarn, nil
	case "", "info":
		return LevelInfo, nil
	case "verbose":
		return LevelVerbose, nil
	case "debug":
		return LevelDebug, nil
	default:
		return 0, fmt.Errorf("telemetry: unknown Level %q; use error, warn, info, verbose or debug", s)
	}
}

func levelName(lvl slog.Level) string {
	switch lvl {
	case LevelError:
		return "ERROR"
	case LevelWarn:
		return "WARN"
	case LevelInfo:
		return "INFO"
	case LevelVerbose:
		return "VERBOSE"
	case LevelDebug:
		return "DEBUG"
	default:
		return lvl.String()
	}
}
