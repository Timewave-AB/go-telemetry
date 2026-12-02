# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 20`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 18 | 0.1.0 |  | question | **Reword goal 5 and the Audience so they hold when `LogHandlers` replaces stdout.** | 1 | 2 | 1 | 2 | 1 | 3 by 2 | 4.8 |
| 19 | 0.1.0 |  |  | **Lower the reading cost of the files a chunk reads most before its first commit.** | 2 | 2 | 1 | 3 | 3 | code health by 4 | 6.5 |

## Details

### 18. Reword goal 5 and the Audience so they hold when `LogHandlers` replaces stdout.

Items 12 and 10 let a program replace the stdout default with its own list of log handlers (`Options.LogHandlers`). Goal 6 already allows that: "A program that configures no output writes the plain-text format to stdout". Goal 5 still says "stdout logs always print", and the Audience says callers rely "on the fixed stdout format". Both now hold only for a program that sets no `LogHandlers`. A goal is the human's to change. Proposed wording, for the human to accept or replace: in goal 5, "and every configured log output still gets each record" in place of "and stdout logs always print"; in the Audience, "on the fixed built-in log formats" in place of "on the fixed stdout format".

Touches:
- `README.md`: `## Goals` (small), `## Audience` (small)

### 19. Lower the reading cost of the files a chunk reads most before its first commit.

The last 5 chunks read a median of 75108 new input tokens before their first commit, and the 5 before them 73876 (`docs/reading-cost.md`). The files they opened or searched most: `README.md` 14 times, `internal/core/init_test.go` 6, `internal/core/init.go` 5, `compose.yml` 4, `internal/core/options.go` 4, `internal/core/otlp_traces.go` 4. Start with `README.md`: a chunk should find what it needs there without reading the whole file. Which part of it changes is not predictable. The chunk that ships this runs `reading-cost --reset`.

Touches:
- `README.md`
