package core

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
)

func TestStdoutWriteErrorReachesOnErrorWithoutOTLP(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	_ = r.Close()
	_ = w.Close()
	orig := os.Stdout
	os.Stdout = w // every write to a closed file fails
	defer func() { os.Stdout = orig }()

	var got []error
	opts := baseOpts()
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
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	_ = r.Close()
	_ = w.Close()
	orig := os.Stdout
	os.Stdout = w // every write to a closed file fails
	defer func() { os.Stdout = orig }()

	var tel *Telemetry
	calls := 0
	opts := baseOpts()
	opts.OnError = func(error) {
		calls++
		if calls > 3 {
			t.Fatal("OnError re-entered through its own log call")
		}
		tel.Logger.Error("reporting a write error")
	}
	defer restoreDefaultOtelErrorHandler()
	tel, err = Init(context.Background(), opts)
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

func TestSDKErrorReachesOnErrorOnceWhenOnErrorLogs(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	_ = r.Close()
	_ = w.Close()
	orig := os.Stdout
	os.Stdout = w // every write to a closed file fails
	defer func() { os.Stdout = orig }()

	var tel *Telemetry
	var got []error
	opts := baseOpts()
	opts.OnError = func(err error) {
		got = append(got, err)
		tel.Logger.Error("reporting an error")
	}
	defer restoreDefaultOtelErrorHandler()
	tel, err = Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	sdkErr := errors.New("export failed")
	otelHandle(sdkErr)
	otelHandle(sdkErr)

	if len(got) != 2 || got[0] != sdkErr || got[1] != sdkErr {
		t.Fatalf("OnError got %v, want the SDK error once per otel.Handle call", got)
	}

	tel.Logger.Info("lost line")

	if len(got) != 3 {
		t.Errorf("OnError got %d errors, want a third: the write error of a log call made after the SDK errors", len(got))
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
