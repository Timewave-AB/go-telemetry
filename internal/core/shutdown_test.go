package core

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestShutdownBoundedByTimeout(t *testing.T) {
	opts := baseOpts()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	start := time.Now()
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Errorf("shutdown returned err on noop providers: %v", err)
	}
	if took := time.Since(start); took > time.Second {
		t.Errorf("shutdown took %v on noop providers — expected near-instant", took)
	}
}

func TestShutdownUsesCallerContextNotInternalTimeout(t *testing.T) {
	// Shutdown must respect the caller's ctx instead of imposing its own
	// bound, so callers (k8s preStop, CLIs) can choose the budget.
	var started providers
	started.add(stubProvider{shutdown: func(ctx context.Context) error {
		select {
		case <-time.After(10 * time.Second):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}})
	sh := started.shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	err := sh(ctx)
	if took := time.Since(start); took > time.Second {
		t.Errorf("shutdown did not honour caller ctx, took %v", took)
	}
	if err == nil {
		t.Error("expected ctx deadline error")
	}
}

func TestShutdownRunsLastStartedFirstAndOnce(t *testing.T) {
	var order []string
	var started providers
	for _, name := range []string{"logs", "traces", "metrics"} {
		started.add(stubProvider{shutdown: func(context.Context) error {
			order = append(order, name)
			return nil
		}})
	}
	_ = started.shutdown(context.Background())
	_ = started.shutdown(context.Background())
	if got := strings.Join(order, ","); got != "metrics,traces,logs" {
		t.Errorf("shutdown order = %q, want metrics,traces,logs", got)
	}
}

type stubProvider struct {
	shutdown func(context.Context) error
}

func (stubProvider) ForceFlush(context.Context) error     { return nil }
func (s stubProvider) Shutdown(ctx context.Context) error { return s.shutdown(ctx) }

func TestFlushOnNoopProvidersReturnsNil(t *testing.T) {
	opts := baseOpts()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	defer tel.Shutdown(context.Background())
	if err := tel.Flush(context.Background()); err != nil {
		t.Errorf("Flush on noop providers returned err: %v", err)
	}
}

func TestFlushSafeOnNilTelemetry(t *testing.T) {
	var tel *Telemetry
	if err := tel.Flush(context.Background()); err != nil {
		t.Errorf("Flush on nil returned err: %v", err)
	}
}

func TestShutdownSafeWhenCalledTwice(t *testing.T) {
	opts := baseOpts()
	tel, err := Init(context.Background(), opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Errorf("first shutdown: %v", err)
	}
	if err := tel.Shutdown(context.Background()); err != nil {
		t.Errorf("second shutdown: %v", err)
	}
}
