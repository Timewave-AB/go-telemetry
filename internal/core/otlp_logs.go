package core

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	logsapi "go.opentelemetry.io/otel/log"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	"go.opentelemetry.io/otel/sdk/resource"
	"google.golang.org/grpc/credentials/insecure"
)

func newLoggerProvider(ctx context.Context, opts Options, res *resource.Resource, level slog.Level) (*sdklog.LoggerProvider, error) {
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
			min:       severityFor(level),
		}),
		sdklog.WithResource(res),
	), nil
}

// levelProcessor keeps records below min out of the OTLP export. Enabled is what
// the slog bridge consults, and OnEmit is called independently of it, so both
// have to hold the line.
type levelProcessor struct {
	sdklog.Processor
	min logsapi.Severity
}

var _ sdklog.Processor = levelProcessor{}

func (p levelProcessor) Enabled(_ context.Context, param sdklog.EnabledParameters) bool {
	// The SDK documents an unset severity as indeterminate; OnEmit keeps such
	// records for the same reason, so both gates answer "cannot tell" alike.
	if param.Severity == logsapi.SeverityUndefined {
		return true
	}

	return param.Severity >= p.min
}

func (p levelProcessor) OnEmit(ctx context.Context, record *sdklog.Record) error {
	if sev := record.Severity(); sev != logsapi.SeverityUndefined && sev < p.min {
		return nil
	}

	return p.Processor.OnEmit(ctx, record)
}

// severityFor mirrors the otelslog bridge's slog.Level-to-severity offset, so
// the threshold lands on the same boundary the bridge stamps onto records.
// TestOTLPExportShipsExactSeveritiesPerLevel fails if the bridge's offset moves.
func severityFor(level slog.Level) logsapi.Severity {
	const offset = slog.Level(logsapi.SeverityDebug) - slog.LevelDebug

	return logsapi.Severity(level + offset)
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
