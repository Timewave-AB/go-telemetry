package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"testing"
	"time"
)

func newJSONHandlerForTest(t *testing.T) (slog.Handler, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	return NewJSONHandler(&buf), &buf
}

func TestJSONHandlerSimpleRecord(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	emit(t, h, LevelInfo, "started", slog.Int("workers", 4))
	want := `{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"started","workers":4}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestJSONHandlerValueKinds(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	emit(t, h, LevelWarn, "kinds",
		slog.String("s", "a \"b\" <c>\n"),
		slog.Int64("i", -3),
		slog.Uint64("u", 7),
		slog.Bool("b", true),
		slog.Float64("f", 1.5),
		slog.Float64("inf", math.Inf(1)),
		slog.Float64("nan", math.NaN()),
		slog.Duration("d", 1500*time.Millisecond),
		slog.Time("t", time.Date(2026, 1, 2, 3, 4, 5, 6, time.FixedZone("x", 3600))),
		slog.Any("err", errors.New("boom")),
	)
	want := `{"time":"2026-05-24T14:02:11Z","level":"WARN","msg":"kinds",` +
		`"b":true,"d":"1.5s","err":"boom","f":1.5,"i":-3,"inf":"+Inf","nan":"NaN",` +
		`"s":"a \"b\" <c>\n","t":"2026-01-02T02:04:05.000000006Z","u":7}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Errorf("line is not valid JSON: %v", err)
	}
}

func TestJSONHandlerGroupsAndWithAttrs(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	child := h.WithAttrs([]slog.Attr{slog.String("service", "api")}).WithGroup("req")
	emit(t, child, LevelInfo, "handled", slog.String("id", "abc"), slog.Group("user", slog.Int("n", 1)))
	want := `{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"handled","req.id":"abc","req.user.n":1,"service":"api"}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestJSONHandlerWritesTraceIDsInSortedPlace(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelInfo, "in span", 0)
	r.AddAttrs(slog.String("user", "u1"), slog.Int("alpha", 1))
	if err := h.Handle(spanCtx(t), r); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	want := `{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"in span","alpha":1,` +
		`"span_id":"1112131415161718","trace_id":"0102030405060708090a0b0c0d0e0f10","user":"u1"}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// redactedGroup is a LogValuer whose value is a group holding another LogValuer.
type redactedGroup struct{ token secretToken }

func (g redactedGroup) LogValue() slog.Value {
	return slog.GroupValue(slog.Any("token", g.token), slog.Int("n", 1))
}

type secretToken string

func (secretToken) LogValue() slog.Value { return slog.StringValue("[REDACTED]") }

func TestJSONHandlerFlattensAGroupALogValuerReturns(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	emit(t, h, LevelInfo, "login", slog.Any("auth", redactedGroup{token: "hunter2"}))
	want := `{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"login","auth.n":1,"auth.token":"[REDACTED]"}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestJSONHandlerInlinesAGroupWithAnEmptyKey(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	emit(t, h.WithGroup("req"), LevelInfo, "m", slog.Group("", slog.Int("n", 1)))
	want := `{"time":"2026-05-24T14:02:11Z","level":"INFO","msg":"m","req.n":1}` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestJSONHandlerOmitsAZeroTime(t *testing.T) {
	h, buf := newJSONHandlerForTest(t)
	if err := h.Handle(context.Background(), slog.NewRecord(time.Time{}, LevelInfo, "m", 0)); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if got, want := buf.String(), `{"level":"INFO","msg":"m"}`+"\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
