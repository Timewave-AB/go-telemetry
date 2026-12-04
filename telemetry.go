// Package telemetry is an opinionated OpenTelemetry bootstrap for Go
// services. One [Init] call wires logs, traces, and metrics against the
// same OTLP collector and returns a bundle of handles.
package telemetry

// Every Go file of the module is in this package: pkg.go.dev shows a type's fields and methods only where the
// root package defines it, and an internal package that took Options would have to import this one.
