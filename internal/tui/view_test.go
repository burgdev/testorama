package tui

// view_test.go — the rendered screens (add-tui-v2): list with verdict
// column + known/new split + the status legend overlay, the run detail
// with the result table, the result detail's three stage groups, the
// command bar, width degradation, and the plain-parity law (Ascii
// renderer ⇒ zero ANSI escapes in the whole screen). The live-feed pane
// is GONE — its absence is pinned too.

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func TestViewListShowsVerdictsAndSplit(t *testing.T) {
	m := loadedModel(t)
	v := m.View()
	for _, want := range []string{
		"Testorama", "acme", // header
		"failed", "unstable", // verdict column (row values)
		"live",           // lifecycle column
		"✓9", "✗2", "↷1", // the symbol counts live IN the table now
		"known/new",                // split column header
		"nightly", "ci#7", "smoke", // names (title + external-ref fallback)
	} {
		if !strings.Contains(v, want) {
			t.Errorf("list view missing %q", want)
		}
	}
	// the legend overlay: the selected run's totals + modifiers (the
	// per-status ✓✗✱↷ live in the table rows themselves)
	for _, want := range []string{"✓9", "✗2", "↷1", "= 12", "⚑ 1", "★ 1", "✦ 1"} {
		if !strings.Contains(v, want) {
			t.Errorf("legend missing %q", want)
		}
	}
	// the feed pane is gone
	if strings.Contains(v, "live feed") {
		t.Error("the live-feed pane must be gone (SSE silently ticks the table)")
	}
	if strings.ContainsRune(v, 0x1b) {
		t.Error("plain (non-TTY) renderer must emit zero ANSI escapes")
	}
}

// TestViewListRunShortIDAndNoResults (fix-honest-verdicts, audit C1+
// T2): the runs table carries the RUN- short-id column — two
// same-titled runs stay distinguishable by their ULID tails — and a
// finished empty run reads the NEUTRAL "no results" word, never a
// green passed (same word every web surface shows).
func TestViewListRunShortIDAndNoResults(t *testing.T) {
	rows := []RunRow{
		{ID: "run_01M6VZA2NM02VB4BP69STV7QT7", Title: "Python demo suite #1", Lifecycle: "finished", Verdict: "no-results",
			Counters: Counts{}},
		{ID: "run_01M6VZA2NM02VB4BP69STV7AAA", Title: "Python demo suite #1", Lifecycle: "finished", Verdict: "passed",
			Counters: Counts{Passed: 3, Total: 3}},
	}
	wide := update(newTestModel(), tea.WindowSizeMsg{Width: 120, Height: 30})
	wide = update(wide, runsMsg{rows: rows, total: 2, fetched: time.Now()})
	v := wide.View()
	// the short-id column: both ULID tails render (same-titled runs
	// distinguishable), full ids never do.
	for _, want := range []string{"RUN-STV7QT7", "RUN-STV7AAA"} {
		if !strings.Contains(v, want) {
			t.Errorf("wide list missing short id %q", want)
		}
	}
	if strings.Contains(v, "run_01M6VZA2NM02VB4BP69STV7QT7") {
		t.Error("wide list must not render the full id")
	}
	// the empty run reads the neutral word, and it is not a passed.
	if !strings.Contains(v, "no results") {
		t.Error("wide list missing the no-results word")
	}
	if i := strings.Index(v, "no results"); i >= 0 && strings.Contains(v[i:i+14], "passed") {
		t.Error("no-results row must never render passed")
	}

	// narrow width: the run column drops (title keeps its space), the
	// no-results word stays.
	narrow := update(newTestModel(), tea.WindowSizeMsg{Width: 52, Height: 24})
	if tw := narrow.tableWidth(); tw >= 60 {
		t.Fatalf("setup: table width %d must sit under the run-column budget", tw)
	}
	narrow = update(narrow, runsMsg{rows: rows, total: 2, fetched: time.Now()})
	nv := narrow.View()
	if strings.Contains(nv, "RUN-") {
		t.Error("narrow list must drop the run column")
	}
	if !strings.Contains(nv, "no results") {
		t.Error("narrow list missing the no-results word")
	}
}

func TestViewDetailShowsFacts(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30}) // the single-pane facts layout
	m = update(m, key("enter"))                             // row 0: nightly, failed
	d := RunDetail{}
	d.ID = "l1"
	d.Title = "nightly"
	d.ExternalRef = "ci#42"
	d.Lifecycle = "finished"
	d.Verdict = "failed"
	d.CreatedAt = time.Now().Add(-time.Hour).UnixMilli()
	d.StartedAt = time.Now().Add(-time.Hour).UnixMilli()
	d.FinishedAt = time.Now().Add(-55 * time.Minute).UnixMilli()
	d.Counters = Counts{Passed: 5, Failed: 2, Total: 8, KnownFails: 1, NewFails: 1}
	d.KnownFailsResolvedSince = 1
	d.Properties = map[string]string{
		"executor.type": "jenkins", "executor.name": "ci-box",
		"build.name": "nightly", "build.order": "42",
		"build.url": "https://ci.example.test/n/42", "report.url": "https://ci.example.test/n/42/report",
	}
	m = update(m, detailMsg{id: "l1", run: d,
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed", Duration: 1200, Message: "boom"}}})
	v := m.View()
	for _, want := range []string{
		"nightly", "l1", // title + id
		"failed", "finished", // chips
		"✓ 5", "✗ 2", "⚑ 1", // legend line (detail keeps the spaced form)
		"⚑ 1 known", "★ 1 new", // split
		"1 known resolved",                               // live badge (the compact header folds it)
		"55m",                                            // duration value (runDuration at the test's clock)
		"executor jenkins", "ci-box", "build nightly#42", // executor line
		"acme.Login", "1.2s", // results table
	} {
		if !strings.Contains(v, want) {
			t.Errorf("detail view missing %q", want)
		}
	}
}

func TestViewResultDetailTree(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30}) // the full-screen result view
	m = update(m, key("enter"))
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly", Verdict: "failed"}},
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed", Duration: 1200, Message: "boom\nsecond"}}})
	m = update(m, key("enter"))
	doc := resultDetailDoc{ID: "r1", Name: "Login", FullName: "acme.Login", Status: "failed", Duration: 1200}
	doc.Setup = []stepNode{{Name: "start container", Status: "passed", Duration: 250}}
	doc.Steps = []stepNode{
		{Name: "open login page", Status: "passed", Duration: 100, Steps: []stepNode{{Name: "navigate", Status: "passed", Duration: 90}}},
		{Name: "submit credentials", Status: "failed", Duration: 1100, Parameters: []paramPair{{Name: "browser", Value: "chrome"}}},
	}
	doc.Teardown = []stepNode{{Name: "dump logs", Status: "broken", Duration: 40}}
	doc.Error.Message = "boom"
	doc.Error.Trace = "Error: boom\n  at login.go:42\n  at case.go:7"
	doc.Parameters = []paramPair{{Name: "env", Value: "staging"}}
	doc.Attachments = []attLink{{Link: attMeta{ID: "h1", OriginalName: "log.txt", ContentType: "text/plain", ContentLength: 123}}}
	doc.History = []histEntry{{ID: "run-prev", Status: "passed", Timestamp: time.Now().Add(-time.Hour).UnixMilli(), Duration: 900}}
	doc.TestCase.ID = "case-1"
	m = update(m, resultDetailMsg{runID: "l1", rowID: "r1", doc: doc})
	v := m.View()
	for _, want := range []string{
		"acme.Login",
		"SET UP", "TEST BODY", "TEAR DOWN", "ATTACHMENTS",
		"start container", "open login page", "navigate", "submit credentials", "dump logs",
		"browser=chrome",               // step parameters
		"params [env=staging]",         // result parameters
		"error boom", "at login.go:42", // error block + trace
		"log.txt", "text/plain", "123B", // attachment row (name, mime, size)
		"history (newest first, ages):", "✓", // history strip
		"o", // open hint
	} {
		if !strings.Contains(v, want) {
			t.Errorf("result detail missing %q", want)
		}
	}
	// toggle: enter on the first step group collapses it
	before := len(m.result.tree.flat)
	m = update(m, key("enter")) // cursor on row 0 = SET UP group → toggle
	if len(m.result.tree.flat) >= before {
		t.Fatalf("enter on a group must collapse: %d → %d", before, len(m.result.tree.flat))
	}
}

func TestViewCasesAndHistory(t *testing.T) {
	m := loadedModel(t)
	m.cases = &casesState{}
	m = update(m, casesMsg{rows: []CaseRow{
		{ID: "c1", FullName: "acme.Login", CurrentStatus: "failed", Runs: 12, FlakyPct: 0.17, LastSeen: time.Now().Add(-time.Hour).UnixMilli()},
		{ID: "c2", FullName: "acme.Search", CurrentStatus: "passed", Runs: 9},
	}, total: 2})
	m = update(m, key(":"))
	for _, r := range "cases" {
		m = update(m, key(string(r)))
	}
	m = update(m, key("enter"))
	v := m.View()
	for _, want := range []string{"acme.Login", "acme.Search", "failed", "17%", "12"} {
		if !strings.Contains(v, want) {
			t.Errorf("cases view missing %q", want)
		}
	}
	// enter → case history
	m = update(m, key("enter"))
	m = update(m, historyMsg{caseID: "c1", rows: []HistoryRow{
		{ResultRow: ResultRow{ID: "r9", Status: "failed", Duration: 800}, TestRun: struct {
			ID          string `json:"id"`
			ExternalRef string `json:"externalRef"`
			Title       string `json:"title"`
			Lifecycle   string `json:"lifecycle"`
			Verdict     string `json:"verdict"`
			CreatedAt   int64  `json:"createdAt"`
		}{ID: "l1", Title: "nightly"}},
	}, total: 1})
	v = m.View()
	for _, want := range []string{"nightly", "failed", "800ms"} {
		if !strings.Contains(v, want) {
			t.Errorf("case history missing %q", want)
		}
	}
}

func TestViewCommandBarAndSearchBar(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key(":"))
	m = update(m, key("t"))
	m = update(m, key("e"))
	v := m.View()
	if !strings.Contains(v, "testruns") || !strings.Contains(v, "testcases") {
		t.Fatalf("command completions missing: %q", v)
	}
	if !strings.Contains(v, "tab complete") {
		t.Fatal("command bar hints missing")
	}
	m2 := loadedModel(t)
	m2 = update(m2, key("/"))
	m2 = update(m2, key("s"))
	if !strings.Contains(m2.View(), "match(es)") {
		t.Fatal("search bar match count missing")
	}
}

func TestViewSettingsSections(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key(":"))
	for _, r := range "settings" {
		m = update(m, key(string(r)))
	}
	m = update(m, key("enter"))
	if m.view != viewSettings || m.set == nil {
		t.Fatalf(":settings: view=%d set=%v", m.view, m.set)
	}
	v := m.View()
	for _, want := range []string{
		"Project · General", "User · My preferences", "Global · Runtime", "Client · TUI facts",
		"default grouping", "set [↵]",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("settings missing %q", want)
		}
	}
	// sections move; Global · Runtime carries the server rows
	m = update(m, key("j"))
	m = update(m, key("j"))
	for _, want := range []string{"server", "health", "api key"} {
		if !strings.Contains(m.View(), want) {
			t.Errorf("runtime section missing %q", want)
		}
	}
	// the Client section points at help [?] (no keybindings copy drift)
	m = update(m, key("j"))
	if !strings.Contains(m.View(), "help [?]") {
		t.Error("the keybindings copy must be help [?]")
	}
	// dashboards is BACK as a real read-only screen (4.4): the command
	// opens it, and the old placeholder wording is gone
	m = update(m, key("esc"))
	m = update(m, key(":dashboards"))
	m = update(m, key("enter"))
	if m.view != viewDashboards || m.dash == nil {
		t.Fatalf(":dashboards must open the read-only screen: %d", m.view)
	}
	if strings.Contains(m.View(), "roadmap") {
		t.Error("the dead-end placeholder must stay gone")
	}
}

func TestViewWidthDegradation(t *testing.T) {
	// columns drop at 64/76; nothing panics down to a 20×4 terminal; no
	// feed pane at any width.
	for _, c := range []struct{ w, h int }{{200, 40}, {100, 30}, {99, 30}, {80, 24}, {70, 24}, {50, 20}, {20, 4}} {
		m := newTestModel()
		m.Update(tea.WindowSizeMsg{Width: c.w, Height: c.h})
		m = update(m, runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
		v := m.View()
		if strings.Contains(v, "live feed") {
			t.Errorf("%dx%d: feed pane must never appear", c.w, c.h)
		}
		if tw := m.tableWidth(); tw >= 76 && !strings.Contains(v, "known/new") {
			t.Errorf("%dx%d: known/new column missing at table width %d", c.w, c.h, tw)
		}
		if tw := m.tableWidth(); tw < 64 && strings.Contains(v, "known/new") {
			t.Errorf("%dx%d: known/new column must drop at table width %d", c.w, c.h, tw)
		}
		for _, line := range strings.Split(v, "\n") {
			if len([]rune(line)) > c.w+2 { // borders/padding tolerance
				t.Errorf("%dx%d: line exceeds width (%d): %.40s", c.w, c.h, len([]rune(line)), line)
			}
		}
	}
}

func TestViewHelpOverlay(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("?"))
	v := m.View()
	for _, want := range []string{"arrows AND vim", ":", "search", "mouse", "quit"} {
		if !strings.Contains(v, want) {
			t.Errorf("help overlay missing %q", want)
		}
	}
}

func TestViewErrorAndLoadingLines(t *testing.T) {
	m := loadedModel(t)
	m = update(m, runsMsg{err: errString("connection refused"), fetched: time.Now()})
	if !strings.Contains(m.View(), "connection refused") {
		t.Fatal("error line missing")
	}
	m2 := loadedModel(t)
	m2.loading = true
	if !strings.Contains(m2.View(), "loading") {
		t.Fatal("loading line missing")
	}
}

// errString keeps runsMsg's error field typed without importing errors
// sugar into the test.
type errString string

func (e errString) Error() string { return string(e) }

func TestStyledRendererStillStructured(t *testing.T) {
	// Force a color profile: same content renders (color escapes allowed
	// there, but the structure words remain).
	r, _ := styledRenderer()
	m := New(Config{Base: "http://x", Project: "acme", Theme: "dark"})
	m.theme = NewTheme("dark", r)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m = update(m, runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	v := m.View()
	for _, want := range []string{"nightly", "failed", "unstable", "known/new"} {
		if !strings.Contains(v, want) {
			t.Errorf("styled view missing %q", want)
		}
	}
}

// --- 2.5: hints everywhere + the overlay --------------------------------------

// TestLegendOnEveryView — the label [k] context legend renders at the
// bottom of EVERY view (the user's law), from the hint() shape.
func TestLegendOnEveryView(t *testing.T) {
	m := loadedModel(t)
	// runs
	if v := m.hints(); !strings.Contains(v, "open [↵]") || !strings.Contains(v, "help [?]") {
		t.Fatalf("runs legend: %q", m.hints())
	}
	// run detail (wide split): the split's own keys
	m = update(m, key("enter"))
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly"}},
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed"}}})
	if v := m.hints(); !strings.Contains(v, "list [e]") || !strings.Contains(v, "tree [g]") {
		t.Fatalf("run detail legend: %q", v)
	}
	// grouped variant
	m.detail.grouped = true
	if v := m.hints(); !strings.Contains(v, "flat [g]") || !strings.Contains(v, "grouping [G]") {
		t.Fatalf("grouped legend: %q", v)
	}
	m.detail.grouped = false
	// result detail
	m = update(m, tea.WindowSizeMsg{Width: 90, Height: 30})
	m = update(m, key("enter"))
	if v := m.hints(); !strings.Contains(v, "attach [o]") || !strings.Contains(v, "back [esc]") {
		t.Fatalf("result legend: %q", v)
	}
	m = update(m, key("esc"))
	// cases + settings
	m = update(m, key("esc"))
	// cases + settings (the : commands need their enter)
	m = update(m, key(":testcases"))
	m = driveCmd(m, key2cmd(m, "enter"))
	m = update(m, casesMsg{})
	if v := m.hints(); !strings.Contains(v, "history [↵]") {
		t.Fatalf("cases legend: %q", v)
	}
	m = update(m, key(":settings"))
	m = driveCmd(m, key2cmd(m, "enter"))
	if v := m.hints(); !strings.Contains(v, "sections [↑↓]") || !strings.Contains(v, "set [↵]") {
		t.Fatalf("settings legend: %q", v)
	}
}

// TestHelpOverlayCenteredAndGrouped — [?] renders the GROUPED map as a
// centered overlay that REPLACES the frame (header stays); any key
// closes it.
func TestHelpOverlayCenteredAndGrouped(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key("?"))
	if !m.help {
		t.Fatal("[?] must open the overlay")
	}
	v := m.View()
	for _, want := range []string{"global", "lists (runs · cases)", "run detail (the split view)", "tree + steps", "close [any key]"} {
		if !strings.Contains(v, want) {
			t.Errorf("overlay missing %q", want)
		}
	}
	// grouped source: helpSections drives keyPairs (no drift possible)
	if len(m.keyPairs()) == 0 {
		t.Error("keyPairs must flatten helpSections")
	}
	// the frame is replaced: the runs table is GONE while the overlay
	// is up (the old append-below kept it on screen)
	if strings.Contains(v, "testruns ·") {
		t.Error("the overlay must replace the frame, not append below it")
	}
	m = update(m, key("x")) // any key closes
	if m.help {
		t.Fatal("any key must close the overlay")
	}
}

// TestRunsDurationColumn — wide runs tables carry the dur column (2.6).
func TestRunsDurationColumn(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 178, Height: 40})
	v := m.View()
	if !strings.Contains(v, "dur") {
		t.Fatal("wide runs table must show the duration column")
	}
}

// TestResultsStatusCellMerged — the old st+status column pair is ONE
// cell now (symbol + word; the audit's st-column ellipsis item).
func TestResultsStatusCellMerged(t *testing.T) {
	m := wideDetailModel(t)
	cols := m.detail.table.cols
	for _, c := range cols {
		if c.title == "st" {
			t.Fatal("the st column must be gone (merged into status)")
		}
	}
	joined := strings.Join(m.detail.table.row(0), "")
	if !strings.Contains(joined, "✗") || !strings.Contains(joined, "failed") {
		t.Fatalf("the status cell carries symbol + word: %q", joined)
	}
}

// TestResultsPagingPast500 — the cursor near the loaded end fetches the
// next offset page; the continuation appends deduped (2.6).
func TestResultsPagingPast500(t *testing.T) {
	m := wideDetailModel(t)
	rows := make([]ResultRow, 20)
	for i := range rows {
		rows[i] = ResultRow{ID: fmt.Sprintf("r%02d", i), Name: fmt.Sprintf("t%02d", i), Status: "passed"}
	}
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "nightly"}},
		results: rows, total: 35})
	m.detail.table.setCursor(19) // the loaded end
	cmd := m.maybeFetchMoreResults()
	if cmd == nil || !m.detail.fetchingMore {
		t.Fatal("cursor at the loaded end must page (total 35 > loaded 20)")
	}
	m = update(m, resultsMoreMsg{runID: "l1", total: 35, rows: []ResultRow{
		{ID: "r19", Name: "dupe", Status: "passed"}, // deduped
		{ID: "r20", Name: "t20", Status: "passed"},
	}})
	if len(m.detail.results) != 21 || m.detail.fetchingMore {
		t.Fatalf("continuation must append deduped: %d rows", len(m.detail.results))
	}
	if m.detail.total != 35 {
		t.Fatalf("total must stand: %d", m.detail.total)
	}
	// more pages remain → the end cursor pages again
	m.detail.table.setCursor(20)
	if cmd := m.maybeFetchMoreResults(); cmd == nil {
		t.Fatal("more pages remain — the end cursor must page again")
	}
	// everything loaded → no further fetch
	m.detail.fetchingMore = false
	m.detail.total = 21
	if cmd := m.maybeFetchMoreResults(); cmd != nil {
		t.Fatal("no paging past the server total")
	}
}

// TestEmptyHintsFooterBorder — empty-hints boxes render a clean border
// (no "╰─  ─" gap — the audit's empty footer artifact).
func TestEmptyHintsFooterBorder(t *testing.T) {
	m := loadedModel(t)
	box := m.boxed("x", "", []string{"row"})
	for _, l := range strings.Split(box, "\n") {
		if strings.HasPrefix(l, "╰─  ") {
			t.Fatalf("empty-hints footer gap: %q", l)
		}
	}
}

// --- 2.8 (4.3 + 4.6): web-open + prev/next in the split ------------------------

// TestWebURLDeepLinks — every view's deep link (the #<rid> hash law).
func TestWebURLDeepLinks(t *testing.T) {
	m := loadedModel(t)
	m.cfg.Base = "http://srv:8080/"
	if got := m.webURL(); got != "http://srv:8080/projects/acme" {
		t.Fatalf("runs link: %q", got)
	}
	m = update(m, key("enter"))
	m = update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "n"}},
		results: []ResultRow{{ID: "r1", Name: "login", FullName: "acme.Login", Status: "failed"}}})
	if got := m.webURL(); got != "http://srv:8080/projects/acme/testruns/l1/report/" {
		t.Fatalf("run detail link: %q", got)
	}
	// the followed result rides the hash
	m.setSideDoc(m.followRow(), resultDetailDoc{ID: "r1"})
	if got := m.webURL(); got != "http://srv:8080/projects/acme/testruns/l1/report/#r1" {
		t.Fatalf("result hash link: %q", got)
	}
	// [O] issues the browser exec with that URL
	m.Update(key("O"))
	if !strings.Contains(m.toast, "#r1") {
		t.Fatalf("the [O] toast must carry the deep link: %q", m.toast)
	}
	// settings → the settings plane
	m2 := loadedModel(t)
	m2.cfg.Base = "http://srv:8080"
	m2 = update(m2, key(":settings"))
	m2 = update(m2, key("enter"))
	if got := m2.webURL(); got != "http://srv:8080/settings" {
		t.Fatalf("settings link: %q", got)
	}
	// dashboards → the boards index; an open board → its own route
	// (web router: /projects/<p>/dashboards[/<board-id>])
	m3 := loadedModel(t)
	m3.cfg.Base = "http://srv:8080"
	m3.dash = &dashState{}
	m3.view = viewDashboards
	if got := m3.webURL(); got != "http://srv:8080/projects/acme/dashboards" {
		t.Fatalf("dashboards link: %q", got)
	}
	m3.dash.openID = "b7"
	if got := m3.webURL(); got != "http://srv:8080/projects/acme/dashboards/b7" {
		t.Fatalf("open board link: %q", got)
	}
	// the attachment viewer → the attachment's DIRECT link (4.2) —
	// exactly the line the pane renders, what its `web [O]` promises
	// (the canonical result-scoped API route — add-offline-report task 2)
	m3.view = viewAttachment
	m3.att = &attViewerState{runID: "l1", resultID: "r1", att: attMeta{ID: "h1", OriginalName: "trace.zip"}}
	if got := m3.webURL(); got != "http://srv:8080/api/v1/projects/acme/testruns/l1/results/r1/attachments/h1" {
		t.Fatalf("attachment link: %q", got)
	}
}

// TestSplitPrevNextResult — n/N in the focused side pane walks the list
// (the web's detail law) and the pane follows; with a search active it
// stays the tree jump.
func TestSplitPrevNextResult(t *testing.T) {
	m := wideDetailModel(t)
	m = update(m, key("tab")) // focus the detail pane
	if m.detail.focus != focusDetail {
		t.Fatal("tab must focus the side pane")
	}
	m.setSideDoc(&ResultRow{ID: "r1", Name: "login"}, resultDetailDoc{ID: "r1"})
	m = update(m, key("n")) // next result: cursor walks, focus returns to the list
	if m.detail.table.cursor != 1 {
		t.Fatalf("n must walk the list cursor: %d", m.detail.table.cursor)
	}
	m = update(m, key("N"))
	if m.detail.table.cursor != 0 {
		t.Fatalf("N must walk back: %d", m.detail.table.cursor)
	}
	// search active → the tree jump instead (no cursor walk)
	m.search.active = "nothing-matches"
	before := m.detail.table.cursor
	m = update(m, key("n"))
	if m.detail.table.cursor != before {
		t.Fatal("with a search active, n is the tree jump — the cursor must not walk")
	}
}

// --- 2.9: square connected corners + width-honest truncation + the tint ---

// TestBoxCornersSquareAndConnected — every border line of every box is
// exactly inner+4 wide, with square corner glyphs at the extreme cells
// (the user's detached-corner defect: labeled rules were one short).
func TestBoxCornersSquareAndConnected(t *testing.T) {
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 100, Height: 24})
	v := m.View()
	boxLines := 0
	for _, l := range strings.Split(v, "\n") {
		if !strings.HasPrefix(l, "┌") && !strings.HasPrefix(l, "└") && !strings.HasPrefix(l, "│") {
			continue
		}
		boxLines++
		w := lipgloss.Width(l)
		switch {
		case strings.HasPrefix(l, "┌"):
			if !strings.HasSuffix(l, "┐") {
				t.Errorf("top rule does not close with ┐: %q", l)
			}
		case strings.HasPrefix(l, "└"):
			if !strings.HasSuffix(l, "┘") {
				t.Errorf("bottom rule does not close with ┘: %q", l)
			}
		case strings.HasPrefix(l, "│"):
			if !strings.HasSuffix(l, "│") {
				t.Errorf("row does not close with │: %q", l)
			}
		}
		// every box line on the screen shares ONE width (the frame is a
		// rectangle — a 1-cell mismatch is the detached corner)
		if boxLines > 1 && w != lastBoxWidth {
			t.Errorf("box line width drift: %d vs %d (%q)", w, lastBoxWidth, l)
		}
		lastBoxWidth = w
	}
	if boxLines < 3 {
		t.Fatalf("no box rendered: %d lines", boxLines)
	}
	// no rounded glyphs anywhere (the kinked-corner defect)
	for _, l := range strings.Split(v, "\n") {
		if strings.ContainsAny(l, "╭╮╰╯") {
			t.Errorf("rounded corner glyph survived: %q", l)
		}
	}
}

var lastBoxWidth int

// TestBoxLabelledBordersAlign — the labeled (title/hints) rules match
// the rows' width exactly, at several label lengths.
func TestBoxLabelledBordersAlign(t *testing.T) {
	m := loadedModel(t)
	for _, title := range []string{"x", "a-much-longer-frame-title-that-eats-space", ""} {
		for _, hints := range []string{"", "h", "a long hint string that also eats space"} {
			box := m.boxed(title, hints, []string{"row one", "row two"})
			lines := strings.Split(box, "\n")
			w := lipgloss.Width(lines[0])
			for i, l := range lines {
				if got := lipgloss.Width(l); got != w {
					t.Errorf("title=%q hints=%q: line %d width %d != %d", title, hints, i, got, w)
				}
			}
		}
	}
}

// TestTruncateStyledWidthAware — wide glyphs (📎) count two cells; the
// cut must land on MEASURED width (the pushed-out border defect).
func TestTruncateStyledWidthAware(t *testing.T) {
	cases := []string{
		"📎 attachment-row-text",
		"plain ascii row",
		"📎📎📎",
	}
	for _, s := range cases {
		for w := 2; w < 16; w++ {
			got := truncateStyled(nil, s, w)
			if gw := lipgloss.Width(got); gw > w {
				t.Errorf("truncate(%q,%d) width %d: %q", s, w, gw, got)
			}
		}
	}
}

// TestCursorRowTint — the ❯ row carries the accent-tinted background
// (the user's red-rectangle ask); other rows don't; the plain theme
// stays escape-free (the parity law).
func TestCursorRowTint(t *testing.T) {
	m := loadedModel(t)
	// the test env has no TTY → plain theme; force the styled mode the
	// law is about (the plain-parity case is asserted below)
	// a STYLED renderer: styles must emit real SGR (the plain test
	// renderer emits none — the re-arm law below is about inner resets)
	r, _ := styledRenderer()
	m.theme = NewTheme("dark", r)
	m.rebuildTables()
	seq := m.theme.cursorRowSeq()
	if seq == "" {
		t.Fatal("the styled theme must produce a tint sequence")
	}
	m.table.setCursor(1)
	v := m.table.view(m.theme)
	cursorRow, otherRow := -1, -1
	for i, r := range strings.Split(v, "\n") {
		if strings.Contains(r, "❯") {
			cursorRow = i
		} else if len(r) > 4 && otherRow == -1 && !strings.Contains(r, "testrun") && !strings.HasPrefix(r, "──") {
			otherRow = i
		}
	}
	if cursorRow < 0 || otherRow < 0 {
		t.Fatalf("no cursor/plain row pair: %d %d\n%s", cursorRow, otherRow, v)
	}
	rows := strings.Split(v, "\n")
	if !strings.Contains(rows[cursorRow], seq) {
		t.Errorf("the cursor row must carry the tint:\n%q", rows[cursorRow])
	}
	if strings.Contains(rows[otherRow], seq) {
		t.Errorf("a non-cursor row must not carry the tint:\n%q", rows[otherRow])
	}
	// bug 2: the tint must own the FULL row — it re-arms after every
	// inner \x1b[0m (the \u275f marker's own style ends in one, which
	// used to kill the wash right after the arrow column) and covers the
	// trailing padding cells to the pane bound
	if n := strings.Count(rows[cursorRow], seq); n < 2 {
		t.Errorf("the tint must re-arm after inner resets (found %d):\n%q", n, rows[cursorRow])
	}
	// cursorRowWash pads to the pane bound: the visible row is exactly w
	// cells and the wash closes at the row's end, never mid-row
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	washed := m.cursorRowWash(m.theme.accent.Render("\u275f ")+"short row", 20)
	if gw := lipgloss.Width(washed); gw != 20 {
		t.Errorf("cursorRowWash width: %d want 20 (%q)", gw, washed)
	}
	if !strings.HasSuffix(washed, "\x1b[0m") {
		t.Errorf("the wash must close at the padded row end:\n%q", washed)
	}
	if n := strings.Count(washed, seq); n < 2 {
		t.Errorf("cursorRowWash must re-arm after the marker reset:\n%q", washed)
	}
	if !strings.Contains(rows[cursorRow], "❯") {
		t.Error("the ❯ marker must stay")
	}
	// plain theme: zero escapes anywhere (the parity law — the tint is
	// an escape, so plain mode must not carry it)
	if m2 := loadedModel(t); m2.theme.plain {
		if got := m2.table.view(m2.theme); strings.Contains(got, "\x1b[") {
			t.Error("the plain theme must stay escape-free")
		}
	}
}
