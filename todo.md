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

## Details

### 26. State in the README that `Init` never contacts the collector and returns an error only for invalid `Options`.

`TestFailingCollectorNeverBlocksTheProgram` shows that `Init` succeeds against a collector that is silent, closed or refusing data. The README doesn't promise it, so a caller can't tell whether an `Init` error means bad configuration or a collector that is down. queue-worker therefore keeps a stdout-only fallback for an `Init` failure (`InitOrFallback` and `StdoutLogger`), which only an invalid option can reach.

With the promise in `## Behavioural contract` and on `Init`, a caller treats an `Init` error as a configuration error and stops at startup, and telemetry faults after startup go to `OnError`.

Touches:
- `README.md`: `## Behavioural contract` (small)
- `init.go`: `Init` (small)
