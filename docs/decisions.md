# Decisions

## Install Options.OnError itself as the OTel error handler, and guard only write errors against recursion

2026-12-07, in the release review of 0.2.0. Applies KISS (technical principles).

`Init` hands `otel.SetErrorHandler` the caller's `OnError` directly. `errorReporter` counts only the `OnError` calls that `writeError` starts, and drops a write error while one runs. Only a write error can recurse: `OnError` logs, the write fails, and that calls `OnError` again. An SDK error doesn't come back through the SDK when `OnError` logs, so it needs no guard.

The design this replaced also counted SDK errors, so write errors were dropped while `OnError` handled an SDK error. That tied two entry points to one counter with opposite rules, and every reader stumbled on it. Dropping that coupling changes two things: a failed write of `OnError`'s own log call during an SDK error reaches `OnError` once more, and so does a write error from another goroutine. Both are shown by tests in `on_error_test.go`.

Valid while `OnError` has these two sources only. A third source, such as a handler panic, must choose between the two rules.

## Keep levelProcessor, so Level also gates records sent straight through OTel().LoggerProvider

2026-12-07, in the release review of 0.2.0. Serves goal 3: a caller who reads that `Level` gates every output can rely on it.

`multiHandler` already gates every record of the bundle's `Logger`. `levelProcessor` gates the OTLP export again, for records that a third-party bridge emits through `tel.OTel().LoggerProvider`. Without it, those records would be exported at every level, while the README says `Level` gates every output. The README now promises this, and `TestOTLPExportFiltersDirectProviderEmit` holds it.

The cost is `passesSeverity` and its coupling to otelslog's severity mapping, which an OpenTelemetry Go upgrade can break (goal 2). The tests in `otlp_level_test.go` catch that break.

Valid while `OTel()` exposes the bundle's logger provider.

## Spell Options.OTLPSignals as a list of Signal

2026-12-07, when `OTLPSignals` was added. Serves goal 3.

`OTLPSignals` is a `[]Signal`, not a bit set or one boolean per signal. Three readers from the README's audience wrote and read all three spellings. Two ranked the list first, for needing no operator, and one ranked the bit set first, for the idiom of `log.Lshortfile | log.LstdFlags`. All three ranked the booleans last, for their double negatives.

Valid while a signal is chosen per bundle, not per exporter.

## Keep every Go file in the one root package

2026-12-04. Serves goal 3.

pkg.go.dev shows a type's fields and methods only where the root package defines it, so the public types live in the root package. An internal package that took `Options` would have to import the root package, so the rest of the code lives there too.

Valid while pkg.go.dev shows an aliased type's fields and methods only at its defining package.
