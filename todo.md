# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 5`

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | 0.0.4 |  | defect | **Make concurrent logging race-free, so stdout lines never interleave or take another goroutine's group prefix.** | 1 | 1 | 2 | 2 | 2 | 6 by 4 | 34.9 |
| 3 | 0.0.4 |  |  | **Drop the Jira ticket ID from the pull request template, as AGENTS.md says.** | 1 | 2 | 1 | 2 | 1 | code health by 2 | 20.9 |
| 4 | 0.0.4 | 1 | owner | **Reach the comprehension floor: give internal/core one owner per decision, so each piece changes without holding the rest.** | 3 | 2 | 2 | 5 | 6 | code health by 7 | 10.2 |
| 2 | 0.0.4 |  |  | **Make the README say trace_id and span_id reach only the OTLP leg, and name one spelling of the warning level.** | 1 | 2 | 1 | 2 | 1 | 3 by 3 | 7.2 |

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
