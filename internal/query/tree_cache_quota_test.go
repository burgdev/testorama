// tree_cache_quota_test.go — the quota half of the B5-08 marker-gap
// red tests (fix-pg2-markers). Package query_test (EXTERNAL): the ops
// package imports query (analytics rollup), so the internal test
// package cannot import ops — an external test package can, and the
// assertions here need only exported surfaces (NewService,
// ResultsTree, TestRunETag) plus the real ops.RunQuota ladder.
//
// The tier finding: the quota rows-tier hard delete
// (ops/quotaWalkRowsTier) deleted result rows in their own
// transactions with no outbox row — a cached tree kept rendering the
// deleted leaf until some unrelated write bumped the run's marker.
package query_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/obs"
	"github.com/burgdev/testorama/internal/ops"
	"github.com/burgdev/testorama/internal/query"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// TestTreeCacheQuotaRowsDeleteInvalidation — the REAL quota ladder
// against the REAL cache: a keep rule holds the byte overage so
// enforcement reaches the rows tier, which hard-deletes the
// unprotected result row of a finished run whose tree is cached. The
// delete must move the run's marker and the next tree request must
// recompute without the deleted leaf.
// NOT t.Parallel — the sibling write-path tests' note applies here
// too (load-sensitive perf pins in this package's parallel batch).
func TestTreeCacheQuotaRowsDeleteInvalidation(t *testing.T) {
	dir := t.TempDir()
	ctx := context.Background()
	// The database is a copy of the template the binary migrated once
	// (openspec add-db-template-fixture, design 2), opened through db.Open
	// with no Migrate.
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	_ = ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true}) // keep the fixture shape identical to the sibling tests
	s := query.NewService(d, query.ExportOptions{})

	// The quota exhaustion world (the ops fixture shape, seeded here so
	// ONE test drives the real ladder against the real cache): a
	// finished run with two suite-labeled latest results; r1 carries
	// the keep-protected blob (usage 200B against a 100B quota — the
	// ladder can only reach the limit through the rows tier), r2 is
	// bare and dies there.
	fakeNow := time.Now().Add(400 * 24 * time.Hour)
	ago := func(days int) int64 { return fakeNow.Add(-time.Duration(days) * 24 * time.Hour).UnixMilli() }
	q := d.Rebind
	if _, err := d.Write.ExecContext(ctx, q(
		`INSERT INTO projects (id, name, created_at) VALUES ('qrowp', 'qrowp', ?)`), ago(400)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, q(
		`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at)
		 VALUES ('L-qrowp', 'qrowp', 'ref', 'l', 'finished', ?)`), ago(391)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx,
		`INSERT INTO label_values (project_id, kind, value) VALUES ('qrowp', 'suite', 'S1')`); err != nil {
		t.Fatal(err)
	}
	var suiteLabel int64
	if err := d.Read.QueryRowContext(ctx, q(
		`SELECT id FROM label_values WHERE project_id = 'qrowp' AND kind = 'suite'`)).Scan(&suiteLabel); err != nil {
		t.Fatal(err)
	}
	seedRow := func(id string, rid int64) {
		t.Helper()
		// The case row first: test_results.case_id references it.
		if _, err := d.Write.ExecContext(ctx, q(
			`INSERT INTO test_cases (id, project_id, stable_key, key_kind, first_seen_at)
			 VALUES (?, 'qrowp', ?, 'full-name-hash', ?)`), "case-"+id, "case-"+id, ago(400)); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Write.ExecContext(ctx, q(
			`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status,
			 name, full_name, is_latest, created_at)
			 VALUES (?, ?, 'L-qrowp', 'qrowp', ?, ?, ?, 'passed', ?, ?, 1, ?)`),
			rid, id, "case-"+id, id+".json", rid, id, "suite."+id, ago(10)); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Write.ExecContext(ctx, q(
			`INSERT INTO result_labels (result_rid, label_id) VALUES (?, ?)`), rid, suiteLabel); err != nil {
			t.Fatal(err)
		}
	}
	seedRow("r1-qrowp", 5001)
	seedRow("r2-qrowp", 5002)
	content := []byte("keep-me-0123456789")
	hash := fmt.Sprintf("%x", sha256.Sum256(content))
	blobKey := storage.BlobKey(model.DefaultOrgID, hash)
	if _, _, err := st.PutIfAbsent(ctx, blobKey, storageBytes(content)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, q(
		`INSERT INTO attachments (rid, id, project_id, testrun_id, result_id, name, mime, size, hash, ref, stored_at)
		 VALUES (?, 'a-keep', 'qrowp', 'L-qrowp', 'r1-qrowp', 'keep.log', 'text/plain', 200, ?, ?, ?)`),
		model.InternalRid("a-keep", hash), hash, blobKey, ago(10)); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ops.ReconcileLedger(ctx, d, nil); err != nil {
		t.Fatal(err)
	}

	// Warm: both leaves cached.
	warm, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "qrowp", "L-qrowp", query.TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatalf("warm tree: %v", aerr)
	}
	if warm.Results != 2 {
		t.Fatalf("warm tree results = %d, want 2", warm.Results)
	}
	markerBefore, err := s.TestRunETag(ctx, "L-qrowp")
	if err != nil {
		t.Fatal(err)
	}

	// The REAL quota ladder: the keep rule holds the overage, the rows
	// tier hard-deletes the unprotected row.
	ladder := ops.DefaultLadder()
	ladder.LargeSizeBytes = 128
	ladder.RawPassedDays, ladder.RawFailedDays, ladder.ResultGraceDays = 90, 180, 30
	ladder.TestRunDays = 210
	rule, rerr := ops.ParseRule("*.log", true, 0, 0)
	if rerr != nil {
		t.Fatal(rerr)
	}
	view := ops.RetentionView{
		Global:    ladder,
		Projects:  map[string]ops.ProjectRetention{"qrowp": {Ladder: ladder, Rules: []ops.Rule{rule}}},
		Quota:     ops.QuotaView{Projects: map[string]int64{"qrowp": 100}},
		AuditDays: 180,
	}
	sum, qerr := ops.RunQuota(ctx, d, st, view, ops.QuotaOptions{
		Now:     func() time.Time { return fakeNow },
		Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		Metrics: obs.NewMetrics(nil, 0),
	})
	if qerr != nil {
		t.Fatal(qerr)
	}
	if sum.RowsDeleted != 1 {
		t.Fatalf("quota rows tier deleted %d rows, want 1 (the unprotected r2)", sum.RowsDeleted)
	}

	// RED LINE: the delete moved the run's marker.
	markerAfter, err := s.TestRunETag(ctx, "L-qrowp")
	if err != nil {
		t.Fatal(err)
	}
	if markerAfter == markerBefore {
		t.Fatal("rows-tier delete left the run's outbox marker unmoved — the deleted leaf stays in the cached tree forever")
	}
	// And the tree recomputes without the deleted leaf.
	fresh, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "qrowp", "L-qrowp", query.TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatalf("post-quota tree: %v", aerr)
	}
	if fresh == warm {
		t.Fatal("post-quota tree served the stale cached pointer — the deleted leaf is still rendered")
	}
	if fresh.Results != 1 {
		t.Fatalf("post-quota tree results = %d, want 1 (r2 hard-deleted)", fresh.Results)
	}
	// The outbox carries the run-scoped marker frame for the delete.
	var frames int
	if err := d.Read.QueryRowContext(ctx, q(
		`SELECT COUNT(*) FROM event_outbox WHERE testrun_id = 'L-qrowp' AND event_type = ?`),
		"result.purged").Scan(&frames); err != nil {
		t.Fatal(err)
	}
	if frames != 1 {
		t.Fatalf("result.purged frames = %d, want 1 (one run-scoped marker per deleted row)", frames)
	}
}

// storageBytes adapts a []byte to the storage reader shape.
func storageBytes(b []byte) *bytesReader { return &bytesReader{b: b} }

type bytesReader struct {
	b []byte
	i int
}

func (r *bytesReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}
