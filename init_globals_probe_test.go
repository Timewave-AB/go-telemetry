package telemetry

import (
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

// restoreErrorHandlerAfter puts back, when the test ends, the error handler
// that was installed before it, whoever set it.
func restoreErrorHandlerAfter(t *testing.T) {
	t.Helper()
	previous := otel.GetErrorHandler()
	t.Cleanup(func() { otel.SetErrorHandler(previous) })
}
