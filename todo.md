# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 28`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 27 | 0.2.1 |  |  | **Point the comment at `otlp_logs.go:22` to the real test, `TestFailingCollectorNeverBlocksTheProgram`.** | 1 | 1 | 1 | 1 | 1 | code health by 2 | 5.2 |

## Details

### 27. Point the comment at `otlp_logs.go:22` to the real test, `TestFailingCollectorNeverBlocksTheProgram`.

The comment cites `TestSilentCollectorNeverBlocksTheProgram`, which doesn't exist. The test that holds the guarantee is `TestFailingCollectorNeverBlocksTheProgram` in `otlp_blocking_test.go`. Found by a reviewer during item 26. A reader who follows the comment to the test finds nothing. Touches: `otlp_logs.go` (the comment at line 22 only).
