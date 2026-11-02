// render.go — the View: header bar, main pane (list / detail / message),
// live feed pane, status bar, help overlay. Also the message viewport's
// construction/resize and the time seam for tests.
package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

// timeNow is the clock seam (tests pin it for deterministic ages).
var timeNow = time.Now

// View renders one frame.
func (m *Model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	b.WriteString(m.headerBar())
	b.WriteByte('\n')
	main := m.mainPane()
	if m.width >= 100 && m.view == viewList {
		feed := m.feedPane(m.height - 3)
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, main, strings.Repeat(" ", 1), feed))
	} else {
		b.WriteString(main)
	}
	b.WriteByte('\n')
	b.WriteString(m.statusBar())
	if m.help {
		b.WriteString("\n" + m.helpOverlay())
	}
	return b.String()
}

// headerBar: brand + project@server + theme + connection — tiered so it
// never exceeds the terminal width (project needs 44 cols, the server
// URL 70, the theme label 60; below that each drops).
func (m *Model) headerBar() string {
	left := m.theme.title.Render("Testorama")
	if m.width >= 44 {
		left += m.theme.dim.Render(" · ") + m.theme.accent.Render(truncateRunes(m.cfg.Project, maxInt(m.width/4, 6)))
	}
	if m.width >= 70 {
		left += m.theme.dim.Render(" @ " + truncateRunes(m.cfg.Base, 30))
	}
	right := m.connDot() + m.theme.dim.Render(" "+truncateRunes(m.sseStat, maxInt(m.width/3, 6)))
	if m.width >= 60 {
		right += m.theme.dim.Render(" · theme " + m.theme.Mode())
	}
	return m.padLine(left, right)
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

// statusBar: filter chips + counts + key hints (+ error/loading lines) —
// tiered: full chips ≥ 96, the active chip ≥ 56, hints shrink ≥ 34.
func (m *Model) statusBar() string {
	var hints string
	switch m.view {
	case viewList:
		switch {
		case m.width >= 96:
			hints = "↑/j down · enter open · 1-4 filter · t theme · r refresh · ? help · q quit"
		case m.width >= 56:
			hints = "enter open · 1-4 filter · ? help · q quit"
		default:
			hints = "? help · q quit"
		}
	case viewDetail:
		if m.width >= 70 {
			hints = "↑/j down · enter message · esc back · ? help · q quit"
		} else {
			hints = "enter message · esc back · q quit"
		}
	default:
		hints = "↑↓ scroll · esc back · q quit"
	}
	right := m.theme.keyHint.Render(hints)
	left := ""
	if m.view == viewList {
		if m.width >= 96 {
			var chips []string
			for i, f := range quickFilters {
				if i == m.filter {
					chips = append(chips, m.theme.accent.Render(fmt.Sprintf("[%s] %s", f.key, f.label)))
				} else {
					chips = append(chips, m.theme.dim.Render(fmt.Sprintf(" %s  %s", f.key, f.label)))
				}
			}
			left = strings.Join(chips, " ")
		} else {
			left = m.theme.accent.Render("filter: " + quickFilters[m.filter].label)
		}
	} else if m.view == viewDetail && m.detail != nil {
		left = m.theme.dim.Render(fmt.Sprintf("%d of %d failing results",
			len(m.detail.failures), m.detail.total))
	}
	line := m.padLine(left, right)
	if m.loadErr != "" {
		msg := m.theme.errStyle.Render(truncateRunes(m.loadErr, maxInt(m.width-12, 10)))
		line += "\n" + msg
	}
	if m.loading {
		line += "\n" + m.theme.dim.Render("loading…")
	}
	return line
}

// padLine puts left and right on one line padded to the terminal width;
// when even the pieces cannot fit, the right side drops and the left
// truncates (a hard width law: rendered lines never wrap).
func (m *Model) padLine(left, right string) string {
	if lipgloss.Width(left)+lipgloss.Width(right)+1 > m.width {
		if lipgloss.Width(left) < m.width-2 {
			right = truncateRunes(right, maxInt(m.width-lipgloss.Width(left)-1, 0))
		} else {
			right = ""
		}
		if lipgloss.Width(left)+lipgloss.Width(right)+1 > m.width {
			// truncateRunes on styled strings is rune-lossy for escapes; the
			// tiered builders make this path unreachable in practice — the
			// guard only clamps pathological widths.
			over := lipgloss.Width(left) + lipgloss.Width(right) + 1 - m.width
			if over > 0 && over < len(left) {
				left = left[:len(left)-over]
			}
		}
	}
	gap := m.width - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return left + strings.Repeat(" ", gap) + right
}

// mainPane renders the current view pane to the full main area.
func (m *Model) mainPane() string {
	switch m.view {
	case viewDetail:
		if m.detail == nil {
			return m.theme.dim.Render("no testrun selected")
		}
		return m.detailPane()
	case viewMessage:
		if m.msg == nil {
			return m.theme.dim.Render("no result selected")
		}
		return m.messagePane()
	default:
		if len(m.runs) == 0 && m.loadErr == "" && !m.loading {
			return m.theme.dim.Render("no testruns yet — upload results or check the project id")
		}
		return m.table.View()
	}
}

// detailPane: run header facts + failures table.
func (m *Model) detailPane() string {
	d := m.detail
	r := d.run
	if r.ID == "" { // still fetching
		return m.theme.dim.Render("loading testrun " + d.id + "…")
	}
	var b strings.Builder
	name := truncateRunes(r.Name(), maxInt(m.tableWidth()-4, 12))
	b.WriteString(m.theme.title.Render(name))
	b.WriteString(m.theme.dim.Render("  " + r.ID + "\n"))
	chips := m.theme.VerdictChip(r.Verdict) + " " + m.theme.LifecycleChip(r.Lifecycle)
	if r.FinishReason != "" {
		chips += " " + m.theme.dim.Render(r.FinishReason)
	}
	b.WriteString(chips)
	b.WriteString("\n")
	// Counters line with the known/new split.
	c := r.Counters
	counts := fmt.Sprintf("✓ %d  ✗ %d  ✱ %d  ↷ %d  = %d  flaky %d",
		c.Passed, c.Failed, c.Broken, c.Skipped, c.Total, c.Flaky)
	b.WriteString(m.countersLine(counts, c))
	b.WriteString("\n")
	known := fmt.Sprintf("fails: known %d · new %d", c.KnownFails, c.NewFails)
	if r.KnownFailsResolvedSince > 0 {
		known += m.theme.dim.Render(fmt.Sprintf(" · %d known resolved since finish", r.KnownFailsResolvedSince))
	}
	b.WriteString(m.theme.dim.Render(known))
	b.WriteString("\n")
	b.WriteString(m.theme.dim.Render(fmt.Sprintf("created %s · started %s · finished %s · duration %s",
		fmtAgo(r.CreatedAt), fmtAgo(r.StartedAt), fmtAgo(r.FinishedAt),
		fmtDur(runDuration(r.RunRow, timeNow())))))
	b.WriteString("\n")
	if line := m.executorLine(r); line != "" {
		b.WriteString(m.theme.dim.Render(line))
		b.WriteString("\n")
	}
	b.WriteString("\n")
	b.WriteString(m.theme.subtle.Render("failures (failed | broken)"))
	b.WriteString("\n")
	if len(d.failures) == 0 {
		b.WriteString(m.theme.passed.Render("none — no failing results"))
	} else {
		b.WriteString(d.table.View())
	}
	return b.String()
}

// countersLine colors the symbols by status token and appends the split.
func (m *Model) countersLine(s string, c Counts) string {
	// s is preformatted; recolor piecewise.
	parts := strings.Split(s, "  ")
	out := make([]string, 0, len(parts)+1)
	styleFor := func(i int) lipgloss.Style {
		switch i {
		case 0:
			return m.theme.passed
		case 1:
			return m.theme.failed
		case 2:
			return m.theme.broken
		default:
			return m.theme.skipped
		}
	}
	for i, p := range parts {
		if i < 4 {
			out = append(out, styleFor(i).Render(p))
		} else {
			out = append(out, m.theme.dim.Render(p))
		}
	}
	return strings.Join(out, "  ")
}

// executorLine renders the executor provenance stored as testrun
// properties (executor.type/name, build.name/url — the keys
// executor.json and `testo run` write).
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

// feedPane renders the live arrival feed (fixed width, right side).
func (m *Model) feedPane(height int) string {
	head := m.theme.subtle.Render("live feed")
	lines := []string{head}
	n := height - 1
	for _, l := range m.feed {
		if n <= 0 {
			break
		}
		ts := m.theme.dim.Render(fmtClock(l.at.UnixMilli()))
		icon := m.theme.FeedColor(l.color).Render(l.icon)
		text := truncateRunes(l.text, feedPaneWidth-12)
		lines = append(lines, fmt.Sprintf("%s %s %s", ts, icon, text))
		n--
	}
	for ; n > 0; n-- {
		lines = append(lines, strings.Repeat(" ", 1))
	}
	pane := lipgloss.NewStyle().Width(feedPaneWidth).
		BorderLeft(true).BorderStyle(lipgloss.ThickBorder()).
		BorderLeftForeground(lipgloss.Color(m.theme.pal.Dim))
	return pane.Render(strings.Join(lines, "\n"))
}

// helpOverlay: the full keyboard map in a box.
func (m *Model) helpOverlay() string {
	pairs := [][2]string{
		{"j / ↓ / k / ↑", "move"},
		{"g / G", "top / bottom"},
		{"enter / l", "open (list → run, run → message)"},
		{"esc / h", "back"},
		{"1-4", "filter all/failed/unstable/live"},
		{"r", "refresh"},
		{"t", "theme auto→dark→light"},
		{"?", "help"},
		{"q", "quit (list) · back (detail/message)"},
		{"ctrl+c", "quit"},
	}
	w := 0
	for _, p := range pairs {
		if len(p[0]) > w {
			w = len(p[0])
		}
	}
	var lines []string
	for _, p := range pairs {
		lines = append(lines, "  "+m.theme.keyHint.Render(padRunes(p[0], w))+"  "+p[1])
	}
	box := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color(m.theme.pal.Accent)).
		Padding(1, 2).Width(minInt(m.width-4, 56))
	return box.Render(strings.Join(lines, "\n"))
}

// --- message pane -----------------------------------------------------------

// messageBox is the inner width/height for the message viewport.
func (m *Model) messageBox() (int, int) {
	w := maxInt(m.width-6, 20)
	h := maxInt(m.height-8, 3)
	return w, h
}

func newMessageState(r ResultRow, w, h int) *messageState {
	vp := viewport.New(w, h)
	title := r.FullName
	if title == "" {
		title = r.Name
	}
	body := title + "\n" + strings.Repeat("─", minInt(w, 60)) + "\n\n"
	if r.Message != "" {
		body += r.Message
	} else {
		body += "(no message recorded)"
	}
	vp.SetContent(body)
	return &messageState{result: r, vp: vp}
}

func (m *Model) messagePane() string {
	vp := m.msg.vp
	title := m.theme.title.Render(truncateRunes(resultName(m.msg.result), maxInt(m.width-6, 12)))
	return title + "\n" + vp.View() + "\n" + m.theme.dim.Render(
		fmt.Sprintf("%3.f%%", vp.ScrollPercent())+" · esc back")
}

func (m *Model) resizeMessage() {
	if m.msg == nil {
		return
	}
	w, h := m.messageBox()
	m.msg.vp.Width, m.msg.vp.Height = w, h
}
