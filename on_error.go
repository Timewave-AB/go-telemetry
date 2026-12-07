package telemetry

import "sync/atomic"

// errorReporter hands Options.OnError the write errors of a bundle's log
// calls, which slog would otherwise discard. Init installs OnError itself as
// the OTel SDK's error handler, so SDK errors don't pass through here. They
// need no guard: with the bundle's batching providers, an error that OnError
// logs doesn't come back through the SDK at once. If that record's export
// fails later, OnError gets that error, as the README says. A provider with a
// simple processor (sdktrace.WithSyncer) isn't safe: OnError must not end its
// spans, which deadlocks.
//
// OnError may log through the bundle, and a failed write there would call it
// again without end. running stops that. It counts writeError's OnError calls
// on every goroutine, since it can't tell which goroutine is inside one.
type errorReporter struct {
	onError func(error)
	running atomic.Int32 // writeError's onError calls in progress, on any goroutine
}

// writeError hands onError a log call's write errors, unless another
// writeError's onError call is running. A nil reporter, which a bundle
// without Options.OnError has, drops every error.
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
