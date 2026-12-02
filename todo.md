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
| 19 | 0.1.0 |  |  | **Lower the reading cost of the files a chunk reads most before its first commit.** | 2 | 2 | 1 | 3 | 3 | code health by 4 | 6.5 |

## Details

### 19. Lower the reading cost of the files a chunk reads most before its first commit.

The last 5 chunks read a median of 75108 new input tokens before their first commit, and the 5 before them 73876 (`docs/reading-cost.md`). The files they opened or searched most: `README.md` 14 times, `internal/core/init_test.go` 6, `internal/core/init.go` 5, `compose.yml` 4, `internal/core/options.go` 4, `internal/core/otlp_traces.go` 4. Start with `README.md`: a chunk should find what it needs there without reading the whole file. Which part of it changes is not predictable. The chunk that ships this runs `reading-cost --reset`.

Touches:
- `README.md`
