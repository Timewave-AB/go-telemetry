package telemetry

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// The README's "Environment variables" section promises what these tests check.

func TestHeadersVariableAuthenticatesEverySignal(t *testing.T) {
	var mu sync.Mutex
	got := map[string]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, req *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		got[req.URL.Path] = req.Header.Get("Authorization")
	}))
	t.Cleanup(srv.Close)
	t.Setenv("OTEL_EXPORTER_OTLP_HEADERS", "Authorization=Basic%20dXNlcjpwYXNz")

	emitEverySignal(t, Options{
		ServiceName:  "env-svc",
		LogHandlers:  discardLogs(),
		OTLPEndpoint: strings.TrimPrefix(srv.URL, "http://"),
		OTLPInsecure: true,
		Transport:    TransportHTTP,
	})

	mu.Lock()
	defer mu.Unlock()
	for _, path := range []string{"/v1/logs", "/v1/traces", "/v1/metrics"} {
		if got[path] != "Basic dXNlcjpwYXNz" {
			t.Errorf("%s got Authorization %q, want %q", path, got[path], "Basic dXNlcjpwYXNz")
		}
	}
}

func TestResourceVariablesAddToTheResourceAndOptionsWin(t *testing.T) {
	recv, addr := startHTTPReceiver(t)
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "deployment.environment.name=staging,service.name=from-env")
	t.Setenv("OTEL_SERVICE_NAME", "from-service-env")

	emitEverySignal(t, Options{
		ServiceName:  "env-svc",
		LogHandlers:  discardLogs(),
		OTLPEndpoint: addr,
		OTLPInsecure: true,
		Transport:    TransportHTTP,
	})

	recv.mu.Lock()
	defer recv.mu.Unlock()
	if len(recv.logs) == 0 {
		t.Fatal("the collector got no logs")
	}
	attrs := map[string]string{}
	for _, kv := range recv.logs[0].Resource.GetAttributes() {
		attrs[kv.Key] = kv.Value.GetStringValue()
	}
	if attrs["deployment.environment.name"] != "staging" {
		t.Errorf("deployment.environment.name = %q, want staging from the variable", attrs["deployment.environment.name"])
	}
	if attrs["service.name"] != "env-svc" {
		t.Errorf("service.name = %q, want env-svc from Options", attrs["service.name"])
	}
}

func TestEndpointVariableAloneDoesNotTurnExportOn(t *testing.T) {
	recv, addr := startHTTPReceiver(t)
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://"+addr)

	emitEverySignal(t, Options{ServiceName: "env-svc", LogHandlers: discardLogs(), Transport: TransportHTTP})

	recv.mu.Lock()
	defer recv.mu.Unlock()
	if n := len(recv.logs) + len(recv.spans) + len(recv.metrics); n != 0 {
		t.Errorf("the collector got %d exports, want none while OTLPEndpoint is empty", n)
	}
}

// TLS is the default, and the certificate variable names the collector's CA.
func TestDefaultOptionsDeliverOverTLS(t *testing.T) {
	for _, transport := range []Transport{TransportGRPC, TransportHTTP} {
		t.Run(transport.String(), func(t *testing.T) {
			recv, addr, certFile := startTLSReceiver(t, transport)
			t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", certFile)

			emitEverySignal(t, Options{
				ServiceName:  "env-svc",
				LogHandlers:  discardLogs(),
				OTLPEndpoint: addr,
				Transport:    transport,
			})

			recv.mu.Lock()
			defer recv.mu.Unlock()
			if len(recv.logs) == 0 || len(recv.spans) == 0 || len(recv.metrics) == 0 {
				t.Errorf("the TLS collector got %d logs, %d spans and %d metrics, want each signal",
					len(recv.logs), len(recv.spans), len(recv.metrics))
			}
		})
	}
}

// OTLPEndpoint and OTLPInsecure decide where the export goes and whether TLS
// is used, whatever the environment says. Each case has a collector with TLS
// and one without: Options names one, the variables the other.
func TestEnvironmentNeverOverridesTheEndpointOrOTLPInsecure(t *testing.T) {
	for _, tc := range []struct {
		name      string
		transport Transport
		start     func(*testing.T) (*otlpReceiver, string)
	}{
		{"grpc", TransportGRPC, startGRPCReceiver},
		{"http", TransportHTTP, startHTTPReceiver},
	} {
		t.Run("the variables can't turn TLS off/"+tc.name, func(t *testing.T) {
			plain, plainAddr := tc.start(t)
			withTLS, tlsAddr, certFile := startTLSReceiver(t, tc.transport)
			t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", certFile)
			t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "true")
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://"+plainAddr)

			emitEverySignal(t, Options{
				ServiceName:  "env-svc",
				LogHandlers:  discardLogs(),
				OTLPEndpoint: tlsAddr,
				Transport:    tc.transport,
			})

			wantEverySignal(t, "the collector Options names, with TLS", withTLS)
			wantNoExport(t, "the collector the variables name, without TLS", plain)
		})
		t.Run("the variables can't turn TLS on/"+tc.name, func(t *testing.T) {
			plain, plainAddr := tc.start(t)
			withTLS, tlsAddr, certFile := startTLSReceiver(t, tc.transport)
			t.Setenv("OTEL_EXPORTER_OTLP_CERTIFICATE", certFile)
			t.Setenv("OTEL_EXPORTER_OTLP_INSECURE", "false")
			t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", "https://"+tlsAddr)

			emitEverySignal(t, Options{
				ServiceName:  "env-svc",
				LogHandlers:  discardLogs(),
				OTLPEndpoint: plainAddr,
				OTLPInsecure: true,
				Transport:    tc.transport,
			})

			wantEverySignal(t, "the collector Options names, without TLS", plain)
			wantNoExport(t, "the collector the variables name, with TLS", withTLS)
		})
	}
}

func wantEverySignal(t *testing.T, who string, recv *otlpReceiver) {
	t.Helper()
	recv.mu.Lock()
	defer recv.mu.Unlock()
	if len(recv.logs) == 0 || len(recv.spans) == 0 || len(recv.metrics) == 0 {
		t.Errorf("%s got %d logs, %d spans and %d metrics, want each signal",
			who, len(recv.logs), len(recv.spans), len(recv.metrics))
	}
}

func wantNoExport(t *testing.T, who string, recv *otlpReceiver) {
	t.Helper()
	recv.mu.Lock()
	defer recv.mu.Unlock()
	if n := len(recv.logs) + len(recv.spans) + len(recv.metrics); n != 0 {
		t.Errorf("%s got %d exports, want none", who, n)
	}
}

// emitEverySignal starts a bundle, emits one log record, span and metric, and
// shuts the bundle down, which flushes them. It ignores Shutdown's error: each
// test checks what its collector got.
func emitEverySignal(t *testing.T, opts Options) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tel, err := Init(ctx, opts)
	if err != nil {
		t.Fatalf("Init: %v", err)
	}
	counter, err := tel.Meter.Int64Counter("env.count")
	if err != nil {
		t.Fatalf("Int64Counter: %v", err)
	}
	spanCtx, spanLog := tel.Tracer.Start(ctx, "env-span")
	spanLog.Info("env-record")
	counter.Add(spanCtx, 1)
	spanLog.Span().End()
	_ = tel.Shutdown(ctx)
}
