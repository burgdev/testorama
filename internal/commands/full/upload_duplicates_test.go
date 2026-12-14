// upload_duplicates_test.go — CLI-level tests for `admin repair
// upload-duplicates` (openspec fix-upload-dedup): the reconcile-test
// pattern (a seeded SQLite file behind TESTORAMA_DB, the command invoked
// directly) pins the exit-code contract — dry-run finds duplicates →
// non-nil; --apply collapses → non-nil ("re-run to confirm"); a
// confirming re-run is clean → nil — and the data gates: visible rows
// collapse, counters re-derive.
package full

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
)

// multipliedDB builds the owner shape through the real pipeline: one
// parity-dir landing, then a simulated pre-law re-landing of every file
// under a different filename (the historical bug's row multiplication —
// the modern ingest refuses to multiply, so the duplicate landing is
// seeded at the row level exactly as the old write path produced it).
func multipliedDB(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "mult.db")
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+path)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatal(err)
	}
	svc := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})

	files := ingestTestFiles(t)
	res, aerr := svc.IngestBatch(ctx, model.DefaultOrgID, ingest.BatchRequest{
		Project: "p", ExternalRef: "ci#42", Files: files,
	})
	if aerr != nil {
		t.Fatalf("seed upload: %d %s", aerr.Status, aerr.Message)
	}

	// The pre-law duplicate landing: every result row re-landed under a
	// session-prefixed filename with the next seq slots, retry_of chained
	// onto the case's current latest (which loses is_latest) — the exact
	// shape commitBatch minted per file version before the content law.
	q := d.Rebind
	var maxSeq int64
	if err := d.Read.QueryRowContext(ctx, q(
		`SELECT COALESCE(MAX(seq), 0) FROM test_results WHERE testrun_id = ?`), res.TestRunID).Scan(&maxSeq); err != nil {
		t.Fatal(err)
	}
	rows, err := d.Read.QueryContext(ctx, q(`
		SELECT id, case_id, filename, is_latest FROM test_results
		WHERE testrun_id = ? AND hidden = 0 ORDER BY seq, id`), res.TestRunID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type srcRow struct{ id, caseID, filename string }
	var srcs []srcRow
	for rows.Next() {
		var r srcRow
		var latest int
		if err := rows.Scan(&r.id, &r.caseID, &r.filename, &latest); err != nil {
			t.Fatal(err)
		}
		srcs = append(srcs, r)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	caseLatest := map[string]string{}
	for _, r := range srcs {
		var prev string
		if err := d.Read.QueryRowContext(ctx, q(
			`SELECT id FROM test_results WHERE testrun_id = ? AND case_id = ? AND is_latest = 1`),
			res.TestRunID, r.caseID).Scan(&prev); err == nil {
			caseLatest[r.caseID] = prev
		}
	}
	tx, err := d.Write.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	now := int64(1_767_139_300_000)
	for i, r := range srcs {
		dupName := "results-session2/" + r.filename
		newID := r.id + "d" // unique per source row; the schema carries any string id
		if _, err := tx.ExecContext(ctx, q(`
			INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				retry_of, is_latest, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, steps_json, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, created_at)
			SELECT ?, ?, org_id, testrun_id, project_id, case_id, ?, ?, status,
				name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
				?, 1, flaky, flaky_hint, history_id, test_case_id, stable_key,
				parameters_json, steps_json, links_json, attachments_json, normalizer,
				message_key, ai_verdict, message_id, trace_id, ?
			FROM test_results WHERE id = ?`),
			model.InternalRid(newID), newID, dupName, maxSeq+int64(i)+1,
			caseLatest[r.caseID], now+int64(i)+1, r.id); err != nil {
			t.Fatalf("seed duplicate: %v", err)
		}
		if prev := caseLatest[r.caseID]; prev != "" {
			if _, err := tx.ExecContext(ctx, q(
				`UPDATE test_results SET is_latest = 0 WHERE id = ?`), prev); err != nil {
				t.Fatal(err)
			}
		}
		caseLatest[r.caseID] = newID
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	_ = d.Close()
	return path
}

// ingestTestFiles loads the parity fixtures (login + the checkout case's
// two real attempts) — the ingest package's testdata, three files.
func ingestTestFiles(t *testing.T) []ingest.FileInput {
	t.Helper()
	names := []string{
		"00-login-passed-result.json",
		"01-checkout-failed-result.json",
		"02-checkout-passed-retry-result.json",
	}
	out := make([]ingest.FileInput, 0, len(names))
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join("..", "..", "ingest", "testdata", "allure2", n)) //nolint:gosec // G304: a committed fixture of the repository, internal/ingest/testdata/allure2, named by the constant table above (fix-lint-gosec, R-LG-4)
		if err != nil {
			t.Fatalf("read fixture %s: %v", n, err)
		}
		out = append(out, ingest.FileInput{Name: n, Content: data})
	}
	return out
}

// TestRepairUploadDuplicatesCmdContract: dry-run reports and changes
// nothing; --apply collapses and signals re-run; the confirming re-run is
// clean (nil error, exit 0 semantics for schedulers).
func TestRepairUploadDuplicatesCmdContract(t *testing.T) {
	path := multipliedDB(t)
	t.Setenv("TESTORAMA_DB", "sqlite://"+path)
	t.Setenv("TESTORAMA_ADDR", "127.0.0.1:0")
	t.Setenv("TESTORAMA_STORAGE", "fs://"+t.TempDir())

	visible := func() int {
		d, err := db.Open(context.Background(), "sqlite://"+path)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = d.Close() }()
		var n int
		if err := d.Read.QueryRowContext(context.Background(), d.Rebind(
			`SELECT COUNT(*) FROM test_results WHERE hidden = 0`)).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	if got := visible(); got != 6 {
		t.Fatalf("setup: %d visible rows, want 6 (the multiplied shape)", got)
	}

	// Dry-run: finds the duplicates, exits non-nil, writes nothing.
	if err := repairCmd([]string{"upload-duplicates"}); err == nil ||
		!strings.Contains(err.Error(), "--apply") {
		t.Fatalf("dry-run on multiplied db = %v, want the --apply guidance error", err)
	}
	if got := visible(); got != 6 {
		t.Fatalf("dry-run wrote data: %d visible rows, want 6", got)
	}

	// Apply: collapses, exits non-nil with the re-run hint.
	if err := repairCmd([]string{"upload-duplicates", "--apply"}); err == nil ||
		!strings.Contains(err.Error(), "re-run to confirm") {
		t.Fatalf("--apply on multiplied db = %v, want the re-run-to-confirm error", err)
	}
	if got := visible(); got != 3 {
		t.Fatalf("visible rows after --apply = %d, want 3 (collapsed to the true set)", got)
	}

	// Confirming re-run: clean, nil error.
	if err := repairCmd([]string{"upload-duplicates", "--apply"}); err != nil {
		t.Fatalf("confirming re-run = %v, want nil", err)
	}

	// A clean DB's dry-run is also nil (nothing to report).
	if err := repairCmd([]string{"upload-duplicates"}); err != nil {
		t.Fatalf("clean dry-run = %v, want nil", err)
	}
}

// TestRepairCmdUnknownPass: unknown repair pass → the group usage error.
func TestRepairCmdUnknownPass(t *testing.T) {
	err := repairCmd([]string{"not-a-pass"})
	if err == nil || !strings.Contains(err.Error(), "not-a-pass") {
		t.Fatalf("unknown pass = %v, want the group usage error", err)
	}
}
