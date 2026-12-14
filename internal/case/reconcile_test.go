// Reconcile/repair/run-loop behavior (FIX review, add-case-layer): repair
// backfills drifted and pre-migration rows without firing events, the run
// loop executes on its interval and stops with the context, and per-case
// snapshot reads keep the drift comparison self-consistent.
package testcase

import (
	"context"
	"testing"
	"time"
)

// TestRepairBackfillsAndFiresNoEvents simulates the pre-migration state
// (case rows without aggregates) plus a drifted row, runs Repair, and
// asserts: real values land, updated_reason='repair', no events fire, and
// the verification scan records clean.
func TestRepairBackfillsAndFiresNoEvents(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()

	// Case A: passed then failed retries across two testRuns (flaky ever,
	// settled failed). Case B: single failed testRun.
	seedProject(t, d, "pr", 1000)
	seedTestRun(t, d, "pr", "pl-1", "r1", 1000)
	seedTestRun(t, d, "pr", "pl-2", "r2", 2000)
	seedCase(t, d, "pr", "c-a", "ka", 1000)
	seedCase(t, d, "pr", "c-b", "kb", 1000)
	seedResult(t, d, "pr", "pl-1", "c-a", "a-1", "passed", 1, 100, 1100)
	seedResult(t, d, "pr", "pl-2", "c-a", "a-2", "failed", 1, 200, 2100)
	seedResult(t, d, "pr", "pl-2", "c-b", "b-1", "failed", 1, 300, 2100)

	m := NewMaintainer(d, nil)

	// Pre-migration shape: NO aggregates at all → every case drifts.
	rep0, err := m.Reconcile(ctx, 1e-9, 50)
	if err != nil || rep0.Status != "drift" || rep0.CasesDrifted != 2 {
		t.Fatalf("pre-repair reconcile = (%+v, %v), want drift/2", rep0, err)
	}

	rep, repaired, err := m.Repair(ctx, 1e-9, 50)
	if err != nil {
		t.Fatalf("repair: %v", err)
	}
	if repaired != 2 || rep.Status != "clean" || rep.CasesDrifted != 0 {
		t.Fatalf("repair = (rep=%+v, repaired=%d), want clean/2", rep, repaired)
	}
	for _, row := range []struct {
		id, status string
		runs       int64
	}{
		{"c-a", "failed", 2},
		{"c-b", "failed", 1},
	} {
		var gotStatus, reason string
		var runs int64
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT current_status, runs, updated_reason FROM case_aggregates WHERE case_id = ?`),
			row.id).Scan(&gotStatus, &runs, &reason); err != nil {
			t.Fatalf("read aggregate %s: %v", row.id, err)
		}
		if gotStatus != row.status || runs != row.runs || reason != ReasonRepair {
			t.Fatalf("aggregate %s = (%q, %d, %q), want (%q, %d, %q)",
				row.id, gotStatus, runs, reason, row.status, row.runs, ReasonRepair)
		}
	}
	// No events fired from the repair: no outbox rows were even attempted
	// (runMaintain counts emits) — assert via the history table instead,
	// which emitStatusChanged would have written.
	var hist int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM case_status_history`)).Scan(&hist); err != nil || hist != 0 {
		t.Fatalf("repair wrote %d history rows, want 0", hist)
	}

	// Idempotent: a second repair has nothing to do and stays clean.
	_, repaired2, err := m.Repair(ctx, 1e-9, 50)
	if err != nil || repaired2 != 0 {
		t.Fatalf("second repair = (repaired=%d, err=%v), want 0/nil", repaired2, err)
	}

	// Drifted (not missing) rows repair too: corrupt, repair, clean.
	exec(t, d, `UPDATE case_aggregates SET flaky_pct = 0.9, runs = 42 WHERE case_id = 'c-a'`)
	_, repaired3, err := m.Repair(ctx, 1e-9, 50)
	if err != nil || repaired3 != 1 {
		t.Fatalf("drift repair = (repaired=%d, err=%v), want 1/nil", repaired3, err)
	}
	var runs int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT runs FROM case_aggregates WHERE case_id = 'c-a'`)).Scan(&runs); err != nil || runs != 2 {
		t.Fatalf("c-a runs after drift repair = %d (err %v), want 2", runs, err)
	}

	// Deleted row (the explicit pre-migration simulation): repair fills it
	// and the drift clears.
	exec(t, d, `DELETE FROM case_aggregates WHERE case_id = 'c-b'`)
	repDel, err := m.Reconcile(ctx, 1e-9, 50)
	if err != nil || repDel.Status != "drift" || repDel.CasesDrifted != 1 {
		t.Fatalf("reconcile after delete = (%+v, %v), want drift/1", repDel, err)
	}
	_, repaired4, err := m.Repair(ctx, 1e-9, 50)
	if err != nil || repaired4 != 1 {
		t.Fatalf("delete repair = (repaired=%d, err=%v), want 1/nil", repaired4, err)
	}
	repFinal, err := m.Reconcile(ctx, 1e-9, 50)
	if err != nil || repFinal.Status != "clean" {
		t.Fatalf("final reconcile = (%+v, %v), want clean", repFinal, err)
	}
}

// TestRunLoopRunsAndStops wires the nightly loop with a short interval and
// asserts (bounded wait, no sleep-fest) that runs execute on the ticker and
// the loop exits on context cancel.
func TestRunLoopRunsAndStops(t *testing.T) {
	d := testDB(t)
	m := NewMaintainer(d, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- m.RunLoop(ctx, 15*time.Millisecond, 1e-9) }()

	deadline := time.Now().Add(5 * time.Second)
	for {
		var runs int
		if err := d.Read.QueryRowContext(context.WithoutCancel(ctx), d.Rebind(
			`SELECT COUNT(*) FROM case_reconcile_runs`)).Scan(&runs); err != nil {
			t.Fatalf("count runs: %v", err)
		}
		if runs >= 2 { // immediate pass + at least one tick
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("loop recorded %d runs in 5s, want ≥2", runs)
		}
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("RunLoop returned %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("RunLoop did not stop on cancel")
	}
}
