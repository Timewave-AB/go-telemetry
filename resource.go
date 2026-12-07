package telemetry

import (
	"context"
	"slices"

	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// hostAndProcess are the detectors Init runs: host.name, and process.pid with
// the other process attributes.
func hostAndProcess() []resource.Option {
	return []resource.Option{resource.WithHost(), resource.WithProcess()}
}

// buildResource describes this process to the collector: the caller's
// service.name and service.version, and what the detectors find. When a
// detector fails, the resource holds everything else and the error says why.
// The SDK merges OTEL_RESOURCE_ATTRIBUTES and OTEL_SERVICE_NAME in later,
// under this resource, so ServiceName wins.
func buildResource(ctx context.Context, serviceName, serviceVersion string, detectors ...resource.Option) (*resource.Resource, error) {
	service := resource.WithAttributes(
		semconv.ServiceName(serviceName),
		semconv.ServiceVersion(serviceVersion),
	)
	return resource.New(ctx, slices.Concat(detectors, []resource.Option{service})...)
}
