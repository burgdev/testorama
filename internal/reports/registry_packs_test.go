package reports_test

// registry_packs_test.go — the two PACK rules of the report's truth table
// in the package's own files (openspec add-ingest-batch-packs, design §6
// and §9 P9; the code review's Q5: they were pinned across packages, in
// internal/ingest's TestP9…, alone). On the writer's own rows: the run is
// seeded through a PACKING service, so its attachments rows name a real
// member of a real pack and nothing is hand-shaped but the flag and the
// tombstone. M14 (the pack probe removed) and M15 (a tombstoned packed row
// read as present) red here too, on either engine (the flagged-member
// subselect's concatenation and the p/%/packs/% shape test reach both
// through the real query builder).

import (
	"context"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/reports"
	"github.com/burgdev/testorama/internal/storage"
)

// TestP9PackRulesTruthTable: a healthy packed attachment is not missed; a
// live one whose row names a member of a FLAGGED pack is (M14); the memo's
// stamp moves with the run's flagged-pack set, so a cached report rebuilds
// and follows; a TOMBSTONED packed attachment is missed from its tombstone,
// its ledger row standing (M15).
func TestP9PackRulesTruthTable(t *testing.T) {
	t.Parallel()
	packRulesTruthPin(t, newReportEnv(t))
}

// TestP9PackRulesTruthTablePostgres is the pack rules' Postgres leg: the
// attachments query's flagged-member subselect and attStamp's flagged-pack
// statement through the real query builder on a disposable Postgres.
func TestP9PackRulesTruthTablePostgres(t *testing.T) {
	packRulesTruthPin(t, newPGReportEnv(t))
}

// packRulesTruthPin is the body over either engine.
func packRulesTruthPin(t *testing.T, e *rEnv) {
	t.Helper()
	// The run lands PACKED: the ceiling on, the fixture's screenshot a
	// member of the batch's one pack.
	e.svc = ingest.NewService(e.db, e.st, ingest.Options{AutoCreateProjects: true, PackCeiling: 64 << 10})
	testRun := e.seed("p9packs", "run-1", "main", false)
	var ref, hash string
	if err := e.db.Read.QueryRowContext(context.Background(), e.db.Rebind(
		`SELECT ref, hash FROM attachments WHERE testrun_id = ? AND deleted_at IS NULL ORDER BY result_id, name, hash LIMIT 1`), testRun).Scan(&ref, &hash); err != nil {
		t.Fatalf("attachments row: %v", err)
	}
	packKey, _, ok := storage.PackRefParts(ref)
	if !ok {
		t.Fatalf("the attachment's row names %q, want a pack member (the packing service's ceiling is on)", ref)
	}
	// verdict is Missing over EVERY row of the hash (the fixture's
	// screenshot is linked to two results): one verdict per hash, or the
	// pin says so.
	verdict := func(step string) bool {
		t.Helper()
		s := e.build(testRun)
		rows, missed := 0, 0
		for i := range s.Results {
			for _, a := range s.Results[i].Attachments {
				if a.Hash != hash {
					continue
				}
				rows++
				if a.Missing {
					missed++
				}
			}
		}
		if rows == 0 {
			t.Fatalf("%s: the attachment's rows vanished from the snapshot", step)
		}
		if missed != 0 && missed != rows {
			t.Fatalf("%s: %d of %d rows of the hash are missed: the truth table must answer one verdict per hash", step, missed, rows)
		}
		return missed == rows
	}
	flagPack := func(at int64) {
		t.Helper()
		execSQL(t, e, `UPDATE raw_packs SET missing_at = ? WHERE storage_key = ?`, at, packKey)
	}

	// Healthy: a pack ref is missed for nothing — not for its shape.
	if verdict("healthy") {
		t.Fatal("a healthy packed attachment reads missed")
	}
	if s := e.build(testRun); s.Partial() {
		t.Fatal("a healthy packed attachment makes the snapshot partial")
	}
	// The memo holds the healthy report.
	syn := reports.NewSynthesizer(e.db, e.st)
	healthy, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil || healthy.Partial() {
		t.Fatalf("the memoized healthy report: %v partial=%v", err, healthy != nil && healthy.Partial())
	}

	// RULE ONE (M14): a LIVE attachment whose row names a member of a
	// FLAGGED pack is missed, and the report is partial.
	flagPack(31)
	if !verdict("flagged") {
		t.Fatal("a live attachment of a flagged pack is not missed (M14)")
	}
	if s := e.build(testRun); !s.Partial() {
		t.Fatal("a missed live packed attachment must make the snapshot partial")
	}
	// The stamp moved with the run's flagged-pack set: the memoized report
	// rebuilds and follows.
	flagged, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if flagged.ETag() == healthy.ETag() {
		t.Fatal("a pack flagged after a cached build did not move the stamp")
	}
	if !flagged.Partial() {
		t.Fatal("the memoized report after the flag is not partial: the stamp must move with the flagged-pack set")
	}
	// Cleared (the sweep found the object back): present again, and the
	// stamp moves once more.
	flagPack(0)
	if verdict("cleared") {
		t.Fatal("a live attachment of a pack whose flag was cleared still reads missed")
	}
	cleared, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if cleared.ETag() == flagged.ETag() || cleared.Partial() {
		t.Fatalf("a cleared pack did not move the stamp back to a present attachment (etag %s vs %s)", cleared.ETag(), flagged.ETag())
	}

	// RULE TWO (M15): a TOMBSTONED packed attachment is missed from its
	// tombstone while its ledger row stands (the pack whole, unflagged): its
	// bytes cannot be reclaimed alone — they leave with the pack.
	execSQL(t, e, `UPDATE attachments SET deleted_at = 1 WHERE testrun_id = ? AND hash = ?`, testRun, hash)
	if !verdict("tombstoned") {
		t.Fatal("a tombstoned packed attachment is not missed from its tombstone (M15)")
	}
	// AT ONCE, PAST A CACHED BUILD (the landing read's finding): the memo
	// `syn` still holds the cleared report, whose attachment is present; the
	// tombstone moves the stamp with the run's tombstones, so the memoized
	// report rebuilds and misses it with no read and no sweep. With the
	// tombstone input dropped from attStamp the memo serves the cached
	// present (M31).
	tombstoned, err := syn.SnapshotFor(e.ctx, "", testRun)
	if err != nil {
		t.Fatal(err)
	}
	if tombstoned.ETag() == cleared.ETag() {
		t.Fatal("a reference tombstoned after a cached build did not move the stamp (M31)")
	}
	if !tombstoned.Partial() {
		t.Fatal("the memoized report after the tombstone is not partial: the stamp must move with the run's tombstones")
	}
}
