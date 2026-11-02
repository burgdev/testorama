// view.go — rendering + Update: the runs table (width-adaptive columns),
// the run detail (verdict chips, counters, duration, executor, failures),
// the live feed pane, the help overlay, and the keyboard map (vim-first:
// j/k/g/G, enter, esc, q; plus 1-4 quick filters, r refresh, t theme, ?
// help). Width degradation drops columns then the feed pane; the theme
// and renderer keep NO_COLOR/TERM=dumb output plain.
package tui

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// stdout is the renderer sink (a seam for tests to swap).
func stdout() io.Writer { return os.Stdout }

// Update is the ELM reducer.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.rebuildTable()
		if m.detail != nil {
			m.rebuildDetailTable()
		}
		if m.msg != nil {
			m.resizeMessage()
		}
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case runsMsg:
		m.loading = false
		if msg.err != nil {
			m.loadErr = msg.err.Error()
		} else {
			m.loadErr = ""
			m.runs = msg.rows
			m.total = msg.total
			m.lastLoad = msg.fetched
			m.rebuildTable()
		}
		return m, nil

	case detailMsg:
		m.loading = false
		if msg.err != nil {
			m.loadErr = msg.err.Error()
			return m, nil
		}
		m.loadErr = ""
		if m.detail == nil || m.detail.id != msg.id {
			return m, nil // user popped back mid-fetch; drop it
		}
		m.detail.run = msg.run
		m.detail.failures = msg.failures
		m.detail.total = msg.total
		m.rebuildDetailTable()
		return m, nil

	case tickMsg:
		// Slow re-true (SSE is primary; the ticker covers the gaps).
		cmd := m.fetchRunsCmd()
		return m, tea.Batch(cmd, tickEvery(30*time.Second))

	case refetchMsg:
		// resume:reset arrived — refetch state and re-arm the listener
		// (it parks ONE goroutine on the reader's signal channel until
		// the next reset).
		m.refetchArmed = false
		return m, tea.Batch(m.fetchRunsCmd(), m.listenRefetch())

	case sseMsg:
		// Continuations: keep bridging the stream; a regained stream
		// refetches the list (state re-true). The refetch listener is NOT
		// re-armed here — arming one per message would strand a parked
		// goroutine per frame (it is armed once in Init and re-armed by
		// the refetchMsg case above).
		var regain tea.Cmd
		if msg.kind == sseStatus {
			regain = m.applySSEStatus(msg.status)
		} else {
			m.applySSE(msg)
		}
		return m, tea.Batch(m.listenSSE(), regain,
			m.refetchOnTransition(msg))

	case sseClosedMsg:
		m.sseStat = "off"
		return m, nil
	}
	return m, nil
}

// refetchOnTransition requests a list refetch when a lifecycle
// transition arrived (started/finished change rows beyond what the frame
// carries) — including the open detail when it targets THIS run.
func (m *Model) refetchOnTransition(msg sseMsg) tea.Cmd {
	if msg.kind != sseFrame {
		return nil
	}
	switch msg.event {
	case "testrun.started":
		return m.fetchRunsCmd()
	case "testrun.finished":
		if m.detail != nil && m.detail.id == msg.payload.TestRun {
			return tea.Batch(m.fetchRunsCmd(), m.fetchDetailCmd(msg.payload.TestRun))
		}
		return m.fetchRunsCmd()
	case "resume:reset":
		return m.fetchRunsCmd()
	}
	return nil
}

// handleKey maps the keyboard. Order: help overlay swallows everything;
// then per-view keys; then globals.
func (m *Model) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.help {
		m.help = false
		return m, nil
	}
	// Globals first where they must always win.
	switch k.String() {
	case "ctrl+c":
		m.quitting = true
		return m, tea.Quit
	}
	switch m.view {
	case viewMessage:
		return m.handleMessageKey(k)
	case viewDetail:
		return m.handleDetailKey(k)
	default:
		return m.handleListKey(k)
	}
}

func (m *Model) handleListKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "q":
		m.quitting = true
		return m, tea.Quit
	case "?":
		m.help = true
		return m, nil
	case "t":
		m.cycleTheme()
		return m, nil
	case "r":
		m.loading = true
		return m, m.fetchRunsCmd()
	case "1", "2", "3", "4":
		m.setFilter(int(k.String()[0] - '1'))
		return m, nil
	case "g":
		m.table.GotoTop()
		return m, nil
	case "G":
		m.table.GotoBottom()
		return m, nil
	case "enter", "l", "right":
		if r := m.selectedRun(); r != nil {
			return m, m.openDetail(r.ID)
		}
		return m, nil
	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(k)
		return m, cmd
	}
}

func (m *Model) handleDetailKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "h", "left", "q":
		m.closeDetail()
		return m, nil
	case "?":
		m.help = true
		return m, nil
	case "t":
		m.cycleTheme()
		return m, nil
	case "r":
		if m.detail != nil {
			id := m.detail.id
			m.loading = true
			return m, m.fetchDetailCmd(id)
		}
		return m, nil
	case "g":
		if m.detail != nil {
			m.detail.table.GotoTop()
		}
		return m, nil
	case "G":
		if m.detail != nil {
			m.detail.table.GotoBottom()
		}
		return m, nil
	case "enter", "l", "right":
		if m.detail == nil {
			return m, nil
		}
		rows := m.detail.failures
		i := m.detail.table.Cursor()
		if i >= 0 && i < len(rows) {
			w, h := m.messageBox()
			m.msg = newMessageState(rows[i], w, h)
			m.view = viewMessage
		}
		return m, nil
	default:
		if m.detail != nil {
			var cmd tea.Cmd
			m.detail.table, cmd = m.detail.table.Update(k)
			return m, cmd
		}
		return m, nil
	}
}

func (m *Model) handleMessageKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch k.String() {
	case "esc", "h", "left", "q":
		m.msg = nil
		m.view = viewDetail
		return m, nil
	default:
		var cmd tea.Cmd
		m.msg.vp, cmd = m.msg.vp.Update(k)
		return m, cmd
	}
}

// --- table building --------------------------------------------------------

// rebuildTable rebuilds the runs table from the loaded page + filter,
// sizing columns to the current width. ONE set of degradation flags
// drives both the columns and the cells (they can never drift):
//
//	< 76  drop age · < 64 drop known/new · < 52 drop life · < 40 drop
//	p/f/b/s/t (name + verdict survive on any width ≥ 20).
func (m *Model) rebuildTable() {
	rows := m.filteredRuns()
	w := m.tableWidth()
	withAge, withKN, withCounts, withLife := w >= 76, w >= 64, w >= 40, w >= 52
	titleW := w - 8 // verdict
	if withLife {
		titleW -= 8
	}
	if withCounts {
		titleW -= 13
	}
	if withKN {
		titleW -= 10
	}
	if withAge {
		titleW -= 5
	}
	titleW = maxInt(titleW, 10)
	cols := []table.Column{{Title: cell("testrun", titleW), Width: titleW}, {Title: cell("verdict", 8), Width: 8}}
	if withLife {
		cols = append(cols, table.Column{Title: cell("life", 8), Width: 8})
	}
	if withCounts {
		cols = append(cols, table.Column{Title: cell("p/f/b/s/t", 13), Width: 13})
	}
	if withKN {
		cols = append(cols, table.Column{Title: cell("known/new", 10), Width: 10})
	}
	if withAge {
		cols = append(cols, table.Column{Title: cell("age", 5), Width: 5})
	}

	trows := make([]table.Row, 0, len(rows))
	for _, r := range rows {
		cells := []string{cell(r.Name(), titleW)}
		cells = append(cells, m.theme.VerdictColor(cell(r.Verdict, 8)))
		if withLife {
			cells = append(cells, cell(r.Lifecycle, 8))
		}
		if withCounts {
			cells = append(cells, cell(countsCell(r.Counters), 13))
		}
		if withKN {
			cells = append(cells, knownNewCell(r))
		}
		if withAge {
			cells = append(cells, cell(fmtAgo(r.CreatedAt), 5))
		}
		trows = append(trows, cells)
	}
	cur := m.table.Cursor()
	if cur >= len(trows) {
		cur = maxInt(len(trows)-1, 0)
	}
	t := table.New(table.WithColumns(cols), table.WithRows(trows), table.WithHeight(m.tableHeight()))
	t.SetCursor(cur)
	t.SetStyles(m.tableStyles())
	m.table = t
}

// rebuildDetailTable rebuilds the failures table for the detail pane.
func (m *Model) rebuildDetailTable() {
	if m.detail == nil {
		return
	}
	w := m.tableWidth()
	nameW := maxInt(w-(8+8+0), 12)
	cols := []table.Column{
		{Title: cell("status", 8), Width: 8},
		{Title: cell("testcase", nameW), Width: nameW},
		{Title: cell("dur", 8), Width: 8},
	}
	rows := make([]table.Row, 0, len(m.detail.failures))
	for _, f := range m.detail.failures {
		rows = append(rows, table.Row{
			m.theme.Status(cell(f.Status, 8)),
			cell(resultName(f), nameW),
			cell(fmtDur(f.Duration), 8),
		})
	}
	t := table.New(table.WithColumns(cols), table.WithRows(rows), table.WithHeight(m.detailTableHeight()))
	t.SetStyles(m.tableStyles())
	m.detail.table = t
}

func resultName(r ResultRow) string {
	if r.FullName != "" {
		return r.FullName
	}
	return r.Name
}

// cell renders one table cell: value padded to width-1 plus one trailing
// space — adjacent columns always breathe (padRunes alone would touch
// when a value exactly fills its width, e.g. "finished" in 8).
func cell(v string, w int) string {
	if w <= 1 {
		return truncateRunes(v, maxInt(w, 0))
	}
	return padRunes(v, w-1) + " "
}

// knownNewCell renders the verdict split "known/new" — the dashboard's
// headline counter (new fails decide `failed`; all-known ⇒ `unstable`).
func knownNewCell(r RunRow) string {
	return cell(fmt.Sprintf("%d/%d", r.Counters.KnownFails, r.Counters.NewFails), 10)
}

func (m *Model) tableStyles() table.Styles {
	st := table.DefaultStyles()
	st.Header = m.theme.rend.NewStyle().Bold(true).
		Foreground(lipgloss.Color(m.theme.pal.Accent)).
		BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).
		BorderBottomForeground(lipgloss.Color(m.theme.pal.Accent))
	st.Selected = m.theme.rend.NewStyle().Bold(true).
		Background(lipgloss.Color(m.theme.pal.Accent)).
		Foreground(lipgloss.Color(m.theme.pal.BG))
	st.Cell = st.Cell.Padding(0, 0)
	return st
}

// tableWidth is the main pane's width: full width minus the feed pane
// (≥ 100 cols), minus box chrome.
func (m *Model) tableWidth() int {
	w := m.width
	if w >= 100 {
		w -= feedPaneWidth + 1 // pane + gap
	}
	w -= 4 // side padding
	if w < 20 {
		w = 20
	}
	return w
}

func (m *Model) tableHeight() int {
	h := m.height - 4 // header + status bars
	if h < 3 {
		h = 3
	}
	return h
}

func (m *Model) detailTableHeight() int {
	h := m.height - 14 // header facts + chrome
	if h < 3 {
		h = 3
	}
	return h
}

const feedPaneWidth = 38

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
