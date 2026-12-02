# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 19`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 18 | 0.1.0 |  | question | **Reword goal 5 and the Audience so they hold when `LogHandlers` replaces stdout.** | 1 | 2 | 1 | 2 | 1 | 3 by 2 | 4.8 |
| 17 | 0.1.0 |  | security | **Escape attribute keys and group names in the plain-text log format, so a key can't forge a field or a line.** | 2 | 1 | 3 | 4 | 3 | 1 by 3 | 4.8 |
| 7 | 0.1.0 |  |  | **Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.** | 2 | 2 | 2 | 4 | 2 | 2 by 7 | 14.4 |
| 3 | 0.1.0 |  |  | **Drop the Jira ticket ID from the pull request template, as AGENTS.md says.** | 1 | 2 | 1 | 2 | 1 | code health by 2 | 5.2 |

## Details

### 18. Reword goal 5 and the Audience so they hold when `LogHandlers` replaces stdout.

Items 12 and 10 let a program replace the stdout default with its own list of log handlers (`Options.LogHandlers`). Goal 6 already allows that: "A program that configures no output writes the plain-text format to stdout". Goal 5 still says "stdout logs always print", and the Audience says callers rely "on the fixed stdout format". Both now hold only for a program that sets no `LogHandlers`. A goal is the human's to change. Proposed wording, for the human to accept or replace: in goal 5, "and every configured log output still gets each record" in place of "and stdout logs always print"; in the Audience, "on the fixed built-in log formats" in place of "on the fixed stdout format".

Touches:
- `README.md`: `## Goals` (small), `## Audience` (small)

### 17. Escape attribute keys and group names in the plain-text log format, so a key can't forge a field or a line.

The plain-text format writes attribute keys and group names as they are: `renderText` in `internal/core/handler_text.go` calls `b.WriteString(a.key)`. Values are quoted, keys aren't. A key or a `WithGroup` name that holds a newline, a space or `=` therefore forges a second field or a second log line: `slog.String("x\n2026-01-01 00:00:00 [ERROR] msg", "v")` starts a fake ERROR line.

The exposure is log injection, on the path from any caller that builds a key or a group name from untrusted input, such as a request header's name, to stdout or whatever `io.Writer` `NewTextHandler` got. The JSON format escapes keys already. The security pass of the chunk for items 12 and 10 found it, in code already on main.

Choose how a key is written when it holds a character outside a safe set, for example quoted like a value, and document it under the README's "Log format". This changes what a program writes only for such keys.

The comprehension seats found `appendAttr` in the same file hard to read (`internal/core/handler_text.go:104`). Where the change touches it, make it easier to read.

Scores: L 2, a small change in one component on the quoting the values already use. E 1, since a test on the rendered line fails on a defect. I 3, since every program that uses the plain-text format, the default, writes through this code.

Touches:
- `internal/core/handler_text.go`: `renderText`
- `internal/core/handler_text_test.go`
- `README.md`: `## Log format` (small)

### 7. Group every go.opentelemetry.io module into one Renovate update, and automerge it when the tests pass, 0.x modules included.

`renovate.json` automerges only modules at 1.0 or above. Most of the logs stack is still 0.x (`otel/log`, `otelslog`, the `otlplog` exporters), so each OpenTelemetry Go release waits for a person. Partial updates also broke the build once ("Bump otelslog and otlpmetricgrpc so the stack compiles against otel/log v0.22.0"). Put all of `go.opentelemetry.io/**` in one group so they move together, and automerge the group on a green `vet + race` check. Leave cutting the release to a person.

Touches:

- `renovate.json`

### 3. Drop the Jira ticket ID from the pull request template, as AGENTS.md says.

`.github/pull_request_template.md` asks for a `TW-XXXX` title in Swedish; AGENTS.md says this repo doesn't use Jira and titles carry no ticket ID. Three seats flagged the contradiction.

Touches:

- `.github/pull_request_template.md`
