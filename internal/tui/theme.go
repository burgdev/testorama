// theme.go — the TUI's visual language (openspec add-tui-dashboard): the
// SAME status-palette tokens as the CLI (internal/cli/styled.go, DESIGN.md
// layer-1 ramps) and the web UI, one Lip Gloss renderer, three modes
// (auto | light | dark). Degradation is renderer-driven: NO_COLOR,
// TERM=dumb and pipes force the Ascii color profile, and every style then
// renders plain text (the same law the CLI obeys — styled output degrades
// to exactly the plain bytes).
package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Palette is one theme's tokens: the shared status colors plus the
// chrome (accent, dim, text). Dark mirrors internal/cli/styled.go; light
// is the same hues stepped darker for a light terminal background.
type Palette struct {
	Passed  string
	Failed  string
	Broken  string
	Skipped string
	Unknown string
	Accent  string
	Dim     string
	Text    string
	BG      string // page background (chips use it; the alt screen paints it)
}

var darkPalette = Palette{
	Passed:  "#1FA96C", // tor-spring-600
	Failed:  "#E5484D", // status red
	Broken:  "#FFB224", // status amber
	Skipped: "#8B8D98", // neutral gray
	Unknown: "#8E4EC6", // status violet
	Accent:  "#046C73", // tor-teal-600 (brand)
	Dim:     "#8B8D98", // secondary text
	Text:    "#E6E8EB", // primary text
	BG:      "#101318", // layer-0 page background
}

var lightPalette = Palette{
	Passed:  "#0E7A4C",
	Failed:  "#CB2B31",
	Broken:  "#9A6700",
	Skipped: "#57606A",
	Unknown: "#6F42C1",
	Accent:  "#045A60",
	Dim:     "#57606A",
	Text:    "#1F2328",
	BG:      "#FFFFFF",
}

// Theme holds the resolved palette + renderer and the cached styles.
// mode is the USER choice (auto|light|dark); dark is the resolved
// background flag (auto asks the renderer, light/dark are pinned).
type Theme struct {
	mode  string // auto | light | dark
	dark  bool
	pal   Palette
	rend  *lipgloss.Renderer
	plain bool // renderer profile is Ascii (no color output at all)

	// chrome styles
	title    lipgloss.Style
	subtle   lipgloss.Style
	keyHint  lipgloss.Style
	errStyle lipgloss.Style
	bar      lipgloss.Style // status/header bar background

	// chips: solid status badges (verdict, lifecycle, counters)
	chipPassed   lipgloss.Style
	chipFailed   lipgloss.Style
	chipUnstable lipgloss.Style
	chipLive     lipgloss.Style
	chipPlain    lipgloss.Style

	// text colors (table cells, feed lines)
	passed  lipgloss.Style
	failed  lipgloss.Style
	broken  lipgloss.Style
	skipped lipgloss.Style
	unknown lipgloss.Style
	accent  lipgloss.Style
	dim     lipgloss.Style
	bold    lipgloss.Style
}

// NewTheme resolves one theme mode over the renderer. mode auto asks the
// renderer's background detection (OSC 11 on supporting terminals, dark
// otherwise); light/dark are pinned. Rebuilding on `t` is cheap.
func NewTheme(mode string, rend *lipgloss.Renderer) *Theme {
	if mode != "light" && mode != "dark" {
		mode = "auto"
	}
	t := &Theme{mode: mode, rend: rend}
	t.rebuild()
	return t
}

func (t *Theme) rebuild() {
	t.dark = t.mode == "dark"
	if t.mode == "auto" {
		t.dark = t.rend.HasDarkBackground()
	}
	t.pal = darkPalette
	t.plain = t.rend.ColorProfile() == profileAscii
	if !t.dark {
		t.pal = lightPalette
	}
	p := t.pal
	nr := t.rend.NewStyle
	t.title = nr().Bold(true).Foreground(lipgloss.Color(p.Text))
	t.subtle = nr().Foreground(lipgloss.Color(p.Dim))
	t.keyHint = nr().Foreground(lipgloss.Color(p.Accent))
	t.errStyle = nr().Bold(true).Foreground(lipgloss.Color(p.Failed))
	t.bar = nr().Background(lipgloss.Color(p.BG))

	// Chips: inverse badges — colored background, page-background text;
	// under the Ascii profile they render as plain padded words.
	chip := func(c string) lipgloss.Style {
		return nr().Bold(true).Padding(0, 1).Background(lipgloss.Color(c)).
			Foreground(lipgloss.Color(p.BG))
	}
	t.chipPassed = chip(p.Passed)
	t.chipFailed = chip(p.Failed)
	t.chipUnstable = chip(p.Broken)
	t.chipLive = chip(p.Accent)
	t.chipPlain = nr().Bold(true).Padding(0, 1).
		Foreground(lipgloss.Color(p.Dim))

	tx := func(c string) lipgloss.Style { return nr().Bold(true).Foreground(lipgloss.Color(c)) }
	t.passed = tx(p.Passed)
	t.failed = tx(p.Failed)
	t.broken = tx(p.Broken)
	t.skipped = nr().Foreground(lipgloss.Color(p.Skipped))
	t.unknown = tx(p.Unknown)
	t.accent = tx(p.Accent)
	t.dim = nr().Foreground(lipgloss.Color(p.Dim))
	t.bold = nr().Bold(true)
}

// Cycle rotates auto → dark → light → auto and rebuilds.
func (t *Theme) Cycle() {
	switch t.mode {
	case "auto":
		t.mode = "dark"
	case "dark":
		t.mode = "light"
	default:
		t.mode = "auto"
	}
	t.rebuild()
}

// Mode is the current user-selected mode (auto | light | dark).
func (t *Theme) Mode() string { return t.mode }

// Plain reports whether the renderer is colorless (Ascii profile) — the
// view then keeps layout (padding, borders) but skips color-only flair.
func (t *Theme) Plain() bool { return t.plain }

// VerdictChip renders one verdict as a chip: failed (red), unstable
// (amber — every fail links to an open defect), passed (green),
// no-results (NEUTRAL — the run uploaded nothing, audit C1/
// fix-honest-verdicts: an empty run must never read green; the chip
// is the plain dim badge, no status hue anywhere).
func (t *Theme) VerdictChip(verdict string) string {
	switch strings.ToLower(verdict) {
	case "passed":
		return t.chipPassed.Render("passed")
	case "unstable":
		return t.chipUnstable.Render("unstable")
	case "failed":
		return t.chipFailed.Render("failed")
	case "no-results":
		return t.chipPlain.Render("no results")
	case "":
		return t.chipPlain.Render("—")
	default:
		return t.chipPlain.Render(verdict)
	}
}

// LifecycleChip renders lifecycle: live / uploading (accent),
// finished/closed (dim). `uploading` is the lease-handshake word (openspec
// add-upload-lease): a live run under a warm upload lease — same accent,
// the honest word.
func (t *Theme) LifecycleChip(lifecycle string) string {
	switch strings.ToLower(lifecycle) {
	case "live", "uploading":
		return t.chipLive.Render(lifecycle)
	case "":
		return t.chipPlain.Render("—")
	default:
		return t.chipPlain.Render(lifecycle)
	}
}

// Status renders a result status word in its token color.
func (t *Theme) Status(s string) string {
	switch strings.ToLower(s) {
	case "passed":
		return t.passed.Render(s)
	case "failed":
		return t.failed.Render(s)
	case "broken":
		return t.broken.Render(s)
	case "skipped":
		return t.skipped.Render(s)
	case "unknown":
		return t.unknown.Render(s)
	default:
		return s
	}
}

// VerdictColor renders a verdict word in its token color (no chip).
// no-results rides the dim token — neutral by law (fix-honest-verdicts:
// an empty finished run is an observation, never a status hue).
func (t *Theme) VerdictColor(s string) string {
	switch strings.ToLower(s) {
	case "passed":
		return t.passed.Render(s)
	case "unstable":
		return t.broken.Render(s)
	case "failed":
		return t.failed.Render(s)
	case "no-results", "no results":
		return t.dim.Render(s)
	default:
		return s
	}
}

// profileAscii is termenv.Ascii — spelled numerically so this package
// never imports termenv directly (it stays an indirect dependency; the
// renderer owns profile detection). termenv orders profiles
// TrueColor=0, ANSI256=1, ANSI=2, Ascii=3.
const (
	profileTrueColor = 0
	profileAscii     = 3
)
