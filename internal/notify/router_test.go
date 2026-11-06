package notify

// router_test.go - the routing engine against a real SQLite store and a
// stub channel: immediate delivery, predicate filtering, mute, the three
// digest modes, quiet-hour holds, the hold-on-transport-error cursor
// (with the documented partial-fan-out duplicate), terminal
// refusals/drops advancing, and buffer cleanup for muted/deleted
// subscriptions.

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// stubDeliverer records deliveries; per-channel modes decide outcomes.
type stubDeliverer struct {
	mu      sync.Mutex
	calls   []Delivery
	okCalls []Delivery        // accepted deliveries (the audit-worthy subset)
	mode    map[string]string // channel → ok | transport | refuse | drop
	ok      int               // accepted deliveries (the audit-worthy ones)
}

func (s *stubDeliverer) Deliver(_ context.Context, channel string, d Delivery) (Ack, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls = append(s.calls, d)
	switch s.mode[channel] {
	case "transport":
		return Ack{}, errors.New("smtp: connection refused")
	case "refuse":
		return Ack{Accepted: false, Detail: "bad address"}, nil
	case "drop":
		return Ack{}, fmt.Errorf("%w: per-plugin queue full", ErrDropped)
	}
	s.okCalls = append(s.okCalls, d)
	s.ok++
	return Ack{Accepted: true, Detail: "ok"}, nil
}

func (s *stubDeliverer) count(channel string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, c := range s.okCalls {
		if c.Subscription.Channel == channel {
			n++
		}
	}
	return n
}

func (s *stubDeliverer) last(channel string) Delivery {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := len(s.calls) - 1; i >= 0; i-- {
		if s.calls[i].Subscription.Channel == channel {
			return s.calls[i]
		}
	}
	return Delivery{}
}

// auditRec captures routing decisions.
type auditRec struct {
	mu     sync.Mutex
	rows   []string // "action target"
	detail map[string]map[string]any
}

func (a *auditRec) record(_ context.Context, actor, action, target string, _, after any) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.rows = append(a.rows, action+" "+target)
	if a.detail == nil {
		a.detail = map[string]map[string]any{}
	}
	if m, ok := after.(map[string]any); ok {
		a.detail[action] = m
	}
}

func (a *auditRec) actions() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]string, len(a.rows))
	for i, r := range a.rows {
		out[i] = r
	}
	return out
}

func (a *auditRec) has(action string) bool {
	for _, r := range a.actions() {
		if len(r) >= len(action) && r[:len(action)] == action {
			return true
		}
	}
	return false
}

// fixture wires router + store + stubs with a mutable clock.
type fixture struct {
	t         *testing.T
	store     *Store
	db        *db.DB
	deliverer *stubDeliverer
	audit     *auditRec
	router    *Router
	now       time.Time
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	f := &fixture{t: t, store: NewStore(d), db: d,
		deliverer: &stubDeliverer{mode: map[string]string{}},
		audit:     &auditRec{},
		now:       time.Date(2025, 6, 5, 14, 0, 0, 0, time.Local)}
	// The store shares the router's injectable clock: digest rows carry
	// created_at from the fixture time, so day-boundary tests can roll
	// the day over by moving f.now.
	f.store.now = func() int64 { return f.now.UnixMilli() }
	f.router = NewRouter(f.store, f.deliverer, f.audit.record, RouterOptions{Now: func() time.Time { return f.now }})
	return f
}

// sub creates a validated subscription and returns it stored.
func (f *fixture) sub(audience, eventType, channel, digest, predicate string) Subscription {
	f.t.Helper()
	s := Subscription{Audience: audience, EventType: eventType, Channel: channel,
		Recipient: "ops@example.test", Digest: digest, Predicate: predicate,
		QuietStart: -1, QuietEnd: -1}
	if err := ValidateSubscription(&s); err != nil {
		f.t.Fatalf("validate: %v", err)
	}
	stored, err := f.store.Create(context.Background(), s)
	if err != nil {
		f.t.Fatalf("create sub: %v", err)
	}
	return stored
}

func (f *fixture) pass() error {
	f.t.Helper()
	return f.router.Pass(context.Background())
}

func TestRouterImmediateDelivery(t *testing.T) {
	f := newFixture(t)
	f.sub("user:admin", "testrun.finished", "chan.ok", DigestImmediate, "verdict != passed")
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed","counters":{"newFails":2}}`)

	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("deliveries = %d, want 1", got)
	}
	d := f.deliverer.last("chan.ok")
	if d.Event.ID != "e1" || d.Subscription.Audience != "user:admin" ||
		d.Subscription.Recipient != "ops@example.test" || d.BatchCount != 1 || d.Reason != "immediate" {
		t.Fatalf("delivery context: %+v", d)
	}
	if !f.audit.has(AuditSent) {
		t.Fatalf("no sent audit row: %v", f.audit.actions())
	}
	// Cursor advanced: a second pass is a no-op.
	if err := f.pass(); err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("re-delivery after advance: %d", got)
	}
}

func TestRouterPredicateFiltersAndMuteSkips(t *testing.T) {
	f := newFixture(t)
	f.sub("user:admin", "testrun.finished", "chan.ok", DigestImmediate, "verdict != passed")
	muted := f.sub("user:muted", "testrun.finished", "chan.muted", DigestImmediate, "")
	muted.Muted = true
	if err := f.store.Update(context.Background(), muted); err != nil {
		t.Fatal(err)
	}
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"passed"}`)

	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("predicate did not filter: %d deliveries", got)
	}
	if got := f.deliverer.count("chan.muted"); got != 0 {
		t.Fatalf("muted sub delivered: %d", got)
	}
	if !f.audit.has(AuditSkipped) {
		t.Fatalf("muted skip not audited: %v", f.audit.actions())
	}
	// Both outcomes are terminal: the cursor advanced past the event.
	cur, _ := f.store.Cursor(context.Background())
	if cur != "e1" {
		t.Fatalf("cursor = %q, want e1", cur)
	}
}

func TestRouterPerRunDigest(t *testing.T) {
	f := newFixture(t)
	f.sub("group:qa", WildcardEvent, "chan.ok", DigestPerRun, "")

	insertRun(t, f.db, "p1", "r1", "live")
	insertEvent(t, f.db, "e1", "defect.created", "p1", "r1", `{"defect":"D1"}`)
	if err := f.pass(); err != nil {
		t.Fatalf("pass 1: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("per-run flushed a live run: %d", got)
	}

	// Finish the run (lifecycle + finished event atomically) - the same
	// pass that sees the event flushes the whole batch.
	if _, err := f.db.Write.ExecContext(context.Background(),
		`UPDATE testruns SET lifecycle='finished' WHERE id=?`, "r1"); err != nil {
		t.Fatal(err)
	}
	insertEvent(t, f.db, "e2", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)
	if err := f.pass(); err != nil {
		t.Fatalf("pass 2: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("per-run deliveries = %d, want 1", got)
	}
	d := f.deliverer.last("chan.ok")
	if d.BatchCount != 2 || d.Reason != "per-run digest" || d.Event.ID != "e2" {
		t.Fatalf("batch context: %+v", d)
	}
	// Rows consumed.
	due, _ := f.store.PerRunDueBatches(context.Background())
	if len(due) != 0 {
		t.Fatalf("digest rows not deleted: %+v", due)
	}
}

func TestRouterDailyDigest(t *testing.T) {
	f := newFixture(t)
	f.sub("group:qa", WildcardEvent, "chan.ok", DigestDaily, "")

	// FIVE finished runs on one day: five testrun.finished events, all
	// folded into the subscription's single daily bucket (across runs).
	for i := 1; i <= 5; i++ {
		run := fmt.Sprintf("r%d", i)
		insertRun(t, f.db, "p1", run, "finished")
		insertEvent(t, f.db, fmt.Sprintf("e%d", i), "testrun.finished", "p1", run, `{"verdict":"failed"}`)
	}
	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("daily flushed on the route pass: %d", got)
	}
	// Hourly flush attempts on the SAME day deliver nothing: a day's
	// events keep folding for that day's single mail.
	for i := 0; i < 3; i++ {
		if err := f.router.FlushDaily(context.Background()); err != nil {
			t.Fatalf("same-day flush: %v", err)
		}
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("same-day flush delivered: %d, want 0 (one mail per day)", got)
	}

	// The day rolls over: the next hourly flush delivers EXACTLY ONE
	// mail folding all five events.
	f.now = f.now.Add(24 * time.Hour)
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatalf("flush daily: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("daily mails = %d, want exactly 1", got)
	}
	d := f.deliverer.last("chan.ok")
	if d.Reason != "daily digest" || d.BatchCount != 5 || d.Subscription.Digest != DigestDaily {
		t.Fatalf("daily context: %+v", d)
	}
	// Rows consumed; a re-flush delivers nothing.
	if daily, _ := f.store.DailyBatches(context.Background()); len(daily) != 0 {
		t.Fatalf("daily rows not consumed: %+v", daily)
	}
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatalf("re-flush: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("re-flush delivered again: %d", got)
	}
}

// TestRouterDailyDigestNewDayKeepsFolding pins the fold boundary from
// the other side: events landing after the day's mail flushed wait for
// TOMORROW's mail - they never ride along late nor flush early.
func TestRouterDailyDigestNewDayKeepsFolding(t *testing.T) {
	f := newFixture(t)
	f.sub("group:qa", WildcardEvent, "chan.ok", DigestDaily, "")
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)
	if err := f.pass(); err != nil {
		t.Fatal(err)
	}
	f.now = f.now.Add(24 * time.Hour)
	insertEvent(t, f.db, "e2", "defect.created", "p1", "", `{"defect":"D1"}`)
	if err := f.pass(); err != nil {
		t.Fatal(err)
	}
	// The day-1 row is due; the day-2 row (same pass, later clock) is not.
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("flush count = %d, want 1", got)
	}
	if d := f.deliverer.last("chan.ok"); d.BatchCount != 1 {
		t.Fatalf("day-2 event rode the day-1 mail: %+v", d)
	}
	if daily, _ := f.store.DailyBatches(context.Background()); len(daily) != 1 || daily[0].Count != 1 {
		t.Fatalf("day-2 rows must keep folding: %+v", daily)
	}
	f.now = f.now.Add(24 * time.Hour)
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.deliverer.count("chan.ok"); got != 2 {
		t.Fatalf("next-day mail missing: %d", got)
	}
}

// TestRouterPerRunDigestFlushesRunLessEvents pins the defect-set shape:
// defect events are project-scoped (testrun_id = ”), so a per-run
// bucket holding run-less rows must flush on the next pass - an
// INNER JOIN on finished runs would buffer them forever (the silent
// black hole).
func TestRouterPerRunDigestFlushesRunLessEvents(t *testing.T) {
	f := newFixture(t)
	f.sub("group:qa", WildcardEvent, "chan.ok", DigestPerRun, "")
	insertEvent(t, f.db, "e1", "defect.created", "p1", "", `{"defect":"D1"}`)
	insertEvent(t, f.db, "e2", "defect.updated", "p1", "", `{"defect":"D1"}`)

	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	// The pass that buffered also flushed (flushes run after routing):
	// run-less rows deliver "immediately-ish", folded per subscription.
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("run-less deliveries = %d, want 1", got)
	}
	d := f.deliverer.last("chan.ok")
	if d.BatchCount != 2 || d.Reason != "per-run digest" || d.Event.ID != "e2" {
		t.Fatalf("run-less batch context: %+v", d)
	}
	if due, _ := f.store.PerRunDueBatches(context.Background()); len(due) != 0 {
		t.Fatalf("run-less rows not consumed: %+v", due)
	}
}

// TestRouterReplayDoesNotDuplicateBuffers pins the idempotent buffer:
// a held-cursor replay re-routes the same events, and the digest rows
// for subscriptions that already buffered them must NOT duplicate
// (inflated batch counts, duplicated content, no audit trace).
func TestRouterReplayDoesNotDuplicateBuffers(t *testing.T) {
	f := newFixture(t)
	f.sub("group:qa", WildcardEvent, "chan.daily", DigestDaily, "")
	f.sub("user:x", "testrun.finished", "chan.flap", DigestImmediate, "")
	f.deliverer.mode["chan.flap"] = "transport"
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)

	// Pass 1: the daily sub buffers e1; the flapping immediate sub holds
	// the cursor short of the event.
	if err := f.pass(); err == nil {
		t.Fatal("pass 1 must report the transport hold")
	}
	// Pass 2 replays e1: the daily sub's buffer must stay at one row.
	if err := f.pass(); err == nil {
		t.Fatal("pass 2 must still report the hold")
	}
	daily, err := f.store.DailyBatches(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(daily) != 1 || daily[0].Count != 1 {
		t.Fatalf("replay re-buffered the digest: %+v", daily)
	}

	// The channel recovers: the cursor advances, the day rolls over, and
	// the flush folds ONE event - not the replay's duplicate.
	f.deliverer.mode["chan.flap"] = "ok"
	if err := f.pass(); err != nil {
		t.Fatalf("recovery pass: %v", err)
	}
	f.now = f.now.Add(24 * time.Hour)
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := f.deliverer.count("chan.daily"); got != 1 {
		t.Fatalf("daily deliveries = %d, want 1", got)
	}
	if d := f.deliverer.last("chan.daily"); d.BatchCount != 1 {
		t.Fatalf("replay inflated the batch: %+v", d)
	}
}

func TestRouterQuietHoursHoldThenFlush(t *testing.T) {
	f := newFixture(t)
	sub := f.sub("user:admin", "testrun.finished", "chan.ok", DigestImmediate, "")
	sub.QuietStart, sub.QuietEnd = 0, 1439 // always quiet (whole day)
	if err := f.store.Update(context.Background(), sub); err != nil {
		t.Fatal(err)
	}
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)

	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("delivered inside quiet hours: %d", got)
	}
	if !f.audit.has(AuditHeld) {
		t.Fatalf("hold not audited: %v", f.audit.actions())
	}
	held, _ := f.store.HeldBatches(context.Background())
	if len(held) != 1 || held[0].Count != 1 {
		t.Fatalf("held rows: %+v", held)
	}
	// Cursor still advanced (the hold is buffered, not pending).
	cur, _ := f.store.Cursor(context.Background())
	if cur != "e1" {
		t.Fatalf("cursor = %q, want e1", cur)
	}

	// Quiet window ends → the next pass flushes the held batch.
	sub.QuietStart, sub.QuietEnd = -1, -1
	if err := f.store.Update(context.Background(), sub); err != nil {
		t.Fatal(err)
	}
	if err := f.pass(); err != nil {
		t.Fatalf("pass 2: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("held flush deliveries = %d, want 1", got)
	}
	if d := f.deliverer.last("chan.ok"); d.Reason != "quiet hours ended" {
		t.Fatalf("flush reason = %q", d.Reason)
	}
}

func TestRouterTransportErrorHoldsCursor(t *testing.T) {
	f := newFixture(t)
	f.sub("user:a", "testrun.finished", "chan.a", DigestImmediate, "")
	f.sub("user:b", "testrun.finished", "chan.b", DigestImmediate, "")
	f.deliverer.mode["chan.b"] = "transport"
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)

	if err := f.pass(); err == nil {
		t.Fatal("pass must report the transport hold")
	}
	if got := f.deliverer.count("chan.a"); got != 1 {
		t.Fatalf("chan.a accepted = %d, want 1", got)
	}
	if got := f.deliverer.count("chan.b"); got != 0 {
		t.Fatalf("chan.b accepted = %d, want 0 (attempt failed)", got)
	}
	cur, _ := f.store.Cursor(context.Background())
	if cur != "" {
		t.Fatalf("cursor advanced over a transport error: %q", cur)
	}
	if !f.audit.has(AuditFailed) {
		t.Fatalf("failure not audited: %v", f.audit.actions())
	}

	// Channel recovers: the event re-delivers. chan.a sees it AGAIN -
	// the documented partial-fan-out duplicate (at-least-once).
	f.deliverer.mode["chan.b"] = "ok"
	if err := f.pass(); err != nil {
		t.Fatalf("pass 2: %v", err)
	}
	// chan.a accepted TWICE - the documented partial-fan-out duplicate;
	// chan.b accepted once (its first attempt failed, this one landed).
	if got := f.deliverer.count("chan.a"); got != 2 {
		t.Fatalf("chan.a accepted = %d, want 2 (documented duplicate)", got)
	}
	if got := f.deliverer.count("chan.b"); got != 1 {
		t.Fatalf("chan.b accepted = %d, want 1", got)
	}
	if f.deliverer.ok != 3 {
		t.Fatalf("total accepted = %d, want 3", f.deliverer.ok)
	}
	cur, _ = f.store.Cursor(context.Background())
	if cur != "e1" {
		t.Fatalf("cursor = %q after recovery", cur)
	}
}

func TestRouterTerminalOutcomesAdvance(t *testing.T) {
	for _, mode := range []string{"refuse", "drop"} {
		f := newFixture(t)
		f.sub("user:x", "testrun.finished", "chan."+mode, DigestImmediate, "")
		f.deliverer.mode["chan."+mode] = mode
		insertRun(t, f.db, "p1", "r1", "finished")
		insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)

		if err := f.pass(); err != nil {
			t.Fatalf("%s: pass must succeed (terminal): %v", mode, err)
		}
		cur, _ := f.store.Cursor(context.Background())
		if cur != "e1" {
			t.Fatalf("%s: cursor = %q, want e1 (terminal advances)", mode, cur)
		}
		want := AuditRefused
		if mode == "drop" {
			want = AuditDropped
		}
		if !f.audit.has(want) {
			t.Fatalf("%s: missing audit %s: %v", mode, want, f.audit.actions())
		}
	}
}

func TestRouterMutedOrDeletedSubDropsBuffer(t *testing.T) {
	f := newFixture(t)
	muted := f.sub("group:qa", WildcardEvent, "chan.ok", DigestDaily, "")
	gone := f.sub("group:dev", WildcardEvent, "chan.ok", DigestDaily, "")
	insertRun(t, f.db, "p1", "r1", "live")
	insertEvent(t, f.db, "e1", "defect.created", "p1", "r1", `{"defect":"D1"}`)
	insertEvent(t, f.db, "e2", "defect.created", "p1", "r1", `{"defect":"D2"}`)

	e1 := Event{ID: "e1", Type: "defect.created", ProjectID: "p1", TestRunID: "r1"}
	e2 := Event{ID: "e2", Type: "defect.created", ProjectID: "p1", TestRunID: "r1"}
	_ = f.store.BufferDigest(context.Background(), muted.ID, DigestDaily, e1)
	_ = f.store.BufferDigest(context.Background(), gone.ID, DigestDaily, e2)

	muted.Muted = true
	if err := f.store.Update(context.Background(), muted); err != nil {
		t.Fatal(err)
	}
	if err := f.store.Delete(context.Background(), gone.ID); err != nil {
		t.Fatal(err)
	}
	// The daily flush only touches buckets older than the current day -
	// roll the fixture clock past midnight so the buffered rows are due.
	f.now = f.now.Add(24 * time.Hour)
	if err := f.router.FlushDaily(context.Background()); err != nil {
		t.Fatalf("flush: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("delivered for muted/deleted subs: %d", got)
	}
	daily, _ := f.store.DailyBatches(context.Background())
	if len(daily) != 0 {
		t.Fatalf("buffers not dropped: %+v", daily)
	}
	if !f.audit.has(AuditSkipped) {
		t.Fatalf("muted-at-flush not audited: %v", f.audit.actions())
	}
}

func TestRouterQuietWrapsMidnight(t *testing.T) {
	f := newFixture(t)
	r := f.router
	sub := &Subscription{QuietStart: 22 * 60, QuietEnd: 7 * 60} // 22:00-07:00
	cases := []struct {
		hhmm time.Time
		want bool
	}{
		{time.Date(2025, 6, 5, 23, 30, 0, 0, time.Local), true},
		{time.Date(2025, 6, 5, 3, 0, 0, 0, time.Local), true},
		{time.Date(2025, 6, 5, 12, 0, 0, 0, time.Local), false},
		{time.Date(2025, 6, 5, 21, 59, 0, 0, time.Local), false},
		{time.Date(2025, 6, 5, 7, 0, 0, 0, time.Local), false}, // end exclusive
	}
	for _, c := range cases {
		f.now = c.hhmm
		if got := r.inQuiet(sub); got != c.want {
			t.Errorf("inQuiet at %02d:%02d = %v, want %v", c.hhmm.Hour(), c.hhmm.Minute(), got, c.want)
		}
	}
	// Unset / empty windows never hold.
	f.now = cases[0].hhmm
	if r.inQuiet(&Subscription{QuietStart: -1, QuietEnd: -1}) {
		t.Error("unset quiet hours must not hold")
	}
	if r.inQuiet(&Subscription{QuietStart: 600, QuietEnd: 600}) {
		t.Error("start == end is an empty window")
	}
}

// TestRouterVisibilityGate (add-user-management slice 3): the delivery
// gate - an audience outside its boundary for the event's run gets a
// terminal skip + audit (notify.skipped, reason visibility), never a
// delivery and never a held cursor; a resolution failure fails CLOSED
// the same way; run-less events pass untouched; per-run digests never
// buffer invisible events.
func TestRouterVisibilityGate(t *testing.T) {
	f := newFixture(t)
	f.sub("user:dev1", "testrun.finished", "chan.ok", DigestImmediate, "")
	f.sub("user:dev1", "testrun.finished", "chan.digest", DigestPerRun, "")
	insertRun(t, f.db, "p1", "r-vis", "finished")
	insertRun(t, f.db, "p1", "r-inv", "finished")
	insertEvent(t, f.db, "e-vis", "testrun.finished", "p1", "r-vis", `{"verdict":"failed"}`)
	insertEvent(t, f.db, "e-inv", "testrun.finished", "p1", "r-inv", `{"verdict":"failed"}`)
	f.router.Visible = func(_ context.Context, _, _, testRun string) (bool, error) {
		return testRun != "r-inv", nil
	}
	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v (an invisible event must not hold the cursor)", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("immediate deliveries = %d, want 1 (visible only)", got)
	}
	if d := f.deliverer.last("chan.ok"); d.Event.ID != "e-vis" {
		t.Fatalf("delivered event = %s, want the visible one", d.Event.ID)
	}
	// The skip is audited with the visibility reason.
	if m, ok := f.audit.detail[AuditSkipped]; !ok || m["reason"] != "visibility" || m["testRun"] != "r-inv" {
		t.Fatalf("skip audit row: %v", m)
	}
	// The per-run digest never buffered the invisible event.
	var buffered int
	if err := f.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM notify_digest WHERE testrun_id = 'r-inv'`).Scan(&buffered); err != nil {
		t.Fatal(err)
	}
	if buffered != 0 {
		t.Fatalf("invisible event buffered into a digest: %d rows", buffered)
	}
	// Cursor advanced: a second pass with the gate opened delivers
	// nothing new (the invisible event was terminally skipped).
	f.router.Visible = func(context.Context, string, string, string) (bool, error) { return true, nil }
	if err := f.pass(); err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("re-delivery after terminal skip: %d", got)
	}
}

// TestRouterVisibilityFailClosed: a boundary that cannot be resolved
// skips (audited visibility-unavailable) instead of sending unfiltered -
// and still advances the cursor.
func TestRouterVisibilityFailClosed(t *testing.T) {
	f := newFixture(t)
	f.sub("user:dev1", "testrun.finished", "chan.ok", DigestImmediate, "")
	insertRun(t, f.db, "p1", "r1", "finished")
	insertEvent(t, f.db, "e1", "testrun.finished", "p1", "r1", `{"verdict":"failed"}`)
	f.router.Visible = func(context.Context, string, string, string) (bool, error) {
		return false, errors.New("auth store down")
	}
	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v (a failed resolution is a terminal skip, not a hold)", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("delivered under failed resolution: %d", got)
	}
	if m, ok := f.audit.detail[AuditSkipped]; !ok || !strings.HasPrefix(fmt.Sprint(m["reason"]), "visibility-unavailable") {
		t.Fatalf("fail-closed audit row: %v", m)
	}
}

// TestRouterCaseCommentEvents (add-case-collaboration slice 3.1): the
// case.comment.* trio is subscribable and routable - an exact-type
// subscription delivers immediately, the wildcard fans them in, the
// predicate filters on the payload (caseId), and per-run digests fold
// run-less rows like the defect set (buffered and flushed by the SAME
// pass - no run exists whose finish could release them). Run-less
// events pass through the SAME visibility gate at project scope (run-4 fix: no
// event class skips the boundary - here it just opens).
func TestRouterCaseCommentEvents(t *testing.T) {
	f := newFixture(t)
	f.sub("user:dev1", "case.comment.created", "chan.exact", DigestImmediate, "")
	f.sub("group:qa", WildcardEvent, "chan.any", DigestPerRun, "caseId == case-42")
	insertEvent(t, f.db, "e1", "case.comment.created", "p1", "",
		`{"caseId":"case-42","commentId":"c-1","author":"user:u1"}`)
	insertEvent(t, f.db, "e2", "case.comment.edited", "p1", "",
		`{"caseId":"case-42","commentId":"c-1"}`)
	insertEvent(t, f.db, "e3", "case.comment.deleted", "p1", "",
		`{"caseId":"case-99","commentId":"c-9"}`)
	gateHit := false
	f.router.Visible = func(_ context.Context, _, _, testRun string) (bool, error) {
		gateHit = true
		if testRun != "" {
			return false, errors.New("unexpected run-scoped gate call")
		}
		return true, nil
	}

	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v", err)
	}
	// Exact type: only the create delivers (edit/delete do not match).
	if got := f.deliverer.count("chan.exact"); got != 1 {
		t.Fatalf("exact-type deliveries = %d, want 1", got)
	}
	// Per-run + predicate (case-42 only): e1+e2 buffered, flushed by the
	// same pass (run-less), folded into ONE digest delivery, latest e2.
	if got := f.deliverer.count("chan.any"); got != 1 {
		t.Fatalf("run-less per-run deliveries = %d, want 1", got)
	}
	d := f.deliverer.last("chan.any")
	if d.Event.ID != "e2" || d.BatchCount != 2 || d.Reason != "per-run digest" {
		t.Fatalf("digest context: %+v", d)
	}
	if !gateHit {
		t.Fatal("run-less case event never hit the visibility gate (project scope)")
	}
	// Cursor advanced: a second pass is a no-op.
	if err := f.pass(); err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if got := f.deliverer.count("chan.exact") + f.deliverer.count("chan.any"); got != 2 {
		t.Fatalf("re-delivery after advance: %d", got)
	}
}

// TestRouterVisibilityRunlessGated (run-4 fix): run-less project events
// (the defect set) hit the SAME audience boundary as run-scoped ones -
// with testRun "" (the project-scope question). An invisible project is
// a terminal skip + audit; a visible one delivers. No event class skips
// the gate.
func TestRouterVisibilityRunlessGated(t *testing.T) {
	f := newFixture(t)
	f.sub("user:dev1", "defect.created", "chan.ok", DigestImmediate, "")
	f.sub("user:dev1", "defect.created", "chan.digest", DigestPerRun, "")
	insertEvent(t, f.db, "e1", "defect.created", "p1", "", `{"title":"x"}`)
	var seen string
	f.router.Visible = func(_ context.Context, _, project, testRun string) (bool, error) {
		seen = project + "/" + testRun
		return false, nil
	}
	if err := f.pass(); err != nil {
		t.Fatalf("pass: %v (an invisible run-less event must not hold the cursor)", err)
	}
	if seen != "p1/" {
		t.Fatalf("gate consulted with %q, want project + empty testRun", seen)
	}
	if got := f.deliverer.count("chan.ok"); got != 0 {
		t.Fatalf("invisible run-less delivery = %d, want 0", got)
	}
	if m, ok := f.audit.detail[AuditSkipped]; !ok || m["reason"] != "visibility" || m["project"] != "p1" {
		t.Fatalf("skip audit row: %v", m)
	}
	// The per-run digest never buffered the invisible run-less event.
	var buffered int
	if err := f.db.Read.QueryRowContext(context.Background(),
		`SELECT COUNT(*) FROM notify_digest WHERE subscription_id = (SELECT id FROM notify_subscription WHERE channel = 'chan.digest')`).Scan(&buffered); err != nil {
		t.Fatal(err)
	}
	if buffered != 0 {
		t.Fatalf("invisible run-less event buffered into a digest: %d rows", buffered)
	}
	// Visible run-less event (the gate opens): delivered.
	insertEvent(t, f.db, "e2", "defect.created", "p1", "", `{"title":"y"}`)
	f.router.Visible = func(context.Context, string, string, string) (bool, error) { return true, nil }
	if err := f.pass(); err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if got := f.deliverer.count("chan.ok"); got != 1 {
		t.Fatalf("visible run-less delivery = %d, want 1", got)
	}
	if d := f.deliverer.last("chan.ok"); d.Event.ID != "e2" {
		t.Fatalf("delivered event = %s, want e2", d.Event.ID)
	}
}
