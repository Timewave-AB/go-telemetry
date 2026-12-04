package telemetry

import (
	"log/slog"
	"strconv"
	"testing"
)

// The README's "Log levels" table promises these numbers.
func TestLevelValuesMatchTheReadme(t *testing.T) {
	cases := []struct {
		name string
		got  slog.Level
		want int
	}{
		{"error", LevelError, 8},
		{"warn", LevelWarn, 4},
		{"info", LevelInfo, 0},
		{"verbose", LevelVerbose, -2},
		{"debug", LevelDebug, -4},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if int(c.got) != c.want {
				t.Errorf("level = %d, want %d", c.got, c.want)
			}
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	cases := []struct {
		in   string
		want slog.Level
	}{
		{"error", LevelError},
		{"ERROR", LevelError},
		{"Error", LevelError},
		{"warn", LevelWarn},
		{"warning", LevelWarn},
		{"WARNING", LevelWarn},
		{"info", LevelInfo},
		{"verbose", LevelVerbose},
		{"VERBOSE", LevelVerbose},
		{"debug", LevelDebug},
		{"", LevelInfo},
	}
	for _, c := range cases {
		t.Run("name "+strconv.Quote(c.in), func(t *testing.T) {
			got, err := parseLogLevel(c.in)
			if err != nil {
				t.Errorf("parseLogLevel: %v", err)
			}
			if got != c.want {
				t.Errorf("level = %d, want %d", got, c.want)
			}
		})
	}
}

func TestParseLogLevelRejectsUnknownNames(t *testing.T) {
	for _, in := range []string{"bogus", "   "} {
		t.Run("name "+strconv.Quote(in), func(t *testing.T) {
			if _, err := parseLogLevel(in); err == nil {
				t.Error("parseLogLevel returned no error")
			}
		})
	}
}

func TestLevelName(t *testing.T) {
	cases := map[slog.Level]string{
		LevelError:   "ERROR",
		LevelWarn:    "WARN",
		LevelInfo:    "INFO",
		LevelVerbose: "VERBOSE",
		LevelDebug:   "DEBUG",
	}
	for lvl, want := range cases {
		t.Run(want, func(t *testing.T) {
			if got := levelName(lvl); got != want {
				t.Errorf("levelName(%d) = %q, want %q", lvl, got, want)
			}
		})
	}
}
