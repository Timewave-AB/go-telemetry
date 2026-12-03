package core

import (
	"log/slog"
	"testing"
)

func TestLevelOrdering(t *testing.T) {
	// slog convention: higher = more important.
	// Verbose must sit between Debug and Info.
	if !(LevelDebug < LevelVerbose && LevelVerbose < LevelInfo && LevelInfo < LevelWarn && LevelWarn < LevelError) {
		t.Fatalf("levels not strictly ordered: debug=%d verbose=%d info=%d warn=%d error=%d",
			LevelDebug, LevelVerbose, LevelInfo, LevelWarn, LevelError)
	}
}

func TestLevelExactValues(t *testing.T) {
	cases := map[string]struct {
		got, want slog.Level
	}{
		"Error":   {LevelError, slog.LevelError},  // 8
		"Warn":    {LevelWarn, slog.LevelWarn},    // 4
		"Info":    {LevelInfo, slog.LevelInfo},    // 0
		"Verbose": {LevelVerbose, slog.Level(-2)}, // -2
		"Debug":   {LevelDebug, slog.LevelDebug},  // -4
	}
	for name, c := range cases {
		if c.got != c.want {
			t.Errorf("%s = %d, want %d", name, c.got, c.want)
		}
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
		got, err := parseLogLevel(c.in)
		if err != nil {
			t.Errorf("parseLogLevel(%q): %v", c.in, err)
		}
		if got != c.want {
			t.Errorf("parseLogLevel(%q) level = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseLogLevelRejectsUnknownNames(t *testing.T) {
	for _, in := range []string{"bogus", "   "} {
		if _, err := parseLogLevel(in); err == nil {
			t.Errorf("parseLogLevel(%q) returned no error", in)
		}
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
		if got := levelName(lvl); got != want {
			t.Errorf("levelName(%d) = %q, want %q", lvl, got, want)
		}
	}
}
