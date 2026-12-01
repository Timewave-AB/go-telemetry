# Changelog

## Unreleased
- Document the cost of one log call in the README, measured with the new benchmarks, beside plain `slog.TextHandler`.
- Show the README's usage examples on pkg.go.dev as `Example` functions that the tests compile.
- Add `DebugContext`, `VerboseContext`, `InfoContext`, `WarnContext` and `ErrorContext` to `Logger`, so a record logged with a request's context correlates to the span in it.
- Fix a data race in the stdout log handler: lines from goroutines logging at once no longer interleave, and a record no longer prints another goroutine's group prefix.
