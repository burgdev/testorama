// White-box tests for the case layer's guard rails (FIX review,
// add-case-layer): the RLE distinct-duration cap (bounded storage + stated
// percentile error), the negative-window rejection, the transition
// claim-guard against double-fires, and the env knobs.
package testcase

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/events"
)

// --- fixtures ------------------------------------------------------------------

func testDB(t *testing.T) *db.DB {
	t.Helper()
	d, err := db.Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "case.db"))
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func exec(t *testing.T, d *db.DB, q string, args ...any) {
	t.Helper()
	if _, err := d.Write.ExecContext(context.Background(), d.Rebind(q), args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

// seedProject/seedTestRun/seedCase/seedResult build the minimal row graph
// for direct-maintenance fixtures (testRun created_at drives window order).
func seedProject(t *testing.T, d *db.DB, project string, created int64) {
	t.Helper()
	exec(t, d, `INSERT INTO projects (id, name, created_at) VALUES (?, ?, ?)`, project, project, created)
}

func seedTestRun(t *testing.T, d *db.DB, project, testRunID, ref string, created int64) {
	t.Helper()
	exec(t, d, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, created_at)
		VALUES (?, ?, ?, 'live', ?)`, testRunID, project, ref, created)
}

func seedCase(t *testing.T, d *db.DB, project, caseID, key string, created int64) {
	t.Helper()
	exec(t, d, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, name, first_seen_at)
		VALUES (?, ?, ?, 'history-id', ?, ?)`, caseID, project, key, key, created)
}

func seedResult(t *testing.T, d *db.DB, project, testRunID, caseID, resultID, status string,
	seq int, dur, created int64) {
	t.Helper()
	exec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename,
		seq, status, duration_ms, is_latest, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)`,
		resultID, testRunID, project, caseID, fmt.Sprintf("f%s-%d", caseID, seq),
		seq, status, dur, created)
}

// runMaintain runs Maintain in its own transaction with a counting emit and
// returns the number of events the caller's emit would have written.
func runMaintain(t *testing.T, d *db.DB, project, testRunID string, caseIDs []string,
	reason string) (fired int) {
	t.Helper()
	tx, err := d.Write.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	m := NewMaintainer(d, nil)
	emit := func(events.Event) error { fired++; return nil }
	if err := m.Maintain(context.Background(), tx, project, testRunID, caseIDs,
		time.Now().UnixMilli(), reason, emit); err != nil {
		t.Fatalf("maintain: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return fired
}

// --- RLE cap (bounded durations_json + stated accuracy) ------------------------

// TestRLEEncodeCappedBounded quantizes only past the cap and keeps percentile
// error inside the documented bound: each reported percentile reads low by
// less than one (adaptive, power-of-ten) bucket, and positions stay exact.
func TestRLEEncodeCappedBounded(t *testing.T) {
	refP := func(sorted []int64, p int) int64 {
		idx := (p*len(sorted) + 99) / 100
		if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		return sorted[idx]
	}
	cases := []struct {
		name        string
		n           int
		step        int64
		cap         int
		maxBucketMs int64 // smallest power-of-ten bucket ≥100ms that fits n distinct into cap; 0 = exact
	}{
		// 20k distinct durations 1ms apart: 20k distinct > 10k cap → 100ms
		// buckets → 200 entries.
		{"dense-20k", 20_000, 1, 10_000, 100},
		// 20k distinct durations 1000ms apart: 100ms and 1000ms buckets still
		// leave 20k distinct; 10_000ms buckets → 2000 entries ≤ cap.
		{"wide-20k", 20_000, 1000, 10_000, 10_000},
		// EXACTLY at the cap: no quantization — percentiles exact to the ms
		// (TEST-VERIFY boundary pin; the through-maintenance test covers the
		// above-cap side at the default cap).
		{"at-cap-exact", 10_000, 1, 10_000, 0},
		// Under the cap: exact, no quantization.
		{"under-cap", 500, 1, 10_000, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			durs := make([]int64, tc.n)
			for i := range durs {
				durs[i] = int64(i+1) * tc.step
			}
			rle := rleEncodeCapped(durs, tc.cap)
			if len(rle) > tc.cap {
				t.Fatalf("entries = %d, want ≤ cap %d", len(rle), tc.cap)
			}
			b, err := json.Marshal(rle)
			if err != nil {
				t.Fatal(err)
			}
			if len(b) > tc.cap*24 {
				t.Fatalf("json size = %d bytes — not bounded by cap %d", len(b), tc.cap)
			}
			for _, p := range []int{50, 95} {
				got := rlePercentile(rle, p)
				want := refP(durs, p)
				switch {
				case tc.maxBucketMs == 0:
					if got != want {
						t.Fatalf("p%d = %d, want exact %d", p, got, want)
					}
				case got > want || want-got >= tc.maxBucketMs:
					t.Fatalf("p%d = %d, want within one bucket (%dms) below %d",
						p, got, tc.maxBucketMs, want)
				}
			}
		})
	}
}

// --- negative window overrides ---------------------------------------------------

// TestWindowConfigRejectsNegatives pins both layers: the CHECK constraint
// rejects negative writes, and the read path (resolveWindow — the
// defense-in-depth for rows smuggled in offline) errors clearly instead of
// silently falling back to suite defaults.
func TestWindowConfigRejectsNegatives(t *testing.T) {
	d := testDB(t)
	m := NewMaintainer(d, nil)
	ctx := context.Background()

	seedProject(t, d, "p-neg", 1000)
	if _, err := m.windowFor(ctx, d.Read, "p-neg"); err != nil {
		t.Fatalf("absent config must fall back to defaults, got %v", err)
	}
	if err := insertIgnore(t, d, `INSERT INTO case_window_config (project_id, window_testruns, window_days)
		VALUES ('p-neg', -1, 90)`); err == nil {
		t.Fatal("negative window_testruns insert accepted — CHECK constraint missing")
	}
	exec(t, d, `INSERT INTO case_window_config (project_id, window_testruns, window_days)
		VALUES ('p-neg', 0, 7)`) // 0 = disabled dimension: legal
	w, err := m.windowFor(ctx, d.Read, "p-neg")
	if err != nil || w.TestRuns != 0 || w.Days != 7 {
		t.Fatalf("windowFor = (%+v, %v), want testRuns=0 (disabled), days=7", w, err)
	}
	if _, err := resolveWindow(-5, 90); err == nil {
		t.Fatal("resolveWindow(-5, 90) must reject negatives")
	}
	if _, err := resolveWindow(0, 0); err != nil {
		t.Fatalf("resolveWindow(0, 0) errored: %v", err)
	}
}

// insertIgnore reports whether the insert failed (constraint check helper).
func insertIgnore(t *testing.T, d *db.DB, q string) error {
	t.Helper()
	_, err := d.Write.ExecContext(context.Background(), d.Rebind(q))
	return err
}

// --- transition claim guard -------------------------------------------------------

// TestClaimTransitionGuard proves the double-fire predicate: a claim against a
// stale from-status loses (no emission), a claim against the live status
// wins, and a missing-row claim inserts and then refuses a racing duplicate.
func TestClaimTransitionGuard(t *testing.T) {
	d := testDB(t)
	ctx := context.Background()
	m := NewMaintainer(d, nil)

	const caseID = "c-k1"
	seedProject(t, d, "p1", 1000)
	seedTestRun(t, d, "p1", "l-r1", "r1", 1000)
	seedCase(t, d, "p1", caseID, "k1", 1000)
	seedResult(t, d, "p1", "l-r1", caseID, "res-1", "failed", 1, 100, 1000)

	if fired := runMaintain(t, d, "p1", "l-r1", []string{caseID}, ReasonIngest); fired != 1 {
		t.Fatalf("first maintenance fired %d events, want 1 (new_failure)", fired)
	}

	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()

	st := &caseStats{currentStatus: "passed"}
	// Stale claim (row says failed): MUST lose — the racing-writer
	// double-fire guard. On Postgres the same predicate is re-evaluated after
	// the row lock; on SQLite the serialized writer leaves this predicate.
	owned, cur, err := m.claimTransition(ctx, tx, "p1", caseID, "passed", true, st, 2000, ReasonIngest)
	if err != nil || owned || cur != "failed" {
		t.Fatalf("stale claim = (%v, %q, %v), want (false, failed, nil)", owned, cur, err)
	}
	// Live claim: wins and moves the row.
	owned, _, err = m.claimTransition(ctx, tx, "p1", caseID, "failed", true, st, 2000, ReasonIngest)
	if err != nil || !owned {
		t.Fatalf("live claim = (%v, _, %v), want (true, _, nil)", owned, err)
	}
	_ = tx.Rollback()

	// Missing-row claim: inserts (owns), then a duplicate insert-claim loses
	// to the now-existing row and reports the winner's status.
	exec(t, d, `DELETE FROM case_aggregates WHERE case_id = ?`, caseID)
	tx2, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx2.Rollback() }()
	failSt := &caseStats{currentStatus: "failed"}
	owned, _, err = m.claimTransition(ctx, tx2, "p1", caseID, "", false, failSt, 3000, ReasonIngest)
	if err != nil || !owned {
		t.Fatalf("missing-row claim = (%v, _, %v), want (true, _, nil)", owned, err)
	}
	owned, cur, err = m.claimTransition(ctx, tx2, "p1", caseID, "", false, failSt, 3000, ReasonIngest)
	if err != nil || owned || cur != "failed" {
		t.Fatalf("duplicate missing-row claim = (%v, %q, %v), want (false, failed, nil)", owned, cur, err)
	}
}

// --- env knobs ---------------------------------------------------------------------

func TestIntervalFromEnv(t *testing.T) {
	for _, tc := range []struct {
		val  string
		want time.Duration
		err  bool
	}{
		{"", 24 * time.Hour, false},
		{"0", 0, false},
		{"1h30m", 90 * time.Minute, false},
		{"-5s", 0, true},
		{"bogus", 0, true},
	} {
		t.Setenv("TESTORAMA_RECONCILE_INTERVAL", tc.val)
		got, err := IntervalFromEnv()
		if tc.err != (err != nil) || got != tc.want {
			t.Fatalf("IntervalFromEnv(%q) = (%v, %v), want (%v, err=%v)", tc.val, got, err, tc.want, tc.err)
		}
	}
}

func TestDurationCapFromEnv(t *testing.T) {
	for _, tc := range []struct {
		val  string
		want int
		err  bool
	}{
		{"", DefaultDurationCap, false},
		{"5000", 5000, false},
		{"0", 0, true},
		{"-3", 0, true},
		{"lots", 0, true},
	} {
		t.Setenv("TESTORAMA_CASE_DURATION_CAP", tc.val)
		got, err := DurationCapFromEnv()
		if tc.err != (err != nil) || got != tc.want {
			t.Fatalf("DurationCapFromEnv(%q) = (%d, %v), want (%d, err=%v)", tc.val, got, err, tc.want, tc.err)
		}
	}
}
