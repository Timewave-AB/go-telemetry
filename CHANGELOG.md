# Changelog

## Unreleased

- Indirect dependencies are updated, so a program that uses this package now builds with at least `golang.org/x/net` v0.65.0, `golang.org/x/sys` v0.51.0, `golang.org/x/text` v0.45.0, `github.com/grpc-ecosystem/grpc-gateway/v2` v2.35.0, `github.com/cenkalti/backoff/v7` v7.1.0, `go.opentelemetry.io/proto/slim/otlp` v1.12.0 and newer `google.golang.org/genproto` modules. Callers don't need to change any code.

## 0.2.0

- **Breaking:** `Init` returns an error wrapping `ctx.Err()` when `ctx` is cancelled or past its deadline when it is called. One that ends while `Init` runs can fail it too. Before, only the OTLP/HTTP trace exporter made it fail for such a `ctx`. Call `Init` with a `ctx` that is still live: `context.Background()` is the usual choice.
- **Breaking:** While `OnError` handles an SDK error, a failed write of a log call that `OnError` makes reaches `OnError` again, inside the first call and on the same goroutine, and so does a write error on another goroutine. Before, both were dropped. `OnError` must not hold a lock across a log call: a failed write calls `OnError` again on the same goroutine, which then waits for that lock. While `OnError` handles a write error, other write errors are still dropped.
- `Options.OTLPSignals` chooses which signals `OTLPEndpoint` exports, such as `[]telemetry.Signal{telemetry.SignalLogs}` to send only logs. Left empty, it keeps all three, so no caller changes. A signal left out gets a noop provider, and its exporter override still turns it on.
- A log record's source, which a handler with `AddSource` prints, is now the line that called `Logger` or `SpanLogger`. Before, it was a line inside the package. `Logger` methods given a nil `ctx` use `context.Background()`, as `slog` does.
- `ParseLevel(name) (slog.Level, error)` is exported. It checks a level name by the rules `Init` applies to `Options.Level`: any letter case, `warning` for `warn`, and empty for `info`, so a program can check a level it reads at startup.
- Document in the README and on `Init` that `Init` never waits for the collector, so a collector that is silent, down or refusing data does not make it fail. An `Init` error means invalid `Options`, a `ctx` that is cancelled or past its deadline when `Init` is called, or a failure in the SDK's own setup: treat it as a startup error. The text also says where exporter faults go after startup.
- Document in the README that `Level` also applies to records sent straight through `tel.OTel().LoggerProvider`.

## 0.1.1

- `Init` returns an error for an `OTLPEndpoint` with an unbalanced bracket, such as `[::1`, `::1]` or `[collector`, or with brackets around a host that is not an IPv6 address, such as `[collector]`, where it used to strip the bracket and export to the address left over. Write the endpoint as `host[:port]`, with brackets only around an IPv6 address: `::1`, `[::1]` and `[::1]:4317` still work.
- pkg.go.dev now shows the fields of `Options` and `OTelHandles`, and the methods of `Logger`, `SpanLogger`, `Tracer`, `Telemetry` and `Transport`. The package defines these types itself, where they were aliases of internal ones. No code needs to change.

## 0.1.0
- **Breaking:** The built-in plain-text log format now quotes an attribute key or group name that is empty, isn't valid UTF-8, or holds a space, `=`, `"` or a non-printable character such as a newline, so a key built from untrusted input can't forge a field or a log line. Other keys are written as before. A parser of that format must read a quoted key.
- **Breaking:** The built-in plain-text and JSON log formats now write `trace_id` and `span_id` on every record logged inside a span. A parser that refuses unknown fields must accept the two. Both formats also follow the `slog.Handler` contract for a zero record time, a group without a key and a `LogValuer` that returns a group.
- **Breaking:** `Init` returns an error for a `TraceSampleRatio` below 0 or above 1, or NaN, where it read such a value as 0 or 1. Set it to a value from 0 to 1. Both 0 and 1 always sample, and the README says what the values between them do.
- **Breaking:** `Init` returns an error for an `OTLPEndpoint` that holds a scheme such as `http://` or a path such as `/v1/logs`, or that isn't a valid host and port, where it used to dial a wrong address. That covers an empty host as in `:4317`, an empty port as in `collector:`, a port that isn't a number from 1 to 65535, and an IPv6 address with a zone, such as `fe80::1%eth0`. Set it to `host[:port]`. A bare IPv6 `OTLPEndpoint` gets brackets and the default port.
- **Breaking:** `Init` returns an error for an unknown `Level`, where it used to write a warning to stderr and log at `info`. Set it to `error`, `warn`, `info`, `verbose` or `debug`. An empty `Level` still means `info`.
- **Breaking:** Renamed the constant `telemetry.LevelWarning` to `telemetry.LevelWarn`, as `slog` spells it. Rename it in your code. The README's "Log levels" now lists the five level constants.
- **Breaking:** Replaced `Options.OTLPSecure` with `Options.OTLPInsecure`, so OTLP export uses TLS unless you turn it off. Remove `OTLPSecure: true`, and set `OTLPInsecure: true` for a collector without TLS, such as one on localhost. A program that never set `OTLPSecure` sent without TLS and now uses TLS: set `OTLPInsecure: true` to keep sending to a collector without it. The option alone decides: `OTEL_EXPORTER_OTLP_INSECURE` and the scheme of `OTEL_EXPORTER_OTLP_ENDPOINT` no longer change it.
- **Breaking:** The built-in plain-text log format writes its timestamp as RFC 3339 in UTC, to the second: `2026-05-24T14:02:11Z`, where it wrote `2026-05-24 14:02:11`. A parser of that format must read the new form.
- **Breaking:** `Init` returns an error for a negative `MetricExportInterval`, where it used the SDK's default. Set it to zero for the default.
- Added `Options.LogHandlers`: a list of `slog.Handler`s that replaces the default stdout output. `telemetry.NewTextHandler(w)` and `telemetry.NewJSONHandler(w)` build the two built-in formats for any `io.Writer`, and any handler of your own works too. `Options.Level` gates every handler, and the OTLP log export stays on beside them.
- Document in the README and on `Options.OnError` that `OnError` must be safe for concurrent calls, and that it must not end a span of a provider built with a simple span processor, which deadlocks.
- Write errors on stdout reach `OnError` also when no signal is exported, and `OnError` may log through its own bundle.
- Document the cost of one log call in the README, measured with the new benchmarks, beside plain `slog.TextHandler`.
- Show the README's usage examples on pkg.go.dev as `Example` functions that the tests compile.
- Add `DebugContext`, `VerboseContext`, `InfoContext`, `WarnContext` and `ErrorContext` to `Logger`, so a record logged with a request's context correlates to the span in it.
- Fix a data race in the stdout log handler: lines from goroutines logging at once no longer interleave, and a record no longer prints another goroutine's group prefix.
- Document `warn` as the spelling of the warning level throughout the README, and that `Level` also accepts `warning`.
- `Init` no longer fails when it can't detect a resource attribute, such as `process.owner` in a container whose user has no passwd entry. The bundle works without that attribute, and logs the error once at `warn`.
- Document in the README how to authenticate to a collector, and which `OTEL_*` environment variables the bundle follows.
