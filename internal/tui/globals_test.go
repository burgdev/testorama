// The globals fold (add-run-artifacts): the run detail's [a] plane over
// the run's global errors / attachments — the same globals section the
// detail envelope carries (the web renders it as the Global errors /
// Global attachments tabs). Key law: [a] opens/closes, the cursor walks
// the flattened rows (esc closes the fold BEFORE the detail — one step
// out at a time), enter/[o] trigger the full-body open, and the render
// carries counts + previews without leaking escape sequences.
package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func globalsModel(t *testing.T) *Model {
	t.Helper()
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 120, Height: 30}) // the split layout
	m = update(m, key("enter"))
	g := &RunGlobalsSection{}
	g.Counts.Errors, g.Counts.Attachments, g.Counts.Stdout, g.Counts.Total = 2, 1, 1, 4
	g.Artifacts = []RunArtifactView{
		{ID: "ga1", Kind: "error", Name: "environment bootstrap failed", Body: "RuntimeError: DB unreachable", Environment: "default", Source: "ingested"},
		{ID: "ga2", Kind: "error", Name: "diff assertion", Body: "expected: 3 nodes\nactual: 2 nodes", Source: "api"},
		{ID: "ga3", Kind: "attachment", Name: "ci-stdout.log", Size: 2048, Hash: "ab12", Source: "ingested"},
		{ID: "ga4", Kind: "stdout", Name: "stdout", Size: 96, Source: "cli"},
	}
	d := RunDetail{}
	d.ID, d.Title, d.Verdict, d.Lifecycle = "l1", "nightly", "failed", "finished"
	d.Globals = g
	m = update(m, detailMsg{id: "l1", run: d,
		results: []ResultRow{{ID: "r1", FullName: "acme.Login", Status: "failed", Duration: 1200}}})
	return m
}

func TestGlobalsFoldToggleAndRender(t *testing.T) {
	m := globalsModel(t)
	if m.detail.globalsOpen {
		t.Fatal("fold starts closed")
	}
	m = update(m, key("a"))
	if !m.detail.globalsOpen {
		t.Fatal("[a] must open the fold")
	}
	v := m.View()
	for _, want := range []string{
		"globals — 2 errors · 1 attachments · 1 stdout",
		"global errors",
		"environment bootstrap failed",
		"ci-stdout.log",
	} {
		if !strings.Contains(v, want) {
			t.Errorf("globals fold missing %q", want)
		}
	}
	if strings.Contains(v, "pending (bytes") {
		t.Error("resolved attachment must not render as pending")
	}
	// the cursor starts on the first row (the ❯ marker) and walks
	if !strings.Contains(v, "❯") {
		t.Error("fold carries no cursor marker")
	}
	m = update(m, key("j"))
	if m.detail.globalsCur != 1 {
		t.Fatalf("j moved cursor to %d, want 1", m.detail.globalsCur)
	}
	// esc closes the FOLD, not the detail (one step out at a time)
	m = update(m, key("esc"))
	if m.detail.globalsOpen {
		t.Fatal("esc must close the fold first")
	}
	if m.view != viewRunDetail {
		t.Fatalf("esc through the fold left the detail (view=%v)", m.view)
	}
}

func TestGlobalsFoldSelectionAndClose(t *testing.T) {
	m := globalsModel(t)
	m = update(m, key("a"))
	// walk to the attachment row; the selection resolves there
	m = update(m, key("j"))
	m = update(m, key("j"))
	if row := m.detail.selectedGlobal(); row == nil || row.ID != "ga3" {
		t.Fatalf("cursor row = %+v, want ga3", row)
	}
	// [a] closes again
	m = update(m, key("a"))
	if m.detail.globalsOpen {
		t.Fatal("[a] must toggle the fold closed")
	}
	// the empty-globals run renders the honest empty fold, never a crash
	m2 := loadedModel(t)
	m2 = update(m2, tea.WindowSizeMsg{Width: 120, Height: 30})
	m2 = update(m2, key("enter")) // row 0: l1
	d := RunDetail{}
	d.ID, d.Title = "l1", "clean"
	d.Globals = &RunGlobalsSection{Artifacts: []RunArtifactView{}}
	m2 = update(m2, detailMsg{id: "l1", run: d, results: nil})
	m2 = update(m2, key("a"))
	if !strings.Contains(m2.View(), "no global errors or attachments") {
		t.Fatal("empty globals fold must render the honest empty line")
	}
}

func TestGlobalsRowsOrder(t *testing.T) {
	m := globalsModel(t)
	rows := m.detail.globalsRows()
	if len(rows) != 4 {
		t.Fatalf("rows = %d, want 4", len(rows))
	}
	// errors first (the diagnostics the fold exists for), then the rest
	if rows[0].Kind != "error" || rows[1].Kind != "error" {
		t.Fatalf("errors must lead the fold: %+v", rows)
	}
	if rows[2].ID != "ga3" || rows[3].ID != "ga4" {
		t.Fatalf("rest order = %+v", rows)
	}
}
