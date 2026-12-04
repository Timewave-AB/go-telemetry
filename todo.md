# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 22`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 20 | 0.1.1 |  | owner | **Reach the comprehension floor: give error reporting, the `Level` gate and value rendering one owner each in `internal/core`.** | 3 | 2 | 3 | 6 | 6 | code health by 5 | 1.8 |
| 21 | 0.1.1 |  |  | **Define the public types in the root package, so pkg.go.dev shows `Options`' fields and every method.** | 3 | 2 | 3 | 6 | 6 | 3 by 3 | 1.0 |

## Details

### 20. Reach the comprehension floor: give error reporting, the `Level` gate and value rendering one owner each in `internal/core`.

The scoring runs on PR #45 put Locality at a mean of 6.88, under the floor of 7.0; Navigation 7.75, Shape 7.38, Self-sufficiency 7.25 and Overall 7.38 hold it. No public behaviour changes. The seats named these places against Locality:

- `internal/core/handler_multi.go:29` errorReporter and `:45` writeError: one atomic counter is shared by every goroutine and by two entry points with different drop rules, in a file named for fan-out, with its deadlock limit documented on `Options.OnError`. Move it to a file of its own, with the whole rule stated beside it.
- `internal/core/init.go:145` logOutputs, `handler_multi.go:13`, `handler_builtin.go:16`, `otlp_logs.go:35` levelProcessor and `:63` severityFor: the `Level` gate holds only because four places in three files agree, and nothing says why the collector side gates again. Give the gate one owner, and state there who reaches the provider past `multiHandler`.
- `internal/core/handler_json.go:49` writeJSONValue: repeats `writeValue` (`handler_text.go:62`) kind by kind, kept in step only by a comment. Classify a value's kind once.
- `internal/core/init.go:28` Init and `:64` SetErrorHandler: order-dependent steps, `logsOn` decided apart from the other two signals, and a process-wide error handler where the last Init wins. State the order and its reasons at `Init`.
- `internal/core/init.go:76` initWith: the startup warning drops the OTLP handler with `outputs[:len(outputs)-1]`, which holds only while `logOutputs` appends that handler last. Both seats of the 0.1.0 release review's paired ruling named it. Have `logOutputs` return the OTLP handler apart from the others.

Scored L 3 for several components, E 2 since the concurrency rule of `errorReporter` is checked mostly by review, and I 3 since every consumer runs this code.

Touches:

- `internal/core/error_reporter.go`
- `internal/core/handler_multi.go`: lines 10-17 (small), lines 19-54, lines 56-72 (small)
- `internal/core/init.go`: lines 22-30, lines 52-80, lines 147-159
- `internal/core/options.go`: lines 67-88 (small)
- `internal/core/otlp_logs.go`: lines 15-67
- `internal/core/otlp_level_test.go`: lines 185-226 (small)
- `internal/core/handler_builtin.go`: lines 14-35 (small)
- `internal/core/handler_json.go`: lines 47-74
- `internal/core/handler_text.go`: lines 59-81
- `internal/core/level.go`

Two of these are not predictable. `error_reporter.go` is a new file whose name the chunk chooses. The `Level` gate's owner may land in `level.go` or in a new file, so `level.go` is listed whole.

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
