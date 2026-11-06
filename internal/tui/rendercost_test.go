// rendercost_test.go — the virtualized-rendering cost test (openspec
// add-offline-report task 5): at 16k results the viewport's window
// builds strings, not the full list. The probe is ttable.built — rows
// stringified by one view() pass — with a generous wall-clock belt on
// top (the count bound is the precise assertion; the time bound only
// catches gross regressions on slow boxes without flaking).
package tui

import (
	"testing"
	"time"

	"github.com/charmbracelet/bubbletea"
)

// sixteenK is the spec's scale (16k results ≤512 MB RSS, the same
// fixture scale the offline suite measures).
const sixteenK = 16_000

// modelWithSixteenKResults lands the detail view over a 16k-row run —
// the exact state `testo tui ./allure-results` reaches on a big suite.
func modelWithSixteenKResults(t *testing.T) *Model {
	t.Helper()
	m := loadedModel(t)
	m = update(m, tea.WindowSizeMsg{Width: 120, Height: 34})
	m = update(m, key("enter")) // open the selected run's detail
	rows := make([]ResultRow, sixteenK)
	for i := range rows {
		status := "passed"
		switch i % 25 {
		case 0:
			status = "failed"
		case 7:
			status = "broken"
		case 13:
			status = "skipped"
		}
		rows[i] = ResultRow{
			ID:     string(rune('a'+i%26)) + itoa16(i),
			Name:   "module " + itoa16(i%64) + " case " + itoa16(i),
			Status: status, Duration: int64(50 + i%4000),
		}
	}
	return update(m, detailMsg{id: "l1", run: RunDetail{RunRow: RunRow{ID: "l1", Title: "big", Verdict: "failed"}}, results: rows, total: sixteenK})
}

// itoa16 is the test's tiny int formatter (the package's itoa in
// sse.go is unexported and shared).
func itoa16(n int) string {
	if n == 0 {
		return "0"
	}
	var b [8]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// TestVirtualizedRenderWindowOnly: rendering at the top, after a jump
// to the end, and after a rebuild — every pass stringifies at most the
// visible window (plus the header), never the list.
func TestVirtualizedRenderWindowOnly(t *testing.T) {
	m := modelWithSixteenKResults(t)
	if m.detail == nil || m.detail.table == nil {
		t.Fatal("detail table not built")
	}
	if m.detail.table.cells == nil {
		t.Fatal("the results table must run in lazy mode")
	}
	if got := m.detail.table.len(); got != sixteenK {
		t.Fatalf("table len = %d, want %d", got, sixteenK)
	}

	viewBudget := 2 * time.Second // generous: catches gross regressions, not ms races

	start := time.Now()
	v := m.View()
	elapsed := time.Since(start)
	if elapsed > viewBudget {
		t.Fatalf("full View() at top took %s (budget %s)", elapsed, viewBudget)
	}
	if b := m.detail.table.built; b > m.detail.table.viewHeight()+1 {
		t.Fatalf("top render stringified %d rows, want ≤ %d (the window, not the list)",
			b, m.detail.table.viewHeight()+1)
	}
	if !containsPlain(v, "module") {
		t.Fatal("render produced no rows")
	}

	// jump to the end: the window follows, the cost does not ("end" maps
	// to moveBottom; the detail view's G is the group picker)
	m = update(m, key("end"))
	start = time.Now()
	v = m.View()
	elapsed = time.Since(start)
	if elapsed > viewBudget {
		t.Fatalf("full View() at end took %s (budget %s)", elapsed, viewBudget)
	}
	if b := m.detail.table.built; b > m.detail.table.viewHeight()+1 {
		t.Fatalf("end render stringified %d rows, want ≤ %d", b, m.detail.table.viewHeight()+1)
	}
	if m.detail.table.cursor != sixteenK-1 {
		t.Fatalf("cursor = %d, want the last row", m.detail.table.cursor)
	}
	if !containsPlain(v, itoa16(sixteenK-1)) {
		t.Fatal("end render does not show the last row")
	}

	// a rebuild (sort click shape) re-derives data without styling the
	// list: the styling happens per render, for the window only
	m.rebuildDetailTable()
	_ = m.View()
	if b := m.detail.table.built; b > m.detail.table.viewHeight()+1 {
		t.Fatalf("post-rebuild render stringified %d rows, want ≤ %d", b, m.detail.table.viewHeight()+1)
	}
}

// TestVirtualizedScrollMidList: paging down through the middle keeps
// the window-only invariant while the view really moves.
func TestVirtualizedScrollMidList(t *testing.T) {
	m := modelWithSixteenKResults(t)
	// the list pane owns focus when the detail opens; j walks it
	for i := 0; i < 40; i++ {
		m = update(m, key("j"))
	}
	_ = m.View()
	if b := m.detail.table.built; b > m.detail.table.viewHeight()+1 {
		t.Fatalf("mid-list render stringified %d rows, want ≤ %d", b, m.detail.table.viewHeight()+1)
	}
	if m.detail.table.scroll == 0 {
		t.Fatal("40 j presses must scroll")
	}
}

// containsPlain: the test renderer emits zero ANSI escapes, so a plain
// substring check is exact.
func containsPlain(v, want string) bool {
	return len(want) == 0 || indexOf(v, want) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
