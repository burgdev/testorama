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
// periodically refreshed lease outlives many heartbeat-timeout windows
// (the MAX counts lease_refreshed_at), then lapses honestly once the
// refreshing stops — reason timeout, never a zombie.
func TestLeaseRefreshDelaysTimeoutFinish(t *testing.T) {
	core := newVolumeCore(t, 400*time.Millisecond)
	id := seedLiveRun(t, core, "lease-quiet#1")
	ctx := context.Background()

	refresh := func() {
		if _, err := core.d.Write.ExecContext(ctx,
			core.d.Rebind(`UPDATE testruns SET lease_refreshed_at = ? WHERE id = ?`),
			time.Now().UnixMilli(), id); err != nil {
			t.Fatal(err)
		}
	}
	refresh()
	until := time.Now().Add(1200 * time.Millisecond) // ~3× the timeout window
	for time.Now().Before(until) {
		refresh()
		time.Sleep(120 * time.Millisecond)
	}
	if lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id); lc != "live" {
		t.Fatalf("refreshed lease must delay the timeout finish, lifecycle = %s", lc)
	}

	// The uploader dies: no more refreshes — the existing timeout law
	// takes over inside the window.
	pollFor(t, 10*time.Second, func() (bool, string) {
		lc := queryFirst(t, core.d, `SELECT lifecycle FROM testruns WHERE id = ?`, id)
		return lc == "finished", "lapsed lease not finished yet (lifecycle=" + lc + ")"
	})
	if reason := queryFirst(t, core.d, `SELECT finish_reason FROM testruns WHERE id = ?`, id); reason != "timeout" {
		t.Fatalf("finish_reason = %q, want timeout", reason)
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
