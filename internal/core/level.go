package core

import (
	"fmt"
	"log/slog"
	"strings"
)

// slog convention: higher value = more important.
const (
	LevelDebug   = slog.LevelDebug // -4
	LevelVerbose = slog.Level(-2)
	LevelInfo    = slog.LevelInfo  // 0
	LevelWarn    = slog.LevelWarn  // 4
	LevelError   = slog.LevelError // 8
)

// parseLogLevel maps a case-insensitive name to its level. Empty means info.
func parseLogLevel(s string) (slog.Level, error) {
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
