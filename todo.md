# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 17`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 7 | 0.1.0 |  |  | **Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.** | 2 | 2 | 2 | 4 | 2 | 2 by 7 | 14.4 |
| 12 | 0.1.0 |  |  | **Make log outputs pluggable: Options takes a list of writers, with built-in plain text and JSON writers and any custom writer the caller makes.** | 3 | 2 | 2 | 5 | 5 | 1 by 8 | 5.1 |
| 10 | 0.1.0 | 12 |  | **Write trace_id and span_id in every built-in format for each record logged inside a span.** | 2 | 2 | 2 | 4 | 3 | 1 by 7 | 11.1 |
| 3 | 0.1.0 |  |  | **Drop the Jira ticket ID from the pull request template, as AGENTS.md says.** | 1 | 2 | 1 | 2 | 1 | code health by 2 | 5.2 |

## Details

### 7. Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.

`renovate.json` automerges only modules at 1.0 or above. Most of the logs stack is still 0.x (`otel/log`, `otelslog`, the `otlplog` exporters), so each OpenTelemetry Go release waits for a person. Partial updates also broke the build once ("Bump otelslog and otlpmetricgrpc so the stack compiles against otel/log v0.22.0"). Put all of `go.opentelemetry.io/**` in one group so they move together, and automerge the group on a green `vet + race` check. Leave cutting the release to a person.

Touches:

- `renovate.json`

### 12. Make log outputs pluggable: Options takes a list of writers, with built-in plain text and JSON writers and any custom writer the caller makes.

Today `buildSlog` always writes plain text to `os.Stdout`, beside the OTLP leg. Instead, `Options` takes a list of writers. Each writer pairs a destination with a format: the built-in plain-text writer, a new built-in JSON writer, or a writer the caller implements, for example a `slog.Handler` or a small interface the package defines. With no writers set, the package writes plain text to stdout as today (goal 6). Every writer sits behind the same `Level` gate and the fan-out rules of `multiHandler`: one writer failing doesn't stop the others, and its error reaches `OnError`.

Settle the API's spelling with a bench of Go developers, as `CLAUDE.md` asks for a new config key. Document the built-in JSON format as fixed, like the text one. Rewrite the README's "Log format" section, which today says the format is fixed by design, and the Configuration table. Item 4 goes first, because it reworks `buildSlog`, where the writers are wired. Item 10 then puts the trace IDs into every built-in format.

Touches:

- `internal/core/options.go`: lines 40-95
- `internal/core/init.go`: lines 203-212
- `internal/core/writers.go`
- `internal/core/handler_json.go`
- `internal/core/writers_test.go`
- `telemetry.go`
- `README.md`: `### Configuration`, `## Log format`

### 10. Write trace_id and span_id in every built-in format for each record logged inside a span.

Today stdout lines carry no trace IDs, because `textHandler.Handle` ignores its context. Only the OTLP leg correlates, so someone reading `kubectl logs` can't jump from a line to its trace. Three comprehension seats expected the IDs to be there, as the README's "Spans, with a logger that auto-correlates" section promises. In each built-in writer from item 12, plain text and JSON, take the span context from the record's context. When the span is valid, write `trace_id` and `span_id`: in plain text, in sorted place among the attributes. This changes what every program writes, which goal 6 allows for all programs alike, so it ships in a minor release. Make the README's Spans and "Log format" sections say which formats carry the IDs.

Touches:

- `internal/core/handler_text.go`: lines 38-64
- `internal/core/handler_json.go`
- `internal/core/handler_text_test.go`
- `README.md`: `### Spans, with a logger that auto-correlates` (small), `## Log format` (small)

### 3. Drop the Jira ticket ID from the pull request template, as AGENTS.md says.

`.github/pull_request_template.md` asks for a `TW-XXXX` title in Swedish; AGENTS.md says this repo doesn't use Jira and titles carry no ticket ID. Three seats flagged the contradiction.

Touches:

- `.github/pull_request_template.md`
