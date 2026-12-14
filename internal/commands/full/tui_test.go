package full

// tui_test.go — the `testorama tui` command surface: connection-flag
// validation mirrors the other API commands, --theme/--limit validation,
// help, and the non-TTY refusal (go test's stdout is not a terminal —
// exactly the piped/CI condition the gate must catch with a clear error
// that points at the machine-output alternative).

import (
	"strings"
	"testing"
)

func TestTUIFlagValidation(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no-url", []string{"--project", "acme"}, "not a terminal"},         // v2: the wizard prompts (still needs a TTY)
		{"no-project", []string{"--api-url", "http://x"}, "not a terminal"}, // v2: the picker prompts
		{"bad-theme", []string{"--api-url", "http://x", "--project", "p", "--theme", "solarized"}, "unknown --theme"},
		{"limit-low", []string{"--api-url", "http://x", "--project", "p", "--limit", "0"}, "--limit must be between"},
		{"limit-high", []string{"--api-url", "http://x", "--project", "p", "--limit", "9999"}, "--limit must be between"},
		// offline mode (add-offline-report): ONE positional PATH is valid —
		// under go test it proceeds past arg parsing to the TTY gate; two
		// positionals are still a usage refusal.
		{"positional-two", []string{"--api-url", "http://x", "--project", "p", "a", "b"}, "at most one positional PATH"},
	}
	for _, c := range cases {
		err := TUI(c.args)
		if err == nil {
			t.Errorf("%s: no error (want usage refusal)", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %q missing %q", c.name, err, c.want)
		}
	}
}

// TestTUINonTTYRefusal: stdout is a pipe under go test — the dashboard
// must refuse BEFORE touching the network, with the machine-output
// pointer.
func TestTUINonTTYRefusal(t *testing.T) {
	err := TUI([]string{"--api-url", "http://127.0.0.1:1", "--project", "acme"})
	if err == nil {
		t.Fatal("non-TTY run must refuse")
	}
	for _, want := range []string{"not a terminal", "test runs --json"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal %q missing %q", err, want)
		}
	}
}

// TestTUIHelpExitsClean: -h renders the usage (connection surface + theme
// flag) and reports success.
func TestTUIHelpExitsClean(t *testing.T) {
	if err := TUI([]string{"--help"}); err != nil {
		t.Fatalf("help: %v", err)
	}
}

// TestTUIValidatedBeforeTTY: flag errors win over the TTY gate (a piped
// help run still validates flags first — deterministic usage errors).
func TestTUIValidatedBeforeTTY(t *testing.T) {
	err := TUI([]string{"--api-url", "http://x", "--project", "p", "--theme", "bogus"})
	if err == nil || !strings.Contains(err.Error(), "unknown --theme") {
		t.Fatalf("want theme validation before TTY gate, got %v", err)
	}
}
