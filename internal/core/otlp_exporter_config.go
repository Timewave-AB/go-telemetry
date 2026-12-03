package core

import (
	"errors"
	"net"
	"strings"
)

// exporterEndpoint is the one place that turns Options into the URL an OTLP
// exporter sends to. Its scheme decides TLS, so no OTEL_EXPORTER_OTLP_*
// variable can. path is the signal's OTLP/HTTP path, which gRPC ignores.
func exporterEndpoint(opts Options, path string) string {
	scheme := "https"
	if opts.OTLPInsecure {
		scheme = "http"
	}
	return scheme + "://" + resolveOTLPEndpoint(opts.OTLPEndpoint, opts.Transport) + path
}

// validateOTLPEndpoint refuses a URL and a path: resolveOTLPEndpoint would read
// "http://collector" as host "http" with a port. The errors leave the value
// out, since a URL or a path may hold a secret.
func validateOTLPEndpoint(endpoint string) error {
	if strings.Contains(endpoint, "://") {
		return errors.New("telemetry: OTLPEndpoint must be host[:port], without a scheme such as http://")
	}
	if strings.Contains(endpoint, "/") {
		return errors.New("telemetry: OTLPEndpoint must be host[:port], without a path such as /v1/logs")
	}
	return nil
}

// resolveOTLPEndpoint appends the default port for the transport when the
// endpoint has no explicit port. Empty input passes through unchanged.
func resolveOTLPEndpoint(endpoint string, transport Transport) string {
	if endpoint == "" {
		return ""
	}
	// SplitHostPort succeeds only on host:port, with an IPv6 host in brackets.
	if _, _, err := net.SplitHostPort(endpoint); err == nil {
		return endpoint
	}
	port := "4317"
	if transport == TransportHTTP {
		port = "4318"
	}
	// JoinHostPort brackets an IPv6 host itself, so drop any brackets first.
	return net.JoinHostPort(strings.Trim(endpoint, "[]"), port)
}
