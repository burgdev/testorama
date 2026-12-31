package tui

// model_test.go — the ELM reducer under test (add-tui-v2): list load +
// quick filters, the unified navigation law (arrows AND j/k move every
// table — the shipped slice-1 bug), drill-down navigation through the
// new view set (run detail → result detail), SSE folding (no feed pane
// to maintain anymore), command mode, search mode, the wizard and the
// project picker — all through Update with synthetic messages.

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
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
	// the CLASSIC one-pane-at-a-time flow (<100 cols): runs → run detail
	// → full-screen result → esc esc (the wide split has its own tests)
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30})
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
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30}) // classic flow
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
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30}) // classic flow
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

// TestSettleFlashDecay — a live run's SSE settle on the runs list arms
// the settle flash (4.6): the settled row lights (its table index +
// tint), the matching decay tick clears it, a stale tick does not, an
// already-finished run never arms, and an expired flash renders off.
func TestSettleFlashDecay(t *testing.T) {
	m := loadedModel(t)
	if m.table.flash != -1 {
		t.Fatalf("flash must start off: %d", m.table.flash)
	}
	// l3 is live in the fixture — its finish settles the row
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.finished",
		payload: ssePayload{TestRun: "l3", Reason: "explicit", Verdict: "passed",
			Counters: &Counts{Passed: 12, Total: 12}}})
	if m.settleID != "l3" {
		t.Fatalf("settle not armed: %q", m.settleID)
	}
	if m.table.flash != 2 { // third row of the fixture
		t.Fatalf("flash row: %d", m.table.flash)
	}
	// the tint renders on the settled row — under a STYLED theme (the
	// test env resolves Ascii/plain, where the parity law emits zero
	// escapes and no tint at all)
	styledR, _ := styledRenderer()
	styled := NewTheme("dark", styledR)
	if !strings.Contains(m.table.view(styled), styled.settleFlashSeq()) {
		t.Fatal("the settled row must carry the flash tint")
	}
	if strings.Contains(m.table.view(m.theme), "\x1b[") {
		t.Fatal("plain theme must render zero escapes (the parity law)")
	}
	// a stale tick (another arm's) must not clear a newer flash
	m = update(m, settleFlashMsg{id: "other"})
	if m.settleID != "l3" || m.table.flash != 2 {
		t.Fatalf("stale tick must not decay the live flash: %q %d", m.settleID, m.table.flash)
	}
	// the matching tick decays: state off, tint gone
	m = update(m, settleFlashMsg{id: "l3"})
	if m.settleID != "" || m.table.flash != -1 {
		t.Fatalf("flash must decay: %q %d", m.settleID, m.table.flash)
	}
	if strings.Contains(m.table.view(styled), styled.settleFlashSeq()) {
		t.Fatal("the tint must be gone after the decay tick")
	}
	// a finish for an ALREADY-finished run settles nothing
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.finished",
		payload: ssePayload{TestRun: "l1", Verdict: "failed"}})
	if m.settleID != "" || m.table.flash != -1 {
		t.Fatalf("an already-finished run must not arm: %q %d", m.settleID, m.table.flash)
	}
	// expiry by time: an armed flash past its TTL renders off even
	// before the tick lands (the rebuild-side truth)
	m.runs[2].Lifecycle = "live"
	m = update(m, sseMsg{kind: sseFrame, event: "testrun.finished",
		payload: ssePayload{TestRun: "l3", Verdict: "passed"}})
	if m.settleID != "l3" {
		t.Fatal("a re-live run's settle must arm again")
	}
	m.settleAt = timeNow().Add(-settleFlashTTL - time.Second)
	m.rebuildTable()
	if m.table.flash != -1 {
		t.Fatalf("expired flash must render off: %d", m.table.flash)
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

// --- 2.3: the split view ------------------------------------------------------

// wideDetailModel opens the run detail at split width (120 cols) with
// two results loaded and the cursor on row 0.
func wideDetailModel(t *testing.T) *Model {
	t.Helper()
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 120, Height: 34})
	m = update(m, key("enter"))
	if !m.splitCapable() {
		t.Fatal("120 cols must be split-capable")
	}
	return update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly", Verdict: "failed"}},
		results: []ResultRow{
			{ID: "r1", Name: "login", FullName: "acme.Login", Status: "failed", Duration: 10, Message: "boom"},
			{ID: "r2", Name: "search", FullName: "acme.Search", Status: "passed", Duration: 20},
		}, total: 2})
}

// driveCmd executes one tea.Cmd and folds its message back in.
func driveCmd(m *Model, cmd tea.Cmd) *Model {
	if cmd == nil {
		return m
	}
	return update(m, cmd())
}

func TestSplitViewFollowFocusToggle(t *testing.T) {
	m := wideDetailModel(t)

	// the empty state before anything is followed: filter to a status
	// with no rows → no selection → the web-parity select-a-test pane
	m = update(m, key("4")) // broken: none
	if v := m.View(); !strings.Contains(v, "select a test") {
		t.Fatalf("no-selection state must show the empty pane:\n%s", v)
	}
	m = update(m, key("1")) // all

	// enter: focus the detail, load the followed row NOW (cache miss →
	// the preview fetch; previewMsg lands the side pane)
	m = driveCmd(m, key2cmd(m, "enter"))
	if m.detail.focus != focusDetail {
		t.Fatal("enter at split width must focus the detail pane")
	}
	m = update(m, previewMsg{runID: "l1", rowID: "r1",
		doc: resultDetailDoc{ID: "r1", Name: "login", FullName: "acme.Login", Status: "failed"}})
	if m.detail.side == nil || !m.detail.side.loaded {
		t.Fatalf("the side pane must load the followed result: %+v", m.detail.side)
	}
	if v := m.View(); !strings.Contains(v, "TEST BODY") || !strings.Contains(v, "acme.Login") {
		t.Fatalf("side pane must render the detail:\n%s", v)
	}
	// the fullName rides the side pane; the LIST row shows Name
	if v := m.View(); !strings.Contains(v, "login") {
		t.Fatal("the list row must show Name")
	}

	// tab: back to the list; j parks on r2; the debounced tick loads it
	m = update(m, key("tab"))
	if m.detail.focus != focusList {
		t.Fatal("tab must refocus the list")
	}
	m = update(m, key("j"))
	seq := m.detail.previewSeq
	if seq == 0 {
		t.Fatal("cursor move must arm the preview debounce")
	}
	// a STALE tick (old seq) must not fetch
	m = update(m, previewTickMsg{seq: seq - 1})
	if m.detail.side.row.ID != "r1" {
		t.Fatal("stale tick must not change the side pane")
	}
	// the CURRENT tick: cache miss for r2 → fetch cmd
	m = driveCmd(m, func() tea.Msg { return previewTickMsg{seq: seq} })
	if m.detail.side.row.ID != "r1" {
		t.Fatal("tick must not swap the pane before the doc lands")
	}
	m = update(m, previewMsg{runID: "l1", rowID: "r2", doc: resultDetailDoc{ID: "r2", Status: "passed"}})
	if m.detail.side == nil || m.detail.side.row.ID != "r2" {
		t.Fatalf("the side pane must follow the cursor: %+v", m.detail.side)
	}
	// r1 is cached: parking back on it loads instantly (no fetch)
	m = update(m, key("k"))
	seq = m.detail.previewSeq
	m = update(m, previewTickMsg{seq: seq})
	if m.detail.side.row.ID != "r1" || m.loading {
		t.Fatalf("cache hit must load instantly: side=%v loading=%v", m.detail.side.row.ID, m.loading)
	}

	// e: hide the list — the detail goes full width
	m = update(m, key("e"))
	if !m.detail.listOff || m.detail.focus != focusDetail {
		t.Fatal("[e] must hide the list and focus the detail")
	}
	if v := m.View(); strings.Contains(v, "results [e]") {
		t.Fatal("the list box must be gone")
	}
	// e again: the list returns with focus
	m = update(m, key("e"))
	if m.detail.listOff || m.detail.focus != focusList {
		t.Fatal("[e] again must restore the list with focus")
	}
}

// key2cmd routes one key through Update and returns the issued command.
func key2cmd(m *Model, s string) tea.Cmd {
	_, cmd := m.Update(key(s))
	return cmd
}

func TestSplitNarrowKeepsClassicFlow(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 96, Height: 30}) // <100
	m = update(m, key("enter"))
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly"}},
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed"}}})
	if m.splitCapable() {
		t.Fatal("96 cols is one-pane-at-a-time")
	}
	m = update(m, key("enter"))
	if m.view != viewResultDetail || m.result == nil {
		t.Fatalf("narrow enter must open the full-screen result: %d %+v", m.view, m.result)
	}
}

// --- 2.4: the grouped tree + the picker ----------------------------------------

func rootTreeDoc() TreeResult {
	doc := TreeResult{GroupBy: "package", Results: 16}
	doc.Children = []TreeNode{
		{Type: "group", Key: "pkg/a", Name: "pkg/a", Path: "pkg/a", Expandable: true,
			Counters: Counts{Passed: 9, Failed: 2, Total: 11}},
		{Type: "group", Key: "pkg/b", Name: "pkg/b", Path: "pkg/b", Expandable: true,
			Counters: Counts{Passed: 5, Total: 5}},
	}
	return doc
}

func TestGroupedModeTreeDepthAndCounts(t *testing.T) {
	m := wideDetailModel(t)
	// the project default arrives (the open-detail prefetch)
	m = update(m, groupingsMsg{defaultBy: "package",
		tabs: []GroupingTab{{Key: "suite", Label: "Suites"}, {Key: "package", Label: "Packages"}}})
	if m.groupDefault != "package" {
		t.Fatalf("groupings must cache the default: %q", m.groupDefault)
	}
	// [g] enters grouped mode with the PROJECT default (never hardcoded)
	m = driveCmd(m, key2cmd(m, "g"))
	if !m.detail.grouped || m.detail.groupBy != "package" {
		t.Fatalf("[g] must group by the project default: %q", m.detail.groupBy)
	}
	m = update(m, treeMsg{runID: "l1", doc: rootTreeDoc()})
	d := m.detail
	if !d.tree.loaded || len(d.tree.flat) != 2 {
		t.Fatalf("root level: %+v", d.tree)
	}
	if d.tree.results != 16 {
		t.Fatalf("root fetch sets the run count: %d", d.tree.results)
	}
	// expand pkg/a: children splice at depth 1 (the depth:0 bug)
	childDoc := TreeResult{GroupBy: "package", Node: "pkg/a", Results: 11}
	childDoc.Children = []TreeNode{
		{Type: "result", Path: "pkg/a/login", Result: &ResultRow{ID: "r1", Name: "login", FullName: "acme.Login", Status: "failed"}},
		{Type: "group", Key: "pkg/a/sub", Name: "sub", Path: "pkg/a/sub", Expandable: true},
	}
	m = update(m, treeMsg{runID: "l1", node: "pkg/a", doc: childDoc})
	for _, n := range d.tree.flat {
		if n.tn.Path == "pkg/a" && n.depth != 0 {
			t.Fatalf("root children stay depth 0: %+v", n)
		}
		if (n.tn.Path == "pkg/a/login" || n.tn.Path == "pkg/a/sub") && n.depth != 1 {
			t.Fatalf("expanded children must indent (depth 1): %s depth %d", n.tn.Path, n.depth)
		}
	}
	// the per-level count overwrite: the child fetch's Results (11) must
	// NOT drift the header count (16)
	if d.tree.results != 16 {
		t.Fatalf("child fetch must not overwrite the run count: %d", d.tree.results)
	}
	// the leaf feeds the follow (the side pane tracks the tree cursor)
	d.tree.cursor = indexByPath(d.tree, "pkg/a/login")
	if row := m.followRow(); row == nil || row.ID != "r1" {
		t.Fatalf("the tree leaf must be followable: %+v", row)
	}
	// [r] keeps the reader's place: refresh splices saved subtrees and
	// restores the cursor path
	d.tree.cursor = indexByPath(d.tree, "pkg/a/sub")
	m = driveCmd(m, key2cmd(m, "r"))
	if d.tree.refreshKeep != "pkg/a/sub" || len(d.tree.refreshSaved) == 0 {
		t.Fatalf("refresh must snapshot place: keep=%q saved=%d", d.tree.refreshKeep, len(d.tree.refreshSaved))
	}
	fresh := rootTreeDoc()
	fresh.Children = fresh.Children[:1] // the server returns the same root
	m = update(m, treeMsg{runID: "l1", doc: fresh})
	if d.tree.cursor != indexByPath(d.tree, "pkg/a/sub") {
		t.Fatalf("refresh must restore the cursor: %d", d.tree.cursor)
	}
	if !findSuiteNode(d.tree.roots, "pkg/a").expanded {
		t.Fatal("refresh must keep expanded subtrees")
	}
	// [g] again → flat; esc from grouped exits ONE step (to the flat
	// list, not the runs list — the esc-too-far fix)
	m = update(m, key("g"))
	if d.grouped {
		t.Fatal("[g] must toggle back to flat")
	}
	m = update(m, key("g"))
	m = update(m, treeMsg{runID: "l1", doc: rootTreeDoc()})
	m = update(m, key("esc"))
	if d.grouped || m.view != viewRunDetail {
		t.Fatalf("esc from grouped must exit ONE step (flat list, same view): grouped=%v view=%d", d.grouped, m.view)
	}
	m = update(m, key("esc"))
	if m.view != viewRuns || m.detail != nil {
		t.Fatal("the second esc pops to the runs list")
	}
}

// TestGroupingsHideAllIsAResult pins the fix-round law: an EMPTY tab
// list (grouping_options=[], the stored hide-all) is a REAL answer —
// the TUI must not mistake it for a failed fetch and resurrect the
// canonical trio (the web offers only Flat there; the trio would
// contradict the settings). Only a fetch ERROR falls back. [g] under
// the hide-all still floors to suite (the TUI's grouped view needs a
// grouper).
func TestGroupingsHideAllIsAResult(t *testing.T) {
	m := wideDetailModel(t)
	// empty list, no error → stays empty (no canonical trio)
	m = update(m, groupingsMsg{tabs: []GroupingTab{}})
	if len(m.groupTabs) != 0 {
		t.Fatalf("empty groupings fell back to the trio: %+v — only a fetch ERROR may fall back", m.groupTabs)
	}
	// a fetch error still falls back (older server without the endpoint)
	m = update(m, groupingsMsg{tabsErr: errors.New("boom")})
	if len(m.groupTabs) == 0 {
		t.Fatal("fetch error must fall back to the canonical trio")
	}
	// [g] under the hide-all refuses honestly: no tab exists to group
	// by — the toast names the setting, the view stays flat
	m2 := wideDetailModel(t)
	m2 = update(m2, groupingsMsg{tabs: []GroupingTab{}})
	m2 = driveCmd(m2, key2cmd(m2, "g"))
	if m2.detail.grouped {
		t.Fatal("[g] under the hide-all must NOT enter grouped mode (nothing to group by)")
	}
	if m2.toast == "" {
		t.Fatal("[g] under the hide-all must toast the settings hint")
	}
}

func indexByPath(s *treeState, path string) int {
	for i, n := range s.flat {
		if n.tn.Path == path {
			return i
		}
	}
	return -1
}

func TestGroupPickerAndSuitesFold(t *testing.T) {
	m := wideDetailModel(t)
	m = update(m, groupingsMsg{defaultBy: "package",
		tabs: []GroupingTab{{Key: "suite", Label: "Suites"}, {Key: "package", Label: "Packages"}}})

	// [G] opens the picker: modal, fed by the settings tabs
	m = update(m, key("G"))
	if !m.detail.picker || len(m.detail.pickerTabs) != 2 {
		t.Fatalf("[G] must open the tab picker: %+v", m.detail.pickerTabs)
	}
	if v := m.View(); !strings.Contains(v, "grouping [G]") || !strings.Contains(v, "Suites") {
		t.Fatalf("picker must render the tabs:\n%s", v)
	}
	// enter applies: the tree resets under the picked grouping
	m = driveCmd(m, key2cmd(m, "enter"))
	if m.detail.grouped != true || m.detail.groupBy != "package" {
		t.Fatalf("picker enter must apply the pick: %q", m.detail.groupBy)
	}
	// esc cancels without applying
	m = update(m, key("G"))
	m = update(m, key("j"))
	m = update(m, key("esc"))
	if m.detail.picker {
		t.Fatal("esc must close the picker")
	}

	// :suites folds into the run detail (the screen is gone): from the
	// runs list it opens the selected run's detail straight grouped
	m2 := loadedModel(t)
	m2 = update(m2, tea.WindowSizeMsg{Width: 120, Height: 34})
	m2 = update(m2, key(":suites")) // pasted command fills the buffer
	m2 = driveCmd(m2, key2cmd(m2, "enter"))
	if m2.view != viewRunDetail || m2.detail == nil || !m2.detail.grouped {
		t.Fatalf(":suites must open the run detail grouped: view=%d grouped=%v", m2.view, m2.detail != nil && m2.detail.grouped)
	}
	if strings.Contains(m2.View(), "suites ·") {
		t.Fatal("the old suites screen must be gone")
	}
}

// TestResultListRowsShowName — the list/tree label is Name (2.4); the
// fullName rides the detail pane.
func TestResultListRowsShowName(t *testing.T) {
	m := wideDetailModel(t)
	m.rebuildDetailTable()
	if m.detail.table.len() < 1 {
		t.Fatal("no rows")
	}
	row := m.detail.table.row(0)
	if !strings.Contains(strings.Join(row, ""), "login") || strings.Contains(strings.Join(row, ""), "acme.Login") {
		t.Fatalf("list rows must show Name, not FullName: %q", strings.Join(row, ""))
	}
}

// TestSettingsDefaultGroupingWrite — the settings screen's one
// project-plane write: [↵] opens the picker, the pick issues the PUT,
// the saved settings update the screen + the grouped mode's default.
func TestSettingsDefaultGroupingWrite(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key(":settings"))
	m = update(m, key("enter"))
	m = update(m, settingsInfoMsg{report: ReportSettings{ProjectID: "acme", DefaultGroupBy: "package"}})
	if !strings.Contains(m.View(), "default grouping") || !strings.Contains(m.View(), "package") {
		t.Fatalf("the General section must show the default grouping:\n%s", m.View())
	}
	// [↵] opens the picker (cursor on the current value)
	m = update(m, key("enter"))
	if !m.set.picker || m.set.pickerCur < 0 {
		t.Fatal("[↵] on General must open the grouping picker")
	}
	// move + apply → the PUT flies (NOT driven: the test base is
	// unreachable; the issued cmd + the saved landing are the contract)
	m = update(m, key("j"))
	_, cmd := m.Update(key("enter"))
	if cmd == nil || !m.set.saving {
		t.Fatal("applying a pick must issue the PUT and mark saving")
	}
	m = update(m, settingsSavedMsg{cfg: ReportSettings{DefaultGroupBy: "behaviors"}})
	if m.set.saving || m.set.report.DefaultGroupBy != "behaviors" || m.groupDefault != "behaviors" {
		t.Fatalf("the save must land: %+v default=%q", m.set.report, m.groupDefault)
	}
	if !strings.Contains(m.toast, "behaviors") {
		t.Fatalf("the save toast: %q", m.toast)
	}
}

// --- 2.8: the viewer (4.1) + dashboards (4.4) -------------------------------

func TestAttViewerOpensHighlightsAndLinks(t *testing.T) {
	m := wideDetailModel(t)
	att := attMeta{ID: "h1", OriginalName: "conf.json", ContentType: "application/json", ContentLength: 20}
	m = driveCmd(m, m.openAttViewer("l1", "r1", att))
	if m.view != viewAttachment || m.att == nil {
		t.Fatalf("viewer open: %d %+v", m.view, m.att)
	}
	m = update(m, attViewMsg{runID: "l1", attID: "h1", raw: []byte("{\n  \"name\": \"suite\"\n}\n")})
	if m.att.err != nil || m.att.kind != hlJSON || len(m.att.lines) != 4 {
		t.Fatalf("apply: kind=%v lines=%d err=%v", m.att.kind, len(m.att.lines), m.att.err)
	}
	v := m.View()
	if !strings.Contains(v, "conf.json") || !strings.Contains(v, "json") {
		t.Fatalf("viewer pane missing identity:\n%s", v)
	}
	// the DIRECT web link always rides the pane (4.2's law) — the
	// canonical result-scoped API route (no awesome mount dependency)
	if !strings.Contains(v, "/api/v1/projects/acme/testruns/l1/results/r1/attachments/h1") {
		t.Fatal("the attachment's direct web link must always show")
	}
	// scrolling stays in range
	m = update(m, key("G"))
	if m.att.scroll < 0 || m.att.scroll > len(m.att.lines) {
		t.Fatalf("scroll out of range: %d", m.att.scroll)
	}
	m = update(m, key("esc"))
	if m.view != viewRunDetail || m.att != nil {
		t.Fatal("esc must pop the viewer back to its opener")
	}
}

func TestAttEditRoundTripSavesNewVersion(t *testing.T) {
	// a server that accepts the tus creation-with-upload (201) — the
	// viewer drives everything else locally
	tusHit := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/attachments/upload") {
			if r.Header.Get("Tus-Resumable") == "" || r.Header.Get("Upload-Metadata") == "" {
				t.Errorf("tus headers missing: %+v", r.Header)
			}
			tusHit = true
			w.WriteHeader(http.StatusCreated)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	m := wideDetailModel(t)
	m.fetch = newFetcher(newTestClient(srv.URL), "acme", 50)
	att := attMeta{ID: "h1", OriginalName: "note.txt", ContentType: "text/plain", ContentLength: 3}
	m = driveCmd(m, m.openAttViewer("l1", "r1", att))
	m = update(m, attViewMsg{runID: "l1", attID: "h1", raw: []byte("v1\n")})

	// [e] arms the round-trip: temp file + $EDITOR (true exits 0 at once)
	t.Setenv("EDITOR", "true")
	cmd := key2cmd(m, "e")
	if cmd == nil || m.att.editPath == "" {
		t.Fatal("[e] must arm the edit round-trip")
	}
	path := m.att.editPath
	_ = cmd // the program runtime would run the editor; deliver its exit msg
	m = update(m, execDoneMsg{label: path, editedPath: path})
	if m.toast != "unchanged — nothing to save" {
		t.Fatalf("unchanged bytes → the honest no-op toast, got %q", m.toast)
	}
	if tusHit {
		t.Fatal("unchanged bytes must not upload")
	}

	// changed bytes → the tus upload flies and lands as NEW
	if err := os.WriteFile(path, []byte("v2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	m.att.editPath = path // re-arm (the unchanged pass cleared it)
	m = driveCmd(m, m.finishAttEdit(path))
	m = update(m, attUploadedMsg{})
	if !tusHit {
		t.Fatal("changed bytes must reach the tus endpoint")
	}
	if !strings.Contains(m.toast, "NEW attachment") {
		t.Fatalf("the round-trip must toast the new-version landing: %q", m.toast)
	}
}

// TestDashKpiPassRateRoundsDown (openspec fix-rounding-csv-tui): the
// terminal's "pass rate" tile reads as the web's, rounded down to one
// decimal, so "100.0%" means every test passed.
func TestDashKpiPassRateRoundsDown(t *testing.T) {
	t.Parallel()
	m := loadedModel(t)
	for _, tc := range []struct {
		passed, total int
		want          string
	}{
		{1999, 2000, "99.9%"},
		{2000, 2000, "100.0%"},
	} {
		data := fmt.Sprintf(`{"kpi":"pass_rate","unit":"ratio","value":%v}`, float64(tc.passed)/float64(tc.total))
		lines := m.dashWidgetLines(DashWidget{ID: "w1", Type: "kpi", Title: "Pass rate"},
			&WidgetDataResult{Ref: "w1", Type: "kpi", Data: json.RawMessage(data)})
		if got := strings.Join(lines, "\n"); !strings.Contains(got, tc.want) {
			t.Errorf("%d of %d: want %s in the tile:\n%s", tc.passed, tc.total, tc.want, got)
		}
	}
}

func TestDashboardsListAndBoard(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/projects/acme/dashboards", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":[{"id":"b1","projectId":"acme","name":"Last test runs","scope":"template","doc":{"version":1,"name":"Last test runs","widgets":[
			{"id":"w1","type":"kpi","title":"Pass rate","query":{"source":"runs","metric":"pass_rate","window":{}}},
			{"id":"w2","type":"verdict-trend","title":"Trend","query":{"source":"runs","window":{"limit":20}}}
		]}}]}`)
	})
	mux.HandleFunc("/api/v1/projects/acme/dashboards/data", func(w http.ResponseWriter, r *http.Request) {
		// the REAL envelope (the server's routes_dashboards.go + the web's
		// fetchWidgetData): {"data":{"results":[…]}} — the bug-1 crash was
		// this fake mirroring the TUI's wrong bare-array assumption
		fmt.Fprint(w, `{"data":{"results":[
			{"ref":"w1","type":"kpi","data":{"kpi":"pass_rate","value":0.9375,"unit":"ratio","testrunId":"r1","createdAt":1793827710637}},
			{"ref":"w2","type":"verdict-trend","data":[{"testrunId":"r1","title":"s1","createdAt":1,"counts":{"passed":9,"failed":2,"total":12}},{"testrunId":"r2","title":"s2","createdAt":2,"counts":{"passed":12,"total":12}}]}
		]}}`)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	m := loadedModel(t)
	m.fetch = newFetcher(newTestClient(srv.URL), "acme", 50)
	m = driveCmd(m, key2cmd(m, ":dashboards"))
	m = update(m, key("enter"))
	if m.view != viewDashboards || m.dash == nil {
		t.Fatalf(":dashboards: %d %+v", m.view, m.dash)
	}
	m = update(m, dashListMsg{boards: []DashBoard{{
		ID: "b1", Name: "Last test runs", Scope: "template",
	}}})
	m.dash.boards[0].Doc.Widgets = []DashWidget{
		{ID: "w1", Type: "kpi", Title: "Pass rate"},
		{ID: "w2", Type: "verdict-trend", Title: "Trend"},
	}
	if v := m.View(); !strings.Contains(v, "Last test runs") {
		t.Fatalf("board list: \n%s", v)
	}
	// driveCmd runs the REAL fetch→decode→msg path against the fake
	// server above (which answers with the REAL envelope) — no
	// hand-injected dashDataMsg: the envelope's shape is what's under
	// test here (bug 1: the decode once crashed on .data)
	m = driveCmd(m, key2cmd(m, "enter"))
	if m.dash.dataErr != "" {
		t.Fatalf("dashboards/data decode: %s", m.dash.dataErr)
	}
	if len(m.dash.widgets) != 2 {
		t.Fatalf("widgets landed: %d want 2", len(m.dash.widgets))
	}
	v := m.View()
	// 0.9375 reads rounded down, never "93.8%"
	if !strings.Contains(v, "93.7%") || !strings.Contains(v, "Pass rate") {
		t.Fatalf("KPI tile: \n%s", v)
	}
	if !strings.Contains(v, "2 runs") {
		t.Fatalf("sparkline summary: \n%s", v)
	}
	// esc closes the board first, then the screen (one step out)
	m = update(m, key("esc"))
	if m.dash.openID != "" || m.view != viewDashboards {
		t.Fatal("esc closes the board first")
	}
	m = update(m, key("esc"))
	if m.view == viewDashboards {
		t.Fatal("the second esc leaves the screen")
	}
}
