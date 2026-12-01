package core

import (
	"context"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// Goal 5: a collector that accepts connections and never answers must not
// block Init, a log call, a span or Shutdown past its deadline, and stdout
// must still get every line. The collector here is a bare TCP listener, so
// the same silent peer serves the gRPC and the HTTP transport.

const (
	blockingCalls    = 10_000
	blockingInitMax  = 500 * time.Millisecond
	blockingEmitMax  = time.Second
	blockingShutdown = time.Second
	// Shutdown may overrun its context's deadline by scheduling noise only.
	blockingShutdownSlack = 500 * time.Millisecond
)

func TestSilentCollectorNeverBlocksTheProgram(t *testing.T) {
	for _, transport := range []Transport{TransportGRPC, TransportHTTP} {
		t.Run(transport.String(), func(t *testing.T) {
			addr, accepted := startSilentCollector(t)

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

			counter, err := tel.Meter.Int64Counter("calls")
			if err != nil {
				t.Fatalf("Int64Counter: %v", err)
			}

			start := time.Now()
			within(t, blockingEmitMax, "10,000 log calls", func() {
				for range blockingCalls {
					tel.Logger.Info("log-call", "k", "v")
				}
			})
			within(t, blockingEmitMax, "10,000 spans with a log call each", func() {
				for range blockingCalls {
					_, log := tel.Tracer.Start(context.Background(), "span")
					log.Info("span-call")
					log.Span().End()
				}
			})
			within(t, blockingEmitMax, "10,000 metric adds", func() {
				for range blockingCalls {
					counter.Add(context.Background(), 1)
				}
			})
			t.Logf("%s: 30,000 calls took %s", transport, time.Since(start))

			ctx, cancel := context.WithTimeout(context.Background(), blockingShutdown)
			defer cancel()
			within(t, blockingShutdown+blockingShutdownSlack, "Shutdown", func() {
				_ = tel.Shutdown(ctx)
			})

			// Without a connection the collector was never tried, and the
			// checks above would prove nothing.
			if accepted() == 0 {
				t.Error("no exporter connected to the collector")
			}

			out := restoreOnce()
			for msg, want := range map[string]int{"log-call": blockingCalls, "span-call": blockingCalls} {
				if got := strings.Count(out, `msg="`+msg+`"`); got != want {
					t.Errorf("stdout has %d %q lines, want %d", got, msg, want)
				}
			}
		})
	}
}

// within fails the test, instead of hanging it, when fn outlasts max.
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

// startSilentCollector listens on a loopback port, accepts every connection
// and never reads from or writes to it. It returns the listener's address and
// a function that counts the connections accepted so far.
func startSilentCollector(t *testing.T) (string, func() int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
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
	accepted := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(conns)
	}
	return ln.Addr().String(), accepted
}
