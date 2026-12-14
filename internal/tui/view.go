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
		// the side pane starts following the landed selection (2.3), and
		// a short first page (filter hidden most of it) pages on
		cmds := []tea.Cmd{m.schedulePreview(), m.maybeFetchMoreResults()}
		return m, tea.Batch(cmds...)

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

	case treeMsg:
		// one level of the grouped tree landed (the folded :suites flow)
		if m.view != viewRunDetail || m.detail == nil || m.detail.tree == nil {
			return m, nil
		}
		m.loading = false
		m.applyTreeMsg(msg)
		return m, nil

	case groupingsMsg:
		m.applyGroupingsMsg(msg)
		// a pending grouped entry ([g] before the prefetch landed) can now
		// resolve its grouping and fetch the root
		if d := m.detail; d != nil && d.grouped && d.tree != nil && !d.tree.loaded {
			gb := d.groupBy
			if gb == "" {
				gb = firstNonEmpty(m.groupDefault, "suite")
				d.groupBy = gb
				d.tree.groupBy = gb
			}
			return m, m.fetchTreeCmd(d.id, gb, "")
		}
		return m, nil

	case previewTickMsg:
		if cmd := m.applyPreviewTick(msg); cmd != nil {
			return m, cmd
		}
		return m, nil

	case previewMsg:
		m.loading = false
		m.applyPreviewMsg(msg)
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

	case resultsMoreMsg:
		m.applyResultsMore(msg)
		return m, nil

	case settingsInfoMsg:
		if m.set == nil {
			return m, nil
		}
		if msg.reportErr != nil {
			m.set.reportErr = msg.reportErr.Error()
		} else {
			m.set.reportErr = ""
			m.set.report = msg.report
		}
		if msg.healthErr != nil {
			m.set.healthErr = msg.healthErr.Error()
		} else {
			m.set.healthErr = ""
			m.set.health = msg.health
		}
		return m, nil

	case storageMsg:
		// the storage card's fetch landed (add-storage-analytics-
		// retention): doc or error, the pane renders one or the other.
		if m.storage == nil {
			return m, nil
		}
		m.storage.doc, m.storage.err = msg.doc, msg.err
		return m, nil

	case settingsSavedMsg:
		if m.set == nil {
			return m, nil
		}
		m.set.saving = false
		if msg.err != nil {
			m.set.saveErr = msg.err.Error()
			return m, nil
		}
		m.set.saveErr = ""
		m.set.report = msg.cfg
		m.groupDefault = msg.cfg.DefaultGroupBy // the grouped mode follows
		m.toast = "default grouping saved: " + msg.cfg.DefaultGroupBy
		return m, nil

	case downloadDoneMsg:
		if msg.err != nil {
			m.toast = "download failed: " + msg.err.Error()
			return m, nil
		}
		m.toast = "opening " + msg.att.DisplayName() + "…"
		return m, execOpenCmd(m.ctx, msg.att, msg.path)

	case attViewMsg:
		m.applyAttView(msg)
		return m, nil

	case attUploadedMsg:
		m.loading = false
		if msg.err != nil {
			m.toast = "save failed: " + msg.err.Error() + " — the edit stays at the temp file"
			return m, nil
		}
		m.toast = "saved as a NEW attachment (the original never mutates)"
		return m, nil

	case dashListMsg:
		if m.dash == nil {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.dash.err = msg.err.Error()
			return m, nil
		}
		m.dash.err = ""
		m.dash.boards = msg.boards
		m.dash.loaded = true
		return m, nil

	case dashDataMsg:
		if m.dash == nil || m.dash.openID != msg.boardID {
			return m, nil
		}
		m.loading = false
		if msg.err != nil {
			m.dash.dataErr = msg.err.Error()
			return m, nil
		}
		m.dash.dataErr = ""
		m.dash.widgets = msg.widgets
		return m, nil

	case execDoneMsg:
		if msg.editedPath != "" {
			// the EDIT round-trip returned (4.1): changed bytes → tus
			if msg.err != nil {
				m.toast = "editor failed: " + msg.err.Error()
				return m, nil
			}
			return m, m.finishAttEdit(msg.editedPath)
		}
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
			regain = tea.Batch(regain, m.applySSE(msg))
		}
		return m, tea.Batch(m.listenSSE(), regain, m.refetchOnTransition(msg))

	case settleFlashMsg:
		// the settle flash's decay tick (4.6): clear only the flash this
		// tick armed — a NEWER settle's flash keeps its own tick
		if msg.id != m.settleID {
			return m, nil
		}
		m.settleID = ""
		m.rebuildTable()
		return m, nil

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
		case "O":
			// web-open [O] (4.3): the current context's deep link
			if u := m.webURL(); u != "" {
				m.toast = "opening " + u
				return m, openWebCmd(m.ctx, u)
			}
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
	case viewAttachment:
		return m.handleAttKey(k, s)
	case viewDashboards:
		return m.handleDashKey(k, s)
	case viewStorage:
		return m.handleStorageKey(k, s)
	default: // settings
		return m.handleSettingsKey(k, s)
	}
}

// handleStorageKey drives the read-only storage card: [r] refetches,
// esc/q leaves. No writes — the card is a view, not a policy editor.
func (m *Model) handleStorageKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	switch s {
	case "esc", "q", "h", "left":
		return m, m.back()
	case "r":
		if m.storage != nil {
			m.storage = &storageState{}
		}
		return m, m.fetchStorageCmd()
	}
	return m, nil
}

// handleAttKey drives the inline attachment viewer (4.1): scroll, [e]
// the $EDITOR round-trip, [O] the web link, [x] the exec ladder.
func (m *Model) handleAttKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	v := m.att
	if v == nil {
		return m, m.back()
	}
	h := maxInt(m.height-8, 2)
	switch s {
	case "esc", "q":
		return m, m.back() // back() returns to v.from, then clears
	case "e":
		return m, m.startAttEdit()
	case "x":
		if len(v.raw) == 0 {
			return m, m.openAttachmentCmd(v.runID, v.resultID, v.att)
		}
		// re-download through the temp-file ladder (the viewer keeps raw
		// in memory only)
		return m, m.openAttachmentCmd(v.runID, v.resultID, v.att)
	}
	if mv := resolveMove(s); mv != moveNone {
		v.scroll = applyMove(v.scroll, maxInt(len(v.lines)-h, 0), h, mv)
		if v.scroll < 0 {
			v.scroll = 0
		}
	}
	return m, nil
}

// handleDashKey drives the read-only dashboards screen (4.4): the board
// list moves, [↵] opens a board's widgets, [O] the web builder.
func (m *Model) handleDashKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	d := m.dash
	if d == nil {
		return m, m.back()
	}
	switch s {
	case "esc", "q":
		if d.openID != "" {
			d.openID = "" // board closes first (one step out)
			return m, nil
		}
		m.dash = nil
		return m, m.back()
	case "r":
		d.loaded = false
		m.loading = true
		return m, m.fetchDashListCmd()
	case "enter", "l", "right":
		if d.cursor >= 0 && d.cursor < len(d.boards) {
			b := d.boards[d.cursor]
			d.openID = b.ID
			d.widgets = nil
			d.dataErr = ""
			m.loading = true
			return m, m.fetchDashDataCmd(b)
		}
		return m, nil
	}
	if mv := resolveMove(s); mv != moveNone {
		d.cursor = applyMove(d.cursor, len(d.boards), 6, mv)
	}
	return m, nil
}

// webURL is the current view's deep link into the web UI (4.3):
// the project page, a run's report, the #<result-id> selection hash
// (the web's own deep-link law), the dashboards plane, the open
// attachment's direct link (4.2), or the settings plane.
func (m *Model) webURL() string {
	base := strings.TrimRight(m.cfg.Base, "/")
	if base == "" || m.cfg.Project == "" {
		return ""
	}
	proj := base + "/projects/" + url.PathEscape(m.cfg.Project)
	switch m.view {
	case viewRuns:
		return proj
	case viewRunDetail:
		d := m.detail
		if d == nil {
			return proj
		}
		u := proj + "/testruns/" + url.PathEscape(d.id) + "/report/"
		// the split's followed result rides the #<rid> hash
		if d.side != nil && d.side.row.ID != "" {
			u += "#" + url.PathEscape(d.side.row.ID)
		}
		return u
	case viewResultDetail:
		if m.result != nil {
			return proj + "/testruns/" + url.PathEscape(m.result.runID) +
				"/report/#" + url.PathEscape(m.result.row.ID)
		}
	case viewCaseDetail:
		if m.hist != nil && m.hist.c.ID != "" {
			return proj + "/testcases/" + url.PathEscape(m.hist.c.ID)
		}
	case viewCases:
		return proj + "/testcases"
	case viewDashboards:
		// the boards index; an open board deep-links to its own route
		// (web router: /projects/<p>/dashboards[/<board-id>])
		if m.dash != nil && m.dash.openID != "" {
			return proj + "/dashboards/" + url.PathEscape(m.dash.openID)
		}
		return proj + "/dashboards"
	case viewAttachment:
		// the viewer's own direct link (4.2) — exactly the line the pane
		// renders: every attachment always carries it
		if v := m.att; v != nil {
			return m.attWebURL(v.runID, v.resultID, v.att)
		}
	case viewSettings:
		return base + "/settings"
	}
	return ""
}

// handleSettingsKey drives the settings screen: sections move on the
// left, [↵] writes the writable row (the default grouping picker),
// [t] the theme. The keybindings copy lives in help [?] (2.5c).
func (m *Model) handleSettingsKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	st := m.set
	if st == nil {
		return m, nil
	}
	if st.picker {
		switch s {
		case "esc", "q":
			st.picker = false
			return m, nil
		case "enter", " ", "l", "right":
			st.picker = false
			if st.pickerCur >= 0 && st.pickerCur < len(st.pickerTabs) {
				key := st.pickerTabs[st.pickerCur].Key
				st.saving = true
				st.saveErr = ""
				return m, m.saveGroupingCmd(key)
			}
			return m, nil
		}
		if mv := resolveMove(s); mv != moveNone && len(st.pickerTabs) > 0 {
			st.pickerCur = applyMove(st.pickerCur, len(st.pickerTabs), 6, mv)
		}
		return m, nil
	}
	switch s {
	case "r":
		return m, m.fetchSettingsInfoCmd()
	case "enter", "l", "right":
		if st.section == 0 { // Project · General → the grouping picker
			tabs := m.groupTabs
			if len(tabs) == 0 {
				tabs = canonicalGroupings
			}
			cur := firstNonEmpty(st.report.DefaultGroupBy, m.groupDefault, "suite")
			at := 0
			for i, t := range tabs {
				if t.Key == cur {
					at = i
					break
				}
			}
			st.picker = true
			st.pickerTabs = tabs
			st.pickerCur = at
		}
		return m, nil
	case "esc", "q", "h", "left":
		return m, m.back()
	}
	if mv := resolveMove(s); mv != moveNone {
		st.section = applyMove(st.section, len(settingsSections), 4, mv)
	}
	return m, nil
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
// handleDetailKey drives the run detail — the split view (2.3): keys
// shared by both panes first (focus, list toggle, grouping), then the
// FOCUSED pane's own keys (the side detail's steps tree vs the left
// list/tree). The grouping picker is modal over the left pane.
func (m *Model) handleDetailKey(k tea.KeyMsg, s string) (tea.Model, tea.Cmd) {
	d := m.detail
	if d == nil {
		return m, nil
	}
	// the [G] picker: modal — everything else waits
	if d.picker {
		return m.handlePickerGroupKey(s)
	}
	wide := m.splitCapable()
	// the globals fold owns its navigation keys while open (one step out
	// at a time: esc/[q] close the FOLD before the detail; g/G walk the
	// fold instead of the grouping picker).
	if d.globalsOpen && (s == "esc" || s == "q" || s == "g" || s == "G") {
		return m.handleGlobalsKey(s)
	}
	// shared keys (either focus)
	switch s {
	case "tab", "w":
		if wide {
			if d.focus == focusList {
				d.focus = focusDetail
			} else {
				d.focus = focusList
			}
		}
		return m, nil
	case "e":
		if wide {
			d.listOff = !d.listOff
			if d.listOff {
				d.focus = focusDetail // keys go where the pane is
			} else {
				d.focus = focusList // the pane you just summoned
			}
		}
		return m, nil
	case "g":
		return m, m.toggleGrouped()
	case "G":
		return m, m.openGroupPicker()
	case "a":
		// The globals fold (add-run-artifacts): the run's global errors /
		// attachments plane — open onto the side pane (wide) or the single
		// box (narrow); esc/[a] closes it back to the result detail.
		d.globalsOpen = !d.globalsOpen
		if d.globalsOpen {
			d.focus = focusDetail
			d.globalsCur = 0
		}
		return m, nil
	case "esc", "q":
		// one step out at a time: search → grouped → the runs list (the
		// old :suites screen's esc-too-far bug, structurally gone); the
		// globals fold's esc is diverted above (it closes the fold first)
		if m.search.active != "" {
			m.clearSearch()
			return m, nil
		}
		if s == "esc" && d.grouped {
			d.grouped = false
			return m, nil
		}
		m.closeDetail()
		return m, nil
	}
	// the side detail's steps tree takes the keys when focused — the
	// globals fold takes them FIRST when open (it replaced the pane)
	if d.globalsOpen {
		return m.handleGlobalsKey(s)
	}
	if wide && d.focus == focusDetail {
		return m.handleSideKey(s)
	}
	// left pane: the flat list or the grouped tree
	if d.grouped {
		return m.handleTreeListKey(s)
	}
	switch s {
	case "r":
		id := d.id
		d.err = "" // drop the stale error while refetching
		m.loading = true
		return m, m.fetchDetailCmd(id)
	case "1", "2", "3", "4", "5":
		i := int(s[0] - '1')
		if i < len(resultFilters) {
			d.filter = i
			m.rebuildDetailTable()
		}
		return m, nil
	case "n":
		m.nextMatch(1)
		return m, m.schedulePreview()
	case "N":
		m.nextMatch(-1)
		return m, m.schedulePreview()
	case "enter":
		return m, m.detailActivate()
	}
	if isActivate(s) {
		return m, m.detailActivate()
	}
	if resolveMove(s) != moveNone && d.table != nil {
		d.table.move(resolveMove(s))
		return m, tea.Batch(m.schedulePreview(), m.maybeFetchMoreResults())
	}
	return m, nil
}

// detailActivate is enter on the left pane's selection: wide splits
// focus the detail (the preview already follows the cursor), narrow
// keeps the classic full-screen result flow.
func (m *Model) detailActivate() tea.Cmd {
	d := m.detail
	if d == nil {
		return nil
	}
	if !m.splitCapable() {
		if r := m.selectedResult(); r != nil {
			return m.openResultDetail(*r)
		}
		return nil
	}
	d.focus = focusDetail
	// the user asked for it — load now, not on the next debounce tick
	if cmd := m.applyPreviewTick(previewTickMsg{seq: d.previewSeq}); cmd != nil {
		return cmd
	}
	return nil
}

// handleGlobalsKey drives the globals fold (add-run-artifacts): the
// cursor walks the flattened rows, enter/[o] open the full body (the
// opener ladder), esc/[a] closes the fold back to the result detail.
// [O] keeps its global meaning — the web deep-link — through the
// normal key path above.
func (m *Model) handleGlobalsKey(s string) (tea.Model, tea.Cmd) {
	d := m.detail
	switch s {
	case "esc", "a", "q":
		d.globalsOpen = false
		return m, nil
	case "enter", "o", "l", "right":
		if row := d.selectedGlobal(); row != nil {
			return m, m.openRunArtifactCmd(d.id, *row)
		}
		return m, nil
	case "j", "down":
		if rows := d.globalsRows(); len(rows) > 0 {
			d.globalsCur = minInt(d.globalsCur+1, len(rows)-1)
		}
		return m, nil
	case "k", "up":
		d.globalsCur = maxInt(d.globalsCur-1, 0)
		return m, nil
	case "g", "G":
		// g = top, G = bottom (the vim grammar the tree uses)
		if rows := d.globalsRows(); len(rows) > 0 {
			if s == "g" {
				d.globalsCur = 0
			} else {
				d.globalsCur = len(rows) - 1
			}
		}
		return m, nil
	}
	if mv := resolveMove(s); mv != moveNone {
		if rows := d.globalsRows(); len(rows) > 0 {
			d.globalsCur = applyMove(d.globalsCur, len(rows), 8, mv)
		}
	}
	return m, nil
}

// handleSideKey drives the split's right pane (the followed result's
// steps tree) — the result-detail key law, minus the keys the split
// owns (e is the list toggle, so expand-all is E).
func (m *Model) handleSideKey(s string) (tea.Model, tea.Cmd) {
	d := m.detail
	r := d.side
	switch s {
	case "o":
		if r != nil && r.tree != nil {
			if att := r.tree.selectedAttachment(); att != nil {
				return m, m.openAttViewer(r.runID, r.row.ID, *att)
			}
		}
		return m, nil
	case "enter", " ":
		if r == nil || r.tree == nil {
			return m, nil
		}
		if att := r.tree.selectedAttachment(); att != nil {
			return m, m.openAttViewer(r.runID, r.row.ID, *att)
		}
		r.tree.toggle()
		r.ensureVisible(m.sideTreeHeight())
		return m, nil
	case "E":
		if r != nil && r.tree != nil {
			r.tree.expandAll(true)
			r.ensureVisible(m.sideTreeHeight())
		}
		return m, nil
	case "c":
		if r != nil && r.tree != nil {
			r.tree.expandAll(false)
			r.ensureVisible(m.sideTreeHeight())
		}
		return m, nil
	case "n", "N":
		if r != nil {
			if m.search.active != "" {
				dir := 1
				if s == "N" {
					dir = -1
				}
				m.jumpStepTree(r, dir)
				return m, nil
			}
			// 4.6: n/N in the split detail = prev/next RESULT — the web's
			// detail-pane law (the list cursor walks, the pane follows)
			dir := 1
			if s == "N" {
				dir = -1
			}
			if d.table != nil && d.table.len() > 0 {
				d.focus = focusList // the cursor move is a list concern
				d.table.setCursor(d.table.cursor + dir)
				m.detailActivate()
			}
		}
		return m, nil
	}
	if r != nil && r.tree != nil && resolveMove(s) != moveNone {
		r.tree.cursor = applyMove(r.tree.cursor, len(r.tree.flat), m.sideTreeHeight(), resolveMove(s))
		r.ensureVisible(m.sideTreeHeight())
	}
	return m, nil
}

// handleTreeListKey drives the left pane's grouped tree: movement over
// the flattened rows, enter expands groups (lazily fetching children)
// or parks the detail on a result leaf.
func (m *Model) handleTreeListKey(s string) (tea.Model, tea.Cmd) {
	d := m.detail
	if d.tree == nil {
		return m, nil
	}
	su := d.tree
	switch s {
	case "r":
		return m, m.refreshTree()
	case "enter", "l", "right", " ":
		n := su.selectedSuite()
		if n == nil {
			return m, nil
		}
		if n.tn.Type == "result" && n.tn.Result != nil {
			return m, m.detailActivate() // leaf: the detail pane (or narrow full-screen)
		}
		if !n.tn.Expandable {
			return m, nil
		}
		if !n.loaded && !n.expanded {
			m.loading = true
			return m, m.fetchTreeCmd(d.id, su.groupBy, n.tn.Path)
		}
		n.expanded = !n.expanded
		su.reflatten()
		su.ensureVisible(m.leftTreeHeight())
		return m, nil
	case "n":
		m.groupedJump(1)
		return m, m.schedulePreview()
	case "N":
		m.groupedJump(-1)
		return m, m.schedulePreview()
	}
	if resolveMove(s) != moveNone {
		su.cursor = applyMove(su.cursor, len(su.flat), m.leftTreeHeight(), resolveMove(s))
		su.ensureVisible(m.leftTreeHeight())
		return m, m.schedulePreview()
	}
	return m, nil
}

// handlePickerGroupKey drives the [G] grouping picker (modal).
func (m *Model) handlePickerGroupKey(s string) (tea.Model, tea.Cmd) {
	d := m.detail
	switch s {
	case "esc", "q":
		d.picker = false
		return m, nil
	case "enter", " ", "l", "right":
		d.picker = false
		if d.pickerCur >= 0 && d.pickerCur < len(d.pickerTabs) {
			return m, m.setGrouping(d.pickerTabs[d.pickerCur].Key)
		}
		return m, nil
	}
	if mv := resolveMove(s); mv != moveNone && len(d.pickerTabs) > 0 {
		d.pickerCur = applyMove(d.pickerCur, len(d.pickerTabs), 6, mv)
	}
	return m, nil
}

// openGroupPicker is [G]: the settings-derived tab list (cached from
// the open-detail prefetch; the canonical vocabulary on older servers),
// cursor on the active grouping.
func (m *Model) openGroupPicker() tea.Cmd {
	d := m.detail
	if d == nil {
		return nil
	}
	tabs := m.groupTabs
	if len(tabs) == 0 {
		tabs = canonicalGroupings
	}
	cur := firstNonEmpty(d.groupBy, m.groupDefault)
	at := 0
	for i, t := range tabs {
		if t.Key == cur {
			at = i
			break
		}
	}
	d.picker = true
	d.pickerTabs = tabs
	d.pickerCur = at
	if !m.groupingsFetched {
		return m.fetchGroupingsCmd()
	}
	return nil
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
			return m, m.openAttViewer(r.runID, r.row.ID, *att)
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
	m.jumpStepTree(m.result, dir)
}

// jumpStepTree moves one steps-tree's cursor to the next/prev row
// matching the active search (any row when none) — shared by the
// full-screen result pane and the split's side pane.
func (m *Model) jumpStepTree(r *resultDetailState, dir int) {
	if r == nil || r.tree == nil || len(r.tree.flat) == 0 {
		return
	}
	t := r.tree
	match := func(n *treeNode) bool {
		if m.search.active == "" {
			return true
		}
		return searchMatch(m.search.active, n.label) || searchMatch(m.search.active, n.status)
	}
	i := t.cursor
	for step := 0; step < len(t.flat); step++ {
		i += dir
		if i < 0 {
			i = len(t.flat) - 1
		}
		if i >= len(t.flat) {
			i = 0
		}
		if match(t.flat[i]) {
			t.cursor = i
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

// groupedJump moves the grouped tree's cursor to the next/prev row matching
// the active search (any row when no search is active) — the folded
// :suites jump, now over the run detail's left pane.
func (m *Model) groupedJump(dir int) {
	d := m.detail
	if d == nil || d.tree == nil || len(d.tree.flat) == 0 {
		return
	}
	su := d.tree
	match := func(n *suiteNode) bool {
		if m.search.active == "" {
			return true
		}
		name := n.tn.Name
		if n.tn.Result != nil {
			name = resultName(*n.tn.Result)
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
			su.ensureVisible(m.leftTreeHeight())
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
	// the split's focused pane (2.3): the side tree scrolls itself
	if m.view == viewRunDetail && m.detail != nil && m.splitCapable() &&
		m.detail.focus == focusDetail && m.detail.side != nil && m.detail.side.tree != nil {
		r := m.detail.side
		r.tree.cursor = applyMove(r.tree.cursor, len(r.tree.flat), m.sideTreeHeight(), wheelMove(n))
		r.ensureVisible(m.sideTreeHeight())
		return m, nil
	}
	if t := m.activeTable(); t != nil {
		t.move(wheelMove(n))
		if m.view == viewRunDetail {
			return m, m.schedulePreview()
		}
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
	// table rows: select; re-click activates (the run detail's table is
	// hidden while the grouped tree shows — clicks route to the tree)
	if m.geom.tableTop >= 0 && y > m.geom.tableTop &&
		(m.view != viewRunDetail || m.detail == nil || (!m.detail.grouped && !m.detail.picker)) {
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
		if m.view == viewRunDetail {
			// the split pane follows the click (2.3)
			if cmd := m.schedulePreview(); cmd != nil {
				return m, cmd
			}
		}
		if was == idx {
			return m, m.activate()
		}
		return m, nil
	}
	// side-pane steps tree (the split's right pane): select; re-click
	// toggles/opens — same law as the full-screen result view
	if m.view == viewRunDetail && m.splitCapable() && m.detail != nil &&
		m.detail.side != nil && m.detail.side.tree != nil &&
		x >= m.splitLeftInner()+4+1 && y >= m.geom.paneTop && m.geom.paneTop >= 0 {
		r := m.detail.side
		idx := y - m.geom.paneTop + r.scroll
		flat := r.tree.flat
		if idx < 0 || idx >= len(flat) {
			return m, nil
		}
		was := r.tree.cursor
		r.tree.cursor = idx
		if was == idx {
			if att := r.tree.selectedAttachment(); att != nil {
				return m, m.openAttViewer(r.runID, r.row.ID, *att)
			}
			r.tree.toggle()
			r.ensureVisible(m.sideTreeHeight())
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
				return m, m.openAttViewer(m.result.runID, m.result.row.ID, *att)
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
		return m.detailActivate()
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
func (m *Model) applySSE(ev sseMsg) tea.Cmd {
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
		settled := false // a LIVE run just settled → the runs-list flash
		for i := range m.runs {
			if m.runs[i].ID == p.TestRun {
				settled = m.runs[i].Lifecycle != "finished"
				m.runs[i].Lifecycle = "finished"
				m.runs[i].Verdict = p.Verdict
				m.runs[i].FinishReason = p.Reason
				if p.Counters != nil {
					m.runs[i].Counters = *p.Counters
				}
				break
			}
		}
		if settled {
			// the settle flash (4.6): arm BEFORE the rebuild so the row's
			// flash index is already on the table, then schedule the decay
			m.settleID, m.settleAt = p.TestRun, timeNow()
			m.rebuildTable()
			return settleFlashTick(p.TestRun)
		}
		m.rebuildTable()
	case "project.activity":
		// view-only summaries ride lifecycle transitions — already folded
	default:
		// attachment.stored, testcase.*, ingest.quarantine, …: ignored v2
	}
	return nil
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
	withAge, withKN, withCounts, withLife, withDur := w >= 76, w >= 64, w >= 48, w >= 52, w >= 88
	// the RUN- short id column (audit T2, fix-honest-verdicts): same-titled
	// runs are indistinguishable by name — the short id is the identity.
	// 12 = RUN-XXXXXXX (11) + the column's trailing space.
	withRun := w >= 60
	titleW := w - 11 // verdict ("no results" untruncated — 10 chars + the column's trailing space)
	if withRun {
		titleW -= 12
	}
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
	if withDur {
		titleW -= 7
	}
	titleW = maxInt(titleW, 10)
	mk := func(base string, width int, key string) tcol {
		return tcol{title: m.sortMarker(base, key), width: width, key: key}
	}
	cols := []tcol{mk("testrun", titleW, "testrun"), mk("verdict", 11, "verdict")}
	if withRun {
		cols = append(cols, mk("run", 12, "run"))
	}
	if withLife {
		cols = append(cols, mk("life", 10, "life"))
	}
	if withCounts {
		cols = append(cols, mk("✓ ✗ ✱ ↷", 15, "counts"))
	}
	if withKN {
		cols = append(cols, mk("known/new", 10, "known/new"))
	}
	if withDur {
		cols = append(cols, mk("dur", 7, "dur"))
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
		cellsRow = append(cellsRow, m.theme.VerdictColor(cell(verdictWord(r.Verdict), 11)))
		if withRun {
			cellsRow = append(cellsRow, cell(shortRunID(r.ID), 12))
		}
		if withLife {
			// `uploading` (9) fits the 10-wide life column — the lease
			// word replaces `live` for warm-leased runs (openspec
			// add-upload-lease).
			cellsRow = append(cellsRow, cell(r.LifeWord(), 10))
		}
		if withCounts {
			cellsRow = append(cellsRow, cellStyled(m.symbolsCell(r.Counters), 15))
		}
		if withKN {
			cellsRow = append(cellsRow, knownNewCell(r))
		}
		if withDur {
			cellsRow = append(cellsRow, cell(orDash(fmtDur(runDuration(r, timeNow()))), 7))
		}
		if withAge {
			cellsRow = append(cellsRow, cell(fmtAgo(r.CreatedAt), 5))
		}
		trows = append(trows, cellsRow)
	}
	m.table.setRows(trows)
	// the settle flash rides the visible runs row (4.6): the JUST-settled
	// run's index while its flash is live; -1 once off/expired
	m.table.flash = -1
	if m.settleID != "" {
		for i, r := range rows {
			if r.ID == m.settleID && timeNow().Sub(m.settleAt) < settleFlashTTL {
				m.table.flash = i
				break
			}
		}
	}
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
	// split-aware geometry: the left pane's width when both panes show
	w := m.tableWidth()
	h := m.detailTableHeight()
	if m.splitCapable() && !m.detail.listOff {
		w = m.splitLeftInner() - 2 // -2: the table's ❯ gutter (tableWidth's law)
		h = m.detailPaneH(len(m.detailHeadLines())) - 2
	}
	nameW := maxInt(w-(10+8), 12)
	cols := []tcol{
		{title: m.detailSortMarker("status", "status"), width: 10, key: "status"},
		{title: m.detailSortMarker("testcase", "testcase"), width: nameW, key: "testcase"},
		{title: m.detailSortMarker("dur", "dur"), width: 8, key: "dur"},
	}
	if m.detail.table == nil {
		m.detail.table = newTTable(cols, h)
	} else {
		m.detail.table.cols = cols
		m.detail.table.height = h
	}
	// LAZY rows (add-offline-report task 5): the filtered results stay
	// typed; the viewport styles only its window at render time — a
	// 16k-result run costs ~30 stringified rows per frame, not 16k per
	// rebuild.
	filtered := m.filteredResults()
	data := make([]any, len(filtered))
	for i := range filtered {
		data[i] = filtered[i]
	}
	nameWidth := nameW
	m.detail.table.setData(data, func(v any) []string {
		f := v.(ResultRow)
		// ONE status cell: symbol + word (the old st+status pair wasted
		// a column; narrow panes ellipsis the word, the symbol stays)
		return []string{
			statusSymbolStyled(m, f.Status) + " " + m.theme.Status(cell(f.Status, 8)),
			// Name in the row (2.4) — the full path lives in the detail
			cell(resultListName(f), nameWidth),
			cell(fmtDur(f.Duration), 8),
		}
	})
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
	// LAZY rows (same law as the results table): the case list of a big
	// project is result-count-shaped; the viewport styles its window.
	filtered := m.filteredCases()
	data := make([]any, len(filtered))
	for i := range filtered {
		data[i] = filtered[i]
	}
	nameWidth := nameW
	m.cases.table.setData(data, func(v any) []string {
		c := v.(CaseRow)
		flaky := "—"
		if c.FlakyPct > 0 {
			flaky = fmt.Sprintf("%.0f%%", c.FlakyPct*100)
		} else if c.Flaky {
			flaky = "✦"
		}
		return []string{
			m.theme.Status(cell(orDash(c.CurrentStatus), 8)),
			cell(c.Label(), nameWidth),
			cell(fmt.Sprintf("%d", c.Runs), 6),
			cell(flaky, 7),
			cell(orDash(fmtDur(c.P50)), 8),
			cell(fmtAgo(c.LastSeen), 8),
		}
	})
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

// resultListName is the LIST/tree label (2.4): Name first — the row is
// scannable (the suite/package context is the row's position); the full
// path stays in the detail pane's header.
func resultListName(r ResultRow) string {
	if r.Name != "" {
		return r.Name
	}
	return r.FullName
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
