// Dashboard query tests (openspec add-dashboards, slice 1): document
// validation matrix, template integrity, CRUD scoping (the saved-filter
// viewer pattern), the widget-data aggregate family over seeded runs,
// and the standing-filter composition on every aggregate (a bounded
// viewer's dashboard never leaks an invisible run; resolution failures
// fail closed). DB-backed against a real migrated SQLite like the
// sibling settings/requirements tests.
package query

import (
	"github.com/burgdev/testorama/internal/model"

	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ingest"
	mh "github.com/burgdev/testorama/internal/metrics"
)

// --- fixtures ---------------------------------------------------------------------

func newDashTestService(t *testing.T) *Service {
	t.Helper()
	return newReqTestService(t)
}

func seedDashProject(t *testing.T, s *Service) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx,
		s.db.Rebind(`INSERT INTO projects (id, name, created_at) VALUES ('proj', 'proj', 1)`)); err != nil {
		t.Fatal(err)
	}
}

// dashRun seeds one finished run with explicit counters.
func dashRun(t *testing.T, s *Service, id string, created int64, c struct {
	p, f, b, sk, u, flaky, known, newF int64
}, platform string) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed run %s: %v", id, err)
		}
	}
	total := c.p + c.f + c.b + c.sk + c.u
	must(`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
		cnt_passed, cnt_failed, cnt_broken, cnt_skipped, cnt_unknown, cnt_total, cnt_flaky, cnt_known_fails, cnt_new_fails)
		VALUES (?, 'proj', ?, 'finished', ?, 'failed', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, "ref-"+id, "title-"+id, created, created, c.p, c.f, c.b, c.sk, c.u, total, c.flaky, c.known, c.newF)
	if platform != "" {
		must(`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, 'label.platform', ?, 'file')`, id, platform)
	}
}

// dashResult seeds one latest result + one label (for counts-bar over
// label kinds).
func dashResult(t *testing.T, s *Service, id, run, status, labelKind, labelValue string) {
	t.Helper()
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed result %s: %v", id, err)
		}
	}
	must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
		VALUES (?, 'proj', ?, 'full-name-hash', ?, ?, ?, 1)`, "case-"+id, "sk-"+id, "fn-"+id, "n-"+id, run)
	must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, name, full_name, created_at)
		VALUES (abs(random()), ?, ?, 'proj', ?, 'f.json', 1, ?, 1, ?, ?, 1)`, id, run, "case-"+id, status, "n-"+id, "fn-"+id)
	if labelKind != "" {
		must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), ?, ?, ?, 0)`, id, labelKind, labelValue)
	}
}

type cnt = struct {
	p, f, b, sk, u, flaky, known, newF int64
}

func sampleDoc() *DashboardDoc {
	return &DashboardDoc{Version: 1, Name: "Any", Widgets: []Widget{
		{ID: "w1", Type: WidgetVerdictTrend, GridPos: GridPos{X: 0, Y: 0, W: 6, H: 4},
			Query: WidgetQuery{Source: WidgetSourceRuns}},
	}}
}

// --- document validation ----------------------------------------------------------

func TestDashboardDocValidation(t *testing.T) {
	bad := func(t *testing.T, doc *DashboardDoc, name, wantCode string) {
		t.Helper()
		_, aerr := ValidateDashboardDoc(doc, name)
		if aerr == nil {
			t.Fatalf("doc (name %q) accepted, want %s", name, wantCode)
		}
		if aerr.Code != wantCode {
			t.Fatalf("doc (name %q): got %s (%s), want code %s", name, aerr.Code, aerr.Message, wantCode)
		}
	}

	if _, aerr := ValidateDashboardDoc(nil, "x"); aerr == nil || aerr.Code != "bad-dashboard-doc" {
		t.Fatalf("nil doc: %v", aerr)
	}
	bad(t, &DashboardDoc{Version: 2, Widgets: nil}, "n", "bad-dashboard-doc")
	bad(t, &DashboardDoc{Version: 1}, "", "bad-dashboard-name")
	bad(t, &DashboardDoc{Version: 1}, strings.Repeat("x", 129), "bad-dashboard-name")

	base := Widget{ID: "w1", Type: WidgetKpi, GridPos: GridPos{X: 0, Y: 0, W: 3, H: 2}, Query: WidgetQuery{Source: WidgetSourceRuns}}
	mk := func(mutate func(*Widget)) *DashboardDoc {
		w := base
		if mutate != nil {
			mutate(&w)
		}
		return &DashboardDoc{Version: 1, Widgets: []Widget{w}}
	}

	bad(t, mk(func(w *Widget) { w.ID = "" }), "n", "bad-widget")
	bad(t, mk(func(w *Widget) { w.ID = "w x" }), "n", "bad-widget")
	bad(t, mk(func(w *Widget) { w.Type = "sparkline" }), "n", "bad-widget-type")
	bad(t, mk(func(w *Widget) { w.GridPos = GridPos{X: 0, Y: 0, W: 13, H: 2} }), "n", "bad-grid-pos")
	bad(t, mk(func(w *Widget) { w.GridPos = GridPos{X: 11, Y: 0, W: 3, H: 2} }), "n", "bad-grid-pos") // 11+3 > 12
	bad(t, mk(func(w *Widget) { w.GridPos = GridPos{X: 0, Y: -1, W: 3, H: 2} }), "n", "bad-grid-pos")
	bad(t, mk(func(w *Widget) { w.GridPos = GridPos{X: 0, Y: 0, W: 3, H: 0} }), "n", "bad-grid-pos")
	bad(t, mk(func(w *Widget) { w.Query.Filters = "start ==" }), "n", "bad-widget-filter") // RSQL validated at save
	bad(t, mk(func(w *Widget) {
		w.Type = WidgetMetricLine
		w.Query = WidgetQuery{Source: WidgetSourceMetric, Metric: "duration", Filters: "lifecycle == finished"}
	}), "n", "bad-widget-query") // metric sources take dims, not RSQL
	bad(t, mk(func(w *Widget) {
		w.Type = WidgetMetricLine
		w.Query = WidgetQuery{Source: WidgetSourceMetric}
	}), "n", "bad-widget-query") // metric-line needs a name
	bad(t, mk(func(w *Widget) {
		w.Type = WidgetCountsBar
		w.Query = WidgetQuery{Source: WidgetSourceRuns}
	}), "n", "bad-widget-query") // counts-bar needs groupBy
	bad(t, mk(func(w *Widget) { w.Query.Metric = "vibes" }), "n", "bad-widget-query")          // kpi vocabulary
	bad(t, mk(func(w *Widget) { w.Query.GroupBy = "_heartbeat_at" }), "n", "bad-widget-query") // internal keys hidden
	bad(t, mk(func(w *Widget) { w.Query.Window.From, w.Query.Window.To = 99, 5 }), "n", "bad-widget-window")
	bad(t, mk(func(w *Widget) { w.Query.Window.Limit = 500 }), "n", "bad-widget-window")

	// duplicate ids
	dup := &DashboardDoc{Version: 1, Widgets: []Widget{base, base}}
	bad(t, dup, "n", "bad-widget")

	// too many widgets
	many := &DashboardDoc{Version: 1}
	for i := 0; i <= MaxDashboardWidgets; i++ {
		w := base
		w.ID = "w" + strings.Repeat("0", 2) + string(rune('a'+i%26))
		many.Widgets = append(many.Widgets, w)
	}
	bad(t, many, "n", "bad-dashboard-doc")

	// normalization: source + kpi defaults filled, name mirrored, trims
	norm, aerr := ValidateDashboardDoc(&DashboardDoc{Version: 1, Name: " padded ", Widgets: []Widget{
		{ID: " w1 ", Type: WidgetKpi, GridPos: GridPos{X: 0, Y: 0, W: 3, H: 2}},
	}}, "menu name")
	if aerr != nil {
		t.Fatalf("normalize: %v", aerr)
	}
	if norm.Name != "menu name" || norm.Widgets[0].ID != "w1" {
		t.Fatalf("normalize trims: %+v", norm)
	}
	if norm.Widgets[0].Query.Source != WidgetSourceRuns || norm.Widgets[0].Query.Metric != "pass_rate" {
		t.Fatalf("normalize defaults: %+v", norm.Widgets[0].Query)
	}
}

// TestDashboardTemplatesValidate pins the shipped defaults: every
// template doc passes the same validation a saved doc passes, keys are
// unique, and the served copies never share state with the constants.
func TestDashboardTemplatesValidate(t *testing.T) {
	ts := DashboardTemplates()
	if len(ts) != 3 {
		t.Fatalf("want 3 templates, got %d", len(ts))
	}
	seen := map[string]bool{}
	for _, tpl := range ts {
		if seen[tpl.Key] {
			t.Fatalf("duplicate template key %s", tpl.Key)
		}
		seen[tpl.Key] = true
		if _, aerr := ValidateDashboardDoc(&tpl.Doc, tpl.Doc.Name); aerr != nil {
			t.Fatalf("template %s does not validate: %v", tpl.Key, aerr)
		}
		if len(tpl.Doc.Widgets) == 0 {
			t.Fatalf("template %s has no widgets", tpl.Key)
		}
		// copies are deep: mutating one must not leak into the next read
		tpl.Doc.Widgets[0].ID = "mutated"
	}
	for _, tpl := range DashboardTemplates() {
		if tpl.Doc.Widgets[0].ID == "mutated" {
			t.Fatalf("template %s leaked a mutation", tpl.Key)
		}
	}
}

// --- CRUD + scoping ----------------------------------------------------------------

func TestDashboardCRUDScoping(t *testing.T) {
	s := newDashTestService(t)
	seedDashProject(t, s)
	ctx := context.Background()

	editor := &DashboardViewer{Actor: "user:dev"}
	maint := &DashboardViewer{Actor: "user:boss", SharedWrite: true}
	admin := &DashboardViewer{Actor: "admin", Admin: true}

	// maintainer ships a project dashboard
	shared, aerr := s.CreateDashboard(ctx, model.DefaultOrgID, "proj", maint, "Team board", DashboardScopeProject, 0, sampleDoc())
	if aerr != nil {
		t.Fatalf("maintainer project create: %v", aerr)
	}
	// editor: personal OK, project refused
	mine, aerr := s.CreateDashboard(ctx, model.DefaultOrgID, "proj", editor, "My board", DashboardScopePersonal, 1, sampleDoc())
	if aerr != nil {
		t.Fatalf("editor personal create: %v", aerr)
	}
	if _, aerr := s.CreateDashboard(ctx, model.DefaultOrgID, "proj", editor, "Nope", DashboardScopeProject, 0, sampleDoc()); aerr == nil || aerr.Code != "dashboard-scope-forbidden" {
		t.Fatalf("editor project create: %v", aerr)
	}
	// default scope is personal
	implicit, aerr := s.CreateDashboard(ctx, model.DefaultOrgID, "proj", editor, "Implicit", "", 0, sampleDoc())
	if aerr != nil || implicit.Scope != DashboardScopePersonal || implicit.Owner != "user:dev" {
		t.Fatalf("implicit scope: %+v %v", implicit, aerr)
	}

	// reads: editor sees project + own personal, never the other editor's
	other := &DashboardViewer{Actor: "user:other"}
	if _, aerr := s.CreateDashboard(ctx, model.DefaultOrgID, "proj", other, "Other board", DashboardScopePersonal, 0, sampleDoc()); aerr != nil {
		t.Fatalf("other personal create: %v", aerr)
	}
	list, aerr := s.ListDashboards(ctx, model.DefaultOrgID, "proj", editor)
	if aerr != nil {
		t.Fatalf("list: %v", aerr)
	}
	names := map[string]bool{}
	for _, d := range list {
		names[d.Name] = true
	}
	if !names["Team board"] || !names["My board"] || !names["Implicit"] || names["Other board"] {
		t.Fatalf("editor list scoping: %v", names)
	}
	// a maintainer (no admin) still does not see others' personal rows
	mlist, _ := s.ListDashboards(ctx, model.DefaultOrgID, "proj", maint)
	for _, d := range mlist {
		if d.Name == "Other board" {
			t.Fatal("maintainer sees another user's personal dashboard")
		}
	}
	// admin sees everything
	alist, _ := s.ListDashboards(ctx, model.DefaultOrgID, "proj", admin)
	if len(alist) != 4 {
		t.Fatalf("admin list: %d rows, want 4", len(alist))
	}

	// direct read of a missing row is a 404
	if _, aerr := s.GetDashboard(ctx, model.DefaultOrgID, "proj", "whatever", editor); aerr == nil || aerr.Code != "dashboard-not-found" {
		t.Fatalf("missing dashboard: %v", aerr)
	}
	otherID := ""
	if l, _ := s.ListDashboards(ctx, model.DefaultOrgID, "proj", admin); true {
		for _, d := range l {
			if d.Name == "Other board" {
				otherID = d.ID
			}
		}
	}
	if _, aerr := s.GetDashboard(ctx, model.DefaultOrgID, "proj", otherID, editor); aerr == nil || aerr.Code != "dashboard-not-found" {
		t.Fatalf("foreign personal read: %v", aerr)
	}

	// edits: owner edits own; editor cannot edit the project board
	_, aerr = s.UpdateDashboard(ctx, model.DefaultOrgID, "proj", mine.ID, editor, strPtr("My board 2"), nil, nil, sampleDoc())
	if aerr != nil {
		t.Fatalf("owner edit: %v", aerr)
	}
	if _, aerr := s.UpdateDashboard(ctx, model.DefaultOrgID, "proj", shared.ID, editor, strPtr("hijack"), nil, nil, sampleDoc()); aerr == nil || aerr.Code != "dashboard-forbidden" {
		t.Fatalf("editor project edit: %v", aerr)
	}
	// maintainer edits the project board
	if _, aerr := s.UpdateDashboard(ctx, model.DefaultOrgID, "proj", shared.ID, maint, strPtr("Team board v2"), nil, nil, sampleDoc()); aerr != nil {
		t.Fatalf("maintainer project edit: %v", aerr)
	}
	// editor re-scoping own personal to project: refused
	if _, aerr := s.UpdateDashboard(ctx, model.DefaultOrgID, "proj", mine.ID, editor, nil, strPtr(DashboardScopeProject), nil, sampleDoc()); aerr == nil || aerr.Code != "dashboard-scope-forbidden" {
		t.Fatalf("editor re-scope: %v", aerr)
	}
	// a maintainer cannot even READ another user's personal row — the
	// promote path is the OWNER who is also a maintainer (maintainer
	// creates a personal scratch board, then promotes it)
	scratch, aerr := s.CreateDashboard(ctx, model.DefaultOrgID, "proj", maint, "Boss scratch", DashboardScopePersonal, 0, sampleDoc())
	if aerr != nil {
		t.Fatalf("maintainer personal scratch: %v", aerr)
	}
	promoted, aerr := s.UpdateDashboard(ctx, model.DefaultOrgID, "proj", scratch.ID, maint, nil, strPtr(DashboardScopeProject), nil, sampleDoc())
	if aerr != nil {
		t.Fatalf("owner-maintainer promote: %v", aerr)
	}
	if promoted.Scope != DashboardScopeProject || promoted.Owner != "user:boss" {
		t.Fatalf("promoted row: %+v", promoted)
	}
	// once project-scoped, the (non-maintainer) editor still cannot edit it
	if _, aerr := s.UpdateDashboard(ctx, model.DefaultOrgID, "proj", promoted.ID, editor, strPtr("hijack"), nil, nil, sampleDoc()); aerr == nil || aerr.Code != "dashboard-forbidden" {
		t.Fatalf("editor edit of promoted board: %v", aerr)
	}

	// delete: owner deletes own; editor cannot delete the project board
	if aerr := s.DeleteDashboard(ctx, model.DefaultOrgID, "proj", implicit.ID, editor); aerr != nil {
		t.Fatalf("owner delete: %v", aerr)
	}
	if aerr := s.DeleteDashboard(ctx, model.DefaultOrgID, "proj", promoted.ID, editor); aerr == nil || aerr.Code != "dashboard-forbidden" {
		t.Fatalf("editor project delete: %v", aerr)
	}
	if aerr := s.DeleteDashboard(ctx, model.DefaultOrgID, "proj", shared.ID, maint); aerr != nil {
		t.Fatalf("maintainer delete: %v", aerr)
	}

	// events landed in the outbox (SSE broadcast source)
	var events int
	if err := s.db.Read.QueryRowContext(ctx, s.db.Rebind(
		`SELECT COUNT(*) FROM event_outbox WHERE event_type LIKE 'dashboard.%'`)).Scan(&events); err != nil {
		t.Fatal(err)
	}
	if events == 0 {
		t.Fatal("no dashboard.* outbox events written")
	}

	// unknown project 404s
	if _, aerr := s.ListDashboards(ctx, model.DefaultOrgID, "nope", editor); aerr == nil || aerr.Code != "project-not-found" {
		t.Fatalf("unknown project: %v", aerr)
	}
}

// --- widget-data aggregates ---------------------------------------------------------

func seedDashRuns(t *testing.T, s *Service) {
	t.Helper()
	seedDashProject(t, s)
	dashRun(t, s, "r-old", 1000, cnt{p: 8, f: 1, b: 1, known: 1, newF: 1, flaky: 1}, "im910")
	dashRun(t, s, "r-new", 2000, cnt{p: 6, f: 2, b: 0, sk: 2, known: 0, newF: 2, flaky: 3}, "elara")
	dashResult(t, s, "res-1", "r-old", "failed", "severity", "critical")
	dashResult(t, s, "res-2", "r-old", "passed", "severity", "minor")
	dashResult(t, s, "res-3", "r-new", "passed", "severity", "minor")
}

func TestWidgetDataAggregates(t *testing.T) {
	s := newDashTestService(t)
	seedDashRuns(t, s)
	ctx := context.Background()

	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "trend", Type: WidgetVerdictTrend, Query: WidgetQuery{Source: WidgetSourceRuns, Window: WidgetWindow{Limit: 10}}},
		{Ref: "pie", Type: WidgetVerdictPie, Query: WidgetQuery{Source: WidgetSourceRuns}},
		{Ref: "kpi", Type: WidgetKpi, Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "pass_rate"}},
		{Ref: "newf", Type: WidgetKpi, Query: WidgetQuery{Source: WidgetSourceRuns, Metric: "new_fails"}},
		{Ref: "quality", Type: WidgetQualityStack, Query: WidgetQuery{Source: WidgetSourceRuns}},
		{Ref: "byverdict", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "verdict"}},
		{Ref: "byplatform", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform"}},
		{Ref: "byseverity", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceResults, GroupBy: "severity"}},
	})
	if aerr != nil {
		t.Fatalf("widget data: %v", aerr)
	}
	byRef := map[string]WidgetDataResult{}
	for _, r := range res {
		byRef[r.Ref] = r
		if r.Error != nil {
			t.Fatalf("%s errored: %s %s", r.Ref, r.Error.Code, r.Error.Message)
		}
	}

	trend, ok := byRef["trend"].Data.([]TrendPoint)
	if !ok || len(trend) != 2 {
		t.Fatalf("trend shape: %T", byRef["trend"].Data)
	}
	if trend[0].TestRunID != "r-old" || trend[1].TestRunID != "r-new" {
		t.Fatalf("trend order (want oldest first): %+v", trend)
	}
	if trend[1].Counts.Passed != 6 || trend[1].Counts.Total != 10 {
		t.Fatalf("trend counts: %+v", trend[1].Counts)
	}

	pie, ok := byRef["pie"].Data.(LatestRun)
	if !ok || pie.TestRunID != "r-new" {
		t.Fatalf("pie latest run: %+v", byRef["pie"].Data)
	}

	kpi, ok := byRef["kpi"].Data.(KpiValue)
	if !ok || kpi.Unit != "ratio" {
		t.Fatalf("kpi shape: %+v", byRef["kpi"].Data)
	}
	// latest run r-new: 6 passed of 10 total
	if kpi.Value < 0.599 || kpi.Value > 0.601 {
		t.Fatalf("kpi pass_rate: %v", kpi.Value)
	}
	newf := byRef["newf"].Data.(KpiValue)
	if newf.Value != 2 || newf.Unit != "count" {
		t.Fatalf("kpi new_fails: %+v", newf)
	}

	quality, ok := byRef["quality"].Data.([]QualityPoint)
	if !ok || len(quality) != 2 || quality[1].KnownFails != 0 || quality[1].NewFails != 2 || quality[1].Flaky != 3 {
		t.Fatalf("quality: %+v", byRef["quality"].Data)
	}

	byverdict := byRef["byverdict"].Data.(*CountsBarData)
	if byverdict.Source != WidgetSourceRuns || len(byverdict.Buckets) == 0 {
		t.Fatalf("byverdict: %+v", byverdict)
	}
	// both seeded runs present as failed (coarse verdict failed)
	var runs int64
	for _, b := range byverdict.Buckets {
		runs += b.TestRuns
	}
	if runs != 2 {
		t.Fatalf("byverdict total runs: %d", runs)
	}

	byplatform := byRef["byplatform"].Data.(*CountsBarData)
	if len(byplatform.Buckets) != 2 {
		t.Fatalf("byplatform buckets: %+v", byplatform.Buckets)
	}

	byseverity := byRef["byseverity"].Data.(*CountsBarData)
	if byseverity.Source != WidgetSourceResults || len(byseverity.Buckets) != 2 {
		t.Fatalf("byseverity: %+v", byseverity.Buckets)
	}
	for _, b := range byseverity.Buckets {
		switch b.Key {
		case "critical":
			if b.Results != 1 || b.Counts.Failed != 1 {
				t.Fatalf("severity critical: %+v", b)
			}
		case "minor":
			if b.Results != 2 || b.Counts.Passed != 2 {
				t.Fatalf("severity minor: %+v", b)
			}
		}
	}

	// widget RSQL composes (the filter narrows the population)
	res, aerr = s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "only-im910", Type: WidgetVerdictTrend, Query: WidgetQuery{Source: WidgetSourceRuns, Filters: "label.platform == im910"}},
	})
	if aerr != nil {
		t.Fatalf("filtered: %v", aerr)
	}
	tr := res[0].Data.([]TrendPoint)
	if len(tr) != 1 || tr[0].TestRunID != "r-old" {
		t.Fatalf("filtered trend: %+v", tr)
	}

	// per-item errors: unknown type + unknown label kind answer their own
	// error; good queries in the same batch still succeed
	res, aerr = s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "bad-type", Type: "sparkline"},
		{Ref: "bad-kind", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceResults, GroupBy: "nosuchkind"}},
		{Ref: "ok", Type: WidgetKpi, Query: WidgetQuery{}},
	})
	if aerr != nil {
		t.Fatalf("mixed batch: %v", aerr)
	}
	if res[0].Error == nil || res[0].Error.Code != "bad-widget-type" {
		t.Fatalf("bad type: %+v", res[0])
	}
	if res[1].Error == nil || res[1].Error.Code != "bad-widget-group-by" {
		t.Fatalf("bad kind: %+v", res[1])
	}
	if res[2].Error != nil || res[2].Data.(KpiValue).Kpi != "pass_rate" {
		t.Fatalf("good sibling: %+v", res[2])
	}

	// batch guards
	if _, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", nil); aerr == nil || aerr.Code != "bad-widget-data" {
		t.Fatalf("empty batch: %v", aerr)
	}
	tooMany := make([]WidgetDataQuery, MaxWidgetDataBatch+1)
	for i := range tooMany {
		tooMany[i] = WidgetDataQuery{Type: WidgetKpi}
	}
	if _, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", tooMany); aerr == nil || aerr.Code != "bad-widget-data" {
		t.Fatalf("batch cap: %v", aerr)
	}
}

// TestWidgetDataMetricLine: the metric widget rides the metric series
// surface with the caller's boundary on its run gate.
func TestWidgetDataMetricLine(t *testing.T) {
	s := newDashTestService(t)
	seedDashRuns(t, s)
	ctx := context.Background()
	seed := func(id, run string, val float64, at int64) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
				name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at, scope)
			VALUES (abs(random()), ?, 'proj', ?, 'r', 'c', '', 'duration', 'ms', 'number', ?, '', ?, '{}', '{}', 0, 0, 1, 'case')`),
			id, run, val, at); err != nil {
			t.Fatalf("seed metric %s: %v", id, err)
		}
	}
	seed("m1", "r-old", 10.0, 1500)
	seed("m2", "r-new", 20.0, 2500)

	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "line", Type: WidgetMetricLine, Query: WidgetQuery{Source: WidgetSourceMetric, Metric: "duration"}},
	})
	if aerr != nil {
		t.Fatalf("metric line: %v", aerr)
	}
	if res[0].Error != nil {
		t.Fatalf("metric line errored: %s", res[0].Error.Message)
	}
	sr := res[0].Data.(*mh.SeriesResult)
	if sr.Metric.Name != "duration" || sr.Total != 2 {
		t.Fatalf("series: %+v", sr.Metric)
	}

	// an unknown metric answers an EMPTY series (the metric surface's own
	// posture — no points in this project), not a batch failure
	res, aerr = s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "x", Type: WidgetMetricLine, Query: WidgetQuery{Source: WidgetSourceMetric, Metric: "nosuch"}},
	})
	if aerr != nil {
		t.Fatalf("unknown metric batch: %v", aerr)
	}
	if res[0].Error != nil {
		t.Fatalf("unknown metric errored: %s", res[0].Error.Message)
	}
	if sr := res[0].Data.(*mh.SeriesResult); sr.Total != 0 {
		t.Fatalf("unknown metric total: %d", sr.Total)
	}
}

// --- standing-filter composition ----------------------------------------------------

func TestWidgetDataVisibility(t *testing.T) {
	s := newDashTestService(t)
	seedDashRuns(t, s)
	ctx := context.Background()

	// boundary: only im910 runs are visible (the itVisEnv predicate)
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) {
		return NewVisibility([]StandingPredicate{{Source: "user", Predicate: "label.platform == im910"}})
	}
	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "trend", Type: WidgetVerdictTrend, Query: WidgetQuery{}},
		{Ref: "kpi", Type: WidgetKpi, Query: WidgetQuery{Metric: "new_fails"}},
		{Ref: "byplat", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform"}},
		{Ref: "bysev", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceResults, GroupBy: "severity"}},
	})
	if aerr != nil {
		t.Fatalf("bounded widget data: %v", aerr)
	}
	trend := res[0].Data.([]TrendPoint)
	if len(trend) != 1 || trend[0].TestRunID != "r-old" {
		t.Fatalf("bounded trend leaks: %+v", trend)
	}
	kpi := res[1].Data.(KpiValue)
	if kpi.TestRunID != "r-old" || kpi.Value != 1 {
		t.Fatalf("bounded kpi: %+v", kpi)
	}
	bp := res[2].Data.(*CountsBarData)
	for _, b := range bp.Buckets {
		if b.Key == "elara" {
			t.Fatalf("bounded counts-bar leaks the elara bucket: %+v", b)
		}
	}
	// results-source: only the im910 run's results group
	bs := res[3].Data.(*CountsBarData)
	var results int64
	for _, b := range bs.Buckets {
		results += b.Results
	}
	if results != 2 {
		t.Fatalf("bounded severity results: %d (want r-old's 2)", results)
	}

	// a widget filter cannot WIDEN the boundary (AND composition)
	res, aerr = s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "widen", Type: WidgetVerdictTrend, Query: WidgetQuery{Filters: "label.platform != im910"}},
	})
	if aerr != nil {
		t.Fatalf("widen attempt: %v", aerr)
	}
	if pts := res[0].Data.([]TrendPoint); len(pts) != 0 {
		t.Fatalf("boundary widened by widget filter: %+v", pts)
	}

	// metric-line rides the boundary through the run gate
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO metric_rows (rid, id, project_id, testrun_id, result_id, case_id, attachment,
			name, unit, type, value_num, value_str, captured_at, dims_json, identity_json, dense, quarantine, created_at, scope)
		VALUES (abs(random()), 'm-elara', 'proj', 'r-new', 'r', 'c', '', 'duration', 'ms', 'number', 99, '', 2500, '{}', '{}', 0, 0, 1, 'case')`)); err != nil {
		t.Fatal(err)
	}
	res, aerr = s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "line", Type: WidgetMetricLine, Query: WidgetQuery{Source: WidgetSourceMetric, Metric: "duration"}},
	})
	if aerr != nil {
		t.Fatalf("bounded metric line: %v", aerr)
	}
	if sr := res[0].Data.(*mh.SeriesResult); sr.Total != 0 {
		t.Fatalf("bounded metric series leaked r-new points: total %d", sr.Total)
	}

	// a broken boundary fails CLOSED: the read refuses (500 class), never
	// degrades to unbounded widgets
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) {
		return nil, &ingest.APIError{Status: 500, Code: "visibility-unavailable"}
	}
	if _, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{{Type: WidgetKpi}}); aerr == nil || aerr.Status != 500 {
		t.Fatalf("fail-closed: %v", aerr)
	}
	// a stored predicate that no longer parses: visibility-invalid, closed
	s.Standing = func(ctx context.Context, project string) (*Visibility, error) {
		return NewVisibility([]StandingPredicate{{Source: "user", Predicate: "start =="}})
	}
	if _, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{{Type: WidgetKpi}}); aerr == nil || aerr.Status != 500 {
		t.Fatalf("invalid boundary: %v", aerr)
	}
}

// TestDashboardWidgetOptionFunctionSafety — run-6 defense in depth
// (stored-option tooltip HTML injection): the raw ECharts option a
// project-settings author stores on a shared widget carries the SAME
// JSON-safe subset metric prefs are held to. Eval-ish strings (a
// formatter that would run as code or smuggle script), prototype
// keys and non-object roots are refused at SAVE; benign presentation
// options pass untouched.
func TestDashboardWidgetOptionFunctionSafety(t *testing.T) {
	base := func(opt string) *DashboardDoc {
		return &DashboardDoc{Version: 1, Name: "n", Widgets: []Widget{{
			ID: "w1", Type: WidgetVerdictTrend, GridPos: GridPos{X: 0, Y: 0, W: 6, H: 4},
			Query:  WidgetQuery{Source: WidgetSourceRuns},
			Option: json.RawMessage(opt),
		}}}
	}
	for _, hostile := range []string{
		// callback-as-string, eval-ish content, javascript: URIs …
		`{"tooltip":{"formatter":"function(p){return p.value}"}}`,
		`{"series":[{"label":{"formatter":"v => v + 1"}}]}`,
		`{"graphic":{"text":"javascript:alert(1)"}}`,
		// …prototype-polluting keys, and non-object roots.
		`{"__proto__":{"polluted":true}}`,
		`{"a":{"constructor":{"x":1}}}`,
		`[1,2,3]`,
		`"just a string"`,
	} {
		_, aerr := ValidateDashboardDoc(base(hostile), "n")
		if aerr == nil {
			t.Fatalf("hostile option accepted: %s", hostile)
		}
		if aerr.Code != "bad-widget-option" {
			t.Fatalf("hostile option %s: code %s (%s), want bad-widget-option", hostile, aerr.Code, aerr.Message)
		}
	}
	for _, benign := range []string{
		`{}`,
		// JSON null = unset (the raw 4 bytes round-trip an absent field —
		// historically legal, fix round: must keep saving).
		`null`,
		`{"tooltip":{"renderMode":"richText","confine":true}}`,
		`{"series":[{"stack":"verdicts"}],"grid":{"left":40}}`,
		`{"color":["#046c73","#ef4444"]}`,
		// A plain-HTML tooltip formatter string is DATA, not code (no
		// eval-ish tokens): the save gate passes it — the render-path
		// hardening (richText + confine, the web spec's stored-PoC test)
		// is what keeps it out of the ECharts HTML sink.
		`{"tooltip":{"formatter":"<img src=x onerror=alert(1)>"}}`,
	} {
		if _, aerr := ValidateDashboardDoc(base(benign), "n"); aerr != nil {
			t.Fatalf("benign option %s refused: %v", benign, aerr)
		}
	}
}
