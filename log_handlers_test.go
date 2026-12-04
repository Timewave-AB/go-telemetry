package telemetry

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
)

func TestInitWithoutLogHandlersWritesPlainTextToStdout(t *testing.T) {
	var stdout bytes.Buffer
	tel, err := initWith(context.Background(), baseOpts(), &stdout, hostAndProcess()...)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	tel.Logger.Info("hello", "n", 1)
	_ = tel.Shutdown(context.Background())

	if got := stdout.String(); !strings.HasSuffix(got, ` [INFO] msg="hello" n=1`+"\n") {
		t.Errorf("stdout = %q, want the plain-text line", got)
	}
}

func TestLogHandlersReplaceStdout(t *testing.T) {
	var stdout, text, jsonOut bytes.Buffer
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{NewTextHandler(&text), NewJSONHandler(&jsonOut)}
	tel, err := initWith(context.Background(), opts, &stdout, hostAndProcess()...)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	tel.Logger.With("svc", "a").Info("hello", "n", 1)
	_ = tel.Shutdown(context.Background())

	if got := stdout.String(); got != "" {
		t.Errorf("stdout = %q, want nothing once LogHandlers is set", got)
	}
	if got := text.String(); !strings.HasSuffix(got, ` [INFO] msg="hello" n=1 svc="a"`+"\n") {
		t.Errorf("text handler got %q", got)
	}
	if got := jsonOut.String(); !strings.HasSuffix(got, `,"level":"INFO","msg":"hello","n":1,"svc":"a"}`+"\n") {
		t.Errorf("JSON handler got %q", got)
	}
}

func TestLevelGatesEveryLogHandler(t *testing.T) {
	var builtIn bytes.Buffer
	custom := &recordingHandler{enabled: true, level: LevelDebug}
	opts := baseOpts()
	opts.Level = "warn"
	opts.LogHandlers = []slog.Handler{NewJSONHandler(&builtIn), custom}
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Info("below")
	tel.Logger.Warn("at")

	if got := strings.Count(builtIn.String(), "\n"); got != 1 {
		t.Errorf("built-in handler wrote %d lines, want 1: %q", got, builtIn.String())
	}
	if len(custom.handled) != 1 || custom.handled[0].Message != "at" {
		t.Errorf("custom handler got %d records, want only \"at\"", len(custom.handled))
	}
}

func TestFailingLogHandlerDoesNotStopTheOthers(t *testing.T) {
	boom := errors.New("boom")
	failing := &recordingHandler{enabled: true, handleErr: boom}
	var after bytes.Buffer
	var got []error
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{failing, NewTextHandler(&after)}
	opts.OnError = func(err error) { got = append(got, err) }
	defer restoreDefaultOtelErrorHandler()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Info("still written")

	if !strings.Contains(after.String(), `msg="still written"`) {
		t.Errorf("the handler after the failing one got %q", after.String())
	}
	if len(got) != 1 || !errors.Is(got[0], boom) {
		t.Errorf("OnError got %v, want the failing handler's error once", got)
	}
}

func TestInitRejectsNilLogHandler(t *testing.T) {
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{NewTextHandler(&bytes.Buffer{}), nil}
	_, err := Init(context.Background(), opts)
	if err == nil || !strings.Contains(err.Error(), "LogHandlers[1]") {
		t.Errorf("Init error = %v, want one naming LogHandlers[1]", err)
	}
}

func TestLogHandlersKeepTheOTLPExport(t *testing.T) {
	var text bytes.Buffer
	exp := &fakeLogExporter{}
	opts := baseOpts()
	opts.LogExporter = exp
	opts.LogHandlers = []slog.Handler{NewTextHandler(&text)}
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	tel.Logger.Info("both")
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if !strings.Contains(text.String(), `msg="both"`) {
		t.Errorf("text handler got %q", text.String())
	}
	if exp.n != 1 {
		t.Errorf("exporter got %d records, want 1", exp.n)
	}
}
