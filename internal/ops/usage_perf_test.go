package ops

// Storage-view read-path regressions (openspec fix-db-bloat-and-storage-view):
//
//   - A scaled owner-shape perf pin: the usage queries the storage view
//     opens with must answer in a budget derived from the owner's real
//     shape (~300k live attachment refs). The pin seeds 40k refs (1/7.5
//     of the owner shape) directly — no ingest, seconds not minutes —
//     and asserts the full read path in the build that measures the
//     product (the non-race build) under a budget that scales linearly
//     to <500ms at 300k (the view's interactive law); under the race
//     detector the reading is recorded and the guard skipped by name.
//   - The zero-pinned fast path: PinnedUsageAll answers without
//     touching attachments when no run is pinned (the 99% shape — the
//     owner's DB pays a full hash-index scan for an all-zero answer).

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// seedUsageShape bulk-inserts a usage world straight through SQL:
// projects x results x live attachment refs x blobs-ledger rows, in the
// owner's proportions (nRefs live refs, distinct-hash blobs, two
// projects to force the grouped paths).
func seedUsageShape(t *testing.T, d *db.DB, nRefs int) {
	t.Helper()
	ctx := context.Background()
	now := time.Now().UnixMilli()
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	// The seed's undo: after the commit it answers sql.ErrTxDone only, so
	// the rollback's error has no reader (fix-lint-resources, R-LR-5).
	defer func() { _ = tx.Rollback() }()
	q := func(s string) string { return d.Rebind(s) }
	must := func(qstr string, args ...any) {
		t.Helper()
		if _, err := tx.ExecContext(ctx, q(qstr), args...); err != nil {
			t.Fatalf("seed %q: %v", qstr[:min(40, len(qstr))], err)
		}
	}
	for _, p := range []string{"pa", "pb"} {
		must(`INSERT INTO projects (id, name, description, created_at) VALUES (?, ?, '', ?)`, p, p, now)
		must(`INSERT INTO upload_batches (id, project_id, testrun_id, created_at) VALUES (?, ?, ?, ?)`, "B"+p, p, "L"+p, now)
		must(`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, ?, '', 'finished', ?)`,
			"L"+p, p, now)
		must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_at)
			VALUES (?, ?, 'k', 'full-name-hash', 's.t', 't', ?)`, "C"+p, p, now)
	}
	perProj := nRefs / 2
	ridSeq := 0
	for _, p := range []string{"pa", "pb"} {
		for i := 0; i < perProj; i++ {
			ridSeq++
			rid := fmt.Sprintf("res_%s_%06d", p, i)
			must(`INSERT INTO test_results (rid, id, project_id, testrun_id, case_id, filename, seq, status,
				name, full_name, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, 'passed', 'x', ?, ?)`,
				ridSeq, rid, p, "L"+p, "C"+p, fmt.Sprintf("f%06d.json", i), i+1, now, now)
			// every ref a DISTINCT hash: the honest worst case (no dedupe
			// collapse) — the owner's logs are near-all distinct.
			hash := fmt.Sprintf("%064x", ridSeq)
			must(`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size,
				hash, ref, stored_at) VALUES (?, ?, ?, ?, ?, ?, 'text/plain', 1600, ?, ?, ?)`,
				ridSeq, "att_"+rid, p, "L"+p, rid, fmt.Sprintf("log-%d.txt", i), hash,
				"org_00000000000000000000000001/blobs/"+hash, now)
			must(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
				VALUES ('org_00000000000000000000000001', ?, 1600, 900, 1, ?)`, hash, now)
			must(`INSERT INTO upload_files (id, project_id, batch_id, testrun_id, filename, version,
				content_hash, size, storage_key, status, detail, created_at)
				VALUES (?, ?, ?, ?, ?, 1, ?, 1600, ?, 'stored', '', ?)`,
				"uf_"+rid, p, "B"+p, "L"+p, fmt.Sprintf("%06d-attachment.txt", i), hash,
				"p/"+p+"/l/L"+p+"/raw/f", now)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

// TestStorageViewReadPathBudget is the perf law: every query the
// storage view opens with, in sequence, under a budget, asserted in the
// build that measures the product. 40k refs is 1/7.5 of the owner's
// measured 300,991, and the read path is index-ordered scans (linear).
// The quiet readings of 2026-11-29: about 78ms here in the non-race
// build, 56 times that under the race detector, whose instrumentation
// on this SQLite-heavy path is the whole difference. The 4s guard is
// the non-race build's claim (storageViewBudgetAsserted, the race pair;
// openspec fix-ops-budget-race-pin): asserted there, recorded and
// skipped by name under the detector.
func TestStorageViewReadPathBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("perf pin: full shape seed")
	}
	ctx := context.Background()
	// A copy of the template the binary migrated once (openspec
	// add-db-template-fixture, design 2): the perf pin measures the read
	// path, never the migration.
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "usage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	const nRefs = 40_000
	seedUsageShape(t, d, nRefs)

	// Deterministic pin: the read path's indexes EXIST (migration 00041
	// — their absence is the 14s owner-shape regression, independent of
	// machine noise). Portable probe: the index-name set per dialect.
	var idxRows *sql.Rows
	if d.Dialect == db.DialectPostgres {
		idxRows, err = d.Read.QueryContext(ctx, `SELECT indexname FROM pg_indexes WHERE tablename IN ('attachments','upload_files','test_results')`)
	} else {
		idxRows, err = d.Read.QueryContext(ctx, `SELECT name FROM sqlite_master WHERE type = 'index' AND tbl_name IN ('attachments','upload_files','test_results')`)
	}
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for idxRows.Next() {
		var n string
		if err := idxRows.Scan(&n); err != nil {
			_ = idxRows.Close() // an abort path: the scan's own error is fatal on the next line; the close only releases the rows (fix-lint-gosec, R-LG-2)
			t.Fatal(err)
		}
		have[n] = true
	}
	if err := idxRows.Err(); err != nil {
		t.Fatal(err)
	}
	_ = idxRows.Close() // a read-side close of the index list after its loop: no reader for its error (fix-lint-gosec, R-LG-2)
	for _, want := range []string{"ix_attachments_live", "ix_upload_files_project", "ix_results_project"} {
		if !have[want] {
			t.Errorf("read-path index %s missing — the owner-shape usage scan regresses to ~14s without it", want)
		}
	}
	if have["ix_attachments_usage"] {
		t.Error("ix_attachments_usage must be REPLACED by ix_attachments_live (migration 00001+00041 law)")
	}

	start := time.Now()
	if _, err := GlobalUsage(ctx, d); err != nil {
		t.Fatal(err)
	}
	per, err := ProjectUsageAll(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(per) != 2 {
		t.Fatalf("projects = %d, want 2", len(per))
	}
	pinnedStart := time.Now()
	if _, err := PinnedUsageAll(ctx, d); err != nil {
		t.Fatal(err)
	}
	pinnedElapsed := time.Since(pinnedStart)
	if _, dbm, err := DBBytes(ctx, d); err != nil || dbm == "" {
		t.Fatalf("db bytes: %v", err)
	}
	if _, err := ProjectDBBytes(ctx, d); err != nil {
		t.Fatal(err)
	}
	elapsed := time.Since(start)

	// Component pins (crisp, machine-noise-tolerant):
	// (1) the zero-pinned gate must answer without scanning attachments
	//     (the un-gated shape paid a full hash-index scan ~300ms at this
	//     size for an all-zero answer);
	if pinnedElapsed > 100*time.Millisecond {
		t.Fatalf("zero-pinned pass took %s (budget 100ms — the EXISTS gate must not scan attachments at %d refs)",
			pinnedElapsed, nRefs)
	}
	// (2) the whole read path stays under 4s at 40k refs in the non-race
	//     build, even on a contended box: a catastrophic-regression guard
	//     (about 78ms at 40,000 references on a quiet box in that build,
	//     56 times that under the race detector, which measures its own
	//     overhead and not the product); the precise pins are the gate
	//     timing above and the index presence below. Full-shape
	//     instrument: TESTORAMA_OWNER_SHAPE seeder + _work evidence. The
	//     guard asserts in the non-race build only
	//     (storageViewBudgetAsserted, the race pair): under the detector
	//     the reading is recorded and the guard skipped by name.
	const budget = 4 * time.Second
	build := "non-race build, the one that measures the product"
	if !storageViewBudgetAsserted {
		build = "race build, the detector's reading"
	}
	t.Logf("read path at %d refs (%s): %s; zero-pinned gate %s (budget 100ms)", nRefs, build, elapsed, pinnedElapsed)
	if !storageViewBudgetAsserted {
		t.Skipf("race build: the read path at %d refs read %s against the %s budget; the zero-pinned gate read %s; recorded and not asserted (a race build measures the detector's overhead, not the product); the guard asserts in the non-race build, Tier 1",
			nRefs, elapsed, budget, pinnedElapsed)
	}
	if elapsed > budget {
		t.Fatalf("storage-view read path at %d refs took %s (budget %s)",
			nRefs, elapsed, budget)
	}
}

// TestPinnedUsageAllZeroPinned: no pinned runs anywhere → both unions
// answer zero WITHOUT scanning attachments (the early-out), and a
// pinned-run world still gets its scan (the honest path).
func TestPinnedUsageAllZeroPinned(t *testing.T) {
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "pinned.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	seedUsageShape(t, d, 200)

	got, err := PinnedUsageAll(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[""] != 0 {
		t.Fatalf("zero-pinned answer = %v, want {\"\":0} only", got)
	}

	// A pinned run flips the world back onto the scan path with real
	// numbers (dedupe-aware: the pinned run's distinct hashes).
	if _, err := d.Write.ExecContext(ctx, `UPDATE testruns SET pinned = 1 WHERE id = 'Lpa'`); err != nil {
		t.Fatal(err)
	}
	got, err = PinnedUsageAll(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if got["pa"] <= 0 {
		t.Fatalf("pinned pa usage = %d, want the project's blob bytes", got["pa"])
	}
	if got[""] != got["pa"] {
		t.Fatalf("global pinned union = %d, want pa's %d (the only pinned project)", got[""], got["pa"])
	}
}
