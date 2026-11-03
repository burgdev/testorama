package schedule

// tick_test.go — the scheduler pass against a real SQLite store and a
// stub enqueue hook: the fire path (on-time slot → pending job + audit),
// the settle path (ok resets the streak, error bumps it, the alert
// threshold emits the schedule.failed outbox event), the catch-up
// policies (skip advances without firing; run-once fires exactly once),
// and the disable rule (no fire, pending still settles).

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
)

// tickEnv wires a store + scheduler with a recording stub enqueue.
type tickEnv struct {
	store  *Store
	sched  *Scheduler
	mu     sync.Mutex
	fired  []*Schedule
	fail   bool // enqueue refuses (fire-time failure lane)
	seq    int  // per-fire job id sequence (each fire gets its OWN jobs row)
	audit  []string
	events []string
}

func newTickEnv(t *testing.T, opts SchedulerOptions) *tickEnv {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()
	d, err := db.Open(ctx, "sqlite://"+filepath.Join(dir, "sched.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	// The schedules table FKs projects — seed the parent row (the server
	// tests' seedProj pattern, minus the server).
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', ?)`, time.Now().UnixMilli()); err != nil {
		t.Fatal(err)
	}
	e := &tickEnv{store: NewStore(d)}
	opts.Audit = func(_ context.Context, _, action, _ string, _, _ any) {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.audit = append(e.audit, action)
	}
	opts.Event = func(_ context.Context, typ, _ string, _ map[string]any) {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.events = append(e.events, typ)
	}
	opts.Log = nil
	e.sched = NewScheduler(e.store, func(_ context.Context, s *Schedule) (string, error) {
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.fail {
			return "", errRefused
		}
		cp := *s
		e.fired = append(e.fired, &cp)
		e.seq++
		return fmt.Sprintf("job-%s-%d", s.ID[len(s.ID)-4:], e.seq), nil
	}, opts)
	return e
}

var errRefused = &stubError{"ssrf-refused"}

type stubError struct{ msg string }

func (e *stubError) Error() string { return e.msg }

// seed inserts a schedule with the given due state.
func (e *tickEnv) seed(t *testing.T, sc Schedule, slot time.Time) *Schedule {
	t.Helper()
	sc.ProjectID = "p1"
	if sc.Name == "" {
		sc.Name = "nightly"
	}
	if sc.Every == 0 && sc.Cron == "" {
		sc.Every = time.Hour
	}
	sc.Action = Action{Type: ActionImport, URL: "https://ci.example.test/42/"}
	sc.Enabled = true
	sc.NextRunAt = slot.UnixMilli()
	if err := e.store.Create(context.Background(), &sc); err != nil {
		t.Fatal(err)
	}
	return &sc
}

// jobsRow fakes the durable import outcome (the settle read's source).
func (e *tickEnv) jobsRow(t *testing.T, job string, outcome string, leaseUntil int64) {
	t.Helper()
	_, err := e.store.d.Write.ExecContext(context.Background(), e.store.d.Rebind(
		`INSERT INTO jobs (name, owner, lease_until, heartbeat_at, runs, last_outcome)
		 VALUES (?, 'test', ?, 0, 1, ?) ON CONFLICT(name) DO UPDATE SET last_outcome=?, lease_until=?`),
		job, leaseUntil, outcome, outcome, leaseUntil)
	if err != nil {
		t.Fatal(err)
	}
}

// TestTickFiresDueSlot: an on-time slot enqueues the action as the
// existing job shape (stub), parks the pending job, advances the slot
// by the period from the SLOT (stable cadence), audits the fire.
func TestTickFiresDueSlot(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }})
	slot := now.Add(-time.Minute)
	sc := e.seed(t, Schedule{Every: time.Hour}, slot)

	sum, err := e.sched.Tick(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum["fired"].(int) != 1 {
		t.Fatalf("summary: %v", sum)
	}
	if len(e.fired) != 1 || e.fired[0].ID != sc.ID {
		t.Fatalf("fired: %v", e.fired)
	}
	got, err := e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.PendingJob == "" || got.LastRunAt != now.UnixMilli() {
		t.Fatalf("pending/lastRun not recorded: %+v", got)
	}
	// Slot advanced a full period from the SLOT (stable), not from now.
	if want := slot.Add(time.Hour).UnixMilli(); got.NextRunAt != want {
		t.Fatalf("nextRun = %d, want %d (slot+period)", got.NextRunAt, want)
	}
	if !contains(e.audit, "schedule.fire") {
		t.Fatalf("no fire audit: %v", e.audit)
	}

	// Second tick before the next slot: no double fire.
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.fired) != 1 {
		t.Fatalf("double fire: %d", len(e.fired))
	}
}

// TestTickSettleOkResetsStreak + the failure lane: ok resets, error
// bumps, at the threshold the schedule.failed event fires, and a later
// ok clears the streak.
func TestTickSettleAndAlert(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }, AlertAfter: 2})
	sc := e.seed(t, Schedule{Every: time.Hour}, now.Add(-time.Minute))

	// Prime: one fire with an already-observed failure (streak 1).
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	e.jobsRow(t, "remote-import:"+got.PendingJob, "error", 0)
	now = now.Add(time.Minute)
	e.sched.now = func() time.Time { return now }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.ConsecutiveFailures != 1 || got.LastOutcome != "error" {
		t.Fatalf("after error settle: %+v", got)
	}
	if len(e.events) != 0 {
		t.Fatalf("alert before threshold: %v", e.events)
	}

	// Fire again (clock advanced past the next slot), fail again →
	// streak 2 = threshold → one event.
	now = now.Add(time.Hour)
	e.sched.now = func() time.Time { return now }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	e.jobsRow(t, "remote-import:"+got.PendingJob, "error", 0)
	now = now.Add(time.Hour)
	e.sched.now = func() time.Time { return now }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.ConsecutiveFailures != 2 {
		t.Fatalf("streak = %d", got.ConsecutiveFailures)
	}
	if len(e.events) != 1 || e.events[0] != EventFailed {
		t.Fatalf("alert event: %v", e.events)
	}

	// Recovery: fire, settle ok → streak resets, no new event.
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	e.jobsRow(t, "remote-import:"+got.PendingJob, "ok", 0)
	now = now.Add(time.Hour)
	e.sched.now = func() time.Time { return now }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.ConsecutiveFailures != 0 || got.LastOutcome != "ok" {
		t.Fatalf("after ok settle: %+v", got)
	}
	if len(e.events) != 1 {
		t.Fatalf("events after recovery: %v", e.events)
	}
	if !contains(e.audit, "schedule.settle") {
		t.Fatalf("no settle audit: %v", e.audit)
	}
}

// TestTickSettleInterrupted: an expired lease with no outcome counts as
// a failed fire (the interrupted run).
func TestTickSettleInterrupted(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }, AlertAfter: 0})
	sc := e.seed(t, Schedule{Every: time.Hour}, now.Add(-2*time.Minute))
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	// Lease long expired, no outcome, past the grace window.
	e.jobsRow(t, "remote-import:"+got.PendingJob, "", now.Add(-time.Hour).UnixMilli())
	_ = got
	e.sched.now = func() time.Time { return now.Add(2 * time.Hour) }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.ConsecutiveFailures != 1 || got.LastOutcome != "error" {
		t.Fatalf("interrupted settle: %+v", got)
	}
}

// TestTickSettleRunningWaits: a live lease (running import) neither
// settles nor double-fires.
func TestTickSettleRunningWaits(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }})
	sc := e.seed(t, Schedule{Every: time.Hour}, now.Add(-time.Minute))
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	// Live lease: extends past BOTH later ticks' clocks (the running
	// import — not interrupted).
	e.jobsRow(t, "remote-import:"+got.PendingJob, "", now.Add(3*time.Hour).UnixMilli())
	// Next slot comes due while the import still runs.
	e.sched.now = func() time.Time { return now.Add(2 * time.Hour) }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.fired) != 1 {
		t.Fatalf("fired behind a running import: %d", len(e.fired))
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.PendingJob == "" || got.ConsecutiveFailures != 0 {
		t.Fatalf("running settle mutated state: %+v", got)
	}
}

// TestTickCatchupSkip (default) vs TestTickCatchupRunOnce: a slot more
// than a whole period stale was missed while down.
func TestTickCatchupSkip(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }, Policy: CatchupSkip})
	slot := now.Add(-3 * time.Hour) // every 1h → three slots missed
	sc := e.seed(t, Schedule{Every: time.Hour}, slot)

	sum, err := e.sched.Tick(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum["fired"].(int) != 0 || sum["skipped"].(int) != 1 {
		t.Fatalf("skip policy summary: %v", sum)
	}
	if len(e.fired) != 0 {
		t.Fatal("skip policy fired")
	}
	if !contains(e.audit, "schedule.skipped") {
		t.Fatalf("no skip audit: %v", e.audit)
	}
	// The slot advanced to a future time (now + 1h).
	got, _ := e.store.Get(context.Background(), "p1", sc.ID)
	if got.NextRunAt <= now.UnixMilli() {
		t.Fatalf("skip did not advance: %d", got.NextRunAt)
	}
}

func TestTickCatchupRunOnce(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }, Policy: CatchupRunOnce})
	slot := now.Add(-3 * time.Hour)
	sc := e.seed(t, Schedule{Every: time.Hour}, slot)

	sum, err := e.sched.Tick(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sum["fired"].(int) != 1 {
		t.Fatalf("run-once summary: %v", sum)
	}
	if len(e.fired) != 1 {
		t.Fatalf("run-once fired %d times", len(e.fired))
	}
	got, _ := e.store.Get(context.Background(), "p1", sc.ID)
	if got.NextRunAt <= now.UnixMilli() {
		t.Fatalf("run-once did not advance past now: %d", got.NextRunAt)
	}
}

// TestTickDisabledNotFired: a disabled schedule never fires, but its
// pending fire still settles (the Due read includes pending rows).
func TestTickDisabledNotFired(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }})
	sc := e.seed(t, Schedule{Every: time.Hour}, now.Add(-time.Minute))
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	pending := got.PendingJob
	if pending == "" {
		t.Fatal("no pending fire to settle")
	}
	if err := e.store.SetEnabled(context.Background(), sc.ProjectID, sc.ID, false, got.NextRunAt); err != nil {
		t.Fatal(err)
	}
	// The in-flight import finishes ok while disabled.
	e.jobsRow(t, "remote-import:"+pending, "ok", 0)
	now = now.Add(time.Hour)
	e.sched.now = func() time.Time { return now }
	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(e.fired) != 1 {
		t.Fatalf("disabled schedule fired: %d", len(e.fired))
	}
	got, _ = e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.PendingJob != "" || got.LastOutcome != "ok" {
		t.Fatalf("disabled settle: %+v", got)
	}
}

// TestTickEnqueueFailure: a refused enqueue counts as a failed fire
// immediately (no pending job) and alerts at the threshold.
func TestTickEnqueueFailure(t *testing.T) {
	now := time.Now()
	e := newTickEnv(t, SchedulerOptions{Now: func() time.Time { return now }, AlertAfter: 1})
	sc := e.seed(t, Schedule{Every: time.Hour}, now.Add(-time.Minute))
	e.mu.Lock()
	e.fail = true
	e.mu.Unlock()

	if _, err := e.sched.Tick(context.Background()); err != nil {
		t.Fatal(err)
	}
	got, _ := e.store.Get(context.Background(), sc.ProjectID, sc.ID)
	if got.ConsecutiveFailures != 1 || got.LastOutcome != "error" || got.PendingJob != "" {
		t.Fatalf("enqueue failure state: %+v", got)
	}
	if len(e.events) != 1 || e.events[0] != EventFailed {
		t.Fatalf("no alert on enqueue failure: %v", e.events)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
