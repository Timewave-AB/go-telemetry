package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
)

// failingWriter fails every write, as a closed file or a full disk does.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }

func failingLogs() []slog.Handler {
	return []slog.Handler{NewTextHandler(failingWriter{})}
}

func TestLogWriteErrorReachesOnErrorWithoutOTLP(t *testing.T) {
	var got []error
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) { got = append(got, err) }
	defer restoreDefaultOtelErrorHandler()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Info("lost line")

	if len(got) != 1 {
		t.Fatalf("OnError got %d errors, want 1: %v", len(got), got)
	}
}

func TestOnErrorMayLogThroughItsOwnBundle(t *testing.T) {
	var tel *Telemetry
	calls := 0
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(error) {
		calls++
		if calls > 3 {
			t.Fatal("OnError re-entered through its own log call")
		}
		tel.Logger.Error("reporting a write error")
	}
	defer restoreDefaultOtelErrorHandler()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Info("lost line")
	tel.Logger.Info("second lost line")

	if calls != 2 {
		t.Errorf("OnError ran %d times, want once per failed log call: 2", calls)
	}
}

func TestSDKErrorAndTheWriteErrorOfOnErrorsLogCallEachReachOnError(t *testing.T) {
	var tel *Telemetry
	var got []error
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) {
		got = append(got, err)
		tel.Logger.Error("reporting an error")
	}
	defer restoreDefaultOtelErrorHandler()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	sdkErr := errors.New("export failed")
	otelHandle(sdkErr)

	if len(got) != 2 || got[0] != sdkErr || got[1] == sdkErr {
		t.Fatalf("OnError got %v, want the SDK error, then the write error of the log call OnError made", got)
	}

	tel.Logger.Info("lost line")

	if len(got) != 3 {
		t.Errorf("OnError got %d errors, want a third: the write error of a log call made after the SDK error", len(got))
	}
}

func TestWriteErrorReachesOnErrorWhileOnErrorHandlesAnSDKError(t *testing.T) {
	inSDKError, release := make(chan struct{}), make(chan struct{})
	sdkErr := errors.New("export failed")
	var mu sync.Mutex
	var writeErrs int
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) {
		if err == sdkErr {
			close(inSDKError)
			<-release
			return
		}
		mu.Lock()
		defer mu.Unlock()
		writeErrs++
	}
	defer restoreDefaultOtelErrorHandler()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	done := make(chan struct{})
	go func() { otelHandle(sdkErr); close(done) }()
	<-inSDKError
	tel.Logger.Info("lost line")
	close(release)
	<-done

	mu.Lock()
	defer mu.Unlock()
	if writeErrs != 1 {
		t.Errorf("OnError got %d write errors, want 1: an SDK error's OnError call doesn't hold other write errors back", writeErrs)
	}
}

func TestInitDoesNotTouchErrorHandlerWhenOnErrorUnset(t *testing.T) {
	// Install a marker handler before Init. If Init leaves the global
	// error handler alone (the documented behaviour for OnError == nil),
	// our marker remains active and otel.Handle reaches it.
	var hit int
	installMarkerErrorHandler(func(error) { hit++ })
	defer restoreDefaultOtelErrorHandler()

	opts := baseOpts()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())

	otelHandle(errors.New("probe"))
	if hit != 1 {
		t.Errorf("Init replaced our marker handler; hit=%d, want 1", hit)
	}
}

func TestInitOnErrorReceivesOTelSDKErrors(t *testing.T) {
	var captured []error
	var mu sync.Mutex
	opts := baseOpts()
	opts.OnError = func(err error) {
		mu.Lock()
		defer mu.Unlock()
		captured = append(captured, err)
	}
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())
	defer restoreDefaultOtelErrorHandler()

	otelHandle(errors.New("sdk-failure"))

	mu.Lock()
	defer mu.Unlock()
	if len(captured) != 1 || captured[0].Error() != "sdk-failure" {
		t.Errorf("OnError did not receive SDK error; captured = %v", captured)
	}
}
