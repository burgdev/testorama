package server

// ingest_farewell_internal_test.go — the arbiter of a detached batch's end
// lines (ingest_farewell.go; the code review's D3): the two sequential
// orders read one story, and under contention — the batch ending WHILE the
// handler's "continues" line is printing — the end's line lands after it,
// never before it. Mutants: the end-check dropped from depart (a departure
// after the end prints "continues" over a "finished"); the gone-flag
// ignored by finish ("finished" for a client that left); the lock dropped
// (the end's line lands mid-print, before the handler's).

import (
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"
)

// The three lines of a detached batch's life, as the handler and the
// goroutine print them.
const (
	lineContinues = "ingest: client went away; the accepted batch continues"
	lineFinished  = "ingest: batch finished"
	lineWithout   = "ingest: batch finished without its client"
)

// farewellLog records every line, in print order; onLine runs on the
// printing goroutine BEFORE its record lands (the contention hook).
type farewellLog struct {
	mu      sync.Mutex
	records []string
	onLine  func(msg string)
}

func (h *farewellLog) Enabled(context.Context, slog.Level) bool { return true }
func (h *farewellLog) Handle(_ context.Context, r slog.Record) error {
	if h.onLine != nil {
		h.onLine(r.Message)
	}
	h.mu.Lock()
	h.records = append(h.records, r.Message)
	h.mu.Unlock()
	return nil
}
func (h *farewellLog) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *farewellLog) WithGroup(string) slog.Handler      { return h }

func (h *farewellLog) lines() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return append([]string(nil), h.records...)
}

func TestTheFarewellReadsOneStoryInBothOrders(t *testing.T) {
	// A departure before the end: the continuation, then the end without
	// its client.
	h := &farewellLog{}
	log := slog.New(h)
	var f batchFarewell
	f.depart(log, "project", "p")
	f.finish(log, "outcome", "committed")
	if got, want := strings.Join(h.lines(), "|"), lineContinues+"|"+lineWithout; got != want {
		t.Fatalf("a departure before the end printed %q, want %q", got, want)
	}

	// The end before the departure: the end alone — the handler has
	// nothing to say over a finished batch (the end-check dropped from
	// depart reds it with a continuation printed after the end).
	h = &farewellLog{}
	log = slog.New(h)
	f = batchFarewell{}
	f.finish(log, "outcome", "committed")
	f.depart(log, "project", "p")
	if got, want := strings.Join(h.lines(), "|"), lineFinished; got != want {
		t.Fatalf("an end before the departure printed %q, want %q alone", got, want)
	}
}

func TestTheFarewellHoldsItsOrderUnderContention(t *testing.T) {
	h := &farewellLog{}
	log := slog.New(h)
	var f batchFarewell
	ended := make(chan struct{})
	h.onLine = func(msg string) {
		if msg != lineContinues {
			return
		}
		// The batch ends WHILE the handler's line prints: the end must
		// queue behind the print (one mutex decides and prints), so its
		// line can never land first. The handler gives the end 200ms to
		// land before its own record — it never does; the lock dropped,
		// it lands at once.
		go func() {
			f.finish(log, "outcome", "committed")
			close(ended)
		}()
		select {
		case <-ended:
		case <-time.After(200 * time.Millisecond):
		}
	}
	f.depart(log, "project", "p")
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Fatal("the end's line never printed: the arbiter deadlocked")
	}
	got := strings.Join(h.lines(), "|")
	if want := lineContinues + "|" + lineWithout; got != want {
		t.Fatalf("under contention the lines read %q, want %q (the end queues behind the printing continuation)", got, want)
	}
}
