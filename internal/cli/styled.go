//go:build !nostyle

// styled.go — the charm overlay for the DEFAULT build (openspec
// add-thin-client): Lip Gloss styles + the Bubbles spinner/table, wired
// as the UI's styleBackend. Building with `-tags nostyle` excludes this
// file entirely, dropping every charm package from the binary — the
// plain core (ui.go) then renders everything, byte-identical to the
// non-TTY path of this build (the parity law: styled output degrades to
// exactly these bytes on pipes, NO_COLOR and TERM=dumb).
package cli

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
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

// lipglossBackend is the styled renderer: one Lip Gloss renderer over
// the UI's writer, colors forced off when the writer is not a color
// capable TTY (identity styles then pass text through unchanged).
type lipglossBackend struct {
	styledFlag bool
	rend       *lipgloss.Renderer

	// styles (all no-ops color-wise when !styled: the renderer's profile
	// is forced to Ascii, so Render returns plain text)
	headerStyle    lipgloss.Style
	metaStyle      lipgloss.Style
	accentStyle    lipgloss.Style
	boldStyle      lipgloss.Style
	tableHeadStyle lipgloss.Style
}

// newStyleBackend builds the default-build backend: styled when w is a
// terminal with colors enabled (no NO_COLOR, TERM != dumb — the same
// gate the logging pretty handler uses, so logs and command output
// degrade together).
func newStyleBackend(w io.Writer) styleBackend {
	styled := colorGate(w) && terminal(w)
	rend := lipgloss.NewRenderer(w)
	if !styled {
		rend.SetColorProfile(0) // termenv.Ascii: force plain everywhere
	}
	b := &lipglossBackend{styledFlag: styled, rend: rend}
	if styled {
		b.headerStyle = rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colText))
		b.metaStyle = rend.NewStyle().Foreground(lipgloss.Color(colDim))
		b.accentStyle = rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colAccent))
		b.boldStyle = rend.NewStyle().Bold(true)
		b.tableHeadStyle = rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colAccent))
	} else {
		// Identity styles: plain output must be byte-identical with or
		// without NO_COLOR — and lipgloss still emits bold/underline
		// escapes even under the Ascii color profile, so the plain path
		// uses zero-attribute styles (Render is a passthrough).
		b.headerStyle = rend.NewStyle()
		b.metaStyle = rend.NewStyle()
		b.accentStyle = rend.NewStyle()
		b.boldStyle = rend.NewStyle()
		b.tableHeadStyle = rend.NewStyle()
	}
	return b
}

// terminal reports whether w is an actual terminal (the colorGate in
// ui.go already cleared NO_COLOR and TERM=dumb).
func terminal(w io.Writer) bool {
	f, ok := w.(interface{ Fd() uintptr })
	if !ok {
		return false
	}
	return isatty.IsTerminal(f.Fd())
}

func (b *lipglossBackend) styled() bool { return b.styledFlag }

func (b *lipglossBackend) header(title string) string {
	if !b.styledFlag {
		return title
	}
	return b.headerStyle.Render(title)
}

func (b *lipglossBackend) meta(s string) string {
	if !b.styledFlag {
		return s
	}
	return b.metaStyle.Render(s)
}

func (b *lipglossBackend) accent(s string) string {
	if !b.styledFlag {
		return s
	}
	return b.accentStyle.Render(s)
}

func (b *lipglossBackend) bold(s string) string {
	if !b.styledFlag {
		return s
	}
	return b.boldStyle.Render(s)
}

func (b *lipglossBackend) status(s string) string {
	if !b.styledFlag {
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
	return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(c)).Render(s)
}

func (b *lipglossBackend) marker(level string) string {
	if !b.styledFlag {
		if level == "OK" {
			return "OK  "
		}
		return level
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
	return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(c)).Render(level)
}

func (b *lipglossBackend) fail(s string) string {
	if !b.styledFlag {
		return s
	}
	return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colFailed)).Render(s)
}

func (b *lipglossBackend) warn(s string) string {
	if !b.styledFlag {
		return s
	}
	return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colBroken)).Render(s)
}

func (b *lipglossBackend) good(s string) string {
	if !b.styledFlag {
		return s
	}
	return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colPassed)).Render(s)
}

func (b *lipglossBackend) countsLine(c Counts) string {
	cell := func(sym, color string, n int64) string {
		if n == 0 {
			return b.rend.NewStyle().Foreground(lipgloss.Color(colSkipped)).Render(fmt.Sprintf("%s 0", sym))
		}
		return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(color)).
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
	out := strings.Join(parts, "  ") + b.rend.NewStyle().Foreground(lipgloss.Color(colDim)).
		Render(fmt.Sprintf("  = %d  flaky %d", c.Total, c.Flaky))
	return out
}

func (b *lipglossBackend) table(w io.Writer, headers []string, rows [][]string) {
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
	styles.Header = b.tableHeadStyle.Padding(0, 1).BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).BorderBottomForeground(lipgloss.Color(colAccent))
	styles.Selected = styles.Cell // no cursor highlight: static listing
	styles.Cell = styles.Cell.Padding(0, 1)
	m.SetStyles(styles)
	fmt.Fprintln(w, m.View())
}

func sumWidths(ws []int) int {
	n := 0
	for _, w := range ws {
		n += w + 2
	}
	return n
}

func (b *lipglossBackend) errorPrefix(cmd string) string {
	if !b.styledFlag {
		return cmd + ":"
	}
	return b.rend.NewStyle().Bold(true).Foreground(lipgloss.Color(colFailed)).Render(cmd + ":")
}

// spinnerLoop animates the Bubbles Dot spinner in front of label: frames
// advance on their own ticker (TickMsg with zero ID/tag passes the
// model's guards, so no Bubble Tea runtime is needed — this is a plain
// CLI and the full runtime stays reserved for the TUI dashboard change).
// Stop serializes its final overwrite against the caller via stopMu.
func (b *lipglossBackend) spinnerLoop(w io.Writer, label string, done <-chan struct{}, stopMu *sync.Mutex) {
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = b.rend.NewStyle().Foreground(lipgloss.Color(colAccent))
	fps := 100 * time.Millisecond
	if sp.Spinner.FPS > 0 {
		fps = sp.Spinner.FPS
	}
	fmt.Fprintf(w, "\r%s %s", sp.View(), label)
	for {
		time.Sleep(fps)
		select {
		case <-done:
			return
		default:
		}
		sp, _ = sp.Update(spinner.TickMsg{Time: time.Now()})
		stopMu.Lock()
		fmt.Fprintf(w, "\r%s %s", sp.View(), label)
		stopMu.Unlock()
	}
}
