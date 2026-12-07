// Package telemetry is an opinionated OpenTelemetry bootstrap for Go
// services. One [Init] call wires logs, traces, and metrics against the
// same OTLP collector and returns a bundle of handles.
package telemetry

// docs/decisions.md: "Keep every Go file in the one root package".
