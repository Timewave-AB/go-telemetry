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
