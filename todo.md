# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 24`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 22 | 0.1.1 |  |  | **Reject an `OTLPEndpoint` with an unbalanced bracket, as the README says `Init` does for a value that isn't a valid host and port.** | 2 | 2 | 2 | 4 | 3 | code health by 2, 3 by 1 | 4.8 |
| 23 | 0.1.1 |  |  | **Say in `exporterEndpoint`'s comment that the SDK reads the certificate variables, and that `exporterOptions` only overrides them under `OTLPInsecure`.** | 1 | 2 | 1 | 2 | 1 | code health by 1 | 2.6 |
| 21 | 0.1.1 |  |  | **Define the public types in the root package, so pkg.go.dev shows `Options`' fields and every method.** | 3 | 2 | 3 | 6 | 6 | 3 by 3 | 1.0 |

## Details

### 22. Reject an `OTLPEndpoint` with an unbalanced bracket, as the README says `Init` does for a value that isn't a valid host and port.

Today `Init` accepts `[::1`, `::1]`, `[collector` and `]collector[`, and exports to `[::1]:4317` or `collector:4317`. `resolveOTLPEndpoint` (`internal/core/otlp_exporter_config.go:66`) fails `net.SplitHostPort` on such a value, then `strings.Trim(endpoint, "[]")` at `:79` strips the stray bracket before `net.JoinHostPort`. `validateOTLPEndpoint` (`:39`) compares the parsed URL's host with that same resolved value at `:53`, so the comparison never sees the bracket. `internal/core/init_validate_test.go:124` pins only a lone `[`, which fails on its empty host.

It bears on goal 3, "adopts the package, or upgrades it, by reading this README alone": the README's Configuration section and the `Options.OTLPEndpoint` doc say `Init` returns an error for a value that isn't a valid host and port. No maintain goal breaks, since the value resolves to a working address, so the item is not marked `defect`.

Keep accepting what is balanced: `::1`, `[::1]` and `[::1]:4317`. No test pins `[::1]` without a port today; add it to the accepted table.

The comprehension seats found `validateOTLPEndpoint` hard to read: the host comparison is a round trip, and the code never says which inputs it catches. Make that place easier to read with this change: say at the comparison which inputs it refuses, or validate the endpoint as written rather than the resolved one.

The release is a patch: the change makes `Init` do what its documentation already says. A caller who passes an unbalanced bracket today gets an error after upgrading.

Scores: L 2, a few lines in one function, in validation the repo already has. E 2, since the tests fail on a wrongly accepted value they list, but only review sees a valid form they don't list being refused. I 2, a refused endpoint stops `Init` for the callers who use that form, until they pin the previous version. S 3 with the tests. Code health by 2 for the easier place, goal 3 by 1 for one rare case of the README's promise.

Touches:

- `internal/core/otlp_exporter_config.go`: `validateOTLPEndpoint`, `resolveOTLPEndpoint` (small)
- `internal/core/init_validate_test.go`: `TestInitRejectsOTLPEndpointThatIsNoHostAndPort` (small), `TestInitAcceptsOrdinaryOTLPEndpoints` (small)

### 23. Say in `exporterEndpoint`'s comment that the SDK reads the certificate variables, and that `exporterOptions` only overrides them under `OTLPInsecure`.

The comment at `internal/core/otlp_exporter_config.go:13` says "exporterOptions handles the certificate variables". `exporterOptions` (`:27`) never reads them: it only appends the exporter's no-TLS option under `OTLPInsecure`, so that a certificate variable can't turn TLS back on. The OpenTelemetry SDK reads `OTEL_EXPORTER_OTLP_CERTIFICATE` and the client certificate and key variables when `OTLPInsecure` is false, as the README's "Environment variables" section says. A comprehension seat read the comment as crediting `exporterOptions` with certificate handling the SDK does, and two more named the certificate claim at `exporterOptions` as resting on SDK behaviour the repo can't show.

The comment sits in a place the seats found hard to read, so the change makes that place easier to read: one sentence that names who reads the variables and when they are overridden. A comment only, so the release is a patch.

Scores: L 1, a comment of two lines. E 2, only review reads a comment. I 1, cosmetic. S 1. Code health by 1.

Touches:

- `internal/core/otlp_exporter_config.go`: `exporterEndpoint` (small)

### 21. Define the public types in the root package, so pkg.go.dev shows `Options`' fields and every method.

`telemetry.go` aliases `Options`, `Logger`, `SpanLogger`, `Tracer` and `Telemetry` from `internal/core`. pkg.go.dev renders such an alias without fields or methods (Go issue 44905), checked on v0.0.3 at https://pkg.go.dev/github.com/Timewave-AB/go-telemetry during the release review of 0.1.0. An IDE and the README still show them. The owner chose on 2026-12-03 to ship 0.1.0 with the aliases and fix this in 0.1.1; replacing an alias with a type of the same name doesn't break callers. Keep `internal/core` unexported helpers out of the public surface when the types move.

Touches:

- `telemetry.go`
- `api_test.go`
- `internal/core/options.go`: lines 36-124
- `internal/core/bundle.go`
- `internal/core/logger.go`
- `internal/core/tracer.go`
- `internal/core/init.go`: lines 22-82

The change in `internal/core` is not predictable: it depends on whether the root package wraps the types of `internal/core` or takes over their definitions and methods. So the files that define the five types are listed whole, and where the definitions move, their tests in `internal/core` change too.
