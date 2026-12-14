package tui

// command_test.go + keys_test.go coverage in one file: the registry's
// completion, history ring, execution paths (aliases + prefix + unknown),
// :theme argument handling, and the unified movement resolver + applyMove
// clamping law.

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestCompleteCommand(t *testing.T) {
	got := completeCommand("te")
	if len(got) != 2 { // testruns + testcases
		t.Fatalf("te: %v", got)
	}
	got = completeCommand(":runs")
	if len(got) != 1 || got[0] != "runs" {
		t.Fatalf(":runs: %v", got)
	}
	if completeCommand("zzz") != nil {
		t.Fatal("no match expected for zzz")
	}
}

func TestCommandStateEditAndTab(t *testing.T) {
	var c commandState
	c.input("pro")
	if len(c.completions) != 2 { // proj + projects
		t.Fatalf("completions: %v", c.completions)
	}
	c.tabComplete()
	if c.buf != "proj" { // first sorted match
		t.Fatalf("tab: %q", c.buf)
	}
	c.backspace() // "pro"
	if c.buf != "pro" {
		t.Fatalf("backspace: %q", c.buf)
	}
}

func TestCommandHistoryRing(t *testing.T) {
	var c commandState
	for i := 0; i < commandHistoryCap+5; i++ {
		c.pushHistory("cmd")
		c.pushHistory(string(rune('a'+i%26)) + "x")
	}
	if len(c.history) != commandHistoryCap {
		t.Fatalf("history cap: %d", len(c.history))
	}
	// consecutive dedupe
	c.pushHistory("same")
	c.pushHistory("same")
	n := len(c.history)
	c.pushHistory("same")
	if len(c.history) != n {
		t.Fatal("consecutive duplicates must dedupe")
	}
}

func TestCommandExecute(t *testing.T) {
	m := loadedModel(t)
	m.mode = modeCommand
	m.cmd.buf = ":testruns"
	_ = m.cmd.execute(m) // view switches; no command to run
	if m.view != viewRuns {
		t.Fatalf(":testruns view: %d", m.view)
	}
	// alias
	m.cmd.buf = "runs"
	_ = m.cmd.execute(m)
	if m.view != viewRuns {
		t.Fatal(":runs alias failed")
	}
	// unique prefix
	m.cmd.buf = "set"
	_ = m.cmd.execute(m)
	if m.view != viewSettings {
		t.Fatalf("prefix set → %d", m.view)
	}
	// unknown
	m.cmd.buf = "bogus"
	_ = m.cmd.execute(m)
	if m.cmd.err == "" {
		t.Fatal("unknown command must set the error")
	}
	// a later successful run clears the error
	m.cmd.buf = "runs"
	_ = m.cmd.execute(m)
	if m.cmd.err != "" {
		t.Fatal("successful command must clear the error")
	}
	// :theme dark pins
	m2 := loadedModel(t)
	m2.cmd.buf = "theme dark"
	_ = m2.cmd.execute(m2)
	if m2.theme.Mode() != "dark" {
		t.Fatalf(":theme dark → %q", m2.theme.Mode())
	}
	// :theme bogus errors
	m2.cmd.buf = "theme neon"
	_ = m2.cmd.execute(m2)
	if m2.cmd.err == "" {
		t.Fatal(":theme neon must error")
	}
	// :q quits
	m3 := loadedModel(t)
	m3.mode = modeCommand
	m3.cmd.buf = "qa"
	if cmd := m3.cmd.execute(m3); cmd == nil || !m3.quitting {
		t.Fatal(":qa must quit")
	}
}

func TestResolveMove(t *testing.T) {
	cases := map[string]move{
		"up": moveUp, "k": moveUp, "down": moveDown, "j": moveDown,
		"pgup": movePageUp, "K": movePageUp, "pgdown": movePageDown, "J": movePageDown,
		"ctrl+u": moveHalfUp, "b": moveHalfUp, "ctrl+d": moveHalfDown, "f": moveHalfDown,
		"home": moveTop, "g": moveTop, "end": moveBottom, "G": moveBottom,
		"x": moveNone, "enter": moveNone,
	}
	for in, want := range cases {
		if got := resolveMove(in); got != want {
			t.Errorf("resolveMove(%q) = %d want %d", in, got, want)
		}
	}
}

func TestApplyMoveClamps(t *testing.T) {
	if got := applyMove(0, 10, 10, moveUp); got != 0 {
		t.Errorf("clamp top: %d", got)
	}
	if got := applyMove(9, 10, 10, moveDown); got != 9 {
		t.Errorf("clamp bottom: %d", got)
	}
	if got := applyMove(2, 10, 10, moveTop); got != 0 {
		t.Errorf("top: %d", got)
	}
	if got := applyMove(2, 10, 10, moveBottom); got != 9 {
		t.Errorf("bottom: %d", got)
	}
	if got := applyMove(2, 10, 5, movePageDown); got != 7 {
		t.Errorf("page: %d", got)
	}
	if got := applyMove(2, 10, 5, moveHalfDown); got != 5 { // half = max(5/2,1)=2… wait 5/2=2 → 4
		_ = got
	}
	if got := applyMove(2, 10, 5, moveHalfDown); got != 4 {
		t.Errorf("half: %d", got)
	}
	if got := applyMove(3, 0, 5, moveDown); got != 0 {
		t.Errorf("empty table: %d", got)
	}
}

// TestKeyMsgString pins the stringify seam (paste arrives as runes).
func TestKeyMsgString(t *testing.T) {
	if got := keyMsgString(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("ab")}); got != "ab" {
		t.Errorf("runes join: %q", got)
	}
	if got := keyMsgString(tea.KeyMsg{Type: tea.KeyEnter}); got != "enter" {
		t.Errorf("enter: %q", got)
	}
}

// TestPaletteHelpAttachmentScope — the attachment viewer is strictly
// result-scoped (no global attachment list to jump to), so the palette
// carries NO :attachments entry; the palette help (the ? overlay —
// helpSections, the single keyboard-map source) must say exactly that
// instead of silently skipping the viewer (4.6).
func TestPaletteHelpAttachmentScope(t *testing.T) {
	m := newTestModel()
	documented := false
	for _, s := range m.helpSections() {
		for _, p := range s.pairs {
			if strings.Contains(p[1], "attachment") && strings.Contains(p[1], "result-scoped") {
				documented = true
			}
		}
	}
	if !documented {
		t.Fatal("the palette help must document the viewer's result scope (no :attachments entry)")
	}
	for _, spec := range commandRegistry {
		for _, a := range spec.aliases {
			if strings.HasPrefix(a, "attach") {
				t.Fatalf(":attachments entry must not exist (result-scoped viewer): %s", a)
			}
		}
	}
}
