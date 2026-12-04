package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"google.golang.org/grpc/credentials/insecure"
)

func newMeterProvider(ctx context.Context, opts Options, res *resource.Resource) (*sdkmetric.MeterProvider, error) {
	exp, err := newMetricExporter(ctx, opts)
	if err != nil {
		return nil, err
	}
	readerOpts := []sdkmetric.PeriodicReaderOption{}
	if opts.MetricExportInterval > 0 {
		readerOpts = append(readerOpts, sdkmetric.WithInterval(opts.MetricExportInterval))
	}
	return sdkmetric.NewMeterProvider(
		// Recording a measurement never waits for the collector: the
		// periodic reader collects and exports on its own goroutine.
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exp, readerOpts...)),
		sdkmetric.WithResource(res),
	), nil
}

func newMetricExporter(ctx context.Context, opts Options) (sdkmetric.Exporter, error) {
	if opts.MetricExporter != nil {
		return opts.MetricExporter, nil
	}
	if opts.Transport == TransportHTTP {
		return otlpmetrichttp.New(ctx, exporterOptions(opts, "/v1/metrics", otlpmetrichttp.WithEndpointURL, otlpmetrichttp.WithTLSClientConfig(nil))...)
	}
	return otlpmetricgrpc.New(ctx, exporterOptions(opts, "/v1/metrics", otlpmetricgrpc.WithEndpointURL, otlpmetricgrpc.WithTLSCredentials(insecure.NewCredentials()))...)
}
