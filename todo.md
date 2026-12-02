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
| 15 | 0.1.0 |  |  | **Say in the README and at `Options.OnError` that OnError may run on several goroutines at once, and at `errorReporter` why an SDK error is never dropped.** | 1 | 2 | 1 | 2 | 1 | code health by 3, 3 by 3 | 15.0 |
| 7 | 0.1.0 |  |  | **Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.** | 2 | 2 | 2 | 4 | 2 | 2 by 7 | 14.4 |
| 12 | 0.1.0 |  |  | **Make log outputs pluggable: Options takes a list of writers, with built-in plain text and JSON writers and any custom writer the caller makes.** | 3 | 2 | 2 | 5 | 5 | 1 by 8 | 5.1 |
| 10 | 0.1.0 | 12 |  | **Write trace_id and span_id in every built-in format for each record logged inside a span.** | 2 | 2 | 2 | 4 | 3 | 1 by 7 | 11.1 |
| 14 | 0.1.0 |  |  | **Return an error from Init for a TraceSampleRatio below 0 or above 1, and give `sampler` one always-sample branch.** | 1 | 1 | 2 | 2 | 2 | code health by 2, 3 by 2 | 8.3 |
| 13 | 0.1.0 |  |  | **Install Gremlins v0.7.0 in the test image, so `mutate-changes` mutation-tests Go changes without a throwaway image.** | 3 | 1 | 1 | 3 | 2 | code health by 3 | 6.5 |
| 3 | 0.1.0 |  |  | **Drop the Jira ticket ID from the pull request template, as AGENTS.md says.** | 1 | 2 | 1 | 2 | 1 | code health by 2 | 5.2 |
| 16 | 0.1.0 |  |  | **Format every Go file with gofmt, and fail `./run-tests.sh` on a file gofmt would change.** | 2 | 1 | 1 | 2 | 2 | code health by 2 | 4.4 |

## Details

### 15. Say in the README and at `Options.OnError` that OnError may run on several goroutines at once, and at `errorReporter` why an SDK error is never dropped.

All four comprehension seats named `errorReporter` in `internal/core/handler_multi.go` as the hardest place at PR #32. Three things are unsaid there:

- whether `OnError` must be safe for concurrent calls. It must: `writeError` calls it on the goroutine that logged, and `sdkError` on the SDK's goroutines.
- why `sdkError` never drops an error while `writeError` drops one when an `OnError` call is running. Find the reason in the code and the SDK before writing it; don't write that an SDK error can't re-enter `OnError`. The bundle's own providers batch, so their errors arrive on the SDK's goroutines. Yet the handler is the process's one: a provider the caller built with a simple span processor calls `otel.Handle` on the goroutine that ended the span. An `OnError` that ends such a span, whose export fails, re-enters `OnError`, and the counter doesn't stop it. Say that limit where `OnError` is documented. Where it can be closed in a few lines, file that as its own item.
- that the drop also hits a write error from an unrelated goroutine, which the README says and the code doesn't.

Add the first to the `OnError` row's notes in the README's Configuration section and to the comment on `Options.OnError`, and the other two to the comment on `errorReporter`. Only comments and docs change. Make the place easier to read while there: keep each comment short, and say the rule once.

Touches:

- `internal/core/handler_multi.go`: `errorReporter` (small)
- `internal/core/options.go`: `Options` (small)
- `README.md`: `### Configuration` (small)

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

### 13. Install Gremlins v0.7.0 in the test image, so `mutate-changes` mutation-tests Go changes without a throwaway image.

Today the repo has no mutation tool. A chunk that needs one builds a throwaway image from `go install ...@latest`, which takes about a minute each time and can't be pinned. Instead, the test image holds Gremlins v0.7.0, installed in the Dockerfile with `go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.7.0`. The image also gets `git`, which Gremlins' `--diff` mode reads. The `test` service gets `mem_limit` and `memswap_limit`, since a mutation run needs more memory than `go test`. The service's `command` stays as it is: `mutate-changes --prefix` passes its own command to the container.

`AGENTS.md` records the one command that runs it, `~/.claude/bin/run-heavy ~/.claude/bin/mutate-changes --prefix '<docker compose run line>'`, with the line `mutate-changes --help` gives for a Go project. Check it on a real diff: it should print the mutants on the changed lines, or say it found none. Gremlins finds no mutants on a change made only of struct literals, lock calls and `append` copies, as in item 1, so the check uses a change with a comparison or a branch.

Renovate doesn't track a version inside a `go install` line, so a later item may add a regex manager if the pin goes stale.

Touches:

- `Dockerfile`
- `compose.yml`: `services.test` (small)
- `AGENTS.md`: `# Working rules for go-telemetry` (small)
- `README.md`: `## Development & testing` (small)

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
