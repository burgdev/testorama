// B3-04 (fable Block 3): the blob ledger reconcile must count ALL THREE
// referrer tables — the sweep marks attachments, case_comment_attachments
// AND run_artifacts, but the reconcile only counted the first two, so a
// blob referenced solely by a run_artifacts row had its ledger row
// refcount-zeroed and then DELETED on every pass: its bytes left the
// ledger and escaped quota (the same forgotten-referrer bug the sweep's
// run_artifacts mark fixed once already, one function away).
package ops

import (
	"context"
	"fmt"
	"math/rand"
	"testing"

	"github.com/burgdev/testorama/internal/model"
)

const b3Hash = "b3af0000000000000000000000000000000000000000000000000000000000ff"

// TestReconcileKeepsRunArtifactLedger: a run-level artifact (the
// run_artifacts plane) is a live referrer — after the reconcile its
// ledger row survives with the live refcount, and usage still counts
// its bytes (quota reads the ledger: blobs WHERE refcount > 0).
func TestReconcileKeepsRunArtifactLedger(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`)
	exec(`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES ('r1', 'p1', 'ref-r1', 1)`)
	exec(`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, hash, ref, source, created_at)
		VALUES (1, 'ra1', ?, 'p1', 'r1', 'attachment', 'ci-log.txt', 'text/plain', 100, ?, ?, 'ingested', 1)`,
		model.DefaultOrgID, b3Hash, model.DefaultOrgID+"/blobs/"+b3Hash)
	exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
		VALUES (?, ?, 100, 0, 1, 1)`, model.DefaultOrgID, b3Hash)

	if _, _, err := ReconcileLedger(ctx, d, nil); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	var refcount, size int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT refcount, size FROM blobs WHERE org_id = ? AND hash = ?`),
		model.DefaultOrgID, b3Hash).Scan(&refcount, &size); err != nil {
		t.Fatalf("the ledger row for a run_artifacts-only blob must SURVIVE the reconcile: %v", err)
	}
	if refcount != 1 || size != 100 {
		t.Fatalf("ledger row = (refcount %d, size %d), want (1, 100)", refcount, size)
	}
	used, err := GlobalUsage(ctx, d)
	if err != nil {
		t.Fatal(err)
	}
	if used != 100 {
		t.Fatalf("global usage = %d, want 100 — run-artifact bytes must stay counted (quota bypass otherwise)", used)
	}
}

// TestReconcileNoopAfterRandomRefs: the property shape from the verdict
// — random ref/unref interleavings over the three referrer tables, then
// the reconcile converges the ledger to the live truth and a SECOND
// pass is a no-op (nothing drifts, nothing is deleted that any of the
// three tables references).
func TestReconcileNoopAfterRandomRefs(t *testing.T) {
	d, _ := openOpsDB(t)
	ctx := context.Background()
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := d.Write.ExecContext(ctx, d.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	exec(`INSERT INTO projects (id, name, created_at) VALUES ('p1', 'p1', 1)`)
	exec(`INSERT INTO testruns (id, project_id, external_ref, created_at) VALUES ('r1', 'p1', 'ref-r1', 1)`)
	exec(`INSERT INTO test_cases (id, org_id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES ('c1', ?, 'p1', 'sk1', 'full-name-hash', 'fn', 'n', 'r1', 1)`, model.DefaultOrgID)
	exec(`INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (1, 'res1', ?, 'r1', 'p1', 'c1', 'f.json', 1, 'passed', 'n', 'fn', 1)`, model.DefaultOrgID)
	exec(`INSERT INTO case_comments (id, org_id, project_id, case_id, author, author_name, body, created_at)
		VALUES ('cc1', ?, 'p1', 'c1', 'u1', 'u1', 'body', 1)`, model.DefaultOrgID)

	rng := rand.New(rand.NewSource(42)) //nolint:gosec // G404: a seeded fixture generator (seed 42): the ledger ownership scenario must be the same on every run and every machine; unpredictability is never wanted (fix-lint-gosec, R-LG-8)
	live := map[string]int{}            // hash → live refs across all three tables
	for i := 0; i < 60; i++ {
		h := fmt.Sprintf("h%04x", rng.Intn(12)) // 12 distinct hashes
		switch rng.Intn(4) {
		case 0: // gain an attachments ref
			exec(`INSERT INTO attachments (rid, id, org_id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
				VALUES (?, ?, ?, 'p1', 'r1', 'res1', ?, 'application/octet-stream', 10, ?, '', 1)`,
				i+2, fmt.Sprintf("a%d", i), model.DefaultOrgID, fmt.Sprintf("a%d", i), h)
			live[h]++
		case 1: // gain a case_comment_attachments ref
			exec(`INSERT INTO case_comment_attachments (comment_id, org_id, name, mime, size, hash, ref)
				VALUES ('cc1', ?, ?, 'image/png', 10, ?, '')`, model.DefaultOrgID, fmt.Sprintf("c%d", i), h)
			live[h]++
		case 2: // gain a run_artifacts ref
			exec(`INSERT INTO run_artifacts (rid, id, org_id, project_id, testrun_id, kind, name, mime, size, hash, ref, source, created_at)
				VALUES (?, ?, ?, 'p1', 'r1', 'attachment', ?, 'text/plain', 10, ?, '', 'ingested', 1)`,
				i+1000, fmt.Sprintf("ra%d", i), model.DefaultOrgID, fmt.Sprintf("ra%d", i), h)
			live[h]++
		case 3: // tombstone one attachments ref (live refs drop)
			exec(`UPDATE attachments SET deleted_at = 1 WHERE id = (SELECT id FROM attachments WHERE deleted_at IS NULL ORDER BY id LIMIT 1)`)
			// recompute truth below instead of tracking the drop
		}
	}

	// The ledger starts at WRONG refcounts (drift): every hash gets 9.
	for h := range live {
		exec(`INSERT INTO blobs (org_id, hash, size, compressed_size, refcount, stored_at)
			VALUES (?, ?, 10, 0, 9, 1)`, model.DefaultOrgID, h)
	}

	if _, _, err := ReconcileLedger(ctx, d, nil); err != nil {
		t.Fatalf("reconcile 1: %v", err)
	}
	// Truth: per hash, live refs = live attachments + comment refs + live run_artifacts.
	rows, err := d.Read.QueryContext(ctx, d.Rebind(`
		SELECT hash, COUNT(*) FROM (
			SELECT hash FROM attachments WHERE deleted_at IS NULL
			UNION ALL SELECT hash FROM case_comment_attachments
			UNION ALL SELECT hash FROM run_artifacts WHERE hash != '' AND deleted_at IS NULL
		) GROUP BY hash`))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	want := map[string]int{}
	for rows.Next() {
		var h string
		var n int
		if err := rows.Scan(&h, &n); err != nil {
			t.Fatal(err)
		}
		want[h] = n
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	for h, n := range want {
		var got int
		if err := d.Read.QueryRowContext(ctx, d.Rebind(
			`SELECT refcount FROM blobs WHERE org_id = ? AND hash = ?`), model.DefaultOrgID, h).Scan(&got); err != nil {
			t.Fatalf("hash %s lost its ledger row: %v", h, err)
		}
		if got != n {
			t.Fatalf("hash %s refcount = %d, want %d (live refs across all three tables)", h, got, n)
		}
	}

	fixes, _, err := ReconcileLedger(ctx, d, nil)
	if err != nil {
		t.Fatalf("reconcile 2: %v", err)
	}
	if fixes != 0 {
		t.Fatalf("second reconcile fixed %d — it must be a no-op once the ledger matches the live refs", fixes)
	}
}
