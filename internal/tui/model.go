// model.go — the Bubble Tea root model (openspec add-tui-dashboard): an
// ELM-architecture dashboard over one project's public v1 API. Three
// panes of state — the testrun list (verdict-colored, known/new fail
// split, live rows ticking), the run detail (counts, verdict chips,
// duration, executor provenance, failures drill-down), and the live feed
// (SSE arrivals) — plus a help overlay and a light/dark/auto theme.
//
// All I/O rides commands: fetches go through the shared apiclient, live
// frames arrive over the SSE reader's channel via the listenSSE bridge,
// and a slow ticker re-trues the list (belt-and-braces beside SSE).
package tui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/burgdev/testorama/internal/apiclient"
)

// Config is everything Run needs (mirrors the CLI connection surface:
// --api-url/--project/--api-key with TESTORAMA_* env fallbacks resolved
// by the caller).
type Config struct {
	Base    string        // server origin, e.g. http://127.0.0.1:8080
	Project string        // project id
	APIKey  string        // bearer token ("" for auth mode none)
	Timeout time.Duration // per-request HTTP timeout
	Theme   string        // auto | light | dark
	Limit   int           // list page size (default 50)
}

// viewKind is the navigation stack's current pane.
type viewKind int

const (
	viewList viewKind = iota
	viewDetail
	viewMessage
)

// quickFilter is one list quick-filter (keys 1-4); filters are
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

// feedLine is one live-feed entry (latest first).
type feedLine struct {
	at    time.Time
	icon  string // ✗ ▶ ■ ✓ ▸
	color string // status word or event kind for coloring
	text  string
}

const feedCap = 60 // feed ring size (the pane shows what fits)

// detailState is the drill-down pane: header facts + failures table.
type detailState struct {
	id       string
	run      RunDetail
	failures []ResultRow
	total    int64 // server-side total of failing results
	table    table.Model
}

// messageState is the deepest pane: one failure's full message in a
// scrollable viewport.
type messageState struct {
	result ResultRow
	vp     viewport.Model
}

// Model is the root Bubble Tea model.
type Model struct {
	cfg   Config
	fetch *fetcher
	theme *Theme

	width, height int

	runs     []RunRow
	total    int64 // server-side total
	table    table.Model
	filter   int // index into quickFilters
	loading  bool
	loadErr  string
	lastLoad time.Time

	view   viewKind
	detail *detailState
	msg    *messageState
	help   bool

	sse        <-chan sseMsg
	sseRefetch <-chan struct{}
	sseStat    string // connecting | live | reconnecting | error: …
	feed       []feedLine

	// refetchArmed guards the single refetch listener: each armed
	// listener is a goroutine parked on sseRefetch until the next
	// resume:reset, so more than one must never be in flight.
	refetchArmed bool

	// asyncRefetch flags a list refetch requested outside a command
	// (SSE stream regained after an outage).
	asyncRefetch bool

	quitting bool
}

// New builds the model (and its theme/renderer) from cfg. Callers wiring
// tests inject width/height via tea.WindowSizeMsg.
func New(cfg Config) *Model {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	return &Model{
		cfg:     cfg,
		fetch:   newFetcher(apiclient.New(cfg.Base, cfg.APIKey, cfg.Timeout), cfg.Project, cfg.Limit),
		theme:   NewTheme(cfg.Theme, lipgloss.NewRenderer(stdout())),
		filter:  0,
		sseStat: "connecting",
		width:   80,
		height:  24,
	}
}

// Init starts the first fetch, the SSE + refetch bridges and the
// re-true ticker.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.fetchRunsCmd(), m.listenSSE(), m.listenRefetch(),
		tickEvery(30*time.Second))
}

// --- messages ------------------------------------------------------------

type runsMsg struct {
	rows    []RunRow
	total   int64
	err     error
	fetched time.Time
}

type detailMsg struct {
	id       string
	run      RunDetail
	failures []ResultRow
	total    int64
	err      error
}

type tickMsg time.Time

type sseClosedMsg struct{}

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
// listener is armed at any time — armed in Init, re-armed when its
// refetchMsg lands — because each armed listener is a goroutine parked
// on the signal channel until the next reset (which may never come);
// arming one per message would strand a goroutine per frame. The guard
// makes double-arming a structural no-op.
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

// fetchDetailCmd fetches one run's detail + failures.
func (m *Model) fetchDetailCmd(id string) tea.Cmd {
	f := m.fetch
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		run, err := f.runDetail(ctx, id)
		if err != nil {
			return detailMsg{id: id, err: err}
		}
		failures, total, ferr := f.runFailures(ctx, id)
		if ferr != nil {
			failures, total = nil, 0
		}
		return detailMsg{id: id, run: run, failures: failures, total: total}
	}
}

// --- navigation -----------------------------------------------------------

// selectedRun is the row under the cursor (nil when the filtered list is
// empty).
func (m *Model) selectedRun() *RunRow {
	rows := m.filteredRuns()
	i := m.table.Cursor()
	if i < 0 || i >= len(rows) {
		return nil
	}
	return &rows[i]
}

// filteredRuns applies the active quick-filter to the loaded page.
func (m *Model) filteredRuns() []RunRow {
	f := quickFilters[m.filter]
	out := make([]RunRow, 0, len(m.runs))
	for _, r := range m.runs {
		if f.match(r) {
			out = append(out, r)
		}
	}
	return out
}

// openDetail starts the drill-down fetch for id.
func (m *Model) openDetail(id string) tea.Cmd {
	m.view = viewDetail
	m.detail = &detailState{id: id}
	m.loading = true
	return m.fetchDetailCmd(id)
}

// closeDetail pops back to the list.
func (m *Model) closeDetail() {
	m.view = viewList
	m.detail = nil
	m.msg = nil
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
	m.rebuildTable()
	if m.detail != nil {
		m.rebuildDetailTable()
	}
}

// --- SSE application ------------------------------------------------------

// applySSE folds one live frame into the model. Lifecycle transitions
// request a refetch (counters/verdict refresh from the source); progress
// frames patch the matching live row in place; ingest/transition frames
// prepend a feed line.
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
	case "result.ingested":
		m.pushFeed(feedLine{at: time.Now(), icon: resultIcon(ev.payload.Status),
			color: ev.payload.Status,
			text:  fmt.Sprintf("%s %s", ev.payload.Name, refOf(m.runByID(ev.payload.TestRun)))})
	case "testrun.started":
		m.pushFeed(feedLine{at: time.Now(), icon: "▶", color: "started",
			text: fmt.Sprintf("testrun started %s", runLabel(ev.payload.Title, ev.payload.ExternalRef, ev.payload.TestRun))})
	case "testrun.finished":
		p := ev.payload
		// Finished frames carry reason/verdict/counters only — no
		// title/externalRef ever crosses the wire on this event — so
		// resolve the label from the loaded row (honest raw-id fallback
		// when the run is not on the page).
		row := m.runByID(p.TestRun)
		m.pushFeed(feedLine{at: time.Now(), icon: "■", color: p.Verdict,
			text: fmt.Sprintf("testrun finished %s · %s (%d new fails)", runLabel(row.Title, row.ExternalRef, p.TestRun), p.Verdict, newFailsOf(p))})
		// Fold the finish facts into the row immediately (the refetch
		// below re-trues from the API a moment later).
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
		// view-only summaries ride lifecycle transitions — already fed.
	default:
		// attachment.stored, testcase.*, ingest.quarantine, …: ignored v1
	}
}

// applySSEStatus records the connection state; a REGAINED stream (live
// after reconnecting — frames may have been missed while down; SSE
// resume covers most, the fetch covers the rest) returns the refetch
// command for Update to run.
func (m *Model) applySSEStatus(s string) tea.Cmd {
	regained := s == "live" && m.sseStat != "live" && m.sseStat != "connecting"
	m.sseStat = s
	if regained {
		return m.fetchRunsCmd()
	}
	return nil
}

func (m *Model) pushFeed(l feedLine) {
	m.feed = append([]feedLine{l}, m.feed...)
	if len(m.feed) > feedCap {
		m.feed = m.feed[:feedCap]
	}
}

func (m *Model) runByID(id string) RunRow {
	for _, r := range m.runs {
		if r.ID == id {
			return r
		}
	}
	return RunRow{ID: id}
}

func resultIcon(status string) string {
	switch status {
	case "passed":
		return "✓"
	case "failed":
		return "✗"
	case "broken":
		return "✱"
	case "skipped":
		return "↷"
	default:
		return "?"
	}
}

func newFailsOf(p ssePayload) int64 {
	if p.Counters != nil {
		return p.Counters.NewFails
	}
	return 0
}

func runLabel(title, ref, id string) string {
	if title != "" {
		return title
	}
	if ref != "" {
		return ref
	}
	return id
}

func refOf(r RunRow) string {
	if r.ExternalRef != "" {
		return "(" + r.ExternalRef + ")"
	}
	return ""
}
