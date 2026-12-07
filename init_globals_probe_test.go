package telemetry

import (
	"log"
	"os"
	"testing"

	"go.opentelemetry.io/otel"
	logsapi "go.opentelemetry.io/otel/log"
	logsglobal "go.opentelemetry.io/otel/log/global"
	metricapi "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	traceapi "go.opentelemetry.io/otel/trace"
)

// Probes that tests use to verify Init never touches OTel globals.
func getDefaultTracerProvider() traceapi.TracerProvider   { return otel.GetTracerProvider() }
func getDefaultMeterProvider() metricapi.MeterProvider    { return otel.GetMeterProvider() }
func getDefaultPropagator() propagation.TextMapPropagator { return otel.GetTextMapPropagator() }
func getDefaultLoggerProvider() logsapi.LoggerProvider    { return logsglobal.GetLoggerProvider() }
func otelHandle(err error)                                { otel.Handle(err) }

// installMarkerErrorHandler replaces the OTel error handler with one
// that calls fn. Call restoreErrorHandlerAfter first.
func installMarkerErrorHandler(fn func(error)) {
	otel.SetErrorHandler(otel.ErrorHandlerFunc(fn))
}

// TestMain sets the error handler before any test does. OTel makes the first
// handler ever set also its default, so without this the first test's OnError
// would stay the process's handler for good, and later SDK errors would never
// reach stderr.
func TestMain(m *testing.M) {
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) { log.Print(err) }))
	os.Exit(m.Run())
}

// restoreErrorHandlerAfter puts back, when the test ends, the error handler
// that was installed before it.
func restoreErrorHandlerAfter(t *testing.T) {
	t.Helper()
	previous := otel.GetErrorHandler()
	t.Cleanup(func() { otel.SetErrorHandler(previous) })
}
