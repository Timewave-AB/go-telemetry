package telemetry

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.opentelemetry.io/otel/trace"
)

// fixedTime is used so output is deterministic.
var fixedTime = time.Date(2026, 5, 24, 14, 2, 11, 0, time.UTC)

func newTextHandlerForTest(t *testing.T) (slog.Handler, *bytes.Buffer) {
	t.Helper()
	var buf bytes.Buffer
	return NewTextHandler(&buf), &buf
}

func emit(t *testing.T, h slog.Handler, lvl slog.Level, msg string, attrs ...slog.Attr) {
	t.Helper()
	r := slog.NewRecord(fixedTime, lvl, msg, 0)
	r.AddAttrs(attrs...)
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatalf("Handle: %v", err)
	}
}

func TestTextHandlerSimpleRecord(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	emit(t, h, LevelInfo, "hello")
	got := buf.String()
	want := `2026-05-24T14:02:11Z [INFO] msg="hello"` + "\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerAllLevels(t *testing.T) {
	cases := []struct {
		lvl  slog.Level
		want string
	}{
		{LevelError, "ERROR"},
		{LevelWarn, "WARN"},
		{LevelInfo, "INFO"},
		{LevelVerbose, "VERBOSE"},
		{LevelDebug, "DEBUG"},
	}
	for _, c := range cases {
		t.Run(c.want, func(t *testing.T) {
			h, buf := newTextHandlerForTest(t)
			emit(t, h, c.lvl, "x")
			if !strings.Contains(buf.String(), "["+c.want+"]") {
				t.Errorf("missing tag in %q", buf.String())
			}
		})
	}
}

func TestTextHandlerAttrsSortedAlphabetically(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	emit(t, h, LevelInfo, "msg",
		slog.String("zeta", "z"),
		slog.Int("alpha", 1),
		slog.String("mike", "m"),
	)
	got := buf.String()
	want := `2026-05-24T14:02:11Z [INFO] msg="msg" alpha=1 mike="m" zeta="z"` + "\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerWithAttrsPersist(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	child := h.WithAttrs([]slog.Attr{slog.String("service", "queue-worker")})
	emit(t, child, LevelInfo, "first")
	emit(t, child, LevelInfo, "second", slog.Int("n", 42))
	out := buf.String()
	// Each line carries the persisted attr and the per-record attrs, sorted.
	want := strings.Join([]string{
		`2026-05-24T14:02:11Z [INFO] msg="first" service="queue-worker"`,
		`2026-05-24T14:02:11Z [INFO] msg="second" n=42 service="queue-worker"`,
		"",
	}, "\n")
	if out != want {
		t.Errorf("got  %q\nwant %q", out, want)
	}
}

func TestTextHandlerWithGroupNestsKeys(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	child := h.WithGroup("req").WithAttrs([]slog.Attr{slog.String("id", "abc")})
	emit(t, child, LevelInfo, "hit", slog.Int("status", 200))
	got := buf.String()
	// Group prefixes both persisted and per-record attrs; alphabetical sort.
	want := `2026-05-24T14:02:11Z [INFO] msg="hit" req.id="abc" req.status=200` + "\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerTimestampUTC(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	// The record's time is in another zone and holds a fraction of a second.
	loc, _ := time.LoadLocation("Europe/Stockholm")
	r := slog.NewRecord(time.Date(2026, 5, 24, 16, 0, 0, 987_000_000, loc), LevelInfo, "x", 0)
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(buf.String(), "2026-05-24T14:00:00Z ") {
		t.Errorf("expected the time in UTC, to the second, got %q", buf.String())
	}
}

func TestTextHandlerQuotesNonStringValuesNeedingIt(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelError, "boom", 0)
	// An error sorts before retryIn, so an unquoted value swallows the next field.
	r.AddAttrs(
		slog.Any("error", errors.New("dial tcp: connection refused")),
		slog.Duration("retryIn", time.Second),
	)
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}

	got := buf.String()
	want := `2026-05-24T14:02:11Z [ERROR] msg="boom" error="dial tcp: connection refused" retryIn=1s` + "\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerLeavesSimpleValuesUnquoted(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelInfo, "hit", 0)
	r.AddAttrs(
		slog.Int("status", 200),
		slog.Bool("ok", true),
		slog.Uint64("size", 42),
		slog.Float64("ratio", 1.5),
		slog.Float64("nan", math.NaN()),
	)
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}

	got := buf.String()
	want := `2026-05-24T14:02:11Z [INFO] msg="hit" nan=NaN ok=true ratio=1.5 size=42 status=200` + "\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerKeepsAMultilineValueOnOneLine(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelError, "telemetry", 0)
	// errors.Join separates with a newline and no space, which is what this
	// package hands to Options.OnError.
	r.AddAttrs(
		slog.Any("error", errors.Join(errors.New("timeout"), errors.New("canceled"))),
		slog.Duration("retryIn", time.Second),
	)
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}

	got := buf.String()
	if lines := strings.Count(got, "\n"); lines != 1 {
		t.Errorf("record produced %d lines, want 1: %q", lines, got)
	}
	want := `2026-05-24T14:02:11Z [ERROR] msg="telemetry" error="timeout\ncanceled" retryIn=1s` + "\n"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerQuotesTabbedValue(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelInfo, "x", 0)
	r.AddAttrs(slog.Any("tabbed", errors.New("a\tb")), slog.Int("next", 1))
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}

	want := `2026-05-24T14:02:11Z [INFO] msg="x" next=1 tabbed="a\tb"` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerRendersTimeAttrAsISOInUTC(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	loc, _ := time.LoadLocation("Europe/Stockholm")
	r := slog.NewRecord(fixedTime, LevelInfo, "x", 0)
	r.AddAttrs(slog.Time("at", time.Date(2026, 5, 24, 16, 0, 0, 0, loc)))
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}

	want := `2026-05-24T14:02:11Z [INFO] msg="x" at=2026-05-24T14:00:00Z` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerQuotesAnEmptyRendering(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelInfo, "x", 0)
	r.AddAttrs(slog.Any("blank", emptyStringer{}), slog.Int("next", 1))
	if err := h.Handle(context.Background(), r); err != nil {
		t.Fatal(err)
	}

	want := `2026-05-24T14:02:11Z [INFO] msg="x" blank="" next=1` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

type emptyStringer struct{}

func (emptyStringer) String() string { return "" }

const concurrentWorkers = 32

// runConcurrently runs fn in concurrentWorkers goroutines that all wait on one
// channel before they start, so they overlap, and returns when all are done.
func runConcurrently(fn func(worker int)) {
	var ready, done sync.WaitGroup
	start := make(chan struct{})
	for w := 0; w < concurrentWorkers; w++ {
		ready.Add(1)
		done.Add(1)
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			fn(w)
		}()
	}
	ready.Wait()
	close(start)
	done.Wait()
}

// emitFromWorker is emit for a goroutine other than the test's: t.Fatalf may
// only run on the test's own goroutine, so it reports with t.Errorf.
func emitFromWorker(t *testing.T, h slog.Handler, msg string, attrs ...slog.Attr) {
	r := slog.NewRecord(fixedTime, LevelInfo, msg, 0)
	r.AddAttrs(attrs...)
	if err := h.Handle(context.Background(), r); err != nil {
		t.Errorf("Handle: %v", err)
	}
}

func TestTextHandlerConcurrentRootAndClonesKeepLinesWhole(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	runConcurrently(func(w int) {
		var handler slog.Handler = h
		if w%2 == 0 {
			handler = h.WithAttrs([]slog.Attr{slog.Int("clone", w)})
		}
		for i := 0; i < 50; i++ {
			emitFromWorker(t, handler, "concurrent", slog.Int("worker", w))
		}
	})

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	if len(lines) != concurrentWorkers*50 {
		t.Fatalf("got %d lines, want %d", len(lines), concurrentWorkers*50)
	}
	for _, line := range lines {
		if !strings.HasPrefix(line, "2026-05-24T14:02:11Z [INFO] msg=\"concurrent\" ") || !strings.Contains(line, " worker=") {
			t.Fatalf("interleaved line: %q", line)
		}
	}
}

func TestTextHandlerConcurrentNestedGroupsKeepTheirOwnPrefix(t *testing.T) {
	// A handler derived with WithGroup keeps its own prefix while goroutines share it.
	root, buf := newTextHandlerForTest(t)
	h := root.WithGroup("a").WithGroup("b").WithGroup("c")
	runConcurrently(func(w int) {
		group := slog.Group("g"+strconv.Itoa(w), slog.Int("k", w))
		for i := 0; i < 50; i++ {
			emitFromWorker(t, h, "nested", group)
		}
	})

	for _, line := range strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n") {
		var worker int
		i := strings.Index(line, " a.b.c.g")
		if i < 0 {
			t.Fatalf("line lacks its group prefix: %q", line)
		}
		if _, err := fmt.Sscanf(line[i:], " a.b.c.g%d.k=%d", &worker, new(int)); err != nil {
			t.Fatalf("unparsable line %q: %v", line, err)
		}
		want := fmt.Sprintf(" a.b.c.g%d.k=%d", worker, worker)
		if !strings.HasSuffix(line, want) {
			t.Fatalf("line took another goroutine's group prefix: %q", line)
		}
	}
}

func spanCtx(t *testing.T) context.Context {
	t.Helper()
	traceID, err := trace.TraceIDFromHex("0102030405060708090a0b0c0d0e0f10")
	if err != nil {
		t.Fatal(err)
	}
	spanID, err := trace.SpanIDFromHex("1112131415161718")
	if err != nil {
		t.Fatal(err)
	}
	return trace.ContextWithSpanContext(context.Background(),
		trace.NewSpanContext(trace.SpanContextConfig{TraceID: traceID, SpanID: spanID}))
}

func TestTextHandlerWritesTraceIDsInSortedPlace(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelInfo, "in span", 0)
	r.AddAttrs(slog.String("user", "u1"), slog.Int("alpha", 1), slog.String("startup", "s"))
	if err := h.Handle(spanCtx(t), r); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	want := `2026-05-24T14:02:11Z [INFO] msg="in span" alpha=1 span_id="1112131415161718" startup="s" trace_id="0102030405060708090a0b0c0d0e0f10" user="u1"` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerTraceIDsStayOutsideGroups(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	r := slog.NewRecord(fixedTime, LevelInfo, "in span", 0)
	r.AddAttrs(slog.Int("n", 1))
	if err := h.WithGroup("req").Handle(spanCtx(t), r); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	want := `2026-05-24T14:02:11Z [INFO] msg="in span" req.n=1 span_id="1112131415161718" trace_id="0102030405060708090a0b0c0d0e0f10"` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerWritesNoTraceIDsOutsideASpan(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	emit(t, h, LevelInfo, "no span")
	if got := buf.String(); strings.Contains(got, "trace_id") || strings.Contains(got, "span_id") {
		t.Errorf("line outside a span carries IDs: %q", got)
	}
}

func TestTextHandlerKeepsAttrsWithOneKeyInTheOrderLogged(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	child := h.WithAttrs([]slog.Attr{slog.String("k", "with")})
	emit(t, child, LevelInfo, "dup", slog.String("k", "first"), slog.String("k", "second"), slog.String("a", "x"))
	want := `2026-05-24T14:02:11Z [INFO] msg="dup" a="x" k="with" k="first" k="second"` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerOmitsAZeroTime(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	if err := h.Handle(context.Background(), slog.NewRecord(time.Time{}, LevelInfo, "m", 0)); err != nil {
		t.Fatalf("Handle: %v", err)
	}
	if got, want := buf.String(), `[INFO] msg="m"`+"\n"; got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerQuotesAKeyThatCouldForgeAFieldOrALine(t *testing.T) {
	for name, tc := range map[string]struct{ key, want string }{
		"empty":                  {"", `""`},
		"equals":                 {"a=b", `"a=b"`},
		"invalid UTF-8":          {"a\xffb", `"a\xffb"`},
		"newline":                {"x\n2026-01-01T00:00:00Z [ERROR] msg", `"x\n2026-01-01T00:00:00Z [ERROR] msg"`},
		"non-breaking space":     {"a\u00a0b", `"a\u00a0b"`},
		"quote":                  {`a"b`, `"a\"b"`},
		"space":                  {"a b", `"a b"`},
		"tab":                    {"a\tb", `"a\tb"`},
		"unicode line separator": {"a\u2028b", `"a\u2028b"`},
	} {
		t.Run(name, func(t *testing.T) {
			h, buf := newTextHandlerForTest(t)
			emit(t, h, LevelInfo, "m", slog.String(tc.key, "v"))

			want := `2026-05-24T14:02:11Z [INFO] msg="m" ` + tc.want + `="v"` + "\n"
			if got := buf.String(); got != want {
				t.Errorf("got  %q\nwant %q", got, want)
			}
		})
	}
}

func TestTextHandlerQuotesAGroupNameThatCouldForgeAFieldOrALine(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	emit(t, h.WithGroup("g\nh i"), LevelInfo, "m", slog.String("k", "v"))

	want := `2026-05-24T14:02:11Z [INFO] msg="m" "g\nh i.k"="v"` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestTextHandlerLeavesOrdinaryKeysUnquoted(t *testing.T) {
	h, buf := newTextHandlerForTest(t)
	emit(t, h.WithGroup("req"), LevelInfo, "m", slog.String("id", "a"), slog.String("größe-1_x", "b"))

	want := `2026-05-24T14:02:11Z [INFO] msg="m" req.größe-1_x="b" req.id="a"` + "\n"
	if got := buf.String(); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}
