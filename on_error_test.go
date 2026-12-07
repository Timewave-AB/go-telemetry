package telemetry

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
)

// failingWriter fails every write, as a closed file or a full disk does.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errWriteFailed }

// errWriteFailed is the error failingWriter returns. A test counts the errors it
// made itself, by value: other bundles in the test binary may still be
// reporting SDK errors to the process-wide handler.
var errWriteFailed = errors.New("write failed")

// collectedErrors is an OnError target that a stray goroutine may also call.
type collectedErrors struct {
	mu   sync.Mutex
	errs []error
}

func (c *collectedErrors) add(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.errs = append(c.errs, err)
}

// count returns how many collected errors are, or wrap, target.
func (c *collectedErrors) count(target error) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, err := range c.errs {
		if errors.Is(err, target) {
			n++
		}
	}
	return n
}

func failingLogs() []slog.Handler {
	return []slog.Handler{NewTextHandler(failingWriter{})}
}

func TestLogWriteErrorReachesOnErrorWithoutOTLP(t *testing.T) {
	var got collectedErrors
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = got.add
	restoreErrorHandlerAfter(t)
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Info("lost line")

	if n := got.count(errWriteFailed); n != 1 {
		t.Fatalf("OnError got %d write errors, want 1", n)
	}
}

func TestOnErrorMayLogThroughItsOwnBundle(t *testing.T) {
	var tel *Telemetry
	var calls atomic.Int32
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) {
		if !errors.Is(err, errWriteFailed) {
			return
		}
		if calls.Add(1) > 3 {
			t.Error("OnError re-entered through its own log call")
			return
		}
		tel.Logger.Error("reporting a write error")
	}
	restoreErrorHandlerAfter(t)
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	tel.Logger.Info("lost line")
	tel.Logger.Info("second lost line")

	if n := calls.Load(); n != 2 {
		t.Errorf("OnError ran %d times for a write error, want once per failed log call: 2", n)
	}
}

func TestSDKErrorAndTheWriteErrorOfOnErrorsLogCallEachReachOnError(t *testing.T) {
	var tel *Telemetry
	var got collectedErrors
	sdkErr := errors.New("export failed")
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) {
		if err != sdkErr && !errors.Is(err, errWriteFailed) {
			return
		}
		got.add(err)
		tel.Logger.Error("reporting an error")
	}
	restoreErrorHandlerAfter(t)
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	otelHandle(sdkErr)

	if got.count(sdkErr) != 1 || got.count(errWriteFailed) != 1 {
		t.Fatalf("OnError got %d SDK errors and %d write errors, want one each: the SDK error, then the write error of the log call OnError made", got.count(sdkErr), got.count(errWriteFailed))
	}

	tel.Logger.Info("lost line")

	if n := got.count(errWriteFailed); n != 2 {
		t.Errorf("OnError got %d write errors, want a second: the write error of a log call made after the SDK error", n)
	}
}

func TestWriteErrorReachesOnErrorWhileOnErrorHandlesAnSDKError(t *testing.T) {
	inSDKError, release := make(chan struct{}), make(chan struct{})
	sdkErr := errors.New("export failed")
	var writeErrs atomic.Int32
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) {
		if err == sdkErr {
			close(inSDKError)
			<-release
			return
		}
		if errors.Is(err, errWriteFailed) {
			writeErrs.Add(1)
		}
	}
	restoreErrorHandlerAfter(t)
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

	if n := writeErrs.Load(); n != 1 {
		t.Errorf("OnError got %d write errors, want 1: an SDK error's OnError call doesn't hold other write errors back", n)
	}
}

func TestInitDoesNotTouchErrorHandlerWhenOnErrorUnset(t *testing.T) {
	// Install a marker handler before Init. If Init leaves the global
	// error handler alone (the documented behaviour for OnError == nil),
	// our marker remains active and otel.Handle reaches it.
	probe := errors.New("probe")
	var hit collectedErrors
	restoreErrorHandlerAfter(t)
	installMarkerErrorHandler(hit.add)

	opts := baseOpts()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())

	otelHandle(probe)
	if n := hit.count(probe); n != 1 {
		t.Errorf("Init replaced our marker handler; it got the probe %d times, want 1", n)
	}
}

func TestInitOnErrorReceivesOTelSDKErrors(t *testing.T) {
	var captured collectedErrors
	sdkFailure := errors.New("sdk-failure")
	opts := baseOpts()
	opts.OnError = captured.add
	restoreErrorHandlerAfter(t)
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())

	otelHandle(sdkFailure)

	if n := captured.count(sdkFailure); n != 1 {
		t.Errorf("OnError received the SDK error %d times, want 1", n)
	}
}
