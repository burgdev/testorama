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
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/burgdev/testorama/internal/units"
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
	if m.help {
		// the overlay replaces the frame: the header stays, the map
		// centers over the terminal — never appended below it (the old
		// append scrolled the header away)
		return m.headerBar() + "\n" + m.helpOverlay()
	}
	var b strings.Builder
	b.WriteString(m.headerBar())
	b.WriteByte('\n')
	b.WriteString(m.mainPane())
	b.WriteByte('\n')
	if m.mode == modeNormal && m.view == viewRuns {
		if legend := m.runsLegend(); legend != "" {
			b.WriteString(legend)
			b.WriteByte('\n')
		}
	}
	b.WriteString(m.modeBar())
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
	// SQUARE, CONNECTED corners (2.9): the frame's outer width is
	// inner+4 on EVERY line — 1(│)+1(pad)+inner+1(pad)+1(│) — so each
	// border rule totals inner+4 too (the old fill math computed
	// inner+2: every labeled rule landed ONE cell short of the row
	// borders — the user's detached-corner defect).
	// top: ┌─ title ───┐
	top := "┌─ " + titleStyle.Render(fit(title, inner-6)) + " "
	fill := inner + 4 - lipgloss.Width(top) - 1 // -1: the closing ┐
	if fill < 0 {
		fill = 0
	}
	top += dimStyle.Render(strings.Repeat("─", fill)) + "┐"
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
	// bottom: └─ hints ───┘ (an empty hints renders a clean plain
	// border — no "└─  ─" gap; the old empty-hint footer artifact)
	var bot string
	if strings.TrimSpace(hints) == "" {
		bot = dimStyle.Render("└") + dimStyle.Render(strings.Repeat("─", inner+2)) + dimStyle.Render("┘")
	} else {
		bot = "└─ " + dimStyle.Render(fit(hints, inner-6)) + " "
		fill = inner + 4 - lipgloss.Width(bot) - 1
		if fill < 0 {
			fill = 0
		}
		bot += dimStyle.Render(strings.Repeat("─", fill)) + "┘"
	}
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
	case viewStorage:
		return m.storagePane()
	case viewAttachment:
		return m.attViewerPane()
	case viewDashboards:
		return m.dashPane()
	default:
		return m.runsPane()
	}
}

// attViewerPane is the inline attachment viewer (4.1): highlighted
// text scrolled in place, the direct web link always present, [e] the
// $EDITOR round-trip, [x] the exec ladder for everything else.
func (m *Model) attViewerPane() string {
	v := m.att
	if v == nil {
		return m.boxed("attachment", "", []string{m.theme.dim.Render("no attachment selected")})
	}
	name := v.att.DisplayName()
	meta := fmt.Sprintf("%s · %s · %s", orDash(v.att.ContentType), fmtBytes(v.att.ContentLength), v.kindName())
	if v.att.Missed {
		meta += " " + m.theme.failed.Render("pruned")
	}
	if v.err != nil {
		return m.boxed("attachment · "+truncateRunes(name, 40), "", []string{
			m.theme.errStyle.Render(truncateRunes(v.err.Error(), m.boxInteriorW())),
			m.theme.dim.Render("r retry · esc back"),
		})
	}
	// the direct web link: EVERY attachment always carries it (4.2)
	link := m.attWebURL(v.runID, v.resultID, v.att)
	// images: inline on kitty-capable terminals; the honest fallback
	// otherwise (sixel detected-but-unrendered says so)
	if isImage(v.att) {
		var body []string
		switch {
		case m.gfx.kitty:
			if esc := kittyImage(v.raw, 6); esc != "" {
				body = []string{esc, m.theme.dim.Render("(kitty inline · any movement redraws it)") + "  " + m.theme.accent.Render(truncateRunes(link, m.boxInteriorW()-30))}
			}
		case m.gfx.sixel:
			body = []string{m.theme.dim.Render("(sixel terminal — inline sixel rendering is not wired; ") + m.theme.accent.Render("open [O]") + m.theme.dim.Render(" for the browser)")}
		}
		if body == nil {
			body = []string{m.theme.dim.Render("(image — "), m.theme.accent.Render(truncateRunes(link, maxInt(m.boxInteriorW()-12, 8))), m.theme.dim.Render(" · open [O] in the browser · open [x] with the desktop opener)")}
			body = []string{strings.Join(body, "")}
		}
		return m.boxedFill("attachment · "+truncateRunes(name, 40),
			m.hint("web", "O")+" · "+m.hint("open with", "x")+" · "+m.hint("back", "esc"),
			append([]string{m.theme.dim.Render(truncateRunes(meta, m.boxInteriorW())), m.theme.accent.Render(truncateRunes(link, m.boxInteriorW()))}, body...),
			maxInt(m.height-4, len(body)+2))
	}
	h := maxInt(m.height-8, 2)
	// window the highlighted lines with a dim line-number gutter
	start := minInt(v.scroll, maxInt(len(v.lines)-h, 0))
	end := minInt(start+h, len(v.lines))
	var lines []string
	for i := start; i < end; i++ {
		num := m.theme.dim.Render(fmt.Sprintf("%*d ", 5, i+1))
		lines = append(lines, truncateStyled(m, num+v.lines[i], m.boxInteriorW()))
	}
	if len(v.lines) == 0 {
		lines = []string{m.theme.dim.Render("(empty)")}
	}
	return m.boxedFill("attachment · "+truncateRunes(name, 40),
		m.hint("edit", "e")+" · "+m.hint("web", "O")+" · "+m.hint("open with", "x")+" · "+m.hint("back", "esc"),
		append([]string{m.theme.dim.Render(truncateRunes(meta, m.boxInteriorW())),
			m.theme.accent.Render(truncateRunes(link, m.boxInteriorW()))}, lines...),
		maxInt(m.height-4, len(lines)+2))
}

// kindName is the viewer's language label.
func (v *attViewerState) kindName() string {
	switch v.kind {
	case hlJSON:
		return "json"
	case hlYAML:
		return "yaml"
	case hlTraceback:
		return "traceback"
	default:
		return "text"
	}
}

// dashPane is the read-only dashboards screen (4.4): the board list, a
// board's KPI tiles + text-friendly charts (the builder stays web).
func (m *Model) dashPane() string {
	d := m.dash
	if d == nil {
		return m.boxed("dashboards", "", []string{m.theme.dim.Render("…")})
	}
	if d.err != "" {
		return m.boxed("dashboards", "", []string{
			m.theme.errStyle.Render(truncateRunes(d.err, m.boxInteriorW())),
			m.theme.dim.Render("r retry · esc back"),
		})
	}
	if !d.loaded {
		return m.boxed("dashboards", "", []string{m.theme.dim.Render("loading boards…")})
	}
	if len(d.boards) == 0 {
		return m.boxed("dashboards", "", []string{m.theme.dim.Render(
			"no boards — create one in the web UI (" + m.hint("web", "O") + ")")})
	}
	if d.openID != "" {
		return m.dashBoardPane()
	}
	var lines []string
	for i, b := range d.boards {
		row := "  " + b.Name + m.theme.dim.Render(fmt.Sprintf(" · %s · %d widgets", b.Scope, len(b.Doc.Widgets)))
		if i == d.cursor {
			row = m.theme.accent.Render("❯ ") + m.theme.bold.Render(b.Name) +
				m.theme.dim.Render(fmt.Sprintf(" · %s · %d widgets", b.Scope, len(b.Doc.Widgets)))
			row = m.cursorRowWash(row, m.boxInteriorW())
		}
		lines = append(lines, truncateStyled(m, row, m.boxInteriorW()))
	}
	return m.boxedFill("dashboards", m.hint("open", "↵")+" · "+m.hint("refresh", "r")+" · "+m.hint("web", "O")+" · "+m.hint("back", "esc"),
		lines, maxInt(m.height-4, len(lines)))
}

// dashBoardPane renders one board's widgets: KPI tiles as boxes, the
// chart family as sparkline bars/stacks, ECharts-only shapes as a data
// summary line + web-open.
func (m *Model) dashBoardPane() string {
	d := m.dash
	var board *DashBoard
	for i := range d.boards {
		if d.boards[i].ID == d.openID {
			board = &d.boards[i]
		}
	}
	if board == nil {
		return m.boxed("dashboards", "", []string{m.theme.dim.Render("(board gone — r refresh)")})
	}
	byRef := map[string]*WidgetDataResult{}
	for i := range d.widgets {
		byRef[d.widgets[i].Ref] = &d.widgets[i]
	}
	var lines []string
	for _, w := range board.Doc.Widgets {
		wd := byRef[w.ID]
		lines = append(lines, m.dashWidgetLines(w, wd)...)
	}
	if d.dataErr != "" {
		lines = append(lines, m.theme.errStyle.Render(truncateRunes(d.dataErr, m.boxInteriorW())))
	} else if len(d.widgets) == 0 {
		lines = append(lines, m.theme.dim.Render("loading widgets…"))
	}
	return m.boxedFill("dashboards · "+truncateRunes(board.Name, 40),
		m.hint("back", "esc")+" · "+m.hint("web", "O")+" (the builder is web-only)",
		lines, maxInt(m.height-4, len(lines)))
}

// dashWidgetLines renders one widget: kpi → a value line; the chart
// family → a text sparkline; anything else → a summary + web-open.
func (m *Model) dashWidgetLines(w DashWidget, wd *WidgetDataResult) []string {
	title := m.theme.title.Render(truncateRunes(w.Title, m.boxInteriorW()-24))
	if wd == nil {
		return []string{title, m.theme.dim.Render("  no data")}
	}
	if wd.Error != nil {
		return []string{title, m.theme.dim.Render("  " + truncateRunes(wd.Error.Message, m.boxInteriorW()-4))}
	}
	var body []string
	switch w.Type {
	case "kpi":
		var k KpiData
		if json.Unmarshal(wd.Data, &k) == nil {
			// the web's kpiDisplay law: ratio → percent, count → rounded;
			// the sub line is the run's age (the TUI-native date)
			val := fmt.Sprintf("%d", int64(math.Round(k.Value)))
			if k.Unit == "ratio" {
				val = units.RateTenth(k.Value) + "%" // rounded down, as the web's
			}
			sub := ""
			if k.CreatedAt > 0 {
				sub = "  " + fmtAgo(k.CreatedAt)
			}
			body = []string{"  " + m.theme.accent.Render(val) + m.theme.dim.Render(sub)}
		}
	default:
		// the chart family: TrendPoint series render as sparklines
		var pts []TrendPoint
		if json.Unmarshal(wd.Data, &pts) == nil && len(pts) > 0 {
			body = []string{"  " + m.sparkline(pts)}
		}
	}
	if body == nil {
		// ECharts-only shapes: an honest data summary + the web link
		body = []string{m.theme.dim.Render(fmt.Sprintf("  %s chart — open [O] for the interactive view", w.Type))}
	}
	return append([]string{title}, body...)
}

// sparkline renders a verdict trend as stacked bar glyphs (one per
// run, newest right): passed green, fails red, skips dim. The caption's
// last-run title is a server string (testruns.title via the dashboards
// data API) and rides the run-5 sanitize law: sanitizeText + the
// truncateRunes gate — the pane's width-conditional cut never fires on
// escapes (zero-width), so the caption must be clean at the source.
func (m *Model) sparkline(pts []TrendPoint) string {
	const maxPts = 60
	if len(pts) > maxPts {
		pts = pts[len(pts)-maxPts:]
	}
	var b strings.Builder
	for _, p := range pts {
		switch {
		case p.Counts.Failed+p.Counts.Broken > 0:
			b.WriteString(m.theme.failed.Render("█"))
		case p.Counts.Passed == 0 && p.Counts.Total == 0:
			b.WriteString(m.theme.dim.Render("·"))
		default:
			b.WriteString(m.theme.passed.Render("▌"))
		}
	}
	last := pts[len(pts)-1]
	return b.String() + m.theme.dim.Render(fmt.Sprintf("  ← %d runs · last: %s",
		len(pts), truncateRunes(orDash(sanitizeText(last.Title)), maxInt(m.boxInteriorW()-len(pts)-24, 8))))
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
	// the globals fold (add-run-artifacts) replaces the single box's
	// body when open — the same pane the split renders in its right half.
	if d.globalsOpen {
		head := m.detailHeadLines()
		return strings.Join(head, "\n") + "\n" + m.globalsBox(m.boxInteriorW(), maxInt(m.height-len(head)-3, 4))
	}
	// 2-line header + counter bar (2.6: the old 5-line block) — the
	// same compact header the split renders, boxed
	lines := m.detailHeadLines()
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
	return m.boxed("testrun · "+truncateRunes(d.run.Name(), 40), "↵ steps · 1-5 filter · g tree · esc back", lines)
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
	// properties are uploader-controlled strings (run-5: they render raw
	// into the header line — sanitize at the source)
	get := func(k string) string { return sanitizeText(p[k]) }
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
		return m.boxed("result", "", []string{m.theme.dim.Render("loading result " + sanitizeText(r.row.ID) + "…")})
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

	// metadata: case, labels (taller panes). IDs and label values are
	// server strings — sanitized at the sink (run-5: they render raw
	// into the meta line, bypassing the truncate gates).
	if budget >= 7 {
		meta := []string{m.theme.dim.Render("case " + sanitizeText(d.TestCase.ID))}
		for _, l := range d.Labels {
			if l.Name == "suite" && l.Value != "" {
				meta = append(meta, m.theme.dim.Render("suite "+sanitizeText(l.Value)))
				break
			}
		}
		lines = append(lines, strings.Join(meta, "  "))
	}

	// parameters (taller panes) — sanitized at the sink (run-5: the
	// top-level doc parameters bypassed the steps-tree's gate)
	if budget >= 8 && len(d.Parameters) > 0 {
		ps := make([]string, 0, len(d.Parameters))
		for _, p := range d.Parameters {
			ps = append(ps, sanitizeText(p.Name)+"="+sanitizeText(p.Value))
		}
		lines = append(lines, m.theme.dim.Render("params ["+strings.Join(ps, ", ")+"]"))
	}

	// error block: message always with room, trace only on tall panes
	if msg := firstNonEmpty(d.Error.Message, r.row.Message); msg != "" && budget >= 4 {
		lines = append(lines, m.theme.failed.Render("  error ")+m.theme.errStyle.Render(truncateRunes(firstLine(msg), maxInt(w-10, 10))))
		if budget >= 10 && d.Error.Trace != "" {
			traceLines := strings.Split(strings.TrimRight(d.Error.Trace, "\n"), "\n")
			for i := 0; i < minInt(len(traceLines), 3); i++ {
				// 4.5: traceback lines highlighted (the 4.1 lexer)
				lines = append(lines, "     "+m.highlight(hlTraceback, truncateRunes(strings.TrimSpace(traceLines[i]), maxInt(w-8, 10))))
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
		lines = append(lines, r.tree.render(m, w, treeH, r.scroll)...)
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
	// 2-line header + counter bar (2.6): title line, chips+facts line,
	// then the counter bar — each truncates to its own line so no fact
	// starves another at narrow widths
	name := truncateRunes(r.Name(), maxInt(m.width-30, 12))
	line1 := m.theme.title.Render(name) + " " + m.theme.dim.Render(sanitizeText(r.ID))
	lines = append(lines, truncateStyled(m, line1, m.width))
	chips := m.theme.VerdictChip(r.Verdict) + " " + m.theme.LifecycleChip(r.LifeWord())
	if r.FinishReason != "" {
		chips += " " + m.theme.dim.Render(sanitizeText(r.FinishReason))
	}
	facts := fmt.Sprintf("· ⚑ %d known · ★ %d new · %s → %s · %s",
		r.Counters.KnownFails, r.Counters.NewFails,
		fmtAgo(r.CreatedAt), fmtAgo(r.FinishedAt), fmtDur(runDuration(r.RunRow, timeNow())))
	if r.KnownFailsResolvedSince > 0 {
		facts += fmt.Sprintf(" · %d known resolved", r.KnownFailsResolvedSince)
	}
	lines = append(lines, truncateStyled(m, chips+"  "+m.theme.dim.Render(facts), m.width))
	// the counter bar
	lines = append(lines, truncateStyled(m, m.legendLine(r.Counters), m.width))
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
			row = m.cursorRowWash(row, inner)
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
// globalsBox renders the globals fold (add-run-artifacts): the run's
// global errors / global attachments / stdout-stderr captures — one
// flattened, cursor-walkable list with per-kind section heads and
// capped previews (the C2 fold grammar's TUI twin; the web renders the
// same section as the Global errors / Global attachments tabs).
func (m *Model) globalsBox(inner, paneH int) string {
	d := m.detail
	g := d.run.Globals
	if g == nil || g.Counts.Total == 0 {
		return m.boxedWFill(inner, "globals", "a close · esc back",
			[]string{m.theme.dim.Render("no global errors or attachments on this run")}, paneH)
	}
	var lines []string
	lines = append(lines, m.theme.subtle.Render(fmt.Sprintf(
		"globals — %d errors · %d attachments · %d stdout · %d stderr",
		g.Counts.Errors, g.Counts.Attachments, g.Counts.Stdout, g.Counts.Stderr)))
	cur := 0
	lastKind := ""
	for _, a := range d.globalsRows() {
		if a.Kind != lastKind {
			lastKind = a.Kind
			label := map[string]string{
				"error": "global errors", "attachment": "global attachments",
				"stdout": "stdout", "stderr": "stderr"}[a.Kind]
			lines = append(lines, "", m.theme.bold.Render(label))
		}
		marker := "  "
		row := ""
		sym := m.theme.dim.Render("·")
		switch a.Kind {
		case "error":
			sym = m.theme.failed.Render("✗")
			row = firstLine(a.Name)
		case "attachment":
			sym = m.theme.dim.Render("🗀")
			row = a.Name + m.theme.dim.Render(fmt.Sprintf(" · %s", unitsFmt(a.Size)))
			if a.Pending {
				row += m.theme.dim.Render(" · pending (bytes never landed)")
			}
		default:
			row = a.Name + m.theme.dim.Render(fmt.Sprintf(" · %s", unitsFmt(a.Size)))
		}
		if cur == d.globalsCur {
			marker = m.theme.accent.Render("❯ ")
			row = m.cursorRowWash(marker+sym+" "+truncateRunes(row, maxInt(inner-6, 6)), inner)
		} else {
			row = marker + sym + " " + truncateRunes(sanitizeText(row), maxInt(inner-6, 6))
		}
		lines = append(lines, row)
		// the capped preview: text kinds show their first line
		if preview := firstLine(a.Body); preview != "" && a.Kind == "error" {
			lines = append(lines, m.theme.dim.Render("   "+truncateRunes(preview, maxInt(inner-6, 6))))
		}
		cur++
	}
	lines = append(lines, "", m.theme.dim.Render("[O] web · O opens the report's globals tabs"))
	return m.boxedWFill(inner, "globals · "+truncateRunes(d.run.Name(), maxInt(inner-12, 8)),
		"↵ open · j/k move · a close · esc back", lines, paneH)
}

// unitsFmt renders a byte size compactly (KiB/MiB…).
func unitsFmt(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.1f KiB", float64(n)/(1<<10))
	default:
		return fmt.Sprintf("%d B", n)
	}
}

func (m *Model) sideBox(inner, paneH int) string {
	d := m.detail
	if d.globalsOpen {
		return m.globalsBox(inner, paneH)
	}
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
	return m.boxedWFill(inner, title, "↵ fold · o attach · n/N result · c/E all · tab list", lines, paneH)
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
		row := marker + line
		if i == s.cursor {
			row = m.cursorRowWash(row, width)
		}
		rows = append(rows, truncateStyled(nil, row, width))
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

// --- settings ------------------------------------------------------------------------------------------------------------------

// tuiBytes renders byte counts for the storage card (KiB/MiB/GiB, one
// decimal; "-" for zero/unknown).
func tuiBytes(n int64) string {
	if n <= 0 {
		return "-"
	}
	const unit = 1024
	v := float64(n)
	for _, suffix := range []string{"KiB", "MiB", "GiB"} {
		v /= unit
		if v < unit {
			return fmt.Sprintf("%.1f %s", v, suffix)
		}
	}
	return fmt.Sprintf("%.1f TiB", v/unit)
}

// storagePane (add-storage-analytics-retention): the read-only storage
// card — the current project's usage figures from the admin usage API.
// Label laws render as copy: DB bytes per project are ESTIMATES, the
// next-sweep line is an estimate, and a 403 (key without usage:read)
// becomes guidance, not a crash.
func (m *Model) storagePane() string {
	st := m.storage
	if st == nil {
		return m.boxed("storage", "", []string{m.theme.dim.Render("…")})
	}
	if st.err != nil {
		return m.boxed("storage", "r retry · esc back", []string{
			m.theme.errStyle.Render("usage read failed"),
			truncateRunes(st.err.Error(), maxInt(m.boxInteriorW()-2, 8)),
			m.theme.dim.Render("the storage card needs an admin key or a usage:read grant"),
		})
	}
	d := st.doc
	if d == nil {
		return m.boxed("storage", "", []string{m.theme.dim.Render("…")})
	}
	quotaLine := "none configured"
	if d.Quota != nil && d.Quota.Bytes > 0 {
		quotaLine = fmt.Sprintf("%s of %s", tuiBytes(d.Quota.Used), tuiBytes(d.Quota.Bytes))
		if d.Quota.Unreachable {
			quotaLine += " · UNREACHABLE (keep rules or pins protect everything deletable)"
		} else if d.Quota.OverSoft {
			quotaLine += " · over soft limit"
		}
	}
	sweepLine := "unknown"
	if d.NextSweep != nil {
		sweepLine = fmt.Sprintf("~%s local (daily %s, estimate)",
			strings.Replace(strings.Replace(d.NextSweep.At, "T", " ", 1), "Z", "", 1), d.NextSweep.Anchor)
	}
	ret := d.Retention
	override := "org default"
	if ret.Override {
		override = "project override (shorten-only)"
	}
	rows := [][2]string{
		{"project", m.cfg.Project},
		{"blobs", tuiBytes(d.BlobBytes) + m.theme.dim.Render(" (dedupe-aware, distinct hashes)")},
		{"pinned", tuiBytes(d.PinnedBlobBytes) + m.theme.dim.Render(" (counts toward quota)")},
		{"db, est.", tuiBytes(d.DBBytes) + m.theme.dim.Render(fmt.Sprintf(" (%s — row-proportional estimate)", d.DBBytesMethod))},
		{"rows", fmt.Sprintf("%d results · %d live attachments", d.ResultRows, d.AttachmentCount)},
		{"quota", quotaLine},
		{"retention", fmt.Sprintf("att %dd (large %dd) · raw %dd/%dd · rows +%dd · runs %dd",
			ret.AttachmentsDays, ret.AttachmentsLargeDays, ret.RawPassedDays, ret.RawFailedDays,
			ret.ResultGraceDays, ret.TestRunDays)},
		{"policy", override},
		{"next sweep", sweepLine},
	}
	var lines []string
	for _, r := range rows {
		lines = append(lines, "  "+m.theme.keyHint.Render(padRunes(r[0], 12))+" "+
			truncateRunes(r[1], maxInt(m.boxInteriorW()-18, 8)))
	}
	return m.boxed("storage · "+m.cfg.Project, "r refresh · esc back", lines)
}

// settingsPane (2.5c): the WEB settings IA's grouping — section list
// left, rows right (one box at narrow widths). Writable rows carry
// their action hint; the keybindings copy is help [?] (one source).
func (m *Model) settingsPane() string {
	st := m.set
	if st == nil {
		return m.boxed("settings", "", []string{m.theme.dim.Render("…")})
	}
	if st.picker {
		return m.settingsPickerBox()
	}
	// rows for the selected section
	keySet := "anonymous (no key)"
	if m.cfg.APIKey != "" {
		keySet = "set"
	}
	sectionRows := func() [][2]string {
		switch st.section {
		case 0: // Project · General
			grouping := firstNonEmpty(st.report.DefaultGroupBy, m.groupDefault, "…")
			if st.reportErr != "" {
				grouping = "unavailable — " + truncateRunes(st.reportErr, 40)
			}
			rows := [][2]string{
				{"default grouping", grouping},
				{"action", "set [↵] — the project's grouped-tree default (writes /report/settings)"},
			}
			if st.saving {
				rows = append(rows, [2]string{"saving", "…"})
			}
			if st.saveErr != "" {
				rows = append(rows, [2]string{"save error", truncateRunes(st.saveErr, 48)})
			}
			return rows
		case 1: // User · My preferences
			return [][2]string{
				{"theme", m.theme.Mode()},
				{"action", m.hint("cycle", "t") + " · :theme auto|light|dark"},
				{"page size", fmt.Sprintf("%d rows (startup --limit)", m.cfg.Limit)},
			}
		case 2: // Global · Runtime
			health := st.health
			if st.healthErr != "" {
				health = "unreachable — " + truncateRunes(st.healthErr, 40)
			}
			return [][2]string{
				{"server", m.cfg.Base},
				{"health", health},
				{"api key", keySet},
				{"version", "not exposed by the API (needs a /api/v1/version route)"},
			}
		default: // Client · TUI facts
			return [][2]string{
				{"project", m.cfg.Project},
				{"timeout", m.cfg.Timeout.String() + " per request"},
				{"state", stateSummary()},
				{"terminal", fmt.Sprintf("%d×%d", m.width, m.height)},
				{"keybindings", m.hint("help", "?")},
			}
		}
	}()
	// the right pane: the section's rows
	var rightLines []string
	for _, r := range sectionRows {
		rightLines = append(rightLines, "  "+m.theme.keyHint.Render(padRunes(r[0], 16))+" "+
			truncateRunes(r[1], maxInt(m.boxInteriorW()-22, 8)))
	}
	if !m.splitCapable() {
		return m.boxed("settings · "+settingsSections[st.section], "↑↓ sections · ↵ set · esc back", rightLines)
	}
	// wide: sections left, rows right
	lw := maxInt(m.width/4, 26)
	rw := m.width - (lw + 4) - 1 - 4
	var leftLines []string
	for i, s := range settingsSections {
		row := "  " + s
		if i == st.section {
			row = m.theme.accent.Render("❯ ") + m.theme.bold.Render(s)
			row = m.cursorRowWash(row, lw)
		}
		leftLines = append(leftLines, truncateStyled(m, row, lw))
	}
	paneH := maxInt(m.height-7, len(leftLines)+2)
	left := m.boxedWFill(lw, "settings", m.hint("sections", "↑↓"), leftLines, paneH)
	right := m.boxedWFill(rw, settingsSections[st.section], m.hint("set", "↵")+" · "+m.hint("refresh", "r"),
		rightLines, paneH)
	return lipgloss.JoinHorizontal(lipgloss.Top, left, " ", right)
}

// settingsPickerBox is the default-grouping picker (modal over the
// settings screen): apply writes /report/settings.
func (m *Model) settingsPickerBox() string {
	st := m.set
	var lines []string
	for i, t := range st.pickerTabs {
		label := t.Label
		if t.Key == firstNonEmpty(st.report.DefaultGroupBy, m.groupDefault) {
			label += " · current"
		}
		row := "  " + label
		if i == st.pickerCur {
			row = m.theme.accent.Render("❯ ") + m.theme.bold.Render(label)
			row = m.cursorRowWash(row, m.boxInteriorW())
		}
		lines = append(lines, truncateStyled(m, row, m.boxInteriorW()))
	}
	return m.boxed("default grouping", "↵ save · esc cancel", lines)
}

// stateSummary names the persistence file (empty when the path is
// unavailable).
func stateSummary() string {
	if p := statePath(); p != "" {
		return p + " — server/project/theme, never the key"
	}
	return "unavailable"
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
			// the key-hint law: label [k] next to the text (hint())
			var chips []string
			for i, f := range quickFilters {
				if i == m.filter {
					chips = append(chips, m.theme.accent.Render(m.hint(f.label, f.key)))
				} else {
					chips = append(chips, m.theme.dim.Render(f.label+"  "+f.key+" "))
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
		shown, loaded := len(m.filteredResults()), len(d.results)
		base := fmt.Sprintf("%d of %d results", shown, loaded)
		if shown != loaded {
			// the filter/search hides rows — say so (the '23 of 23' gap)
			base = fmt.Sprintf("%d shown of %d", shown, loaded)
		}
		if int64(loaded) < d.total {
			base += fmt.Sprintf(" · %d total", d.total)
		}
		return m.theme.dim.Render(base + " · " +
			m.hint(resultFilters[d.filter].label, resultFilters[d.filter].key))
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

// hint renders ONE key hint in the user's law shape: 'label [k]' —
// plain label, the key bracketed in the hint color. Every chip, pane
// title, and action hint composes from this (one shape everywhere).
func (m *Model) hint(label, key string) string {
	return label + " " + m.theme.keyHint.Render("["+key+"]")
}

// hints is the per-view context legend — ONE line at the bottom of
// EVERY view (the audit: only the runs list had one). Composed from
// hint() so the shape never drifts; truncated to the width.
func (m *Model) hints() string {
	if m.search.active != "" {
		return truncateRunes(strings.Join([]string{
			m.hint("next", "n"), m.hint("prev", "N"), m.hint("clear", "esc"), m.hint("commands", ":"),
		}, " "), m.width)
	}
	var legend string
	switch m.view {
	case viewWizardURL:
		legend = strings.Join([]string{m.hint("connect", "↵"), m.hint("quit", "esc")}, " ")
	case viewPicker:
		legend = strings.Join([]string{m.hint("filter", "/"), m.hint("select", "↵"), m.hint("retry", "r")}, " ")
	case viewRuns:
		legend = strings.Join([]string{
			m.hint("open", "↵"), m.hint("filter", "1-4"), m.hint("find", "/"),
			m.hint("web", "O"), m.hint("theme", "t"), m.hint("help", "?"), m.hint("quit", "q"),
		}, " ")
	case viewRunDetail:
		d := m.detail
		if d != nil && d.picker {
			legend = strings.Join([]string{m.hint("apply", "↵"), m.hint("cancel", "esc")}, " ")
		} else if d != nil && d.grouped {
			legend = strings.Join([]string{
				m.hint("expand", "↵"), m.hint("flat", "g"), m.hint("grouping", "G"),
				m.hint("refresh", "r"), m.hint("detail", "tab"), m.hint("back", "esc"),
			}, " ")
		} else {
			legend = strings.Join([]string{
				m.hint("open", "↵"), m.hint("filter", "1-5"), m.hint("tree", "g"),
				m.hint("list", "e"), m.hint("detail", "tab"), m.hint("back", "esc"),
			}, " ")
		}
	case viewResultDetail:
		legend = strings.Join([]string{
			m.hint("fold", "↵"), m.hint("attach", "o"), m.hint("fold all", "c/E"),
			m.hint("web", "O"), m.hint("retry", "r"), m.hint("back", "esc"),
		}, " ")
	case viewCases:
		legend = strings.Join([]string{m.hint("history", "↵"), m.hint("retry", "r"), m.hint("back", "esc")}, " ")
	case viewCaseDetail:
		legend = strings.Join([]string{m.hint("steps", "↵"), m.hint("retry", "r"), m.hint("back", "esc")}, " ")
	case viewSettings:
		legend = strings.Join([]string{
			m.hint("sections", "↑↓"), m.hint("set", "↵"), m.hint("theme", "t"),
			m.hint("help", "?"), m.hint("back", "esc"),
		}, " ")
	case viewAttachment:
		legend = strings.Join([]string{
			m.hint("edit", "e"), m.hint("web", "O"), m.hint("open with", "x"), m.hint("back", "esc"),
		}, " ")
	case viewDashboards:
		legend = strings.Join([]string{
			m.hint("open", "↵"), m.hint("refresh", "r"), m.hint("web", "O"), m.hint("back", "esc"),
		}, " ")
	case viewStorage:
		legend = strings.Join([]string{m.hint("refresh", "r"), m.hint("back", "esc")}, " ")
	default:
		legend = strings.Join([]string{m.hint("help", "?"), m.hint("quit", "q")}, " ")
	}
	return truncateRunes(legend, m.width)
}

// --- help ----------------------------------------------------------------------

// helpSection is one context group of the help overlay (and the
// settings copy): the single source of the keyboard map.
type helpSection struct {
	name  string
	pairs [][2]string
}

// helpSections is THE keyboard map, grouped by context — keyPairs()
// flattens it for the settings pane, the overlay renders the groups.
// One source: help can never drift from what the settings screen says.
func (m *Model) helpSections() []helpSection {
	return []helpSection{
		{"global", [][2]string{
			{"↑ k / ↓ j", "move (arrows AND vim keys — everywhere)"},
			{"b f pgup pgdn", "page up / down · ctrl+u/d half"},
			{"/", "search the current table (as you type)"},
			{"n / N", "next / previous match"},
			{"O", "open the current view's deep link in the browser"},
			{":", "commands — preview with descriptions"},
			{"t", "theme auto→dark→light"},
			{"?", "help (this overlay)"},
			{"mouse", "wheel scrolls · hover dims a column · click selects · header sorts"},
		}},
		{"lists (runs · cases)", [][2]string{
			{"↵ l", "open the selection"},
			{"1-4 / 1-5", "quick filters — the chips' label [k]"},
			{"r", "refresh"},
			{"esc q", "back / quit at the list"},
		}},
		{"run detail (the split view)", [][2]string{
			{"tab w", "switch list ↔ detail pane"},
			{"e", "toggle the results list (detail full width)"},
			{"g G", "grouped tree / grouping picker"},
			{"↵", "open (wide: focus detail · narrow: full screen)"},
			{"esc", "back one step (search → grouped → list)"},
		}},
		{"tree + steps", [][2]string{
			{"↵ space", "expand/collapse the node under the cursor"},
			{"o", "open attachment — the viewer is result-scoped: no global :attachments entry (attachments live on results)"},
			{"c E", "collapse / expand all steps"},
			{"r", "refresh (keeps the tree's place)"},
		}},
	}
}

// keyPairs flattens helpSections (the settings pane's copy + the
// legacy shape).
func (m *Model) keyPairs() [][2]string {
	var out [][2]string
	for _, s := range m.helpSections() {
		out = append(out, s.pairs...)
	}
	return out
}

// helpOverlay: the keyboard map grouped by context, in a bordered box
// CENTERED over the terminal (lipgloss.Place) — the frame's header
// stays put (the old append-below scrolled it away).
func (m *Model) helpOverlay() string {
	const keyW = 14
	row := func(key, action string) string {
		return "  " + m.theme.keyHint.Render(padRunes(key, keyW)) + " " + action
	}
	var lines []string
	for _, s := range m.helpSections() {
		lines = append(lines, "", m.theme.title.Render(s.name))
		for _, p := range s.pairs {
			lines = append(lines, row(p[0], p[1]))
		}
	}
	lines = append(lines, "", "  "+m.hint("close", "any key"))
	boxW := minInt(m.width-8, 58)
	box := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color(m.theme.pal.Accent)).
		Padding(0, 1).Width(boxW).
		Render(strings.Join(lines, "\n"))
	// centered over the terminal area below the header bar
	return lipgloss.Place(m.width, maxInt(m.height-1, boxHeight(box)), lipgloss.Center, lipgloss.Center, box)
}

// boxHeight counts a rendered box's line count.
func boxHeight(s string) int { return strings.Count(s, "\n") + 1 }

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

// isImage reports an image attachment by mime.
func isImage(att attMeta) bool {
	return strings.HasPrefix(strings.ToLower(att.ContentType), "image/")
}

// attWebURL is the attachment's DIRECT web link (4.2): the canonical
// result-scoped attachment endpoint on the API plane — the same URL
// the bytes stream from, always present on every attachment pane. A
// logged-in browser session (or anonymous-read server) serves it just
// like the SPA's own fetches; the link carries no key material.
func (m *Model) attWebURL(runID, resultID string, att attMeta) string {
	base := strings.TrimRight(m.cfg.Base, "/")
	if base == "" || att.ID == "" || m.fetch == nil {
		return ""
	}
	return base + m.fetch.attachmentPath(runID, resultID, att.ID)
}
