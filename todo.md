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
| 14 | 0.1.0 |  |  | **Return an error from Init for a TraceSampleRatio below 0 or above 1, and give `sampler` one always-sample branch.** | 1 | 1 | 2 | 2 | 2 | code health by 2, 3 by 2 | 8.3 |
| 3 | 0.1.0 |  |  | **Drop the Jira ticket ID from the pull request template, as AGENTS.md says.** | 1 | 2 | 1 | 2 | 1 | code health by 2 | 5.2 |
| 16 | 0.1.0 |  |  | **Format every Go file with gofmt, and fail `./run-tests.sh` on a file gofmt would change.** | 2 | 1 | 1 | 2 | 2 | code health by 2 | 4.4 |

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

### 14. Return an error from Init for a TraceSampleRatio below 0 or above 1, and give `sampler` one always-sample branch.

Today `sampler` reads a ratio above 1 as 1 and a negative ratio as 0, and nothing documents either. Its `<= 0` and `>= 1` branches return the same sampler. The README and the `Options` comment say `(0,1]` switches to ratio-based sampling, yet 1 always samples. Three of the four comprehension seats named `sampler` as a hard place at PR #32.

`validate` in `init.go` returns an error for a ratio below 0 or above 1, as it does for an `OTLPEndpoint` with a scheme. `sampler` then has one branch for 0 and 1, which always sample, and one for the ratios between them. The README's Configuration table and the `Options` comment say what 0, 1 and the values between them do, and that Init rejects the rest.

Choice: reject the ratio, rather than keep the clamp and document it. A ratio outside the range is a caller's mistake, such as 10 written for 10%, and the clamp turns it into sampling every trace without a word. It makes a config that works today fail at Init, which is cheapest now: the package is at 0.x and no project uses it yet. It adds no option, and one rule to the README in place of two clamps to explain.

Write the tests first, in `init_test.go`: Init returns an error for -0.1 and for 1.1, and accepts 0, 0.5 and 1.

Touches:

- `internal/core/init.go`: `validate` (small)
- `internal/core/otlp_traces.go`: `sampler`
- `internal/core/options.go`: `Options` (small)
- `internal/core/init_test.go`
- `README.md`: `### Configuration` (small)

### 3. Drop the Jira ticket ID from the pull request template, as AGENTS.md says.

`.github/pull_request_template.md` asks for a `TW-XXXX` title in Swedish; AGENTS.md says this repo doesn't use Jira and titles carry no ticket ID. Three seats flagged the contradiction.

Touches:

- `.github/pull_request_template.md`

### 16. Format every Go file with gofmt, and fail `./run-tests.sh` on a file gofmt would change.

Today `internal/core/otlp_transport_test.go` and `internal/core/resource.go` are not gofmt-formatted on `main`, and nothing checks it: the `test` service runs only `go vet` and `go test -race`. A stability reviewer found the drift by hand in one chunk's own lines.

Format both files. Then make the `test` service's command fail when `gofmt -l .` prints a file, before `go vet` runs, and name the files in its output. Check it by leaving one file unformatted and seeing `./run-tests.sh` fail on it. The README's Development & testing section says the tests also check formatting.

Touches:

- `compose.yml`: `services.test` (small)
- `internal/core/otlp_transport_test.go`
- `internal/core/resource.go`
- `README.md`: `## Development & testing` (small)
