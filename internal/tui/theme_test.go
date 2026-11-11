package tui

// theme_test.go — palette resolution, chips, and the degradation law:
// under the Ascii profile (pipes, NO_COLOR, TERM=dumb — every non-TTY
// renderer) the same View bytes carry zero ANSI escapes.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// plainRenderer builds a renderer over a buffer (non-TTY ⇒ Ascii —
// exactly the NO_COLOR/TERM=dumb/piped degradation path).
func plainRenderer() (*lipgloss.Renderer, *bytes.Buffer) {
	var buf bytes.Buffer
	r := lipgloss.NewRenderer(&buf)
	return r, &buf
}

// styledRenderer forces a color profile (termenv.TrueColor — the
// numeric spelling avoids importing termenv; it stays an indirect dep).
func styledRenderer() (*lipgloss.Renderer, *bytes.Buffer) {
	r, buf := plainRenderer()
	r.SetColorProfile(profileTrueColor)
	return r, buf
}

func TestThemeModesResolvePalette(t *testing.T) {
	for _, mode := range []string{"light", "dark", "auto", "nonsense"} {
		r, _ := plainRenderer()
		th := NewTheme(mode, r)
		if got := th.Mode(); got != "auto" && got != "light" && got != "dark" {
			t.Fatalf("mode %q resolved to %q", mode, got)
		}
		if mode == "light" && th.dark {
			t.Fatal("light mode resolved dark")
		}
		if mode == "dark" && !th.dark {
			t.Fatal("dark mode resolved light")
		}
		if mode == "light" && th.pal.Failed == darkPalette.Failed {
			t.Fatal("light palette identical to dark — tokens must step")
		}
	}
}

func TestThemeCycleRotatesModes(t *testing.T) {
	r, _ := plainRenderer()
	th := NewTheme("auto", r)
	want := []string{"dark", "light", "auto"}
	for _, w := range want {
		th.Cycle()
		if th.Mode() != w {
			t.Fatalf("cycle: got %q want %q", th.Mode(), w)
		}
	}
}

func TestVerdictChipsRenderWords(t *testing.T) {
	r, _ := plainRenderer()
	th := NewTheme("dark", r)
	for verdict, want := range map[string]string{
		"passed":     "passed",
		"unstable":   "unstable",
		"failed":     "failed",
		"no-results": "no results",
		"":           "—",
	} {
		got := th.VerdictChip(verdict)
		if !strings.Contains(got, want) {
			t.Fatalf("chip %q: %q missing %q", verdict, got, want)
		}
	}
	if !strings.Contains(th.LifecycleChip("live"), "live") {
		t.Fatal("live lifecycle chip")
	}
}

// TestThemePlainLaw: the Ascii renderer emits the words, never escapes —
// the styled/plain parity law the CLI obeys too.
func TestThemePlainLaw(t *testing.T) {
	r, buf := plainRenderer()
	th := NewTheme("dark", r)
	if !th.Plain() {
		t.Fatal("buffer renderer must resolve plain (Ascii)")
	}
	out := th.VerdictChip("failed") + th.LifecycleChip("live") + th.Status("broken")
	if strings.ContainsRune(out, 0x1b) {
		t.Fatalf("plain theme emitted ANSI escapes: %q", out)
	}
	buf.Reset()
	_ = out
}
