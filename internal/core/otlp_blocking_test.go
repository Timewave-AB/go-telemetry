package core

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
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

// Goal 5: telemetry never blocks the program, however silent the collector.
func TestSilentCollectorNeverBlocksTheProgram(t *testing.T) {
	for _, transport := range []Transport{TransportGRPC, TransportHTTP} {
		t.Run(transport.String(), func(t *testing.T) {
			addr, connected := startSilentCollector(t)

			stdout, restore := captureStdout(t)
			restoreOnce := sync.OnceValue(func() string { restore(); return stdout.String() })
			defer restoreOnce()

			opts := baseOpts()
			opts.OTLPEndpoint = addr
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

			// A collector no exporter reached wouldn't prove anything: each
			// exporter must be stuck on it before Shutdown runs.
			awaitConnections(t, connected, blockingExporters)

			ctx, cancel := context.WithTimeout(context.Background(), blockingShutdown)
			defer cancel()
			within(t, blockingShutdown+blockingShutdownSlack, "Shutdown", func() {
				_ = tel.Shutdown(ctx)
			})

			out := restoreOnce()
			for _, msg := range []string{"log-call", "span-call"} {
				if got := strings.Count(out, `msg="`+msg+`"`); got != blockingCalls {
					t.Errorf("stdout has %d %q lines, want %d", got, msg, blockingCalls)
				}
			}
		})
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
		t.Fatalf("%s took longer than %s against a collector that never answers", what, max)
	}
}

// awaitConnections waits until the collector has signalled want connections.
// The signal can trail the call that made the connection, so a count read
// right after the emit phases could miss one.
func awaitConnections(t *testing.T, connected <-chan struct{}, want int) {
	t.Helper()
	timeout := time.After(time.Second)
	for got := 0; got < want; got++ {
		select {
		case <-connected:
		case <-timeout:
			t.Errorf("collector accepted %d connections, want at least %d", got, want)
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
