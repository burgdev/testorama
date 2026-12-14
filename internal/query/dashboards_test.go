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
	"fmt"
	"strings"
	"testing"

	"github.com/burgdev/testorama/internal/ids"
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
func dashRun(t *testing.T, s *Service, id string, created int64, c cnt, platform string) {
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
	t.Parallel()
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
	bad(t, &DashboardDoc{Version: 3, Widgets: nil}, "n", "bad-dashboard-doc") // only 1|2
	bad(t, &DashboardDoc{Version: 0}, "n", "bad-dashboard-doc")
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

// TestDashboardDocV2 (add-dashboard-refactoring §3.1/§4, slice C): the
// 24-column bounds, the v1→v2 migration at save, the filter-layer
// validation, and the display/ignore opt-out enums.
func TestDashboardDocV2(t *testing.T) {
	t.Parallel()
	base := Widget{ID: "w1", Type: WidgetKpi, GridPos: GridPos{X: 0, Y: 0, W: 6, H: 4},
		Query: WidgetQuery{Source: WidgetSourceRuns}}
	mk := func(mutate func(*Widget)) *DashboardDoc {
		w := base
		if mutate != nil {
			mutate(&w)
		}
		return &DashboardDoc{Version: DashboardDocVersion, Widgets: []Widget{w}}
	}
	bad := func(doc *DashboardDoc, wantCode string) {
		t.Helper()
		_, aerr := ValidateDashboardDoc(doc, "n")
		if aerr == nil {
			t.Fatalf("doc accepted, want %s", wantCode)
		}
		if aerr.Code != wantCode {
			t.Fatalf("got %s (%s), want %s", aerr.Code, aerr.Message, wantCode)
		}
	}

	// the 24-column bounds (x ∈ [0,24), w ∈ [1,24], x+w ≤ 24, h ≤ 44)
	bad(mk(func(w *Widget) { w.GridPos = GridPos{X: 24, Y: 0, W: 4, H: 4} }), "bad-grid-pos")
	bad(mk(func(w *Widget) { w.GridPos = GridPos{X: 0, Y: 0, W: 25, H: 4} }), "bad-grid-pos")
	bad(mk(func(w *Widget) { w.GridPos = GridPos{X: 20, Y: 0, W: 6, H: 4} }), "bad-grid-pos") // 20+6 > 24
	bad(mk(func(w *Widget) { w.GridPos = GridPos{X: 0, Y: 0, W: 6, H: MaxWidgetH + 1} }), "bad-grid-pos")
	// x=23 with w=1 is the last legal column
	norm, aerr := ValidateDashboardDoc(mk(func(w *Widget) { w.GridPos = GridPos{X: 23, Y: 0, W: 1, H: 2} }), "n")
	if aerr != nil {
		t.Fatalf("edge column rejected: %v", aerr)
	}
	if norm.Version != DashboardDocVersion || norm.Widgets[0].GridPos.X != 23 {
		t.Fatalf("edge column: %+v", norm)
	}

	// v1 saves: accepted, migrated to v2 (x*2, w*2, y/h rounded, h≥2)
	v1 := &DashboardDoc{Version: DashboardDocVersionV1, Widgets: []Widget{
		{ID: "a", Type: WidgetVerdictTrend, GridPos: GridPos{X: 1, Y: 2, W: 6, H: 3},
			Query: WidgetQuery{Source: WidgetSourceRuns}},
	}}
	mig, aerr := ValidateDashboardDoc(v1, "legacy")
	if aerr != nil {
		t.Fatalf("v1 save rejected: %v", aerr)
	}
	if mig.Version != DashboardDocVersion {
		t.Fatalf("v1 not migrated: version %d", mig.Version)
	}
	gp := mig.Widgets[0].GridPos
	if gp.X != 2 || gp.W != 12 || gp.Y != 3 || gp.H != 5 { // 2*84/52=3.23→3, 3*84/52=4.85→5
		t.Fatalf("v1 migration geometry: %+v", gp)
	}
	// v1 bounds still enforced BEFORE migration (the old error surface)
	badV1 := &DashboardDoc{Version: DashboardDocVersionV1, Widgets: []Widget{
		{ID: "a", Type: WidgetKpi, GridPos: GridPos{X: 0, Y: 0, W: 13, H: 2}, Query: WidgetQuery{Source: WidgetSourceRuns}},
	}}
	bad(badV1, "bad-grid-pos")

	// the filter layers (§4): pinned parses, vars ≤ 6 with shaped keys,
	// time preset/range
	doc := mk(nil)
	doc.Filters = &DashboardFilters{Pinned: "verdict == "} // unparsable
	bad(doc, "bad-dashboard-filters")
	doc.Filters = &DashboardFilters{Pinned: "lifecycle==finished;verdict==failed"}
	if _, aerr := ValidateDashboardDoc(doc, "n"); aerr != nil {
		t.Fatalf("valid pinned rejected: %v", aerr)
	}
	doc.Filters = &DashboardFilters{Vars: make([]DashboardFilterVar, MaxDashboardVars+1)}
	bad(doc, "bad-dashboard-filters")
	doc.Filters = &DashboardFilters{Vars: []DashboardFilterVar{{Key: "_internal"}}}
	bad(doc, "bad-dashboard-filters")
	doc.Filters = &DashboardFilters{Vars: []DashboardFilterVar{{Key: "label.platform"}, {Key: "label.platform"}}}
	bad(doc, "bad-dashboard-filters") // duplicate key
	doc.Filters = &DashboardFilters{Vars: []DashboardFilterVar{{Key: "label.platform", Label: "Platform", Default: "im910", Multi: true}}}
	if _, aerr := ValidateDashboardDoc(doc, "n"); aerr != nil {
		t.Fatalf("valid var rejected: %v", aerr)
	}
	doc.Filters = &DashboardFilters{Time: &DashboardTimeRange{Preset: "13mo"}}
	bad(doc, "bad-dashboard-filters")
	doc.Filters = &DashboardFilters{Time: &DashboardTimeRange{From: 99, To: 5}}
	bad(doc, "bad-dashboard-filters")
	doc.Filters = &DashboardFilters{Time: &DashboardTimeRange{Preset: "30d"}}
	if _, aerr := ValidateDashboardDoc(doc, "n"); aerr != nil {
		t.Fatalf("valid time preset rejected: %v", aerr)
	}

	// display enums + the opt-out subset
	doc = mk(func(w *Widget) { w.Display = &WidgetDisplay{XLabels: "diagonal"} })
	bad(doc, "bad-widget-display")
	doc = mk(func(w *Widget) { w.Display = &WidgetDisplay{XLabels: "angled", RunLabel: "title+date", Legend: "hide"} })
	if _, aerr := ValidateDashboardDoc(doc, "n"); aerr != nil {
		t.Fatalf("valid display rejected: %v", aerr)
	}
	doc = mk(func(w *Widget) { w.Query.IgnoreDashboardFilters = []string{"pinned"} })
	bad(doc, "bad-widget-query") // pinned is never opt-out-able
	doc = mk(func(w *Widget) { w.Query.IgnoreDashboardFilters = []string{"vars", "time"} })
	if _, aerr := ValidateDashboardDoc(doc, "n"); aerr != nil {
		t.Fatalf("valid opt-outs rejected: %v", aerr)
	}

	// refresh bounds: 0 (off), 30..86400
	doc = mk(nil)
	doc.Refresh = 10
	bad(doc, "bad-dashboard-refresh")
	doc.Refresh = 60
	if _, aerr := ValidateDashboardDoc(doc, "n"); aerr != nil {
		t.Fatalf("valid refresh rejected: %v", aerr)
	}
}

// TestDashboardMigrationGeometry (§3.1): the v1→v2 migration keeps the
// rendered geometry within one v2 row (40px + 12px gap) — the golden
// bound the client migration test mirrors.
func TestDashboardMigrationGeometry(t *testing.T) {
	t.Parallel()
	doc := &DashboardDoc{Version: DashboardDocVersionV1, Widgets: []Widget{
		{ID: "a", Type: WidgetKpi, GridPos: GridPos{X: 0, Y: 0, W: 3, H: 2}, Query: WidgetQuery{Source: WidgetSourceRuns}},
		{ID: "b", Type: WidgetVerdictTrend, GridPos: GridPos{X: 3, Y: 2, W: 9, H: 5}, Query: WidgetQuery{Source: WidgetSourceRuns}},
		{ID: "c", Type: WidgetCountsBar, GridPos: GridPos{X: 0, Y: 7, W: 12, H: 4},
			Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "verdict"}},
	}}
	// SNAPSHOT first (the caller's doc — which ValidateDashboardDoc must
	// NOT mutate: the snapshot also pins that smaller-fix)
	type rect struct{ x, y, w, h int }
	before := make([]rect, len(doc.Widgets))
	for i, w := range doc.Widgets {
		before[i] = rect{w.GridPos.X, w.GridPos.Y, w.GridPos.W, w.GridPos.H}
	}
	mig, aerr := ValidateDashboardDoc(doc, "golden")
	if aerr != nil {
		t.Fatalf("golden v1 rejected: %v", aerr)
	}
	// the CALLER'S doc is untouched (migrateDocV1 returns a fresh doc)
	if doc.Version != DashboardDocVersionV1 || doc.Widgets[0].GridPos.W != 3 {
		t.Fatalf("caller's v1 doc mutated by validation: version %d, w %d", doc.Version, doc.Widgets[0].GridPos.W)
	}
	const rowTol = 52 // one v2 row + gap, in px
	px := func(y, h, rowH, gap int) (top, height int) {
		return y * (rowH + gap), h*rowH + (h-1)*gap
	}
	for i, w := range before {
		n := mig.Widgets[i]
		oldTop, oldH := px(w.y, w.h, 72, 12)
		newTop, newH := px(n.GridPos.Y, n.GridPos.H, 40, 12)
		if abs(newTop-oldTop) > rowTol || abs(newH-oldH) > rowTol {
			t.Fatalf("widget %s geometry drifted: v1 top %d h %d → v2 top %d h %d",
				doc.Widgets[i].ID, oldTop, oldH, newTop, newH)
		}
		if n.GridPos.X != w.x*2 || n.GridPos.W != w.w*2 {
			t.Fatalf("widget %s columns: %d,%d → %d,%d", doc.Widgets[i].ID, w.x, w.w, n.GridPos.X, n.GridPos.W)
		}
	}
	// no overlaps in the migrated grid, everything in bounds
	for i, a := range mig.Widgets {
		if err := validGrid(a.GridPos); err != nil {
			t.Fatalf("migrated widget %s out of bounds: %v", a.ID, err)
		}
		for j, b := range mig.Widgets {
			if i != j && gridOverlaps(a.GridPos, []GridPos{b.GridPos}) {
				t.Fatalf("migrated widgets %s and %s overlap", a.ID, b.ID)
			}
		}
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// TestDashboardMigrationDeepStacks (review should-fix 5): the flat
// ±1-row claim holds at ANY depth for stacks whose heights map without
// the h ≥ 2 floor (h=2 maps exactly: 3 rows = 156px), and is FALSE BY
// CONSTRUCTION for h=1 stacks (the floor maps 84px of source onto
// 104px, +20px per stacked widget) — the documented bound there is
// 52 + 20·i px. Both deep-stack cases pin the arithmetic.
func TestDashboardMigrationDeepStacks(t *testing.T) {
	t.Parallel()
	// h=2 stack: exact mapping, ±1 row at depth 24
	doc2, src2 := stackV1(2)
	mig2, aerr := ValidateDashboardDoc(doc2, "deep2")
	if aerr != nil {
		t.Fatalf("deep h=2 stack rejected: %v", aerr)
	}
	for i := range mig2.Widgets {
		oldTop := src2[i].y * 84
		newTop := mig2.Widgets[i].GridPos.Y * 52
		if abs(newTop-oldTop) > 52 {
			t.Fatalf("h=2 stack widget %d drifted %dpx (> 52)", i, newTop-oldTop)
		}
	}

	// h=1 stack: the floor inflates each widget (+20px); the documented
	// bound is 52 + 20·i px, monotonically downward compaction only
	doc1, src1 := stackV1(1)
	mig1, aerr := ValidateDashboardDoc(doc1, "deep1")
	if aerr != nil {
		t.Fatalf("deep h=1 stack rejected: %v", aerr)
	}
	for i := range mig1.Widgets {
		oldTop := src1[i].y * 84
		newTop := mig1.Widgets[i].GridPos.Y * 52
		drift := newTop - oldTop
		if drift < 0 {
			t.Fatalf("h=1 stack widget %d moved UP (%dpx)", i, drift)
		}
		if drift > 52+20*i {
			t.Fatalf("h=1 stack widget %d drifted %dpx (bound %d)", i, drift, 52+20*i)
		}
		if mig1.Widgets[i].GridPos.H < 2 {
			t.Fatalf("h=1 stack widget %d below the h≥2 floor", i)
		}
	}
}

func stackV1(h int) (*DashboardDoc, []struct{ y, h int }) {
	doc := &DashboardDoc{Version: DashboardDocVersionV1}
	src := make([]struct{ y, h int }, 24)
	for i := 0; i < 24; i++ {
		y := i * h
		doc.Widgets = append(doc.Widgets, Widget{ID: fmt.Sprintf("s%d", i), Type: WidgetKpi,
			GridPos: GridPos{X: 0, Y: y, W: 4, H: h}, Query: WidgetQuery{Source: WidgetSourceRuns}})
		src[i] = struct{ y, h int }{y: y, h: h}
	}
	return doc, src
}

// TestDashboardTemplatesValidate pins the shipped defaults: every
// template doc passes the same validation a saved doc passes, keys are
// unique, and the served copies never share state with the constants.
func TestDashboardTemplatesValidate(t *testing.T) {
	t.Parallel()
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
	// v1 saves inside a stored row normalize AT READ (scanDashboard) —
	// TestDashboardReadNormalizesV1 below owns that contract
}

// TestDashboardReadNormalizesV1: a legacy v1 row stored before doc v2
// serves as v2 (scanDashboard migrates at read, §3.1) — old docs keep
// working with zero migration ceremony for the reader.
func TestDashboardReadNormalizesV1(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedDashProject(t, s)
	ctx := context.Background()
	legacy := &DashboardDoc{Version: DashboardDocVersionV1, Widgets: []Widget{
		{ID: "a", Type: WidgetKpi, GridPos: GridPos{X: 0, Y: 0, W: 3, H: 2}, Query: WidgetQuery{Source: WidgetSourceRuns}},
	}}
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(`
		INSERT INTO dashboards (id, org_id, project_id, scope, owner, name, position, doc, created_at, updated_at)
		VALUES ('legacy', ?, 'proj', 'project', '', 'Legacy', 0, ?, 1, 1)`), model.DefaultOrgID, string(raw)); err != nil {
		t.Fatal(err)
	}
	got, aerr := s.GetDashboard(ctx, model.DefaultOrgID, "proj", "legacy", nil)
	if aerr != nil {
		t.Fatalf("legacy read: %v", aerr)
	}
	if got.Doc.Version != DashboardDocVersion || got.Doc.Widgets[0].GridPos.W != 6 {
		t.Fatalf("legacy row not normalized at read: %+v", got.Doc)
	}
}

// --- CRUD + scoping ----------------------------------------------------------------

func TestDashboardCRUDScoping(t *testing.T) {
	t.Parallel()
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
	// the dsh_ prefix (the URL grammar — ids.PrefixDashboard): every
	// minted dashboard id reads dsh_…; legacy unprefixed ids stay valid
	if !strings.HasPrefix(shared.ID, ids.PrefixDashboard) {
		t.Fatalf("dashboard id %q lacks the %s prefix", shared.ID, ids.PrefixDashboard)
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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
	t.Parallel()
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

// TestWidgetDisplayRunLabelModes (owner bug report 2026-11-09): the UI's
// RUNLABEL_MODES (the run-identity chart-label modes) must ALL validate -
// the panel emits name|short-name|short-id|sequence|date and the validator
// rejected them with "must be auto|title|date|title+date"; legacy saved
// docs still carry title|title+date and must keep saving.
func TestWidgetDisplayRunLabelModes(t *testing.T) {
	t.Parallel()
	for _, m := range []string{"", "auto", "name", "short-name", "short-id", "sequence", "date", "title", "title+date"} {
		if err := validWidgetDisplay(&WidgetDisplay{RunLabel: m}); err != nil {
			t.Errorf("runLabel %q must validate: %v", m, err)
		}
	}
	for _, m := range []string{"shortname", "Short-Name", "run", "nonsense"} {
		if err := validWidgetDisplay(&WidgetDisplay{RunLabel: m}); err == nil {
			t.Errorf("runLabel %q must refuse", m)
		}
	}
}

// TestWidgetCountsByLabelProjectScope (add-storage-v2): the
// group-by-value path resolves the DICTIONARY under (project, kind)
// first — same-named labels of OTHER projects are invisible by
// construction (the pre-change plan walked every same-named label row
// across all projects; the specimen showed a 5-value chart visiting
// 78k rows). Plus the plan-shape pin: covering seeks, no SCAN, the
// dictionary seek bound to project+kind.
func TestWidgetCountsByLabelProjectScope(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	ctx := context.Background()
	must := func(q string, args ...any) {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(q), args...); err != nil {
			t.Fatalf("seed: %v (%s)", err, q)
		}
	}
	seed := func(proj, run string, rows [][2]string) {
		must(`INSERT INTO projects (id, name, created_at) VALUES (?, ?, 1) ON CONFLICT DO NOTHING`, proj, proj)
		must(`INSERT INTO testruns (id, project_id, external_ref, title, lifecycle, created_at, finished_at,
			started_at, ended_at, verdict, cnt_passed, cnt_failed, cnt_total, hidden)
			VALUES (?, ?, ?, ?, 'finished', 100, 100, 101, 109, 'failed', 0, 1, 1, 0)`, run, proj, "ref-"+run, run)
		for i, kv := range rows {
			res := fmt.Sprintf("res-%s-%d", proj, i)
			c := "case-" + res
			must(`INSERT INTO test_cases (id, project_id, stable_key, key_kind, full_name, name, first_seen_testrun_id, first_seen_at)
				VALUES (?, ?, ?, 'full-name-hash', ?, ?, ?, 1)`, c, proj, "sk-"+c, c, c, run)
			must(`INSERT INTO test_results (rid, id, testrun_id, project_id, case_id, filename, seq, status, is_latest, name, full_name, created_at)
				VALUES (abs(random())+?, ?, ?, ?, ?, 'f.json', ?, 'failed', 1, ?, ?, 100)`, i+1, res, run, proj, c, i+1, res, res)
			must(`INSERT INTO test_labels (lid, result_id, name, value, created_at) VALUES (abs(random()), ?, ?, ?, 0)`,
				res, "severity", kv[0])
		}
	}
	seed("pa", "run-a", [][2]string{{"critical", "x"}, {"minor", "x"}, {"minor", "x"}})
	seed("pb", "run-b", [][2]string{{"blocker", "x"}, {"blocker", "x"}, {"critical", "x"}, {"critical", "x"}, {"critical", "x"}})

	widget := func(proj string) map[string]CountBucket {
		res, aerr := s.WidgetData(ctx, model.DefaultOrgID, proj, []WidgetDataQuery{
			{Ref: "sev", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceResults, GroupBy: "severity"}},
		})
		if aerr != nil {
			t.Fatalf("widget data %s: %v", proj, aerr)
		}
		if res[0].Error != nil {
			t.Fatalf("widget %s errored: %s", proj, res[0].Error.Message)
		}
		data, ok := res[0].Data.(*CountsBarData)
		if !ok {
			t.Fatalf("data shape %T", res[0].Data)
		}
		out := map[string]CountBucket{}
		for _, b := range data.Buckets {
			out[b.Key] = b
		}
		return out
	}

	pa := widget("pa")
	if len(pa) != 2 || pa["critical"].Results != 1 || pa["minor"].Results != 2 {
		t.Fatalf("project pa buckets = %+v, want critical=1 minor=2 ONLY (no pb leakage)", pa)
	}
	pb := widget("pb")
	if len(pb) != 2 || pb["blocker"].Results != 2 || pb["critical"].Results != 3 {
		t.Fatalf("project pb buckets = %+v, want blocker=2 critical=3 ONLY (no pa leakage)", pb)
	}

	// The plan-shape pin (SQLite only; the PG suite covers the same SQL
	// through the it-tests): the dictionary seek is project+kind bound,
	// every label-plane access is a covering seek, nothing SCANs.
	if s.db.Dialect == "sqlite" {
		rows, err := s.db.Read.QueryContext(ctx, `EXPLAIN QUERY PLAN
			SELECT lv.value, COUNT(*), COUNT(DISTINCT r.testrun_id),
				SUM(CASE WHEN r.status = 'passed' THEN 1 ELSE 0 END),
				SUM(CASE WHEN r.status = 'failed' THEN 1 ELSE 0 END),
				SUM(CASE WHEN r.status = 'broken' THEN 1 ELSE 0 END),
				SUM(CASE WHEN r.status = 'skipped' THEN 1 ELSE 0 END),
				SUM(CASE WHEN r.status = 'unknown' THEN 1 ELSE 0 END),
				COUNT(*)
			FROM label_values lv
			JOIN result_labels rl ON rl.label_id = lv.id
			JOIN test_results r ON r.rid = rl.result_rid
			WHERE lv.project_id = ? AND lv.kind = ?
			  AND r.is_latest = 1 AND r.hidden = 0
			GROUP BY lv.value ORDER BY 2 DESC, 1 LIMIT 20`, "pa", "severity")
		if err != nil {
			t.Fatalf("explain: %v", err)
		}
		defer rows.Close()
		var plan strings.Builder
		for rows.Next() {
			var seq, parent, notused int64
			var detail string
			if err := rows.Scan(&seq, &parent, &notused, &detail); err != nil {
				t.Fatal(err)
			}
			plan.WriteString(detail + " | ")
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("explain rows: %v", err)
		}
		got := plan.String()
		if !strings.Contains(got, "SEARCH lv USING COVERING INDEX") || !strings.Contains(got, "project_id=? AND kind=?") {
			t.Fatalf("plan lost the project-scoped dictionary seek:\n%s", got)
		}
		if strings.Contains(got, "SCAN") {
			t.Fatalf("plan contains a SCAN:\n%s", got)
		}
	}
}

// --- improve-dashboards (design 1 and 3): levels on the wire, the band
// limit, the board's own grouping, the author's form ------------------

// seedLevelRun inserts one finished run with two run properties —
// label.platform and label.team — the two grouping levels the pin-10
// test composes (both resolve through the property path, as dashRun's
// label.platform does; `verdict` would group by the PRESENTED verdict).
func seedLevelRun(t *testing.T, s *Service, id, platform, team string, created int64) {
	t.Helper()
	ctx := context.Background()
	if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
		`INSERT INTO testruns (id, project_id, external_ref, lifecycle, title, verdict, finished_at, created_at,
			cnt_passed, cnt_failed, cnt_total)
		VALUES (?, 'proj', ?, 'finished', ?, 'failed', ?, ?, 0, 1, 1)`), id, "ref-"+id, "title-"+id, created, created); err != nil {
		t.Fatalf("seed run %s: %v", id, err)
	}
	for _, p := range [][2]string{{"label.platform", platform}, {"label.team", team}} {
		if _, err := s.db.Write.ExecContext(ctx, s.db.Rebind(
			`INSERT INTO testrun_properties (testrun_id, key, value, source) VALUES (?, ?, ?, 'file')`), id, p[0], p[1]); err != nil {
			t.Fatalf("seed property %s %s: %v", id, p[0], err)
		}
	}
}

// TestWidgetBucketPartsAndBandLimit (pin 10): grouped buckets carry
// `parts` equal to the split levels (the joined `key` unchanged), and
// under two levels the limit counts level-1 BANDS carried whole — no
// band renders cut. Red: parts omitted on two levels; the flat limit
// kept (one bucket under limit 1).
func TestWidgetBucketPartsAndBandLimit(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedDashProject(t, s)
	ctx := context.Background()

	// band im910: three leaves (core ×3 runs is the page's largest leaf,
	// web ×1, qa ×1); band elara: two leaves of two runs.
	var n int
	mk := func(prefix, platform, team string) string {
		n++
		id := fmt.Sprintf("r-%s-%d", prefix, n)
		seedLevelRun(t, s, id, platform, team, int64(1000+n))
		return id
	}
	for i := 0; i < 3; i++ {
		mk("a", "im910", "core")
	}
	mk("a", "im910", "web")
	mk("a", "im910", "qa")
	for i := 0; i < 2; i++ {
		mk("b", "elara", "core")
	}
	for i := 0; i < 2; i++ {
		mk("b", "elara", "web")
	}

	ask := func(limit int) *CountsBarData {
		t.Helper()
		res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
			{Ref: "cb", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.platform,label.team", Window: WidgetWindow{Limit: limit}}},
		})
		if aerr != nil {
			t.Fatalf("widget data: %v", aerr)
		}
		if res[0].Error != nil {
			t.Fatalf("counts-bar errored: %s %s", res[0].Error.Code, res[0].Error.Message)
		}
		return res[0].Data.(*CountsBarData)
	}

	// limit 1 = ONE band, carried whole: im910's three leaves, in the
	// server's order (core 3; qa 1 and web 1 tie, alphabetical); elara
	// cut whole.
	one := ask(1)
	if len(one.Buckets) != 3 {
		t.Fatalf("limit 1 under two levels: %d buckets, want 3 (the im910 band whole):\n%+v", len(one.Buckets), one.Buckets)
	}
	for i, want := range [][]string{{"im910", "core"}, {"im910", "qa"}, {"im910", "web"}} {
		b := one.Buckets[i]
		if len(b.Parts) != 2 || b.Parts[0] != want[0] || b.Parts[1] != want[1] {
			t.Errorf("bucket %d parts = %v, want %v", i, b.Parts, want)
		}
		if b.Key != want[0]+" · "+want[1] {
			t.Errorf("bucket %d key = %q, want %q (the joined key unchanged)", i, b.Key, want[0]+" · "+want[1])
		}
	}
	if got := one.Buckets[0].TestRuns; got != 3 {
		t.Errorf("im910/core testRuns = %d, want 3", got)
	}

	// limit 2 = both bands, five leaves, every one carrying its parts
	two := ask(2)
	if len(two.Buckets) != 5 {
		t.Fatalf("limit 2 under two levels: %d buckets, want 5", len(two.Buckets))
	}
	for i, b := range two.Buckets {
		if len(b.Parts) != 2 || b.Key != strings.Join(b.Parts, " · ") {
			t.Errorf("bucket %d = %+v, want parts of two matching the key", i, b)
		}
	}

	// ONE level: no parts (the key IS the level) — the wire stays additive
	res, aerr := s.WidgetData(ctx, model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "flat", Type: WidgetCountsBar, Query: WidgetQuery{Source: WidgetSourceRuns, GroupBy: "label.team"}},
	})
	if aerr != nil {
		t.Fatalf("flat: %v", aerr)
	}
	flat := res[0].Data.(*CountsBarData)
	if len(flat.Buckets) != 3 {
		t.Fatalf("flat by team: %d buckets, want 3", len(flat.Buckets))
	}
	for _, b := range flat.Buckets {
		if b.Parts != nil {
			t.Errorf("one-level bucket %q carries parts %v, want none", b.Key, b.Parts)
		}
	}
	raw, err := json.Marshal(flat)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"parts"`) {
		t.Errorf("one-level wire carries parts: %s", raw)
	}
	rawTwo, err := json.Marshal(one)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawTwo), `"parts":["im910","core"]`) {
		t.Errorf("two-level wire lacks the parts: %s", rawTwo)
	}
}

// TestDashboardDocGroupByAndForm: the board's own `groupBy` validates as
// a widget's (at most 128 chars, no leading underscore) with the level
// law (at most three, none empty); the author's `display.form` must be
// the chart-form vocabulary. A fourth level and a leading underscore
// answer 400.
func TestDashboardDocGroupByAndForm(t *testing.T) {
	t.Parallel()
	bad := func(groupBy string, wantCode string) {
		t.Helper()
		doc := sampleDoc()
		doc.GroupBy = groupBy
		_, aerr := ValidateDashboardDoc(doc, "n")
		if aerr == nil || aerr.Status != 400 || aerr.Code != wantCode {
			t.Fatalf("groupBy %q: got %v, want 400 %s", groupBy, aerr, wantCode)
		}
	}
	bad("a,b,c,d", "bad-dashboard-group-by")         // a fourth level
	bad("_internal", "bad-dashboard-group-by")       // a leading underscore
	bad("verdict,_hidden", "bad-dashboard-group-by") // ... at any level
	bad("a,,b", "bad-dashboard-group-by")            // an empty level
	bad(strings.Repeat("k", MaxWidgetGroupByLen+1), "bad-dashboard-group-by")
	bad(strings.Join([]string{strings.Repeat("a", 64), strings.Repeat("b", 64), "c"}, ","), "bad-dashboard-group-by") // 131 chars over three levels

	doc := sampleDoc()
	doc.GroupBy = " verdict , env.os ,label.team "
	out, aerr := ValidateDashboardDoc(doc, "n")
	if aerr != nil {
		t.Fatalf("three levels: %v", aerr)
	}
	if out.GroupBy != "verdict,env.os,label.team" {
		t.Errorf("normalized groupBy = %q, want %q", out.GroupBy, "verdict,env.os,label.team")
	}
	plain, aerr := ValidateDashboardDoc(sampleDoc(), "n")
	if aerr != nil || plain.GroupBy != "" {
		t.Fatalf("a doc without groupBy: %v (%q)", aerr, plain.GroupBy)
	}

	// the author's form rides display and round-trips through validation
	withForm := sampleDoc()
	withForm.Widgets[0].Display = &WidgetDisplay{Form: "lines", Legend: "hide"}
	out, aerr = ValidateDashboardDoc(withForm, "n")
	if aerr != nil {
		t.Fatalf("display.form lines: %v", aerr)
	}
	if out.Widgets[0].Display == nil || out.Widgets[0].Display.Form != "lines" {
		t.Errorf("the author's form did not round-trip: %+v", out.Widgets[0].Display)
	}
	for _, f := range []string{"bars", "horizontal-bars", "lines", "area", "steps", "percent", "donut", "table"} {
		d := sampleDoc()
		d.Widgets[0].Display = &WidgetDisplay{Form: f}
		if _, aerr := ValidateDashboardDoc(d, "n"); aerr != nil {
			t.Errorf("form %q: %v", f, aerr)
		}
	}
	d := sampleDoc()
	d.Widgets[0].Display = &WidgetDisplay{Form: "sparkline"}
	if _, aerr := ValidateDashboardDoc(d, "n"); aerr == nil || aerr.Code != "bad-widget-display" {
		t.Errorf("form sparkline: got %v, want 400 bad-widget-display", aerr)
	}
	// an unknown display.form on the WIRE (a hand-written batch) never
	// reaches the data path: display is document-only, the data path
	// validates the query alone — the save gate above is the whole law.
}

// TestTrendPointsCarryExternalRef (improve-dashboards, opus's G3): every
// per-run point carries the run's external ref, so the chart table's run
// cell and the run-link strip read the LIST ROW's reference grammar.
func TestTrendPointsCarryExternalRef(t *testing.T) {
	t.Parallel()
	s := newDashTestService(t)
	seedDashRuns(t, s)
	res, aerr := s.WidgetData(context.Background(), model.DefaultOrgID, "proj", []WidgetDataQuery{
		{Ref: "trend", Type: WidgetVerdictTrend, Query: WidgetQuery{Source: WidgetSourceRuns}},
		{Ref: "quality", Type: WidgetQualityStack, Query: WidgetQuery{Source: WidgetSourceRuns}},
		{Ref: "pie", Type: WidgetVerdictPie, Query: WidgetQuery{Source: WidgetSourceRuns}},
	})
	if aerr != nil {
		t.Fatalf("widget data: %v", aerr)
	}
	trend := res[0].Data.([]TrendPoint)
	if len(trend) != 2 || trend[0].ExternalRef != "ref-r-old" || trend[1].ExternalRef != "ref-r-new" {
		t.Errorf("trend external refs = %+v", trend)
	}
	quality := res[1].Data.([]QualityPoint)
	if quality[0].ExternalRef != "ref-r-old" {
		t.Errorf("quality external ref = %q, want ref-r-old", quality[0].ExternalRef)
	}
	if pie := res[2].Data.(LatestRun); pie.TestRunID != "r-new" || pie.ExternalRef != "ref-r-new" {
		t.Errorf("latest run = %+v, want r-new / ref-r-new", pie)
	}
}
