# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 13`

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 0.0.4 |  | defect | **Make concurrent logging race-free, so stdout lines never interleave or take another goroutine's group prefix.** | 1 | 1 | 2 | 2 | 2 | 6 by 4 | 34.9 |
| 3 | 0.0.4 |  |  | **Drop the Jira ticket ID from the pull request template, as AGENTS.md says.** | 1 | 2 | 1 | 2 | 1 | code health by 2 | 20.9 |
| 4 | 0.0.4 | 1 | owner | **Reach the comprehension floor: give internal/core one owner per decision, so each piece changes without holding the rest.** | 3 | 2 | 2 | 5 | 6 | code health by 7 | 10.2 |
| 2 | 0.0.4 |  |  | **Make the README say trace_id and span_id reach only the OTLP leg, and name one spelling of the warning level.** | 1 | 2 | 1 | 2 | 1 | 3 by 3 | 7.2 |
| 5 | 0.0.5 |  |  | **Prove that a collector that accepts connections and never answers doesn't block Init, a log call, a span or Shutdown past its deadline.** | 2 | 2 | 1 | 3 | 3 | 5 by 9 | 28.1 |
| 7 | 0.0.5 |  |  | **Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.** | 2 | 2 | 2 | 4 | 2 | 2 by 7 | 14.4 |
| 6 | 0.0.5 |  |  | **Prove that one Init call delivers logs, traces and metrics to an OTLP collector, over gRPC and over HTTP.** | 2 | 2 | 1 | 3 | 4 | 4 by 6 | 12.5 |
| 8 | 0.0.5 |  |  | **Turn the README's examples into Example tests, so pkg.go.dev shows them and an example that drifts from the API fails the gate.** | 2 | 1 | 1 | 2 | 3 | 3 by 5 | 7.5 |
| 9 | 0.0.5 |  |  | **Benchmark a log call with stdout only and with stdout plus OTLP, and state the cost in the README.** | 1 | 2 | 1 | 2 | 2 | 1 by 3 | 6.3 |
| 12 | 0.1.0 | 4 |  | **Make log outputs pluggable: Options takes a list of writers, with built-in plain text and JSON writers and any custom writer the caller makes.** | 3 | 2 | 2 | 5 | 5 | 1 by 8 | 5.1 |
| 10 | 0.1.0 | 12 |  | **Write trace_id and span_id in every built-in format for each record logged inside a span.** | 2 | 2 | 2 | 4 | 3 | 1 by 7 | 11.1 |
| 11 | 0.1.0 |  |  | **Add context-taking log methods to Logger, so a record logged with a request's context correlates to the span in it.** | 1 | 1 | 1 | 1 | 2 | 1 by 5 | 10.6 |

## Details

### 1. Make concurrent logging race-free, so stdout lines never interleave or take another goroutine's group prefix.

`buildSlog` builds the root `textHandler` with a nil mutex, and `textHandler.lock` creates one lazily without synchronisation: two goroutines logging at once on the root logger, or cloning it, race on `h.mu` and can hold different mutexes, so their writes interleave. `appendAttr`'s `append(groups, a.Key)` can also write into spare capacity of `h.groups` that concurrent `Handle` calls share, once a handler has three or more groups, so one record can print another's group prefix. All four comprehension seats named the mutex as the hardest place (`internal/core/handler_text.go:98`, Locality).

Create the mutex wherever a `textHandler` is built, so `lock` no longer mutates, and copy the group slice before appending in `appendAttr`. First write a test that logs from many goroutines, through the root logger and through a handler with three groups, and fails under `go test -race`.

Touches:

- `internal/core/handler_text.go`: lines 21-27, lines 61-63, lines 88-122
- `internal/core/init.go`: lines 203-205 (small)
- `internal/core/handler_text_test.go`

### 3. Drop the Jira ticket ID from the pull request template, as AGENTS.md says.

`.github/pull_request_template.md` asks for a `TW-XXXX` title in Swedish; AGENTS.md says this repo doesn't use Jira and titles carry no ticket ID. Three seats flagged the contradiction.

Touches:

- `.github/pull_request_template.md`

### 4. Reach the comprehension floor: give internal/core one owner per decision, so each piece changes without holding the rest.

The scoring run at PR #16 (1c598ed) scored Navigation 7.13, Locality 6.00, Shape 6.88, Self-sufficiency 6.63 and Overall 6.63, under the floor of 7.0. Aim at Locality first, then Shape and Self-sufficiency, until every mean reaches 7.0. The seats' places:

- Locality: `internal/core/init.go:203` `buildSlog`: OTLP log fan-out is decided by a type assertion on Init's noop placeholder, not by `logsOn`; the stdout-before-bridge order (:209) is implicit, and stdout write errors reach OnError only when OTLP is on.
- Locality: `internal/core/otlp_logs.go:65` `newLogExporter` (with `otlp_traces.go:26`, `otlp_metrics.go:29`): endpoint and TLS handling copied across three files and two transports, where the next connection option will rot.
- Locality: `internal/core/init.go:65` `Init`: a process-global `otel.SetErrorHandler` that a later Init overwrites, against "Multiple Init calls are independent"; `OnError` runs synchronously in the log path with no word on re-entry.
- Shape: `internal/core/init.go:65` `Init`: 95 lines; init.go carries six units; the ServiceVersion check at :73 can never fire, and `options.go:34` calls ServiceVersion required while it falls back to "unknown".
- Self-sufficiency: `internal/core/handler_multi.go:27` `multiHandler.Handle`: whether the OTLP leg can block the caller (goal 5) is answered only in SDK source; state it where the batch processors are built.
- Self-sufficiency: `internal/core/otlp_logs.go:59` `severityFor`: the otelslog severity offset is taken on trust.
- Shape: `internal/core/options.go:97` `resolveOTLPEndpoint`: the IPv6 LastIndex trick is unexplained, and a scheme is silently read as a port.

One refactor, not touch-ups: let `Init` pass `logsOn` to `buildSlog`, pull the shared exporter config into one helper, split the bundle's types and shutdown/flush out of init.go, fix the ServiceVersion story, and state the non-blocking and severity rules where they're enforced.

Item 1 goes first: both change `buildSlog`, and the race fix is the smaller, urgent change.

Touches:

- `internal/core/init.go`: lines 35-260
- `internal/core/options.go`: lines 34-40 (small), lines 97-110
- `internal/core/otlp_logs.go`: lines 14-84
- `internal/core/otlp_traces.go`: lines 13-45
- `internal/core/otlp_metrics.go`: lines 13-48
- `internal/core/handler_multi.go`: lines 9-42 (small)
- `internal/core/bundle.go`
- `internal/core/otlp_exporter_config.go`
- `internal/core/init_test.go`

### 2. Make the README say trace_id and span_id reach only the OTLP leg, and name one spelling of the warning level.

README "Spans, with a logger that auto-correlates" says SpanLogger lines are tagged with `trace_id` and `span_id`, but `textHandler.Handle` ignores the context, so stdout lines never carry them; three seats were misled. The Configuration table lists `warn` and the "Log levels" table `warning`; both parse (`level.go`), and output prints `WARN`.

Touches:

- `README.md`: `### Spans, with a logger that auto-correlates` (small), `### Configuration` (small), `## Log levels` (small)

### 5. Prove that a collector that accepts connections and never answers doesn't block Init, a log call, a span or Shutdown past its deadline.

Goal 5 says telemetry never takes a program down, but nothing tests it: it rests on SDK defaults (`sdklog.NewBatchProcessor`, `sdktrace.WithBatcher`, the periodic metric reader) and on the exporter constructors not dialling during Init. `multiHandler.Handle` calls the bridge on the caller's goroutine. The inherited architect needed 30-60 minutes and SDK source to answer "can this block?".

Start a TCP listener in the test that accepts and never replies, on gRPC and on HTTP. Then check that Init returns at once, that 10,000 log calls and spans finish in well under a second, that stdout still gets every line, and that Shutdown returns by its context's deadline. Where a check fails, file the fix as a defect.

### 7. Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.

`renovate.json` automerges only modules at 1.0 or above. Most of the logs stack is still 0.x (`otel/log`, `otelslog`, the `otlplog` exporters), so each OpenTelemetry Go release waits for a person. Partial updates also broke the build once ("Bump otelslog and otlpmetricgrpc so the stack compiles against otel/log v0.22.0"). Put all of `go.opentelemetry.io/**` in one group so they move together, and automerge the group on a green `vet + race` check. Leave cutting the release to a person.

### 6. Prove that one Init call delivers logs, traces and metrics to an OTLP collector, over gRPC and over HTTP.

`TestInitGRPCTransportBuildsRealProviders` and `TestInitHTTPTransportBuildsRealProviders` show that the providers are built, not that anything arrives. Run an in-process OTLP receiver in the test, a third party's protocol, so a fake is allowed. After a single Init with only `ServiceName` and `OTLPEndpoint` set, check that one log record, one span and one metric arrive, each carrying `service.name`, and that the log record carries the span's trace and span IDs.

### 8. Turn the README's examples into Example tests, so pkg.go.dev shows them and an example that drifts from the API fails the gate.

The README is the only usage guide, and its code blocks are never compiled. Add `Example` functions in the root package for bootstrap, spans with a SpanLogger, joining an incoming trace, metrics and `OTel()` wiring, with `// Output:` where the output is fixed. Keep the README's blocks the same as the examples. A test that compares them is welcome, if it stays small.

### 9. Benchmark a log call with stdout only and with stdout plus OTLP, and state the cost in the README.

Someone choosing a logger asks what it costs per call. Add `Benchmark` functions for a log call with attrs through `tel.Logger` and through a SpanLogger, with stdout only and with an OTLP exporter override that discards. Report allocations. Put one short table in the README beside plain `slog.TextHandler`, and give the Go version and machine.

### 12. Make log outputs pluggable: Options takes a list of writers, with built-in plain text and JSON writers and any custom writer the caller makes.

Today `buildSlog` always writes plain text to `os.Stdout`, beside the OTLP leg. Instead, `Options` takes a list of writers. Each writer pairs a destination with a format: the built-in plain-text writer, a new built-in JSON writer, or a writer the caller implements, for example a `slog.Handler` or a small interface the package defines. With no writers set, the package writes plain text to stdout as today (goal 6). Every writer sits behind the same `Level` gate and the fan-out rules of `multiHandler`: one writer failing doesn't stop the others, and its error reaches `OnError`.

Settle the API's spelling with a bench of Go developers, as `CLAUDE.md` asks for a new config key. Document the built-in JSON format as fixed, like the text one. Rewrite the README's "Log format" section, which today says the format is fixed by design, and the Configuration table. Item 4 goes first, because it reworks `buildSlog`, where the writers are wired. Item 10 then puts the trace IDs into every built-in format.

### 10. Write trace_id and span_id in every built-in format for each record logged inside a span.

Today stdout lines carry no trace IDs, because `textHandler.Handle` ignores its context. Only the OTLP leg correlates, so someone reading `kubectl logs` can't jump from a line to its trace. Three comprehension seats expected the IDs to be there. In each built-in writer from item 12, plain text and JSON, take the span context from the record's context. When the span is valid, write `trace_id` and `span_id`: in plain text, in sorted place among the attributes. This changes what every program writes, which goal 6 allows for all programs alike, so it ships in a minor release. Revert item 2's README note that the IDs reach only OTLP.

### 11. Add context-taking log methods to Logger, so a record logged with a request's context correlates to the span in it.

`Logger` always logs with `context.Background()`. In an HTTP handler whose context already holds a span, for example from `otelhttp` or a Tracer.Start further up, the only way to correlate is to start a new span. Add `DebugContext`, `VerboseContext`, `InfoContext`, `WarnContext` and `ErrorContext`, mirroring slog's names, and document when to use them instead of a SpanLogger.
