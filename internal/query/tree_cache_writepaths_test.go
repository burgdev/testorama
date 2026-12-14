// tree_cache_writepaths_test.go — the B5-08 tree cache's marker-gap
// red tests (fix-pg2-markers): write paths that reshape a classic-
// grouped tree WITHOUT bumping the run's outbox marker (the cache's
// only invalidation clock) left a warmed tree serving the pre-write
// shape forever. Here: the upload-duplicates repair (hides rows,
// re-threads is_latest, re-derives counters, emitted nothing) and the
// milestone-ENTITY filter case (renames/status flips/token shifts move
// no run marker). The quota rows-tier delete lives in
// tree_cache_quota_test.go (package query_test — the ops package
// imports query, so the internal test package cannot import ops).
package query

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/storage"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// bootWritePathStack boots ONE SQLite DB shared by the ingest writer
// and the query reader (tree cache live) — what the filters, the cache
// and the marker see is exactly what the real write seams produced. The
// database is a copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 2), opened through db.Open with no
// Migrate.
func bootWritePathStack(t *testing.T) (*Service, *ingest.Service, *db.DB) {
	t.Helper()
	dir := t.TempDir()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, dir, "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	st, err := storage.NewFS(filepath.Join(dir, "objects"))
	if err != nil {
		t.Fatalf("open storage: %v", err)
	}
	ing := ingest.NewService(d, st, ingest.Options{AutoCreateProjects: true})
	return NewService(d, ExportOptions{}), ing, d
}

// wpResultJSON is one minimal allure2 result carrying a suite label —
// inline (self-contained) instead of reaching into ingest's testdata.
func wpResultJSON(name, suite, status, historyID string) []byte {
	return []byte(fmt.Sprintf(`{
		"uuid": "uuid-%s", "historyId": "%s", "name": "%s",
		"fullName": "%s.%s", "status": "%s", "stage": "finished",
		"start": 1767139200000, "stop": 1767139201000,
		"labels": [{"name": "suite", "value": "%s"}]
	}`, historyID, historyID, name, suite, name, status, suite))
}

func wpUpload(t *testing.T, ing *ingest.Service, project, ref string) string {
	t.Helper()
	res, aerr := ing.IngestBatch(context.Background(), model.DefaultOrgID, ingest.BatchRequest{
		Project: project, ExternalRef: ref,
		Files: []ingest.FileInput{
			{Name: "0-a-result.json", Content: wpResultJSON("case a", "S1", "passed", "ha")},
			{Name: "1-b-result.json", Content: wpResultJSON("case b", "S1", "failed", "hb")},
		},
	})
	if aerr != nil {
		t.Fatalf("upload: %d %s (%s)", aerr.Status, aerr.Message, aerr.Code)
	}
	return res.TestRunID
}

// wpRelandRow duplicates one result row the way the pre-law upload
// path did (fresh id/filename/seq, retry_of chained, is_latest flipped
// onto the twin) — the historical shape only; the modern ingest refuses
// to multiply. Content is copied verbatim (a content-identical twin).
func wpRelandRow(t *testing.T, d *db.DB, run, id string, seq int64) {
	t.Helper()
	ctx := context.Background()
	newID := "twin_" + id
	dupName := "reland/" + id + ".json"
	if _, err := d.Write.ExecContext(ctx, d.Rebind(`
		INSERT INTO test_results (rid, id, org_id, testrun_id, project_id, case_id, filename, seq, status,
			name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
			retry_of, is_latest, flaky, flaky_hint, history_id, test_case_id, stable_key,
			parameters_json, steps_json, links_json, attachments_json, normalizer,
			message_key, ai_verdict, message_id, trace_id, created_at)
		SELECT ?, ?, org_id, testrun_id, project_id, case_id, ?, ?, status,
			name, full_name, stage, message, trace, start_ms, stop_ms, duration_ms,
			?, 1, flaky, flaky_hint, history_id, test_case_id, stable_key,
			parameters_json, steps_json, links_json, attachments_json, normalizer,
			message_key, ai_verdict, message_id, trace_id, created_at
		FROM test_results WHERE id = ?`),
		model.InternalRid(newID), newID, dupName, seq, id, id); err != nil {
		t.Fatalf("seed twin of %s: %v", id, err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE test_results SET is_latest = 0 WHERE id = ?`), id); err != nil {
		t.Fatal(err)
	}
}

// TestTreeCacheRepairInvalidation — the repair path (tier finding:
// "the upload-duplicates repair hides rows + re-threads is_latest with
// no events"). The collapse must move the run's marker and the next
// tree request must recompute onto the collapsed shape.
//
// Deliberately NOT t.Parallel (with the sibling write-path tests): the
// package carries load-sensitive perf pins (fts_test's <100ms bar —
// tree_cache_test.go's "six fresh boots measurably tip their bars"
// warning), and each of these tests boots a fresh world; serial tests
// run before the parallel batch, keeping their migrations out of the
// pins' timing windows.
func TestTreeCacheRepairInvalidation(t *testing.T) {
	s, ing, d := bootWritePathStack(t)
	ctx := context.Background()
	run := wpUpload(t, ing, "reprowp", "ci#1")

	// The pre-law multiplied shape: both cases re-landed (twins hold
	// is_latest; the tree's leaves are the twin rows).
	var idA, idB string
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? AND filename = '0-a-result.json'`), run).Scan(&idA); err != nil {
		t.Fatal(err)
	}
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT id FROM test_results WHERE testrun_id = ? AND filename = '1-b-result.json'`), run).Scan(&idB); err != nil {
		t.Fatal(err)
	}
	wpRelandRow(t, d, run, idA, 90)
	wpRelandRow(t, d, run, idB, 91)
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE testruns SET result_seq = 91 WHERE id = ?`), run); err != nil {
		t.Fatal(err)
	}

	// Warm: the cached tree serves the multiplied world (twin leaves).
	warm, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "reprowp", run, TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatalf("warm tree: %v", aerr)
	}
	if warm.Results != 2 {
		t.Fatalf("warm tree results = %d, want 2 (one latest per case)", warm.Results)
	}
	cached, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "reprowp", run, TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatalf("cached tree: %v", aerr)
	}
	if cached != warm {
		t.Fatal("second request rebuilt — the warm entry must be the cached pointer")
	}
	markerBefore, err := s.TestRunETag(ctx, run)
	if err != nil {
		t.Fatal(err)
	}

	// The repair collapse (the REAL pass, applied).
	rep, rerr := ing.RepairUploadDuplicates(ctx, "reprowp", true)
	if rerr != nil {
		t.Fatal(rerr)
	}
	if rep.ResultsCollapsed != 2 {
		t.Fatalf("repair collapsed %d rows, want 2", rep.ResultsCollapsed)
	}

	// RED LINE: the marker moved (the outbox is the invalidation clock).
	markerAfter, err := s.TestRunETag(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	if markerAfter == markerBefore {
		t.Fatal("repair left the run's outbox marker unmoved — a cached tree stays stale forever (the tier review's marker gap)")
	}
	// And the tree recomputes onto the collapsed shape: a FRESH build
	// (not the cached pointer) whose leaves are the ORIGINAL rows.
	fresh, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "reprowp", run, TreeOpts{GroupBy: "suite"})
	if aerr != nil {
		t.Fatalf("post-repair tree: %v", aerr)
	}
	if fresh == warm {
		t.Fatal("post-repair tree served the stale cached pointer — the collapse is invisible to viewers")
	}
	if fresh.Results != 2 {
		t.Fatalf("post-repair tree results = %d, want 2", fresh.Results)
	}
	var twinVisible int
	if err := d.Read.QueryRowContext(ctx, d.Rebind(
		`SELECT COUNT(*) FROM test_results WHERE testrun_id = ? AND id LIKE 'twin_%' AND hidden = 0`),
		run).Scan(&twinVisible); err != nil {
		t.Fatal(err)
	}
	if twinVisible != 0 {
		t.Fatalf("%d twin rows still visible after repair", twinVisible)
	}
}

// TestTreeCacheMilestoneFilterBypass — the filter case: a milestone-
// ENTITY-filtered tree never populates the cache, so a milestone
// rename (entity state — moves no run marker) changes the answer.
// NOT t.Parallel — see TestTreeCacheRepairInvalidation's note.
func TestTreeCacheMilestoneFilterBypass(t *testing.T) {
	s, ing, d := bootWritePathStack(t)
	ctx := context.Background()
	run := wpUpload(t, ing, "mstwp", "ci#1")
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`INSERT INTO milestones (id, project_id, name, status, created_at, updated_at)
		 VALUES ('mst_red1', 'mstwp', 'v1.0', 'open', 1, 1)`)); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE testruns SET milestone_id = 'mst_red1' WHERE id = ?`), run); err != nil {
		t.Fatal(err)
	}

	opts := TreeOpts{GroupBy: "suite", Filter: "testrun.milestone==v1.0"}
	matched, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "mstwp", run, opts)
	if aerr != nil {
		t.Fatalf("milestone-filtered tree: %v", aerr)
	}
	if matched.Results != 2 {
		t.Fatalf("filtered tree results = %d, want 2 (the run IS on v1.0)", matched.Results)
	}

	// RED LINE: the milestone-entity filter must NOT populate the cache
	// for this run (its invalidation clock does not exist).
	if got := countTreeCacheEntries(t, s, "mstwp", run); got != 0 {
		t.Fatalf("milestone-entity filter populated the cache with %d entries — a rename would serve stale shapes forever", got)
	}

	// The premise, pinned: a milestone rename moves NO run marker.
	markerBefore, err := s.TestRunETag(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write.ExecContext(ctx, d.Rebind(
		`UPDATE milestones SET name = 'v2.0' WHERE id = 'mst_red1'`)); err != nil {
		t.Fatal(err)
	}
	markerAfter, err := s.TestRunETag(ctx, run)
	if err != nil {
		t.Fatal(err)
	}
	if markerAfter != markerBefore {
		t.Fatal("setup premise broken: a milestone rename moved the run marker — revisit the bypass set")
	}

	// The old name no longer matches: a per-request compute answers the
	// nothing-matches 404 (the empty filtered shape's honest contract);
	// a cached shape would have answered the pre-rename world with 2
	// results.
	after, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "mstwp", run, opts)
	if aerr == nil || aerr.Status != 404 {
		t.Fatalf("post-rename filtered tree = (%v, %v), want the nothing-matches 404 (v1.0 no longer exists)", after, aerr)
	}
	// And the new name matches — the filter itself still resolves.
	renamed, aerr := s.ResultsTree(ctx, model.DefaultOrgID, "mstwp", run,
		TreeOpts{GroupBy: "suite", Filter: "testrun.milestone==v2.0"})
	if aerr != nil {
		t.Fatalf("renamed-filter tree: %v", aerr)
	}
	if renamed.Results != 2 {
		t.Fatalf("renamed-filter tree results = %d, want 2", renamed.Results)
	}
}

// countTreeCacheEntries counts cached entries for one run (bypass
// assertions).
func countTreeCacheEntries(t *testing.T, s *Service, project, run string) int {
	t.Helper()
	s.treeCache.mu.Lock()
	defer s.treeCache.mu.Unlock()
	n := 0
	for k := range s.treeCache.entries {
		if k.project == project && k.run == run {
			n++
		}
	}
	return n
}
