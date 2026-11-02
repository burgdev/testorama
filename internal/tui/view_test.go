package tui

// view_test.go — the rendered screens: structure at full width (verdict
// column, known/new split, feed pane), width degradation (columns drop,
// feed pane hides, no panics at absurd sizes), and the plain-parity law
// (Ascii renderer ⇒ zero ANSI escapes in the whole screen).

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
)

func loadedModel(t *testing.T, width, height int) *Model {
	t.Helper()
	m := newTestModel()
	m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	m = update(m, runsMsg{rows: testRows(), total: 3, fetched: time.Now()})
	return m
}

func TestViewListShowsVerdictsAndSplit(t *testing.T) {
	m := loadedModel(t, 120, 30)
	v := m.View()
	for _, want := range []string{
		"Testorama", "acme", // header
		"failed", "unstable", // verdict column (row values)
		"live",                     // lifecycle column
		"5/2/0/1/8",                // counters cell
		"known/new",                // split column header
		"nightly", "ci#7", "smoke", // names (title + external-ref fallback)
		"live feed", // feed pane (>= 100 cols)
	} {
		if !strings.Contains(v, want) {
			t.Errorf("list view missing %q", want)
		}
	}
	if strings.ContainsRune(v, 0x1b) {
		t.Error("plain (non-TTY) renderer must emit zero ANSI escapes")
	}
}

func TestViewDetailShowsFacts(t *testing.T) {
	m := loadedModel(t, 120, 30)
	m = update(m, key("enter")) // row 0: nightly, failed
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
		failures: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed", Duration: 1200, Message: "boom"}}})
	v := m.View()
	for _, want := range []string{
		"nightly", "l1", // title + id
		"failed", "finished", // chips
		"✓ 5  ✗ 2",                                       // counters line
		"known 1 · new 1",                                // split
		"1 known resolved since finish",                  // live badge
		"duration",                                       // timing
		"executor jenkins", "ci-box", "build nightly#42", // executor line
		"acme.Login", "1.2s", // failures table
	} {
		if !strings.Contains(v, want) {
			t.Errorf("detail view missing %q", want)
		}
	}
}

func TestViewWidthDegradation(t *testing.T) {
	// full → no feed pane below 100; columns drop at 64/76; nothing
	// panics down to a 20×4 terminal.
	cases := []struct{ w, h int }{{200, 40}, {100, 30}, {99, 30}, {80, 24}, {70, 24}, {50, 20}, {20, 4}}
	for _, c := range cases {
		m := loadedModel(t, c.w, c.h)
		v := m.View()
		if m.width >= 100 && !strings.Contains(v, "live feed") {
			t.Errorf("%dx%d: feed pane missing", c.w, c.h)
		}
		if m.width < 100 && strings.Contains(v, "live feed") {
			t.Errorf("%dx%d: feed pane must hide below 100 cols", c.w, c.h)
		}
		if tw := m.tableWidth(); tw >= 76 && !strings.Contains(v, "known/new") {
			t.Errorf("%dx%d: known/new column missing at table width %d", c.w, c.h, tw)
		}
		if tw := m.tableWidth(); tw < 64 && strings.Contains(v, "known/new") {
			t.Errorf("%dx%d: known/new column must drop at table width %d", c.w, c.h, tw)
		}
		// every line honors the terminal width (no wrap blowups)
		for _, line := range strings.Split(v, "\n") {
			if len([]rune(line)) > c.w+2 { // borders/padding tolerance
				t.Errorf("%dx%d: line exceeds width (%d): %.40s", c.w, c.h, len([]rune(line)), line)
			}
		}
	}
}

func TestViewHelpOverlay(t *testing.T) {
	m := loadedModel(t, 120, 30)
	m = update(m, key("?"))
	v := m.View()
	for _, want := range []string{"move", "filter all/failed/unstable/live", "theme", "quit"} {
		if !strings.Contains(v, want) {
			t.Errorf("help overlay missing %q", want)
		}
	}
}

func TestViewErrorAndLoadingLines(t *testing.T) {
	m := loadedModel(t, 120, 30)
	m = update(m, runsMsg{err: errString("connection refused"), fetched: time.Now()})
	if !strings.Contains(m.View(), "connection refused") {
		t.Fatal("error line missing")
	}
	m2 := loadedModel(t, 120, 30)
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
