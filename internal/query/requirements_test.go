// Requirements query-plane tests (openspec add-requirements-traceability):
// RSQL field compilation (coverage/untested/cases), CRUD + link-tier
// guards, config validation, and the traceability matrix math. DB-backed
// against a real migrated SQLite like the ingest tests.
package query

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// newReqTestService hands the test its service on a database of its own: a
// copy of the template the binary migrated once (openspec
// add-db-template-fixture, design 2), opened through db.Open with no
// Migrate; a test's rows go into its copy.
func newReqTestService(t *testing.T) *Service {
	t.Helper()
	ctx := context.Background()
	d, err := db.Open(ctx, "sqlite://"+dbtemplate.Copy(t, t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return NewService(d, ExportOptions{})
}

// seedReqProject inserts the project + one case + aggregate.
func seedReqProject(t *testing.T, s *Service) (caseID string) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`); err != nil {
		t.Fatal(err)
	}
	caseID = "c1"
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		 VALUES (?, 'proj', 'hi:k1', 'history-id', 'suite.login', 'login', '', 1)`, caseID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen) VALUES (?, 'proj', 'passed', 5)`, caseID); err != nil {
		t.Fatal(err)
	}
	return caseID
}

// TestRequirementRSQLFields: the aggregate fields compile and filter.
func TestRequirementRSQLFields(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	caseID := seedReqProject(t, s)
	ctx := context.Background()
	if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "tester", "S001", "one", "", model.RequirementActive, ""); aerr != nil {
		t.Fatalf("create: %v", aerr.Message)
	}
	if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "tester", "S002", "two", "", model.RequirementActive, ""); aerr != nil {
		t.Fatalf("create2: %v", aerr.Message)
	}
	// Link S001 to the passing case.
	if _, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "S001", "tester", []string{caseID}, model.ReqLinkManual); aerr != nil {
		t.Fatalf("link: %v", aerr.Message)
	}

	cases := []struct {
		filter string
		want   int
	}{
		{"", 2},
		{"untested==true", 1},  // S002
		{"untested==false", 1}, // S001
		{"cases==1", 1},
		{"passed==1", 1},
		{"coverage==100", 1},
		{"coverage==0", 0}, // S002 has NULL coverage, not 0
		{"status==active", 2},
		{"key==S001", 1},
	}
	for _, c := range cases {
		items, total, aerr := s.ListRequirements(ctx, model.DefaultOrgID, "proj", ListOpts{Filter: c.filter, Limit: 10})
		if aerr != nil {
			t.Errorf("filter %q: %d %s", c.filter, aerr.Status, aerr.Message)
			continue
		}
		if int(total) != c.want || len(items) != c.want {
			t.Errorf("filter %q: total=%d items=%d want %d", c.filter, total, len(items), c.want)
		}
	}
}

// TestRequirementLinkTiers: manual/import via API, code refused both ways.
func TestRequirementLinkTiers(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	caseID := seedReqProject(t, s)
	ctx := context.Background()
	if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "tester", "S001", "", "", model.RequirementActive, ""); aerr != nil {
		t.Fatalf("create: %v", aerr.Message)
	}

	if _, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "S001", "tester", []string{caseID}, model.ReqLinkCode); aerr == nil || aerr.Status != 400 {
		t.Fatalf("code-source add must 400, got %v", aerr)
	}
	if aerr := s.RemoveRequirementLink(ctx, model.DefaultOrgID, "proj", "S001", caseID, model.ReqLinkCode, "tester"); aerr == nil || aerr.Status != 409 {
		t.Fatalf("code-source remove must 409, got %v", aerr)
	}
	if _, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "S001", "tester", []string{caseID}, model.ReqLinkImport); aerr != nil {
		t.Fatalf("import link: %v", aerr.Message)
	}
	// Idempotent second add: no error, no new claim.
	if linked, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "S001", "tester", []string{caseID}, model.ReqLinkImport); aerr != nil || len(linked) != 0 {
		t.Fatalf("re-add must be a no-op: %v %v", linked, aerr)
	}
	if aerr := s.RemoveRequirementLink(ctx, model.DefaultOrgID, "proj", "S001", caseID, model.ReqLinkImport, "tester"); aerr != nil {
		t.Fatalf("import unlink: %v", aerr.Message)
	}
	if aerr := s.RemoveRequirementLink(ctx, model.DefaultOrgID, "proj", "S001", caseID, model.ReqLinkManual, "tester"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("unlinking a missing claim must 404, got %v", aerr)
	}
}

// TestRequirementConfigValidation: pattern/template validated at save.
func TestRequirementConfigValidation(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedReqProject(t, s)
	ctx := context.Background()

	if _, aerr := s.SetRequirementConfig(ctx, model.DefaultOrgID, "proj", "t", model.RequirementExtractionConfig{
		LabelName: "req", KeyPattern: `S(\d+)`, URLTemplate: "https://x/{g1}"}); aerr != nil {
		t.Fatalf("valid config: %v", aerr.Message)
	}
	bad := []model.RequirementExtractionConfig{
		{LabelName: "req", KeyPattern: "("},                        // bad regex
		{LabelName: "req", URLTemplate: "https://x/{unknown.key}"}, // unknown namespace
		{LabelName: "req", URLTemplate: "https://x/{g1"},           // stray brace
	}
	for i, cfg := range bad {
		if _, aerr := s.SetRequirementConfig(ctx, model.DefaultOrgID, "proj", "t", cfg); aerr == nil || aerr.Status != 400 {
			t.Errorf("bad config %d must 400, got %v", i, aerr)
		}
	}
	// Default-empty (G4): a fresh service has NO sources — the compat
	// GET answers the zero config (nothing extracts until a source
	// exists; the implicit 'requirement' default is an explicit global
	// source seeded only by the 00025 upgrade migration).
	s2 := newReqTestService(t)
	seedReqProject(t, s2)
	got, aerr := s2.GetRequirementConfig(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatal(aerr.Message)
	}
	if got != (model.RequirementExtractionConfig{}) {
		t.Fatalf("default-empty: want zero config, got %+v", got)
	}
	// A visible source (any plane) becomes the compat view: the FIRST
	// effective source's fields — the compat seam stays honest about
	// what extracts.
	if _, aerr := s2.CreateGlobalRequirementSource(ctx, "system", RequirementSourceInput{
		Name: "default", LabelName: "req", LinkType: "req"}); aerr != nil {
		t.Fatal(aerr.Message)
	}
	got, aerr = s2.GetRequirementConfig(ctx, model.DefaultOrgID, "proj")
	if aerr != nil {
		t.Fatal(aerr.Message)
	}
	if got.LabelName != "req" || got.LinkType != "req" || got.KeyPattern != "" {
		t.Fatalf("effective primary: %+v", got)
	}
	// Unknown project: 404 aligned with PUT (which 404s via its own
	// project check), not a defaults-200.
	if _, aerr := s2.GetRequirementConfig(ctx, model.DefaultOrgID, "ghost"); aerr == nil || aerr.Status != 404 {
		t.Fatalf("config on unknown project must 404, got %v", aerr)
	}
}

// TestRequirementDeleteCodeClaim409: deleting a requirement with live
// source='code' claims is refused (the claim lives in the test code — a
// delete would silently resurrect at the next ingest); once the claims
// are gone the delete succeeds.
func TestRequirementDeleteCodeClaim409(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	caseID := seedReqProject(t, s)
	ctx := context.Background()
	if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "t", "S001", "", "", model.RequirementActive, ""); aerr != nil {
		t.Fatal(aerr.Message)
	}
	// A live code claim (the ingest-owned tier).
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
		 SELECT id, ?, 'proj', 'code', 1, 'system' FROM requirements WHERE project_id = 'proj' AND key = 'S001'`, caseID); err != nil {
		t.Fatal(err)
	}
	aerr := s.DeleteRequirement(ctx, model.DefaultOrgID, "proj", "S001", "t")
	if aerr == nil || aerr.Status != 409 || aerr.Code != "requirement-in-code-use" {
		t.Fatalf("code-claim delete must 409 requirement-in-code-use, got %v", aerr)
	}
	if aerr.Guidance == "" {
		t.Fatalf("409 must carry guidance (how to make the delete stick)")
	}
	// Manual/import-only entities delete freely — links cascade.
	if _, err := s.db.Write.ExecContext(ctx,
		`DELETE FROM requirement_links WHERE source = 'code' AND requirement_id =
		 (SELECT id FROM requirements WHERE project_id = 'proj' AND key = 'S001')`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at, created_by)
		 SELECT id, ?, 'proj', 'manual', 1, 't' FROM requirements WHERE project_id = 'proj' AND key = 'S001'`, caseID); err != nil {
		t.Fatal(err)
	}
	if aerr := s.DeleteRequirement(ctx, model.DefaultOrgID, "proj", "S001", "t"); aerr != nil {
		t.Fatalf("manual-only delete: %v", aerr.Message)
	}
	var n int
	if err := s.db.Read.QueryRowContext(ctx, `SELECT COUNT(*) FROM requirements WHERE project_id = 'proj'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("requirement must be gone, got %d (%v)", n, err)
	}
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM requirement_links WHERE project_id = 'proj'`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("links must cascade, got %d (%v)", n, err)
	}
}

// TestRequirementMatrix: cell math over two runs and a removal.
func TestRequirementMatrix(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	caseID := seedReqProject(t, s)
	ctx := context.Background()
	if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "t", "S001", "", "", model.RequirementActive, ""); aerr != nil {
		t.Fatalf("create: %v", aerr.Message)
	}
	if _, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", "S001", "t", []string{caseID}, model.ReqLinkManual); aerr != nil {
		t.Fatalf("link: %v", aerr.Message)
	}

	// Two testruns; the case passes in run1 and fails in run2 (its in-run
	// latest result). is_latest stays 1 on both (one per run).
	for _, run := range []struct {
		id, status string
		created    int64
	}{{"l1", "passed", 100}, {"l2", "failed", 200}} {
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, 'proj', ?, 'finished', ?)`,
			run.id, run.id, run.created); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, created_at)
			 VALUES (abs(random()), ?, ?, 'proj', ?, ?, 1, ?, 1, ?)`,
			"r-"+run.id, run.id, caseID, "f.json", run.status, run.created); err != nil {
			t.Fatal(err)
		}
	}

	m, aerr := s.RequirementMatrix(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil {
		t.Fatal(aerr.Message)
	}
	if len(m.Runs) != 2 || m.Runs[0].ID != "l2" {
		t.Fatalf("runs (newest first): %+v", m.Runs)
	}
	cells := m.Cells[m.Requirements[0].ID]
	if len(cells) != 2 {
		t.Fatalf("cells: %+v", cells)
	}
	if c := cells["l1"]; c.Cases != 1 || c.Passed != 1 {
		t.Fatalf("run1 cell: %+v", c)
	}
	if c := cells["l2"]; c.Cases != 1 || c.Passed != 0 {
		t.Fatalf("run2 cell: %+v", c)
	}
	// Coverage rollup reads the MAINTAINED case plane (case_aggregates),
	// not the raw result rows — the seeded aggregate still says passed.
	if it := m.Requirements[0]; it.Cases != 1 || it.Passed != 1 || it.CoveragePct.(float64) != 100 {
		t.Fatalf("rollup: %+v", it)
	}
}

// TestRequirementMatrixCSVCoverageRoundsDown (openspec fix-rounding-csv-tui):
// the matrix CSV's coverage_pct is rounded down to its one decimal, so
// "100.0" means every linked case passed. 1,999 of 2,000 cases read 99.9,
// 1,999 of 1,999 read 100.0, and a requirement with no case stays empty.
func TestRequirementMatrixCSVCoverageRoundsDown(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	seedReqProject(t, s)
	ctx := context.Background()
	exec := func(query string) {
		t.Helper()
		if _, err := s.db.Write.ExecContext(ctx, query); err != nil {
			t.Fatal(err)
		}
	}
	for _, key := range []string{"S001", "S002", "S003"} {
		if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "t", key, "", "", model.RequirementActive, ""); aerr != nil {
			t.Fatal(aerr.Message)
		}
	}
	// 2,000 cases, the last one failed; S001 links them all, S002 the
	// 1,999 that passed.
	const seq = `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 2000) `
	exec(seq + `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		SELECT 'rc' || i, 'proj', 'hi:rc' || i, 'history-id', 'suite.rc' || i, 'rc' || i, '', 1 FROM n`)
	exec(seq + `INSERT INTO case_aggregates (case_id, project_id, current_status, last_seen)
		SELECT 'rc' || i, 'proj', CASE WHEN i = 2000 THEN 'failed' ELSE 'passed' END, 5 FROM n`)
	exec(`INSERT INTO requirement_links (requirement_id, case_id, project_id, source, created_at)
		SELECT q.id, c.id, 'proj', 'manual', 1 FROM requirements q JOIN test_cases c ON c.id LIKE 'rc%'
		WHERE q.key = 'S001' OR (q.key = 'S002' AND c.id <> 'rc2000')`)

	var buf bytes.Buffer
	if _, aerr := s.WriteRequirementMatrixCSV(ctx, &buf, model.DefaultOrgID, "proj", ListOpts{}); aerr != nil {
		t.Fatal(aerr.Message)
	}
	recs, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, rec := range recs[1:] {
		got[rec[0]] = strings.Join(rec[3:6], ",") // cases,passed,coverage_pct
	}
	for key, want := range map[string]string{
		"S001": "2000,1999,99.9",
		"S002": "1999,1999,100.0",
		"S003": "0,0,",
	} {
		if got[key] != want {
			t.Errorf("%s: cases,passed,coverage_pct = %q, want %q", key, got[key], want)
		}
	}
}

// TestRequirementMatrixBoundedCells: the per-requirement cell query is
// bounded to the SELECTED run ids (the ≤ matrixRunsCap newest columns) —
// each requirement's cells are exactly the shipped columns, never the
// whole run history.
func TestRequirementMatrixBoundedCells(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	caseID := seedReqProject(t, s)
	ctx := context.Background()
	for _, key := range []string{"S001", "S002"} {
		if _, aerr := s.CreateRequirement(ctx, model.DefaultOrgID, "proj", "t", key, "", "", model.RequirementActive, ""); aerr != nil {
			t.Fatal(aerr.Message)
		}
		if _, aerr := s.AddRequirementLinks(ctx, model.DefaultOrgID, "proj", key, "t", []string{caseID}, model.ReqLinkManual); aerr != nil {
			t.Fatal(aerr.Message)
		}
	}
	total := matrixRunsCap + 20 // more runs than the columns cap
	for i := 0; i < total; i++ {
		runID := fmt.Sprintf("l%03d", i)
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO testruns (id, project_id, title, lifecycle, created_at) VALUES (?, 'proj', ?, 'finished', ?)`,
			runID, runID, int64(i+1)); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, created_at)
			 VALUES (abs(random()), ?, ?, 'proj', ?, ?, 1, 'passed', 1, ?)`,
			"r-"+runID, runID, caseID, "f.json", int64(i+1)); err != nil {
			t.Fatal(err)
		}
	}
	m, aerr := s.RequirementMatrix(ctx, model.DefaultOrgID, "proj", ListOpts{})
	if aerr != nil {
		t.Fatal(aerr.Message)
	}
	if len(m.Runs) != matrixRunsCap {
		t.Fatalf("runs: want cap %d, got %d", matrixRunsCap, len(m.Runs))
	}
	for _, it := range m.Requirements {
		cells := m.Cells[it.ID]
		if len(cells) != matrixRunsCap {
			t.Fatalf("%s cells must be exactly the shipped columns (%d), got %d — the per-req query must not compute discarded history",
				it.Key, matrixRunsCap, len(cells))
		}
		// Newest matrixRunsCap runs shipped: every column has its cell,
		// the oldest 20 runs are absent.
		for _, r := range m.Runs {
			if c, ok := cells[r.ID]; !ok || c.Cases != 1 || c.Passed != 1 {
				t.Fatalf("%s cell for %s: %+v ok=%v", it.Key, r.ID, c, ok)
			}
		}
		if _, ok := cells["l000"]; ok {
			t.Fatalf("%s: run beyond the cap must not ship a cell", it.Key)
		}
	}
}

// TestReqSourcesPlaneOwnership: a project-plane source belongs to exactly
// one project — a PATCH or DELETE naming a DIFFERENT project is the
// honest 404 (indistinguishable from a missing id), never a
// cross-project read or a lying 200 (fix-round pin: the pre-fix UPDATE
// skipped the ownership check, matched 0 rows in its plane-guarded
// WHERE, and re-read + answered the FOREIGN row with 200).
func TestReqSourcesPlaneOwnership(t *testing.T) {
	t.Parallel()
	s := newReqTestService(t)
	ctx := context.Background()
	for _, p := range []string{"alpha", "beta"} {
		if _, err := s.db.Write.ExecContext(ctx,
			`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)`, p, p); err != nil {
			t.Fatal(err)
		}
	}
	src, aerr := s.CreateProjectRequirementSource(ctx, model.DefaultOrgID, "beta", "t", RequirementSourceInput{
		Name: "beta-source", LabelName: "req"})
	if aerr != nil {
		t.Fatal(aerr.Message)
	}

	// Cross-project PATCH → 404, an error body — never the foreign row.
	got, aerr := s.UpdateProjectRequirementSource(ctx, model.DefaultOrgID, "alpha", src.ID, "t", RequirementSourceInput{
		Name: "hijacked", LabelName: "stolen"})
	if got != nil || aerr == nil || aerr.Status != 404 {
		t.Fatalf("cross-project patch must 404 without a row, got row=%+v err=%v", got, aerr)
	}
	// Cross-project DELETE → 404 (already guarded by the DELETE's
	// RowsAffected check; pinned so it stays that way).
	if aerr := s.DeleteProjectRequirementSource(ctx, model.DefaultOrgID, "alpha", src.ID); aerr == nil || aerr.Status != 404 {
		t.Fatalf("cross-project delete must 404, got %v", aerr)
	}
	var name string
	if err := s.db.Read.QueryRowContext(ctx,
		`SELECT name FROM requirement_sources WHERE id = ?`, src.ID).Scan(&name); err != nil || name != "beta-source" {
		t.Fatalf("the foreign row must be untouched, got %q (%v)", name, err)
	}

	// The UPDATE's own RowsAffected guard: a cur deleted between the
	// load and the write matches 0 rows — 404, never the old-code path
	// of re-reading and answering a ghost (or foreign) row with 200.
	cur, err := s.getReqSourceRow(ctx, src.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx,
		`DELETE FROM requirement_sources WHERE id = ?`, src.ID); err != nil {
		t.Fatal(err)
	}
	if upd, aerr := s.updateReqSource(ctx, "beta", cur, "t", RequirementSourceInput{
		Name: "gone", LabelName: "x"}); upd != nil || aerr == nil || aerr.Status != 404 {
		t.Fatalf("stale update must 404 via RowsAffected, got row=%+v err=%v", upd, aerr)
	}

	// The hide path's FK mapping, raw-layer pin: source_id hides are
	// FK-enforced on the write pool AND isForeignKeyErrReq recognizes the
	// driver's actual error text — the guarantee the deleted-between-
	// read-and-write race maps to 404, not a 500.
	if _, err := s.db.Write.ExecContext(ctx,
		`INSERT INTO requirement_source_hides (project_id, source_id) VALUES ('beta', 'nope')`); err == nil || !isForeignKeyErrReq(err) {
		t.Fatalf("hide FK must be enforced + recognized, got %v", err)
	}
}
