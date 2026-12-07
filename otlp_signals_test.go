package telemetry

import (
	"context"
	"testing"
	"time"
)

// Init sends only the signals OTLPSignals names, and a signal left out reaches
// the collector as nothing at all.
func TestOTLPSignalsLimitsWhatReachesTheCollector(t *testing.T) {
	cases := []struct {
		name                          string
		signals                       []Signal
		wantLogs, wantSpans, wantMets bool
	}{
		{"logs only", []Signal{SignalLogs}, true, false, false},
		{"logs and metrics", []Signal{SignalLogs, SignalMetrics}, true, false, true},
		{"traces only", []Signal{SignalTraces}, false, true, false},
	}
	for _, tc := range cases {
		for _, tr := range []struct {
			name      string
			transport Transport
			start     func(*testing.T) (*otlpReceiver, string)
		}{
			{"grpc", TransportGRPC, startGRPCReceiver},
			{"http", TransportHTTP, startHTTPReceiver},
		} {
			t.Run(tc.name+"/"+tr.name, func(t *testing.T) {
				recv, addr := tr.start(t)
				ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
				defer cancel()

				tel, err := Init(ctx, Options{
					ServiceName:  "signals-svc",
					OTLPEndpoint: addr,
					OTLPInsecure: true,
					OTLPSignals:  tc.signals,
					Transport:    tr.transport,
				})
				if err != nil {
					t.Fatalf("Init: %v", err)
				}
				counter, err := tel.Meter.Int64Counter("signals.count")
				if err != nil {
					t.Fatalf("Int64Counter: %v", err)
				}
				spanCtx, spanLog := tel.Tracer.Start(ctx, "signals-span")
				spanLog.Info("signals-record")
				counter.Add(spanCtx, 1)
				spanLog.Span().End()
				if err := tel.Shutdown(ctx); err != nil {
					t.Fatalf("Shutdown: %v", err)
				}

				recv.mu.Lock()
				defer recv.mu.Unlock()
				if got := len(recv.logs) > 0; got != tc.wantLogs {
					t.Errorf("logs delivered = %v, want %v", got, tc.wantLogs)
				}
				if got := len(recv.spans) > 0; got != tc.wantSpans {
					t.Errorf("spans delivered = %v, want %v", got, tc.wantSpans)
				}
				if got := len(recv.metrics) > 0; got != tc.wantMets {
					t.Errorf("metrics delivered = %v, want %v", got, tc.wantMets)
				}
			})
		}
	}
}
