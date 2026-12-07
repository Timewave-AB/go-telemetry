package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"google.golang.org/grpc/credentials/insecure"
)

func newMeterProvider(ctx context.Context, s settings, res *resource.Resource) (*sdkmetric.MeterProvider, error) {
	exp, err := newMetricExporter(ctx, s)
	if err != nil {
		return nil, err
	}
	readerOpts := []sdkmetric.PeriodicReaderOption{}
	if s.metricExportInterval > 0 {
		readerOpts = append(readerOpts, sdkmetric.WithInterval(s.metricExportInterval))
	}
	return sdkmetric.NewMeterProvider(
		// Recording a measurement never waits for the collector: the
		// periodic reader collects and exports on its own goroutine.
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exp, readerOpts...)),
		sdkmetric.WithResource(res),
	), nil
}

func newMetricExporter(ctx context.Context, s settings) (sdkmetric.Exporter, error) {
	if s.metricExporter != nil {
		return s.metricExporter, nil
	}
	if s.transport == TransportHTTP {
		return otlpmetrichttp.New(ctx, exporterOptions(s, "/v1/metrics", otlpmetrichttp.WithEndpointURL, otlpmetrichttp.WithTLSClientConfig(nil))...)
	}
	return otlpmetricgrpc.New(ctx, exporterOptions(s, "/v1/metrics", otlpmetricgrpc.WithEndpointURL, otlpmetricgrpc.WithTLSCredentials(insecure.NewCredentials()))...)
}
