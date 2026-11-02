// Package cli renders Testorama's terminal output (change add-cli-logging):
// one status palette from DESIGN.md, styled rendering on color-capable TTYs
// (Lip Gloss styles + Bubbles spinner/table), and byte-identical PLAIN
// rendering everywhere else. Degradation rules (spec: output discipline):
//
//   - styled only when the writer is a terminal AND NO_COLOR is unset AND
//     TERM != dumb — anything else (pipes, files, CI) gets the plain path;
//   - plain output contains no ANSI escapes and no box drawing: aligned
//     columns separated by two spaces, so CI logs stay greppable and
//     NO_COLOR output is byte-identical to piped output;
//   - --json paths never go through this package's decoration.
//
// The palette mirrors DESIGN.md's status tokens (statuses stay
// "Allure-true"; brand accents use the tor-teal/spring ramp): passed is
// spring, failed red, broken amber, skipped gray, unknown violet.
package cli

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/lipgloss"
	"github.com/mattn/go-isatty"
)

// Status palette tokens (DESIGN.md; hex approximations of the layer-1
// status ramps for ANSI terminals).
const (
	colPassed  = "#1FA96C" // tor-spring-600
	colFailed  = "#E5484D" // status red
	colBroken  = "#FFB224" // status amber
	colSkipped = "#8B8D98" // neutral gray
	colUnknown = "#8E4EC6" // status violet
	colAccent  = "#046C73" // tor-teal-600 (brand)
	colDim     = "#8B8D98" // secondary text
	colText    = "#E6E8EB" // primary text
)

// Counts is the CLI-side mirror of the API counters object (spec 01
// vocabulary); cmd converts its wire structs into this.
type Counts struct {
	Passed, Failed, Broken, Skipped, Unknown, Total, Flaky int64
}

// UI renders one command's output. Construct with New; zero values are
// not usable.
type UI struct {
	w      io.Writer
	styled bool
	rend   *lipgloss.Renderer

	// styles (all no-ops color-wise when !styled: the renderer's profile
	// is forced to Ascii, so Render returns plain text)
	header    lipgloss.Style
	meta      lipgloss.Style
	accent    lipgloss.Style
	bold      lipgloss.Style
	tableHead lipgloss.Style
	border    lipgloss.Style
}

// New builds a UI over w. Styled output requires w to be a terminal with
// colors enabled (no NO_COLOR, TERM != dumb).
func New(w io.Writer) *UI {
	styled := colorEnabled(w)
	rend := lipgloss.NewRenderer(w)
	if !styled {
		rend.SetColorProfile(0) // termenv.Ascii: force plain everywhere
	}
	u := &UI{w: w, styled: styled, rend: rend}
	if styled {
		u.header = rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colText))
		u.meta = rend.NewStyle().Foreground(lipgloss.Color(colDim))
		u.accent = rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colAccent))
		u.bold = rend.NewStyle().Bold(true)
		u.tableHead = rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colAccent))
		u.border = rend.NewStyle().Foreground(lipgloss.Color(colSkipped))
	} else {
		// Identity styles: plain output must be byte-identical with or
		// without NO_COLOR — and lipgloss still emits bold/underline
		// escapes even under the Ascii color profile, so the plain path
		// uses zero-attribute styles (Render is a passthrough).
		u.header = rend.NewStyle()
		u.meta = rend.NewStyle()
		u.accent = rend.NewStyle()
		u.bold = rend.NewStyle()
		u.tableHead = rend.NewStyle()
		u.border = rend.NewStyle()
	}
	return u
}

// colorEnabled reports whether w should receive styled output: a terminal,
// no NO_COLOR, not TERM=dumb (the same gate the logging pretty handler
// uses, so logs and command output degrade together).
func colorEnabled(w io.Writer) bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	f, ok := w.(interface{ Fd() uintptr })
	if !ok {
		return false
	}
	return isatty.IsTerminal(f.Fd())
}

// Styled reports whether the styled path is active.
func (u *UI) Styled() bool { return u.styled }

// Writer exposes the underlying writer.
func (u *UI) Writer() io.Writer { return u.w }

// Line prints one plain line (styled callers should wrap pieces in the
// *Style helpers first).
func (u *UI) Line(format string, a ...any) {
	fmt.Fprintf(u.w, format+"\n", a...)
}

// Header prints a bold section header; sub rides along dim.
func (u *UI) Header(title, sub string) {
	if sub != "" {
		if u.styled {
			u.Line("%s %s", u.header.Render(title), u.meta.Render(sub))
		} else {
			u.Line("%s — %s", title, sub)
		}
		return
	}
	u.Line("%s", u.header.Render(title))
}

// Meta prints a dim metadata line.
func (u *UI) Meta(format string, a ...any) {
	u.Line("%s", u.meta.Render(fmt.Sprintf(format, a...)))
}

// Status colors one status word (result status, verdict, or lifecycle).
func (u *UI) Status(s string) string {
	if !u.styled {
		return s
	}
	var c string
	switch strings.ToLower(s) {
	case "passed", "ok", "explicit":
		c = colPassed
	case "failed", "fail":
		c = colFailed
	case "broken":
		c = colBroken
	case "skipped":
		c = colSkipped
	case "unknown":
		c = colUnknown
	case "live":
		c = colAccent
	default: // finished, closed, …
		c = colText
	}
	return u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(c)).Render(s)
}

// Marker renders an OK/WARN/FAIL marker (doctor-style lines).
func (u *UI) Marker(level string) string {
	if !u.styled {
		switch level {
		case "OK":
			return "OK  "
		default:
			return level // WARN / FAIL are already 4 chars
		}
	}
	var c string
	switch level {
	case "OK":
		c = colPassed
	case "WARN":
		c = colBroken
	default:
		c = colFailed
	}
	return u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(c)).Render(level)
}

// Dim dims a fragment (ids, paths, timestamps) in composed lines.
func (u *UI) Dim(s string) string { return u.meta.Render(s) }

// Fail renders a fragment in the failed color, Warn in amber, Good in
// spring — for words that must stay literal (log level tokens like
// ERROR/WARN keep their spelling; only the color changes).
func (u *UI) Fail(s string) string {
	return u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colFailed)).Render(s)
}

func (u *UI) Warn(s string) string {
	return u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colBroken)).Render(s)
}

func (u *UI) Good(s string) string {
	return u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colPassed)).Render(s)
}

// Accent emphasizes a fragment (testRun ids, refs) in composed lines.
func (u *UI) Accent(s string) string { return u.accent.Render(s) }

// Bold emphasizes a fragment.
func (u *UI) Bold(s string) string { return u.bold.Render(s) }

// CountsLine renders the counters line: colored per-status counts plus
// total and flaky, e.g. "✓ 12  ✗ 1  ✱ 3  ↷ 2  · 0  = 18  flaky 1".
// Plain mode renders the greppable "passed=12 failed=1 …" form.
func (u *UI) CountsLine(c Counts) string {
	if !u.styled {
		return fmt.Sprintf("passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d",
			c.Passed, c.Failed, c.Broken, c.Skipped, c.Unknown, c.Total, c.Flaky)
	}
	cell := func(sym, color string, n int64) string {
		if n == 0 {
			return u.rend.NewStyle().Foreground(lipgloss.Color(colSkipped)).Render(fmt.Sprintf("%s 0", sym))
		}
		return u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(color)).
			Render(fmt.Sprintf("%s %d", sym, n))
	}
	parts := []string{
		cell("✓", colPassed, c.Passed),
		cell("✗", colFailed, c.Failed),
		cell("✱", colBroken, c.Broken),
		cell("↷", colSkipped, c.Skipped),
	}
	if c.Unknown > 0 {
		parts = append(parts, cell("?", colUnknown, c.Unknown))
	}
	out := strings.Join(parts, "  ") + u.rend.NewStyle().Foreground(lipgloss.Color(colDim)).
		Render(fmt.Sprintf("  = %d  flaky %d", c.Total, c.Flaky))
	return out
}

// Table renders headers/rows: a bordered table with a styled header row on
// TTYs, aligned two-space-separated columns otherwise. Cell values are
// pre-rendered strings (callers may pre-color status words via Status).
func (u *UI) Table(headers []string, rows [][]string) {
	if len(rows) == 0 {
		u.Meta("(no rows)")
		return
	}
	if !u.styled {
		u.tablePlain(headers, rows)
		return
	}
	u.tableCharm(headers, rows)
}

func (u *UI) tablePlain(headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, r := range rows {
		for i, c := range r {
			if i < len(widths) && len(c) > widths[i] {
				widths[i] = len(c)
			}
		}
	}
	emit := func(cells []string) {
		var b strings.Builder
		for i, c := range cells {
			if i == len(cells)-1 {
				b.WriteString(c) // last column: no trailing pad
				break
			}
			b.WriteString(c)
			b.WriteString(strings.Repeat(" ", widths[i]-len(c)+2))
		}
		u.Line("%s", b.String())
	}
	emit(headers)
	sep := make([]string, len(headers))
	for i, h := range headers {
		sep[i] = strings.Repeat("-", len(h))
	}
	emit(sep)
	for _, r := range rows {
		emit(r)
	}
}

func (u *UI) tableCharm(headers []string, rows [][]string) {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = lipgloss.Width(h)
	}
	for _, r := range rows {
		for i, c := range r {
			if i < len(widths) {
				if w := lipgloss.Width(c); w > widths[i] {
					widths[i] = w
				}
			}
		}
	}
	cols := make([]table.Column, len(headers))
	for i, h := range headers {
		cols[i] = table.Column{Title: h, Width: widths[i] + 2}
	}
	trows := make([]table.Row, len(rows))
	for i, r := range rows {
		trows[i] = table.Row(r)
	}
	m := table.New(table.WithColumns(cols), table.WithRows(trows),
		table.WithHeight(len(trows)), table.WithWidth(sumWidths(widths)))
	styles := table.DefaultStyles()
	styles.Header = u.tableHead.Padding(0, 1).BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).BorderBottomForeground(lipgloss.Color(colAccent))
	styles.Selected = styles.Cell // no cursor highlight: static listing
	styles.Cell = styles.Cell.Padding(0, 1)
	m.SetStyles(styles)
	u.Line("%s", m.View())
}

func sumWidths(ws []int) int {
	n := 0
	for _, w := range ws {
		n += w + 2
	}
	return n
}

// ErrorLine prints a command error: the message prefixed by the command
// name, red when styled, plain otherwise (stderr-flavored but written to
// the UI's writer so tests capture it).
func (u *UI) ErrorLine(cmd, msg string) {
	if u.styled {
		u.Line("%s %s", u.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colFailed)).Render(cmd+":"), msg)
		return
	}
	u.Line("%s: %s", cmd, msg)
}
