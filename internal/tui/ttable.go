// ttable.go — the TUI's own table widget: header row + pre-styled cell
// rows with a cursor and scroll window the MODEL owns outright. This is
// deliberate (add-tui-v2): bubbles/table's movement lives behind an
// unexported viewport (v1.0.0's SetCursor does not even scroll its
// window), which is exactly how slice 1 shipped dead arrow keys. Here
// there is NO delegated keymap — keys.go drives cursor/scroll, clicks
// map through the known scrollY, and the header carries sort markers.
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// tcol is one column: title, cell width, logical sort key.
type tcol struct {
	title string
	width int
	key   string // "" = not sortable
}

// ttable is one rendered table.
type ttable struct {
	cols     []tcol
	rows     [][]string // pre-styled cells, len == len(cols) (eager mode)
	cursor   int
	scroll   int // first visible row
	height   int // visible rows
	hoverCol int // mouse-hovered column index (-1 = none) — the dim wash
	flash    int // the settle-flash row index (-1 = none) — 4.6

	// Lazy mode (add-offline-report task 5, virtualized rendering): the
	// data rows ride UNSTYLED and the cells builder styles ONE row on
	// demand at render time — the viewport's window builds strings, not
	// the full list. A 16k-result run otherwise styled 16k rows on every
	// rebuild (sort, theme tick, size change); now it styles the ~30
	// visible rows per frame. Exactly one of rows / data+cells is live.
	data  []any
	cells func(any) []string
	// built counts the rows view() stringified for its LAST render —
	// the render-cost test's probe (eager tables count their rows).
	built int
}

func newTTable(cols []tcol, height int) *ttable {
	return &ttable{cols: cols, height: maxInt(height, 1), hoverCol: -1, flash: -1}
}

// setRows swaps the data (cursor clamped, scroll re-centered) — the
// EAGER path; it also disarms lazy mode (a table is in exactly one
// mode at a time).
func (t *ttable) setRows(rows [][]string) {
	t.rows = rows
	t.data, t.cells = nil, nil
	t.clampCursor()
	t.ensureVisible()
}

// setData swaps the LAZY data (cursor clamped, scroll re-centered):
// cells styles one data row on demand; nothing is stringified until
// view() walks the visible window.
func (t *ttable) setData(data []any, cells func(any) []string) {
	t.data, t.cells = data, cells
	t.rows = nil
	t.clampCursor()
	t.ensureVisible()
}

// clampCursor keeps the cursor inside the data.
func (t *ttable) clampCursor() {
	if t.cursor > t.len()-1 {
		t.cursor = t.len() - 1
	}
	if t.cursor < 0 {
		t.cursor = 0
	}
}

// ensureVisible scrolls so the cursor row is inside the window.
func (t *ttable) ensureVisible() {
	switch {
	case t.cursor < t.scroll:
		t.scroll = t.cursor
	case t.cursor >= t.scroll+t.height:
		t.scroll = t.cursor - t.height + 1
	}
	if t.scroll < 0 {
		t.scroll = 0
	}
	if maxRows := maxInt(t.len()-t.height, 0); t.scroll > maxRows {
		t.scroll = maxRows
	}
}

// setCursor moves the cursor absolutely (scroll follows).
func (t *ttable) setCursor(n int) {
	t.cursor = n
	t.clampCursor()
	t.ensureVisible()
}

// move applies one navigation intent (keys.go).
func (t *ttable) move(mv move) {
	t.cursor = applyMove(t.cursor, t.len(), t.height, mv)
	t.ensureVisible()
}

// topRow is the first visible row (clicks map y through this).
func (t *ttable) topRow() int { return t.scroll }

// viewHeight is the visible row count.
func (t *ttable) viewHeight() int { return t.height }

// len is the row count (eager or lazy).
func (t *ttable) len() int {
	if t.cells != nil {
		return len(t.data)
	}
	return len(t.rows)
}

// row styles row i on demand (lazy) or returns its pre-styled cells.
func (t *ttable) row(i int) []string {
	if t.cells != nil {
		return t.cells(t.data[i])
	}
	return t.rows[i]
}

// header renders the column titles (accent, underline) — pre-styled by
// the builder (sort markers ride the titles).
func (t *ttable) header(theme *Theme) string {
	var cells []string
	for _, c := range t.cols {
		cells = append(cells, cell(c.title, c.width))
	}
	return theme.rend.NewStyle().Bold(true).
		Foreground(lipgloss.Color(theme.pal.Accent)).
		BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).
		BorderBottomForeground(lipgloss.Color(theme.pal.Accent)).
		Render(strings.Join(cells, ""))
}

// view renders header + the visible window. Selection = a bold accent
// gutter marker (❯ column), NOT a background fill: rows carry
// pre-styled colored symbols whose foregrounds would fight the accent
// background (green ✓ on teal reads as a hole in the row).
func (t *ttable) view(theme *Theme) string {
	var b strings.Builder
	b.WriteString(t.washed(theme, "  "+t.header(theme)))
	b.WriteString("\n")
	marker := theme.rend.NewStyle().Bold(true).
		Foreground(lipgloss.Color(theme.pal.Accent))
	// The virtualization core: style ONLY the visible window (scroll..
	// scroll+height) — the full list never builds strings. built is the
	// probe the render-cost test reads.
	t.built = 0
	shown := 0
	for i := t.scroll; i < t.len() && shown < t.height; i++ {
		cells := t.row(i)
		t.built++
		line := "  " + strings.Join(cells, "")
		if i == t.cursor {
			line = marker.Render("❯ ") + strings.Join(cells, "")
			// 2.9: the cursor row's accent-tinted background — the ❯
			// stays, the row now reads at a glance. The settle flash
			// outranks it for its ~2s (the ❯ keeps its place).
			if i != t.flash {
				line = washSpan(line, 0, lipgloss.Width(line), theme.cursorRowSeq())
			}
		}
		if i == t.flash {
			// 4.6: the settle flash — the just-settled run's row lights
			// briefly; the TTL tick decays it. Two discrete states, never
			// per-frame animation (reduced-motion-safe); plain themes
			// render nothing (settleFlashSeq's parity law).
			line = washSpan(line, 0, lipgloss.Width(line), theme.settleFlashSeq())
		}
		b.WriteString(t.washed(theme, line))
		b.WriteString("\n")
		shown++
	}
	for ; shown < t.height; shown++ {
		b.WriteString("  \n")
	}
	// no trailing newline: the box joins lines itself — a trailing blank
	// would push the frame past the terminal and scroll the header away
	s := b.String()
	return strings.TrimSuffix(s, "\n")
}

// washed overlays the hover column wash on one full-width table line
// (header or row); no-op when nothing is hovered. The span starts at the
// gutter (2 cells) plus the leading columns' widths.
func (t *ttable) washed(theme *Theme, line string) string {
	if t.hoverCol < 0 || t.hoverCol >= len(t.cols) {
		return line
	}
	x := 2 // the ❯ gutter
	for k := 0; k < t.hoverCol; k++ {
		x += t.cols[k].width
	}
	return washSpan(line, x, t.cols[t.hoverCol].width, theme.hoverWashSeq())
}
