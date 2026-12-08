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

## 2026-12-03T09:01:02Z, PR #45 at 156c575

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 8 | 7 | 7 |
| Mid A | 8 | 7 | 8 | 7 | 7 |
| Maintainability senior | 8 | 7 | 8 | 8 | 8 |
| Inherited architect | 8 | 7 | 7 | 8 | 7 |
| Mean | 8.00 | 7.00 | 7.75 | 7.50 | 7.25 |

Junior A, hardest first:

- Locality, Self-sufficiency: `internal/core/handler_multi.go:29` errorReporter: one cross-goroutine counter with different drop rules for two paths, safe only given SDK goroutine behaviour and a deadlock limit written down in options.go.
- Self-sufficiency: `internal/core/otlp_logs.go:62` severityFor: copies a level offset from the otelslog bridge that this repo cannot show or explain.
- Self-sufficiency: `internal/core/otlp_logs.go:34` levelProcessor: two gates that must agree, for a reason only a comment about the bridge's call pattern supports.
- Shape: `internal/core/handler_builtin.go:97` appendAttr: four slog contract rules plus an aliasing copy packed into one recursive function.
- Locality: `internal/core/handler_multi.go:68` multiHandler.Handle: calls a method on a possibly nil reporter, which only works because of a nil check inside writeError.
- Shape: `internal/core/tracer.go:51` SpanLogger: the doc says correlation goes through the otelslog bridge and that it is independent of Logger, both only partly true.

Mid A, hardest first:

- Locality, Self-sufficiency: `internal/core/handler_multi.go:29` errorReporter: an asymmetric re-entry guard on a cross-goroutine counter whose correctness depends on SDK goroutine behaviour and a deadlock limit documented in `options.go`.
- Self-sufficiency: `internal/core/otlp_logs.go:34` levelProcessor: why a second level gate exists past `multiHandler` (direct `OTel().LoggerProvider` emitters) is stated only in a test.
- Locality: `internal/core/handler_builtin.go:37` builtinHandler.Handle: a mutex shared across derived handlers is held during the write, so a stalled writer blocks every logging goroutine.
- Locality: `internal/core/handler_builtin.go:97` appendAttr: recursive flattening whose slice copy guards against aliasing a `groups` slice shared across goroutines elsewhere.
- Locality: `internal/core/init.go:27` Init: order-dependent setup (`logsOn` decided once, providers before logger, `sync.Once` used up on the failure path).
- Shape: `internal/core/tracer.go:56` SpanLogger: the doc credits correlation solely to the otelslog bridge and calls it "a Logger", both now partly untrue.

Maintainability senior, hardest first:

- Locality, Self-sufficiency: `internal/core/handler_multi.go:29` errorReporter: one atomic counter serves two callers with different drop rules across goroutines, and its deadlock limit is documented in `Options.OnError` instead.
- Self-sufficiency, Locality: `internal/core/otlp_logs.go:34` levelProcessor: a second level gate whose reason for existing beside `multiHandler`'s is never stated, tied to an internal offset in the bridge.
- Shape: `internal/core/handler_builtin.go:97` appendAttr: a recursive function holding four slog contract rules and a slice-aliasing hazard at once.
- Locality: `internal/core/init.go:27` Init: steps depend on order, and `logsOn` is decided apart from the other two signals.
- Locality: `internal/core/handler_json.go:49` writeJSONValue: a switch that must mirror `writeValue` in `handler_text.go:61`, with nothing in the code enforcing it.
- Shape: `internal/core/tracer.go:51` SpanLogger: the doc credits correlation to the otelslog bridge alone, which is now half true.
- Navigation: `internal/core/handler_multi.go:68` multiHandler.Handle: calls a reporter that may be nil, safe only through `writeError`'s nil-receiver check, and the OTLP output's position is set elsewhere.

Inherited architect, would restructure first:

- Navigation, Shape: `internal/core/handler_multi.go:29` errorReporter: OnError's only caller sits in a file named for fan-out, while `on_error_test.go` has no matching source file.
- Locality: `internal/core/handler_multi.go:45` writeError: a process-wide atomic counter drops write errors from unrelated goroutines while any OnError call runs.
- Self-sufficiency, Locality: `internal/core/handler_builtin.go:37` builtinHandler.Handle: the mutex held across the write (line 60) lets a stalled stdout block every logging goroutine, against README goal 5.
- Locality: `internal/core/otlp_logs.go:62` severityFor: copies the otelslog bridge's level offset by hand, guarded only by a test, and is one of three level gates spread across two files.
- Shape: `internal/core/otlp_exporter_config.go:13` exporterOptions: the function-per-option generic signature means each new collector option touches 6 call sites in 3 files.
- Locality: `internal/core/handler_json.go:49` writeJSONValue: repeats `writeValue` (`handler_text.go:61`) kind by kind, kept in sync only by a comment.
- Shape: `internal/core/tracer.go:51` SpanLogger: the doc says it is a Logger and independent of Logger, and credits only the bridge with correlation that the built-in handlers also do.
- Locality: `internal/core/init.go:61` Init (SetErrorHandler): a global error handler where the last Init wins silently sends one bundle's SDK errors to another bundle's OnError.
- Navigation: `internal/core/handler_multi.go:68` multiHandler.Handle: no panic recovery around caller handlers, and nothing says whether that is intended.

## 2026-12-03T09:03:45Z, PR #45 rerun at 156c575

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6.5 | 7 | 7.5 | 7 |
| Mid A | 8 | 7 | 8 | 7 | 7.5 |
| Maintainability senior | 8 | 7 | 7.5 | 7 | 7.5 |
| Inherited architect | 7.5 | 7 | 7 | 7.5 | 7.5 |
| Mean | 7.75 | 6.88 | 7.38 | 7.25 | 7.38 |

Junior A, hardest first:

- Locality, Navigation: `internal/core/handler_multi.go:45` errorReporter.writeError: one atomic counter shared by every goroutine and two entry points, only one of which drops errors, in a file named for fan-out.
- Self-sufficiency, Locality: `internal/core/otlp_logs.go:34` levelProcessor: nothing says why this gate is needed beside `multiHandler`'s, and `severityFor` copies an offset from another library.
- Shape: `internal/core/handler_builtin.go:97` appendAttr: recursion with four slog edge cases and a slice-aliasing copy in a few lines.
- Locality: `internal/core/init.go:27` Init: the order of its steps matters and is mostly unstated, and `logsOn` is decided apart from traces and metrics.
- Locality: `internal/core/handler_builtin.go:37` builtinHandler.Handle: writes under a mutex every derived handler shares, understood only through `clone` and `newBuiltinHandler`.
- Navigation: `internal/core/handler_multi.go:68` multiHandler.Handle: OTLP comes last only because `buildSlog` in `init.go:129` orders the list, which is stated there and not here.
- Shape: `internal/core/tracer.go:51` SpanLogger: the doc credits correlation to the otelslog bridge, though the built-in handlers also read the span from ctx.

Mid A, hardest first:

- Locality: `internal/core/handler_multi.go:29` errorReporter: one counter shared by two paths that behave differently, with the decrement deferred before the increment is checked.
- Self-sufficiency, Navigation: `internal/core/otlp_logs.go:34` levelProcessor: a second level gate whose reason is stated nowhere, with `severityFor` at `:62` depending on an offset copied from the bridge.
- Self-sufficiency: `internal/core/options.go:66` Options.OnError: the deadlock warning makes sense only with knowledge of the OTel SDK's process-wide error handler and the simple processor's lock.
- Locality: `internal/core/handler_builtin.go:37` builtinHandler.Handle: trace IDs are sorted in among the attributes, and the mutex is held during the write.
- Locality: `internal/core/init.go:27` Init: logs are switched in `Init` and the other signals in `startProviders`, and errors raised during startup don't reach `OnError`.
- Shape, Self-sufficiency: `internal/core/tracer.go:51` SpanLogger: the doc says it is a Logger and credits the bridge, while the type is separate and writes no IDs with traces off, which only the README says.
- Shape: `internal/core/handler_builtin.go:97` appendAttr: dense recursion that resolves, inlines keyless groups and copies `groups` against aliasing.

Maintainability senior, hardest first:

- Locality, Navigation: `internal/core/handler_multi.go:29` errorReporter: one atomic counter shared by two entry points of which one checks it, with the deadlock caveat documented on `Options.OnError`, in a file whose name doesn't say it holds this.
- Self-sufficiency: `internal/core/otlp_logs.go:31` levelProcessor: the reason for a second gate is only in a test, and `severityFor` at `:62` copies the bridge's offset.
- Locality: `internal/core/init.go:129` buildSlog: the `Level` gate holds only because four places in three files work together, with no single owner.
- Shape: `internal/core/handler_builtin.go:97` appendAttr: recursive flattening whose defensive copy looks like a no-op without its comment.
- Locality: `internal/core/init.go:27` Init: order-dependent steps, with `logsOn` decided apart from the trace and metric decisions in `startProviders`.
- Shape: `internal/core/tracer.go:51` SpanLogger: the doc credits the otelslog bridge alone and calls the type independent of Logger while it shares Logger's slog logger.
- Shape: `internal/core/otlp_exporter_config.go:33` resolveOTLPEndpoint: three host forms must be traced by hand to trust the bracket trimming.

Inherited architect, would restructure first:

- Navigation: `internal/core/handler_multi.go:29` errorReporter: the single caller of OnError, with its concurrency guard, sits in a file named for fan-out.
- Self-sufficiency, Locality: `internal/core/otlp_logs.go:34` levelProcessor: a second level gate after `multiHandler.Handle`'s, and nothing says why the first isn't enough.
- Locality: `internal/core/handler_json.go:49` writeJSONValue: repeats `writeValue` (`handler_text.go:61`) kind by kind, kept in step only by a comment.
- Shape: `internal/core/tracer.go:51` SpanLogger: the doc calls it a Logger and independent of Logger, credits only the bridge with correlation, and the type sits apart from `Logger`.
- Locality: `internal/core/otlp_logs.go:62` severityFor: adding a level touches `parseLogLevel`, `levelName` and the bridge offset this depends on.
- Shape: `internal/core/otlp_exporter_config.go:13` exporterOptions: a new collector option touches all six call sites in the three `otlp_*.go` files.
- Locality: `internal/core/init.go:61` Init (SetErrorHandler): a process-wide error handler where the last Init wins.
- Navigation: `internal/core/handler_multi.go:68` multiHandler.Handle: a panicking caller-supplied handler isn't recovered, and nothing says whether that is deliberate.

## 2026-12-03T14:14:51Z, PR #46 at d07f246, against c0d292d

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | same | better | better | better | better |
| Inherited architect | same | better | better | same | better |

Mid A, decided by:

- Locality: `internal/core/handler_builtin.go:21` `builtinHandler`: an immutable prefix string replaces the group slice shared between handlers, so the copy-before-append rule is gone
- Locality, Shape: `internal/core/tracer.go:54` `SpanLogger`: it holds a `*Logger` and calls its Context methods, so log calls take one path and the doc matches the code
- Self-sufficiency: `internal/core/options.go:67` `OnError`: the doc says where each kind of error goes when it is nil
- Shape, Self-sufficiency: `internal/core/options.go:100` `OTLPInsecure`: the name and comment say the zero value uses TLS
- Locality: `internal/core/init.go:73` `initWith`: harder: the warning drops the OTLP handler by position, which holds only while `logOutputs` appends it last
- Self-sufficiency: `internal/core/otlp_exporter_config.go:27` `exporterOptions`: harder: the no-TLS options and the HTTP path that gRPC ignores must be taken on trust from the comment
- Overall: `internal/core/level.go:19` `parseLogLevel`: it returns an error that lists the valid names, where it returned a pair and Init printed to stderr

Inherited architect, decided by:

- Locality, Shape, Overall: `internal/core/init.go:34` `initWith`: stdout and the detectors are arguments, and the level error comes back from `validate`, so the signature shows what touches the process
- Locality: `internal/core/handler_builtin.go:97` `appendAttr`: the prefix string cannot be changed in place, so the copy rule no longer exists
- Shape: `internal/core/level.go:14` `LevelWarn`: the constant matches the WARN the handlers write
- Shape: `internal/core/options.go:67` `OnError`: the doc is now correct about SDK errors reaching stderr
- Locality: `internal/core/init.go:76` `initWith`: harder: `outputs[:len(outputs)-1]` depends on the order in `logOutputs`
- Shape: `internal/core/otlp_logs.go:76` `newLogExporter`: harder: the gRPC call passes a path gRPC ignores, and `WithTLSClientConfig(nil)` means no TLS
- Self-sufficiency: `internal/core/otlp_exporter_config.go:39` `validateOTLPEndpoint`: harder: the code never says the parse step refuses an IPv6 zone, and two checks return the same error text

## 2026-12-04T01:36:50Z, PR #50 at 229339a

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 7.5 | 7 | 7.5 |
| Mid A | 8 | 7.5 | 8 | 7.5 | 7.5 |
| Maintainability senior | 8 | 7 | 7.5 | 7 | 7.5 |
| Inherited architect | 8 | 7.5 | 8 | 8 | 8 |
| Mean | 8.00 | 7.25 | 7.75 | 7.38 | 7.63 |

Junior A, hardest first:

- Locality: `internal/core/on_error.go:42` errorReporter.writeError: one counter shared by two entry points with opposite drop rules across goroutines; the comment explains every rule, and it still took the most rereads.
- Locality: `internal/core/init.go:51` initWith: six order-dependent steps, with noop providers replaced inside `startProviders` and a warning that builds its own handler list.
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the bridge's level-to-severity offset is taken on trust, since the repo cannot show the mapping.
- Shape: `internal/core/otlp_exporter_config.go:39` validateOTLPEndpoint: three functions must be open to see why it builds and re-parses the URL, and the comment at `:13` credits `exporterOptions` with certificate handling the SDK does.
- Self-sufficiency: `internal/core/resource.go:20` buildResource: nothing says how `OTEL_RESOURCE_ATTRIBUTES` and `OTEL_SERVICE_NAME` reach the resource.
- Shape: `internal/core/handler_builtin.go:37` builtinHandler.Handle: two prefixing paths, unprefixed trace IDs, inlined keyless groups and a stable sort to track at once.
- Shape: `internal/core/otlp_logs.go:59` newLogExporter: the gRPC no-TLS option is `WithTLSCredentials(insecure.NewCredentials())`, which reads as the opposite.

Mid A, hardest first:

- Locality: `internal/core/on_error.go:42` errorReporter.writeError: that write errors from unrelated goroutines are dropped is a trade-off only the prose shows.
- Self-sufficiency: `internal/core/otlp_exporter_config.go:39` validateOTLPEndpoint: the host comparison is a round-trip trick, and no comment says the parse step is what refuses an IPv6 zone.
- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:27` exporterOptions: `noTLS` is bound to `WithTLSCredentials(...)` for gRPC, and two claims rest on SDK internals the repo cannot show.
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the offset arithmetic has to be worked out by hand.
- Locality: `internal/core/init.go:51` initWith: order matters across six steps, and the resource warning uses a different handler list.
- Self-sufficiency: `internal/core/resource.go:20` buildResource: the environment merge the README promises happens in the SDK, and nothing here says so.
- Shape: `internal/core/handler_builtin.go:37` builtinHandler.Handle: four order rules in a dense function.

Maintainability senior, hardest first:

- Locality: `internal/core/on_error.go:26` errorReporter: one counter with an asymmetric drop rule, and a deadlock the code leaves to prose stated in three places.
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the offset makes sense only with knowledge of the otelslog bridge.
- Locality: `internal/core/level.go:20` levelGate: the gate is applied twice on the OTLP path, in `multiHandler` and `levelProcessor`, and one record must be followed across three files to trust it.
- Self-sufficiency: `internal/core/otlp_exporter_config.go:39` validateOTLPEndpoint: the code never says which inputs the host comparison catches, and `strings.Trim` at `:79` seems to let an unbalanced bracket pass.
- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:27` exporterOptions: the gRPC `noTLS` argument reads as turning TLS on, and the certificate claim depends on SDK precedence.
- Locality: `internal/core/init.go:51` initWith: the body carries no step markers, so each line has to be matched to the numbered comment.
- Shape: `internal/core/handler_value.go:14` valueForm: `formBare` and `formLiteral` are named after different formats, and differ only in JSON.

Inherited architect, would restructure first:

- Navigation, Locality: `internal/core/init.go:174` logOutputs: the otelslog bridge handler is built here, so the OTLP log path needs `init.go`, `handler_multi.go` and `otlp_logs.go` read together.
- Navigation, Shape: `internal/core/otlp_exporter_config.go:39` validateOTLPEndpoint: option validation sits in a file named for exporter config, apart from `validate`.
- Shape: `internal/core/handler_multi.go:31` multiHandler.Handle: `internal/core` is flat, with 17 source files and no package doc that names its four areas and the record's path.
- Shape: `internal/core/bundle.go:52` Telemetry.OTel: `OTel()` names two different things, here and on `Tracer` (`tracer.go:49`).
- Self-sufficiency: `internal/core/otlp_exporter_config.go:27` exporterOptions: which `OTEL_*` variables still apply needs the README open beside it.
- Locality: `internal/core/on_error.go:28` errorReporter.running: a process-wide counter that drops write errors from unrelated goroutines; the next change to the error path lands here.

## 2026-12-04T02:51:34Z, item-22 at 418f02a

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 7.5 | 7 | 7 |
| Mid A | 8 | 7 | 8 | 7 | 7.5 |
| Maintainability senior | 8 | 7.5 | 8 | 8 | 8 |
| Inherited architect | 7 | 7 | 6.5 | 7.5 | 7 |
| Mean | 7.75 | 7.13 | 7.50 | 7.38 | 7.38 |

Junior A, hardest first:

- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: four checks plus a parse and a host comparison to hold at once; each check's reason needs resolveOTLPEndpoint open beside it
- Locality: `internal/core/on_error.go:42` errorReporter.writeError: one counter shared by two entry points and every goroutine; the long comment resolved it after three readings
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the bridge's level-to-severity offset is taken on trust
- Self-sufficiency: `internal/core/resource.go:20` buildResource: nothing says how OTEL_RESOURCE_ATTRIBUTES reaches the resource
- Locality: `internal/core/init.go:51` initWith: the body has no markers for the six numbered steps
- Shape: `internal/core/otlp_logs.go:57` newLogExporter: WithTLSClientConfig(nil) does not read as turning TLS off

Mid A, hardest first:

- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: clever rather than obvious; needs url.Parse, SplitHostPort and JoinHostPort behaviour on brackets, zones and %25
- Locality, Self-sufficiency: `internal/core/on_error.go:42` errorReporter.writeError: correct only given an SDK goroutine fact the repo cannot show
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the offset makes sense only with knowledge of the otelslog bridge
- Shape: `internal/core/otlp_logs.go:59` newLogExporter: the noTLS argument for gRPC reads as the opposite
- Self-sufficiency: `internal/core/resource.go:20` buildResource: the environment merge happens in the SDK and nothing here says so

Maintainability senior, hardest first:

- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: three functions and two standard-library parsers must agree; the completeness of the refused list depends on parser behaviour outside the repo
- Locality: `internal/core/on_error.go:42` errorReporter.writeError: the drop rule is global state in disguise
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: arithmetic across two unit systems that is right only if the bridge agrees
- Locality: `internal/core/level.go:31` levelGate: one rule enforced in two files on two paths
- Shape: `internal/core/handler_value.go:23` valueForm: formBare means bare in text and a string in JSON

Inherited architect, would restructure first:

- Navigation, Shape: `internal/core/bundle.go:26` Telemetry: the type is named for one file and lives in another, beside a package doc in telemetry.go
- Navigation, Shape: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: validation sits in a file named for exporter config, apart from validate in init.go
- Shape: `internal/core/init.go:51` initWith: the root holds about 15 concerns in 60 files, and one record crosses 7 files
- Locality: `internal/core/level.go:41` levelGate.passesSeverity: the bridge-offset coupling is guarded only by a named test
- Self-sufficiency: `internal/core/resource.go:20` buildResource: README env-var claims rest on SDK merge behaviour the code does not show

## 2026-12-04T02:53:18Z, item-22 rerun at 418f02a

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 8 | 7.5 | 7.5 |
| Mid A | 8 | 7.5 | 8 | 8 | 8 |
| Maintainability senior | 8 | 7 | 7.5 | 8 | 7.5 |
| Inherited architect | 7.5 | 7 | 7 | 8 | 7.5 |
| Mean | 7.88 | 7.13 | 7.63 | 7.88 | 7.63 |

Junior A, hardest first:

- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: three functions and about eight inputs to hold at once; two rereads after the comments
- Locality: `internal/core/on_error.go:42` errorReporter.writeError: a counter shared across goroutines whose deadlock rule rests on SDK code the repo cannot show
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the bridge's offset arithmetic is new to a cold reader
- Self-sufficiency: `internal/core/resource.go:20` buildResource: nothing visible reads OTEL_RESOURCE_ATTRIBUTES, so the README claim stays unresolved
- Shape: `internal/core/otlp_exporter_config.go:28` exporterOptions: the noTLS argument and the ignored gRPC path hide the per-transport difference

Mid A, hardest first:

- Locality: `internal/core/on_error.go:42` errorReporter.writeError: a lock-free counter whose deadlock rule is enforced nowhere, only documented
- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: each check exists for a quirk of a different function; resolveOTLPEndpoint had to stay open beside it
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: the offset rests on the bridge's mapping, guarded by a test name only
- Locality: `internal/core/level.go:31` levelGate: one rule on two paths
- Shape: `internal/core/otlp_logs.go:59` newLogExporter: WithTLSCredentials(insecure...) passed as noTLS reads as a contradiction

Maintainability senior, hardest first:

- Shape, Self-sufficiency: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: validate and resolve are tangled; resolveOTLPEndpoint's doc does not say it relies on the validator
- Locality: `internal/core/level.go:20` levelGate: applied in two places while the built-in handlers rely on an outside gate
- Self-sufficiency: `internal/core/level.go:41` levelGate.passesSeverity: leans on a test and on upstream behaviour
- Shape: `internal/core/otlp_logs.go:59` newLogExporter: the noTLS argument reads as TLS credentials at three call sites
- Locality: `internal/core/init.go:51` initWith: the warning goes through a second multiHandler with no reporter

Inherited architect, would restructure first:

- Navigation, Shape: `internal/core/bundle.go:26` Telemetry: the type sits in bundle.go while telemetry.go holds only the package doc
- Navigation, Shape: `internal/core/otlp_exporter_config.go:40` validateOTLPEndpoint: validation lives in a file named for exporter config, apart from validate in init.go
- Locality: `internal/core/on_error.go:28` errorReporter.running: hidden shared state across goroutines
- Locality: `internal/core/init.go:51` initWith: order dependence between six steps
- Shape: `internal/core/init.go:174` logOutputs: log outputs go by three names, local, LogHandlers and outputs

## 2026-12-07T18:06:09Z, item-26 at 81beefc

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 8 | 8 | 7.5 |
| Mid A | 8 | 7 | 8 | 7 | 7.5 |
| Maintainability senior | 8 | 7.5 | 8 | 7 | 7.5 |
| Inherited architect | 7.5 | 7 | 7 | 8 | 7.5 |
| Mean | 7.88 | 7.13 | 7.75 | 7.50 | 7.50 |

Junior A, hardest first:

- Shape, Overall: `otlp_exporter_config.go:40` validateOTLPEndpoint: five rejection paths over three functions, and what url.Parse does with %, userinfo, ? and #
- Locality, Overall: `on_error.go:42` errorReporter.writeError: one counter shared by two entry points, understood only from the long comment
- Self-sufficiency: `level.go:41` levelGate.passesSeverity: the bridge's severity offset is taken on trust
- Locality: `init.go:61` initWith: the step order is held by a comment, not by the code

Mid A, hardest first:

- Locality, Self-sufficiency, Overall: `on_error.go:42` errorReporter.writeError: correct only given SDK goroutine facts the repo cannot show
- Self-sufficiency, Overall: `init.go:23` Init: the cancelled-ctx error cause can't be traced to any code in this repo
- Shape: `otlp_exporter_config.go:40` validateOTLPEndpoint: clever rather than obvious; needs url.Parse and SplitHostPort behaviour on brackets and %25
- Self-sufficiency: `level.go:41` levelGate.passesSeverity: the offset makes sense only with knowledge of the otelslog bridge

Maintainability senior, hardest first:

- Self-sufficiency, Overall: `init.go:23` Init: the doc names a cancelled ctx as an error cause, and no path in this repo or its tests shows it
- Shape: `otlp_exporter_config.go:40` validateOTLPEndpoint: validation round-trips the value through three functions and the standard library's parser
- Locality: `on_error.go:42` errorReporter.writeError: one atomic counter with two drop rules, and a deadlock the code says it can't prevent
- Self-sufficiency: `otlp_exporter_config.go:28` exporterOptions: TLS is decided by the scheme and a per-transport noTLS option

Inherited architect, would restructure first:

- Locality, Overall: `on_error.go:42` errorReporter.writeError: silent write-error drop, with the process's error handler shared by the last Init
- Locality: `level.go:41` levelGate.passesSeverity: the level gate is applied twice
- Locality: `init.go:61` initWith: the step order carries the safety of the function
- Shape: `options.go:101` Options.OnError: the OnError contract is written four times (README, options.go, on_error.go, init.go)

## 2026-12-07T18:08:53Z, item-26 rerun at 81beefc

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 7.5 | 7 | 7.5 |
| Mid A | 8 | 7 | 8 | 7.5 | 7.5 |
| Maintainability senior | 8 | 7 | 8 | 7 | 7.5 |
| Inherited architect | 7.5 | 7 | 7.5 | 8 | 7.5 |
| Mean | 7.88 | 7.00 | 7.75 | 7.38 | 7.50 |

Junior A, hardest first:

- Locality, Overall: `on_error.go:42` errorReporter.writeError: four rules at once, one counter shared across goroutines; reread three times
- Shape: `otlp_exporter_config.go:40` validateOTLPEndpoint: three functions that depend on each other, and the host comparison catches what url.Parse decodes
- Self-sufficiency: `init.go:23` Init: the cancelled-ctx error cause can't be traced to any code in this repo
- Self-sufficiency: `resource.go:20` buildResource: nothing says where OTEL_RESOURCE_ATTRIBUTES reaches the resource

Mid A, hardest first:

- Locality, Overall: `on_error.go:42` errorReporter.writeError: one atomic counter with opposite rules at two entry points, and a deadlock the code leaves to the caller
- Shape: `otlp_exporter_config.go:40` validateOTLPEndpoint: checks the endpoint through the resolver it guards
- Self-sufficiency: `resource.go:20` buildResource: the env-variable merge happens in the SDK, and only a test shows it
- Self-sufficiency: `otlp_exporter_config.go:28` exporterOptions: nothing says why nil turns TLS off for HTTP

Maintainability senior, hardest first:

- Self-sufficiency, Overall: `init.go:190` logOutputs: neither it nor `handler_multi.go:31` says why OTLP must come last
- Shape: `otlp_exporter_config.go:40` validateOTLPEndpoint: it and resolveOTLPEndpoint depend on each other in a cycle
- Locality: `on_error.go:42` errorReporter.writeError: process-wide counter drops write errors of unrelated goroutines
- Self-sufficiency: `resource.go:20` buildResource: the README's env-variable promises are kept somewhere the code doesn't show

Inherited architect, would restructure first:

- Locality, Overall: `on_error.go:42` errorReporter.writeError: the OnError contract is spread over four places, and the error handler is process-global
- Locality: `level.go:41` levelGate.passesSeverity: the level gate is applied in two places, with a hard-coded bridge offset
- Navigation: `otlp_exporter_config.go:17` exporterEndpoint: the file name points to a config, and it holds endpoint code
- Shape: `handler_multi.go:13` multiHandler: three jobs under a one-job name

## 2026-12-07T20:27:31Z, PR #60 at 4c83ed2, against 14be92b

Ruling: better

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Mid A | better | better | better | worse | better |
| Inherited architect | better | better | same | worse | better |

Mid A, decided by:

- Locality, Shape: `init.go:115` `settings`: Options is read once into settings, so no provider reads the raw endpoint, OTLPInsecure or Level
- Locality: `init.go:226` `startProviders`: returns a value and shuts down its own half-started providers
- Navigation, Locality: `otlp_endpoint.go:20` `collectorURL`: one function checks the endpoint and returns the URL the exporters use
- Self-sufficiency: `options.go:80` `OnError`: the godoc defers re-entrancy rules to the README
- Self-sufficiency: `init.go:36` `Init`: errors after startup go where the README says, and the wrapping is broken
- Self-sufficiency: `doc.go:4` `package telemetry`: the reason for one root package is no longer in code
- Locality, Shape: `on_error.go:12` `errorReporter`: one guarded entry point instead of two sharing a counter
- Locality: `logger.go:73` `emit`: call depth is a contract across two files, stated only at emit

Inherited architect, decided by:

- Overall, Locality: `init.go:115` `settings`: each value is read once and every provider builds from it
- Locality: `init.go:226` `startProviders`: cleans up its own half-started set, at the cost of near-identical provider-holder names
- Locality, Navigation: `on_error.go:12` `errorReporter`: one entry point, so the unit to read for a looping OnError is obvious
- Navigation: `README.md:224` `OnError`: the whole contract under one heading
- Self-sufficiency: `init.go:84` `initWith`: nothing in the code says why the SDK path needs no recursion guard
- Self-sufficiency: `options.go:80` `Options.OnError`: the field doc defers to the README for the goroutine and drop rules
- Self-sufficiency: `doc.go:1` `package telemetry`: the reason for one root package is only a title in AGENTS.md
- Locality: `logger.go:73` `emit`: runtime.Callers(3) makes call depth a contract across logger.go and tracer.go
- Locality: `otlp_endpoint.go:64` `exporterOptions`: a nil invariant spans three files
- Locality: `handler_builtin.go:47` `line`: rendering is apart from the locked write

## 2026-12-08T10:41:31Z, PR #64 at 00c3b67

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 7.5 | 6.5 | 7.5 | 6.5 | 7 |
| Mid A | 8 | 7 | 7.5 | 7 | 7.5 |
| Maintainability senior | 8 | 7 | 7.5 | 7 | 7.5 |
| Inherited architect | 7.5 | 6.5 | 7 | 7 | 7 |
| Mean | 7.75 | 6.75 | 7.38 | 6.88 | 7.25 |

Junior A, hardest first:

- Self-sufficiency, Locality: `on_error.go:25` `writeError`: the guard's rules are spread over the code, init.go:84, the README and the changelog
- Shape: `otlp_endpoint.go:20` `collectorURL`: the order of the checks matters and rests on net/url quirks
- Self-sufficiency: `level.go:41` `passesSeverity`: bridgeOffset rests on the otelslog bridge's mapping
- Locality: `logger.go:73` `emit`: runtime.Callers(3) makes call depth a contract only a comment states
- Locality: `otlp_endpoint.go:64` `exporterOptions`: dereferences s.collector on an invariant stated in init.go:118

Mid A, hardest first:

- Navigation, Self-sufficiency: `on_error.go:25` `writeError`: the contract is split over four places, the README among them
- Shape: `otlp_endpoint.go:20` `collectorURL`: five rejection branches to hold at once, in a fixed order
- Shape, Self-sufficiency: `otlp_endpoint.go:64` `exporterOptions`: noTLS names a gRPC credentials option, and its claims rest on upstream behaviour
- Locality: `logger.go:73` `emit`: the caller-skip count depends on how tracer.go calls it
- Locality: `level.go:20` `levelGate`: one rule enforced at two points, and builtinHandler.Enabled relies on it
- Shape: `tracer.go:43` `Extract`: "fresh root span" holds only when ctx holds no span

Maintainability senior, hardest first:

- Self-sufficiency, Locality: `on_error.go:25` `writeError`: four cases to hold, and the full rules are only in the README
- Shape: `otlp_endpoint.go:20` `collectorURL`: the checks work only in a fixed order
- Locality: `init.go:64` `initWith`: two output lists and a second multiHandler without a reporter
- Locality: `logger.go:73` `emit`: an invariant that lives only in a comment
- Shape: `init.go:226` `startProviders`: providers, startedProviders and started read too alike
- Navigation: `otlp_endpoint.go:64` `exporterOptions`: lives in otlp_endpoint.go, and its TLS facts are taken on trust

Inherited architect, would restructure first:

- Navigation: `init.go:270` `logOutputs`: the OTLP log path is split over init.go, otlp_logs.go and level.go
- Shape: `init.go:131` `resolve`: the rules for Options sit in init.go, not options.go
- Locality, Self-sufficiency: `on_error.go:17` `errorReporter`: holds half of OnError; the SDK half is installed at init.go:84
- Locality: `logger.go:73` `emit`: the caller-depth invariant binds logger.go and tracer.go
- Shape: `bundle.go:94` `providers`: near the same name as startedProviders for overlapping things
- Locality: `init.go:174` `checkNames`: the range check assumes Metrics is the last signal

## 2026-12-08T10:42:55Z, PR #64 rerun at 00c3b67

| Seat | Navigation | Locality | Shape | Self-sufficiency | Overall |
|---|---|---|---|---|---|
| Junior A | 8 | 7 | 8 | 7 | 7.5 |
| Mid A | 8 | 7 | 8 | 7 | 7.5 |
| Maintainability senior | 8 | 7 | 8 | 7 | 7.5 |
| Inherited architect | 7.5 | 7 | 7.5 | 7 | 7 |
| Mean | 7.88 | 7.00 | 7.88 | 7.00 | 7.38 |

Junior A, hardest first:

- Locality, Self-sufficiency: `on_error.go:25` `writeError`: one counter spans every goroutine, and the SDK path is explained only in prose
- Locality: `logger.go:73` `emit`: the call-depth rule is not enforced in the code
- Self-sufficiency: `level.go:41` `passesSeverity`: bridgeOffset made sense only with the comment and a test's name
- Shape: `otlp_endpoint.go:20` `collectorURL`: four checks to hold in order
- Shape: `otlp_endpoint.go:64` `exporterOptions`: noTLS means a different option per transport
- Locality: `init.go:64` `initWith`: the steps must run in order, with a local and an all output list

Mid A, hardest first:

- Locality, Self-sufficiency: `on_error.go:25` `writeError`: why SDK errors need no guard was clear only from the README
- Shape: `otlp_endpoint.go:20` `collectorURL`: five rejection layers whose order matters
- Locality: `init.go:64` `initWith`: five steps that depend on their order
- Self-sufficiency: `level.go:41` `passesSeverity`: a coupling to the otelslog bridge the code doesn't show
- Self-sufficiency: `otlp_endpoint.go:64` `exporterOptions`: the TLS rule had to be checked against the README
- Locality: `logger.go:73` `emit`: only a comment enforces the skip depth

Maintainability senior, hardest first:

- Locality, Self-sufficiency: `on_error.go:25` `writeError`: a process-wide count, the SDK path at init.go:84 and the README to hold at once
- Shape: `otlp_endpoint.go:20` `collectorURL`: the order of the checks took several rereads
- Locality: `otlp_endpoint.go:64` `exporterOptions`: the TLS rule is stated only on settings.collector in init.go
- Self-sufficiency: `level.go:41` `passesSeverity`: tied to how otelslog maps levels
- Locality: `logger.go:73` `emit`: only a comment enforces the direct call
- Locality: `init.go:64` `initWith`: the resource warning goes around the error reporter

Inherited architect, would restructure first:

- Locality: `init.go:64` `initWith`: five ordered steps and two handler lists
- Locality, Self-sufficiency: `on_error.go:25` `writeError`: guards write errors only; the SDK path is a second one
- Locality: `level.go:41` `passesSeverity`: only a test's name protects bridgeOffset
- Shape: `otlp_endpoint.go:20` `collectorURL`: three checks that each cover a gap in the next
- Navigation: `handler_builtin.go:37` `Handle`: the mutex held across the write is the answer to a blocked service, and one comment says so
- Locality: `logger.go:73` `emit`: a fragile contract between two files
