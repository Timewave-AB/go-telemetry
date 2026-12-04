# todo

## Scoring

`Score = 100 * V / (2**S + 8)`

`Bar = 1`

`Next ID = 24`

## Renamed

- 0.0.4 renamed to 0.1.0
- 0.0.5 renamed to 0.1.0

## Items

| ID | Release | Blocked by | Exempt | Item | L | E | I | R | S | Moves | Score |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 22 | 0.1.1 |  |  | **Reject an `OTLPEndpoint` with an unbalanced bracket, as the README says `Init` does for a value that isn't a valid host and port.** | 2 | 2 | 2 | 4 | 3 | code health by 2, 3 by 1 | 4.8 |

## Details

### 22. Reject an `OTLPEndpoint` with an unbalanced bracket, as the README says `Init` does for a value that isn't a valid host and port.

Today `Init` accepts `[::1`, `::1]`, `[collector` and `]collector[`, and exports to `[::1]:4317` or `collector:4317`. `resolveOTLPEndpoint` (`otlp_exporter_config.go:66`) fails `net.SplitHostPort` on such a value, then `strings.Trim(endpoint, "[]")` at `:79` strips the stray bracket before `net.JoinHostPort`. `validateOTLPEndpoint` (`:39`) compares the parsed URL's host with that same resolved value at `:53`, so the comparison never sees the bracket. `init_validate_test.go:124` pins only a lone `[`, which fails on its empty host.

It bears on goal 3, "adopts the package, or upgrades it, by reading this README alone": the README's Configuration section and the `Options.OTLPEndpoint` doc say `Init` returns an error for a value that isn't a valid host and port. No maintain goal breaks, since the value resolves to a working address, so the item is not marked `defect`.

Keep accepting what is balanced: `::1`, `[::1]` and `[::1]:4317`. No test pins `[::1]` without a port today; add it to the accepted table.

The comprehension seats found `validateOTLPEndpoint` hard to read: the host comparison is a round trip, and the code never says which inputs it catches. Make that place easier to read with this change: say at the comparison which inputs it refuses, or validate the endpoint as written rather than the resolved one.

The release is a patch: the change makes `Init` do what its documentation already says. A caller who passes an unbalanced bracket today gets an error after upgrading.

Scores: L 2, a few lines in one function, in validation the repo already has. E 2, since the tests fail on a wrongly accepted value they list, but only review sees a valid form they don't list being refused. I 2, a refused endpoint stops `Init` for the callers who use that form, until they pin the previous version. S 3 with the tests. Code health by 2 for the easier place, goal 3 by 1 for one rare case of the README's promise.

Touches:

- `otlp_exporter_config.go`: `validateOTLPEndpoint`, `resolveOTLPEndpoint` (small)
- `init_validate_test.go`: `TestInitRejectsOTLPEndpointThatIsNoHostAndPort` (small), `TestInitAcceptsOrdinaryOTLPEndpoints` (small)
