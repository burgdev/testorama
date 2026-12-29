// model.go — the Bubble Tea root model (add-tui-v2, the k9s-style
// rewrite): an ELM-architecture dashboard over one project's public v1
// API with a view set (runs · run detail · result detail · cases · case
// history · settings · project picker · startup wizard),
// three input modes (normal · `:` command · `/` search), one unified
// navigation law (arrows AND vim keys everywhere — keys.go), mouse
// (wheel scrolls, click selects, header-click sorts), attachments via
// tea.Exec, and SSE silently ticking the runs table (the live-feed pane
// is gone). All I/O rides commands; state mutates only on Update.
package tui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
	viewAttachment
	viewDashboards
	viewStorage // storage analytics card (add-storage-analytics-retention, read-only)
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
	case viewAttachment:
		return "attachment"
	case viewDashboards:
		return "dashboards"
	case viewStorage:
		return "storage"
	default:
		return "testrun"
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

// splitFocus is which split pane takes the tree/detail keys (Tab/[w]).
type splitFocus int

const (
	focusList splitFocus = iota
	focusDetail
)

// splitMinCols is the terminal width at which the run detail renders
// BOTH panes; narrower falls back to one pane at a time (the classic
// list → full-screen result flow — the audit's <100-cols rule).
const splitMinCols = 100

// runDetailState is the run drill-down (add-tui-v2 2.3/2.4): header
// facts + the SPLIT VIEW — results list/tree left, the selected result's
// detail right, following the cursor (debounced fetch, cached by id) —
// plus the grouped mode (the folded :suites tree). err is the LAST fetch
// failure rendered IN THE PANE (run or results fetch) — a failed load
// must never look like an empty run.
type runDetailState struct {
	id      string
	run     RunDetail
	results []ResultRow // the loaded page (all statuses)
	total   int64       // server-side total of ALL results
	err     string      // last fetch error ("" = clean)
	table   *ttable
	filter  int // index into resultFilters
	sort    columnSort

	// The globals fold (add-run-artifacts): the run's global errors /
	// attachments plane, toggled with [a]; the cursor walks the fold's
	// flattened rows (enter/[o] open the full body, esc returns).
	globalsOpen bool
	globalsCur  int

	// split view (2.3)
	listOff      bool                       // [e]: the list hides — detail full width
	focus        splitFocus                 // Tab/[w]: which pane takes the keys
	side         *resultDetailState         // the right pane (nil = nothing selected)
	previewSeq   int                        // debounce guard (cursor moves bump it)
	previewCache map[string]resultDetailDoc // by result id (small FIFO cap)
	previewOrder []string

	// grouped mode (2.4): the folded :suites tree + the grouping picker
	grouped      bool
	groupBy      string // active grouping; "" = pending the project default
	tree         *treeState
	picker       bool // [G] overlay open
	pickerTabs   []GroupingTab
	pickerCur    int
	fetchingMore bool // a continuation page is in flight (cursor-near-end)
}

// treeState is the grouped-results tree of the run detail's left pane
// (the folded :suites screen, its five bugs fixed — see applyTreeMsg):
// lazy one level at a time (the API's contract); group rows carry their
// subtree counters; result leaves feed the detail pane.
type treeState struct {
	groupBy   string
	roots     []*suiteNode
	flat      []*suiteNode
	cursor    int
	scroll    int
	loaded    bool // root level fetched
	err       string
	truncated bool
	results   int64 // the RUN's result count — root fetch only (never per level)
	// [r] keep-place refresh: subtrees saved by path + the cursor's node
	// path, spliced/restored when the fresh root lands
	refreshSaved map[string][]*suiteNode
	refreshKeep  string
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

// settingsState is the settings screen (2.5c): the WEB's grouping —
// sections on the left (Project · General / User · My preferences /
// Global · Runtime / Client · TUI facts), rows on the right. Writable:
// the theme [t] + the project's default grouping (PUT /report/settings);
// everything else is honest display.
type settingsState struct {
	section    int
	report     ReportSettings
	reportErr  string // GET /report/settings failed (older server)
	health     string
	healthErr  string
	saving     bool
	saveErr    string
	picker     bool // the default-grouping picker (modal, left list)
	pickerTabs []GroupingTab
	pickerCur  int
}

// dashState is the read-only dashboards screen (4.4): the board list,
// the selected board's widgets (KPI tiles + text-friendly charts);
// the builder stays web-only.
type dashState struct {
	boards []DashBoard
	cursor int
	loaded bool
	err    string
	// the open board's rendered widget data
	openID  string
	widgets []WidgetDataResult
	dataErr string
}

// storageState is the read-only storage card (add-storage-analytics-
// retention): the CURRENT PROJECT's usage figures from the admin usage
// API (an org-plane read; a key without usage:read renders the 403
// guidance line, never a crash). Per-project DB bytes are estimates and
// the card labels them so.
type storageState struct {
	doc *StorageUsage
	err error
}

// attViewerState is the inline attachment viewer (4.1): the downloaded
// bytes highlighted by kind, scrolled in place; [e] edits via $EDITOR
// (the tus round-trip saves as a NEW attachment — the original never
// mutates); every pane carries the attachment's direct web link.
type attViewerState struct {
	runID    string
	resultID string   // the API route's scope: the hash pairs with THIS result
	from     viewKind // the view that opened it (esc returns there)
	att      attMeta
	kind     hlKind
	lines    []string // highlighted, ready to window
	raw      []byte
	scroll   int
	err      error
	editPath string // the temp file under $EDITOR ("" = none)
}

// settingsSections is the section list (the web settings IA's topics).
var settingsSections = []string{
	"Project · General",
	"User · My preferences",
	"Global · Runtime",
	"Client · TUI facts",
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

// suiteNode is one node of the grouped tree (a group with lazily-fetched
// children, or a result leaf). Children carry their depth from the splice
// (parent depth + 1) — the old :suites screen stamped depth:0 on every
// level, so the whole tree rendered flush-left.
type suiteNode struct {
	tn       TreeNode
	children []*suiteNode
	loaded   bool // group's children fetched
	expanded bool
	depth    int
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

	// ctx is the TUI's own context (openspec fix-lint-context, R-LC-4):
	// the viewers it starts and waits for ($EDITOR, $PAGER) run on it, so
	// the run's end reaches them. New binds a bare one (never cancelled:
	// the tests' models); Run rebinds the run's own.
	ctx context.Context

	width, height int

	runs     []RunRow
	total    int64 // server-side total
	table    *ttable
	filter   int // index into quickFilters
	sort     columnSort
	loading  bool
	loadErr  string
	lastLoad time.Time

	view    viewKind
	detail  *runDetailState
	result  *resultDetailState
	cases   *casesState
	hist    *caseDetailState
	picker  *pickerState
	set     *settingsState
	storage *storageState
	att     *attViewerState
	dash    *dashState
	help    bool

	// grouping defaults (2.4): fetched lazily with the first run detail
	// open — the project's report settings (default grouping) + the
	// settings-derived tab list for [G]; groupingsFetched marks the
	// one-shot (older servers 404 one or both — the fallbacks stand).
	groupTabs        []GroupingTab
	groupDefault     string
	groupingsFetched bool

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

	// the runs-list settle flash (4.6): the run that JUST settled (a
	// live→finished SSE frame on the runs list) — armed at settleAt,
	// decayed by the settleFlashMsg tick (~2s). Reduced-motion-safe by
	// construction: two discrete states (tint on → tick → tint off),
	// never per-frame animation; plain themes render nothing at all.
	settleID string
	settleAt time.Time

	// gfx is the terminal's admitted graphics caps (4.2) — probed once
	// in Run before the program takes the tty; tests inject directly.
	gfx graphicsCaps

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
		ctx:     context.Background(),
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

// treeMsg is one fetched level of the grouped tree (the folded
// :suites data flow, now owned by the run detail's left pane).
type treeMsg = suitesMsg

// groupingsMsg carries the project's grouping vocabulary: the tab list
// (GET /results/groupings) + the default grouping (GET /report/settings).
// Either half may fail independently (older servers) — the fallbacks
// are the canonical vocabulary / "suite".
type groupingsMsg struct {
	tabs      []GroupingTab
	defaultBy string
	err       error // settings half failed
	tabsErr   error // groupings half failed
}

// previewTickMsg fires the debounced detail-follow fetch (2.3): the
// cursor parked on a row for the debounce window → the right pane
// loads that result. seq guards staleness (every move bumps it).
type previewTickMsg struct{ seq int }

// previewMsg is one followed result's synthesized document.
type previewMsg struct {
	runID string
	rowID string
	doc   resultDetailDoc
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

// settingsInfoMsg carries the settings screen's server-side facts
// (each half degrades independently).
type settingsInfoMsg struct {
	report    ReportSettings
	reportErr error
	health    string
	healthErr error
}

// settingsSavedMsg is the default-grouping write's result.
type settingsSavedMsg struct {
	cfg ReportSettings
	err error
}

// resultsMoreMsg is one continuation page of the run's results (the
// cursor-near-end fetch — the list pages past the first 500).
type resultsMoreMsg struct {
	runID string
	rows  []ResultRow
	total int64
	err   error
}

// attViewMsg is the viewer's downloaded bytes (4.1).
type attViewMsg struct {
	runID string
	attID string
	raw   []byte
	err   error
}

// attUploadedMsg is the EDIT round-trip's tus result (4.1).
type attUploadedMsg struct {
	err error
}

// dashListMsg is the dashboards board list (4.4).
type dashListMsg struct {
	boards []DashBoard
	err    error
}

// dashDataMsg is one board's batched widget data (4.4).
type dashDataMsg struct {
	boardID string
	widgets []WidgetDataResult
	err     error
}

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

// fetchTreeCmd fetches one level of the grouped tree ("" node = root).
func (m *Model) fetchTreeCmd(runID, groupBy, node string) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		doc, err := f.resultsTree(ctx, runID, groupBy, node)
		return treeMsg{runID: runID, node: node, doc: doc, err: err}
	}
}

// fetchGroupingsCmd resolves the project's grouping vocabulary in one
// round: the settings-derived tabs + the report-settings default. Each
// half degrades independently — a 404 on /results/groupings (servers
// predating add-grouping-settings) falls back to the canonical trio, a
// 404 on /report/settings to "suite".
func (m *Model) fetchGroupingsCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		msg := groupingsMsg{}
		if cfg, err := f.reportSettings(ctx); err == nil {
			msg.defaultBy = cfg.DefaultGroupBy
		} else {
			msg.err = err
		}
		if tabs, err := f.listGroupings(ctx); err == nil {
			msg.tabs = tabs
		} else {
			msg.tabsErr = err
		}
		return msg
	}
}

// canonicalGroupings is the closed fallback vocabulary when
// /results/groupings is absent (the tab set the endpoint itself derives
// from — the user's law: per default only Suites, but the picker on an
// older server still offers the canonical set the web's settings offer).
var canonicalGroupings = []GroupingTab{
	{Key: "suite", Label: "Suites"},
	{Key: "behaviors", Label: "Behaviors"},
	{Key: "package", Label: "Packages"},
}

// applyGroupingsMsg caches the project's grouping vocabulary and
// resolves a pending grouped entry (groupBy "" = the default was still
// unknown when [g] fired — the tree was shown loading; now it can load).
func (m *Model) applyGroupingsMsg(msg groupingsMsg) {
	m.groupingsFetched = true
	if msg.defaultBy != "" {
		m.groupDefault = msg.defaultBy
	}
	tabs := msg.tabs
	// The fallback fires ONLY on a fetch error (an older server without
	// the endpoint). An EMPTY list is a REAL answer — grouping_options=[],
	// the stored hide-all (the web offers only Flat there); resurrecting
	// the trio would contradict the settings (fix-round item 1).
	if msg.tabsErr != nil {
		tabs = canonicalGroupings
	}
	// the project default must be pickable even when the tab list omits
	// it (e.g. defaultGroupBy=file, or a label key a admin pinned)
	if m.groupDefault != "" {
		found := false
		for _, t := range tabs {
			if t.Key == m.groupDefault {
				found = true
				break
			}
		}
		if !found {
			tabs = append([]GroupingTab{{Key: m.groupDefault, Label: m.groupDefault}}, tabs...)
		}
	}
	m.groupTabs = tabs
	if d := m.detail; d != nil && d.grouped && d.tree != nil && !d.tree.loaded && d.tree.err == "" {
		if d.groupBy == "" {
			d.groupBy = firstNonEmpty(m.groupDefault, "suite")
			d.tree.groupBy = d.groupBy
		}
	}
}

// openDetailGrouped opens the run detail of the selected (or newest)
// testrun straight into grouped mode (:suites after the fold — the
// screen is gone, the tree lives in the run detail's left pane).
func (m *Model) openDetailGrouped(groupBy string) tea.Cmd {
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
	cmd := m.openDetail(run.ID)
	if d := m.detail; d != nil {
		d.grouped = true
		d.groupBy = groupBy // may stay "" → resolved from the project default
		d.tree = &treeState{groupBy: groupBy}
		if groupBy != "" {
			cmd = tea.Batch(cmd, m.fetchTreeCmd(run.ID, groupBy, ""))
		}
	}
	return cmd
}

// toggleGrouped is [g]: flat list ↔ grouped tree in the left pane. The
// first entry resolves the grouping from the PROJECT DEFAULT (the
// report settings — never a hardcoded 'suite'); when the prefetch has
// not landed yet the tree renders loading and groupingsMsg resolves it.
func (m *Model) toggleGrouped() tea.Cmd {
	d := m.detail
	if d == nil {
		return nil
	}
	d.grouped = !d.grouped
	if !d.grouped {
		return nil
	}
	if d.tree != nil && d.tree.loaded && d.tree.groupBy == d.groupBy {
		return nil // cached tree — just show it
	}
	groupBy := d.groupBy
	if groupBy == "" {
		groupBy = firstNonEmpty(m.groupDefault, "")
		if groupBy == "" {
			// hide-all (grouping_options=[] — a REAL answer, not an error):
			// no tab exists to group by — refuse honestly, stay flat (the
			// settings own the vocabulary; the fix-round law)
			if m.groupingsFetched && len(m.groupTabs) == 0 {
				d.grouped = false
				m.toast = "no grouping tabs configured (grouping_options is empty) — set them in Settings › Reports (Report defaults)"
				return nil
			}
			// default still unknown: park the tree loading; the pending
			// groupingsMsg (or a [G] pick) resolves and fetches
			d.tree = &treeState{groupBy: ""}
			if !m.groupingsFetched {
				return m.fetchGroupingsCmd()
			}
			return nil
		}
		d.groupBy = groupBy
	}
	d.tree = &treeState{groupBy: groupBy}
	return m.fetchTreeCmd(d.id, groupBy, "")
}

// setGrouping applies a [G] picker selection (or a pending default):
// resets the tree under the new grouping and fetches its root (the
// pick also ENTERS grouped mode — the picker is reachable before [g]).
func (m *Model) setGrouping(key string) tea.Cmd {
	d := m.detail
	if d == nil || key == "" {
		return nil
	}
	d.grouped = true
	d.groupBy = key
	d.tree = &treeState{groupBy: key}
	return m.fetchTreeCmd(d.id, key, "")
}

// applyTreeMsg splices one fetched level into the grouped tree — the
// folded :suites apply with its bugs fixed:
//   - depth: children splice at parent.depth+1 (was depth:0 → the whole
//     tree flush-left)
//   - counts: `results` lands from the ROOT fetch only (was overwritten
//     by every level fetch — the header count drifted to the expanded
//     node's subtree size)
func (m *Model) applyTreeMsg(msg treeMsg) {
	d := m.detail
	if d == nil || d.id != msg.runID || d.tree == nil {
		return
	}
	s := d.tree
	if msg.err != nil {
		s.err = msg.err.Error()
		return
	}
	s.err = ""
	if msg.node == "" {
		s.results = msg.doc.Results
		s.truncated = msg.doc.Truncated
	}
	if msg.node == "" {
		s.roots = splicedChildren(msg.doc.Children, 0)
		s.loaded = true
		// [r] keep-place: splice saved subtrees back onto the fresh root
		// (stale-but-placed beats blank-and-reset), then return the
		// cursor to its saved node path
		if len(s.refreshSaved) > 0 {
			restoreTree(s.roots, s.refreshSaved)
			keep := s.refreshKeep
			s.refreshSaved, s.refreshKeep = nil, ""
			if keep != "" {
				for i, n := range s.flat {
					if n.tn.Path == keep {
						s.cursor = i
						break
					}
				}
			}
		}
	} else if n := findSuiteNode(s.roots, msg.node); n != nil {
		n.children = splicedChildren(msg.doc.Children, n.depth+1)
		n.loaded = true
		n.expanded = true
	}
	s.reflatten()
}

// restoreTree re-attaches saved subtrees by node path (recursive: a
// saved subtree's own saved descendants re-attach inside it).
func restoreTree(nodes []*suiteNode, saved map[string][]*suiteNode) {
	for _, n := range nodes {
		if kids, ok := saved[n.tn.Path]; ok {
			n.children = kids
			n.loaded = true
			n.expanded = true
			restoreTree(kids, saved)
		}
	}
}

// splicedChildren wraps one fetched level's nodes, stamped with the
// depth they render at.
func splicedChildren(children []TreeNode, depth int) []*suiteNode {
	nodes := make([]*suiteNode, 0, len(children))
	for _, tn := range children {
		nodes = append(nodes, &suiteNode{tn: tn, depth: depth})
	}
	return nodes
}

// refreshTree is [r] in grouped mode: refetch the root level WITHOUT
// losing the reader's place — expanded, already-loaded subtrees are
// spliced back by path after the fresh root lands, and the cursor
// returns to the same node path when it still exists (the old screen
// reset both to the root).
func (m *Model) refreshTree() tea.Cmd {
	d := m.detail
	if d == nil || d.tree == nil {
		return nil
	}
	s := d.tree
	keepPath := ""
	if n := s.selectedSuite(); n != nil {
		keepPath = n.tn.Path
	}
	saved := map[string][]*suiteNode{}
	var walk func(nodes []*suiteNode)
	walk = func(nodes []*suiteNode) {
		for _, n := range nodes {
			if n.loaded && len(n.children) > 0 {
				saved[n.tn.Path] = n.children
				walk(n.children)
			}
		}
	}
	walk(s.roots)
	s.refreshSaved = saved
	s.refreshKeep = keepPath
	s.loaded = false
	m.loading = true
	return m.fetchTreeCmd(d.id, s.groupBy, "")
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
func (s *treeState) reflatten() {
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
func (s *treeState) selectedSuite() *suiteNode {
	if s.cursor < 0 || s.cursor >= len(s.flat) {
		return nil
	}
	return s.flat[s.cursor]
}

// ensureVisible scrolls the grouped tree so the cursor stays inside.
func (s *treeState) ensureVisible(h int) {
	if h <= 0 {
		return
	}
	switch {
	case s.cursor < s.scroll:
		s.scroll = s.cursor
	case s.cursor >= s.scroll+h:
		s.scroll = s.cursor - h + 1
	}
	if s.scroll < 0 {
		s.scroll = 0
	}
}

// fetchSettingsInfoCmd resolves the settings screen's server-side
// facts in one round: the project's report settings (default grouping)
// + the server's health. Either half may fail independently (older
// servers) — each renders in its row.
func (m *Model) fetchSettingsInfoCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		msg := settingsInfoMsg{}
		if cfg, err := f.reportSettings(ctx); err == nil {
			msg.report = cfg
		} else {
			msg.reportErr = err
		}
		if h, err := f.healthCheck(ctx); err == nil {
			msg.health = h
		} else {
			msg.healthErr = err
		}
		return msg
	}
}

// fetchStorageCmd resolves the storage card's one document (the
// current project's scope; admin usage API). The card re-fetches when
// reopened after :projects re-roots (storage is reset with the fetcher).
func (m *Model) fetchStorageCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		doc, err := f.storageUsage(ctx)
		return storageMsg{doc: doc, err: err}
	}
}

// storageMsg carries the storage card fetch result.
type storageMsg struct {
	doc *StorageUsage
	err error
}

// saveGroupingCmd writes the project's default grouping (the settings
// screen's one project-plane write; 2.5c).
func (m *Model) saveGroupingCmd(key string) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cfg, err := f.setReportSettings(ctx, key)
		return settingsSavedMsg{cfg: cfg, err: err}
	}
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
	case viewSettings:
		m.view = viewSettings
		if m.set == nil {
			m.set = &settingsState{}
			return m.fetchSettingsInfoCmd()
		}
		return nil
	case viewStorage:
		m.view = viewStorage
		if m.storage == nil {
			m.storage = &storageState{}
			return m.fetchStorageCmd()
		}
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
	case viewAttachment:
		if m.att != nil && m.att.from != viewWizardURL {
			m.view = m.att.from
		} else {
			m.view = viewRuns
		}
		m.att = nil
		return nil
	case viewDashboards:
		m.dash = nil
		return m.gotoView(viewRuns)
	case viewCases, viewSettings, viewStorage:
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
	m.groupTabs = nil
	m.set = nil
	m.storage = nil
	m.groupDefault = ""
	m.groupingsFetched = false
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

// openAttViewer opens the inline attachment viewer (4.1): text kinds
// highlight in place; images carry the web link (4.2 renders inline on
// capable terminals); the old download+exec ladder stays one key away.
// resultID scopes the API's attachment stream (the server pairs the
// hash with the result — add-offline-report task 2).
func (m *Model) openAttViewer(runID, resultID string, att attMeta) tea.Cmd {
	m.att = &attViewerState{runID: runID, resultID: resultID, att: att, from: m.view}
	m.view = viewAttachment
	m.loading = true
	f := m.fetch
	id := att.ID
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if att.Missed || id == "" {
			return attViewMsg{runID: runID, attID: id, err: fmt.Errorf("the attachment blob is pruned or missing from storage")}
		}
		raw, err := f.downloadAttachment(ctx, runID, resultID, id)
		return attViewMsg{runID: runID, attID: id, raw: raw, err: err}
	}
}

// applyAttView lands the downloaded bytes: detect the kind, split,
// highlight once (render only windows).
func (m *Model) applyAttView(msg attViewMsg) {
	v := m.att
	if v == nil || v.runID != msg.runID || v.att.ID != msg.attID {
		return
	}
	m.loading = false
	if msg.err != nil {
		v.err = msg.err
		return
	}
	v.err = nil
	v.raw = msg.raw
	v.kind = detectKind(v.att.ContentType, v.att.DisplayName(), headBytes(msg.raw, 512))
	lines := strings.Split(strings.ReplaceAll(string(msg.raw), "\r\n", "\n"), "\n")
	if len(lines) > 5000 {
		lines = append(lines[:5000], fmt.Sprintf("… (%d more lines — open [O] for the full file)", len(lines)-5000))
	}
	v.lines = make([]string, len(lines))
	for i, l := range lines {
		v.lines[i] = m.highlight(v.kind, l)
	}
	v.scroll = 0
}

// headBytes returns at most n leading bytes.
func headBytes(b []byte, n int) []byte {
	if len(b) <= n {
		return b
	}
	return b[:n]
}

// startAttEdit writes the current bytes to a temp file and suspends for
// $EDITOR (4.1). The exit lands as execDoneMsg.editedPath → the tus
// round-trip (a NEW attachment — the original never mutates).
func (m *Model) startAttEdit() tea.Cmd {
	v := m.att
	if v == nil || v.err != nil {
		return nil
	}
	if len(v.raw) == 0 && v.att.ContentLength > 0 {
		m.toast = "binary attachment — edit is text-only"
		return nil
	}
	ext := v.att.Ext
	if ext == "" {
		ext = filepath.Ext(v.att.DisplayName())
	}
	if ext == "" {
		ext = ".txt"
	}
	tmp, err := os.CreateTemp("", "testorama-edit-*"+ext)
	if err != nil {
		m.toast = "edit: " + err.Error()
		return nil
	}
	if err := writeSpool(tmp, v.raw); err != nil {
		_ = os.Remove(tmp.Name()) // an abort path: the spool's own error is shown; the removal only reclaims the scratch (fix-lint-gosec, R-LG-2)
		m.toast = "edit: " + err.Error()
		return nil
	}
	v.editPath = tmp.Name()
	return editAttExecCmd(m.ctx, tmp.Name())
}

// finishAttEdit reads the edited file; unchanged → a no-op toast;
// changed → the tus upload (attUploadedMsg reports the landing).
func (m *Model) finishAttEdit(path string) tea.Cmd {
	v := m.att
	if v == nil || v.editPath == "" || v.editPath != path {
		return nil
	}
	v.editPath = ""
	raw, err := os.ReadFile(path) //nolint:gosec // G304: path is the TUI's own spool (v.editPath, the edit file the TUI created under os.TempDir and handed to $EDITOR), read only when it equals the path the editor's exit reported; never a network input (fix-lint-gosec, R-LG-4)
	if err != nil {
		m.toast = "edit read: " + err.Error()
		return nil
	}
	if bytes.Equal(raw, v.raw) {
		m.toast = "unchanged — nothing to save"
		return nil
	}
	f := m.fetch
	runID, name, mime := v.runID, v.att.DisplayName(), v.att.ContentType
	m.loading = true
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		return attUploadedMsg{err: f.tusUpload(ctx, runID, name, mime, raw)}
	}
}

// fetchDashListCmd lists the project's dashboards (4.4).
func (m *Model) fetchDashListCmd() tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		var doc dashListDoc
		if err := f.cl.Call(ctx, "GET", f.path("/dashboards", nil), "", nil, &doc, nil); err != nil {
			return dashListMsg{err: err}
		}
		return dashListMsg{boards: doc.Data}
	}
}

// fetchDashDataCmd batches one board's widget queries (POST
// /dashboards/data — every widget through one surface).
func (m *Model) fetchDashDataCmd(b DashBoard) tea.Cmd {
	f := m.fetch
	queries := make([]WidgetDataQuery, 0, len(b.Doc.Widgets))
	for _, w := range b.Doc.Widgets {
		queries = append(queries, WidgetDataQuery{Ref: w.ID, Type: w.Type, Query: w.Query})
	}
	boardID := b.ID
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		// the envelope mirrors the web's fetchWidgetData (dashboardCharts.ts):
		// {"data":{"results":[…]}} — NOT a bare array under .data
		var doc struct {
			Data struct {
				Results []WidgetDataResult `json:"results"`
			} `json:"data"`
		}
		body, _ := json.Marshal(widgetDataBody{Queries: queries})
		if err := f.cl.Call(ctx, "POST", f.path("/dashboards/data", nil),
			"application/json", bytes.NewReader(body), &doc, nil); err != nil {
			return dashDataMsg{boardID: boardID, err: err}
		}
		return dashDataMsg{boardID: boardID, widgets: doc.Data.Results}
	}
}

// openDashboards enters the read-only dashboards screen (:dashboards).
func (m *Model) openDashboards() tea.Cmd {
	m.view = viewDashboards
	if m.dash != nil && m.dash.loaded {
		return nil
	}
	m.dash = &dashState{}
	return m.fetchDashListCmd()
}

// maybeFetchMoreResults pages the run's results when the cursor
// approaches the loaded page's end (2.6: paging past 500) — the next
// offset page appends deduped; a page already in flight is skipped.
func (m *Model) maybeFetchMoreResults() tea.Cmd {
	d := m.detail
	if d == nil || d.grouped || d.fetchingMore || d.table == nil || d.err != "" {
		return nil
	}
	if int64(len(d.results)) >= d.total {
		return nil // everything loaded
	}
	if d.table.cursor < d.table.len()-10 {
		return nil // not near the end yet
	}
	d.fetchingMore = true
	f := m.fetch
	id, offset := d.id, len(d.results)
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		rows, total, err := f.listResultsOffset(ctx, id, "", 500, offset)
		return resultsMoreMsg{runID: id, rows: rows, total: total, err: err}
	}
}

// applyResultsMore appends one continuation page (deduped by id).
func (m *Model) applyResultsMore(msg resultsMoreMsg) {
	d := m.detail
	if d == nil || d.id != msg.runID {
		return
	}
	d.fetchingMore = false
	if msg.err != nil {
		return // the loaded page stands; the next move retries
	}
	seen := make(map[string]bool, len(d.results))
	for _, r := range d.results {
		seen[r.ID] = true
	}
	for _, r := range msg.rows {
		if !seen[r.ID] {
			d.results = append(d.results, r)
			seen[r.ID] = true
		}
	}
	if msg.total > 0 {
		d.total = msg.total
	}
	m.rebuildDetailTable()
}

// openDetail starts the drill-down fetch for id — and the split view:
// the detail pane starts empty (the web's select-a-test empty state;
// the cursor's first park fills it), and the project's grouping
// vocabulary prefetches so [g]/[G] resolve against the project default,
// never a hardcoded 'suite'.
func (m *Model) openDetail(id string) tea.Cmd {
	m.view = viewRunDetail
	m.detail = &runDetailState{
		id: id, filter: 0, sort: columnSort{},
		previewCache: map[string]resultDetailDoc{},
	}
	m.loading = true
	cmds := []tea.Cmd{m.fetchDetailCmd(id)}
	if !m.groupingsFetched {
		cmds = append(cmds, m.fetchGroupingsCmd())
	}
	return tea.Batch(cmds...)
}

// closeDetail pops back to the list.
func (m *Model) closeDetail() {
	m.view = viewRuns
	m.detail = nil
	m.result = nil
	m.rebuildTable()
}

// splitActive reports whether the run detail renders BOTH panes (the
// <100-cols fallback is one pane at a time — the classic full-screen
// flow, no side pane).
func (m *Model) splitActive() bool {
	return m.view == viewRunDetail && m.detail != nil && m.width >= splitMinCols && !m.detail.listOff
}

// schedulePreview arms the debounced detail-follow: every cursor move
// bumps the sequence (dropping earlier ticks); the tick fetches only if
// the cursor is still parked. The immediate cache hit still waits for
// the tick — one rhythm, no flicker on fast scrolls.
func (m *Model) schedulePreview() tea.Cmd {
	d := m.detail
	if d == nil {
		return nil
	}
	d.previewSeq++
	seq := d.previewSeq
	return tea.Tick(previewDebounce, func(time.Time) tea.Msg {
		return previewTickMsg{seq: seq}
	})
}

// previewDebounce is the follow delay: fast j-j-j scrolling must not
// fire a fetch per row.
const previewDebounce = 250 * time.Millisecond

// settleFlashTTL is how long the runs-list settle flash lights the
// settled run's row before the decay tick clears it (4.6).
const settleFlashTTL = 2 * time.Second

// settleFlashMsg decays one settle flash; id guards a NEWER settle's
// flash — every arm ticks its own, so only the matching tick clears
// (a stale tick predating a newer arm is a no-op).
type settleFlashMsg struct{ id string }

// settleFlashTick arms the settle flash's decay: one tick, settleFlashTTL
// after the settle.
func settleFlashTick(id string) tea.Cmd {
	return tea.Tick(settleFlashTTL, func(time.Time) tea.Msg {
		return settleFlashMsg{id: id}
	})
}

// applyPreviewTick resolves one debounce tick: cache hit loads the side
// pane instantly, miss issues the fetch (previewMsg lands it).
func (m *Model) applyPreviewTick(msg previewTickMsg) tea.Cmd {
	d := m.detail
	if d == nil || msg.seq != d.previewSeq || !m.splitFollowOn() {
		return nil
	}
	row := m.followRow()
	if row == nil {
		return nil
	}
	if doc, ok := d.previewCache[row.ID]; ok {
		m.setSideDoc(row, doc)
		return nil
	}
	m.loading = true
	return m.fetchPreviewCmd(d.id, *row)
}

// splitFollowOn reports whether the right pane is visible and should
// track the cursor (list hidden → nothing to follow).
func (m *Model) splitFollowOn() bool {
	return m.splitActive() && !m.detail.listOff
}

// followRow is the row the detail pane should show: the flat list's
// selection, or the grouped tree's leaf under the cursor.
func (m *Model) followRow() *ResultRow {
	d := m.detail
	if d == nil {
		return nil
	}
	if d.grouped {
		if d.tree == nil {
			return nil
		}
		n := d.tree.selectedSuite()
		if n == nil || n.tn.Type != "result" || n.tn.Result == nil {
			return nil
		}
		return n.tn.Result
	}
	return m.selectedResult()
}

// setSideDoc loads one synthesized document into the right pane.
func (m *Model) setSideDoc(row *ResultRow, doc resultDetailDoc) {
	d := m.detail
	if d == nil || row == nil {
		return
	}
	name := ""
	if d.run.ID != "" {
		name = d.run.Name()
	}
	d.side = &resultDetailState{runID: d.id, runName: name, row: *row,
		doc: doc, tree: newStepTree(&doc), loaded: true}
}

// applyPreviewMsg lands one followed document: always cached (the next
// park on this row is instant), shown only when the cursor still sits
// there.
func (m *Model) applyPreviewMsg(msg previewMsg) {
	d := m.detail
	if d == nil || d.id != msg.runID {
		return
	}
	if msg.err == nil {
		cachePreview(d, msg.rowID, msg.doc)
	}
	row := m.followRow()
	if row == nil || row.ID != msg.rowID || msg.err != nil {
		return
	}
	m.setSideDoc(row, msg.doc)
	m.loading = false
}

// cachePreview stores one document in the small FIFO cache (evicts the
// oldest beyond 32 — a long scroll must not grow unbounded).
func cachePreview(d *runDetailState, id string, doc resultDetailDoc) {
	if d.previewCache == nil {
		d.previewCache = map[string]resultDetailDoc{}
	}
	if _, ok := d.previewCache[id]; !ok {
		d.previewOrder = append(d.previewOrder, id)
		if len(d.previewOrder) > 32 {
			delete(d.previewCache, d.previewOrder[0])
			d.previewOrder = d.previewOrder[1:]
		}
	}
	d.previewCache[id] = doc
}

// fetchPreviewCmd fetches one followed result's document.
func (m *Model) fetchPreviewCmd(runID string, row ResultRow) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		doc, err := f.resultDetail(ctx, runID, row.ID)
		return previewMsg{runID: runID, rowID: row.ID, doc: doc, err: err}
	}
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
	case "run":
		// the short-id column sorts by the FULL id: ULID bodies lead with
		// the mint timestamp, so id order ≈ creation order (the identity
		// law's display twin never inverts the server's ordering keys).
		less = func(i, j int) bool { return rows[i].ID < rows[j].ID }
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
	case "dur":
		less = func(i, j int) bool {
			return runDuration(rows[i], timeNow()) < runDuration(rows[j], timeNow())
		}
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

// --- the globals fold (add-run-artifacts) ---------------------------------
//
// The run detail's [a] plane: the run's global errors / attachments
// (stdout/stderr captures included) — the TUI fold over the same globals
// section the detail envelope and the web's Global errors / Global
// attachments tabs render. enter/[o] on a row downloads the full body
// and opens it with the attachment opener ladder (EDITOR/PAGER for text,
// xdg-open otherwise).

// globalsRows flattens the fold's rows (errors first — the diagnostics
// the fold exists for), newest first as the listing returns them.
func (d *runDetailState) globalsRows() []RunArtifactView {
	if d == nil || d.run.Globals == nil {
		return nil
	}
	g := d.run.Globals
	var errs, rest []RunArtifactView
	for _, a := range g.Artifacts {
		if a.Kind == "error" {
			errs = append(errs, a)
		} else {
			rest = append(rest, a)
		}
	}
	return append(errs, rest...)
}

// selectedGlobal is the fold's cursor row (nil when out of range).
func (d *runDetailState) selectedGlobal() *RunArtifactView {
	rows := d.globalsRows()
	if d.globalsCur < 0 || d.globalsCur >= len(rows) {
		return nil
	}
	return &rows[d.globalsCur]
}

// openRunArtifactCmd downloads one run-level global's full body to a
// temp file and hands it to the opener ladder (exec.go) — the same flow
// as the result attachments, scoped to the RUN instead of a result.
func (m *Model) openRunArtifactCmd(runID string, a RunArtifactView) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if a.Pending {
			return downloadDoneMsg{att: attMeta{ID: a.ID, Name: a.Name, ContentType: a.Mime},
				err: fmt.Errorf("the run attachment's bytes never landed")}
		}
		data, err := f.downloadRunArtifact(ctx, runID, a.ID)
		if err != nil {
			return downloadDoneMsg{att: attMeta{ID: a.ID, Name: a.Name, ContentType: a.Mime}, err: err}
		}
		ext := filepath.Ext(a.Name)
		if ext == "" {
			ext = ".bin"
		}
		tmp, err := os.CreateTemp("", "testorama-global-*"+ext)
		if err != nil {
			return downloadDoneMsg{att: attMeta{ID: a.ID, Name: a.Name, ContentType: a.Mime}, err: err}
		}
		if err := writeSpool(tmp, data); err != nil {
			_ = os.Remove(tmp.Name()) // an abort path: the spool's own error is returned; the removal only reclaims the scratch (fix-lint-gosec, R-LG-2)
			return downloadDoneMsg{att: attMeta{ID: a.ID, Name: a.Name, ContentType: a.Mime}, err: err}
		}
		return downloadDoneMsg{att: attMeta{ID: a.ID, Name: a.Name, ContentType: a.Mime,
			OriginalName: a.Name, ContentLength: a.Size}, path: tmp.Name()}
	}
}
