package telemetry

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

func TestBuildResourceCarriesRequiredAttrs(t *testing.T) {
	res, err := buildResource(context.Background(), "queue-worker", "1.2.3", hostAndProcess()...)
	if err != nil {
		t.Fatalf("buildResource: %v", err)
	}
	attrs := attrMap(res.Attributes())
	if got := attrs[string(semconv.ServiceNameKey)]; got != "queue-worker" {
		t.Errorf("service.name = %q, want %q", got, "queue-worker")
	}
	if got := attrs[string(semconv.ServiceVersionKey)]; got != "1.2.3" {
		t.Errorf("service.version = %q, want %q", got, "1.2.3")
	}
}

func TestBuildResourceAutoDetectsHostAndPid(t *testing.T) {
	res, err := buildResource(context.Background(), "api", "0.0.1", hostAndProcess()...)
	if err != nil {
		t.Fatalf("buildResource: %v", err)
	}
	attrs := attrMap(res.Attributes())

	wantHost, _ := os.Hostname()
	if got := attrs[string(semconv.HostNameKey)]; got != wantHost {
		t.Errorf("host.name = %q, want %q", got, wantHost)
	}
	if got := attrs[string(semconv.ProcessPIDKey)]; got != strconv.Itoa(os.Getpid()) {
		t.Errorf("process.pid = %q, want %q", got, strconv.Itoa(os.Getpid()))
	}
}

// failingDetector fails as the SDK's process-owner detector does for a uid
// without a passwd entry.
type failingDetector struct{ err error }

func (d failingDetector) Detect(context.Context) (*resource.Resource, error) { return nil, d.err }

func TestBuildResourceKeepsTheRestWhenADetectorFails(t *testing.T) {
	boom := errors.New("user: unknown userid 12345")
	res, err := buildResource(context.Background(), "api", "0.0.1",
		resource.WithDetectors(failingDetector{boom}), resource.WithHost())
	if !errors.Is(err, boom) {
		t.Errorf("buildResource error = %v, want the detector's", err)
	}
	attrs := attrMap(res.Attributes())
	if got := attrs[string(semconv.ServiceNameKey)]; got != "api" {
		t.Errorf("service.name = %q, want %q", got, "api")
	}
	wantHost, _ := os.Hostname()
	if got := attrs[string(semconv.HostNameKey)]; got != wantHost {
		t.Errorf("host.name = %q, want %q", got, wantHost)
	}
}

func TestInitLogsAFailedResourceDetectorOnceAtWarn(t *testing.T) {
	boom := errors.New("user: unknown userid 12345")
	var out bytes.Buffer
	var reported collectedErrors
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{NewTextHandler(&out)}
	opts.OnError = reported.add
	restoreErrorHandlerAfter(t)
	tel, err := initWith(context.Background(), opts, io.Discard, resource.WithDetectors(failingDetector{boom}))
	if err != nil {
		t.Fatalf("Init: %v, want the bundle despite the failed detector", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	lines := strings.Split(strings.TrimSuffix(out.String(), "\n"), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "[WARN]") || !strings.Contains(lines[0], boom.Error()) {
		t.Errorf("output = %q, want one warn line naming the detector error", out.String())
	}
	if n := reported.count(boom); n != 0 {
		t.Errorf("OnError got the detector error %d times, want none", n)
	}

	tel.Logger.Info("usable")
	if !strings.Contains(out.String(), `msg="usable"`) {
		t.Errorf("output = %q, want the bundle's logger to work", out.String())
	}
}

func TestFailedWriteOfTheResourceWarningNeverCallsOnError(t *testing.T) {
	var tel *Telemetry
	var calls atomic.Int32
	opts := baseOpts()
	opts.LogHandlers = failingLogs()
	opts.OnError = func(err error) {
		if !errors.Is(err, errWriteFailed) {
			return
		}
		calls.Add(1)
		tel.Logger.Error("reporting a write error")
	}
	restoreErrorHandlerAfter(t)
	tel, err := initWith(context.Background(), opts, io.Discard, resource.WithDetectors(failingDetector{errors.New("user: unknown userid 12345")}))
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	if n := calls.Load(); n != 0 {
		t.Errorf("OnError ran %d times for a write error inside Init, want 0", n)
	}

	tel.Logger.Info("lost line")
	if n := calls.Load(); n != 1 {
		t.Errorf("OnError ran %d times for a write error, want 1: the write error of a log call made after Init", n)
	}
}

func TestInitLogsNoWarningWhenEveryDetectorSucceeds(t *testing.T) {
	var out bytes.Buffer
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{NewTextHandler(&out)}
	tel, err := initWith(context.Background(), opts, io.Discard, resource.WithHost())
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer func() { _ = tel.Shutdown(context.Background()) }()

	if out.Len() != 0 {
		t.Errorf("output = %q, want nothing", out.String())
	}
}

func attrMap(attrs []attribute.KeyValue) map[string]string {
	m := make(map[string]string, len(attrs))
	for _, kv := range attrs {
		m[string(kv.Key)] = kv.Value.String()
	}
	return m
}

// A failed export of the warning would reach OnError through the SDK's error
// handler, on the batch processor's goroutine, maybe before Init returns.
func TestResourceWarningStaysOutOfTheOTLPExport(t *testing.T) {
	var out bytes.Buffer
	exporter := &fakeLogExporter{}
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{NewTextHandler(&out)}
	opts.LogExporter = exporter
	tel, err := initWith(context.Background(), opts, io.Discard, resource.WithDetectors(failingDetector{errors.New("user: unknown userid 12345")}))
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	tel.Logger.Info("usable")
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	if !strings.Contains(out.String(), "telemetry: resource attributes missing") {
		t.Errorf("output = %q, want the warning on the log handler", out.String())
	}
	exporter.mu.Lock()
	defer exporter.mu.Unlock()
	if exporter.n != 1 {
		t.Errorf("exporter got %d records, want 1: the log call made after Init, without the warning", exporter.n)
	}
}
