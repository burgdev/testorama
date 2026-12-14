// lint_resources_z4_internal_test.go: the error-path tests of openspec
// fix-lint-resources, Z4 (internal/query's product files), design 7's
// M-R2. The linter's `rows.Err` findings and the discarded reporter are
// error-path changes, so each changed path is proven red on the before
// tree (the partial result served, the error swallowed) and green after
// (a scratch edit that removes the check turns it red again).
//
// THE SEAM: a driver wrapper on the READ pool (the query package's
// querycount_test.go connector shape, the Z1 lane's rows shape) whose
// rows, at a named step, cancel the query's context and fail with the
// context's error ("a context cancelled after the first row": database/sql
// answers that error from rows.Err), or fail with a plain driver error
// while the context stays live (where a cancelled context would fail the
// before tree's FOLLOW-UP reads too, the Z1 lane's previewRun reading).
package query

import (
	"bytes"
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/db"
	"github.com/burgdev/testorama/internal/ingest"
	"github.com/burgdev/testorama/internal/model"
	"github.com/burgdev/testorama/internal/testutil/dbtemplate"
)

// z4StepSeam names one read (a predicate on its text) and the step at
// which its rows fail; hits counts the queries it wrapped, so a test
// can tell a seam never reached from a tree that passes.
type z4StepSeam struct {
	match     func(query string) bool
	failAfter int // rows delivered untouched before the failing step
	cancel    func()
	stepErr   error // the failing step's error when cancel is nil
	hits      int
}

// z4StepRows delivers failAfter rows untouched; the step after it
// fails as the linter's "error after the loop" does. With cancel set
// the context is cancelled first and the step answers context.Canceled
// (database/sql's awaitDone closes the rows; rows.Err answers the
// context error); with stepErr the plain driver error is stored in the
// rows and answered by rows.Err, the context left live.
type z4StepRows struct {
	driver.Rows
	seam *z4StepSeam
	n    int
}

func (r *z4StepRows) Next(dest []driver.Value) error {
	if r.n >= r.seam.failAfter {
		if r.seam.cancel != nil {
			r.seam.cancel()
			return context.Canceled
		}
		return r.seam.stepErr
	}
	if err := r.Rows.Next(dest); err != nil {
		return err
	}
	r.n++
	return nil
}

// z4StepConn wraps the driver conn: QueryContext hands a matched query's
// rows to z4StepRows; every other interface goes to the inner conn.
type z4StepConn struct {
	driver.Conn
	seam *z4StepSeam
}

func (c *z4StepConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	rows, err := c.Conn.(driver.QueryerContext).QueryContext(ctx, query, args)
	if err != nil || !c.seam.match(query) {
		return rows, err
	}
	c.seam.hits++
	return &z4StepRows{Rows: rows, seam: c.seam}, nil
}

func (c *z4StepConn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	if pc, ok := c.Conn.(driver.ConnPrepareContext); ok {
		return pc.PrepareContext(ctx, query)
	}
	return c.Prepare(query)
}

func (c *z4StepConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if ec, ok := c.Conn.(driver.ExecerContext); ok {
		return ec.ExecContext(ctx, query, args)
	}
	return nil, driver.ErrSkip
}

func (c *z4StepConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if bt, ok := c.Conn.(driver.ConnBeginTx); ok {
		return bt.BeginTx(ctx, opts)
	}
	return c.Begin()
}

type z4StepDriver struct {
	inner driver.Driver
	seam  *z4StepSeam
}

func (d *z4StepDriver) Open(name string) (driver.Conn, error) {
	conn, err := d.inner.Open(name)
	if err != nil {
		return nil, err
	}
	return &z4StepConn{Conn: conn, seam: d.seam}, nil
}

// z4Service opens a migrated SQLite DB on a copy of the template the
// binary migrated once (openspec add-db-template-fixture, design 2),
// through db.Open with no Migrate; the service and the file's path
// (z4ArmRead rebuilds the read pool's DSN from it).
func z4Service(t *testing.T) (*Service, string) {
	t.Helper()
	path := dbtemplate.Copy(t, t.TempDir(), "z4.db")
	d, err := db.Open(t.Context(), "sqlite://"+path)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	s := NewService(d, ExportOptions{})
	// The reporter's log lines go to the test's buffer, never the default logger.
	s.log = slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	return s, path
}

// z4ArmRead replaces the service's read pool with one behind the seam;
// the raw pool is restored before the DB's own cleanup closes it.
func z4ArmRead(t *testing.T, s *Service, path string, seam *z4StepSeam) {
	t.Helper()
	raw := s.db.Read
	wrapped := sql.OpenDB(dsnConnector{
		drv: &z4StepDriver{inner: raw.Driver(), seam: seam},
		dsn: sqliteTestReadDSN(path),
	})
	t.Cleanup(func() { _ = wrapped.Close(); s.db.Read = raw })
	s.db.Read = wrapped
}

// z4Cancel arms a context the seam's failing step cancels.
func z4Cancel() (context.Context, context.CancelFunc) {
	return context.WithCancel(context.Background())
}

func z4Must(t *testing.T, s *Service, q string, args ...any) {
	t.Helper()
	if _, err := s.db.Write.ExecContext(context.Background(), s.db.Rebind(q), args...); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

// z4SeedRun seeds a project (once), one finished run with one case and
// one result, and the branch property (label.platform = "z4").
func z4SeedRun(t *testing.T, s *Service, project, run string) {
	t.Helper()
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1)
		ON CONFLICT(id) DO NOTHING`, project, project)
	z4Must(t, s, `INSERT INTO testruns (id, project_id, external_ref, lifecycle, verdict, finished_at, created_at, cnt_passed, cnt_total)
		VALUES (?, ?, ?, 'finished', 'passed', 1000, 1000, 1, 1)`, run, project, "ref-"+run)
	z4Must(t, s, `INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', 'z4', 'file')`, run)
	z4Must(t, s, `INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1000)`, "case-"+run, project, "sk-"+run, "fn-"+run, "n-"+run, run)
	z4Must(t, s, `INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, ?, ?, 'z4.json', 1, 'passed', ?, ?, 1000)`, "res-"+run, run, project, "case-"+run, "n-"+run, "fn-"+run)
}

func z4Want500(t *testing.T, site string, aerr *ingest.APIError) {
	t.Helper()
	if aerr == nil || aerr.Status != 500 {
		t.Fatalf("%s: want the read refused with the reporter's 500, got %+v", site, aerr)
	}
}

// TestGetTestRunDetailPropsRowsErrAborts (M-R2, R-LR-4; service.go
// GetTestRunDetailForView's properties read): a step failure after the
// first property row used to end the loop and serve the detail with the
// properties read so far. The context stays live here on purpose: a
// cancelled one fails the detail's follow-up reads on the before tree
// too, which would read as a false red.
func TestGetTestRunDetailPropsRowsErrAborts(t *testing.T) {
	s, path := z4Service(t)
	z4SeedRun(t, s, "z4p", "z4-run-1")
	z4Must(t, s, `INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('z4-run-1', 'env', 'prod', 'file')`)
	ctx := context.Background()

	// Control: both properties load.
	d, _, aerr := s.GetTestRunDetail(ctx, model.DefaultOrgID, "z4p", "z4-run-1")
	if aerr != nil || len(d.Properties) != 2 {
		t.Fatalf("control: the detail answered %+v with %d propert(y/ies), want 2", aerr, len(d.Properties))
	}

	seam := &z4StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "ORDER BY key, source") },
		failAfter: 1,
		stepErr:   errors.New("z4: the step after the first property row failed"),
	}
	z4ArmRead(t, s, path, seam)

	d, _, aerr = s.GetTestRunDetail(ctx, model.DefaultOrgID, "z4p", "z4-run-1")
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if aerr == nil {
		t.Fatalf("a properties read that failed after its first row served the detail with %d propert(y/ies) (%v), want the read refused: the partial result must not be served", len(d.Properties), d.Properties)
	}
	z4Want500(t, "detail", aerr)
}

// TestProjectsRowsErrAborts (M-R2; service.go Projects): a context
// cancelled after the first row used to return the projects read so far
// as the whole listing.
func TestProjectsRowsErrAborts(t *testing.T) {
	s, path := z4Service(t)
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4-a', 'a', 1)`)
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4-b', 'b', 1)`)
	ctx := context.Background()

	if out, aerr := s.Projects(ctx, model.DefaultOrgID, ""); aerr != nil || len(out) != 2 {
		t.Fatalf("control: Projects answered %d item(s), %+v, want 2", len(out), aerr)
	}

	cctx, cancel := z4Cancel()
	defer cancel()
	seam := &z4StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "LEFT JOIN testruns l ON l.project_id = p.id") },
		failAfter: 1,
		cancel:    cancel,
	}
	z4ArmRead(t, s, path, seam)

	out, aerr := s.Projects(cctx, model.DefaultOrgID, "")
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if aerr == nil {
		t.Fatalf("a listing cancelled after its first row returned %d project(s) (%v), want the read refused: the partial result must not be served", len(out), out)
	}
	z4Want500(t, "projects", aerr)
}

// TestSuggestValuesRowsErrAborts (M-R2; service.go suggestValues, both
// of its branches): a context cancelled after the first row used to
// return the suggestions read so far.
func TestSuggestValuesRowsErrAborts(t *testing.T) {
	cases := []struct {
		name  string
		query string
		match string
	}{
		{name: "property branch", query: "env==", match: "GROUP BY p.value ORDER BY 2 DESC LIMIT 10"},
		{name: "built-in column branch", query: "external_ref==ref", match: "CAST(l.external_ref AS TEXT) LIKE ?"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, path := z4Service(t)
			z4SeedRun(t, s, "z4p", "z4-run-1")
			z4SeedRun(t, s, "z4p", "z4-run-2")
			// Two distinct values per branch: the property (env) and the
			// built-in column (external_ref, "ref-<run>" from the seed).
			z4Must(t, s, `INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('z4-run-1', 'env', 'prod', 'file')`)
			z4Must(t, s, `INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES ('z4-run-2', 'env', 'stage', 'file')`)
			ctx := context.Background()

			if out, aerr := s.Suggest(ctx, model.DefaultOrgID, "z4p", tc.query, nil); aerr != nil || len(out) != 2 {
				t.Fatalf("control: Suggest answered %d value(s), %+v, want 2", len(out), out)
			}

			cctx, cancel := z4Cancel()
			defer cancel()
			seam := &z4StepSeam{
				match:     func(q string) bool { return strings.Contains(q, tc.match) },
				failAfter: 1,
				cancel:    cancel,
			}
			z4ArmRead(t, s, path, seam)

			out, aerr := s.Suggest(cctx, model.DefaultOrgID, "z4p", tc.query, nil)
			if seam.hits == 0 {
				t.Fatal("the seam was never reached")
			}
			if aerr == nil {
				t.Fatalf("a values read cancelled after its first row returned %d suggestion(s) (%v), want the read refused: the partial result must not be served", len(out), out)
			}
			z4Want500(t, "suggest", aerr)
		})
	}
}

// TestListFiltersRowsErrAborts (M-R2; service.go listFiltersSync): a
// context cancelled after the first row used to return the filters read
// so far as the whole list. The helper has no error channel (its query
// failure logs and answers an empty list), so the step failure takes
// the same posture: logged, never a partial list.
func TestListFiltersRowsErrAborts(t *testing.T) {
	s, path := z4Service(t)
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4p', 'z4p', 1)`)
	for _, id := range []string{"z4-f1", "z4-f2"} {
		z4Must(t, s, `INSERT INTO saved_filters (id, project_id, name, filter, scope, created_at, updated_at)
			VALUES (?, 'z4p', ?, 'lifecycle == finished', 'project', 1, 1)`, id, id)
	}
	ctx := context.Background()

	if out, aerr := s.ListFilters(ctx, model.DefaultOrgID, "z4p", &FilterViewer{}); aerr != nil || len(out) != 2 {
		t.Fatalf("control: ListFilters answered %d filter(s), %+v, want 2", len(out), out)
	}

	var logs bytes.Buffer
	s.log = slog.New(slog.NewTextHandler(&logs, nil))
	cctx, cancel := z4Cancel()
	defer cancel()
	seam := &z4StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "FROM saved_filters f WHERE") },
		failAfter: 1,
		cancel:    cancel,
	}
	z4ArmRead(t, s, path, seam)

	out, aerr := s.ListFilters(cctx, model.DefaultOrgID, "z4p", &FilterViewer{})
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if aerr != nil {
		t.Fatalf("ListFilters returned an error (%+v); its contract is an empty list", aerr)
	}
	if len(out) != 0 {
		t.Fatalf("a listing cancelled after its first row returned %d filter(s) (%v), want none: the partial result must not be served", len(out), out)
	}
	if !strings.Contains(logs.String(), "list filters") || !strings.Contains(logs.String(), context.Canceled.Error()) {
		t.Fatalf("the step failure was not logged with the query failure's own line: %q", logs.String())
	}
}

// TestWriteTestRunsCSVRowsErrAborts (M-R2; service.go WriteTestRunsCSV):
// a context cancelled after the first row used to flush the rows
// written so far and answer (n, nil), a truncated export served as
// complete. The export cap's own break is the control: unerrored, it
// still answers (cap, nil).
func TestWriteTestRunsCSVRowsErrAborts(t *testing.T) {
	s, path := z4Service(t)
	z4SeedRun(t, s, "z4p", "z4-run-1")
	z4SeedRun(t, s, "z4p", "z4-run-2")
	ctx := context.Background()

	var buf bytes.Buffer
	if n, aerr := s.WriteTestRunsCSV(ctx, &buf, model.DefaultOrgID, "z4p", ListOpts{}); aerr != nil || n != 2 {
		t.Fatalf("control: the export wrote %d row(s), %+v, want 2", n, aerr)
	}

	cctx, cancel := z4Cancel()
	defer cancel()
	seam := &z4StepSeam{
		match: func(q string) bool {
			return strings.Contains(q, "FROM testruns l WHERE") && strings.HasSuffix(q, " LIMIT ?")
		},
		failAfter: 1,
		cancel:    cancel,
	}
	z4ArmRead(t, s, path, seam)

	buf.Reset()
	n, aerr := s.WriteTestRunsCSV(cctx, &buf, model.DefaultOrgID, "z4p", ListOpts{})
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if aerr == nil {
		t.Fatalf("an export cancelled after its first row answered (%d, nil), want the read refused: the truncated CSV must not be served as complete", n)
	}
	z4Want500(t, "csv", aerr)
}

// TestGetDashboardReadErrorIs500 (M-R2; dashboards.go GetDashboard): a
// failed first step used to read as "no row" and answer the 404 of a
// missing dashboard; the read's own error answers the 500.
func TestGetDashboardReadErrorIs500(t *testing.T) {
	s, path := z4Service(t)
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4p', 'z4p', 1)`)
	z4Must(t, s, `INSERT INTO dashboards (id, org_id, project_id, scope, owner, name, position, doc, created_at, updated_at)
		VALUES ('z4-dash', ?, 'z4p', 'project', '', 'Z4', 0, '{}', 1, 1)`, model.DefaultOrgID)
	ctx := context.Background()

	if d, aerr := s.GetDashboard(ctx, model.DefaultOrgID, "z4p", "z4-dash", nil); aerr != nil || d == nil || d.ID != "z4-dash" {
		t.Fatalf("control: GetDashboard answered %+v, %+v", d, aerr)
	}
	if _, aerr := s.GetDashboard(ctx, model.DefaultOrgID, "z4p", "z4-missing", nil); aerr == nil || aerr.Status != 404 {
		t.Fatalf("control: a missing dashboard answered %+v, want 404", aerr)
	}

	seam := &z4StepSeam{
		match: func(q string) bool {
			return strings.Contains(q, "FROM dashboards WHERE project_id = ? AND id = ? AND org_id = ?")
		},
		failAfter: 0,
		stepErr:   errors.New("z4: the dashboard read's first step failed"),
	}
	z4ArmRead(t, s, path, seam)

	d, aerr := s.GetDashboard(ctx, model.DefaultOrgID, "z4p", "z4-dash", nil)
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if aerr == nil || aerr.Status != 500 {
		t.Fatalf("a dashboard read whose step failed answered %v, %+v, want the 500 of a failed read (a failed read is not a missing dashboard)", d, aerr)
	}
}

// TestGetPresetRowReadErrorIs500 (M-R2, R-LR-5; grouping_presets.go
// getPresetRow): the read's error used to be the reporter's discarded
// return value, logged, and the caller answered the 404 of a missing
// preset; the handled error reaches the caller as the 500.
func TestGetPresetRowReadErrorIs500(t *testing.T) {
	s, _ := z4Service(t)
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4p', 'z4p', 1)`)
	p, aerr := s.CreateGroupingPreset(context.Background(), model.DefaultOrgID, "z4p", "z4 preset", "dashboard", "verdict", PresetScopeProject, false, 0, nil)
	if aerr != nil || p == nil {
		t.Fatalf("seed: %+v %+v", p, aerr)
	}
	// A missing preset stays the 404.
	if _, aerr := s.UpdateGroupingPreset(context.Background(), model.DefaultOrgID, "z4p", "z4-missing", nil, nil, nil, nil, nil, nil); aerr == nil || aerr.Status != 404 {
		t.Fatalf("control: a missing preset answered %+v, want 404", aerr)
	}

	// The read fails: a cancelled context fails the row read itself.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, aerr := s.UpdateGroupingPreset(cctx, model.DefaultOrgID, "z4p", p.ID, nil, nil, nil, nil, nil, nil); aerr == nil || aerr.Status != 500 {
		t.Fatalf("a preset read that failed answered %+v, want the 500 of a failed read (a failed read is not a missing preset)", aerr)
	}
	if aerr := s.DeleteGroupingPreset(cctx, model.DefaultOrgID, "z4p", p.ID, nil); aerr == nil || aerr.Status != 500 {
		t.Fatalf("DeleteGroupingPreset: a preset read that failed answered %+v, want the 500", aerr)
	}
}

// TestImportProjectVarsRowsErrAborts (M-R2; settings.go ImportProject's
// current-vars read): a step failure after the first var row used to
// diff the document against HALF the project's vars, so an existing var
// read as an add.
func TestImportProjectVarsRowsErrAborts(t *testing.T) {
	s, path := z4Service(t)
	z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4p', 'z4p', 1)`)
	z4Must(t, s, `INSERT INTO project_vars (project_id, name, value, description, updated_at, updated_by)
		VALUES ('z4p', 'z4_v1', 'one', '', 1, 'alice')`)
	z4Must(t, s, `INSERT INTO project_vars (project_id, name, value, description, updated_at, updated_by)
		VALUES ('z4p', 'z4_v2', 'two', '', 1, 'alice')`)
	doc := &SettingsExportDoc{SchemaVersion: SettingsSchemaVersion, Plane: "project", Project: "z4p",
		Vars: []VarExport{{Name: "z4_v1", Value: "one"}, {Name: "z4_v2", Value: "two"}}}
	ctx := context.Background()

	// Control: every var reads as kept.
	diff, aerr := s.ImportProject(ctx, model.DefaultOrgID, "z4p", "bob", doc, false)
	if aerr != nil || diff.Counts["vars.add"] != 0 || diff.Counts["vars.update"] != 0 {
		t.Fatalf("control: the preview answered %+v, %+v, want no var adds or updates", diff, aerr)
	}

	seam := &z4StepSeam{
		match:     func(q string) bool { return strings.Contains(q, "FROM project_vars WHERE project_id = ?") },
		failAfter: 1,
		stepErr:   errors.New("z4: the step after the first var row failed"),
	}
	z4ArmRead(t, s, path, seam)

	diff, aerr = s.ImportProject(ctx, model.DefaultOrgID, "z4p", "bob", doc, false)
	if seam.hits == 0 {
		t.Fatal("the seam was never reached")
	}
	if aerr == nil {
		t.Fatalf("a current-vars read that failed after its first row answered the preview with counts %v, want the read refused: the diff must not be computed against a half read", diff.Counts)
	}
	z4Want500(t, "import", aerr)
}

// TestMustReadsForImportAnswerEmptyOnRowsErr (M-R2; settings.go
// mustReqSourcesForImport and mustHiddenGlobalNames): the two
// best-effort reads of the import diff answer "an empty list on error"
// (their contract); a step failure after the first row used to answer
// the rows read so far, a half read the diff took for the whole.
func TestMustReadsForImportAnswerEmptyOnRowsErr(t *testing.T) {
	const org = model.DefaultOrgID
	// z4SeedImportSources seeds two project sources and two hidden global
	// ones for 'z4p' (a hide needs its global source row).
	z4SeedImportSources := func(t *testing.T, s *Service) {
		t.Helper()
		z4Must(t, s, `INSERT INTO projects (id, name, created_at) VALUES ('z4p', 'z4p', 1)`)
		for i, name := range []string{"z4_src_a", "z4_src_b"} {
			z4Must(t, s, `INSERT INTO requirement_sources (id, org_id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, created_at, updated_at, updated_by)
				VALUES (?, ?, 'z4p', ?, 'req', '', ?, '', 1, ?, 1, 1, 'alice')`, name, org, name, name+`-(\\d+)`, i+1)
		}
		for i, name := range []string{"z4_glob_a", "z4_glob_b"} {
			z4Must(t, s, `INSERT INTO requirement_sources (id, org_id, project_id, name, label_name, link_type, key_pattern, url_template, enabled, position, created_at, updated_at, updated_by)
				VALUES (?, ?, '', ?, 'req', ?, '', '', 1, ?, 1, 1, 'alice')`, name, org, name, name+`-(\\d+)`, i+1)
			z4Must(t, s, `INSERT INTO requirement_source_hides (org_id, project_id, source_id, hidden_at, hidden_by)
				VALUES (?, 'z4p', ?, 1, 'alice')`, org, name)
		}
	}
	ctx := context.Background()

	cases := []struct {
		name  string
		match string
		read  func(s *Service) int
	}{
		{name: "requirement sources", match: "FROM requirement_sources WHERE project_id = ?", read: func(s *Service) int { return len(mustReqSourcesForImport(s, ctx, org, "z4p")) }},
		{name: "hidden global names", match: "FROM requirement_source_hides h", read: func(s *Service) int { return len(mustHiddenGlobalNames(s, ctx, org, "z4p")) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, path := z4Service(t)
			z4SeedImportSources(t, s)
			// Control: both rows load.
			if n := tc.read(s); n != 2 {
				t.Fatalf("control: the read answered %d row(s), want 2", n)
			}

			seam := &z4StepSeam{
				match:     func(q string) bool { return strings.Contains(q, tc.match) },
				failAfter: 1,
				stepErr:   errors.New("z4: the step after the first row failed"),
			}
			z4ArmRead(t, s, path, seam)
			if n := tc.read(s); seam.hits == 0 || n != 0 {
				t.Fatalf("a read that failed after its first row (seam hits %d) answered %d row(s), want the empty list of its contract: never a half read", seam.hits, n)
			}
		})
	}
}
