package tui

// view_test.go — the rendered screens (add-tui-v2): list with verdict
// column + known/new split + the status legend overlay, the run detail
// with the result table, the result detail's three stage groups, the
// command bar, width degradation, and the plain-parity law (Ascii
// renderer ⇒ zero ANSI escapes in the whole screen). The live-feed pane
// is GONE — its absence is pinned too.

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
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
		"1 known resolved since finish",                  // live badge
		"duration",                                       // timing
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

func TestViewSettingsAndDashboards(t *testing.T) {
	m := loadedModel(t)
	m = update(m, key(":"))
	for _, r := range "settings" {
		m = update(m, key(string(r)))
	}
	m = update(m, key("enter"))
	v := m.View()
	for _, want := range []string{"server", "project", "theme", "Keybindings", "mouse"} {
		if !strings.Contains(v, want) {
			t.Errorf("settings missing %q", want)
		}
	}
	m = update(m, key(":"))
	for _, r := range "dashboards" {
		m = update(m, key(string(r)))
	}
	m = update(m, key("enter"))
	if !strings.Contains(m.View(), "roadmap") {
		t.Error("dashboards placeholder missing")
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
