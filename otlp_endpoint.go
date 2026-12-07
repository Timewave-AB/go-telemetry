package telemetry

import (
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
)

// collectorURL turns Options.OTLPEndpoint into the collector's URL: the
// scheme OTLPInsecure picks, and the host and port, with the transport's
// default port where the endpoint has none. It is nil when OTLPEndpoint is
// empty.
//
// It refuses a URL, a path, and a value that isn't a host and port:
// resolveOTLPEndpoint would read "http://collector" as host "http" with a
// port. The errors leave the value out, since a URL or a path may hold a
// secret.
func collectorURL(opts Options) (*url.URL, error) {
	endpoint := opts.OTLPEndpoint
	if endpoint == "" {
		return nil, nil
	}
	if strings.Contains(endpoint, "://") {
		return nil, errors.New("telemetry: OTLPEndpoint must be host[:port], without a scheme such as http://")
	}
	if strings.Contains(endpoint, "/") {
		return nil, errors.New("telemetry: OTLPEndpoint must be host[:port], without a path such as /v1/logs")
	}
	// resolveOTLPEndpoint trims brackets from a value that has no port, so the
	// host comparison below can't see a stray one there.
	if hasStrayBracket(endpoint) {
		return nil, errors.New("telemetry: OTLPEndpoint is not a valid host[:port]")
	}
	scheme := "https"
	if opts.OTLPInsecure {
		scheme = "http"
	}
	hostPort := resolveOTLPEndpoint(endpoint, opts.Transport)
	// An exporter skips a URL it can't parse, and the OTEL_EXPORTER_OTLP_*
	// variables would then decide the address and TLS. The parse refuses a space,
	// a control character and an IPv6 zone written with a bare "%". The host
	// comparison refuses what the parser decodes or moves out of the host: a
	// percent escape, such as a zone written "%25", a userinfo, a "?" and a "#".
	u, err := url.Parse(scheme + "://" + hostPort)
	if err != nil || u.Host != hostPort {
		return nil, errors.New("telemetry: OTLPEndpoint is not a valid host[:port]")
	}
	// The resolved endpoint always holds a port, so an empty one fails here too.
	port, portErr := strconv.ParseUint(u.Port(), 10, 16)
	if u.Hostname() == "" || portErr != nil || port == 0 {
		return nil, errors.New("telemetry: OTLPEndpoint is not a valid host[:port]")
	}
	return u, nil
}

// exporterOptions returns an exporter's connection options: the collector's
// URL with path, the signal's OTLP/HTTP path, which gRPC ignores. The URL's
// scheme turns TLS on or off whatever OTEL_EXPORTER_OTLP_INSECURE or the
// endpoint variable says. The OTLP exporters read the certificate variables,
// so for an http URL it also adds noTLS, the exporter's option that clears
// the TLS config, since a certificate variable would otherwise turn TLS back
// on.
func exporterOptions[O any](s settings, path string, endpointURL func(string) O, noTLS O) []O {
	out := []O{endpointURL(s.collector.JoinPath(path).String())}
	if s.collector.Scheme == "http" {
		out = append(out, noTLS)
	}
	return out
}

// hasStrayBracket reports whether a bracket sits anywhere but in the one pair
// around a whole host that holds a colon, as in "[::1]" and "[::1]:4317". A
// bracketed host without a colon, such as "[collector]", counts as stray too.
func hasStrayBracket(endpoint string) bool {
	rest := endpoint
	if strings.HasPrefix(endpoint, "[") {
		host, afterHost, closed := strings.Cut(endpoint[1:], "]")
		if !closed || !strings.Contains(host, ":") || (afterHost != "" && afterHost[0] != ':') {
			return true
		}
		rest = host + afterHost
	}
	return strings.ContainsAny(rest, "[]")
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
