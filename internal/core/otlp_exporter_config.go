package core

import (
	"errors"
	"net"
	"strings"
)

// exporterOptions is the one place that turns Options into an OTLP
// exporter's connection options. The six exporter packages, one per signal
// and transport, each have their own option type O, so the caller passes
// that package's WithEndpoint and WithInsecure.
func exporterOptions[O any](opts Options, withEndpoint func(string) O, withInsecure func() O) []O {
	out := []O{withEndpoint(resolveOTLPEndpoint(opts.OTLPEndpoint, opts.Transport))}
	if !opts.OTLPSecure {
		out = append(out, withInsecure())
	}
	return out
}

// validateOTLPEndpoint refuses a URL: resolveOTLPEndpoint would read
// "http://collector" as host "http" with a port. The error leaves the value
// out, since a URL may hold a password.
func validateOTLPEndpoint(endpoint string) error {
	if strings.Contains(endpoint, "://") {
		return errors.New("telemetry: OTLPEndpoint must be host[:port], without a scheme such as http://")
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
