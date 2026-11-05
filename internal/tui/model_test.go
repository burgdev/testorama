package tui

// model_test.go — the ELM reducer under test (add-tui-v2): list load +
// quick filters, the unified navigation law (arrows AND j/k move every
// table — the shipped slice-1 bug), drill-down navigation through the
// new view set (run detail → result detail), SSE folding (no feed pane
// to maintain anymore), command mode, search mode, the wizard and the
// project picker — all through Update with synthetic messages.

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
)

func testRows() []RunRow {
	return []RunRow{
		{ID: "l1", Title: "nightly", Lifecycle: "finished", Verdict: "failed",
			CreatedAt: time.Now().Add(-time.Hour).UnixMilli(),
			Counters:  Counts{Passed: 9, Failed: 2, Broken: 0, Skipped: 1, Total: 12, Flaky: 1, KnownFails: 1, NewFails: 1}},
		{ID: "l2", ExternalRef: "ci#7", Lifecycle: "finished", Verdict: "unstable",
			CreatedAt: time.Now().Add(-2 * time.Hour).UnixMilli(),
			Counters:  Counts{Passed: 9, Failed: 2, Broken: 1, Total: 12, KnownFails: 3, NewFails: 0}},
		{ID: "l3", Title: "smoke", Lifecycle: "live", Verdict: "",
			CreatedAt: time.Now().Add(-time.Minute).UnixMilli(),
			Counters:  Counts{Passed: 1, Total: 1}},
	}
}

// newTestModel builds a model with a plain renderer (deterministic).
func newTestModel() *Model {
	m := New(Config{Base: "http://127.0.0.1:1", Project: "acme", Theme: "dark"})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return m
}

// update drives one Update and returns the model (test sugar).
func update(m *Model, msg tea.Msg) *Model {
	m2, _ := m.Update(msg)
	return m2.(*Model)
}

func key(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func arrow(t tea.KeyType) tea.KeyMsg {
	return tea.KeyMsg{Type: t}
}

func loadedModel(t *testing.T) *Model {
	t.Helper()
	m := newTestModel()
	return update(m, runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
}

func TestModelLoadsRunsAndFilters(t *testing.T) {
	m := loadedModel(t)
	if len(m.runs) != 3 {
		t.Fatalf("rows: %d", len(m.runs))
	}
	// quick filters: 2 failed · 3 unstable · 4 live · 1 all
	for k, want := range map[string]int{"2": 1, "3": 1, "4": 1, "1": 3} {
		mm := update(m, key(k))
		if got := len(mm.filteredRuns()); got != want {
			t.Errorf("filter %s: %d rows, want %d", k, got, want)
		}
	}
}

// TestUnifiedMovement — THE input fix: arrows AND vim keys move every
// table through one resolver (slice 1 shipped arrows that did nothing:
// the bubbles table was never focused).
func TestUnifiedMovement(t *testing.T) {
	for _, tc := range []struct {
		name string
		msg  tea.KeyMsg
		want int
	}{
		{"arrow-down", arrow(tea.KeyDown), 1},
		{"j", key("j"), 1},
		{"arrow-up-from-j", tea.KeyMsg{Type: tea.KeyUp}, 0},
		{"k", key("k"), 0},
	} {
		m := loadedModel(t)
		if tc.name == "arrow-up-from-j" || tc.name == "k" {
			m.table.setCursor(1)
		}
		m = update(m, tc.msg)
		if got := m.table.cursor; got != tc.want {
			t.Errorf("%s: cursor=%d want %d", tc.name, got, tc.want)
		}
	}
	// g/G/home/end
	m := loadedModel(t)
	m = update(m, key("G"))
	if m.table.cursor != 2 {
		t.Fatalf("G: cursor=%d want 2 (bottom)", m.table.cursor)
	}
	m = update(m, key("g"))
	if m.table.cursor != 0 {
		t.Fatalf("g: cursor=%d want 0 (top)", m.table.cursor)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnd})
	if m.table.cursor != 2 {
		t.Fatalf("end: cursor=%d want 2", m.table.cursor)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyHome})
	if m.table.cursor != 0 {
		t.Fatalf("home: cursor=%d want 0", m.table.cursor)
	}
	// page keys on a taller list
	rows := make([]RunRow, 40)
	for i := range rows {
		rows[i] = RunRow{ID: string(rune('a' + i%26)), Title: string(rune('a' + i%26))}
	}
	m2 := update(newTestModel(), runsMsg{rows: rows, total: 40, fetched: time.Now()})
	m2 = update(m2, tea.KeyMsg{Type: tea.KeyPgDown})
	if m2.table.cursor == 0 {
		t.Fatal("pgdn did not move the cursor")
	}
	if m2.table.cursor != m2.table.height {
		t.Fatalf("pgdn: cursor=%d want %d (one page)", m2.table.cursor, m2.table.height)
	}
	m2 = update(m2, tea.KeyMsg{Type: tea.KeyPgUp})
	if m2.table.cursor != 0 {
		t.Fatalf("pgup: cursor=%d want 0", m2.table.cursor)
	}
}

func TestModelDetailNavigation(t *testing.T) {
	m := loadedModel(t)
	// cursor on row 0 → enter opens the run detail
	m = update(m, key("enter"))
	if m.view != viewRunDetail || m.detail == nil || m.detail.id != "l1" {
		t.Fatalf("enter: view=%d detail=%v", m.view, m.detail)
	}
	// detail data lands
	d := RunDetail{}
	d.ID = "l1"
	d.Title = "nightly"
	d.Verdict = "failed"
	d.Properties = map[string]string{"executor.type": "jenkins", "build.name": "nightly"}
	m = update(m, detailMsg{id: "l1", run: d,
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed", Duration: 100, Message: "boom"}}})
	if len(m.detail.results) != 1 || m.detail.run.Properties["executor.type"] != "jenkins" {
		t.Fatalf("detailMsg: %+v", m.detail)
	}
	// enter on the result → result detail (steps tree); esc pops back to
	// run detail; esc again to list
	m = update(m, key("enter"))
	if m.view != viewResultDetail || m.result == nil || m.result.row.ID != "r1" {
		t.Fatalf("result pane: %+v", m.result)
	}
	doc := resultDetailDoc{}
	doc.ID = "r1"
	doc.Name = "Login"
	doc.Status = "failed"
	doc.Setup = []stepNode{{Name: "start container", Status: "passed"}}
	doc.Steps = []stepNode{{Name: "submit", Status: "failed", Steps: []stepNode{{Name: "fill form", Status: "passed"}}}}
	doc.Teardown = []stepNode{{Name: "dump logs", Status: "broken"}}
	doc.Attachments = []attLink{{Link: attMeta{ID: "h1", Name: "log.txt", ContentType: "text/plain"}}}
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", doc: doc})
	if m.result.tree == nil || !m.result.loaded {
		t.Fatal("result detail did not load")
	}
	v := m.View()
	for _, want := range []string{"SET UP", "TEST BODY", "TEAR DOWN", "ATTACHMENTS", "start container", "fill form", "log.txt"} {
		if !strings.Contains(v, want) {
			t.Errorf("result detail missing %q", want)
		}
	}
	m = update(m, key("esc"))
	if m.view != viewRunDetail {
		t.Fatalf("esc from result: %d", m.view)
	}
	m = update(m, key("esc"))
	if m.view != viewList() || m.detail != nil {
		t.Fatalf("esc from detail: %d %+v", m.view, m.detail)
	}
	// a stale detail fetch (run popped back mid-flight) must not resurrect
	m = update(m, detailMsg{id: "l9", run: d})
	if m.detail != nil {
		t.Fatal("stale detailMsg resurrected the detail pane")
	}
}

func viewList() viewKind { return viewRuns }

// TestOpenDetailDefaultsToAllResults — the P0 visibility default: a
// GREEN run must open showing its passes (filter[0] used to be 'fails',
// so an all-pass run opened as an empty pane).
func TestOpenDetailDefaultsToAllResults(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("enter"))
	if m.detail == nil || m.detail.filter != 0 || resultFilters[m.detail.filter].label != "all" {
		t.Fatalf("openDetail must default to the all filter: %+v", m.detail)
	}
	green := RunDetail{}
	green.ID = "l1"
	green.Verdict = "passed"
	m = update(m, detailMsg{id: "l1", run: green, total: 2, results: []ResultRow{
		{ID: "r1", FullName: "ok.One", Status: "passed"},
		{ID: "r2", FullName: "ok.Two", Status: "passed"},
	}})
	if got := len(m.filteredResults()); got != 2 {
		t.Fatalf("a green run must show its results unfiltered, got %d", got)
	}
	v := m.View()
	for _, want := range []string{"ok.One", "ok.Two"} {
		if !strings.Contains(v, want) {
			t.Errorf("green run detail missing %q (the silent-empty default?)", want)
		}
	}
	// the failure drill-down is now key [2], all stays on [1]
	m = update(m, key("2"))
	if m.detail.filter != 1 || resultFilters[m.detail.filter].label != "fails" {
		t.Fatalf("key 2 must be the fails filter: %+v", m.detail)
	}
	if got := len(m.filteredResults()); got != 0 {
		t.Fatalf("fails filter on a green run: %d rows", got)
	}
	m = update(m, key("1"))
	if m.detail.filter != 0 || len(m.filteredResults()) != 2 {
		t.Fatalf("key 1 must restore all: filter=%d", m.detail.filter)
	}
}

// TestDetailFetchErrorShowsInPane — a failed run/results fetch renders
// IN THE PANE with the r-retry binding, never as a silent empty run.
func TestDetailFetchErrorShowsInPane(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("enter"))

	// the run fetch itself failed
	m = update(m, detailMsg{id: "l1", err: errors.New("Get \"/api/v1/…\": connection refused")})
	if m.detail.err == "" {
		t.Fatal("run fetch error must land in the detail state")
	}
	if v := m.View(); !strings.Contains(v, "connection refused") || !strings.Contains(v, "r retry") {
		t.Errorf("error pane must show the error + retry hint:\n%s", v)
	}
	// a stale fetch (popped back mid-flight) must not resurrect the pane
	// (Update mutates in place — the stale drive needs its own model)
	stale := loadedModel(t)
	stale = update(stale, key("enter"))
	stale = update(stale, key("esc"))
	stale = update(stale, detailMsg{id: "l1", err: errors.New("late failure")})
	if stale.detail != nil {
		t.Fatal("stale detailMsg resurrected the detail pane")
	}

	// r refetches (clears the stale error while loading)
	_, cmd := m.Update(key("r"))
	if cmd == nil || m.detail.err != "" {
		t.Fatal("r must issue the refetch and drop the stale error")
	}

	// the results fetch failed but the run header still renders
	green := RunDetail{}
	green.ID = "l1"
	green.Title = "nightly"
	green.Verdict = "passed"
	m = update(m, detailMsg{id: "l1", run: green, resultsErr: errors.New("results 500")})
	if m.detail.err == "" || len(m.detail.results) != 0 {
		t.Fatalf("results error must be visible with nil results: %+v", m.detail)
	}
	v := m.View()
	for _, want := range []string{"nightly", "results 500", "r retry"} {
		if !strings.Contains(v, want) {
			t.Errorf("partial-failure pane missing %q", want)
		}
	}

	// a clean fetch clears the error
	m = update(m, detailMsg{id: "l1", run: green, total: 1,
		results: []ResultRow{{ID: "r1", FullName: "ok.One", Status: "passed"}}})
	if m.detail.err != "" || len(m.detail.results) != 1 {
		t.Fatalf("clean fetch must clear the error: %+v", m.detail)
	}
	if v := m.View(); strings.Contains(v, "results 500") {
		t.Error("stale error must not render after a clean fetch")
	}
}

// TestResultDetailRetryBinding — the result pane's error footer
// advertises "r retry"; the binding must exist, refetch, and a
// successful retry must clear the error.
func TestResultDetailRetryBinding(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("enter"))
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly"}},
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed"}}})
	m = update(m, key("enter"))
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", err: errors.New("404 unknown report style data")})
	if m.result.err == nil {
		t.Fatal("result fetch error must land in the state")
	}
	if v := m.View(); !strings.Contains(v, "r retry") {
		t.Errorf("the error pane must advertise the retry binding:\n%s", v)
	}
	// r clears the error and issues the refetch
	_, cmd := m.Update(key("r"))
	if cmd == nil || m.result.err != nil {
		t.Fatal("r on the result error pane must refetch and drop the error")
	}
	// the retry lands → the pane renders the doc, error gone
	doc := resultDetailDoc{ID: "r1", Status: "failed"}
	doc.Steps = []stepNode{{Name: "submit", Status: "failed"}}
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", doc: doc})
	if m.result.err != nil || !m.result.loaded || !strings.Contains(m.View(), "TEST BODY") {
		t.Fatalf("successful retry must clear the error and render: %+v", m.result)
	}
}

func TestModelResultDetailToggleAndAttachment(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("enter"))
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly"}},
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed"}}})
	m = update(m, key("enter"))
	doc := resultDetailDoc{ID: "r1", Status: "failed"}
	doc.Steps = []stepNode{{Name: "outer", Status: "passed", Steps: []stepNode{{Name: "inner", Status: "passed"}}}}
	doc.Attachments = []attLink{{Link: attMeta{ID: "h1", OriginalName: "trace.zip", ContentType: "application/zip"}}}
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", doc: doc})
	tree := m.result.tree
	// start: groups (3) + outer + inner + attachment group + attachment = flat rows
	if len(tree.flat) < 5 {
		t.Fatalf("flat rows: %d", len(tree.flat))
	}
	// find the attachment row and open it — download starts (base is
	// unreachable in tests; the cmd is issued, the done msg carries err)
	for i, n := range tree.flat {
		if n.kind == nodeAttachment {
			tree.cursor = i
			break
		}
	}
	_, cmd := m.Update(key("o"))
	if cmd == nil {
		t.Fatal("o on an attachment must issue the download command")
	}
}

func TestModelSSEProgressPatchesRow(t *testing.T) {
	m := loadedModel(t)
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.progress",
		payload: ssePayload{TestRun: "l3", Passed: 7, Failed: 1, Total: 8}})
	row := m.runByID("l3")
	if row.Counters.Passed != 7 || row.Counters.Total != 8 || row.Counters.Failed != 1 {
		t.Fatalf("progress not folded: %+v", row.Counters)
	}
	if row.Lifecycle != "live" {
		t.Fatal("progress must not touch lifecycle")
	}
}

func TestModelSSEFinishFolds(t *testing.T) {
	m := loadedModel(t)
	// Wire shape: finished frames carry reason/verdict/counters ONLY —
	// the label resolution the feed needed is gone with the pane.
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.finished",
		payload: ssePayload{TestRun: "l3", Reason: "explicit", Verdict: "passed",
			Counters: &Counts{Passed: 12, Total: 12, KnownFails: 0, NewFails: 0}}})
	row := m.runByID("l3")
	if row.Lifecycle != "finished" || row.Verdict != "passed" || row.Counters.Passed != 12 || row.FinishReason != "explicit" {
		t.Fatalf("finish not folded: %+v", row)
	}
}

func TestModelSSEStatusRegainTriggersRefetch(t *testing.T) {
	m := newTestModel()
	if cmd := m.applySSEStatus("live"); cmd != nil {
		t.Fatal("initial live must not refetch")
	}
	m.applySSEStatus("reconnecting")
	if cmd := m.applySSEStatus("live"); cmd == nil {
		t.Fatal("regained stream must return the refetch command")
	}
}

func TestModelRefetchOnLifecycleTransition(t *testing.T) {
	m := newTestModel()
	if m.refetchOnTransition(sseMsg{kind: sseFrame, event: "testrun.started"}) == nil {
		t.Fatal("started must refetch")
	}
	if m.refetchOnTransition(sseMsg{kind: sseFrame, event: "testrun.progress"}) != nil {
		t.Fatal("progress must not refetch")
	}
	if m.refetchOnTransition(sseMsg{kind: sseStatus}) != nil {
		t.Fatal("status messages must not refetch")
	}
}

func TestModelHelpThemeQuit(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("?"))
	if !m.help {
		t.Fatal("help not shown")
	}
	m = update(m, key("x"))
	if m.help {
		t.Fatal("help not closed by any key")
	}
	before := m.theme.Mode()
	m = update(m, key("t"))
	if m.theme.Mode() == before {
		t.Fatal("theme did not cycle")
	}
	m2, cmd := m.Update(key("q"))
	if cmd == nil || !m2.(*Model).quitting {
		t.Fatal("q must quit")
	}
	m3 := update(newTestModel(), tea.KeyMsg{Type: tea.KeyCtrlC})
	if !m3.quitting {
		t.Fatal("ctrl+c must quit")
	}
}

func TestModelSelectedRun(t *testing.T) {
	m := loadedModel(t)
	if r := m.selectedRun(); r == nil || r.ID != "l1" {
		t.Fatalf("selected: %+v", r)
	}
	// filter to live (1 row) with cursor past the end — stays in range
	m = update(m, key("4"))
	if r := m.selectedRun(); r == nil || r.ID != "l3" {
		t.Fatalf("selected after filter: %+v", r)
	}
}

// TestModelSearchFilterAndMatch — `/` filters as you type; n/N cycle the
// (matching) rows; esc clears.
func TestModelSearchFilterAndMatch(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("/"))
	if m.mode != modeSearch {
		t.Fatal("/ must open search mode")
	}
	for _, r := range "smoke" {
		m = update(m, key(string(r)))
	}
	if m.search.active != "smoke" {
		t.Fatalf("search not applied: %q", m.search.active)
	}
	if got := len(m.filteredRuns()); got != 1 {
		t.Fatalf("search smoke: %d rows want 1", got)
	}
	// enter commits; mode back to normal; n/N wrap
	m = update(m, key("enter"))
	if m.mode != modeNormal {
		t.Fatal("enter must commit search")
	}
	m = update(m, key("n"))
	if r := m.selectedRun(); r == nil || r.ID != "l3" {
		t.Fatalf("n: %+v", r)
	}
	m = update(m, key("N"))
	if r := m.selectedRun(); r == nil || r.ID != "l3" {
		t.Fatalf("N (wrap): %+v", r)
	}
	// esc clears
	m = update(m, key("esc"))
	if m.search.active != "" || len(m.filteredRuns()) != 3 {
		t.Fatalf("esc must clear the search: %q", m.search.active)
	}
}

// TestModelCommandMode — `:` with completion, history and execution.
func TestModelCommandMode(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key(":"))
	if m.mode != modeCommand {
		t.Fatal(": must open command mode")
	}
	m = update(m, key("t"))
	m = update(m, key("e"))
	if len(m.cmd.completions) == 0 {
		t.Fatal("completion missing for 'te'")
	}
	m = update(m, key("tab"))
	if m.cmd.buf != "testcases" { // sorted first of [testcases testruns]
		t.Fatalf("tab complete: %q", m.cmd.buf)
	}
	m2 := update(m, key("enter"))
	if m2.view != viewCases {
		t.Fatalf("completed command must execute: view=%d", m2.view)
	}
	m2 = update(m2, key(":"))
	m2.cmd.buf = "bogus"
	m2 = update(m2, key("enter"))
	if m2.cmd.err == "" {
		t.Fatal("unknown command must set the error toast")
	}
	// :q quits
	m3 := loadedModel(t)
	m3 = update(m3, key(":"))
	m3.cmd.buf = "q"
	mm, cmd := m3.Update(key("enter"))
	if cmd == nil || !mm.(*Model).quitting {
		t.Fatal(":q must quit")
	}
	// :cases switches views
	m4 := loadedModel(t)
	m4 = update(m4, key(":"))
	for _, r := range "cases" {
		m4 = update(m4, key(string(r)))
	}
	m4 = update(m4, key("enter"))
	if m4.view != viewCases {
		t.Fatalf(":cases → view=%d want viewCases", m4.view)
	}
	// history recall
	m5 := loadedModel(t)
	m5 = update(m5, key(":"))
	m5.cmd.pushHistory("testruns")
	m5.cmd.pushHistory("cases")
	m5 = update(m5, arrow(tea.KeyUp))
	if m5.cmd.buf != "cases" {
		t.Fatalf("history up: %q", m5.cmd.buf)
	}
	m5 = update(m5, arrow(tea.KeyUp))
	if m5.cmd.buf != "testruns" {
		t.Fatalf("history up 2: %q", m5.cmd.buf)
	}
	m5 = update(m5, arrow(tea.KeyDown))
	if m5.cmd.buf != "cases" {
		t.Fatalf("history down: %q", m5.cmd.buf)
	}
}

// TestModelProjectPicker — the picker loads, movement works, picking
// re-roots (fetcher project swap + runs reset).
func TestModelProjectPicker(t *testing.T) {
	m := loadedModel(t)
	// open via :projects, THEN the rows land
	m = update(m, key(":"))
	for _, r := range "projects" {
		m = update(m, key(string(r)))
	}
	m = update(m, key("enter"))
	if m.view != viewPicker || m.picker == nil {
		t.Fatalf(":projects → view=%d", m.view)
	}
	m = update(m, projectsMsg{rows: []ProjectRow{{ID: "acme", Name: "Acme"}, {ID: "beta", Name: "Beta"}}})
	m = update(m, arrow(tea.KeyDown))
	if got := m.picker.table.cursor; got != 1 {
		t.Fatalf("picker down: cursor=%d want 1", got)
	}
	// pick beta: the fetcher re-scopes
	cmd := m.pickProject("beta")
	if cmd == nil {
		t.Fatal("pickProject must refetch")
	}
	if m.cfg.Project != "beta" || m.view != viewRuns {
		t.Fatalf("pick did not re-root: project=%q view=%d", m.cfg.Project, m.view)
	}
	// picking the same project just closes the picker
	m2 := loadedModel(t)
	m2 = update(m2, key(":"))
	for _, r := range "projects" {
		m2 = update(m2, key(string(r)))
	}
	m2 = update(m2, key("enter"))
	if got := m2.pickProject("acme"); got != nil {
		t.Fatal("same-project pick should not refetch")
	}
	if m2.view != viewRuns {
		t.Fatal("same-project pick should return to runs")
	}
}

// TestModelWizardFlow — missing -a prompts, submit re-enters connected
// mode; missing -p lands on the picker.
func TestModelWizardFlow(t *testing.T) {
	m := New(Config{Base: "", Project: "", Theme: "dark"})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	if m.view != viewWizardURL {
		t.Fatalf("empty config must open the wizard: %d", m.view)
	}
	if !strings.Contains(m.View(), "server URL") {
		t.Fatal("wizard pane missing the URL prompt")
	}
	if !strings.Contains(m.View(), defaultServerURL) {
		t.Fatal("wizard pane missing the prefilled default URL")
	}
	m = update(m, key("ctrl+u")) // clear the prefill
	for _, r := range "127.0.0.1:9999" {
		m = update(m, key(string(r)))
	}
	m = update(m, key("enter"))
	if m.cfg.Base != "http://127.0.0.1:9999" {
		t.Fatalf("wizard URL: %q", m.cfg.Base)
	}
	if m.view != viewPicker || m.picker == nil || !m.picker.wizard {
		t.Fatalf("wizard submit with no project must open the picker: %d", m.view)
	}
	m = update(m, projectsMsg{rows: []ProjectRow{{ID: "acme", Name: "Acme"}}})
	cmd := m.pickProject("acme")
	if cmd == nil || m.view != viewRuns || !m.begun {
		t.Fatal("wizard pick must begin the connected session")
	}
	// URL-remembered: the config keeps it for the whole session
	if m.cfg.Base != "http://127.0.0.1:9999" {
		t.Fatalf("base lost: %q", m.cfg.Base)
	}
}

func TestModelEmptyState(t *testing.T) {
	m := newTestModel()
	v := m.View()
	if !strings.Contains(v, "no testruns yet") {
		t.Fatalf("empty state: %q", v)
	}
}
