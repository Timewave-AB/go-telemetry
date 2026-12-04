package telemetry

import (
	"context"
	"encoding/pem"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel/trace"
	collogs "go.opentelemetry.io/proto/otlp/collector/logs/v1"
	colmetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	coltrace "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	logspb "go.opentelemetry.io/proto/otlp/logs/v1"
	metricspb "go.opentelemetry.io/proto/otlp/metrics/v1"
	resourcepb "go.opentelemetry.io/proto/otlp/resource/v1"
	tracepb "go.opentelemetry.io/proto/otlp/trace/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

// otlpReceiver is an in-process OTLP collector that records what arrives,
// over gRPC or HTTP/protobuf.
type otlpReceiver struct {
	mu      sync.Mutex
	logs    []*logspb.ResourceLogs
	spans   []*tracepb.ResourceSpans
	metrics []*metricspb.ResourceMetrics
}

func (r *otlpReceiver) addLogs(rl []*logspb.ResourceLogs) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(r.logs, rl...)
}

func (r *otlpReceiver) addSpans(rs []*tracepb.ResourceSpans) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.spans = append(r.spans, rs...)
}

func (r *otlpReceiver) addMetrics(rm []*metricspb.ResourceMetrics) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.metrics = append(r.metrics, rm...)
}

type grpcLogs struct {
	collogs.UnimplementedLogsServiceServer
	r *otlpReceiver
}

func (s grpcLogs) Export(_ context.Context, req *collogs.ExportLogsServiceRequest) (*collogs.ExportLogsServiceResponse, error) {
	s.r.addLogs(req.ResourceLogs)
	return &collogs.ExportLogsServiceResponse{}, nil
}

type grpcTraces struct {
	coltrace.UnimplementedTraceServiceServer
	r *otlpReceiver
}

func (s grpcTraces) Export(_ context.Context, req *coltrace.ExportTraceServiceRequest) (*coltrace.ExportTraceServiceResponse, error) {
	s.r.addSpans(req.ResourceSpans)
	return &coltrace.ExportTraceServiceResponse{}, nil
}

type grpcMetrics struct {
	colmetrics.UnimplementedMetricsServiceServer
	r *otlpReceiver
}

func (s grpcMetrics) Export(_ context.Context, req *colmetrics.ExportMetricsServiceRequest) (*colmetrics.ExportMetricsServiceResponse, error) {
	s.r.addMetrics(req.ResourceMetrics)
	return &colmetrics.ExportMetricsServiceResponse{}, nil
}

// startGRPCReceiver serves OTLP over gRPC and returns the host:port to
// send to.
func startGRPCReceiver(t *testing.T) (*otlpReceiver, string) {
	t.Helper()
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	r := &otlpReceiver{}
	srv := r.grpcServer()
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return r, lis.Addr().String()
}

func (r *otlpReceiver) grpcServer() *grpc.Server {
	srv := grpc.NewServer()
	collogs.RegisterLogsServiceServer(srv, grpcLogs{r: r})
	coltrace.RegisterTraceServiceServer(srv, grpcTraces{r: r})
	colmetrics.RegisterMetricsServiceServer(srv, grpcMetrics{r: r})
	return srv
}

// startHTTPReceiver serves OTLP over HTTP/protobuf and returns the
// host:port to send to.
func startHTTPReceiver(t *testing.T) (*otlpReceiver, string) {
	t.Helper()
	r := &otlpReceiver{}
	srv := httptest.NewServer(r.httpHandler())
	t.Cleanup(srv.Close)
	return r, strings.TrimPrefix(srv.URL, "http://")
}

func (r *otlpReceiver) httpHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var in, out proto.Message
		var store func()
		switch req.URL.Path {
		case "/v1/logs":
			m := &collogs.ExportLogsServiceRequest{}
			in, out = m, &collogs.ExportLogsServiceResponse{}
			store = func() { r.addLogs(m.ResourceLogs) }
		case "/v1/traces":
			m := &coltrace.ExportTraceServiceRequest{}
			in, out = m, &coltrace.ExportTraceServiceResponse{}
			store = func() { r.addSpans(m.ResourceSpans) }
		case "/v1/metrics":
			m := &colmetrics.ExportMetricsServiceRequest{}
			in, out = m, &colmetrics.ExportMetricsServiceResponse{}
			store = func() { r.addMetrics(m.ResourceMetrics) }
		default:
			http.NotFound(w, req)
			return
		}
		if err := proto.Unmarshal(body, in); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		store() // record before replying, so an export that has returned is recorded
		resp, _ := proto.Marshal(out)
		w.Header().Set("Content-Type", "application/x-protobuf")
		_, _ = w.Write(resp)
	})
}

// startTLSReceiver serves OTLP over TLS for transport. It returns the
// host:port to send to and a PEM file holding the certificate to trust.
func startTLSReceiver(t *testing.T, transport Transport) (*otlpReceiver, string, string) {
	t.Helper()
	r := &otlpReceiver{}
	handler := r.httpHandler()
	if transport == TransportGRPC {
		handler = r.grpcServer()
	}
	srv := httptest.NewUnstartedServer(handler)
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	certFile := filepath.Join(t.TempDir(), "collector.pem")
	block := &pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw}
	if err := os.WriteFile(certFile, pem.EncodeToMemory(block), 0o600); err != nil {
		t.Fatalf("write the certificate: %v", err)
	}
	return r, strings.TrimPrefix(srv.URL, "https://"), certFile
}

func resourceServiceName(res *resourcepb.Resource) string {
	for _, kv := range res.GetAttributes() {
		if kv.Key == "service.name" {
			return kv.Value.GetStringValue()
		}
	}
	return ""
}

// One Init with ServiceName, OTLPEndpoint and the transport under test
// must deliver one log record, one span and one metric, each carrying
// service.name, and the log record must carry the span's trace and span
// IDs.
func TestInitDeliversAllSignalsToACollector(t *testing.T) {
	cases := []struct {
		name      string
		transport Transport
		start     func(*testing.T) (*otlpReceiver, string)
	}{
		{"grpc", TransportGRPC, startGRPCReceiver},
		{"http", TransportHTTP, startHTTPReceiver},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recv, addr := tc.start(t)
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			tel, err := Init(ctx, Options{
				ServiceName:  "delivery-svc",
				OTLPEndpoint: addr,
				OTLPInsecure: true,
				Transport:    tc.transport,
			})
			if err != nil {
				t.Fatalf("Init: %v", err)
			}

			counter, err := tel.Meter.Int64Counter("delivery.count")
			if err != nil {
				t.Fatalf("Int64Counter: %v", err)
			}
			spanCtx, spanLog := tel.Tracer.Start(ctx, "delivery-span")
			spanLog.Info("delivery-record")
			counter.Add(spanCtx, 1)
			sc := spanLog.Span().SpanContext()
			spanLog.Span().End()

			if err := tel.Shutdown(ctx); err != nil {
				t.Fatalf("Shutdown: %v", err)
			}

			recv.mu.Lock()
			defer recv.mu.Unlock()
			checkDeliveredLog(t, recv.logs, sc)
			checkDeliveredSpan(t, recv.spans, sc)
			checkDeliveredMetric(t, recv.metrics)
		})
	}
}

func checkDeliveredLog(t *testing.T, got []*logspb.ResourceLogs, sc trace.SpanContext) {
	t.Helper()
	var records []*logspb.LogRecord
	for _, rl := range got {
		if name := resourceServiceName(rl.Resource); name != "delivery-svc" {
			t.Errorf("log resource service.name = %q, want delivery-svc", name)
		}
		for _, sl := range rl.ScopeLogs {
			records = append(records, sl.LogRecords...)
		}
	}
	if len(records) != 1 {
		t.Fatalf("collector got %d log records, want 1", len(records))
	}
	rec := records[0]
	if body := rec.Body.GetStringValue(); body != "delivery-record" {
		t.Errorf("log body = %q, want delivery-record", body)
	}
	traceID, spanID := sc.TraceID(), sc.SpanID()
	if string(rec.TraceId) != string(traceID[:]) {
		t.Errorf("log trace_id = %x, want %x", rec.TraceId, traceID[:])
	}
	if string(rec.SpanId) != string(spanID[:]) {
		t.Errorf("log span_id = %x, want %x", rec.SpanId, spanID[:])
	}
}

func checkDeliveredSpan(t *testing.T, got []*tracepb.ResourceSpans, sc trace.SpanContext) {
	t.Helper()
	var spans []*tracepb.Span
	for _, rs := range got {
		if name := resourceServiceName(rs.Resource); name != "delivery-svc" {
			t.Errorf("span resource service.name = %q, want delivery-svc", name)
		}
		for _, ss := range rs.ScopeSpans {
			spans = append(spans, ss.Spans...)
		}
	}
	if len(spans) != 1 {
		t.Fatalf("collector got %d spans, want 1", len(spans))
	}
	traceID, spanID := sc.TraceID(), sc.SpanID()
	if spans[0].Name != "delivery-span" ||
		string(spans[0].TraceId) != string(traceID[:]) ||
		string(spans[0].SpanId) != string(spanID[:]) {
		t.Errorf("span = %q trace %x span %x, want delivery-span trace %x span %x",
			spans[0].Name, spans[0].TraceId, spans[0].SpanId, traceID[:], spanID[:])
	}
}

func checkDeliveredMetric(t *testing.T, got []*metricspb.ResourceMetrics) {
	t.Helper()
	var names []string
	for _, rm := range got {
		if name := resourceServiceName(rm.Resource); name != "delivery-svc" {
			t.Errorf("metric resource service.name = %q, want delivery-svc", name)
		}
		for _, sm := range rm.ScopeMetrics {
			for _, m := range sm.Metrics {
				names = append(names, m.Name)
			}
		}
	}
	if len(names) != 1 || names[0] != "delivery.count" {
		t.Errorf("collector got metrics %v, want [delivery.count]", names)
	}
}
