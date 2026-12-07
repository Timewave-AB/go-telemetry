# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 27`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 26 | 0.2.0 |  |  | **State in the README that `Init` never contacts the collector and returns an error only for invalid `Options`.** | 1 | 1 | 1 | 1 | 1 | 3 by 3 | 7.2 |
| 24 | 0.2.0 |  |  | **Let a caller choose which signals `OTLPEndpoint` exports, so a program can send only its logs to a collector.** | 2 | 2 | 2 | 4 | 3 | 1 by 4 | 6.3 |
| 25 | 0.2.0 |  |  | **Export `ParseLevel`, so a program can check a level name at startup by the same rules as `Init`.** | 1 | 1 | 1 | 1 | 2 | 1 by 2 | 4.2 |

## Details

### 26. State in the README that `Init` never contacts the collector and returns an error only for invalid `Options`.

`TestFailingCollectorNeverBlocksTheProgram` shows that `Init` succeeds against a collector that is silent, closed or refusing data. The README doesn't promise it, so a caller can't tell whether an `Init` error means bad configuration or a collector that is down. queue-worker therefore keeps a stdout-only fallback for an `Init` failure (`InitOrFallback` and `StdoutLogger`), which only an invalid option can reach.

With the promise in `## Behavioural contract` and on `Init`, a caller treats an `Init` error as a configuration error and stops at startup, and telemetry faults after startup go to `OnError`.

Touches:
- `README.md`: `## Behavioural contract` (small)
- `init.go`: `Init` (small)

### 24. Let a caller choose which signals `OTLPEndpoint` exports, so a program can send only its logs to a collector.

Today a non-empty `OTLPEndpoint` turns on logs, traces and metrics together. queue-worker wants its logs in the collector but has no traces or metrics. To get that, it builds its own `otlploghttp` exporter, checks the collector's host itself and passes the exporter as `LogExporter`, about 40 lines plus tests. files-handler will need the same when it moves to this package.

Add an option that names the signals `OTLPEndpoint` exports. Its zero value keeps all three, so no caller changes and goal 4 holds: one `Init` still sets up everything by default. A signal left out gets the noop provider, as with an empty `OTLPEndpoint`, and its exporter override still turns it on.

The spelling is new public API that callers write, such as a set like `Signals: telemetry.SignalLogs` or one boolean per signal, so a panel of readers from `## Audience` picks it before it ships. Goal 1's counter-signal counts options against users: two programs need this one.

Touches:
- `options.go`: `Options`
- `init.go`: `signalsOn`, `validate` (small)
- `README.md`: `### Configuration`, `## Behavioural contract`
- `api_test.go`: `TestPublicAPISurface` (small)
- `options_test.go`

### 25. Export `ParseLevel`, so a program can check a level name at startup by the same rules as `Init`.

A program that reads the level from its environment wants to stop at startup with a message naming its own variable, such as `LOG_LEVEL`. Today it can only copy the five names. queue-worker does, and files-handler's copy already differs: it accepts `trace`, `notice`, `critical`, `alert` and `emergency`, which `Init` refuses.

Export the parser `Init` uses as `ParseLevel(name string) (slog.Level, error)`, with the same rules: any letter case, `warning` for `warn`, empty for `info`. `Init` keeps calling it, so the two can't drift.

Touches:
- `level.go`: `parseLogLevel`
- `init.go`: `validate` (small)
- `README.md`: `## Log levels` (small)
- `api_test.go`: `TestPublicAPISurface` (small)
- `level_test.go`
