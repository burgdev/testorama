// lease_test.go — the finisher's lease law (openspec add-upload-lease):
// a refreshed lease counts as testrun activity (the timeout finisher
// holds off past every batch-derived window), and the heartbeat
// endpoint refreshes an OPEN lease while never opening one itself.
package live

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/model"
)

// seedLiveRun boots the project + one live run through the create lane
// (no batches — creation is the run's only activity besides the lease).
func seedLiveRun(t *testing.T, core *volumeCore, ref string) string {
	t.Helper()
	ctx := context.Background()
	var one int
	if err := core.d.Read.QueryRowContext(ctx,
		`SELECT 1 FROM projects WHERE id = 'acme'`).Scan(&one); err != nil {
		if _, err := core.d.Write.ExecContext(ctx,
			`INSERT INTO projects (id, name, created_at) VALUES ('acme', 'acme', ?)`,
			time.Now().UnixMilli()); err != nil {
			t.Fatal(err)
		}
	}
	v, created, aerr := core.svc.CreateTestRun(ctx, model.DefaultOrgID, "acme", ref, "", nil, "", "")
	if aerr != nil || !created {
		t.Fatalf("create %s: %v %v", ref, aerr, created)
	}
	return v.ID
}

// TestLeaseRefreshDelaysTimeoutFinish: a run whose ONLY activity is a
// refreshed lease stays live through the finisher's own sweep, round
// after round, then lapses honestly once the stamp is old: reason
// timeout, exactly one finish event, never a zombie.
//
// THE DRIVE IS THE FINISHER'S OWN SWEEP (openspec fix-load-class-reds,
// design 4; laws L1 and L2): the test runs finishTimedOut, the function
// the background loop runs, in its own goroutine (finisher_test.go and
// volume_test.go call it the same way), and no timer races the window.
// BEFORE (the lane gate's race battery, 2026-11-29,
// $TMPDIR/ats-gates-check.log at 1974fc75): the test refreshed the stamp
// on a 120 ms sleep loop beside a 400 ms window; under the battery's load
// a wake-up landed late, the sweep's cutoff passed the last stamp and the
// finisher finished the run mid-refresh (`auto-finished stale live
// testRun ... timeout=400ms` at 07:04:19, `lease_test.go:60 ...
// lifecycle = finished`, 46.80 s). A wider window with the timer kept
// would need a margin over a wake-up latency no lane can measure on
// demand, and a quiet precondition would skip the test under the very
// load the gate runs at: the fact is driven, not timed. ONE NARROWING:
// the lapse is finished by the sweep the test runs, where before it was
// the background loop's; the loop's own wiring stays covered where it
// runs for real (finisher_test.go's TestTimeoutFinisherPreservesExecutor
// AndProps and volume_test.go's battery, both polling the running loop).
//
// THE PREMISE is stronger than the timer's: the run's creation is
// backdated two windows, so the lease is its ONLY activity (the
// predicate's other legs, creation, batches and heartbeat, all read
// old) and the lease alone carries it through every round. At the
// timer's shape a fresh created_at kept the run live for its first
// window whatever the lease did, and the lease-leg mutant (the
// COALESCE(lease_refreshed_at, 0) leg dropped from both dialect strings
// of finisher.go's predicate) had nothing to redden; here its first
// round reads `lifecycle = finished`.
//
// THE WINDOW is the sibling test's 10 s (TestHeartbeatRefreshesOpenLease,
// no finisher race), law L3: it is not the oracle (the predicate is),
// and it must be wide enough that no descheduling under the battery's
// load can read a stamp written just before the sweep as stale against
// a cutoff a whole window back. The gap it covers is a write followed
// by a read on one SQLite file (under a millisecond quiet, a few ms
// under the detector): 10 s is thousands of times that gap, where the
// 400 ms window was the one the battery's load crossed. The background
// finisher the harness starts keeps running: it reads the same stamps,
// and the claim's own predicate makes the finish once, whoever runs it.
func TestLeaseRefreshDelaysTimeoutFinish(t *testing.T) {
	const window = 10 * time.Second
	core := newVolumeCore(t, window)
	id := seedLiveRun(t, core, "lease-quiet#1")
	ctx := context.Background()

	setLease := func(at time.Time) {
		t.Helper()
		if _, err := core.d.Write.ExecContext(ctx,
			core.d.Rebind(`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`), at.UnixMilli(), id); err != nil {
			t.Fatal(err)
		}
	}
	finishEvents := func() string {
		t.Helper()
		return queryFirst(t, core.d, `SELECT COUNT(*) FROM event_outbox WHERE testrun_id = ? AND event_type = 'testrun.finished'`, id)
	}

	// The lease is set FIRST, then the creation backdated two windows: from
	// that write the lease is the run's only fresh leg (creation, batches
	// and heartbeat all read old), and no instant before the lapse has the
	// run stale on every leg: the harness's background finisher (50 ms
	// sweeps) would finish it there (the code review's item).
	setLease(time.Now())
	if _, err := core.d.Write.ExecContext(ctx,
		core.d.Rebind(`UPDATE testruns SET created_at = ? WHERE id = ?`),
		time.Now().Add(-2*window).UnixMilli(), id); err != nil {
		t.Fatal(err)
	}

	// Three rounds: a fresh lease, the finisher's own sweep, and the run
	// live with no finish event for it. No clock is part of the reading.
	for round := 1; round <= 3; round++ {
		setLease(time.Now())
		if err := core.mgr.finishTimedOut(ctx); err != nil {
			t.Fatalf("round %d: finisher pass: %v", round, err)
		}
		if lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id); lc != "live" {
			t.Fatalf("round %d: refreshed lease must delay the timeout finish, lifecycle = %s", round, lc)
		}
		if n := finishEvents(); n != "0" {
			t.Fatalf("round %d: a refreshed lease must fire no testrun.finished event, got %s", round, n)
		}
	}

	// The uploader dies: the stamp goes old, backdated past the window (the
	// column the refresh wrote), and the existing timeout law takes over
	// on the next sweep.
	setLease(time.Now().Add(-2 * window))
	if err := core.mgr.finishTimedOut(ctx); err != nil {
		t.Fatalf("finisher pass after the lapse: %v", err)
	}
	if lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id); lc != "finished" {
		t.Fatalf("lapsed lease must finish, lifecycle = %s", lc)
	}
	if reason := queryFirst(t, core.d, `SELECT finish_reason FROM testruns WHERE id = ?`, id); reason != "timeout" {
		t.Fatalf("finish_reason = %q, want timeout", reason)
	}
	if n := finishEvents(); n != "1" {
		t.Fatalf("the lapse must fire exactly one testrun.finished event, got %s", n)
	}
}

// TestHeartbeatRefreshesOpenLease: the heartbeat endpoint stamps an
// OPEN lease with the same now (an uploader heartbeating through a long
// quiet phase keeps its lease warm), and NEVER opens one — a lease-less
// run's heartbeat leaves the column NULL.
func TestHeartbeatRefreshesOpenLease(t *testing.T) {
	core := newVolumeCore(t, 10*time.Second) // no finisher race
	id := seedLiveRun(t, core, "lease-beat#1")
	ctx := context.Background()

	// Lease-less heartbeat: activity recorded, lease stays unopened.
	if _, err := core.mgr.Heartbeat(ctx, "acme", id); err != nil {
		t.Fatalf("heartbeat: %v", err)
	}
	if v := queryFirst(t, core.d, `SELECT COALESCE(lease_refreshed_at, 'none') FROM testruns WHERE id = ?`, id); v != "none" {
		t.Fatalf("heartbeat must not open a lease, lease_refreshed_at = %s", v)
	}

	// Open the lease, then heartbeat: the stamp advances with the beat.
	old := time.Now().UnixMilli() - 5_000
	if _, err := core.d.Write.ExecContext(ctx,
		core.d.Rebind(`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`), old, id); err != nil {
		t.Fatal(err)
	}
	at, err := core.mgr.Heartbeat(ctx, "acme", id)
	if err != nil {
		t.Fatalf("heartbeat on leased run: %v", err)
	}
	stamp := queryFirst(t, core.d, `SELECT lease_refreshed_at FROM testruns WHERE id = ?`, id)
	if want := strconv.FormatInt(at, 10); stamp != want {
		t.Fatalf("lease stamp after heartbeat = %s, want %s", stamp, want)
	}
}

// TestClaimRespectsLateRefresh pins the finisher claim race (the
// upload-lease review's finisher note, add-audit-followups): a lease
// refresh landing BETWEEN the stale SELECT and the claim UPDATE must
// stop the timeout finish. The interleave is driven deterministically —
// the sweep's own cutoff is computed, the refresh lands, then the claim
// runs with that cutoff: RowsAffected 0, the run stays live. The
// pre-fix claim guarded on lifecycle='live' alone and finished the run
// anyway (a spurious timeout against an actively-uploading run).
func TestClaimRespectsLateRefresh(t *testing.T) {
	// A LONG window on the core (10 s) so the harness's background
	// finisher can never interfere: its cutoff (now−10 s) cannot see the
	// test's 2 s backdate. The claim's staleness is driven by the
	// EXPLICIT cutoff below, mirroring finishTimedOut's math for a
	// 500 ms timeout.
	core := newVolumeCore(t, 10*time.Second)
	id := seedLiveRun(t, core, "lease-race#1")
	ctx := context.Background()

	// Backdate creation past the window: the run IS stale for the
	// sweep's cutoff (fixed now).
	backdated := time.Now().Add(-2 * time.Second).UnixMilli()
	if _, err := core.d.Write.ExecContext(ctx,
		core.d.Rebind(`UPDATE testruns SET created_at = ? WHERE id = ?`), backdated, id); err != nil {
		t.Fatal(err)
	}
	cutoff := time.Now().UnixMilli() - 500

	// The race's winning refresh: the uploader's lease lands AFTER the
	// stale SELECT (the run was selected above, cutoff fixed) and BEFORE
	// the claim — a fresh lease_refreshed_at above the cutoff.
	if _, err := core.d.Write.ExecContext(ctx,
		core.d.Rebind(`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`),
		time.Now().UnixMilli(), id); err != nil {
		t.Fatal(err)
	}

	// The claim (what finishTimedOut runs per selected row): must NOT
	// finish — the staleness predicate re-checked at UPDATE time sees the
	// fresh lease.
	if err := core.mgr.finishTestRun(ctx, "acme", id, cutoff); err != nil {
		t.Fatalf("claim after late refresh: %v", err)
	}
	if lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id); lc != "live" {
		t.Fatalf("refresh that won the SELECT→claim race must keep the run live, lifecycle = %s", lc)
	}
	if n := queryFirst(t, core.d, `SELECT COUNT(*) FROM event_outbox WHERE testrun_id = ? AND event_type = 'testrun.finished'`, id); n != "0" {
		t.Fatalf("no testrun.finished event may fire for the unclaimed run, got %s", n)
	}

	// Positive control: the same claim against a still-stale run (no
	// refresh, cutoff unchanged) finishes with reason timeout — the
	// predicate only blocks the raced case, never the honest one.
	id2 := seedLiveRun(t, core, "lease-race#2")
	backdated2 := time.Now().Add(-2 * time.Second).UnixMilli()
	if _, err := core.d.Write.ExecContext(ctx,
		core.d.Rebind(`UPDATE testruns SET created_at = ? WHERE id = ?`), backdated2, id2); err != nil {
		t.Fatal(err)
	}
	if err := core.mgr.finishTestRun(ctx, "acme", id2, cutoff); err != nil {
		t.Fatalf("claim on stale run: %v", err)
	}
	if lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id2); lc != "finished" {
		t.Fatalf("stale run must finish, lifecycle = %s", lc)
	}
	if reason := queryFirst(t, core.d, `SELECT finish_reason FROM testruns WHERE id = ?`, id2); reason != "timeout" {
		t.Fatalf("finish_reason = %q, want timeout", reason)
	}
}
