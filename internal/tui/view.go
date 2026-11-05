// view.go — Update and the input dispatch (add-tui-v2): one key router
// over three modes (normal · `:` command · `/` search) and the view set,
// with THE navigation law from keys.go (arrows AND vim keys everywhere —
// the slice-1 bug was tables never being Focus()ed, so table-internal
// keys did nothing; v2 never delegates movement), mouse (wheel scrolls,
// click selects/activates, header-click sorts), and the table builders
// (width-adaptive columns, sort markers, click geometry).
package tui

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"

	"github.com/burgdev/testorama/internal/apiclient"
)

// stdout is the renderer sink (a seam for tests to swap).
func stdout() io.Writer { return os.Stdout }

// Update is the ELM reducer.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.rebuildTables()
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case tea.MouseMsg:
		return m.handleMouse(msg)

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
		if m.detail == nil || m.detail.id != msg.id {
			return m, nil // user popped back mid-fetch; drop it
		}
		switch {
		case msg.err != nil:
			// the run fetch failed — the error renders IN THE PANE
			// (with r retry), never as a silent loading/empty pane
			m.detail.err = msg.err.Error()
		case msg.resultsErr != nil:
			// the run header still renders; the results failure shows
			// where the table would be
			m.detail.err = msg.resultsErr.Error()
			m.detail.run = msg.run
			m.detail.results = nil
			m.detail.total = 0
		default:
			m.detail.err = ""
			m.detail.run = msg.run
			m.detail.results = msg.results
			m.detail.total = msg.total
		}
		m.rebuildDetailTable()
		return m, nil

	case resultDetailMsg:
		m.loading = false
		if m.result == nil || m.result.row.ID != msg.rowID || m.result.runID != msg.runID {
			return m, nil // stale fetch
		}
		if msg.err != nil {
			m.result.err = msg.err
			return m, nil
		}
		m.result.err = nil
		m.result.doc = msg.doc
		m.result.tree = newStepTree(&msg.doc)
		m.result.loaded = true
		m.result.scroll = 0
		return m, nil

	case projectsMsg:
		if m.picker == nil {
			return m, nil
		}
		m.picker.loading = false
		if msg.err != nil {
			m.picker.err = msg.err.Error()
			return m, nil
		}
		m.picker.err = ""
		m.picker.rows = msg.rows
		m.rebuildPickerTable()
		return m, nil

	case casesMsg:
		if m.cases == nil {
			return m, nil
		}
		if msg.err != nil {
			m.cases.err = msg.err.Error()
			return m, nil
		}
		m.cases.err = ""
		m.cases.rows = msg.rows
		m.cases.total = msg.total
		m.rebuildCasesTable()
		return m, nil

	case suitesMsg:
		if m.view != viewSuites || m.suites == nil {
			return m, nil
		}
		m.loading = false
		m.applySuitesMsg(msg)
		return m, nil

	case historyMsg:
		if m.hist == nil || m.hist.c.ID != msg.caseID {
			return m, nil
		}
		if msg.err != nil {
			m.hist.err = msg.err.Error()
			return m, nil
		}
		m.hist.err = ""
		m.hist.rows = msg.rows
		m.hist.total = msg.total
		m.rebuildHistoryTable()
		return m, nil

	case downloadDoneMsg:
		if msg.err != nil {
			m.toast = "download failed: " + msg.err.Error()
			return m, nil
		}
		m.toast = "opening " + msg.att.DisplayName() + "…"
		return m, execOpenCmd(msg.att, msg.path)

	case execDoneMsg:
		if msg.err != nil {
			m.toast = "opener failed: " + msg.err.Error()
		} else if msg.label != "" && !strings.HasPrefix(msg.label, "xdg-open") {
			m.toast = "opened " + msg.label
		}
		return m, nil

	case tickMsg:
		// Slow re-true (SSE is primary; the ticker covers the gaps).
		return m, tea.Batch(m.tickFetch(), tickEvery(30*time.Second))

	case refetchMsg:
		// resume:reset arrived — refetch state and re-arm the listener.
		m.refetchArmed = false
		return m, tea.Batch(m.tickFetch(), m.listenRefetch())

	case sseMsg:
		var regain tea.Cmd
		if msg.kind == sseStatus {
			regain = m.applySSEStatus(msg.status)
		} else {
			m.applySSE(msg)
		}
		return m, tea.Batch(m.listenSSE(), regain, m.refetchOnTransition(msg))

	case sseClosedMsg:
		m.sseStat = "off"
		return m, nil
	}
	return m, nil
}

// tickFetch refetches whatever the active view shows.
func (m *Model) tickFetch() tea.Cmd {
	switch m.view {
	case viewRunDetail:
		if m.detail != nil {
			return m.fetchDetailCmd(m.detail.id)
		}
	case viewCases:
		return m.fetchCasesCmd()
	default:
		return m.fetchRunsCmd()
	}
	return nil
}

// refetchOnTransition requests a list refetch when a lifecycle
// transition arrived — including the open detail when it targets THIS
// run.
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
	case resumeReset:
		return m.fetchRunsCmd()
	}
	return nil
}

// --- key routing -----------------------------------------------------------

// handleKey routes by mode, then by view. Order: help overlay swallows
// everything; then the active input mode; ctrl+c always quits.
func (m *Model) handleKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.help {
		m.help = false
		return m, nil
	}
	if k.String() == "ctrl+c" {
		m.quitting = true
		return m, quitCmd()
	}
	switch m.mode {
	case modeCommand:
		return m.handleCommandKey(k)
	case modeSearch:
		return m.handleSearchKey(k)
	default:
		return m.handleNormalKey(k)
	}
}

// handleNormalKey is the normal-mode router.
func (m *Model) handleNormalKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := k.String()
	m.toast = ""

	// mode entries work everywhere except the wizard (no server yet)
	if m.view != viewWizardURL {
		switch {
		case s == ":":
			m.mode = modeCommand
			m.cmd.buf = ""
			m.cmd.refreshCompletions()
			return m, nil
		case len(s) > 1 && s[0] == ':':
			// pasted command (":suites" arrives as one runes chunk) —
			// enter the mode with the remainder pre-filled
			m.mode = modeCommand
			m.cmd.buf = s[1:]
			m.cmd.refreshCompletions()
			return m, nil
		}
		switch s {
		case "/":
			m.mode = modeSearch
			m.search.buf = ""
			return m, nil
		case "t":
			m.cycleTheme()
			return m, nil
		case "?":
			m.help = true
			return m, nil
		}
	}

	switch m.view {
	case viewWizardURL:
		return m.handleWizardKey(k, s)
	case viewPicker:
		return m.handlePickerKey(k, s)
	case viewRuns:
		return m.handleListKey(k, s)
	case viewRunDetail:
		return m.handleDetailKey(k, s)
	case viewResultDetail:
		return m.handleResultKey(k, s)
	case viewCases:
		return m.handleCasesKey(k, s)
	case viewCaseDetail:
		return m.handleHistoryKey(k, s)
	case viewSuites:
		return m.handleSuitesKey(k, s)
	default: // settings, dashboards
		if isBack(s) || s == "q" {
			return m, m.back()
		}
		return m, nil
	}
}

// editLineKeys is the shared line-editor mapping for the prompt modes.
// Returns handled.
func (m *Model) editLineKeys(s string, buf *string) bool {
	switch {
	case s == "backspace" || s == "ctrl+h":
		r := []rune(*buf)
		if len(r) > 0 {
			*buf = string(r[:len(r)-1])
		}
		return true
	case s == "ctrl+u":
		*buf = ""
		return true
	case s == "ctrl+w":
		*buf = trimLastWord(*buf)
		return true
	case len(s) > 0 && s[0] >= ' ' && s != "space":
		if s == "space" {
			*buf += " "
		} else {
			*buf += s
		}
		return true
	}
	return false
}

func trimLastWord(s string) string {
	i := strings.LastIndexByte(strings.TrimRight(s, " "), ' ')
	if i < 0 {
		return ""
	}
	return s[:i]
}

// handleCommandKey is the `:` mode's editor + execution.
func (m *Model) handleCommandKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := k.String()
	switch s {
	case "esc":
		m.mode = modeNormal
		m.cmd.buf = ""
		m.cmd.completions = nil
		return m, nil
	case "enter":
		m.mode = modeNormal
		return m, m.cmd.execute(m)
	case "tab":
		m.cmd.tabComplete()
		return m, nil
	case "up":
		m.cmd.historyUp()
		return m, nil
	case "down":
		m.cmd.historyDown()
		return m, nil
	}
	if m.editLineKeys(s, &m.cmd.buf) {
		m.cmd.refreshCompletions()
	}
	return m, nil
}

// handleSearchKey is the `/` mode's editor: filter-as-you-type.
func (m *Model) handleSearchKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	s := k.String()
	switch s {
	case "esc":
		m.mode = modeNormal
		m.clearSearch()
		return m, nil
	case "enter":
		m.mode = modeNormal
		m.search.active = strings.ToLower(strings.TrimSpace(m.search.buf))
		m.rebuildTables()
		return m, nil
	}
	if m.editLineKeys(s, &m.search.buf) {
		// filter as you type (case-insensitive substring)
		m.search.active = strings.ToLower(strings.TrimSpace(m.search.buf))
		m.rebuildTables()
	}
	return m, nil
}

// --- per-view normal-mode handlers -----------------------------------------

// handleWizardKey edits the server URL.
func (m *Model) handleWizardKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	switch s {
	case "enter":
		return m, m.submitWizardURL()
	case "esc", "q":
		m.quitting = true
		return m, quitCmd()
	}
	m.editLineKeys(s, &m.search.buf)
	return m, nil
}

// submitWizardURL normalizes and applies the URL (http:// prefix when
// schemeless), then proceeds to the picker when the project is missing.
func (m *Model) submitWizardURL() tea.Cmd {
	raw := strings.TrimSpace(m.search.buf)
	if raw == "" {
		raw = defaultServerURL
	}
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		m.loadErr = "invalid server URL " + raw
		return nil
	}
	m.cfg.Base = strings.TrimRight(raw, "/")
	m.fetch = newFetcher(apiclient.New(m.cfg.Base, m.cfg.APIKey, m.cfg.Timeout), m.cfg.Project, m.cfg.Limit)
	m.loadErr = ""
	m.persist()
	if m.cfg.Project != "" {
		return m.begin()
	}
	return m.openPicker(true)
}

// handlePickerKey drives the project picker (movement + `/` filter +
// enter re-roots).
func (m *Model) handlePickerKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	t := m.activeTable()
	switch s {
	case "enter":
		if p := m.selectedProject(); p != nil {
			return m, m.pickProject(p.ID)
		}
		return m, nil
	case "r":
		if m.picker != nil {
			m.picker.loading = true
		}
		return m, m.fetchProjectsCmd()
	case "esc", "q":
		return m, m.back()
	}
	if t != nil && resolveMove(s) != moveNone {
		t.move(resolveMove(s))
		return m, nil
	}
	return m, nil
}

// handleListKey drives the runs table.
func (m *Model) handleListKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	switch s {
	case "q":
		m.quitting = true
		return m, quitCmd()
	case "r":
		m.loading = true
		return m, m.fetchRunsCmd()
	case "1", "2", "3", "4":
		m.setFilter(int(s[0] - '1'))
		return m, nil
	case "n":
		m.nextMatch(1)
		return m, nil
	case "N":
		m.nextMatch(-1)
		return m, nil
	case "enter":
		if r := m.selectedRun(); r != nil {
			return m, m.openDetail(r.ID)
		}
		return m, nil
	case "esc":
		return m, m.back()
	}
	if isActivate(s) {
		if r := m.selectedRun(); r != nil {
			return m, m.openDetail(r.ID)
		}
		return m, nil
	}
	if mv := resolveMove(s); mv != moveNone {
		m.table.move(mv)
		return m, nil
	}
	return m, nil
}

// handleDetailKey drives the run detail's results table.
func (m *Model) handleDetailKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	switch s {
	case "r":
		if m.detail != nil {
			id := m.detail.id
			m.detail.err = "" // drop the stale error while refetching
			m.loading = true
			return m, m.fetchDetailCmd(id)
		}
		return m, nil
	case "1", "2", "3", "4", "5":
		if m.detail != nil {
			i := int(s[0] - '1')
			if i < len(resultFilters) {
				m.detail.filter = i
				m.rebuildDetailTable()
			}
		}
		return m, nil
	case "n":
		m.nextMatch(1)
		return m, nil
	case "N":
		m.nextMatch(-1)
		return m, nil
	case "enter":
		if r := m.selectedResult(); r != nil {
			return m, m.openResultDetail(*r)
		}
		return m, nil
	case "esc", "q":
		// q backs out of deeper views (it quits at the runs list)
		m.closeDetail()
		return m, nil
	}
	if isActivate(s) {
		if r := m.selectedResult(); r != nil {
			return m, m.openResultDetail(*r)
		}
		return m, nil
	}
	if m.detail != nil && resolveMove(s) != moveNone {
		m.detail.table.move(resolveMove(s))
		return m, nil
	}
	return m, nil
}

// handleResultKey drives the result detail's steps tree.
func (m *Model) handleResultKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	r := m.result
	switch s {
	case "r":
		// the error pane advertises "r retry" — the binding must exist
		if r != nil {
			r.err = nil // drop the stale error while refetching
			m.loading = true
			return m, m.fetchResultDetailCmd(r.runID, r.row)
		}
		return m, nil
	case "esc", "q":
		// q backs out of deeper views (it quits at the runs list)
		return m, m.back()
	case "o", "enter", " ":
		if r == nil || r.tree == nil {
			return m, nil
		}
		if att := r.tree.selectedAttachment(); att != nil {
			return m, m.openAttachmentCmd(r.runID, *att)
		}
		if s == "o" {
			return m, nil
		}
		r.tree.toggle()
		r.ensureVisible(m.resultPaneHeight())
		return m, nil
	case "e":
		if r != nil && r.tree != nil {
			r.tree.expandAll(true)
			r.ensureVisible(m.resultPaneHeight())
		}
		return m, nil
	case "c":
		if r != nil && r.tree != nil {
			r.tree.expandAll(false)
			r.ensureVisible(m.resultPaneHeight())
		}
		return m, nil
	case "n":
		m.treeJump(1)
		return m, nil
	case "N":
		m.treeJump(-1)
		return m, nil
	}
	if r != nil && r.tree != nil {
		if mv := resolveMove(s); mv != moveNone {
			r.tree.cursor = applyMove(r.tree.cursor, len(r.tree.flat), m.resultPaneHeight(), mv)
			r.ensureVisible(m.resultPaneHeight())
			return m, nil
		}
	}
	return m, nil
}

// treeJump moves the tree cursor to the next/prev row matching the
// active search (or any row when no search is active).
func (m *Model) treeJump(dir int) {
	r := m.result
	if r == nil || r.tree == nil || len(r.tree.flat) == 0 {
		return
	}
	match := func(n *treeNode) bool {
		if m.search.active == "" {
			return true
		}
		return searchMatch(m.search.active, n.label) || searchMatch(m.search.active, n.status)
	}
	i := r.tree.cursor
	for step := 0; step < len(r.tree.flat); step++ {
		i += dir
		if i < 0 {
			i = len(r.tree.flat) - 1
		}
		if i >= len(r.tree.flat) {
			i = 0
		}
		if match(r.tree.flat[i]) {
			r.tree.cursor = i
			r.ensureVisible(m.resultPaneHeight())
			return
		}
	}
}

// handleCasesKey drives the testcase list.
func (m *Model) handleCasesKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	switch s {
	case "r":
		return m, m.fetchCasesCmd()
	case "n":
		m.nextMatch(1)
		return m, nil
	case "N":
		m.nextMatch(-1)
		return m, nil
	case "enter":
		if c := m.selectedCase(); c != nil {
			return m, m.openCaseDetail(*c)
		}
		return m, nil
	case "esc", "q":
		// q backs out of deeper views (it quits at the runs list)
		return m, m.back()
	}
	if isActivate(s) {
		if c := m.selectedCase(); c != nil {
			return m, m.openCaseDetail(*c)
		}
		return m, nil
	}
	if m.cases != nil && resolveMove(s) != moveNone {
		m.cases.table.move(resolveMove(s))
		return m, nil
	}
	return m, nil
}

// handleHistoryKey drives one case's cross-run history.
func (m *Model) handleHistoryKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	switch s {
	case "r":
		if m.hist != nil {
			return m, m.fetchHistoryCmd(m.hist.c)
		}
		return m, nil
	case "n":
		m.nextMatch(1)
		return m, nil
	case "N":
		m.nextMatch(-1)
		return m, nil
	case "enter":
		if h := m.selectedHistory(); h != nil && h.TestRun.ID != "" {
			return m, m.openHistoryResult(*h)
		}
		return m, nil
	case "esc", "q":
		// q backs out of deeper views (it quits at the runs list)
		return m, m.back()
	}
	if isActivate(s) {
		if h := m.selectedHistory(); h != nil && h.TestRun.ID != "" {
			return m, m.openHistoryResult(*h)
		}
		return m, nil
	}
	if m.hist != nil && resolveMove(s) != moveNone {
		m.hist.table.move(resolveMove(s))
		return m, nil
	}
	return m, nil
}

// handleSuitesKey drives the suites tree: movement over the flattened
// rows, enter expands groups (lazily fetching children) or opens result
// leaves.
func (m *Model) handleSuitesKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	su := m.suites
	switch s {
	case "esc", "q":
		// q backs out of deeper views (it quits at the runs list)
		m.suites = nil
		m.view = viewRuns
		m.rebuildTable()
		return m, nil
	case "r":
		if su != nil {
			return m, m.fetchSuitesCmd(su.runID, su.groupBy, "")
		}
		return m, nil
	case "enter", "l", "right", " ":
		if su == nil {
			return m, nil
		}
		n := su.selectedSuite()
		if n == nil {
			return m, nil
		}
		if n.tn.Type == "result" && n.tn.Result != nil {
			row := *n.tn.Result
			m.view = viewResultDetail
			m.result = &resultDetailState{runID: su.runID, runName: su.runName, row: row}
			m.loading = true
			return m, m.fetchResultDetailCmd(su.runID, row)
		}
		// group: toggle (fetch children lazily on first expand)
		if !n.tn.Expandable {
			return m, nil
		}
		if !n.loaded && !n.expanded {
			m.loading = true
			return m, m.fetchSuitesCmd(su.runID, su.groupBy, n.tn.Path)
		}
		n.expanded = !n.expanded
		su.reflatten()
		su.ensureVisible(m.resultPaneHeight())
		return m, nil
	case "n":
		m.suitesJump(1)
		return m, nil
	case "N":
		m.suitesJump(-1)
		return m, nil
	}
	if su != nil && resolveMove(s) != moveNone {
		su.cursor = applyMove(su.cursor, len(su.flat), m.resultPaneHeight(), resolveMove(s))
		su.ensureVisible(m.resultPaneHeight())
	}
	return m, nil
}

// suitesJump moves the suites cursor to the next/prev row matching the
// active search (any row when no search is active).
func (m *Model) suitesJump(dir int) {
	su := m.suites
	if su == nil || len(su.flat) == 0 {
		return
	}
	match := func(n *suiteNode) bool {
		if m.search.active == "" {
			return true
		}
		name := n.tn.Name
		if n.tn.Result != nil {
			name = n.tn.Result.FullName
		}
		return searchMatch(m.search.active, name)
	}
	i := su.cursor
	for step := 0; step < len(su.flat); step++ {
		i += dir
		if i < 0 {
			i = len(su.flat) - 1
		}
		if i >= len(su.flat) {
			i = 0
		}
		if match(su.flat[i]) {
			su.cursor = i
			su.ensureVisible(m.resultPaneHeight())
			return
		}
	}
}

// openHistoryResult opens a history row's result detail (the owning run
// need not be loaded anywhere — the doc fetch carries everything).
func (m *Model) openHistoryResult(h HistoryRow) tea.Cmd {
	m.view = viewResultDetail
	m.result = &resultDetailState{runID: h.TestRun.ID, runName: h.RunLabel(), row: h.ResultRow}
	m.loading = true
	return m.fetchResultDetailCmd(h.TestRun.ID, h.ResultRow)
}

// --- mouse ------------------------------------------------------------------

// handleMouse: wheel scrolls the active pane; click selects (and
// activates when it hits the already-selected row); header-click sorts;
// the project segment in the header bar opens the picker.
func (m *Model) handleMouse(mo tea.MouseMsg) (tea.Model, tea.Cmd) {
	// hover: motion with no button highlights the hovered table column
	// (a very dim wash — setHover is render-time, no rebuild)
	if mo.Action == tea.MouseActionMotion && mo.Button == tea.MouseButtonNone {
		m.setHover(m.hoverColAt(mo.X, mo.Y))
		return m, nil
	}
	switch mo.Button {
	case tea.MouseButtonWheelUp:
		return m.wheel(-3)
	case tea.MouseButtonWheelDown:
		return m.wheel(3)
	case tea.MouseButtonLeft:
		if mo.Action == tea.MouseActionPress || mo.Action == tea.MouseActionMotion {
			if mo.Action == tea.MouseActionMotion {
				return m, nil
			}
			return m.click(mo.X, mo.Y)
		}
	}
	return m, nil
}

// wheel scrolls the active pane by n rows (down positive).
func (m *Model) wheel(n int) (tea.Model, tea.Cmd) {
	if m.view == viewResultDetail && m.result != nil && m.result.tree != nil {
		t := m.result.tree
		t.cursor = applyMove(t.cursor, len(t.flat), m.resultPaneHeight(), wheelMove(n))
		m.result.ensureVisible(m.resultPaneHeight())
		return m, nil
	}
	if t := m.activeTable(); t != nil {
		t.move(wheelMove(n))
	}
	return m, nil
}

// wheelMove converts a signed row delta into the move intents.
func wheelMove(n int) move {
	switch {
	case n < 0:
		if n <= -10 {
			return movePageUp
		}
		return moveHalfUp
	default:
		if n >= 10 {
			return movePageDown
		}
		return moveHalfDown
	}
}

// hoverColAt maps a motion position to the hovered column index (-1
// when outside the table area or over the gutter).
func (m *Model) hoverColAt(x, y int) int {
	if m.geom.tableTop < 0 {
		return -1
	}
	if y < m.geom.tableTop || y >= m.geom.tableTop+1+m.visibleRowsFor() {
		return -1
	}
	for i, c := range m.geom.cols {
		if x >= c.x0 && x < c.x0+c.w {
			return i
		}
	}
	return -1
}

// visibleRowsFor is the active table's viewport height (hover bounds).
func (m *Model) visibleRowsFor() int {
	if t := m.activeTable(); t != nil {
		return t.viewHeight()
	}
	return m.tableHeight()
}

// click routes one left-press by the last frame's geometry.
func (m *Model) click(x, y int) (tea.Model, tea.Cmd) {
	// header bar: the project segment opens the picker
	if y == 0 && m.begun && x >= headerProjectX0 && x < headerProjectX1(m) {
		return m, m.openPicker(false)
	}
	// table header: sort by the clicked column
	if m.geom.tableTop == y && m.geom.tableTop >= 0 {
		for _, c := range m.geom.cols {
			if x >= c.x0 && x < c.x0+c.w {
				mm, cmd := m.sortBy(c.label)
				return mm, cmd
			}
		}
		return m, nil
	}
	// table rows: select; re-click activates
	if m.geom.tableTop >= 0 && y > m.geom.tableTop {
		t := m.activeTable()
		if t == nil || t.len() == 0 {
			return m, nil
		}
		idx := y - (m.geom.tableTop + 1) + t.topRow()
		if idx < 0 || idx >= t.len() || idx >= t.topRow()+t.viewHeight() {
			return m, nil
		}
		was := t.cursor
		t.setCursor(idx)
		if was == idx {
			return m, m.activate()
		}
		return m, nil
	}
	// result-detail tree rows: select; re-click toggles/opens
	if m.view == viewResultDetail && m.result != nil && m.result.tree != nil &&
		y >= m.geom.paneTop && m.geom.paneTop >= 0 {
		idx := y - m.geom.paneTop + m.result.scroll
		flat := m.result.tree.flat
		if idx < 0 || idx >= len(flat) {
			return m, nil
		}
		was := m.result.tree.cursor
		m.result.tree.cursor = idx
		if was == idx {
			if att := m.result.tree.selectedAttachment(); att != nil {
				return m, m.openAttachmentCmd(m.result.runID, *att)
			}
			m.result.tree.toggle()
			m.result.ensureVisible(m.resultPaneHeight())
		}
		return m, nil
	}
	return m, nil
}

// activate fires the active view's primary action (enter semantics for
// mouse double-intent).
func (m *Model) activate() tea.Cmd {
	switch m.view {
	case viewRuns:
		if r := m.selectedRun(); r != nil {
			return m.openDetail(r.ID)
		}
	case viewRunDetail:
		if r := m.selectedResult(); r != nil {
			return m.openResultDetail(*r)
		}
	case viewCases:
		if c := m.selectedCase(); c != nil {
			return m.openCaseDetail(*c)
		}
	case viewCaseDetail:
		if h := m.selectedHistory(); h != nil && h.TestRun.ID != "" {
			return m.openHistoryResult(*h)
		}
	case viewPicker:
		if p := m.selectedProject(); p != nil {
			return m.pickProject(p.ID)
		}
	}
	return nil
}

// sortBy toggles the active table's sort for one logical column.
func (m *Model) sortBy(key string) (tea.Model, tea.Cmd) {
	if !m.supportsSort() {
		return m, nil
	}
	var cur *columnSort
	switch m.view {
	case viewRuns:
		cur = &m.sort
	case viewRunDetail:
		if m.detail != nil {
			cur = &m.detail.sort
		}
	case viewCases:
		if m.cases != nil {
			cur = &m.cases.sort
		}
	}
	if cur == nil {
		return m, nil
	}
	if cur.key == key {
		cur.asc = !cur.asc // same column: toggle direction
	} else {
		cur.key = key
		cur.asc = true
	}
	m.rebuildTables()
	return m, nil
}

// supportsSort reports whether the active view has a sortable table.
func (m *Model) supportsSort() bool {
	switch m.view {
	case viewRuns, viewRunDetail, viewCases:
		return true
	}
	return false
}

// headerProjectX0/X1 bound the header bar's clickable project segment.
const headerProjectX0 = 11 // after "Testorama · "

func headerProjectX1(m *Model) int { return headerProjectX0 + maxInt(m.width/4, 6) + 2 }

// --- SSE application ------------------------------------------------------

// applySSE folds one live frame into the model. Lifecycle transitions
// request a refetch (counters/verdict refresh from the source); progress
// frames patch the matching live row in place. The slice-1 live-feed
// pane is gone — the stream silently ticks the runs table.
func (m *Model) applySSE(ev sseMsg) {
	switch ev.event {
	case "testrun.progress":
		c := ev.payload.progressCounts()
		for i := range m.runs {
			if m.runs[i].ID == ev.payload.TestRun {
				m.runs[i].Counters.Passed = c.Passed
				m.runs[i].Counters.Failed = c.Failed
				m.runs[i].Counters.Broken = c.Broken
				m.runs[i].Counters.Skipped = c.Skipped
				m.runs[i].Counters.Unknown = c.Unknown
				m.runs[i].Counters.Total = c.Total
				m.rebuildTable()
				break
			}
		}
	case "testrun.finished":
		p := ev.payload
		for i := range m.runs {
			if m.runs[i].ID == p.TestRun {
				m.runs[i].Lifecycle = "finished"
				m.runs[i].Verdict = p.Verdict
				m.runs[i].FinishReason = p.Reason
				if p.Counters != nil {
					m.runs[i].Counters = *p.Counters
				}
				break
			}
		}
		m.rebuildTable()
	case "project.activity":
		// view-only summaries ride lifecycle transitions — already folded
	default:
		// attachment.stored, testcase.*, ingest.quarantine, …: ignored v2
	}
}

// applySSEStatus records the connection state; a REGAINED stream
// returns the refetch command for Update to run.
func (m *Model) applySSEStatus(s string) tea.Cmd {
	regained := s == "live" && m.sseStat != "live" && m.sseStat != "connecting"
	m.sseStat = s
	if regained {
		return m.fetchRunsCmd()
	}
	return nil
}

func (m *Model) runByID(id string) RunRow {
	for _, r := range m.runs {
		if r.ID == id {
			return r
		}
	}
	return RunRow{ID: id}
}

// --- table building --------------------------------------------------------

// rebuildTable rebuilds the runs table from the loaded page + filter +
// search + sort, sizing columns to the current width. ONE set of
// degradation flags drives both the columns and the cells.
func (m *Model) rebuildTable() {
	rows := m.filteredRuns()
	w := m.tableWidth()
	withAge, withKN, withCounts, withLife := w >= 76, w >= 64, w >= 48, w >= 52
	titleW := w - 10 // verdict ("unstable" untruncated)
	if withLife {
		titleW -= 10 // "finished" untruncated
	}
	if withCounts {
		titleW -= 15 // ✓9 ✗2 ✱1 ↷1 (the colored overview lives in the table)
	}
	if withKN {
		titleW -= 10
	}
	if withAge {
		titleW -= 5
	}
	titleW = maxInt(titleW, 10)
	mk := func(base string, width int, key string) tcol {
		return tcol{title: m.sortMarker(base, key), width: width, key: key}
	}
	cols := []tcol{mk("testrun", titleW, "testrun"), mk("verdict", 10, "verdict")}
	if withLife {
		cols = append(cols, mk("life", 10, "life"))
	}
	if withCounts {
		cols = append(cols, mk("✓ ✗ ✱ ↷", 15, "counts"))
	}
	if withKN {
		cols = append(cols, mk("known/new", 10, "known/new"))
	}
	if withAge {
		cols = append(cols, mk("age", 5, "age"))
	}
	if m.table == nil {
		m.table = newTTable(cols, m.tableHeight())
	} else {
		m.table.cols = cols
		m.table.height = m.tableHeight()
	}
	trows := make([][]string, 0, len(rows))
	for _, r := range rows {
		cellsRow := []string{cell(r.Name(), titleW)}
		cellsRow = append(cellsRow, m.theme.VerdictColor(cell(r.Verdict, 10)))
		if withLife {
			cellsRow = append(cellsRow, cell(r.Lifecycle, 10))
		}
		if withCounts {
			cellsRow = append(cellsRow, cellStyled(m.symbolsCell(r.Counters), 15))
		}
		if withKN {
			cellsRow = append(cellsRow, knownNewCell(r))
		}
		if withAge {
			cellsRow = append(cellsRow, cell(fmtAgo(r.CreatedAt), 5))
		}
		trows = append(trows, cellsRow)
	}
	m.table.setRows(trows)
}

// sortMarker decorates one column title with the active sort direction.
func (m *Model) sortMarker(base, key string) string {
	switch {
	case m.sort.key == key && m.sort.asc:
		return base + " ▴"
	case m.sort.key == key:
		return base + " ▾"
	default:
		return base
	}
}

// detailSortMarker is sortMarker for the run detail's table.
func (m *Model) detailSortMarker(base, key string) string {
	if m.detail == nil {
		return base
	}
	switch {
	case m.detail.sort.key == key && m.detail.sort.asc:
		return base + " ▴"
	case m.detail.sort.key == key:
		return base + " ▾"
	}
	return base
}

// caseSortMarker is sortMarker for the cases table.
func (m *Model) caseSortMarker(base, key string) string {
	if m.cases == nil {
		return base
	}
	switch {
	case m.cases.sort.key == key && m.cases.sort.asc:
		return base + " ▴"
	case m.cases.sort.key == key:
		return base + " ▾"
	}
	return base
}

// rebuildDetailTable rebuilds the results table for the run detail pane.
func (m *Model) rebuildDetailTable() {
	if m.detail == nil {
		return
	}
	w := m.tableWidth()
	nameW := maxInt(w-(2+8+8), 12)
	cols := []tcol{
		{title: "st", width: 2, key: "status"},
		{title: m.detailSortMarker("status", "status"), width: 8, key: "status"},
		{title: m.detailSortMarker("testcase", "testcase"), width: nameW, key: "testcase"},
		{title: m.detailSortMarker("dur", "dur"), width: 8, key: "dur"},
	}
	if m.detail.table == nil {
		m.detail.table = newTTable(cols, m.detailTableHeight())
	} else {
		m.detail.table.cols = cols
		m.detail.table.height = m.detailTableHeight()
	}
	rows := make([][]string, 0)
	for _, f := range m.filteredResults() {
		rows = append(rows, []string{
			statusSymbolStyled(m, f.Status) + " ",
			m.theme.Status(cell(f.Status, 8)),
			cell(resultName(f), nameW),
			cell(fmtDur(f.Duration), 8),
		})
	}
	m.detail.table.setRows(rows)
}

// rebuildCasesTable rebuilds the testcase list.
func (m *Model) rebuildCasesTable() {
	if m.cases == nil {
		return
	}
	w := m.tableWidth()
	nameW := maxInt(w-(8+6+7+8+8), 12)
	cols := []tcol{
		{title: m.caseSortMarker("status", "status"), width: 8, key: "status"},
		{title: m.caseSortMarker("testcase", "testcase"), width: nameW, key: "testcase"},
		{title: m.caseSortMarker("runs", "runs"), width: 6, key: "runs"},
		{title: m.caseSortMarker("flaky", "flaky"), width: 7, key: "flaky"},
		{title: m.caseSortMarker("p50", "p50"), width: 8, key: "p50"},
		{title: m.caseSortMarker("last", "last"), width: 8, key: "last"},
	}
	if m.cases.table == nil {
		m.cases.table = newTTable(cols, m.tableHeight())
	} else {
		m.cases.table.cols = cols
		m.cases.table.height = m.tableHeight()
	}
	rows := make([][]string, 0)
	for _, c := range m.filteredCases() {
		flaky := "—"
		if c.FlakyPct > 0 {
			flaky = fmt.Sprintf("%.0f%%", c.FlakyPct*100)
		} else if c.Flaky {
			flaky = "✦"
		}
		rows = append(rows, []string{
			m.theme.Status(cell(orDash(c.CurrentStatus), 8)),
			cell(c.Label(), nameW),
			cell(fmt.Sprintf("%d", c.Runs), 6),
			cell(flaky, 7),
			cell(orDash(fmtDur(c.P50)), 8),
			cell(fmtAgo(c.LastSeen), 8),
		})
	}
	m.cases.table.setRows(rows)
}

// rebuildHistoryTable rebuilds one case's history.
func (m *Model) rebuildHistoryTable() {
	if m.hist == nil {
		return
	}
	w := m.tableWidth()
	nameW := maxInt(w-(8+8+8), 12)
	cols := []tcol{
		{title: "status", width: 8},
		{title: "testrun", width: nameW},
		{title: "dur", width: 8},
		{title: "when", width: 8},
	}
	if m.hist.table == nil {
		m.hist.table = newTTable(cols, m.tableHeight())
	} else {
		m.hist.table.cols = cols
		m.hist.table.height = m.tableHeight()
	}
	rows := make([][]string, 0)
	for _, h := range m.hist.rows {
		rows = append(rows, []string{
			m.theme.Status(cell(h.Status, 8)),
			cell(h.RunLabel(), nameW),
			cell(fmtDur(h.Duration), 8),
			cell(fmtAgo(h.CreatedAt), 8),
		})
	}
	m.hist.table.setRows(rows)
}

// rebuildPickerTable rebuilds the project picker.
func (m *Model) rebuildPickerTable() {
	if m.picker == nil {
		return
	}
	w := m.tableWidth()
	nameW := maxInt(w-(10+8+9), 12)
	cols := []tcol{
		{title: "project", width: 10},
		{title: "name", width: nameW},
		{title: "runs", width: 8},
		{title: "last run", width: 9},
	}
	if m.picker.table == nil {
		m.picker.table = newTTable(cols, m.tableHeight())
	} else {
		m.picker.table.cols = cols
		m.picker.table.height = m.tableHeight()
	}
	rows := make([][]string, 0)
	for _, p := range m.filteredProjects() {
		rows = append(rows, []string{
			m.theme.accent.Render(cell(p.ID, 10)),
			cell(p.Name, nameW),
			cell(fmt.Sprintf("%d", p.TestRuns), 8),
			cell(fmtAgo(p.LastTestRun), 9),
		})
	}
	m.picker.table.setRows(rows)
}

func orDash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	return s
}

func resultName(r ResultRow) string {
	if r.FullName != "" {
		return r.FullName
	}
	return r.Name
}

// cell renders one table cell: value padded to width-1 plus one trailing
// space — adjacent columns always breathe.
func cell(v string, w int) string {
	if w <= 1 {
		return truncateRunes(v, maxInt(w, 0))
	}
	return padRunes(v, w-1) + " "
}

// knownNewCell renders the verdict split "known/new" — the dashboard's
// headline counter.
func knownNewCell(r RunRow) string {
	return cell(fmt.Sprintf("%d/%d", r.Counters.KnownFails, r.Counters.NewFails), 10)
}

// tableWidth is the main pane's content width (inside the box frame,
// minus the ❯ selection gutter the renderer prepends to every row).
func (m *Model) tableWidth() int {
	return maxInt(m.boxInteriorW()-2, 10)
}

func (m *Model) tableHeight() int {
	// the exact line budget: header bar(1) + box top/bottom(2) + the
	// table's own header underline(1) + legend(1) + mode bar(1) + toast
	// slack(1) — one line over scrolls the header off the terminal.
	h := m.height - 7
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
