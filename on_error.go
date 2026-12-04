package telemetry

import "sync/atomic"

// errorReporter is the one caller of Options.OnError. It has two entry
// points: sdkError, which Init installs as the OTel SDK's error handler, and
// writeError, which multiHandler calls for a bundle's logger and every logger
// derived from it.
//
// The two differ in one rule. writeError drops its error while any onError
// call runs, and sdkError never drops. The reasons:
//
//   - onError may log through the bundle. If that log call fails, its write
//     error would call onError again, without end. Only writeError, on the
//     logging goroutine, can recurse that way, so only it drops.
//   - running counts the onError calls on every goroutine, since it can't tell
//     which goroutine called onError. So writeError also drops a write error
//     from an unrelated goroutine while onError runs.
//   - The SDK reports each error once and has no guard of its own, so sdkError
//     must pass every error on. The bundle's batching providers report on SDK
//     goroutines, never inside onError, so sdkError can't recurse through them.
//   - A provider the caller built with a simple span processor does report
//     inside onError, on the goroutine that ended the span, while the processor
//     holds its export lock. If onError ends another span of that provider, it
//     deadlocks. Nothing here prevents that: Options.OnError tells the caller.
type errorReporter struct {
	onError func(error)
	running atomic.Int32 // the onError calls in progress, on any goroutine
}

// sdkError hands onError an error from the OTel SDK. It counts itself in
// running so that writeError drops meanwhile, and never drops itself.
func (r *errorReporter) sdkError(err error) {
	r.running.Add(1)
	defer r.running.Add(-1)
	r.onError(err)
}

// writeError hands onError a log call's write errors, which slog would
// otherwise discard, unless an onError call is running. A nil reporter, which
// a bundle without Options.OnError has, drops every error.
func (r *errorReporter) writeError(err error) {
	if r == nil || err == nil {
		return
	}
	if r.running.Add(1) > 1 {
		r.running.Add(-1)
		return
	}
	defer r.running.Add(-1)
	r.onError(err)
}
