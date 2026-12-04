package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	"google.golang.org/grpc/credentials/insecure"
)

func newLoggerProvider(ctx context.Context, opts Options, res *resource.Resource, gate levelGate) (*sdklog.LoggerProvider, error) {
	exp, err := newLogExporter(ctx, opts)
	if err != nil {
		return nil, err
	}
	return sdklog.NewLoggerProvider(
		sdklog.WithProcessor(levelProcessor{
			// A log call never waits for the collector: the batch processor
			// queues the record and drops the oldest when the queue is full.
			// TestSilentCollectorNeverBlocksTheProgram fails if a log call waits.
			Processor: sdklog.NewBatchProcessor(exp),
			gate:      gate,
		}),
		sdklog.WithResource(res),
	), nil
}

// levelProcessor applies Options.Level in front of the OTLP export; levelGate
// says why the export needs a gate of its own. The SDK calls Enabled and
// OnEmit independently of each other, so both ask the gate.
type levelProcessor struct {
	sdklog.Processor
	gate levelGate
}

var _ sdklog.Processor = levelProcessor{}

func (p levelProcessor) Enabled(_ context.Context, param sdklog.EnabledParameters) bool {
	return p.gate.passesSeverity(param.Severity)
}

func (p levelProcessor) OnEmit(ctx context.Context, record *sdklog.Record) error {
	if !p.gate.passesSeverity(record.Severity()) {
		return nil
	}

	return p.Processor.OnEmit(ctx, record)
}

func newLogExporter(ctx context.Context, opts Options) (sdklog.Exporter, error) {
	if opts.LogExporter != nil {
		return opts.LogExporter, nil
	}
	if opts.Transport == TransportHTTP {
		return otlploghttp.New(ctx, exporterOptions(opts, "/v1/logs", otlploghttp.WithEndpointURL, otlploghttp.WithTLSClientConfig(nil))...)
	}
	return otlploggrpc.New(ctx, exporterOptions(opts, "/v1/logs", otlploggrpc.WithEndpointURL, otlploggrpc.WithTLSCredentials(insecure.NewCredentials()))...)
}
