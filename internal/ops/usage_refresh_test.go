package ops

// The throttled usage-recompute listener (openspec fix-usage-freshness).
// These tests PIN the owner's law verbatim — "Should not reset, just
// dont run multiple. But with reset it would never update if i have
// many test runs coming":
//
//   - a burst of N finishes fires EXACTLY ONE recompute after the
//     window (not 0, not N);
//   - finishes while armed never move the armed slot (no reset — the
//     anti-starvation core: sustained traffic still fires on time);
//   - sustained finishes fire at EVERY window boundary, exactly one
//     window apart (the grid never drifts);
//   - a finish around a fire arms exactly ONE follow-up at the next
//     boundary;
//   - a failed recompute retries on the next grid slot, never stacks;
//   - window 0 disables the listener; the env knob resolves like every
//     other TESTORAMA_* duration;
//   - end-to-end: the fire runs the real RecomputeUsageRollup and the
//     rollup's as-of stamp reflects the fresh state.
//
// The state machine is driven by ticks with an injected clock — never
// real sleeps; a 60s window collapses to deterministic instants.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
)

// simClock is the injectable clock.
type simClock struct{ t time.Time }

func (c *simClock) now() time.Time          { return c.t }
func (c *simClock) advance(d time.Duration) { c.t = c.t.Add(d) }

// fakeRecompute counts fires. The verb runs inline in Tick, so recorded
// fire times are exactly the due ticks' clocks — precise grid pins.
type fakeRecompute struct {
	calls int
	fires []time.Time
	errOn int // 1-based call index that fails (0 = none)
}

func (f *fakeRecompute) run(_ context.Context, now time.Time) (int64, error) {
	f.calls++
	if f.calls == f.errOn {
		return 0, errors.New("boom")
	}
	f.fires = append(f.fires, now)
	return now.UnixMilli(), nil
}

// outboxSeq mints strictly increasing fixed-width ids, so every insert
// is lexicographically time-ordered (the outbox PK doctrine every
// tailer relies on) regardless of which test inserts it.
var outboxSeq int64

// insertOutboxEvent writes one outbox row. The SQL is a constant
// literal with native placeholders and all values bound — the test DB
// is always SQLite, so no dialect rebind is needed.
func insertOutboxEvent(t *testing.T, d *db.DB, typ string) {
	t.Helper()
	const ins = `INSERT INTO event_outbox (id, event_type, payload, created_at) VALUES (?, ?, '{}', ?)`
	// pi-lens-ignore: field_identifier
	res, err := d.Write.ExecContext(t.Context(), ins,
		fmt.Sprintf("evt_%08d", atomic.AddInt64(&outboxSeq, 1)), typ, time.Now().UnixMilli())
	if err != nil {
		t.Fatalf("outbox insert: %v", err)
	}
	if naff, aerr := res.RowsAffected(); aerr != nil || naff != 1 {
		t.Fatalf("outbox insert affected %d rows (err %v), want 1", naff, aerr)
	}
}

// tickQuiet ticks and asserts no recompute fired this pass.
func tickQuiet(t *testing.T, ref *UsageRefresher) map[string]any {
	t.Helper()
	s := tickOK(t, ref)
	if fired, _ := s["recomputed"].(bool); fired {
		t.Fatalf("unexpected recompute this tick: %v", s)
	}
	return s
}

func tickOK(t *testing.T, ref *UsageRefresher) map[string]any {
	t.Helper()
	s, err := ref.Tick(t.Context())
	if err != nil {
		t.Fatalf("tick: %v", err)
	}
	return s
}

// tickUntilBefore advances the clock in poll steps and quiet-ticks
// through every step that lands STRICTLY BEFORE the due slot — the due
// tick itself is the caller's (it fires).
func tickUntilBefore(t *testing.T, ref *UsageRefresher, clock *simClock, due time.Time) {
	t.Helper()
	for clock.t.Add(15 * time.Second).Before(due) {
		clock.advance(15 * time.Second)
		tickQuiet(t, ref)
	}
	clock.advance(15 * time.Second) // land on the due tick
}

// newTestRefresher builds a listener with the fake verb over a fresh DB,
// seeds the cursor (first tick), and leaves one unrelated outbox row in
// place so later finish inserts carry strictly greater ids.
func newTestRefresher(t *testing.T, window time.Duration, rc *fakeRecompute) (*UsageRefresher, *simClock) {
	t.Helper()
	d, _ := openOpsDB(t)
	clock := &simClock{t: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	ref := NewUsageRefresher(d, window, UsageRefreshOptions{Now: clock.now, Recompute: rc.run})
	insertOutboxEvent(t, d, events.JobFinished)
	tickQuiet(t, ref) // seeds the cursor at the outbox max
	return ref, clock
}

// TestUsageRefreshBurstFiresExactlyOnce: the headline regression — a
// burst of N finishes fires exactly ONE recompute, one window after the
// burst is observed, and further finishes while armed never delay it
// (the owner's no-reset law: the armed slot is fixed the moment it is
// scheduled).
func TestUsageRefreshBurstFiresExactlyOnce(t *testing.T) {
	rc := &fakeRecompute{}
	ref, clock := newTestRefresher(t, 60*time.Second, rc)
	d := ref.d
	t0 := clock.t

	// 7 finishes in one burst, then more mid-window (finishes observed
	// at +30 and +60 must NOT push the fire past t0+75).
	for i := 0; i < 7; i++ {
		insertOutboxEvent(t, d, events.TestRunFinished)
	}
	clock.advance(15 * time.Second)
	s := tickQuiet(t, ref) // observes the burst, arms at (t0+15)+60
	if n, _ := s["finishes"].(int64); n != 7 {
		t.Fatalf("finishes observed = %v, want 7", s["finishes"])
	}
	insertOutboxEvent(t, d, events.TestRunFinished)
	insertOutboxEvent(t, d, events.TestRunFinished)

	tickUntilBefore(t, ref, clock, t0.Add(75*time.Second))
	if rc.calls != 0 {
		t.Fatalf("recompute fired before the window closed: %d calls", rc.calls)
	}
	s = tickOK(t, ref) // t0+75: the armed slot
	if fired, _ := s["recomputed"].(bool); !fired || rc.calls != 1 {
		t.Fatalf("due tick: fired=%v calls=%d, want exactly one recompute", s["recomputed"], rc.calls)
	}
	if got := rc.fires[0]; !got.Equal(t0.Add(75 * time.Second)) {
		t.Fatalf("fire at %v, want the armed slot %v (never reset by mid-window finishes)", got, t0.Add(75*time.Second))
	}

	// Law 4: fresh finishes observed at the same instant as the fire
	// cannot trigger a second recompute within the window — they arm
	// exactly ONE follow-up, at the fire's next boundary (t0+135).
	insertOutboxEvent(t, d, events.TestRunFinished)
	tickQuiet(t, ref) // still t0+75: quiet, arms t0+135
	tickUntilBefore(t, ref, clock, t0.Add(135*time.Second))
	tickOK(t, ref) // t0+135: the one follow-up
	if rc.calls != 2 || !rc.fires[1].Equal(t0.Add(135*time.Second)) {
		t.Fatalf("follow-up = %d fires %v, want exactly one at %v", rc.calls, rc.fires, t0.Add(135*time.Second))
	}

	// Quiet period afterwards: no more fires, ever — the total for a
	// 10-finish burst plus one post-fire finish is 2 recomputes, never N.
	for i := 0; i < 20; i++ {
		clock.advance(15 * time.Second)
		tickQuiet(t, ref)
	}
	if rc.calls != 2 {
		t.Fatalf("10-finish burst + 1 post-fire finish → %d recomputes, want 2 (not 0, not N)", rc.calls)
	}
}

// TestUsageRefreshSustainedFiresEveryWindow: the owner's starvation
// fear, inverted into law — finishes arriving EVERY poll still fire at
// EVERY window boundary, exactly one window apart (the grid anchor,
// never drifting), and the count is the number of windows (never 0,
// never the finish count).
func TestUsageRefreshSustainedFiresEveryWindow(t *testing.T) {
	rc := &fakeRecompute{}
	ref, clock := newTestRefresher(t, 60*time.Second, rc)
	d := ref.d
	t0 := clock.t

	// Sustained traffic: two fresh finishes before every 15s tick.
	fireTicks := 0
	for step := 1; step <= 15; step++ {
		insertOutboxEvent(t, d, events.TestRunFinished)
		insertOutboxEvent(t, d, events.TestRunFinished)
		clock.advance(15 * time.Second)
		s := tickOK(t, ref)
		if fired, _ := s["recomputed"].(bool); fired {
			fireTicks++
		}
	}
	// t0+15 armed the first window; boundaries at +75, +135, +195.
	if rc.calls != 3 {
		t.Fatalf("sustained finishes over 15 ticks → %d recomputes, want 3 (one per window — never 0, never starved)", rc.calls)
	}
	if fireTicks != rc.calls {
		t.Fatalf("fire ticks %d != recompute calls %d (one fire per tick, never stacked)", fireTicks, rc.calls)
	}
	want := t0.Add(75 * time.Second)
	for i, got := range rc.fires {
		if !got.Equal(want) {
			t.Fatalf("fire %d at %v, want grid slot %v (every window boundary, exactly one window apart)", i, got, want)
		}
		want = want.Add(60 * time.Second)
	}
}

// TestUsageRefreshFollowUpAtNextBoundary: a finish landing right after
// a fire (the "during a running recompute" case, observed by the next
// poll) arms exactly ONE follow-up at the PREVIOUS fire + window — the
// grid boundary, not a fresh drifting window.
func TestUsageRefreshFollowUpAtNextBoundary(t *testing.T) {
	rc := &fakeRecompute{}
	ref, clock := newTestRefresher(t, 60*time.Second, rc)
	d := ref.d
	t0 := clock.t

	insertOutboxEvent(t, d, events.TestRunFinished)
	clock.advance(15 * time.Second)
	tickQuiet(t, ref)                               // arms at t0+75
	clock.advance(60 * time.Second)                 // t0+75
	tickOK(t, ref)                                  // fire #1
	insertOutboxEvent(t, d, events.TestRunFinished) // landed "during" the recompute
	clock.advance(15 * time.Second)                 // t0+90: observed, quiet period
	tickQuiet(t, ref)                               // arms follow-up on the grid: t0+75+60 = t0+135
	tickUntilBefore(t, ref, clock, t0.Add(135*time.Second))
	insertOutboxEvent(t, d, events.TestRunFinished) // sustained pressure: still no drift
	s := tickOK(t, ref)                             // t0+135: the follow-up fires
	if fired, _ := s["recomputed"].(bool); !fired || rc.calls != 2 {
		t.Fatalf("follow-up: fired=%v calls=%d, want exactly the one follow-up (2 total)", s["recomputed"], rc.calls)
	}
	if got := rc.fires[1]; !got.Equal(t0.Add(135 * time.Second)) {
		t.Fatalf("follow-up fired at %v, want the boundary %v (previous fire + window)", got, t0.Add(135*time.Second))
	}
	// Exactly one follow-up: quiet afterwards stays at 2.
	for i := 0; i < 10; i++ {
		clock.advance(15 * time.Second)
		tickQuiet(t, ref)
	}
	if rc.calls != 2 {
		t.Fatalf("after the follow-up: %d recomputes, want exactly 2", rc.calls)
	}
}

// TestUsageRefreshFailedFireRetriesNextWindow: a failed recompute
// retries on the NEXT grid slot (bounded cadence, honest audit row via
// the error return) — never silent, never a hot loop.
func TestUsageRefreshFailedFireRetriesNextWindow(t *testing.T) {
	rc := &fakeRecompute{errOn: 1}
	ref, clock := newTestRefresher(t, 60*time.Second, rc)
	d := ref.d
	t0 := clock.t

	insertOutboxEvent(t, d, events.TestRunFinished)
	clock.advance(15 * time.Second)
	tickQuiet(t, ref)               // arms at t0+75
	clock.advance(60 * time.Second) // t0+75
	if _, err := ref.Tick(t.Context()); err == nil {
		t.Fatal("failed recompute must surface the error (audited failure)")
	}
	if rc.calls != 1 {
		t.Fatalf("calls = %d after failure, want 1 attempt", rc.calls)
	}
	// Retry armed one window past the FAILED slot: t0+135.
	tickUntilBefore(t, ref, clock, t0.Add(135*time.Second))
	s := tickOK(t, ref) // t0+135: retry fires and lands
	if fired, _ := s["recomputed"].(bool); !fired || rc.calls != 2 {
		t.Fatalf("retry: fired=%v calls=%d, want the retry landed", s["recomputed"], rc.calls)
	}
	if got := rc.fires[len(rc.fires)-1]; !got.Equal(t0.Add(135 * time.Second)) {
		t.Fatalf("retry fired at %v, want the next grid slot %v", got, t0.Add(135*time.Second))
	}
}

// TestUsageRefreshDisabledWindowIsANoOp: a window of 0 (the knob's
// disabled value) never fires — the belt-and-braces guard behind the
// registration-layer skip.
func TestUsageRefreshDisabledWindowIsANoOp(t *testing.T) {
	rc := &fakeRecompute{}
	ref, clock := newTestRefresher(t, 0, rc)
	d := ref.d
	for i := 0; i < 5; i++ {
		insertOutboxEvent(t, d, events.TestRunFinished)
	}
	clock.advance(time.Minute)
	s := tickQuiet(t, ref)
	if n, _ := s["finishes"].(int64); n != 0 {
		t.Fatalf("disabled listener polled %v finishes, want a quiet no-op", s["finishes"])
	}
	clock.advance(10 * time.Minute)
	tickQuiet(t, ref)
	if rc.calls != 0 {
		t.Fatalf("disabled listener fired %d recomputes, want 0 (hourly job stays the floor)", rc.calls)
	}
}

// TestRegisterUsageRefresh: the listener rides the default registry —
// registered at the poll cadence by default, absent when the knob says
// 0, loud on malformed env (boot-time validation), and QuietWhen keeps
// quiet passes audit-free while real recomputes always audit.
func TestRegisterUsageRefresh(t *testing.T) {
	const knob = "TESTORAMA_USAGE_REFRESH_DEBOUNCE"
	quietLog := slog.New(slog.NewTextHandler(io.Discard, nil))
	d, _ := openOpsDB(t)

	t.Setenv(knob, "")
	r := NewRegistry(d, RegistryOptions{Log: quietLog})
	if err := (DefaultDeps{DB: d}).RegisterDefaults(r); err != nil {
		t.Fatal(err)
	}
	job, ok := findJob(t, r, JobUsageRefresh)
	if !ok {
		t.Fatal("usage-refresh not registered by default")
	}
	if job.Interval != UsageRefreshPollInterval {
		t.Fatalf("interval = %v, want the poll cadence %v", job.Interval, UsageRefreshPollInterval)
	}
	if job.QuietWhen == nil || job.QuietWhen(map[string]any{"recomputed": false}) != true {
		t.Fatal("a quiet pass (no recompute) must be audit-free (QuietWhen)")
	}
	if job.QuietWhen == nil || job.QuietWhen(map[string]any{"recomputed": true}) != false {
		t.Fatal("a recompute pass must always audit")
	}

	t.Setenv(knob, "0")
	r2 := NewRegistry(d, RegistryOptions{Log: quietLog})
	if err := (DefaultDeps{DB: d}).RegisterDefaults(r2); err != nil {
		t.Fatal(err)
	}
	if _, ok := findJob(t, r2, JobUsageRefresh); ok {
		t.Fatal("TESTORAMA_USAGE_REFRESH_DEBOUNCE=0 must skip registration entirely")
	}

	t.Setenv(knob, "bogus")
	r3 := NewRegistry(d, RegistryOptions{Log: quietLog})
	if err := (DefaultDeps{DB: d}).RegisterDefaults(r3); err == nil {
		t.Fatal("malformed window env must fail RegisterDefaults (boot-time validation)")
	}
}

func findJob(t *testing.T, r *Registry, name string) (Job, bool) {
	t.Helper()
	for _, j := range r.Jobs() {
		if j.Name == name {
			return j, true
		}
	}
	return Job{}, false
}

// TestUsageRefreshEndToEndFreshAsOf: the full path against the REAL
// verb — a finish event lands, the window closes, and the storage
// view's precompute is fresh: usage_snapshots carries the fire's stamp
// and LatestUsageRollup answers it as the as-of (the view's "as of"
// copy stays honest after uploads, the change's whole point).
func TestUsageRefreshEndToEndFreshAsOf(t *testing.T) {
	d, _ := openOpsDB(t)
	clock := &simClock{t: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)}
	ref := NewUsageRefresher(d, 60*time.Second, UsageRefreshOptions{Now: clock.now}) // real RecomputeUsageRollup
	t0 := clock.t

	insertOutboxEvent(t, d, events.JobFinished)
	tickQuiet(t, ref) // seed

	ctx := t.Context()
	if ru, err := LatestUsageRollup(ctx, d); err != nil || ru != nil {
		t.Fatalf("pre-fire rollup = %v, %v; want nil, nil (nothing written yet)", ru, err)
	}

	insertOutboxEvent(t, d, events.TestRunFinished)
	clock.advance(15 * time.Second)
	tickQuiet(t, ref) // arms at t0+75
	tickUntilBefore(t, ref, clock, t0.Add(75*time.Second))
	s := tickOK(t, ref) // t0+75: fire
	if fired, _ := s["recomputed"].(bool); !fired {
		t.Fatal("due tick did not recompute")
	}
	fire := t0.Add(75 * time.Second)
	if asOf, _ := s["as_of"].(int64); asOf != fire.UnixMilli() {
		t.Fatalf("summary as_of = %v, want the fire stamp %v", s["as_of"], fire.UnixMilli())
	}
	ru, err := LatestUsageRollup(ctx, d)
	if err != nil || ru == nil {
		t.Fatalf("post-fire rollup = %v, %v; want a fresh rollup", ru, err)
	}
	if ru.AsOf != fire.UnixMilli() {
		t.Fatalf("as-of = %d, want the fire stamp %d (fresh state after the finish)", ru.AsOf, fire.UnixMilli())
	}

	// A later upload burst refreshes the stamp again, on the grid: the
	// follow-up lands at the previous fire's next boundary (t0+135).
	insertOutboxEvent(t, d, events.TestRunFinished)
	clock.advance(15 * time.Second) // t0+90: observed
	tickQuiet(t, ref)               // arms on the grid at t0+135
	tickUntilBefore(t, ref, clock, t0.Add(135*time.Second))
	tickOK(t, ref) // t0+135: fire #2
	ru2, err := LatestUsageRollup(ctx, d)
	if err != nil || ru2 == nil {
		t.Fatalf("second rollup = %v, %v", ru2, err)
	}
	if ru2.AsOf != t0.Add(135*time.Second).UnixMilli() {
		t.Fatalf("second as-of = %d, want %d (the view tracks every closed window)", ru2.AsOf, t0.Add(135*time.Second).UnixMilli())
	}
}
