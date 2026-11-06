// Purge-marker tests (openspec add-deletion-hiding): DELETE = hide +
// purge intent, and the retention ladder's GC pass does the irreversible
// half — raw tombstones + object deletes, result-row hard deletes, run
// cascades, and the last-tier case removal — all gated on the grace
// window anchored at hidden_at. Within the grace window nothing dies.
package ops

import (
	"context"
	"testing"
	"time"
)

// hideMarked flags one entity hidden+purge at the given hidden_at age.
func (e *gcEnv) hideMarked(table, id string, hiddenAgeDays int) {
	e.t.Helper()
	e.exec(`UPDATE `+table+` SET hidden = 1, hidden_by = 'user:u', hidden_at = ?, purge = 1 WHERE id = ?`,
		e.ago(hiddenAgeDays), id)
}

func (e *gcEnv) countWhere(q string, args ...any) int64 {
	e.t.Helper()
	var n int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(q), args...).Scan(&n); err != nil {
		e.t.Fatalf("count %q: %v", q, err)
	}
	return n
}

func TestGCPurgeMarkerRemovesResultPastGrace(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	// A young failed result (raw.failed = 180d) marked for deletion.
	_, rids := e.seed(seedSpec{testRunAgeDays: 10, results: []struct {
		file   string
		status string
		age    int
	}{{"f1.json", "failed", 10}}})
	rid := rids["f1.json"]

	// Within the grace window (default 7d): a 3d-old marker purges nothing.
	e.hideMarked("test_results", rid, 3)
	s := e.runGC()
	if s.ResultsDeleted != 0 || s.RawRowsDeleted != 0 {
		t.Fatalf("grace window violated: %+v", s)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM test_results WHERE id = ?`, rid); n != 1 {
		t.Fatal("result removed inside grace window")
	}

	// Past the grace window (10d-old marker): raw + row die, whatever the
	// ladder TTLs say (the result is only 10d old).
	e.hideMarked("test_results", rid, 10)
	s = e.runGC()
	if s.ResultsDeleted != 1 {
		t.Fatalf("result not purged: %+v", s)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM test_results WHERE id = ?`, rid); n != 0 {
		t.Fatal("result row survived purge")
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM upload_files WHERE testrun_id = 'L1'`); n != 0 {
		t.Fatal("raw registry rows survived purge")
	}
	if ok, err := e.store.Exists(context.Background(), "p/p1/l/L1/raw/f1.json-v1"); err == nil && ok {
		t.Fatal("raw object survived purge")
	}
}

func TestGCPurgeMarkerRemovesRunCascade(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	// A young run (testrun TTL 365d) + attachment, marked for deletion.
	_, _ = e.seed(seedSpec{
		testRunAgeDays: 10,
		results: []struct {
			file   string
			status string
			age    int
		}{{"f1.json", "passed", 10}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"log.txt", "text/plain", 8, 10, "f1.json"}},
	})
	e.hideMarked("testruns", "L1", 10)
	s := e.runGC()
	if s.TestRunsDeleted != 1 {
		t.Fatalf("run not purged: %+v", s)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("run row survived purge")
	}
	// The cascade took results + registry + attachment tombstones with it.
	if n := e.countWhere(`SELECT COUNT(*) FROM test_results WHERE testrun_id = 'L1'`); n != 0 {
		t.Fatal("results survived run purge")
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM attachments WHERE deleted_at IS NULL AND testrun_id = 'L1'`); n != 0 {
		t.Fatal("attachment ref survived run purge")
	}
}

func TestGCPurgeMarkerRemovesCaseLastTier(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	// Case c1 marked; its result must die first (the ladder order).
	_, rids := e.seed(seedSpec{testRunAgeDays: 10, results: []struct {
		file   string
		status string
		age    int
	}{{"f1.json", "failed", 10}}})
	e.hideMarked("test_cases", "c1", 10)
	e.hideMarked("test_results", rids["f1.json"], 10)

	s := e.runGC()
	if s.ResultsDeleted != 1 {
		t.Fatalf("result not purged: %+v", s)
	}
	// Same sweep: with the result gone, the case row dies (aggregates cascade).
	if s.CasesDeleted != 1 {
		t.Fatalf("case not purged: %+v", s)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM test_cases WHERE id = 'c1'`); n != 0 {
		t.Fatal("case row survived purge")
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM case_aggregates WHERE case_id = 'c1'`); n != 0 {
		t.Fatal("case aggregate survived purge")
	}
}

func TestGCPurgeMarkerKeepsCaseWithLiveResults(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	_, _ = e.seed(seedSpec{testRunAgeDays: 10, results: []struct {
		file   string
		status string
		age    int
	}{{"f1.json", "failed", 10}}})
	// Case marked but its result NOT: the FK-holding result keeps the case.
	e.hideMarked("test_cases", "c1", 10)
	s := e.runGC()
	if s.CasesDeleted != 0 {
		t.Fatalf("case purged with live results: %+v", s)
	}
	if n := e.countWhere(`SELECT COUNT(*) FROM test_cases WHERE id = 'c1'`); n != 1 {
		t.Fatal("case row died with a live result")
	}
}

// TestGCPurgeMarkerAttachments pins the attachments tier: a purge-marked
// result's attachment tombstones past grace even though the attachment
// floor (30d) has not passed.
func TestGCPurgeMarkerAttachments(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	_, rids := e.seed(seedSpec{
		testRunAgeDays: 10,
		results: []struct {
			file   string
			status string
			age    int
		}{{"f1.json", "failed", 10}},
		attachments: []struct {
			name   string
			mime   string
			size   int
			age    int
			onFile string
		}{{"trace.txt", "text/plain", 8, 10, "f1.json"}},
	})
	e.hideMarked("test_results", rids["f1.json"], 10)
	s := e.runGC()
	if s.AttachmentsTombstoned != 1 {
		t.Fatalf("attachment not tombstoned: %+v", s)
	}
}

// TestSweepWritesRunPurgeTombstones (add-storage-analytics-retention,
// the "run purged" state): the run purge leaves a durable tombstone for
// every id it hard-deletes — the trail compare/history/gate baselines
// answer the explicit purged state from. Dry-run writes nothing. A
// pinned run never reaches the delete, so never the trail either.
func TestSweepWritesRunPurgeTombstones(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 60,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 60}},
	})
	e.exec(`UPDATE testruns SET external_ref = 'ci#1' WHERE id = 'L1'`)
	// Age the world past testRunDays; floor fillers keep L1 outside the
	// org keep-floor (the same shape as the tombstone→re-import test).
	e.opts = GCOptions{Now: func() time.Time { return e.fakeNow.Add(320 * 24 * time.Hour) }, MaxDeletesPerSec: 0}
	e.seedFloorFillers()

	// Dry-run first: projects the same deletion, writes NO tombstone.
	dry := e.opts
	dry.DryRun = true
	if _, err := RunGC(context.Background(), e.d, e.store, e.view, dry); err != nil {
		t.Fatal(err)
	}
	if n := e.count(`SELECT COUNT(*) FROM run_purge_tombstones`); n != 0 {
		t.Fatal("dry-run must write no run-purge tombstones")
	}
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("dry-run must not delete the run")
	}

	// The real sweep: tombstone + delete land together.
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 0 {
		t.Fatal("the expired run must purge")
	}
	var project string
	var at int64
	if err := e.d.Read.QueryRowContext(context.Background(), e.d.Rebind(
		`SELECT project_id, purged_at FROM run_purge_tombstones WHERE run_id = 'L1'`)).Scan(&project, &at); err != nil {
		t.Fatalf("the purge must leave a tombstone trail: %v", err)
	}
	if project != "p1" || at <= 0 {
		t.Fatalf("tombstone = %s/%d, want p1 and a real timestamp", project, at)
	}
	// The floor fillers survive — no tombstones for them.
	if n := e.count(`SELECT COUNT(*) FROM run_purge_tombstones`); n != 1 {
		t.Fatalf("tombstone count = %d, want exactly the purged run", n)
	}

	// A second sweep is a no-op (tombstones are sticky; nothing purges).
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM run_purge_tombstones`); n != 1 {
		t.Fatalf("second sweep: tombstone count = %d, want still 1", n)
	}
}

// TestPinnedRunNeverTombstonedByTTL: the pin rung exempts the run from
// the TTL sweep — no delete, no tombstone (pin semantics: exempt from
// purge_after/keep, never un-hides, never resurrects).
func TestPinnedRunNeverTombstonedByTTL(t *testing.T) {
	e := newGCEnv(t, Ladder{}, nil)
	e.seed(seedSpec{testRunAgeDays: 400,
		results: []struct {
			file, status string
			age          int
		}{{"res.json", "passed", 400}},
	})
	e.exec(`UPDATE testruns SET pinned = 1 WHERE id = 'L1'`)
	e.runGC()
	if n := e.count(`SELECT COUNT(*) FROM testruns WHERE id = 'L1'`); n != 1 {
		t.Fatal("a pinned run must survive the TTL sweep")
	}
	if n := e.count(`SELECT COUNT(*) FROM run_purge_tombstones`); n != 0 {
		t.Fatal("a surviving run must leave no tombstone")
	}
}
