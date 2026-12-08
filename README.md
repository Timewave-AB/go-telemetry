# go-telemetry

Opinionated OpenTelemetry bootstrap for Go services. One `Init` call wires
logs, traces, and metrics against the same OTLP collector and returns a
bundle of handles.

Built and maintained by [Timewave](https://timewave.se).

## Goals

The package is meant for any program, including public ones outside Timewave, and its code is meant to stay maintainable for seven years or more.

1. **Achieve:** Be the obvious choice for anyone who needs a logger in Go, without breaking any goal below.
   - Signal: projects that pick this package for their logging rise.
   - Counter-signal: options and public API grow faster than the projects that use them.
   - Why: a package that wins users by adding every option gets harder to choose, not easier.
2. **Achieve:** Keep up with OpenTelemetry Go without breaking callers.
   - Signal: days from an upstream OpenTelemetry Go release to a tagged release here fall.
   - Counter-signal: releases that make a caller change code rise.
   - Why: keeping up helps only while upgrading stays a version bump for callers.
3. **Achieve:** A developer or an agent adopts the package, or upgrades it, by reading this README alone.
   - Signal: questions about using the package that this README doesn't answer fall.
   - Counter-signal: the README grows faster than the public API.
   - Why: a README that answers everything by growing without limit stops being read.
4. **Maintain:** One `Init` call sets up logs, traces and metrics, and a program needs no other OpenTelemetry wiring for normal use.
5. **Maintain:** Telemetry never takes a program down: a collector that is slow, down or refusing data doesn't crash, block or slow the program, and every log output besides the collector still gets each record.
6. **Maintain:** A program that configures no output writes the plain-text format to stdout, and each built-in format writes the same way in every program that uses it.
7. **Maintain:** Never touch the process's OpenTelemetry globals unless the caller asks.

## Audience

Developers and agents writing Go programs that log to the console, to an
OTLP collector, or both. They rely on the API and behaviour this README
describes, on the fixed built-in log formats, and on semver: a change
that breaks a caller ships only in a major release, or in a minor one
before 1.0.0.

## Install

```sh
go get github.com/Timewave-AB/go-telemetry
```

The package needs Go 1.26 or later. Before you upgrade, read
[`CHANGELOG.md`](CHANGELOG.md): each entry that opens with **Breaking:** says
what to change.

## Usage

### Bootstrap

With these imports, in `main`:

```go
import (
	"context"

	"github.com/Timewave-AB/go-telemetry"
)

ctx := context.Background()
tel, err := telemetry.Init(ctx, telemetry.Options{
	Level:          "info",
	OTLPEndpoint:   "otel-collector:4317", // empty disables OTLP entirely
	OTLPInsecure:   false,                 // TLS; set true for a collector without TLS, such as a local one
	ServiceName:    "queue-worker",
	ServiceVersion: "",                      // empty → debug.ReadBuildInfo()
	Transport:      telemetry.TransportGRPC, // default; or TransportHTTP
})
if err != nil {
	panic(err)
}
defer tel.Shutdown(ctx)

tel.Logger.Info("started", "workers", 4)
```


### Spans, with a logger that auto-correlates

`tel.Tracer.Start` returns the child context and a `*SpanLogger` bound
to the new span. The records that `log.Info(...)` calls through it send to
the collector are tagged with the span's `trace_id` and `span_id` — no need
to thread the context through every log call. With traces on, the built-in
text and JSON formats write both IDs on each of those lines too. End the span
via `log.Span().End()`.

In a function that has `ctx` and `username` and returns nothing:

```go
ctx, log := tel.Tracer.Start(ctx, "login")
defer log.Span().End()

log = log.With("username", username)
log.Info("user is trying to login")

if err := authenticate(ctx, username); err != nil {
	log.Span().RecordError(err)
	log.Error("login failed", "err", err)
	return // or `return err`, where the function returns an error
}

log.Info("login succeeded")
```

Nested spans work the same way — pass the returned `ctx` to the next
`Start`, and each per-span logger correlates to its own span:

```go
ctx, log := tel.Tracer.Start(ctx, "request")
defer log.Span().End()
log.Info("received")

ctx, inner := tel.Tracer.Start(ctx, "db.query")
defer inner.Span().End()
inner.Info("querying") // tagged with the inner span
```

The top-level `tel.Logger` is a separate `*Logger` type with no span
binding. `Debug`, `Verbose`, `Info`, `Warn` and `Error` emit with
`context.Background()`: use them for process-wide messages (startup,
shutdown, periodic stats) where there is no active span.

Where the `ctx` you hold already carries a span, pass it to `DebugContext`,
`VerboseContext`, `InfoContext`, `WarnContext` or `ErrorContext`. The record
sent to the collector correlates to that span, and you don't start a new one.
Use a `SpanLogger` instead when the code starts its own span.

An `otelhttp` handler puts a span in the request's `ctx` only when it is
given this package's tracer provider and propagator; `Init` doesn't set the
OTel globals it would otherwise use (see "Reaching the underlying handles").

```go
h := tel.OTel()
handler := otelhttp.NewHandler(mux, "server",
	otelhttp.WithTracerProvider(h.TracerProvider),
	otelhttp.WithPropagators(h.Propagator))

// Inside a handler on mux:
tel.Logger.InfoContext(r.Context(), "request received", "path", r.URL.Path)
```

### Joining an incoming trace

When a reverse-proxy (or any upstream) sends a W3C `traceparent`,
`tel.Tracer.Extract` reads it from the incoming carrier and returns a
context. The next `Start` then makes the service's span a child of the
upstream span, in the *same* trace — so the service shows up under the
proxy's request in Tempo/Grafana instead of in a detached trace. A
missing or invalid header falls back to a fresh trace; `Extract` never
errors.

In an HTTP handler, with `r` the `*http.Request`:

```go
import (
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

ctx := tel.Tracer.Extract(r.Context(), propagation.HeaderCarrier(r.Header))
ctx, log := tel.Tracer.Start(ctx, "GET /thing", trace.WithSpanKind(trace.SpanKindServer))
defer log.Span().End()
log.Info("handling request")
```

`Extract` uses the composite propagator (`TraceContext` + `Baggage`) also
exposed at `tel.OTel().Propagator` — it just saves you wiring the
extraction by hand. It accepts any `propagation.TextMapCarrier`; wrap an
`http.Header` with `propagation.HeaderCarrier`, or a `map[string]string`
with `propagation.MapCarrier`.

### Metrics

```go
jobs, _ := tel.Meter.Int64Counter("jobs.processed")
jobs.Add(ctx, 1)
```

`tel.Meter` is the standard OpenTelemetry `metric.Meter` — no wrapper.

### Configuration

| Field                  | Required | Default       | Notes                                                  |
|------------------------|----------|---------------|--------------------------------------------------------|
| `ServiceName`          | yes      | —             | Emitted as `service.name` on every signal.             |
| `ServiceVersion`       | no       | `ReadBuildInfo` → `"unknown"` | Emitted as `service.version`.        |
| `OTLPEndpoint`         | no       | `""`          | `""` disables OTLP (logs reach only `LogHandlers`, noop traces/metrics), except for a signal whose exporter override is set. |
| `OTLPSignals`          | no       | all three     | The signals `OTLPEndpoint` exports, such as `[]telemetry.Signal{telemetry.SignalLogs}` to send only logs. See below. |
| `Transport`            | no       | `TransportGRPC` | `TransportGRPC` (port 4317) or `TransportHTTP` (port 4318). |
| `OTLPInsecure`         | no       | `false` (TLS) | Set `true` for a collector without TLS, such as one on localhost. |
| `Level`                | no       | `info`        | `error`/`warn`/`info`/`verbose`/`debug` (case-insensitive; `warning` also works). |
| `TraceSampleRatio`     | no       | `0` (always)  | `0` and `1` → always sample; between them → ratio-based sampling; `Init` rejects any other value. |
| `MetricExportInterval` | no       | SDK default (60s) | How often metrics are pushed. `Init` rejects a negative value. |
| `LogExporter`          | no       | OTLP              | Override the log exporter (tests, non-OTLP backends). |
| `LogHandlers`          | no       | plain text on stdout | Where log lines go, and in which format. See [Log outputs](#log-outputs). |
| `TraceExporter`        | no       | OTLP              | Override the trace exporter.                          |
| `MetricExporter`       | no       | OTLP              | Override the metric exporter.                         |
| `OnError`              | no       | nil               | Receives the errors that happen after `Init` returns. See [OnError](#onerror). |

- `OTLPEndpoint` is `host[:port]` without a scheme or a path: `Init` returns
  an error for a URL such as `http://collector:4318`, and for
  `collector:4318/v1/logs`. `Init` also returns an error for a value that
  isn't a valid host and port: an empty host, as in `:4317`, an empty port,
  as in `collector:`, a port that isn't a number from 1 to 65535, and an IPv6
  address with a zone, such as `fe80::1%eth0`. A collector behind a URL path,
  such as a gateway under `/otlp`, needs exporters of your own in
  `LogExporter`, `TraceExporter` and `MetricExporter`.
- If `OTLPEndpoint` has no port, the default port for the chosen transport
  is filled in automatically.
- `OTLPSignals` lists the signals `OTLPEndpoint` exports, from
  `SignalLogs`, `SignalTraces` and `SignalMetrics`. Empty, the default,
  means all three, so a program that leaves it out keeps exporting all
  three. A signal left out gets a noop provider, as when `OTLPEndpoint` is
  empty, and its exporter override still turns it on. An empty
  `OTLPEndpoint` disables OTLP whatever `OTLPSignals` holds. `Init` returns
  an error for a value that isn't one of the three, even then.
- Setting a per-signal exporter override enables that signal even when
  `OTLPEndpoint` is empty.
- When `Init` can't detect a resource attribute, such as `process.owner` for
  a user without a passwd entry, it still returns a working bundle. It logs
  the error once to `LogHandlers`, or to stdout without them, at `warn`, so
  `Level: "error"` drops it. That one record isn't exported over OTLP, and a
  failed write of it doesn't call `OnError`.

### OnError

`OnError` receives the errors that happen after `Init` returns:

- an error of the OpenTelemetry SDK, such as a failed export or a dropped
  batch;
- a failed write of a log output.

Without `OnError`, a write error is dropped, and an SDK error goes to
OpenTelemetry's own error handler, which by default prints it to stderr
through Go's `log` package. With or without `OnError`, `Flush` and `Shutdown`
may also return an export error.

- `OnError` must be safe for concurrent calls. A write error calls it on the
  goroutine that logged, before the log call returns. An SDK error calls it
  on the goroutine that raised it, usually the SDK's own.
- Setting `OnError` makes `Init` install it with `otel.SetErrorHandler`, the
  one OpenTelemetry global `Init` ever sets. OpenTelemetry has one error
  handler per process, so when several `Init` calls set `OnError`, the last
  one receives the SDK errors of them all. It can start receiving them before
  `Init` returns, so it must not read the bundle `Init` returns unless the
  caller publishes the bundle with synchronization, such as an `atomic.Pointer`,
  and the callback checks that it is set.
- `OnError` may log through the same bundle, with three limits:
  - While it handles a write error, the write errors of other log calls, on
    any goroutine, are dropped, so a failing output can't call it without
    end.
  - While it handles an SDK error, a write error of its own log call reaches
    `OnError` again, inside the first call and on the same goroutine, so don't
    hold a lock across a log call. A record it logs about a failed OTLP export
    joins the next export, and if that one fails too, `OnError` runs again:
    log only what you can bear to see repeated while the collector is down.
  - A custom `LogHandlers` entry that exports through
    `sdklog.NewSimpleProcessor` calls `OnError` again on the logging
    goroutine when its export fails, and the write-error limit doesn't stop
    that: `OnError` must not log through that handler.
- `OnError` must not end a span of a provider you built with a simple span
  processor (`sdktrace.WithSyncer`). When the span's export fails, `OnError`
  runs on the goroutine that ended the span, while the processor holds its
  export lock, so ending another span of that provider there deadlocks.

### Environment variables

The OTLP exporters and the SDK read OpenTelemetry's standard environment
variables. To authenticate to a collector, set `OTEL_EXPORTER_OTLP_HEADERS`:

```sh
OTEL_EXPORTER_OTLP_HEADERS="Authorization=Basic%20dXNlcjpwYXNz"
```

Headers are comma-separated `key=value` pairs, with each value URL-encoded.
The exporters report a malformed value with its text to stderr, also when
`OnError` is set, so a secret in it can reach your logs.

These variables act on the bundle:

- `OTEL_EXPORTER_OTLP_HEADERS`, `OTEL_EXPORTER_OTLP_TIMEOUT` and
  `OTEL_EXPORTER_OTLP_COMPRESSION`.
- `OTEL_EXPORTER_OTLP_CERTIFICATE`, `OTEL_EXPORTER_OTLP_CLIENT_CERTIFICATE`
  and `OTEL_EXPORTER_OTLP_CLIENT_KEY`, when `OTLPInsecure` is false.
- The same variables for one signal, such as
  `OTEL_EXPORTER_OTLP_LOGS_HEADERS`.
- `OTEL_RESOURCE_ATTRIBUTES` adds resource attributes. `ServiceName` and
  `ServiceVersion` win over a `service.name` or `service.version` in it.
- `OTEL_BSP_*` and `OTEL_BLRP_*` tune the span and log batches.
- `OTEL_METRIC_EXPORT_INTERVAL`, while `MetricExportInterval` is zero.

`Options` wins over these:

- `OTEL_EXPORTER_OTLP_ENDPOINT` and its per-signal forms don't turn export on
  and don't change where it goes. Only `OTLPEndpoint` does.
- `OTEL_EXPORTER_OTLP_INSECURE` and the endpoint variable's scheme don't
  change whether TLS is used. Only `OTLPInsecure` does.
- `OTEL_EXPORTER_OTLP_PROTOCOL` doesn't choose between gRPC and HTTP. Only
  `Transport` does.
- `OTEL_TRACES_SAMPLER` isn't read. `TraceSampleRatio` sets the sampler.
- `OTEL_SERVICE_NAME` never replaces `ServiceName`.

## Log outputs

With `LogHandlers` empty, every record is written to stdout as plain text.
Set `LogHandlers` to choose the outputs yourself. Each one is a
`slog.Handler`: a built-in format writing to any `io.Writer`, or a handler of
your own.

```go
tel, err := telemetry.Init(ctx, telemetry.Options{
	ServiceName: "queue-worker",
	LogHandlers: []slog.Handler{
		telemetry.NewJSONHandler(os.Stdout),
		telemetry.NewTextHandler(logFile), // any io.Writer
		auditHandler,                      // any slog.Handler
	},
})
```

- A non-empty list replaces the stdout default: nothing is written to stdout
  unless a handler in the list writes there.
- The OTLP export is not in the list. It stays on whenever
  `LogExporter` is set, or `OTLPEndpoint` is set and `OTLPSignals` is empty or
  lists `SignalLogs`.
- A record below `Level` reaches no handler. At or above `Level`, a handler's
  own `Enabled` still decides.
- One handler failing doesn't stop the others. Its error reaches
  [`OnError`](#onerror) where that is set, and is otherwise dropped.
- Your own handler receives the `ctx` of the log call. Read the span from it
  with `trace.SpanContextFromContext` to write trace IDs.
- `slog.NewJSONHandler` and `slog.NewTextHandler` work as handlers of your
  own. They write slog's formats, without trace IDs and with `VERBOSE` as
  `DEBUG+2`. They drop `verbose` and `debug` records unless you set
  `slog.HandlerOptions.Level`.
- `Init` returns an error for a `nil` handler.
- The built-in handlers write synchronously: a writer that blocks, such as a
  stalled stdout, blocks every goroutine that logs. Where that matters to
  your program, wrap the writer in one that buffers or drops.

## Log format

Both built-in formats are fixed by design: neither has an option, so a record
looks the same in every program that uses the format.

`telemetry.NewTextHandler` writes plain text:

```
2026-05-24T14:02:11Z [INFO] msg="started" workers=4
```

- Timestamps are RFC 3339 in UTC, to the second.
- Levels render as `ERROR`, `WARN`, `INFO`, `VERBOSE`, `DEBUG`.
- Attributes are sorted alphabetically per record.
- Numbers, booleans, durations and `time.Time` (RFC 3339, UTC) are written
  bare; every other value is quoted, so a value can never run into the next
  field.
- Groups become dotted prefixes: `req.id="abc"`.
- A key is written bare, group names included, unless it is empty, isn't
  valid UTF-8, or holds a space, `=`, `"` or a character that isn't
  printable, such as a newline. Such a key is quoted whole, like a value:
  `"a b"="v"`. So a key built from untrusted input can't end its field early
  or start a new line. It can still be named `msg`, `span_id` or `trace_id`,
  so don't let untrusted input choose a key.
- A record carries `span_id` and `trace_id` when its `ctx` holds a valid
  span: it is logged through a `SpanLogger` while traces are on
  (`OTLPEndpoint` exports them, or `TraceExporter` is set), or through a `...Context`
  method with a `ctx` that holds a span. Both stand in sorted place among
  the attributes, without a group prefix. A `tel.Logger.Info` call carries
  neither, since it has no `ctx`.

`telemetry.NewJSONHandler` writes one JSON object per line:

```
{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"started","workers":4}
```

- `time`, `level` and `msg` come first. `time` is RFC 3339 in UTC, and keeps
  the fraction of a second: up to nine digits, without trailing zeros.
- The attributes follow under the same keys and in the same order as in
  plain text, `span_id` and `trace_id` included.
- Integers, floats and booleans are JSON numbers and booleans. Every other
  value is a string holding what plain text writes, without its quoting: a
  duration is `"1.5s"`. `NaN` and infinite floats are strings too.
- Two attributes with one key give the object that key twice, as
  `slog.NewJSONHandler` does. So don't name an attribute `time`, `level`,
  `msg`, `span_id` or `trace_id`.

### Cost per call

One log call with three attributes. Median of three runs without the race
detector, on Go 1.27.4, linux/amd64, 4 vCPUs of an Intel Xeon Platinum 8175M
at 2.5 GHz. Stdout goes to the null device; the OTLP exporters discard what
they get.

| Logger                        | ns/op |  B/op | allocs/op |
|-------------------------------|------:|------:|----------:|
| plain `slog.TextHandler`      | 2,450 |     0 |         0 |
| `tel.Logger`, stdout only     | 3,300 |   480 |        10 |
| `tel.Logger`, stdout and OTLP | 7,450 | 1,313 |        12 |
| `SpanLogger`, stdout only     | 3,100 |   480 |        10 |
| `SpanLogger`, stdout and OTLP | 7,730 | 1,730 |        17 |

The OTLP rows add the record's conversion and its hand-off to the batch
processor on the caller's goroutine. They leave out wire encoding and
network I/O, since the exporters discard the batch. In the last row traces
are on, so each stdout line also carries `span_id` and `trace_id`. The three
runs of one row differed by up to 39%, so read `tel.Logger` and `SpanLogger`
as the same time per call.

## Log levels

Five levels in slog's "higher value = more important" ordering:

| Name      | Constant                 | slog.Level |
|-----------|--------------------------|-----------:|
| `error`   | `telemetry.LevelError`   | 8          |
| `warn`    | `telemetry.LevelWarn`    | 4          |
| `info`    | `telemetry.LevelInfo`    | 0          |
| `verbose` | `telemetry.LevelVerbose` | -2         |
| `debug`   | `telemetry.LevelDebug`   | -4         |

`Level` takes a name, in any letter case; `warning` also works. Empty means
`info`. `Init` returns an error for any other value.

`Level` also applies to records sent straight through
`tel.OTel().LoggerProvider`, such as a third-party log bridge's: the OTLP
export drops those below it too.

`telemetry.ParseLevel(name) (slog.Level, error)` applies the same rules to any
name. A program that reads its level from an environment variable can call it
at startup and stop with an error that names that variable.

The constants are `slog.Level` values, for code that takes one: a handler of
your own, or `tel.Logger.Slog().Log(ctx, telemetry.LevelVerbose, "msg")`.

## No OTel globals

`Init` never calls `otel.SetTracerProvider`, `SetMeterProvider`,
`SetLoggerProvider`, or `SetTextMapPropagator`. Multiple `Init` calls in
the same process are independent.

The bundle's providers and propagator are reachable via `tel.OTel()`
for wiring third-party instrumentation libraries that ask for them:

```go
import "go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

h := tel.OTel()
client := &http.Client{
	Transport: otelhttp.NewTransport(http.DefaultTransport,
		otelhttp.WithTracerProvider(h.TracerProvider),
		otelhttp.WithPropagators(h.Propagator)),
}
```

Most callers never need `tel.OTel()` — the day-to-day handles
(`Logger`, `Tracer`, `Meter`) cover normal use.

The one exception to "no globals": setting `Options.OnError` installs it as
OpenTelemetry's error handler, as [OnError](#onerror) says. Leaving `OnError`
nil keeps all globals untouched.

### Last-resort global registration

If you discover a dependency that reads `otel.GetTracerProvider()`
unconditionally and silently drops spans, opt in at your `main`:

```go
h := tel.OTel()
otel.SetTracerProvider(h.TracerProvider)
otel.SetTextMapPropagator(h.Propagator)
```

Never call these inside library code — they belong in `main`.

### Reaching the underlying handles

- `tel.Logger.Slog()` / `spanLog.Slog()` return the underlying
  `*slog.Logger` for libraries that take a stdlib logger directly.
- `tel.Tracer.OTel()` returns the underlying `trace.Tracer`.
- `spanLog.Span()` returns the bound `trace.Span` — used to end the span,
  record errors, set attributes, etc.

## Behavioural contract

- `Init` never waits for the collector, so a collector that is silent, down
  or refusing data doesn't make `Init` fail. An `Init` error means one of
  three things: invalid `Options`, a `ctx` that is cancelled or past its
  deadline when `Init` is called (one that ends while `Init` runs can fail it
  too), or a failure in the SDK's own setup, such as its experimental
  self-observability (`OTEL_GO_X_OBSERVABILITY=true`). Treat it as a startup
  error and stop.
  After startup, errors go where [OnError](#onerror) says.
- `OTLPEndpoint == ""` and no exporter overrides: logs go to `LogHandlers`
  (by default stdout);
  traces/metrics use noop providers. No exporters are created, no
  goroutines started.
- A signal is on when `OTLPEndpoint` exports it, which is all three unless
  `OTLPSignals` lists some, or when its exporter override is set. A signal
  that is off uses a noop provider.
- With logs on, logs fan out to `LogHandlers` **and** the configured
  exporter; a downstream failure on one record does not suppress the other
  outputs for that record.
- `Level` gates every output: a record below it is neither printed nor
  exported, so a stricter `Level` (say `error`) reduces collector ingest.
- `tel.Flush(ctx)` runs `ForceFlush` on all enabled providers under the
  caller's `ctx`. Safe to call any number of times.
- `tel.Shutdown(ctx)` flushes and tears down providers under the
  caller's `ctx` — pick a deadline that matches your environment.
  Calling it again doesn't shut anything down and returns the first call's
  error.

## Glossary

- **built-in format**: plain text or JSON, from `NewTextHandler` or
  `NewJSONHandler`.
- **bundle**: the `*Telemetry` that `Init` returns, with its `Logger`,
  `Tracer` and `Meter`.
- **collector**: the OTLP receiver at `OTLPEndpoint`.
- **exporter override**: `LogExporter`, `TraceExporter` or `MetricExporter`,
  which replaces a signal's OTLP exporter.
- **log handler**: a `slog.Handler` in `LogHandlers`, or the default
  plain-text one on stdout where `LogHandlers` is empty. Each is one log
  output.
- **log output**: a place every log call writes to: each log handler, and the
  OTLP export of logs when it is on.
- **OTLP export**: sending a signal to the collector, or to an exporter
  override.
- **signal**: logs, traces or metrics, named by a `Signal` constant.

## Development & testing

Everything runs in Docker — no local Go toolchain needed.

```sh
./run-tests.sh
```

This builds a `golang:1.27-alpine` image, mounts the working tree into
it, and fails, naming each file, if `gofmt -l .` lists one. Otherwise it
runs `go vet ./...`, `staticcheck ./...`, `go test -race ./...` and the
Python tests of `release-tooling/`.
A use of a deprecated API fails the run with staticcheck's SA1019, so the
API is replaced before an upgrade removes it. The module cache and build
cache live in a named volume (`go-cache`), so subsequent runs are fast.

The image also holds [Gremlins](https://gremlins.dev), mutmut and `git`,
which the maintainers use to mutation-test a branch's changed lines.

The same script runs in CI on pull requests and pushes to `main`
(`.github/workflows/test.yml`), and before a release is tagged
(`.github/workflows/release.yml`).

The release workflow tags a version only when `CHANGELOG.md` holds a
heading for it, such as `## 0.1.0`. Before a release, rename
`## Unreleased` to that heading on `main` and add an empty
`## Unreleased` above it. A patch release whose section holds a
**Breaking:** entry is refused, and so is a minor release from v1.0.0 on.
`release-tooling/next_tag.py` holds these checks.
When a run fails after it pushed the tag, don't run it again: create the
release by hand with `gh release create <tag> --generate-notes --title <tag>`.
