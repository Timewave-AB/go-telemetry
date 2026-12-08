# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 32`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 27 | 0.2.1 |  |  | **Point the comment at `otlp_logs.go:22` to the real test, `TestFailingCollectorNeverBlocksTheProgram`.** | 1 | 1 | 1 | 1 | 1 | code health by 2 | 5.2 |
| 31 | 0.2.1 |  | owner | **Reach the comprehension floor: gather OnError's two paths in `on_error.go` and make `emit`'s caller depth a rule the code holds, so neither spans files.** | 3 | 2 | 2 | 5 | 5 | code health by 5 | 3.3 |

## Details

### 27. Point the comment at `otlp_logs.go:22` to the real test, `TestFailingCollectorNeverBlocksTheProgram`.

The comment cites `TestSilentCollectorNeverBlocksTheProgram`, which doesn't exist. The test that holds the guarantee is `TestFailingCollectorNeverBlocksTheProgram` in `otlp_blocking_test.go`. Found by a reviewer during item 26. A reader who follows the comment to the test doesn't find it. Filed for 0.2.1 at the human's request.

Touches:
- `otlp_logs.go`: lines 22-22

### 31. Reach the comprehension floor: gather OnError's two paths in `on_error.go` and make `emit`'s caller depth a rule the code holds, so neither spans files.

The scoring run of 2026-12-08 at 00c3b67 put Locality at 6.75 and Self-sufficiency at 6.88, under the floor of 7.0; its rerun on the same commit put both at 7.00. Locality is the lowest dimension. One refactor, no change in behaviour:

- Move the install of `Options.OnError` as the OTel error handler from `initWith` into `on_error.go`, behind one constructor that returns the reporter, and state the whole contract in `errorReporter`'s comment: which errors the counter drops, why SDK errors need no guard, and the deadlock rules. Then `Options.OnError` and `Init` need not send a reader to the README. The decision "Install Options.OnError itself as the OTel error handler, and guard only write errors against recursion" stands.
- Take the caller's program counter in each public logging method's own frame, or keep `SpanLogger` beside `emit`, so a wrapper added between them cannot shift the source location silently.
- Make each place below easier to read where the change touches it.

Places the seats named, hardest first:

- `on_error.go:25` `writeError`: "the contract is split over four places, the README among them"; "a process-wide count, the SDK path at init.go:84 and the README to hold at once"
- `on_error.go:17` `errorReporter`: "holds half of OnError; the SDK half is installed at init.go:84"
- `logger.go:73` `emit`: "runtime.Callers(3) makes call depth a contract only a comment states"; "the caller-depth invariant binds logger.go and tracer.go"
- `init.go:64` `initWith`: "two output lists and a second multiHandler without a reporter"; "five steps that depend on their order"
- `otlp_endpoint.go:64` `exporterOptions`: "dereferences s.collector on an invariant stated in init.go:118"

Marked `owner`: a project with a mean under the floor always holds a floor item. In 0.2.1, the earliest release after 0.2.0; a refactor needs no more than a patch.

Touches:

- `on_error.go`
- `init.go`: `initWith` (small)
- `options.go`: `Options` (small)
- `logger.go`: `emit`
- `tracer.go`: `SpanLogger` (small)
