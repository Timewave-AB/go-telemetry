package telemetry_test

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/Timewave-AB/go-telemetry"
)

// Don't add an "// Output:" comment: every stdout line starts with a
// timestamp. Without one, go test compiles these examples but doesn't run them.

// exampleTelemetry stands in for the bootstrap that the other examples
// assume has already run.
func exampleTelemetry() *telemetry.Telemetry {
	tel, err := telemetry.Init(context.Background(), telemetry.Options{ServiceName: "queue-worker"})
	if err != nil {
		panic(err)
	}
	return tel
}

func authenticate(ctx context.Context, username string) error {
	return nil
}

func ExampleInit_logHandlers() {
	ctx := context.Background()
	logFile := &bytes.Buffer{}
	auditHandler := slog.NewJSONHandler(io.Discard, nil)
	tel, err := telemetry.Init(ctx, telemetry.Options{
		ServiceName: "queue-worker",
		LogHandlers: []slog.Handler{
			telemetry.NewJSONHandler(os.Stdout),
			telemetry.NewTextHandler(logFile), // any io.Writer
			auditHandler,                      // any slog.Handler
		},
	})
	if err != nil {
		panic(err)
	}
	defer tel.Shutdown(ctx)
}

func ExampleInit() {
	ctx := context.Background()
	tel, err := telemetry.Init(ctx, telemetry.Options{
		Level:          "info",
		OTLPEndpoint:   "otel-collector:4317", // empty disables OTLP entirely
		OTLPInsecure:   false,                 // TLS; set true for a collector without TLS, such as a local one
		ServiceName:    "queue-worker",
		ServiceVersion: "",                      // empty → debug.ReadBuildInfo()
		Transport:      telemetry.TransportGRPC, // default; or TransportHTTP
	})
	if err != nil {
		panic(err)
	}
	defer tel.Shutdown(ctx)

	tel.Logger.Info("started", "workers", 4)
}

func ExampleTracer_login() {
	tel, ctx, username := exampleTelemetry(), context.Background(), "alice"

	ctx, log := tel.Tracer.Start(ctx, "login")
	defer log.Span().End()

	log = log.With("username", username)
	log.Info("user is trying to login")

	if err := authenticate(ctx, username); err != nil {
		log.Span().RecordError(err)
		log.Error("login failed", "err", err)
		return // or `return err`, where the function returns an error
	}

	log.Info("login succeeded")
}

func ExampleTracer_nested() {
	tel, ctx := exampleTelemetry(), context.Background()

	ctx, log := tel.Tracer.Start(ctx, "request")
	defer log.Span().End()
	log.Info("received")

	ctx, inner := tel.Tracer.Start(ctx, "db.query")
	defer inner.Span().End()
	inner.Info("querying") // tagged with the inner span
}

func ExampleTracer_extract() {
	tel := exampleTelemetry()
	r := httptest.NewRequest(http.MethodGet, "/thing", nil)

	ctx := tel.Tracer.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
	ctx, log := tel.Tracer.Start(ctx, "GET /thing", trace.WithSpanKind(trace.SpanKindServer))
	defer log.Span().End()
	log.Info("handling request")
}

func ExampleTelemetry_metrics() {
	tel, ctx := exampleTelemetry(), context.Background()

	jobs, _ := tel.Meter.Int64Counter("jobs.processed")
	jobs.Add(ctx, 1)
}

func ExampleTelemetry_globals() {
	tel := exampleTelemetry()

	h := tel.OTel()
	otel.SetTracerProvider(h.TracerProvider)
	otel.SetTextMapPropagator(h.Propagator)
}
