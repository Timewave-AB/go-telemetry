# Comprehension history

## 2026-12-01T12:49:24Z, PR #16 at 1c598ed

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6.5 | 7 | 6.5 | 7 |
| Mid A | 7 | 6 | 7 | 7 | 6.5 |
| Maintainability senior | 7 | 5.5 | 6.5 | 7 | 6.5 |
| Inherited architect | 7 | 6 | 7 | 6 | 6.5 |
| Mean | 7.13 | 6.00 | 6.88 | 6.63 | 6.63 |

Junior A, hardest first:

- Locality, Overall: `internal/core/handler_text.go:98` `textHandler.lock`: the stdout mutex is created lazily and unsynchronised, and `clone` mutates its receiver through it
- Self-sufficiency: `internal/core/otlp_logs.go:32` `levelProcessor`: correctness rests on otelslog's severity offset and the SDK's Enabled/OnEmit split, neither in the repo
- Shape: `internal/core/init.go:65` `Init`: 95 lines with a rollback closure, and a ServiceVersion check at :73 that can never fire
- Locality: `internal/core/init.go:203` `buildSlog`: OTLP log fan-out is decided by a type assertion on Init's noop placeholder, not by `logsOn`
- Self-sufficiency: `internal/core/handler_multi.go:27` `multiHandler.Handle`: onError runs synchronously in the log path, and nothing says what re-entry through tel.Logger does
- Shape: `internal/core/options.go:97` `resolveOTLPEndpoint`: the LastIndex IPv6 trick is unexplained

Mid A, hardest first:

- Locality, Overall: `internal/core/handler_text.go:98` `textHandler.lock`: a getter that mutates its receiver; the root handler races to create its mutex
- Locality: `internal/core/otlp_logs.go:39` `levelProcessor.Enabled`: three level gates to hold at once to confirm Level gates both legs
- Shape: `internal/core/init.go:65` `Init`: the hub tracks order, flushes, reversed shutdowns and a rollback; the check at :73 is dead
- Locality: `internal/core/handler_text.go:106` `appendAttr`: `append(groups, a.Key)` may share the caller's backing array; LogValuer groups and empty group keys unhandled
- Locality: `internal/core/init.go:203` `buildSlog`: hidden coupling between the noop type assertion and Init's default provider
- Self-sufficiency: `README.md:70` "Spans, with a logger that auto-correlates": promises trace_id and span_id that stdout never shows

Maintainability senior, hardest first:

- Locality, Overall: `internal/core/handler_text.go:98` `textHandler.lock`: root handler built with a nil mutex, so concurrent first writes can take different locks
- Locality: `internal/core/handler_text.go:106` `appendAttr`: nested group slice can write into shared spare capacity of `h.groups`
- Locality: `internal/core/init.go:65` `Init`: a process-global SetErrorHandler that a second Init overwrites, against "Init calls are independent"
- Self-sufficiency: `internal/core/otlp_logs.go:59` `severityFor`: correct only if the otelslog offset holds, which needs the SDK source to verify
- Shape: `internal/core/options.go:97` `resolveOTLPEndpoint`: a scheme or unbracketed IPv6 is silently read as having a port
- Locality: `internal/core/init.go:203` `buildSlog`: stdout write errors reach OnError only when OTLP is on
- Locality: `internal/core/otlp_logs.go:65` `newLogExporter`: exporter construction copied three times across the otlp files

Inherited architect, would restructure first:

- Locality, Overall: `internal/core/handler_text.go:98` `textHandler.lock`: lazily created stdout mutex is a data race on the "stdout always prints" guarantee
- Self-sufficiency: `internal/core/handler_multi.go:27` `multiHandler.Handle`: whether the OTLP leg can block the caller is answered only in SDK source
- Self-sufficiency: `README.md:72` "Spans, with a logger that auto-correlates": stdout lines carry no trace_id or span_id
- Shape: `internal/core/init.go:65` `Init`: init.go carries six unrelated units; ServiceVersion's required-ness contradicts itself across options.go:34 and init.go:73
- Locality: `internal/core/otlp_logs.go:65` `newLogExporter`: endpoint and TLS handling copied six times across three files, where the next option will rot
- Locality: `internal/core/init.go:209` `buildSlog`: stdout-before-bridge ordering is implicit

## 2026-12-01T15:36:22Z, PR #32 at cc2e3eb

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 7.5 | 8 | 7.5 |
| Mid A | 8 | 7 | 7.5 | 7.5 | 7.5 |
| Maintainability senior | 8 | 7.5 | 8 | 8 | 8 |
| Inherited architect | 8 | 7 | 7.5 | 8 | 7.5 |
| Mean | 8.00 | 7.13 | 7.63 | 7.88 | 7.63 |

Junior A, hardest first:

- Locality, Self-sufficiency: `internal/core/handler_multi.go:35` `errorReporter.writeError`: one counter shared by two entry points that treat a running OnError differently, and no comment says why sdkError never drops or whether OnError must be safe for concurrent calls
- Self-sufficiency: `internal/core/otlp_logs.go:62` `severityFor`: the offset mirrors the otelslog bridge, a rule this repo doesn't own
- Shape: `internal/core/init.go:27` `Init`: logs are switched on here, traces and metrics inside startProviders, and SetErrorHandler is installed only after the providers start
- Locality: `internal/core/handler_text.go:104` `appendAttr`: a mutex shared through a pointer and a defensive copy of the group list, both invisible without their comments
- Shape: `internal/core/otlp_exporter_config.go:33` `resolveOTLPEndpoint`: the generic parameter, the bracket trimming and the SplitHostPort test each needed a second read
- Shape, Self-sufficiency: `internal/core/otlp_traces.go:36` `sampler`: two branches return the same value, and a ratio above 1 is silently read as 1, which nothing documents

Mid A, hardest first:

- Locality: `internal/core/handler_multi.go:35` `errorReporter.writeError`: concurrency, a process global and reentrancy meet in one counter; a write error from an unrelated goroutine is dropped too
- Self-sufficiency: `internal/core/otlp_logs.go:62` `severityFor`: rests on the upstream bridge's level-to-severity offset, which the code never spells out
- Locality: `internal/core/init.go:27` `Init`: order matters and nothing marks it; errors raised while the providers are built go to the previous handler
- Navigation: `internal/core/handler_multi.go:55` `multiHandler.Handle`: stdout-first is a property of the slice buildSlog builds in another file
- Shape: `internal/core/tracer.go:51` `SpanLogger`: called a Logger bound to a span, yet independent of Logger, and a later Logger.With never reaches it
- Shape: `internal/core/otlp_traces.go:36` `sampler`: the `<= 0` and `>= 1` branches are identical and values above 1 are silently clamped
- Locality: `internal/core/handler_text.go:104` `appendAttr`: spare capacity in the groups slice shared across concurrent Handle calls

Maintainability senior, hardest first:

- Locality, Self-sufficiency: `internal/core/handler_multi.go:35` `errorReporter.writeError`: three callers share one counter, the deferred decrement reads backwards, and no comment says why sdkError never drops
- Self-sufficiency: `internal/core/otlp_logs.go:51` `levelProcessor.OnEmit`: needs the bridge's severity mapping and the SDK's rule that OnEmit runs whatever Enabled said
- Self-sufficiency: `internal/core/handler_text.go:104` `appendAttr`: Resolve runs after the group check, so a LogValuer that resolves to a group seems quoted as one value, and nothing says whether that is meant
- Shape: `internal/core/init.go:27` `Init`: the three signals are decided unevenly, logs here and the other two in startProviders
- Locality: `internal/core/handler_text.go:31` `newTextHandler`: the never-nil mutex holds only by convention; a struct literal compiles and panics in Handle
- Shape: `internal/core/otlp_exporter_config.go:24` `validateOTLPEndpoint`: the `://` check makes sense only once you know resolveOTLPEndpoint would misparse a URL
- Shape: `internal/core/otlp_traces.go:36` `sampler`: the `>= 1` branch returns what the `<= 0` branch returns, and the README's `(0,1]` disagrees with the code at 1

Inherited architect, would restructure first:

- Navigation, Locality, Overall: `internal/core/handler_multi.go:19` `errorReporter`: the one owner of OnError hides in a file named for the log fan-out, and mixes a process-global handler with a per-bundle counter
- Locality: `internal/core/otlp_logs.go:34` `levelProcessor`: the level filter lives in three places: level.go, textHandler.Enabled and here
- Shape: `internal/core/otlp_logs.go:68` `newLogExporter`: the otlp_ files also return the caller's own exporter, which is not OTLP
- Shape: `internal/core/bundle.go:52` `Telemetry.OTel`: OTel() names two things, the provider handles here and a raw tracer on Tracer; warn and warning both exist
- Self-sufficiency: `internal/core/handler_text.go:67` `textHandler.Handle`: writes under a mutex every derived handler shares, so a stalled stdout stalls every logging goroutine, unmarked
- Self-sufficiency: `.github/pull_request_template.md:1` "TW-XXXX": asks for a ticket title that AGENTS.md says titles don't carry
