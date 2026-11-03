package tui

// state_test.go — the persisted client state: roundtrip, precedence
// (the command layer owns flag > env > state), corrupt-file tolerance,
// and the persist-at-mutation wiring (wizard URL, project pick, theme).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbletea"
)

func stateFile(t *testing.T) string {
	t.Helper()
	t.Setenv("TESTORAMA_TUI_STATE", filepath.Join(t.TempDir(), "tui.json"))
	return os.Getenv("TESTORAMA_TUI_STATE")
}

func TestStateRoundtrip(t *testing.T) {
	p := stateFile(t)
	saveState(tuiState{Base: "http://127.0.0.1:8080", Project: "acme", Theme: "dark"})
	got := loadState()
	if got.Base != "http://127.0.0.1:8080" || got.Project != "acme" || got.Theme != "dark" {
		t.Fatalf("roundtrip: %+v", got)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("state file not written: %v", err)
	}
	// LoadState (the command surface) unpacks the same values
	b, pr, th := LoadState()
	if b != "http://127.0.0.1:8080" || pr != "acme" || th != "dark" {
		t.Fatalf("LoadState: %q %q %q", b, pr, th)
	}
}

func TestStateMissingAndCorruptTolerated(t *testing.T) {
	p := stateFile(t)
	if got := loadState(); got != (tuiState{}) {
		t.Fatalf("missing file: %+v", got)
	}
	if err := os.WriteFile(p, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := loadState(); got != (tuiState{}) {
		t.Fatalf("corrupt file must read as zero: %+v", got)
	}
	// save still works after corruption (overwrites)
	saveState(tuiState{Base: "http://x"})
	if loadState().Base != "http://x" {
		t.Fatal("save after corrupt failed")
	}
}

func TestStatePersistsAtMutations(t *testing.T) {
	stateFile(t)
	// theme cycle
	m := loadedModel(t)
	m.Update(key("t"))
	if got := loadState().Theme; got != m.theme.Mode() {
		t.Fatalf("theme not persisted: %q vs %q", got, m.theme.Mode())
	}
	// project pick
	m.pickProject("beta")
	st := loadState()
	if st.Project != "beta" || st.Base != m.cfg.Base {
		t.Fatalf("project not persisted: %+v", st)
	}
	// wizard URL submit
	m2 := New(Config{Theme: "dark"})
	m2.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m2.search.buf = "127.0.0.1:9999"
	m2.Update(key("enter"))
	if got := loadState().Base; got != "http://127.0.0.1:9999" {
		t.Fatalf("wizard URL not persisted: %q", got)
	}
}

// TestHoverWash pins the wash: SGR-safe (no split escapes), exact span,
// and the plain-renderer law (no escapes at all under Ascii).
func TestHoverWash(t *testing.T) {
	line := "  \x1b[1;38;2;4;108;115mtestrun\x1b[0m  failed"
	w := washSpan(line, 2, 7, "\x1b[48;2;29;36;48m")
	// the wash must start at the visible span, never mid-sequence
	if want := "\x1b[48;2;29;36;48mtestrun\x1b[0m"; !strings.Contains(w, want) {
		t.Fatalf("wash span: %q", w)
	}
	// no escapes at all without a wash sequence
	if got := washSpan(line, 2, 7, ""); got != line {
		t.Fatalf("empty wash must be a no-op: %q", got)
	}
	// multi-byte runes count as one cell
	mb := "ab✓cd"
	got := washSpan(mb, 2, 1, "\x1b[48;2;1;2;3m")
	if want := "ab\x1b[48;2;1;2;3m✓\x1b[0mcd"; got != want {
		t.Fatalf("rune cells: %q want %q", got, want)
	}
	// default ttable hover is OFF (zero value 0 would wash column 0)
	tt := newTTable([]tcol{{title: "a", width: 3}}, 2)
	if tt.hoverCol != -1 {
		t.Fatalf("hoverCol default: %d want -1", tt.hoverCol)
	}
}

func TestWashStyledLaw(t *testing.T) {
	// go test's stdout is not a TTY: force a color profile for the styled
	// side of the law
	r, _ := styledRenderer()
	m := New(Config{Base: "http://x", Project: "acme", Theme: "dark"})
	m.theme = NewTheme("dark", r)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
	m.table.hoverCol = 1
	if !strings.Contains(m.table.view(m.theme), "48;2;") {
		t.Fatal("styled hover must carry the wash background")
	}
	// and the plain renderer stays escape-free with the same hover
	m2 := loadedModel(t)
	m2.table.hoverCol = 1
	if strings.ContainsRune(m2.table.view(m2.theme), 0x1b) {
		t.Fatal("plain hover must emit zero escapes")
	}
}
