// render.go — the View (add-tui-v2): a boxed frame (rounded border with
// the pane's title embedded top, key hints embedded bottom) around every
// main pane, the header bar with the project as an inverse chip (readable
// on any terminal — it paints its own background), the runs table with
// per-row colored status symbols (✓ ✗ ✱ ↷ — the overview lives IN the
// table), the command mode's full preview (every matching command with a
// dimmed description), the `/` search bar, the suites tree, the help
// overlay — and the click-geometry the mouse router reads (recorded while
// rendering, so clicks always match what is on screen).
package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
)

// timeNow is the clock seam (tests pin it for deterministic ages).
var timeNow = time.Now

// boxInteriorW is the content width inside the frame (titles/hints/cells
// truncate to it — the frame itself never exceeds the terminal).
func (m *Model) boxInteriorW() int {
	return maxInt(m.width-4, 10)
}

// View renders one frame: header bar, the boxed main pane, the selected
// run's legend line, then the mode bar (hints · `:` prompt · `/` prompt).
func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	m.geom = frameGeom{tableTop: -1, paneTop: -1}
	var b strings.Builder
	b.WriteString(m.headerBar())
	b.WriteByte('\n')
	b.WriteString(m.mainPane())
	b.WriteByte('\n')
	if m.mode == modeNormal && m.view == viewRuns && !m.help {
		if legend := m.runsLegend(); legend != "" {
			b.WriteString(legend)
			b.WriteByte('\n')
		}
	}
	b.WriteString(m.modeBar())
	if m.help {
		b.WriteString("\n" + m.helpOverlay())
	}
	return b.String()
}

// boxed wraps interior lines in a rounded border: the title sits in the
// top border (accent bold), the key hints in the bottom border (dim).
// Interior lines are padded to the inner width (styled lines pad by
// rendered width, never wrapping). The box sizes to its content.
func (m *Model) boxed(title, hints string, lines []string) string {
	return m.boxedFill(title, hints, lines, len(lines))
}

// boxedFill is boxed with a minimum interior height: short content pads
// with blank lines so the frame always fills its allotted screen area —
// the layout looks intentional at any terminal size (a cramped little
// box floating at the top reads as broken).
func (m *Model) boxedFill(title, hints string, lines []string, wantInterior int) string {
	return m.boxedWFill(m.boxInteriorW(), title, hints, lines, wantInterior)
}

// boxedWFill is boxedFill at an explicit interior width.
func (m *Model) boxedWFill(inner int, title, hints string, lines []string, wantInterior int) string {
	inner = maxInt(inner, 10)
	if wantInterior > len(lines) {
		padded := make([]string, len(lines), wantInterior)
		copy(padded, lines)
		for len(padded) < wantInterior {
			padded = append(padded, "")
		}
		lines = padded
	}
	bd := lipgloss.Color(m.theme.pal.Dim)
	ac := lipgloss.Color(m.theme.pal.Accent)
	dimStyle := m.theme.rend.NewStyle().Foreground(bd)
	titleStyle := m.theme.rend.NewStyle().Bold(true).Foreground(ac)

	fit := func(s string, w int) string {
		if lipgloss.Width(s) > w {
			return truncateStyled(nil, s, w)
		}
		return s
	}
	// top: ╭─ title ─────╮
	top := "╭─ " + titleStyle.Render(fit(title, inner-6)) + " "
	fill := inner + 2 - lipgloss.Width(top)
	if fill < 0 {
		fill = 0
	}
	top += dimStyle.Render(strings.Repeat("─", fill)) + "╮"
	// rows: │ content │
	rows := make([]string, 0, len(lines)+2)
	rows = append(rows, top)
	for _, l := range lines {
		gap := inner - lipgloss.Width(l)
		if gap < 0 {
			l = truncateStyled(nil, l, inner)
			gap = 0
		}
		rows = append(rows, dimStyle.Render("│ ")+l+strings.Repeat(" ", gap)+dimStyle.Render(" │"))
	}
	// bottom: ╰─ hints ───╯
	bot := "╰─ " + dimStyle.Render(fit(hints, inner-6)) + " "
	fill = inner + 2 - lipgloss.Width(bot)
	if fill < 0 {
		fill = 0
	}
	bot = dimStyle.Render("╰─ ") + dimStyle.Render(fit(hints, inner-6)) + " " +
		dimStyle.Render(strings.Repeat("─", fill)) + dimStyle.Render("╯")
	rows = append(rows, bot)
	return strings.Join(rows, "\n")
}

// headerBar: brand + project CHIP (inverse accent — readable on any
// terminal) + server + connection + theme. The chip segment is clickable
// (opens the picker).
func (m *Model) headerBar() string {
	left := m.theme.title.Render("Testorama")
	if m.view != viewWizardURL {
		if m.width >= 44 {
			left += " " + m.projectChip()
		}
		if m.width >= 70 {
			left += m.theme.dim.Render(" @ " + truncateRunes(m.cfg.Base, 30))
		}
	}
	right := ""
	if m.view != viewWizardURL {
		right = m.connDot() + m.theme.dim.Render(" "+truncateRunes(m.sseStat, maxInt(m.width/3, 6)))
	}
	if m.width >= 60 {
		right += m.theme.dim.Render(" · theme " + m.theme.Mode())
	}
	if m.width >= 84 && m.mode == modeNormal {
		right += m.theme.dim.Render(" · " + m.view.title())
	}
	return m.padLine(left, right)
}

// projectChip renders the project id as an inverse accent chip — the
// chip paints its own background, so it stays readable whatever the
// terminal's background is.
func (m *Model) projectChip() string {
	return m.theme.rend.NewStyle().Bold(true).Padding(0, 1).
		Background(lipgloss.Color(m.theme.pal.Accent)).
		Foreground(lipgloss.Color(m.theme.pal.BG)).
		Render(truncateRunes(m.cfg.Project, maxInt(m.width/4, 6)))
}

func (m *Model) connDot() string {
	dot := "●"
	switch {
	case strings.HasPrefix(m.sseStat, "live"):
		return m.theme.passed.Render(dot)
	case strings.HasPrefix(m.sseStat, "error"):
		return m.theme.failed.Render(dot)
	default:
		return m.theme.broken.Render(dot)
	}
}

// symbolsCell renders the per-status colored counts as one cell:
// ✓9 ✗2 ✱1 ↷1 (dim zeros) — the row's verdict overview at a glance,
// the same glyph set the legend and the result detail use.
func (m *Model) symbolsCell(c Counts) string {
	part := func(style lipgloss.Style, sym string, n int64) string {
		if n <= 0 {
			return m.theme.dim.Render(sym + "·")
		}
		return style.Render(fmt.Sprintf("%s%d", sym, n))
	}
	return part(m.theme.passed, "✓", c.Passed) + " " +
		part(m.theme.failed, "✗", c.Failed) + " " +
		part(m.theme.broken, "✱", c.Broken) + " " +
		part(m.theme.skipped, "↷", c.Skipped)
}

// cellStyled pads a styled cell to width by rendered width.
func cellStyled(s string, w int) string {
	gap := w - lipgloss.Width(s)
	if gap <= 0 {
		return s
	}
	return s + strings.Repeat(" ", gap)
}

// mainPane renders the active view's body (the boxed frame).
func (m *Model) mainPane() string {
	switch m.view {
	case viewWizardURL:
		return m.wizardPane()
	case viewPicker:
		return m.pickerPane()
	case viewRunDetail:
		if m.detail == nil {
			return m.boxed("testrun", "", []string{m.theme.dim.Render("no testrun selected")})
		}
		return m.detailPane()
	case viewResultDetail:
		if m.result == nil {
			return m.boxed("result", "", []string{m.theme.dim.Render("no result selected")})
		}
		return m.resultDetailPane()
	case viewCases:
		return m.casesPane()
	case viewCaseDetail:
		return m.historyPane()
	case viewSettings:
		return m.settingsPane()
	case viewDashboards:
		return m.dashboardsPane()
	default:
		return m.runsPane()
	}
}

// runsPane: the testrun overview in its box. Empty/error states stay
// honest.
func (m *Model) runsPane() string {
	if m.loadErr != "" && len(m.runs) == 0 {
		return m.boxed("testruns", "",
			[]string{m.theme.errStyle.Render(truncateRunes(m.loadErr, m.boxInteriorW()))})
	}
	if len(m.runs) == 0 && !m.loading {
		return m.boxed("testruns", "",
			[]string{m.theme.dim.Render("no testruns yet — upload results or check the project id")})
	}
	if len(m.runs) == 0 {
		return m.boxed("testruns", "", []string{m.theme.dim.Render("loading…")})
	}
	return m.boxed(m.runsTitle(), "↑↓ move · ↵ open · click header sorts", m.tableLines(m.table, 2))
}

// runsTitle is the runs box title with the honest total.
func (m *Model) runsTitle() string {
	t := fmt.Sprintf("testruns · %d of %d", len(m.filteredRuns()), m.total)
	if m.search.active != "" {
		t += fmt.Sprintf(" · /%s", m.search.active)
	}
	return t
}

// tableLines renders one ttable as interior lines and records the click
// geometry: topY is the screen line of the table HEADER (the box's top
// border + the interior offset); column x-ranges shift by the box inset.
func (m *Model) tableLines(t *ttable, topY int) []string {
	var gcols []geomCol
	x := 4 // "│ " inset + the ❯ gutter column
	for _, c := range t.cols {
		if c.key != "" {
			gcols = append(gcols, geomCol{x0: x, w: c.width, label: c.key})
		}
		x += c.width
	}
	m.geom.tableTop = topY
	m.geom.cols = gcols
	m.geom.tableKind = m.view.title()
	view := t.view(m.theme) // header + rows (already the visible window)
	return strings.Split(view, "\n")
}

// --- wizard + picker ---------------------------------------------------------

// wizardPane: the server URL prompt (missing -a). The buffer lives in
// search.buf (the wizard precedes every other mode; no collision).
func (m *Model) wizardPane() string {
	var b strings.Builder
	b.WriteString(m.theme.title.Render("Connect to a Testorama server"))
	b.WriteString("\n")
	b.WriteString(m.theme.dim.Render("server URL (http://host:port) — remembered for this session"))
	b.WriteString("\n\n  ")
	buf := m.search.buf
	if buf == "" {
		buf = defaultServerURL
	}
	b.WriteString(m.theme.accent.Render(buf) + m.theme.keyHint.Render("▏"))
	b.WriteString("\n\n")
	b.WriteString(m.theme.dim.Render("enter connect · esc quit · (or pass --api-url / TESTORAMA_API_URL)"))
	if m.loadErr != "" {
		b.WriteString("\n" + m.theme.errStyle.Render(truncateRunes(m.loadErr, maxInt(m.width-4, 10))))
	}
	return b.String()
}

// pickerPane: the project list (from :projects or the wizard).
func (m *Model) pickerPane() string {
	if m.picker == nil {
		return m.boxed("projects", "", []string{m.theme.dim.Render("…")})
	}
	title := "projects"
	if m.picker.wizard {
		title = "pick a project (missing --project)"
	}
	rows := m.filteredProjects()
	var body []string
	switch {
	case m.picker.err != "":
		body = []string{
			m.theme.errStyle.Render(truncateRunes(m.picker.err, m.boxInteriorW())),
			m.theme.dim.Render("r retry · esc back"),
		}
	case m.picker.loading && len(rows) == 0:
		body = []string{m.theme.dim.Render("loading projects…")}
	case len(rows) == 0:
		body = []string{m.theme.dim.Render("no projects (or none your key can see) — r retry · esc back")}
	default:
		body = m.tableLines(m.picker.table, 2)
	}
	return m.boxed(title, "↑↓ move · / filter · ↵ select", body)
}

// --- runs legend --------------------------------------------------------------

// runsLegend is the status overlay for the selected run: totals and the
// modifier symbols (⚑ known · ★ new · ✦ flaky) — the per-row ✓✗✱↷ live
// in the table itself.
func (m *Model) runsLegend() string {
	if m.table == nil {
		return ""
	}
	r := m.selectedRun()
	if r == nil {
		return ""
	}
	parts := []string{
		m.symbolsCell(r.Counters),
		m.theme.dim.Render(fmt.Sprintf("= %d", r.Counters.Total)),
	}
	if r.Counters.KnownFails > 0 {
		parts = append(parts, m.theme.broken.Render(fmt.Sprintf("⚑ %d", r.Counters.KnownFails)))
	}
	if r.Counters.NewFails > 0 {
		parts = append(parts, m.theme.failed.Render(fmt.Sprintf("★ %d", r.Counters.NewFails)))
	}
	if r.Counters.Flaky > 0 {
		parts = append(parts, m.theme.accent.Render(fmt.Sprintf("✦ %d", r.Counters.Flaky)))
	}
	return m.padLine("", strings.Join(parts, "  "))
}

// legendLine renders the full symbol set with counts (the detail header
// uses it — the SAME dot-for-zero law as the table cells, so the two
// never disagree).
func (m *Model) legendLine(c Counts) string {
	lg := func(style lipgloss.Style, sym string, n int64) string {
		if n <= 0 {
			return m.theme.dim.Render(sym + " ·")
		}
		return style.Render(fmt.Sprintf("%s %d", sym, n))
	}
	parts := []string{
		lg(m.theme.passed, "✓", c.Passed),
		lg(m.theme.failed, "✗", c.Failed),
		lg(m.theme.broken, "✱", c.Broken),
		lg(m.theme.skipped, "↷", c.Skipped),
	}
	if c.Unknown > 0 {
		parts = append(parts, m.theme.unknown.Render(fmt.Sprintf("? %d", c.Unknown)))
	}
	parts = append(parts, m.theme.dim.Render(fmt.Sprintf("= %d", c.Total)))
	if c.KnownFails > 0 {
		parts = append(parts, m.theme.broken.Render(fmt.Sprintf("⚑ %d", c.KnownFails)))
	}
	if c.NewFails > 0 {
		parts = append(parts, m.theme.failed.Render(fmt.Sprintf("★ %d", c.NewFails)))
	}
	if c.Flaky > 0 {
		parts = append(parts, m.theme.accent.Render(fmt.Sprintf("✦ %d", c.Flaky)))
	}
	return strings.Join(parts, "  ")
}

// --- run detail ----------------------------------------------------------------

// detailPane: the run detail (2.3) — a compact full-width header, then
// the SPLIT VIEW: results list/tree left (~40%), the followed result's
// detail right (the detail tracks the cursor, debounced + cached).
// [e] hides the list (detail full width); narrow terminals (<100 cols)
// keep the classic single-pane flow (list here, full-screen detail on
// enter — one pane at a time).
func (m *Model) detailPane() string {
	d := m.detail
	if d.err != "" && d.run.ID == "" {
		// the run fetch itself failed — the whole pane is the error
		// (with the retry binding), never a stuck "loading…" line
		return m.boxed("testrun · "+d.id, "", []string{
			m.theme.errStyle.Render(truncateRunes(d.err, m.boxInteriorW())),
			m.theme.dim.Render("r retry · esc back"),
		})
	}
	r := d.run
	if r.ID == "" { // still fetching
		return m.boxed("testrun", "", []string{m.theme.dim.Render("loading testrun " + d.id + "…")})
	}
	if !m.splitCapable() || d.listOff {
		// one pane at a time: the classic boxed flow (list) or the
		// detail alone ([e] toggled the list away)
		one := m.detailSingleBox()
		if m.splitCapable() && d.listOff {
			// [e]: the side pane renders full width
			inner := m.boxInteriorW()
			one = m.sideBoxFull(inner)
		}
		return one
	}
	head := m.detailHeadLines()
	paneH := m.detailPaneH(len(head))
	lw := m.splitLeftInner()
	rw := m.splitRightInner()
	left := m.leftBox(lw, paneH)
	right := m.sideBox(rw, paneH)
	gutter := strings.Repeat(" ", 1)
	body := lipgloss.JoinHorizontal(lipgloss.Top, left, gutter, right)
	return strings.Join(head, "\n") + "\n" + body
}

// detailSingleBox is the narrow-terminal run detail: the header facts +
// results table in ONE box (the classic flow — enter opens the
// full-screen result view).
func (m *Model) detailSingleBox() string {
	d := m.detail
	r := d.run
	var lines []string
	name := truncateRunes(r.Name(), maxInt(m.boxInteriorW()-4, 12))
	lines = append(lines, m.theme.title.Render(name)+m.theme.dim.Render("  "+r.ID))
	chips := m.theme.VerdictChip(r.Verdict) + " " + m.theme.LifecycleChip(r.Lifecycle)
	if r.FinishReason != "" {
		chips += " " + m.theme.dim.Render(r.FinishReason)
	}
	lines = append(lines, chips+"  "+m.legendLine(r.Counters))
	known := fmt.Sprintf("fails: ⚑ %d known · ★ %d new", r.Counters.KnownFails, r.Counters.NewFails)
	if r.KnownFailsResolvedSince > 0 {
		known += m.theme.dim.Render(fmt.Sprintf(" · %d known resolved since finish", r.KnownFailsResolvedSince))
	}
	lines = append(lines, m.theme.dim.Render(known))
	lines = append(lines, m.theme.dim.Render(fmt.Sprintf("created %s · started %s · finished %s · duration %s",
		fmtAgo(r.CreatedAt), fmtAgo(r.StartedAt), fmtAgo(r.FinishedAt),
		fmtDur(runDuration(r.RunRow, timeNow())))))
	if line := m.executorLine(r); line != "" {
		lines = append(lines, m.theme.dim.Render(line))
	}
	if line := m.searchLine(); line != "" {
		lines = append(lines, line)
	}
	lines = append(lines, "")
	if d.grouped && d.tree != nil {
		// the grouped tree in the single box (narrow grouped mode)
		lines = append(lines, m.theme.subtle.Render(fmt.Sprintf("tree: %s — %d results", firstNonEmpty(d.tree.groupBy, "…"), d.tree.results)))
		if d.tree.err != "" {
			lines = append(lines, m.theme.errStyle.Render(truncateRunes(d.tree.err, m.boxInteriorW())))
		} else if !d.tree.loaded {
			lines = append(lines, m.theme.dim.Render("loading tree…"))
		} else {
			treeH := maxInt(m.detailTableHeight()-2, 2)
			d.tree.ensureVisible(treeH)
			lines = append(lines, d.tree.render(m, m.boxInteriorW(), treeH)...)
		}
	} else {
		lines = append(lines, m.theme.subtle.Render(fmt.Sprintf(
			"results — %d in this testrun · filter %s (%d shown) — ↵ steps",
			d.total, resultFilters[d.filter].label, len(m.filteredResults()))))
		if d.err != "" {
			// the results fetch failed — show it where the table would be
			// (with the retry binding), never as "no results loaded"
			lines = append(lines, m.theme.errStyle.Render(truncateRunes(d.err, m.boxInteriorW())))
			lines = append(lines, m.theme.dim.Render("r retry"))
		} else if len(d.results) == 0 {
			lines = append(lines, m.theme.dim.Render("no results loaded (or none match the filter)"))
		} else {
			// the table header sits at this interior index → screen line
			tableLineIdx := len(lines)
			lines = append(lines, m.tableLines(d.table, 2+tableLineIdx)...)
		}
	}
	return m.boxed("testrun · "+name, "↵ steps · 1-5 filter · g tree · esc back", lines)
}

// sideBoxFull is the [e] state: the side detail at the full pane width.
func (m *Model) sideBoxFull(inner int) string {
	paneH := m.detailPaneH(len(m.detailHeadLines()))
	head := m.detailHeadLines()
	box := m.sideBox(inner, paneH)
	return strings.Join(head, "\n") + "\n" + box
}

// searchLine renders the active search notice for table panes.
func (m *Model) searchLine() string {
	if m.search.active == "" {
		return ""
	}
	n := 0
	if t := m.activeTable(); t != nil {
		n = t.len()
	}
	return m.theme.keyHint.Render(fmt.Sprintf("/%s  —  %d match(es) · n/N next/prev · esc clear",
		m.search.active, n))
}

// executorLine renders the executor provenance stored as testrun
// properties.
func (m *Model) executorLine(r RunDetail) string {
	p := r.Properties
	get := func(k string) string { return p[k] }
	parts := []string{}
	if v := get("executor.type"); v != "" {
		parts = append(parts, "executor "+v)
	}
	if v := get("executor.name"); v != "" {
		parts = append(parts, v)
	}
	if v := get("build.name"); v != "" {
		label := "build " + v
		if o := get("build.order"); o != "" {
			label += "#" + o
		}
		parts = append(parts, label)
	}
	if v := get("build.url"); v != "" {
		parts = append(parts, v)
	}
	if u := get("report.url"); u != "" {
		parts = append(parts, "report "+u)
	}
	return strings.Join(parts, " · ")
}

// --- result detail ---------------------------------------------------------

// resultPaneHeight is the steps tree's viewport height (interior lines
// between the fixed header and the history strip).
// resultPaneHeight is the steps tree's viewport height — whatever the
// ADAPTIVE fixed header leaves below it (see resultDetailPane), never
// less than 2 rows so the tree is always the pane's heart.
func (m *Model) resultPaneHeight() int {
	return maxInt(m.height-6-resultFixedHeader(m.height), 2)
}

// resultFixedHeader is the fixed header's line count at one terminal
// height — the budget drops lines as the pane shrinks (trace first,
// then params, then the case meta) so the steps tree keeps room.
func resultFixedHeader(height int) int {
	const nameStatus = 2
	switch {
	case height >= 26:
		return nameStatus + 3 + 5 // meta + params + error + trace(3) + divider
	case height >= 20:
		return nameStatus + 3 + 3 // meta + params + error + divider (no trace)
	case height >= 16:
		return nameStatus + 2 + 2 // meta + error + divider
	case height >= 13:
		return nameStatus + 2 // error + divider
	default:
		return nameStatus + 1 // divider only
	}
}

// ensureVisible scrolls so the cursor row stays inside the pane.
func (r *resultDetailState) ensureVisible(h int) {
	if r.tree == nil || h <= 0 {
		return
	}
	switch {
	case r.tree.cursor < r.scroll:
		r.scroll = r.tree.cursor
	case r.tree.cursor >= r.scroll+h:
		r.scroll = r.tree.cursor - h + 1
	}
	if r.scroll < 0 {
		r.scroll = 0
	}
}

// resultDetailPane: metadata + error block + the three-group steps tree
// + attachments + the history strip (the full-screen result view).
func (m *Model) resultDetailPane() string {
	r := m.result
	var lines []string
	if r.err != nil {
		return m.boxed("result", "", []string{
			m.theme.errStyle.Render(truncateRunes(r.err.Error(), m.boxInteriorW())),
			m.theme.dim.Render("r retry · esc back"),
		})
	}
	if !r.loaded {
		return m.boxed("result", "", []string{m.theme.dim.Render("loading result " + r.row.ID + "…")})
	}
	lines = m.resultDetailLines(r, m.boxInteriorW(), m.height-4)
	// fill: the frame spans the screen — a short tree never leaves the
	// box floating small at the top
	return m.boxedFill("result · "+truncateRunes(resultName(r.row), 40),
		"↵ expand · o open attachment · e/c all · esc back", lines,
		maxInt(m.height-4, len(lines)))
}

// resultDetailLines renders one result's body at an explicit pane size —
// the shared heart of the full-screen result view and the split's right
// pane (the side pane passes ITS width/height).
func (m *Model) resultDetailLines(r *resultDetailState, w, h int) []string {
	d := &r.doc
	var lines []string
	// ADAPTIVE fixed header: the budget drops lines as the pane shrinks
	// (trace → params → meta) so the steps tree keeps its room — the tree
	// is the pane's heart, the header is decoration.
	budget := resultFixedHeader(h)
	// name + status line with the modifier chips (always)
	lines = append(lines, m.theme.title.Render(truncateRunes(resultName(r.row), maxInt(w-2, 12))))
	statusLine := statusSymbolStyled(m, d.Status) + " " + m.theme.Status(d.Status)
	if d.Flaky || r.row.Flaky {
		statusLine += "  " + m.theme.accent.Render("✦ flaky")
	}
	if d.IsRetry {
		statusLine += "  " + m.theme.dim.Render("↻ retry")
	}
	statusLine += "  " + m.theme.dim.Render(fmtDur(d.Duration))
	if r.runName != "" {
		statusLine += "  " + m.theme.dim.Render("· "+truncateRunes(r.runName, 24))
	}
	lines = append(lines, statusLine)

	// metadata: case, labels (taller panes)
	if budget >= 7 {
		meta := []string{m.theme.dim.Render("case " + d.TestCase.ID)}
		for _, l := range d.Labels {
			if l.Name == "suite" && l.Value != "" {
				meta = append(meta, m.theme.dim.Render("suite "+l.Value))
				break
			}
		}
		lines = append(lines, strings.Join(meta, "  "))
	}

	// parameters (taller panes)
	if budget >= 8 && len(d.Parameters) > 0 {
		var ps []string
		for _, p := range d.Parameters {
			ps = append(ps, p.Name+"="+p.Value)
		}
		lines = append(lines, m.theme.dim.Render("params ["+strings.Join(ps, ", ")+"]"))
	}

	// error block: message always with room, trace only on tall panes
	if msg := firstNonEmpty(d.Error.Message, r.row.Message); msg != "" && budget >= 4 {
		lines = append(lines, m.theme.failed.Render("  error ")+m.theme.errStyle.Render(truncateRunes(firstLine(msg), maxInt(w-10, 10))))
		if budget >= 10 && d.Error.Trace != "" {
			traceLines := strings.Split(strings.TrimRight(d.Error.Trace, "\n"), "\n")
			for i := 0; i < minInt(len(traceLines), 3); i++ {
				lines = append(lines, m.theme.dim.Render("     "+truncateRunes(strings.TrimSpace(traceLines[i]), maxInt(w-8, 10))))
			}
			if len(traceLines) > 3 {
				lines = append(lines, m.theme.dim.Render(fmt.Sprintf("     … (+%d more trace lines)", len(traceLines)-3)))
			}
		}
	}
	if line := m.searchLine(); line != "" {
		lines = append(lines, line)
	}

	// divider, then the steps tree
	fixedHeader := len(lines) + 1 // + the divider line below
	lines = append(lines, m.theme.dim.Render(strings.Repeat("─", minInt(w, 60))))
	treeH := maxInt(h-fixedHeader-2, 2) // history strip + the pane's own slack
	if r.tree != nil {
		r.ensureVisible(treeH)
		for _, line := range r.tree.render(m, w, treeH, r.scroll) {
			lines = append(lines, line)
		}
	} else {
		lines = append(lines, m.theme.dim.Render("no steps"))
	}

	// history strip: prior verdicts of the case (newest left)
	lines = append(lines, m.historyStrip(d))
	return lines
}

// historyStrip renders the case's prior verdicts as a symbol strip.
func (m *Model) historyStrip(d *resultDetailDoc) string {
	if len(d.History) == 0 && len(d.Retries) == 0 {
		return m.theme.dim.Render("history: no prior results")
	}
	var items []string
	for i := len(d.History) - 1; i >= 0 && len(items) < 20; i-- {
		h := d.History[i]
		items = append(items, statusSymbolStyled(m, h.Status)+" "+m.theme.dim.Render(fmtAgo(h.Timestamp)))
	}
	for _, h := range d.Retries {
		if len(items) >= 24 {
			break
		}
		items = append(items, m.theme.dim.Render("↻")+" "+statusSymbolStyled(m, h.Status)+" "+m.theme.dim.Render(fmtAgo(h.Timestamp)))
	}
	return m.theme.dim.Render("history (newest first, ages): ") + strings.Join(items, "  ")
}

// --- the run detail's split view (2.3) -----------------------------------------

// splitCapable reports whether the terminal is wide enough for BOTH
// panes (<100 cols renders one pane at a time — the classic flow).
func (m *Model) splitCapable() bool {
	return m.width >= splitMinCols
}

// splitLeftInner is the left pane's interior width (~40% of the
// terminal, min 34 — the results list/tree stays readable).
func (m *Model) splitLeftInner() int {
	return maxInt(m.width*2/5, 34)
}

// splitRightInner is the right pane's interior width (what remains of
// the terminal beside the left box + the one-column gutter).
func (m *Model) splitRightInner() int {
	return maxInt(m.width-(m.splitLeftInner()+4)-1-4, 30)
}

// detailHeadLines is the run detail's compact full-width header: 2
// lines (name+id+chips, legend+known+facts) plus the executor/search
// lines when present — the vertical budget the split panes need.
func (m *Model) detailHeadLines() []string {
	r := m.detail.run
	var lines []string
	name := truncateRunes(r.Name(), maxInt(m.width-30, 12))
	line1 := m.theme.title.Render(name) + " " + m.theme.dim.Render(r.ID)
	lines = append(lines, truncateStyled(m, line1, m.width))
	chips := m.theme.VerdictChip(r.Verdict) + " " + m.theme.LifecycleChip(r.Lifecycle)
	if r.FinishReason != "" {
		chips += " " + m.theme.dim.Render(r.FinishReason)
	}
	line2 := chips + "  " + m.legendLine(r.Counters)
	known := fmt.Sprintf("· ⚑ %d known · ★ %d new · %s → %s · %s",
		r.Counters.KnownFails, r.Counters.NewFails,
		fmtAgo(r.CreatedAt), fmtAgo(r.FinishedAt), fmtDur(runDuration(r.RunRow, timeNow())))
	line2 += "  " + m.theme.dim.Render(known)
	lines = append(lines, truncateStyled(m, line2, m.width))
	if line := m.executorLine(r); line != "" {
		lines = append(lines, truncateStyled(m, m.theme.dim.Render(line), m.width))
	}
	if line := m.searchLine(); line != "" {
		lines = append(lines, truncateStyled(m, line, m.width))
	}
	return lines
}

// detailPaneH is the split panes' interior height below the header
// lines (header bar + mode bar + toast slack + box borders).
func (m *Model) detailPaneH(headLines int) int {
	return maxInt(m.height-5-headLines, 4)
}

// leftTreeHeight is the grouped tree's viewport height inside the left
// pane (below its count line).
func (m *Model) leftTreeHeight() int {
	if m.detail == nil {
		return 4
	}
	return maxInt(m.detailPaneH(len(m.detailHeadLines()))-2, 2)
}

// sideTreeHeight is the side pane's steps-tree viewport height.
func (m *Model) sideTreeHeight() int {
	h := m.detailPaneH(len(m.detailHeadLines()))
	return maxInt(h-resultFixedHeader(h)-2, 2)
}

// leftBox renders the left pane: the [G] picker when open, else the
// grouped tree when grouped, else the flat results table. The title
// carries the key hints per the audit's law (results [e], tree: suite
// [G]).
func (m *Model) leftBox(inner, paneH int) string {
	d := m.detail
	if d.picker {
		return m.pickerGroupBox(inner, paneH)
	}
	if d.grouped {
		return m.treeListBox(inner, paneH)
	}
	title := fmt.Sprintf("results [e] · %d of %d", len(m.filteredResults()), d.total)
	hints := "↵ open · 1-5 filter · g tree · G grouping · tab detail"
	var lines []string
	if d.err != "" {
		lines = append(lines,
			m.theme.errStyle.Render(truncateRunes(d.err, inner)),
			m.theme.dim.Render("r retry"))
	} else if len(d.results) == 0 {
		lines = append(lines, m.theme.dim.Render("no results loaded (or none match the filter)"))
	} else {
		// the table header's screen line: header bar + head lines + box
		// top + the pane's own title row sits in the border — rows start
		// right below (click geometry)
		tableTop := 1 + len(m.detailHeadLines()) + 2
		lines = append(lines, m.tableLines(d.table, tableTop)...)
	}
	return m.boxedWFill(inner, title, hints, lines, paneH)
}

// treeListBox renders the left pane's grouped tree (the folded :suites
// view). Group rows carry their subtree counters; leaves show Name.
func (m *Model) treeListBox(inner, paneH int) string {
	d := m.detail
	s := d.tree
	title := "tree: " + firstNonEmpty(s.groupBy, "…") + " [G]"
	hints := "↵ expand · g flat · r refresh · / find · tab detail"
	var lines []string
	switch {
	case s.err != "":
		lines = append(lines,
			m.theme.errStyle.Render(truncateRunes(s.err, inner)),
			m.theme.dim.Render("r retry · g flat"))
	case !s.loaded:
		label := "loading tree…"
		if s.groupBy == "" {
			label = "resolving the project's default grouping…"
		}
		lines = append(lines, m.theme.dim.Render(label))
	default:
		head := m.theme.dim.Render(fmt.Sprintf("%d results", s.results))
		if s.truncated {
			head += m.theme.dim.Render(" · truncated")
		}
		lines = append(lines, head)
		treeH := maxInt(paneH-2, 2)
		s.ensureVisible(treeH)
		lines = append(lines, s.render(m, inner, treeH)...)
	}
	return m.boxedWFill(inner, title, hints, lines, paneH)
}

// pickerGroupBox renders the [G] grouping picker (modal over the left
// pane): the settings-derived tabs, the active one marked.
func (m *Model) pickerGroupBox(inner, paneH int) string {
	d := m.detail
	var lines []string
	for i, t := range d.pickerTabs {
		label := t.Label
		if t.Key == firstNonEmpty(d.groupBy, m.groupDefault) {
			label += " · current"
		}
		row := "  " + label
		if i == d.pickerCur {
			row = m.theme.accent.Render("❯ ") + m.theme.bold.Render(label)
		}
		lines = append(lines, truncateStyled(m, row, inner))
	}
	if len(lines) == 0 {
		lines = append(lines, m.theme.dim.Render("no groupings (settings hide-all)"))
	}
	return m.boxedWFill(inner, "grouping [G]", "↵ apply · esc cancel", lines, paneH)
}

// sideBox renders the right pane: the followed result's detail (error /
// loading / the doc), or the web-parity select-a-test empty state.
func (m *Model) sideBox(inner, paneH int) string {
	d := m.detail
	r := d.side
	if r == nil {
		if row := m.followRow(); row != nil {
			// parked but not loaded yet (fetch in flight)
			lines := []string{m.theme.dim.Render("loading " + truncateRunes(resultName(*row), maxInt(inner-10, 8)) + "…")}
			return m.boxedWFill(inner, "detail", "tab results", lines, paneH)
		}
		lines := []string{
			m.theme.dim.Render("select a test to see its detail"),
			m.theme.dim.Render("the pane follows the cursor — tab focuses it"),
		}
		return m.boxedWFill(inner, "detail", "tab results", lines, paneH)
	}
	if r.err != nil {
		return m.boxedWFill(inner, "detail", "tab results", []string{
			m.theme.errStyle.Render(truncateRunes(r.err.Error(), inner)),
			m.theme.dim.Render("tab results · r refresh"),
		}, paneH)
	}
	lines := m.resultDetailLines(r, inner, paneH)
	// click geometry: the tree's first row line = header bar + head
	// lines + box top + the fixed header + divider (resultDetailLines
	// renders fixedHeader lines then the divider then the tree)
	budget := resultFixedHeader(paneH)
	m.geom.paneTop = 1 + len(m.detailHeadLines()) + 1 + resultFixedHeaderLines(budget) + 1
	title := "detail · " + truncateRunes(resultName(r.row), maxInt(inner-10, 8))
	return m.boxedWFill(inner, title, "↵ fold · o attach · c/E fold all · tab results", lines, paneH)
}

// resultFixedHeaderLines is the header line count the fixed header
// ACTUALLY renders at one budget (the budget drops trace/params/meta;
// the click geometry must match what landed, not the budget itself).
func resultFixedHeaderLines(budget int) int {
	lines := 2 // name + status (always)
	if budget >= 7 {
		lines++ // meta
	}
	if budget >= 8 {
		lines++ // params (only when present — the caller pads conservatively)
	}
	if budget >= 4 {
		lines++ // error
	}
	return lines
}

// render draws the visible grouped-tree rows (cursor marker, group
// rollups at their depth, result leaves by Name).
func (s *treeState) render(m *Model, width, height int) []string {
	var rows []string
	for i, n := range s.flat {
		marker := "  "
		if i == s.cursor {
			marker = m.theme.accent.Render("❯ ") // the cursor; ▸/▾ = expand
		}
		indent := strings.Repeat("  ", n.depth)
		var line string
		switch {
		case n.tn.Type == "result" && n.tn.Result != nil:
			res := n.tn.Result
			line = indent + statusSymbolStyled(m, res.Status) + " " + resultListName(*res) +
				" " + m.theme.dim.Render(fmtDur(res.Duration))
		default:
			tw := "▾"
			if !n.expanded {
				tw = "▸"
			}
			name := n.tn.Name
			if name == "" {
				name = "(unknown)"
			}
			line = indent + m.theme.bold.Render(tw+" "+name) + "  " + m.symbolsCell(n.tn.Counters)
			if n.tn.Expandable && !n.loaded {
				line += m.theme.dim.Render(" …")
			}
		}
		rows = append(rows, truncateStyled(nil, marker+line, width))
	}
	if s.scroll > 0 && s.scroll < len(rows) {
		rows = rows[s.scroll:]
	}
	if len(rows) > height {
		rows = rows[:height]
	}
	return rows
}

// --- cases + history -----------------------------------------------------------

func (m *Model) casesPane() string {
	if m.cases == nil {
		return m.boxed("testcases", "", []string{m.theme.dim.Render("…")})
	}
	var body []string
	switch {
	case m.cases.err != "":
		body = []string{m.theme.errStyle.Render(truncateRunes(m.cases.err, m.boxInteriorW()))}
	case len(m.cases.rows) == 0:
		body = []string{m.theme.dim.Render("no testcases in this project yet")}
	default:
		if line := m.searchLine(); line != "" {
			body = append(body, line)
		}
		body = append(body, m.tableLines(m.cases.table, 2+len(body))...)
	}
	return m.boxed(fmt.Sprintf("testcases · %d of %d", len(m.filteredCases()), m.cases.total),
		"↵ history · / find · esc back", body)
}

func (m *Model) historyPane() string {
	if m.hist == nil {
		return m.boxed("testcase", "", []string{m.theme.dim.Render("…")})
	}
	var body []string
	if m.hist.err != "" {
		body = []string{m.theme.errStyle.Render(truncateRunes(m.hist.err, m.boxInteriorW()))}
	} else {
		if line := m.searchLine(); line != "" {
			body = append(body, line)
		}
		body = append(body, m.tableLines(m.hist.table, 2+len(body))...)
	}
	title := "testcase · " + truncateRunes(m.hist.c.Label(), 40)
	return m.boxed(title, "↵ steps · esc back", body)
}

// --- settings + dashboards -------------------------------------------------------

func (m *Model) settingsPane() string {
	keySet := "no"
	if m.cfg.APIKey != "" {
		keySet = "yes"
	}
	rows := [][2]string{
		{"server", m.cfg.Base},
		{"project", m.cfg.Project},
		{"api key", keySet},
		{"timeout", m.cfg.Timeout.String()},
		{"page size", fmt.Sprintf("%d", m.cfg.Limit)},
		{"theme", m.theme.Mode() + " (t cycles · :theme auto|light|dark)"},
		{"mouse", "wheel scrolls · hover dims a column · click selects (again: activates) · header sorts"},
		{"state", stateSummary()},
	}
	var lines []string
	for _, r := range rows {
		lines = append(lines, "  "+m.theme.keyHint.Render(padRunes(r[0], 12))+" "+
			truncateRunes(r[1], maxInt(m.boxInteriorW()-18, 8)))
	}
	lines = append(lines, "")
	lines = append(lines, m.theme.subtle.Render("Keybindings"))
	for _, p := range m.keyPairs() {
		lines = append(lines, "  "+m.theme.keyHint.Render(padRunes(p[0], 16))+"  "+
			truncateRunes(p[1], maxInt(m.boxInteriorW()-22, 8)))
	}
	return m.boxed("settings", "esc back", lines)
}

// stateSummary names the persistence file (empty when the path is
// unavailable).
func stateSummary() string {
	if p := statePath(); p != "" {
		return p + " — server/project/theme, never the key"
	}
	return "unavailable"
}

func (m *Model) dashboardsPane() string {
	lines := []string{
		m.theme.dim.Render("metric dashboards live in the web UI today —"),
		"  " + m.theme.accent.Render(truncateRunes(m.cfg.Base+"/projects/"+m.cfg.Project+"/metrics", m.boxInteriorW())),
		"",
		m.theme.dim.Render("TUI metric charts are on the roadmap (add-tui-v2 placeholder pane);"),
		m.theme.dim.Render("everything else here is live: :runs :suites :testcases :settings"),
	}
	return m.boxed("dashboards", "esc back", lines)
}

// --- mode bar --------------------------------------------------------------------

// modeBar is the bottom line: normal hints, the `:` command prompt (with
// the preview above), or the `/` search prompt (with match count).
func (m *Model) modeBar() string {
	switch m.mode {
	case modeCommand:
		return m.commandBar()
	case modeSearch:
		return m.searchBar()
	default:
		return m.statusBar()
	}
}

// commandMatch is one preview row.
type commandMatch struct {
	name string // best alias for the prefix
	spec *commandSpec
}

// commandMatches returns the registry entries matching the buffer's
// prefix (all of them when empty), registry order.
func (m *Model) commandMatches() []commandMatch {
	b := strings.TrimPrefix(m.cmd.buf, ":")
	var out []commandMatch
	for i := range commandRegistry {
		spec := &commandRegistry[i]
		var name string
		for _, a := range spec.aliases {
			if strings.HasPrefix(a, b) {
				name = a
				break
			}
		}
		if b == "" {
			name = spec.aliases[0]
		}
		if name != "" {
			out = append(out, commandMatch{name: name, spec: spec})
		}
	}
	return out
}

// commandBar renders the preview (each matching command with its dimmed
// description) plus the : prompt.
func (m *Model) commandBar() string {
	var b strings.Builder
	// the preview: up to 9 rows, name accent + description dim.
	nameW := 0
	matches := m.commandMatches()
	for _, mt := range matches {
		if len(mt.name) > nameW {
			nameW = len(mt.name)
		}
	}
	maxRows := minInt(len(matches), 9)
	inner := maxInt(m.width-14, 20)
	for i, mt := range matches[:maxRows] {
		desc := m.theme.dim.Render("  " + truncateRunes(mt.spec.desc, inner-nameW-2))
		b.WriteString("  " + m.theme.keyHint.Render(padRunes(mt.name, nameW)) + desc)
		if i < maxRows-1 {
			b.WriteString("\n")
		}
	}
	if len(matches) > maxRows {
		b.WriteString("\n" + m.theme.dim.Render(fmt.Sprintf("  … (+%d more — keep typing)", len(matches)-maxRows)))
	}
	left := m.theme.keyHint.Render(":") + m.cmd.buf + m.theme.keyHint.Render("▏")
	if m.cmd.err != "" {
		return b.String() + "\n" + m.padLine(left, m.theme.errStyle.Render(truncateRunes(m.cmd.err, maxInt(m.width/2, 8))))
	}
	return b.String() + "\n" + m.padLine(left, m.theme.dim.Render("tab complete · ↑↓ history · ↵ run · esc cancel"))
}

// searchBar renders the / prompt with the live match count.
func (m *Model) searchBar() string {
	n := 0
	if t := m.activeTable(); t != nil {
		n = t.len()
	}
	left := m.theme.keyHint.Render("/") + m.search.buf + m.theme.keyHint.Render("▏")
	right := fmt.Sprintf("%d match(es) · ↵ keep · esc clear", n)
	return m.padLine(left, m.theme.dim.Render(right))
}

// statusBar: the normal-mode line — view context left, hints right,
// toast/errors beneath.
func (m *Model) statusBar() string {
	right := m.hints()
	left := m.statusLeft()
	line := m.padLine(left, right)
	if m.loadErr != "" && m.view != viewWizardURL {
		msg := m.theme.errStyle.Render(truncateRunes(m.loadErr, maxInt(m.width-12, 10)))
		line += "\n" + msg
	} else if m.toast != "" {
		line += "\n" + m.theme.dim.Render(truncateRunes(m.toast, maxInt(m.width-12, 10)))
	} else if m.loading {
		line += "\n" + m.theme.dim.Render("loading…")
	}
	return line
}

// statusLeft is the per-view context on the left of the status bar.
func (m *Model) statusLeft() string {
	switch m.view {
	case viewRuns:
		if m.width >= 96 {
			// the key-hint law: label [k] next to the text
			var chips []string
			for i, f := range quickFilters {
				if i == m.filter {
					chips = append(chips, m.theme.accent.Render(fmt.Sprintf("%s [%s]", f.label, f.key)))
				} else {
					chips = append(chips, m.theme.dim.Render(fmt.Sprintf("%s  %s ", f.label, f.key)))
				}
			}
			return strings.Join(chips, " ")
		}
		return m.theme.accent.Render("filter: " + quickFilters[m.filter].label)
	case viewRunDetail:
		d := m.detail
		if d == nil {
			return ""
		}
		if d.grouped {
			left := fmt.Sprintf("tree: %s [G]", firstNonEmpty(d.tree.groupBy, d.groupBy, "…"))
			if d.tree != nil && d.tree.loaded {
				left = fmt.Sprintf("tree: %s [G] · %d results", d.tree.groupBy, d.tree.results)
			}
			return m.theme.dim.Render(left)
		}
		return m.theme.dim.Render(fmt.Sprintf("%d of %d results · %s [%s]",
			len(m.filteredResults()), d.total,
			resultFilters[d.filter].label, resultFilters[d.filter].key))
	case viewCases:
		if m.cases != nil {
			return m.theme.dim.Render(fmt.Sprintf("%d of %d testcases", len(m.cases.rows), m.cases.total))
		}
	case viewCaseDetail:
		if m.hist != nil {
			return m.theme.dim.Render(fmt.Sprintf("%d of %d results", len(m.hist.rows), m.hist.total))
		}
	}
	return ""
}

// hints is the per-view key hint line (the box's bottom border carries
// the movement hints; this line stays for filters + modes).
func (m *Model) hints() string {
	h := m.theme.keyHint
	if m.search.active != "" {
		return h.Render("n/N match · esc clear · : commands")
	}
	switch m.view {
	case viewWizardURL:
		return h.Render("↵ connect · esc quit")
	case viewPicker:
		return h.Render("/ filter · ↵ select")
	case viewRunDetail, viewResultDetail, viewCases,
		viewCaseDetail, viewSettings, viewDashboards:
		// the boxed bottom border already carries these views' movement
		// hints — repeating them here wasted the line
		return ""
	case viewRuns:
		switch {
		case m.width >= 96:
			return h.Render("↵ open · 1-4 filter · / find · : cmd · :suites · t theme · ? help · q quit")
		case m.width >= 56:
			return h.Render("↵ open · 1-4 filter · : cmd · ? help · q quit")
		default:
			return h.Render("? help · q quit")
		}
	default:
		return h.Render("? help · q quit")
	}
}

// --- help ----------------------------------------------------------------------

// helpOverlay: the full keyboard map in a box.
func (m *Model) helpOverlay() string {
	lines := []string{m.theme.keyHint.Render(padRunes("keys", 16)) + "  action"}
	for _, p := range m.keyPairs() {
		lines = append(lines, m.theme.keyHint.Render(padRunes(p[0], 16))+"  "+p[1])
	}
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(m.theme.pal.Accent)).
		Padding(1, 2).Width(minInt(m.width-4, 64))
	return box.Render(strings.Join(lines, "\n"))
}

// keyPairs is the keyboard map (also the settings pane's table).
func (m *Model) keyPairs() [][2]string {
	return [][2]string{
		{"↑ k / ↓ j", "move (arrows AND vim keys — everywhere)"},
		{"g / G", "run view: group tree / grouping picker · elsewhere: top / bottom"},
		{"tab / w", "run view: switch list ↔ detail pane"},
		{"e", "run view: toggle the results list [results e]"},
		{"b f pgup pgdn", "page up / down · ctrl+u/d half"},
		{"↵ l", "open · expand (list → run → steps → tree)"},
		{"esc h", "back / clear (search → grouped → list, one step)"},
		{"/", "search the current table (as you type)"},
		{"n / N", "next / previous match"},
		{":", "commands — preview with descriptions"},
		{"", "projects · runs · suites · cases · settings · dashboards · theme · q"},
		{"o", "open attachment (result detail)"},
		{"↵ space", "expand/collapse the step under the cursor"},
		{"c / E", "collapse / expand all steps (side pane)"},
		{"1-4 / 1-5", "quick filters (runs / results) — label [k]"},
		{"t", "theme auto→dark→light"},
		{"r", "refresh · ? help · q quit / back"},
		{"mouse", "wheel scrolls · hover dims a column · click selects · header sorts"},
	}
}

// --- shared line helpers ---------------------------------------------------------

// padLine puts left and right on one line padded to the terminal width.
func (m *Model) padLine(left, right string) string {
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > m.width {
		if lipgloss.Width(left) < m.width-2 {
			right = truncateRunes(right, maxInt(m.width-lipgloss.Width(left)-1, 0))
		} else {
			right = ""
		}
	}
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}
