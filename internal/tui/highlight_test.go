package tui

// highlight_test.go — the lightweight lexer (4.1/4.5): detection, the
// three languages' token styling (widths never change — only colors
// ride), the graphics probe's parser, and the kitty encoder.

import (
	"strings"
	"testing"

	"github.com/charmbracelet/bubbletea"
)

func hlModel() *Model {
	m := New(Config{Base: "http://127.0.0.1:1", Project: "acme", Theme: "dark"})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	return m
}

func TestDetectKind(t *testing.T) {
	cases := []struct {
		mime, name string
		head       string
		want       hlKind
	}{
		{"application/json", "a.json", "", hlJSON},
		{"", "config.yaml", "", hlYAML},
		{"text/plain", "trace.txt", "Traceback (most recent call last):", hlTraceback},
		{"text/html", "page.html", "<html>", hlPlain},
		{"", "out", `{"a": 1}`, hlJSON},
		{"", "x", "key: value\nother: 1", hlYAML},
		{"", "x", "just words", hlPlain},
	}
	for _, c := range cases {
		if got := detectKind(c.mime, c.name, []byte(c.head)); got != c.want {
			t.Errorf("detect(%q,%q): %v want %v", c.mime, c.name, got, c.want)
		}
	}
}

// TestHighlightWidthsNeverChange — styling adds color, never cells.
func TestHighlightWidthsNeverChange(t *testing.T) {
	m := hlModel()
	lines := []string{
		`{"key": "value", "n": -12.5e3, "ok": true, "x": null}`,
		`  - name: "suite"    # a comment`,
		`  File "/app/tests/test_login.py", line 42, in test_login`,
		`AssertionError: expected 'OK' got 'CARD_DECLINED'`,
		`Traceback (most recent call last):`,
	}
	for _, l := range lines {
		for _, k := range []hlKind{hlJSON, hlYAML, hlTraceback} {
			if got := m.highlight(k, l); lipglossWidth(got) != len([]rune(l)) {
				t.Errorf("kind %v changed the width of %q: %d", k, l, lipglossWidth(got))
			}
		}
	}
}

func TestJSONHighlightSpans(t *testing.T) {
	m := hlModel()
	out := m.hlJSON(`{"k": "v", "n": 3}`)
	for _, want := range []string{`"k"`, `"v"`, `3`} {
		if !strings.Contains(out, want) {
			t.Errorf("json highlight lost %q in %q", want, out)
		}
	}
}

func TestYAMLHighlightKeyAndComment(t *testing.T) {
	m := hlModel()
	if out := m.hlYAML("name: suite # note"); !strings.Contains(out, "name:") ||
		!strings.Contains(out, "# note") {
		t.Errorf("yaml key/comment lost: %q", out)
	}
	if out := m.hlYAML("# whole line"); !strings.HasPrefix(out, "# whole line") {
		t.Errorf("yaml comment line mangled: %q", out)
	}
}

func TestTraceHighlightFrames(t *testing.T) {
	m := hlModel()
	frame := `File "/app/tests/test_login.py", line 42, in test_login`
	out := m.hlTrace(frame)
	if !strings.Contains(out, "/app/tests/test_login.py") || !strings.Contains(out, "42") {
		t.Errorf("frame mangled: %q", out)
	}
	verdict := m.hlTrace("AssertionError: boom")
	if !strings.Contains(verdict, "AssertionError") || !strings.Contains(verdict, "boom") {
		t.Errorf("verdict line mangled: %q", verdict)
	}
}

func TestParseCaps(t *testing.T) {
	if c := parseCaps("\x1b[?62;4;6c\x1b[?1u"); !c.sixel || !c.kitty {
		t.Fatalf("sixel+kitty answer: %+v", c)
	}
	if c := parseCaps("\x1b[?1;2c"); c.sixel || c.kitty {
		t.Fatalf("plain terminal: %+v", c)
	}
	if c := parseCaps(""); c.sixel || c.kitty {
		t.Fatalf("silent terminal: %+v", c)
	}
}

func TestKittyImage(t *testing.T) {
	if kittyImage(nil, 6) != "" {
		t.Fatal("empty input → no escape")
	}
	esc := kittyImage([]byte("png"), 6)
	if !strings.HasPrefix(esc, "\x1b_Gf=100,a=T,q=2") || !strings.Contains(esc, "\x1b\\") {
		t.Fatalf("kitty escape shape: %q", esc[:minInt(40, len(esc))])
	}
}

// lipglossWidth measures rendered width without importing lipgloss in
// the test (the package already re-exports it via render paths).
func lipglossWidth(s string) int { return mWidth(s) }
