// model.go — the Bubble Tea root model (add-tui-v2, the k9s-style
// rewrite): an ELM-architecture dashboard over one project's public v1
// API with a view set (runs · run detail · result detail · cases · case
// history · settings · dashboards · project picker · startup wizard),
// three input modes (normal · `:` command · `/` search), one unified
// navigation law (arrows AND vim keys everywhere — keys.go), mouse
// (wheel scrolls, click selects, header-click sorts), attachments via
// tea.Exec, and SSE silently ticking the runs table (the live-feed pane
// is gone). All I/O rides commands; state mutates only on Update.
package tui

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/burgdev/testorama/internal/apiclient"
)

// Config is everything Run needs. Base and Project may be empty — the
// startup wizard prompts for them (flags still win for scripts).
type Config struct {
	Base    string        // server origin, e.g. http://127.0.0.1:8080
	Project string        // project id
	APIKey  string        // bearer token ("" for auth mode none)
	Timeout time.Duration // per-request HTTP timeout
	Theme   string        // auto | light | dark
	Limit   int           // list page size (default 50)
}

// viewKind is the active pane.
type viewKind int

const (
	viewWizardURL viewKind = iota // startup: missing -a
	viewPicker                    // project picker (wizard or :projects)
	viewRuns
	viewRunDetail
	viewResultDetail
	viewCases
	viewCaseDetail
	viewSettings
	viewDashboards
	viewSuites
)

func (v viewKind) title() string {
	switch v {
	case viewWizardURL:
		return "connect"
	case viewPicker:
		return "projects"
	case viewRuns:
		return "testruns"
	case viewRunDetail:
		return "testrun"
	case viewResultDetail:
		return "result"
	case viewCases:
		return "testcases"
	case viewCaseDetail:
		return "testcase"
	case viewSettings:
		return "settings"
	case viewDashboards:
		return "dashboards"
	default:
		return "suites"
	}
}

// inputMode is the keyboard mode (normal | command | search).
type inputMode int

const (
	modeNormal inputMode = iota
	modeCommand
	modeSearch
)

// quickFilter is one list quick-filter (keys 1-5); filters are
// client-side over the loaded page — instant, no refetch round-trip.
type quickFilter struct {
	key   string // the binding shown in the status bar
	label string
	match func(RunRow) bool
}

var quickFilters = []quickFilter{
	{"1", "all", func(RunRow) bool { return true }},
	{"2", "failed", func(r RunRow) bool { return r.Verdict == "failed" }},
	{"3", "unstable", func(r RunRow) bool { return r.Verdict == "unstable" }},
	{"4", "live", func(r RunRow) bool { return r.Lifecycle == "live" }},
}

// resultFilters are the run detail's quick filters over the loaded
// results page (default: ALL — a green run must open showing its
// passes, not an empty pane; the failure drill-down is one keypress
// away on [2]).
var resultFilters = []quickFilterResult{
	{"1", "all", func(ResultRow) bool { return true }},
	{"2", "fails", func(r ResultRow) bool { return r.Status == "failed" || r.Status == "broken" }},
	{"3", "failed", func(r ResultRow) bool { return r.Status == "failed" }},
	{"4", "broken", func(r ResultRow) bool { return r.Status == "broken" }},
	{"5", "skipped", func(r ResultRow) bool { return r.Status == "skipped" }},
}

type quickFilterResult struct {
	key   string
	label string
	match func(ResultRow) bool
}

// runDetailState is the run drill-down: header facts + the results table
// (quick-filtered client-side; every row opens the result detail). err
// is the LAST fetch failure rendered IN THE PANE (run or results fetch)
// — a failed load must never look like an empty run.
type runDetailState struct {
	id      string
	run     RunDetail
	results []ResultRow // the loaded page (all statuses)
	total   int64       // server-side total of ALL results
	err     string      // last fetch error ("" = clean)
	table   *ttable
	filter  int // index into resultFilters
	sort    columnSort
}

// resultDetailState is the deep result pane: the synthesized per-result
// document rendered as the three-group steps tree + metadata + history
// strip + attachments.
type resultDetailState struct {
	runID   string
	runName string
	row     ResultRow // the list row (message, flaky, duration)
	doc     resultDetailDoc
	tree    *stepTree
	scroll  int // first visible line of the tree pane
	loaded  bool
	err     error
}

// casesState is the testcase list.
type casesState struct {
	rows  []CaseRow
	total int64
	table *ttable
	sort  columnSort
	err   string
}

// caseDetailState is one case's cross-run history.
type caseDetailState struct {
	c     CaseRow
	rows  []HistoryRow
	total int64
	table *ttable
	err   string
}

// pickerState is the project picker (wizard at startup or :projects
// later). fromWizard records whether selecting re-roots the session
// (always) and whether the URL prompt preceded it.
type pickerState struct {
	rows    []ProjectRow
	table   *ttable
	err     string
	loading bool
	wizard  bool // came from the startup wizard (esc quits instead of popping back)
}

// suiteNode is one node of the suites tree (a group with lazily-fetched
// children, or a result leaf).
type suiteNode struct {
	tn       TreeNode
	children []*suiteNode
	loaded   bool // group's children fetched
	expanded bool
	depth    int
}

// suitesState is the grouped-results view (:suites) of one testrun.
type suitesState struct {
	runID, runName string
	groupBy        string
	roots          []*suiteNode
	flat           []*suiteNode
	cursor         int
	scroll         int
	loaded         bool // root level fetched
	err            string
	truncated      bool
	results        int64
}

// columnSort is one table's mouse-driven sort (header click toggles;
// key names the LOGICAL column — width degradation reshuffles rendered
// columns, the keys stay stable).
type columnSort struct {
	key string // "" = server order
	asc bool
}

// Model is the root Bubble Tea model.
type Model struct {
	cfg   Config
	fetch *fetcher
	theme *Theme

	width, height int

	runs     []RunRow
	total    int64 // server-side total
	table    *ttable
	filter   int // index into quickFilters
	sort     columnSort
	loading  bool
	loadErr  string
	lastLoad time.Time

	view   viewKind
	detail *runDetailState
	result *resultDetailState
	cases  *casesState
	hist   *caseDetailState
	picker *pickerState
	suites *suitesState
	help   bool

	mode   inputMode
	cmd    commandState
	search searchState

	sse        <-chan sseMsg
	sseMgr     *sseManager
	sseRefetch <-chan struct{}
	sseStat    string // connecting | live | reconnecting | error: …

	// refetchArmed guards the single refetch listener (sse.go's contract).
	refetchArmed bool

	// toast is a transient status message (attachment opened, command
	// errors); it clears on the next keypress.
	toast string

	// geom records the last frame's clickable regions (mouse.go reads
	// them; render.go writes them).
	geom frameGeom

	begun    bool // the wizard resolved — SSE + fetches are live
	quitting bool
}

// searchState is the `/` mode editor + the applied filter.
type searchState struct {
	buf    string // live edit buffer
	active string // committed filter ("" = none) — also filters as-you-type
}

// frameGeom is the clickable geometry of the last rendered frame.
type frameGeom struct {
	tableTop  int // screen line of the current table's header row (-1 none)
	cols      []geomCol
	tableKind string // runs | results | cases | history | picker
	paneTop   int    // first line of the scrolling pane (result detail)
	paneH     int
}

type geomCol struct {
	x0, w int
	label string
}

// New builds the model (and its theme/renderer) from cfg. Empty
// Base/Project start the wizard. Callers wiring tests inject
// width/height via tea.WindowSizeMsg.
func New(cfg Config) *Model {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	m := &Model{
		cfg:     cfg,
		fetch:   newFetcher(apiclient.New(cfg.Base, cfg.APIKey, cfg.Timeout), cfg.Project, cfg.Limit),
		theme:   NewTheme(cfg.Theme, lipgloss.NewRenderer(stdout())),
		filter:  0,
		sseStat: "connecting",
		width:   80,
		height:  24,
	}
	m.sort = columnSort{}
	switch {
	case cfg.Base == "":
		m.view = viewWizardURL
		m.search.buf = defaultServerURL
	case cfg.Project == "":
		m.view = viewPicker
		m.picker = &pickerState{wizard: true}
	default:
		m.view = viewRuns
		m.begun = true
	}
	// Build the empty tables up front: View renders before the first
	// fetch lands (slice-1's value table made this implicit; the ttable
	// pointer must exist from frame one).
	m.rebuildTable()
	return m
}

const defaultServerURL = "http://127.0.0.1:8080"

// Init starts the right fetches for the entry state.
func (m *Model) Init() tea.Cmd {
	switch m.view {
	case viewWizardURL:
		return nil
	case viewPicker:
		return m.fetchProjectsCmd()
	default:
		return m.begin()
	}
}

// begin is the connected startup: SSE + first list fetch + the re-true
// ticker. Also the re-entry after the wizard resolves everything.
func (m *Model) begin() tea.Cmd {
	m.begun = true
	m.view = viewRuns
	var cmds []tea.Cmd
	if m.sseMgr != nil {
		m.sseMgr.start()
		m.sse = m.sseMgr.out
		m.sseRefetch = m.sseMgr.refetch
		cmds = append(cmds, m.listenSSE(), m.listenRefetch())
	}
	cmds = append(cmds, m.fetchRunsCmd(), tickEvery(30*time.Second))
	return tea.Batch(cmds...)
}

// --- messages ------------------------------------------------------------

type runsMsg struct {
	rows    []RunRow
	total   int64
	err     error
	fetched time.Time
}

type detailMsg struct {
	id         string
	run        RunDetail
	results    []ResultRow
	total      int64
	err        error // the run detail fetch failed
	resultsErr error // the results page fetch failed (run still renders)
}

type resultDetailMsg struct {
	runID string
	rowID string
	doc   resultDetailDoc
	err   error
}

type projectsMsg struct {
	rows []ProjectRow
	err  error
}

type suitesMsg struct {
	runID string
	node  string // "" = root
	doc   TreeResult
	err   error
}

type casesMsg struct {
	rows  []CaseRow
	total int64
	err   error
}

type historyMsg struct {
	caseID string
	rows   []HistoryRow
	total  int64
	err    error
}

type tickMsg time.Time

type sseClosedMsg struct{}

// quitCmd is the shared quit command (commands.go + ctrl+c).
func quitCmd() tea.Cmd { return tea.Quit }

// tickEvery re-arms the slow re-true ticker.
func tickEvery(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

// listenSSE bridges ONE channel message into the Update loop; Update
// re-issues it after every message (the ELM continuation pattern).
func (m *Model) listenSSE() tea.Cmd {
	if m.sse == nil {
		return nil
	}
	ch := m.sse
	return func() tea.Msg {
		msg, ok := <-ch
		if !ok {
			return sseClosedMsg{}
		}
		return msg
	}
}

// listenRefetch bridges the reader's resume:reset signal. Exactly ONE
// listener is armed at any time (sse.go's contract — each armed listener
// is a goroutine parked on the signal channel until the next reset).
func (m *Model) listenRefetch() tea.Cmd {
	if m.sseRefetch == nil || m.refetchArmed {
		return nil
	}
	ch := m.sseRefetch
	m.refetchArmed = true
	return func() tea.Msg {
		if _, ok := <-ch; !ok {
			return nil
		}
		return refetchMsg{}
	}
}

type refetchMsg struct{}

// --- fetch commands --------------------------------------------------------

// fetchRunsCmd fetches the list on a fresh context (never the model's).
func (m *Model) fetchRunsCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rows, total, err := f.listRuns(ctx)
		return runsMsg{rows: rows, total: total, err: err, fetched: time.Now()}
	}
}

// fetchDetailCmd fetches one run's detail + full results page. A failed
// results fetch is NEVER dropped silently (the old nil,0 swallow made a
// fetch error indistinguishable from an empty run) — it rides its own
// field so the pane can show it with a retry.
func (m *Model) fetchDetailCmd(id string) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		run, err := f.runDetail(ctx, id)
		if err != nil {
			return detailMsg{id: id, err: err}
		}
		results, total, ferr := f.listResults(ctx, id, "", 500)
		if ferr != nil {
			return detailMsg{id: id, run: run, resultsErr: ferr}
		}
		return detailMsg{id: id, run: run, results: results, total: total}
	}
}

// fetchResultDetailCmd fetches the synthesized per-result document.
func (m *Model) fetchResultDetailCmd(runID string, row ResultRow) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		doc, err := f.resultDetail(ctx, runID, row.ID)
		return resultDetailMsg{runID: runID, rowID: row.ID, doc: doc, err: err}
	}
}

// fetchSuitesCmd fetches one level of the suites tree ("" node = root).
func (m *Model) fetchSuitesCmd(runID, groupBy, node string) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		doc, err := f.resultsTree(ctx, runID, groupBy, node)
		return suitesMsg{runID: runID, node: node, doc: doc, err: err}
	}
}

// openSuites opens the suites view for the selected (or newest) testrun.
// groupBy selects the grouping (suite | behaviors | package | file | any
// label key).
func (m *Model) openSuites(groupBy string) tea.Cmd {
	if groupBy == "" {
		groupBy = "suite"
	}
	var run *RunRow
	if m.view == viewRuns {
		run = m.selectedRun()
	}
	if run == nil && len(m.runs) > 0 {
		run = &m.runs[0]
	}
	if m.detail != nil && m.detail.run.ID != "" {
		run = &m.detail.run.RunRow
	}
	if run == nil {
		m.toast = "no testruns loaded — open a project with testruns first"
		return nil
	}
	m.view = viewSuites
	m.suites = &suitesState{runID: run.ID, runName: run.Name(), groupBy: groupBy}
	return m.fetchSuitesCmd(run.ID, groupBy, "")
}

// applySuitesMsg splices one fetched level into the tree.
func (m *Model) applySuitesMsg(msg suitesMsg) {
	s := m.suites
	if s == nil || s.runID != msg.runID {
		return
	}
	if msg.err != nil {
		s.err = msg.err.Error()
		return
	}
	s.err = ""
	s.results = msg.doc.Results
	s.truncated = msg.doc.Truncated
	nodes := make([]*suiteNode, 0, len(msg.doc.Children))
	for _, tn := range msg.doc.Children {
		nodes = append(nodes, &suiteNode{tn: tn, depth: 0})
	}
	if msg.node == "" {
		s.roots = nodes
		s.loaded = true
	} else if n := findSuiteNode(s.roots, msg.node); n != nil {
		n.children = nodes
		n.loaded = true
		n.expanded = true
	}
	s.reflatten()
}

// findSuiteNode locates a node by its expansion path.
func findSuiteNode(nodes []*suiteNode, path string) *suiteNode {
	for _, n := range nodes {
		if n.tn.Path == path {
			return n
		}
		if len(n.children) > 0 {
			if found := findSuiteNode(n.children, path); found != nil {
				return found
			}
		}
	}
	return nil
}

// reflatten rebuilds the visible-rows slice from the expansion state.
func (s *suitesState) reflatten() {
	s.flat = s.flat[:0]
	var walk func(nodes []*suiteNode)
	walk = func(nodes []*suiteNode) {
		for _, n := range nodes {
			s.flat = append(s.flat, n)
			if n.expanded {
				walk(n.children)
			}
		}
	}
	walk(s.roots)
	if s.cursor >= len(s.flat) {
		s.cursor = maxInt(len(s.flat)-1, 0)
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
}

// selectedSuite is the row under the cursor.
func (s *suitesState) selectedSuite() *suiteNode {
	if s.cursor < 0 || s.cursor >= len(s.flat) {
		return nil
	}
	return s.flat[s.cursor]
}

// fetchProjectsCmd fetches the picker's rows.
func (m *Model) fetchProjectsCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rows, err := f.listProjects(ctx)
		return projectsMsg{rows: rows, err: err}
	}
}

// fetchCasesCmd fetches the testcase list.
func (m *Model) fetchCasesCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rows, total, err := f.listCases(ctx)
		return casesMsg{rows: rows, total: total, err: err}
	}
}

// fetchHistoryCmd fetches one case's cross-run history.
func (m *Model) fetchHistoryCmd(c CaseRow) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		rows, total, err := f.caseHistory(ctx, c.ID)
		return historyMsg{caseID: c.ID, rows: rows, total: total, err: err}
	}
}

// --- navigation -----------------------------------------------------------

// gotoView switches top-level views, lazily fetching their data.
func (m *Model) gotoView(v viewKind) tea.Cmd {
	m.search.buf = ""
	m.search.active = ""
	switch v {
	case viewRuns:
		m.view = viewRuns
		m.rebuildTable()
		return nil
	case viewCases:
		m.view = viewCases
		if m.cases == nil {
			m.cases = &casesState{sort: columnSort{}}
			m.rebuildCasesTable()
			return m.fetchCasesCmd()
		}
		m.rebuildCasesTable()
		return nil
	case viewSettings, viewDashboards:
		m.view = v
		return nil
	default:
		return nil
	}
}

// back pops one navigation level (esc/h).
func (m *Model) back() tea.Cmd {
	switch m.view {
	case viewRunDetail:
		m.view = viewRuns
		m.detail = nil
		m.rebuildTable()
	case viewResultDetail:
		m.view = viewRunDetail
		m.result = nil
		if m.detail != nil {
			m.rebuildDetailTable()
		}
	case viewCaseDetail:
		m.view = viewCases
		m.hist = nil
		if m.cases != nil {
			m.rebuildCasesTable()
		}
	case viewCases, viewSettings, viewDashboards:
		return m.gotoView(viewRuns)
	case viewPicker:
		if m.picker != nil && m.picker.wizard {
			m.quitting = true
			return quitCmd()
		}
		m.picker = nil
		m.view = viewRuns
		m.rebuildTable()
	default:
		// viewRuns: esc clears filters/search
		m.filter = 0
		m.search = searchState{}
		m.sort = columnSort{}
		m.rebuildTable()
	}
	return nil
}

// openPicker opens the project picker (from :projects or the wizard).
// The table is built eagerly — a failed fetch then shows an empty table
// + the error line, never a nil deref.
func (m *Model) openPicker(wizard bool) tea.Cmd {
	m.view = viewPicker
	if m.picker == nil || m.picker.rows == nil {
		m.picker = &pickerState{wizard: wizard}
	} else {
		m.picker.wizard = wizard
	}
	m.rebuildPickerTable()
	return m.fetchProjectsCmd()
}

// selectedProject is the picker row under the cursor.
func (m *Model) selectedProject() *ProjectRow {
	if m.picker == nil || m.picker.table == nil {
		return nil
	}
	rows := m.filteredProjects()
	i := m.picker.table.cursor
	if i < 0 || i >= len(rows) {
		return nil
	}
	return &rows[i]
}

// filteredProjects applies the active search to the loaded list (the
// picker shares the global `/` search state).
func (m *Model) filteredProjects() []ProjectRow {
	if m.picker == nil {
		return nil
	}
	if m.search.active == "" {
		return m.picker.rows
	}
	q := m.search.active
	var out []ProjectRow
	for _, p := range m.picker.rows {
		if strings.Contains(strings.ToLower(p.ID), q) || strings.Contains(strings.ToLower(p.Name), q) {
			out = append(out, p)
		}
	}
	return out
}

// pickProject re-roots the whole session on one project: every view's
// state drops, the fetcher and SSE re-scope, the runs list reloads.
func (m *Model) pickProject(id string) tea.Cmd {
	if id == "" || (id == m.cfg.Project && m.begun) {
		// same project: just close the picker
		m.picker = nil
		return m.gotoView(viewRuns)
	}
	m.cfg.Project = id
	m.fetch = newFetcher(apiclient.New(m.cfg.Base, m.cfg.APIKey, m.cfg.Timeout), id, m.cfg.Limit)
	m.runs = nil
	m.total = 0
	m.detail = nil
	m.result = nil
	m.cases = nil
	m.hist = nil
	m.picker = nil
	m.suites = nil
	m.filter = 0
	m.search = searchState{}
	m.sort = columnSort{}
	m.sseStat = "connecting"
	m.loadErr = ""
	if m.sseMgr != nil {
		m.sseMgr.switchProject(id)
	}
	m.persist()
	if !m.begun {
		return m.begin()
	}
	m.view = viewRuns
	m.rebuildTable()
	return m.fetchRunsCmd()
}

// openDetail starts the drill-down fetch for id.
func (m *Model) openDetail(id string) tea.Cmd {
	m.view = viewRunDetail
	m.detail = &runDetailState{id: id, filter: 0, sort: columnSort{}}
	m.loading = true
	return m.fetchDetailCmd(id)
}

// closeDetail pops back to the list.
func (m *Model) closeDetail() {
	m.view = viewRuns
	m.detail = nil
	m.result = nil
	m.rebuildTable()
}

// openResultDetail opens the deep result pane for one row.
func (m *Model) openResultDetail(row ResultRow) tea.Cmd {
	name := ""
	if m.detail != nil {
		name = m.detail.run.Name()
	}
	m.view = viewResultDetail
	m.result = &resultDetailState{runID: m.detailID(), runName: name, row: row}
	m.loading = true
	return m.fetchResultDetailCmd(m.detailID(), row)
}

func (m *Model) detailID() string {
	if m.detail != nil {
		return m.detail.id
	}
	if m.result != nil {
		return m.result.runID
	}
	return ""
}

// openCaseDetail opens one case's cross-run history (table built
// eagerly — same nil-guard law as the picker).
func (m *Model) openCaseDetail(c CaseRow) tea.Cmd {
	m.view = viewCaseDetail
	m.hist = &caseDetailState{c: c}
	m.rebuildHistoryTable()
	return m.fetchHistoryCmd(c)
}

// setFilter switches the quick-filter, keeping the cursor in range.
func (m *Model) setFilter(i int) {
	if i < 0 || i >= len(quickFilters) || i == m.filter {
		return
	}
	m.filter = i
	m.rebuildTable()
}

// cycleTheme rotates auto → dark → light → auto.
func (m *Model) cycleTheme() {
	m.theme.Cycle()
	m.rebuildTables()
	m.persist()
}

// setTheme pins one mode.
func (m *Model) setTheme(mode string) {
	m.theme = NewTheme(mode, m.theme.rend)
	m.rebuildTables()
	m.persist()
}

// rebuildTables rebuilds every live table (theme/sort/size changes).
func (m *Model) rebuildTables() {
	m.rebuildTable()
	if m.detail != nil {
		m.rebuildDetailTable()
	}
	if m.cases != nil {
		m.rebuildCasesTable()
	}
	if m.hist != nil {
		m.rebuildHistoryTable()
	}
	if m.picker != nil {
		m.rebuildPickerTable()
	}
}

// --- search ---------------------------------------------------------------

// applySearch commits the edit buffer as the active filter.
func (m *Model) applySearch() {
	m.search.active = strings.ToLower(strings.TrimSpace(m.search.buf))
	m.rebuildTables()
}

// clearSearch drops the filter (esc).
func (m *Model) clearSearch() {
	m.search.buf = ""
	m.search.active = ""
	m.rebuildTables()
}

// searchMatch reports whether s matches the active search.
func searchMatch(active, s string) bool {
	if active == "" {
		return true
	}
	return strings.Contains(strings.ToLower(s), active)
}

// runMatches is one run row against the active search (name, ref,
// verdict, lifecycle — any field hits).
func runMatches(r RunRow, q string) bool {
	if q == "" {
		return true
	}
	return searchMatch(q, r.Name()) || searchMatch(q, r.Verdict) ||
		searchMatch(q, r.Lifecycle) || searchMatch(q, r.ExternalRef)
}

// nextMatch / prevMatch move the current table's cursor through its
// (filtered — every row matches) rows, wrapping.
func (m *Model) nextMatch(dir int) {
	t := m.activeTable()
	if t == nil || t.len() == 0 {
		return
	}
	cur := t.cursor + dir
	if cur < 0 {
		cur = t.len() - 1
	}
	if cur >= t.len() {
		cur = 0
	}
	t.setCursor(cur)
}

// activeTable resolves the current view's table (nil for tree panes and
// not-yet-built tables — a table that has never been rebuilt must not
// receive movement).
func (m *Model) activeTable() *ttable {
	var t *ttable
	switch m.view {
	case viewRuns:
		t = m.table
	case viewRunDetail:
		if m.detail != nil {
			t = m.detail.table
		}
	case viewCases:
		if m.cases != nil {
			t = m.cases.table
		}
	case viewCaseDetail:
		if m.hist != nil {
			t = m.hist.table
		}
	case viewPicker:
		if m.picker != nil {
			t = m.picker.table
		}
	}
	if t == nil {
		return nil
	}
	return t
}

// --- list accessors (filter + search compose) ------------------------------

// filteredRuns applies the active quick-filter AND search to the page.
func (m *Model) filteredRuns() []RunRow {
	f := quickFilters[m.filter]
	out := make([]RunRow, 0, len(m.runs))
	for _, r := range m.runs {
		if f.match(r) && runMatches(r, m.search.active) {
			out = append(out, r)
		}
	}
	if m.sort.key != "" {
		sortRuns(out, m.sort)
	}
	return out
}

// selectedRun is the row under the cursor (nil when the filtered list is
// empty).
func (m *Model) selectedRun() *RunRow {
	if m.table == nil {
		return nil
	}
	rows := m.filteredRuns()
	i := m.table.cursor
	if i < 0 || i >= len(rows) {
		return nil
	}
	return &rows[i]
}

// filteredResults applies the detail's quick-filter AND search.
func (m *Model) filteredResults() []ResultRow {
	if m.detail == nil {
		return nil
	}
	f := resultFilters[m.detail.filter]
	out := make([]ResultRow, 0, len(m.detail.results))
	for _, r := range m.detail.results {
		if f.match(r) && (searchMatch(m.search.active, resultName(r)) || searchMatch(m.search.active, r.Status)) {
			out = append(out, r)
		}
	}
	if m.detail.sort.key != "" {
		sortResults(out, m.detail.sort)
	}
	return out
}

// selectedResult is the run detail's row under the cursor.
func (m *Model) selectedResult() *ResultRow {
	if m.detail == nil {
		return nil
	}
	rows := m.filteredResults()
	i := m.detail.table.cursor
	if i < 0 || i >= len(rows) {
		return nil
	}
	return &rows[i]
}

// filteredCases applies the active search to the cases page.
func (m *Model) filteredCases() []CaseRow {
	if m.cases == nil {
		return nil
	}
	out := make([]CaseRow, 0, len(m.cases.rows))
	for _, c := range m.cases.rows {
		if searchMatch(m.search.active, c.Label()) || searchMatch(m.search.active, c.CurrentStatus) {
			out = append(out, c)
		}
	}
	if m.cases.sort.key != "" {
		sortCases(out, m.cases.sort)
	}
	return out
}

// selectedCase is the cases view's row under the cursor.
func (m *Model) selectedCase() *CaseRow {
	if m.cases == nil {
		return nil
	}
	rows := m.filteredCases()
	i := m.cases.table.cursor
	if i < 0 || i >= len(rows) {
		return nil
	}
	return &rows[i]
}

// selectedHistory is the case history's row under the cursor.
func (m *Model) selectedHistory() *HistoryRow {
	if m.hist == nil || m.hist.table == nil {
		return nil
	}
	i := m.hist.table.cursor
	if i < 0 || i >= len(m.hist.rows) {
		return nil
	}
	return &m.hist.rows[i]
}

// --- client-side sorting (mouse header-click) ------------------------------

// sortRuns orders the runs page by one logical column key.
func sortRuns(rows []RunRow, s columnSort) {
	var less func(i, j int) bool
	switch s.key {
	case "testrun":
		less = func(i, j int) bool { return rows[i].Name() < rows[j].Name() }
	case "verdict":
		less = func(i, j int) bool { return rows[i].Verdict < rows[j].Verdict }
	case "life":
		less = func(i, j int) bool { return rows[i].Lifecycle < rows[j].Lifecycle }
	case "counts":
		less = func(i, j int) bool { return rows[i].Counters.Total < rows[j].Counters.Total }
	case "known/new":
		less = func(i, j int) bool {
			return rows[i].Counters.KnownFails+rows[i].Counters.NewFails <
				rows[j].Counters.KnownFails+rows[j].Counters.NewFails
		}
	case "age":
		less = func(i, j int) bool { return rows[i].CreatedAt < rows[j].CreatedAt }
	default:
		return
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if s.asc {
			return less(i, j)
		}
		return less(j, i)
	})
}

// sortResults orders the results page by one logical column key.
func sortResults(rows []ResultRow, s columnSort) {
	var less func(i, j int) bool
	switch s.key {
	case "testcase":
		less = func(i, j int) bool { return resultName(rows[i]) < resultName(rows[j]) }
	case "status":
		less = func(i, j int) bool { return rows[i].Status < rows[j].Status }
	case "dur":
		less = func(i, j int) bool { return rows[i].Duration < rows[j].Duration }
	default:
		return
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if s.asc {
			return less(i, j)
		}
		return less(j, i)
	})
}

// sortCases orders the cases page by one logical column key.
func sortCases(rows []CaseRow, s columnSort) {
	var less func(i, j int) bool
	switch s.key {
	case "testcase":
		less = func(i, j int) bool { return rows[i].Label() < rows[j].Label() }
	case "status":
		less = func(i, j int) bool { return rows[i].CurrentStatus < rows[j].CurrentStatus }
	case "runs":
		less = func(i, j int) bool { return rows[i].Runs < rows[j].Runs }
	case "flaky":
		less = func(i, j int) bool { return rows[i].FlakyPct < rows[j].FlakyPct }
	case "p50":
		less = func(i, j int) bool { return rows[i].P50 < rows[j].P50 }
	case "last":
		less = func(i, j int) bool { return rows[i].LastSeen < rows[j].LastSeen }
	default:
		return
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if s.asc {
			return less(i, j)
		}
		return less(j, i)
	})
}
