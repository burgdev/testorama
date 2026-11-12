// Hidden-flags round-trip tests (openspec add-deletion-hiding): the
// hidden DECISIONS ride the state snapshot and survive the rebuild
// replay — fresh DB → re-seed raw (identical deterministic ids) →
// import → flags re-applied → counters re-derived to the exact post-hide
// values (Option A determinism). The purge marker rides along.
package snapshot_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/snapshot"
)

// hidSeed inserts one project, run, case + two results (deterministic ids,
// the rebuild-parity shape) with the run's counters pre-derived.
func hidSeed(t *testing.T, d *db.DB, project string) (runID, caseID, r1, r2 string) {
	t.Helper()
	seedProject(t, d, project)
	exec(t, d, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, created_at,
		cnt_passed, cnt_failed, cnt_total) VALUES ('l1', ?, 'ref-1', 'finished', 'failed', 1000, 1, 1, 2)`, project)
	exec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (abs(random()), 'r1', 'l1', ?, 'case-1', 'a.json', 1, 'passed', 1000)`, project)
	exec(t, d, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, created_at)
		VALUES (abs(random()), 'r2', 'l1', ?, 'case-1', 'b.json', 2, 'failed', 1100)`, project)
	return "l1", "case-1", "r1", "r2"
}

func hiddenCount(t *testing.T, d *db.DB, table string) int64 {
	t.Helper()
	var n int64
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT COUNT(*) FROM `+table+` WHERE hidden = 1`)).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func runCounters(t *testing.T, d *db.DB, run string) (passed, total int64) {
	t.Helper()
	if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
		`SELECT cnt_passed, cnt_total FROM testruns WHERE id = ?`), run).Scan(&passed, &total); err != nil {
		t.Fatalf("counters: %v", err)
	}
	return passed, total
}

func TestHiddenSectionRoundTrip(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	src := openDB(t)
	_, _, r1, _ := hidSeed(t, src, "hp")

	// Hide one result with purge intent + one case row for the section's
	// other granularities (hand-written flags: the ingest path is tested
	// there; this pins the SNAPSHOT plane).
	exec(t, src, `UPDATE test_results SET hidden = 1, hidden_by = 'user:u', hidden_at = 777,
		hidden_reason = 'infra noise', purge = 1 WHERE id = ?`, r1)
	exec(t, src, `UPDATE test_cases SET hidden = 1, hidden_by = 'user:u', hidden_at = 778 WHERE id = 'case-1'`)
	// Re-derive the counters the way Option A would have (the section's
	// job is to carry DECISIONS, not counters — the re-derive is replayed).
	exec(t, src, `UPDATE testruns SET cnt_passed = 0, cnt_failed = 0, cnt_total = 1 WHERE id = 'l1'`)

	ser := snapshot.NewSerializer(src, snapshot.SerializerOptions{})
	snap, err := ser.Serialize(ctx, "hp")
	if err != nil {
		t.Fatalf("serialize: %v", err)
	}
	if len(snap.Sections.Hidden.Results) != 1 || len(snap.Sections.Hidden.Cases) != 1 || len(snap.Sections.Hidden.Runs) != 0 {
		t.Fatalf("hidden section wrong: %+v", snap.Sections.Hidden)
	}
	hr := snap.Sections.Hidden.Results[0]
	if hr.ID != r1 || hr.HiddenBy != "user:u" || hr.HiddenAt != 777 || !hr.Purge || hr.HiddenReason != "infra noise" {
		t.Fatalf("hidden row wrong: %+v", hr)
	}

	// The rebuild replay: a FRESH DB, re-seeded raw (identical ids — the
	// deterministic-id law), counters re-derived by ingest INCLUDING the
	// would-be-hidden result (it is visible until the flags re-apply).
	dst := openDB(t)
	hidSeed(t, dst, "hp")
	if p, tot := runCounters(t, dst, "l1"); p != 1 || tot != 2 {
		t.Fatalf("fresh seed counters: %d/%d", p, tot)
	}
	body := mustJSON(t, snap)
	imp := snapshot.NewImporter(dst, snapshot.ImporterOptions{})
	if _, err := imp.Import(ctx, "hp", body); err != nil {
		t.Fatalf("import: %v", err)
	}

	// Flags re-applied.
	if n := hiddenCount(t, dst, "test_results"); n != 1 {
		t.Fatalf("results hidden: %d", n)
	}
	if n := hiddenCount(t, dst, "test_cases"); n != 1 {
		t.Fatalf("cases hidden: %d", n)
	}
	var by string
	var at int64
	if err := dst.Read.QueryRowContext(ctx, dst.Rebind(
		`SELECT hidden_by, hidden_at FROM test_results WHERE id = ?`), r1).Scan(&by, &at); err != nil {
		t.Fatal(err)
	}
	if by != "user:u" || at != 777 {
		t.Fatalf("flag columns did not survive: %q %d", by, at)
	}
	// Counters re-derived by the replay: the hidden result exits.
	if p, tot := runCounters(t, dst, "l1"); p != 0 || tot != 1 {
		t.Fatalf("replay counters: %d/%d", p, tot)
	}
}

func TestHiddenSectionClearsUnlisted(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	dst := openDB(t)
	hidSeed(t, dst, "hp")
	// Locally hidden WITHOUT the snapshot carrying it: the section is the
	// full truth — import clears it.
	exec(t, dst, `UPDATE test_results SET hidden = 1, hidden_at = 1 WHERE id = 'r1'`)

	src := openDB(t)
	hidSeed(t, src, "hp")
	snap, err := snapshot.NewSerializer(src, snapshot.SerializerOptions{}).Serialize(ctx, "hp")
	if err != nil {
		t.Fatal(err)
	}
	imp := snapshot.NewImporter(dst, snapshot.ImporterOptions{})
	if _, err := imp.Import(ctx, "hp", mustJSON(t, snap)); err != nil {
		t.Fatal(err)
	}
	if n := hiddenCount(t, dst, "test_results"); n != 0 {
		t.Fatalf("unlisted hidden row not cleared: %d", n)
	}
}

func mustJSON(t *testing.T, s *snapshot.Snapshot) []byte {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
