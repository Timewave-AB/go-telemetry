package telemetry

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	blockingCalls   = 10_000
	blockingInitMax = 500 * time.Millisecond
	// A stalled call waits for an exporter's 10s timeout or for good, so 2s
	// is far under a real stall and leaves room for -race on a shared runner.
	blockingEmitMax  = 2 * time.Second
	blockingShutdown = time.Second
	// What Shutdown may overrun its context's deadline by, for scheduling.
	blockingShutdownSlack = 500 * time.Millisecond
	// One exporter each for logs, traces and metrics.
	blockingExporters = 3
)

// Goal 5: telemetry never blocks the program, whether the collector is silent,
// down or refusing data.
func TestFailingCollectorNeverBlocksTheProgram(t *testing.T) {
	collectors := []struct {
		name  string
		start func(*testing.T, Transport) (addr string, reached <-chan struct{}, want int)
	}{
		{"silent", func(t *testing.T, _ Transport) (string, <-chan struct{}, int) {
			addr, connected := startSilentCollector(t)
			return addr, connected, blockingExporters
		}},
		{"down", func(t *testing.T, _ Transport) (string, <-chan struct{}, int) {
			return closedPort(t), nil, 0
		}},
		{"refusing", func(t *testing.T, transport Transport) (string, <-chan struct{}, int) {
			addr, refused := startRefusingCollector(t, transport)
			return addr, refused, 1
		}},
	}
	for _, collector := range collectors {
		for _, transport := range []Transport{TransportGRPC, TransportHTTP} {
			t.Run(collector.name+"/"+transport.String(), func(t *testing.T) {
				addr, reached, want := collector.start(t, transport)
				neverBlocks(t, addr, transport, reached, want)
			})
		}
	}
}

// neverBlocks runs Init, log calls, spans and Shutdown against the collector
// at addr, and fails when one of them outlasts its limit. reached must
// receive want values before Shutdown runs.
func neverBlocks(t *testing.T, addr string, transport Transport, reached <-chan struct{}, want int) {
	var out bytes.Buffer
	opts := baseOpts()
	opts.LogHandlers = []slog.Handler{NewTextHandler(&out)}
	opts.OTLPEndpoint = addr
	opts.OTLPInsecure = true
	opts.Transport = transport
	opts.MetricExportInterval = 20 * time.Millisecond

	var tel *Telemetry
	within(t, blockingInitMax, "Init", func() {
		var err error
		tel, err = Init(context.Background(), opts)
		if err != nil {
			t.Errorf("Init: %v", err)
		}
	})
	if tel == nil {
		t.FailNow()
	}

	start := time.Now()
	within(t, blockingEmitMax, fmt.Sprintf("%d log calls", blockingCalls), func() {
		for range blockingCalls {
			tel.Logger.Info("log-call", "k", "v")
		}
	})
	within(t, blockingEmitMax, fmt.Sprintf("%d spans with a log call each", blockingCalls), func() {
		for range blockingCalls {
			_, log := tel.Tracer.Start(context.Background(), "span")
			log.Info("span-call")
			log.Span().End()
		}
	})
	t.Logf("%s: %d calls took %s", transport, 2*blockingCalls, time.Since(start))

	// A collector no exporter reached wouldn't prove anything: wait for the
	// signals it expects before Shutdown runs.
	awaitReached(t, reached, want)

	ctx, cancel := context.WithTimeout(context.Background(), blockingShutdown)
	defer cancel()
	within(t, blockingShutdown+blockingShutdownSlack, "Shutdown", func() {
		_ = tel.Shutdown(ctx)
	})

	for _, msg := range []string{"log-call", "span-call"} {
		if got := strings.Count(out.String(), `msg="`+msg+`"`); got != blockingCalls {
			t.Errorf("the log handler has %d %q lines, want %d", got, msg, blockingCalls)
		}
	}
}

// within fails the test when fn outlasts max, even if fn never returns. The
// time limit is the behaviour under test, so this test asserts on the clock.
func within(t *testing.T, max time.Duration, what string, fn func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()
	select {
	case <-done:
	case <-time.After(max):
		t.Fatalf("%s took longer than %s", what, max)
	}
}

// awaitReached waits until the collector has signalled want times. The signal
// can trail the call that caused it, so a count read right after the emit
// phases could miss one.
func awaitReached(t *testing.T, reached <-chan struct{}, want int) {
	t.Helper()
	timeout := time.After(time.Second)
	for got := 0; got < want; got++ {
		select {
		case <-reached:
		case <-timeout:
			t.Errorf("collector signalled %d times, want at least %d", got, want)
			return
		}
	}
}

// startSilentCollector listens on a loopback port, accepts every connection
// and never reads from or writes to it. It returns the listener's address and
// a channel that receives one value per connection accepted.
func startSilentCollector(t *testing.T) (string, <-chan struct{}) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	connected := make(chan struct{}, 1024)
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			mu.Lock()
			conns = append(conns, c)
			mu.Unlock()
			select {
			case connected <- struct{}{}:
			default:
			}
		}
	}()
	t.Cleanup(func() {
		_ = ln.Close()
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			_ = c.Close()
		}
	})
	return ln.Addr().String(), connected
}

// closedPort returns a loopback address that nothing listens on.
func closedPort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return addr
}

// startRefusingCollector answers every export with an error the exporters
// retry: 503 over HTTP, Unavailable over gRPC. It returns its address and a
// channel that receives one value per export refused.
func startRefusingCollector(t *testing.T, transport Transport) (string, <-chan struct{}) {
	t.Helper()
	refused := make(chan struct{}, 1024)
	signal := func() {
		select {
		case refused <- struct{}{}:
		default:
		}
	}
	if transport == TransportHTTP {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			signal()
			http.Error(w, "refusing", http.StatusServiceUnavailable)
		}))
		t.Cleanup(srv.Close)
		return strings.TrimPrefix(srv.URL, "http://"), refused
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := grpc.NewServer(grpc.UnknownServiceHandler(func(any, grpc.ServerStream) error {
		signal()
		return status.Error(codes.Unavailable, "refusing")
	}))
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(srv.Stop)
	return ln.Addr().String(), refused
}
