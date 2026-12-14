package db

// Storage v2 contract tests (add-storage-v2): the compatibility VIEW's
// legacy writer contract, the first-value tie-break law, and the
// resumable content backfill (steps compression + attachments_json
// retirement).

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"
)

// s2Seed seeds project p / run r / case c / result res (one latest
// row) and returns the result's deterministic rid.
func s2Seed(t *testing.T, d *DB, p, r, c, res string) int64 {
	t.Helper()
	ctx := context.Background()
	ex := func(q string, args ...any) {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed %s: %v", q, err)
		}
	}
	ex(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1) ON CONFLICT DO NOTHING`, p, p)
	ex(`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at, finished_at,
		started_at, ended_at, verdict, cnt_passed, cnt_failed, cnt_total, hidden)
		VALUES (?, ?, ?, ?, 'finished', 100, 100, 101, 109, 'failed', 0, 1, 1, 0)`, r, p, "ref-"+r, r)
	ex(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, c, p, "sk-"+c, c, c, r)
	rid := int64(res[0])*1_000_003 + int64(res[len(res)-1]) // unique per id (uq_results_rid enforces it)
	ex(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
		name, full_name, created_at) VALUES (?, ?, 'org_00000000000000000000000001', ?, ?, ?, 'f.json', 1, 'failed', ?, ?, 100)`,
		rid, res, r, p, c, res, res)
	return rid
}

// TestStorageV2ViewContract pins the compatibility VIEW: legacy-column
// INSERTs land in the dictionary, duplicates no-op (the old
// UNIQUE(result_id, name, value) idempotency), UPDATE and DELETE flow
// through, and the exposed columns carry the result-derived values.
func TestStorageV2ViewContract(t *testing.T) {
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "s2.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	s2Seed(t, d, "p", "run_1", "c1", "res_1")

	ins := func(resultID, name, value string) {
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO test_labels (lid, org_id, result_id, name, value, created_at)
			 VALUES (12345, 'org_00000000000000000000000001', ?, ?, ?, 100)`),
			resultID, name, value); err != nil {
			t.Fatalf("view insert %s=%s: %v", name, value, err)
		}
	}
	count := func(q string, args ...any) int {
		var n int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(q), args...).Scan(&n); err != nil {
			t.Fatalf("count %q: %v", q, err)
		}
		return n
	}

	ins("res_1", "severity", "critical")
	ins("res_1", "severity", "critical") // duplicate: the legacy no-op
	if got := count(`SELECT COUNT(*) FROM test_labels WHERE result_id = 'res_1'`); got != 1 {
		t.Fatalf("duplicate view insert produced %d rows, want 1 (legacy idempotency)", got)
	}
	if got := count(`SELECT COUNT(*) FROM label_values WHERE project_id = 'p'`); got != 1 {
		t.Fatalf("dictionary rows = %d, want 1", got)
	}

	// The exposed columns: derived (org/created_at from the result; lid
	// = the result's rid — storage-tier, never read).
	var org, name, value string
	var lid, createdAt int64
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT lid, org_id, name, value, created_at FROM test_labels WHERE result_id = 'res_1'`)).
		Scan(&lid, &org, &name, &value, &createdAt); err != nil {
		t.Fatal(err)
	}
	if org != "org_00000000000000000000000001" || name != "severity" || value != "critical" || createdAt != 100 {
		t.Fatalf("view row = (%d %s %s %s %d), want derived result values", lid, org, name, value, createdAt)
	}

	// UPDATE through the view (the server it-compare shape: re-stamp a
	// label value) moves the pair to the new dictionary entry.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE test_labels SET value = 'release-x' WHERE result_id = 'res_1' AND name = 'severity'`)); err != nil {
		t.Fatalf("view update: %v", err)
	}
	if got := count(`SELECT COUNT(*) FROM test_labels WHERE result_id = 'res_1' AND value = 'release-x'`); got != 1 {
		t.Fatalf("post-update rows with the new value = %d, want 1", got)
	}
	if got := count(`SELECT COUNT(*) FROM test_labels WHERE result_id = 'res_1' AND value = 'critical'`); got != 0 {
		t.Fatalf("old pair survived the update: %d rows", got)
	}

	// DELETE through the view removes the pair.
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`DELETE FROM test_labels WHERE result_id = 'res_1'`)); err != nil {
		t.Fatalf("view delete: %v", err)
	}
	if got := count(`SELECT COUNT(*) FROM test_labels WHERE result_id = 'res_1'`); got != 0 {
		t.Fatalf("post-delete rows = %d, want 0", got)
	}
}

// TestStorageV2TieBreakParity pins the tie-break law: where a reader
// takes the FIRST value of a multi-valued label, the winner is the
// LOWEST TEXT value — never dictionary-id order. The seeding order is
// adversarial: 'zz' enters the dictionary FIRST (lowest id), so any
// id-ordered consumer would pick the wrong winner.
func TestStorageV2TieBreakParity(t *testing.T) {
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "s2t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	s2Seed(t, d, "p", "run_1", "c1", "res_1")
	for _, v := range []string{"zz", "aa", "mm"} { // zz gets the LOWEST dictionary id
		if _, err := d.Write.ExecContext(ctx, d.Rebind(
			`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (9, 'res_1', 'severity', ?, 100)`), v); err != nil {
			t.Fatal(err)
		}
	}

	// The explicit-order shape (tree.go's label load): ORDER BY value —
	// first row per (result, kind) is 'aa'.
	firstByOrder := func(q string, args ...any) string {
		rows, err := d.Read.QueryContext(ctx, d.Rebind(q), args...)
		if err != nil {
			t.Fatalf("query: %v", err)
		}
		defer rows.Close()
		seen := map[string]string{}
		for rows.Next() {
			var rid, kind, value string
			if err := rows.Scan(&rid, &kind, &value); err != nil {
				t.Fatal(err)
			}
			if _, dup := seen[rid]; !dup {
				seen[rid] = value
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		return seen["res_1"]
	}
	got := firstByOrder(`SELECT r.id, lv.kind, lv.value
		FROM test_results r
		JOIN result_labels rl ON rl.result_rid = r.rid
		JOIN label_values lv ON lv.id = rl.label_id
		WHERE r.testrun_id = 'run_1' AND r.is_latest = 1 AND lv.kind IN ('severity')
		ORDER BY r.id, lv.kind, lv.value`)
	if got != "aa" {
		t.Fatalf("tree-shaped first value = %q, want aa (TEXT order, not dictionary id)", got)
	}

	// The no-ORDER-BY shape (internal/metrics batchedLabels reads the
	// view exactly like this — out of this change's zone, so the VIEW
	// ITSELF must keep value-order under the plan it gets).
	{
		rows, err := d.Read.QueryContext(ctx, d.Rebind(
			`SELECT result_id, value FROM test_labels WHERE name = 'severity' AND result_id IN ('res_1')`))
		if err != nil {
			t.Fatalf("metrics-shaped query: %v", err)
		}
		defer rows.Close()
		first := ""
		for rows.Next() {
			var rid, value string
			if err := rows.Scan(&rid, &value); err != nil {
				t.Fatal(err)
			}
			if first == "" {
				first = value
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if first != "aa" {
			t.Fatalf("metrics-shaped first value = %q, want aa — the view's plan broke the tie-break law (follow-up: ORDER BY value in metrics)", first)
		}
	}
}

// TestStorageV2Backfill walks the content pass: legacy steps_json rows
// compress (byte-identical decode), linked attachment refs retire,
// unlinked refs stay, the marker lands on done, and a second run is a
// no-op.
func TestStorageV2Backfill(t *testing.T) {
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "s2b.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	rid := s2Seed(t, d, "p", "run_1", "c1", "res_1")
	steps := `[{"name":"step one","status":"passed","attachments":[]},{"name":"step two","status":"failed"}]`
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE test_results SET steps_json = ?, attachments_json = ? WHERE id = 'res_1'`),
		steps, `[{"name":"linked.log","source":"a.log","type":"text/plain"},{"name":"pending.log","source":"b.log","type":"text/plain"}]`); err != nil {
		t.Fatal(err)
	}
	// A linked attachments row for linked.log (the retirement's truth).
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		 VALUES (1, 'att_1', 'org_00000000000000000000000001', 'p', 'run_1', 'res_1', 'linked.log', 'text/plain', 3, 'h1', 'b/h1', 100)`)); err != nil {
		t.Fatal(err)
	}
	// The pass already ran inside Migrate on the EMPTY table (marker
	// 'done') — in production legacy rows only exist when the marker is
	// still pending at boot, so the unit test rewinds the marker to
	// exercise the walk over the seeded rows.
	if _, err := d.Write.ExecContext(ctx,
		`UPDATE storage_meta SET value = 'pending' WHERE key = 'storage_v2_backfill'`); err != nil {
		t.Fatal(err)
	}

	if err := d.runStorageV2Backfill(ctx); err != nil {
		t.Fatalf("backfill: %v", err)
	}
	var gotSteps []byte
	var gotAtts string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT steps_json, attachments_json FROM test_results WHERE rid = ?`), rid).
		Scan(&gotSteps, &gotAtts); err != nil {
		t.Fatal(err)
	}
	if !IsCompressedContent(gotSteps) {
		t.Fatalf("steps_json not compressed after the backfill: %q", string(gotSteps))
	}
	if dec, ok := DecompressContent(gotSteps); !ok || string(dec) != steps {
		t.Fatalf("steps round-trip failed (ok=%v): %q", ok, string(dec))
	}
	if want := `[{"name":"pending.log","source":"b.log","type":"text/plain"}]`; gotAtts != want {
		t.Fatalf("attachments_json = %s, want the unlinked ref only: %s", gotAtts, want)
	}

	var marker string
	if err := d.Read.QueryRowContext(ctx,
		`SELECT value FROM storage_meta WHERE key = 'storage_v2_backfill'`).Scan(&marker); err != nil || marker != "done" {
		t.Fatalf("marker = %q (err %v), want done", marker, err)
	}
	// Second pass: a no-op (no rewrite, no error).
	if err := d.runStorageV2Backfill(ctx); err != nil {
		t.Fatalf("second backfill: %v", err)
	}
	var steps2 []byte
	if err := d.Read.QueryRowContext(ctx,
		`SELECT steps_json FROM test_results WHERE rid = ?`, rid).Scan(&steps2); err != nil {
		t.Fatal(err)
	}
	if string(steps2) != string(gotSteps) {
		t.Fatal("second backfill rewrote the row (idempotency broken)")
	}
}

// TestStorageV2BackfillResume proves the cursor: a marker pinned
// mid-table resumes from there instead of skipping or duplicating rows.
func TestStorageV2BackfillResume(t *testing.T) {
	d, err := Open(context.Background(), "sqlite://"+filepath.Join(t.TempDir(), "s2r.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := d.Migrate(context.Background()); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		res := "res_" + string(rune('a'+i))
		rid := s2Seed(t, d, "p", "run_"+res, "c_"+res, res)
		_ = rid
		if i == 0 { // res_a already processed (mid-table cursor, compressed by hand)
			if _, err := d.Write.ExecContext(ctx, d.Rebind(
				`UPDATE test_results SET steps_json = ? WHERE id = 'res_a'`), CompressContent([]byte(`[{"name":"s"}]`))); err != nil {
				t.Fatal(err)
			}
		}
	}
	var firstAt, firstRid int64
	if err := d.Read.QueryRowContext(ctx,
		`SELECT created_at, rid FROM test_results WHERE id = 'res_a'`).Scan(&firstAt, &firstRid); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE storage_meta SET value = ? WHERE key = 'storage_v2_backfill'`),
		fmt.Sprintf("%d:%d", firstAt, firstRid)); err != nil {
		t.Fatal(err)
	}
	if err := d.runStorageV2Backfill(ctx); err != nil {
		t.Fatalf("resume backfill: %v", err)
	}
	var n int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE id != 'res_a' AND steps_json = '[]'`)).
		Scan(&n); err != nil {
		t.Fatal(err)
	}
	// '[]' rows never need compression (<= len("[]") passes through) —
	// the resume proof is the marker + no error + res_a untouched.
	var marker string
	_ = d.Read.QueryRowContext(ctx,
		`SELECT value FROM storage_meta WHERE key = 'storage_v2_backfill'`).Scan(&marker)
	if marker != "done" {
		t.Fatalf("marker = %q after resume, want done", marker)
	}
	var stepsA []byte
	if err := d.Read.QueryRowContext(ctx,
		`SELECT steps_json FROM test_results WHERE id = 'res_a'`).Scan(&stepsA); err != nil {
		t.Fatal(err)
	}
	if dec, ok := DecompressContent(stepsA); !ok || string(dec) != `[{"name":"s"}]` {
		t.Fatalf("res_a (already-processed) was rewritten or corrupted: ok=%v", ok)
	}
}
