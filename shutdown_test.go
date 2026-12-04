package telemetry

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type shutdownCtxKey struct{}

func TestShutdownHandsEveryProviderTheCallersContext(t *testing.T) {
	var saw []any
	tel := &Telemetry{}
	for range 2 {
		tel.started.add(stubProvider{shutdown: func(ctx context.Context) error {
			saw = append(saw, ctx.Value(shutdownCtxKey{}))
			return nil
		}})
	}
	if err := tel.Shutdown(context.WithValue(context.Background(), shutdownCtxKey{}, "caller")); err != nil {
		t.Errorf("Shutdown: %v", err)
	}
	if len(saw) != 2 || saw[0] != "caller" || saw[1] != "caller" {
		t.Errorf("providers saw the context values %v, want the caller's context twice", saw)
	}
}

func TestShutdownReturnsWhenTheCallersContextEnds(t *testing.T) {
	tel := &Telemetry{}
	tel.started.add(stubProvider{shutdown: func(ctx context.Context) error {
		<-ctx.Done()
		return ctx.Err()
	}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := tel.Shutdown(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("Shutdown = %v, want the provider's context.Canceled", err)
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
