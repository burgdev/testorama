package server_test

// sse_reset_name_law_test.go — the cross-surface name law for the live
// stream's reset frame (openspec fix-live-stream-resume-reset, pin S3):
// the event name the server writes (live.ResumeResetFrame) IS the name
// the web live store acts on and the name the TUI's stream reader acts
// on. Three sources, one name, read FROM the sources — the shell-drift
// law's own road (shell_drift_law_test.go reads the client router's
// source this way): no constant is lifted into the clients for the test's
// sake, and nothing under web/src or the TUI's sse.go changes to pass it.
//
// Why a pin and not a constant: the server wrote `resume` from its first
// commit and both clients listened for `resume:reset` from theirs — the
// mismatch was original, invisible to every test, and the frame was
// ignored by every client for weeks. The mutants that red it: the
// server's name reverted (M-c1), either client's name changed (M-c2,
// M-c3). When a client's literal MOVES (a named constant, another
// comparison), this pin's reader moves with it — never the product.

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/burgdev/testorama/internal/live"
)

func TestSSEResetFrameNameMatchesBothClients(t *testing.T) {
	t.Parallel()
	server := live.ResumeResetFrame("x").Event
	if server == "" {
		t.Fatal("ResumeResetFrame writes no event name")
	}
	// The web live store: the one comparison the frame's name is tested
	// against in its frame dispatch.
	webSrc, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "stores", "live.ts"))
	if err != nil {
		t.Fatalf("read the web live store's source: %v", err)
	}
	webName := regexp.MustCompile(`frame\.event === '([A-Za-z:-]+)'`).FindStringSubmatch(string(webSrc))
	if webName == nil {
		t.Fatal("the web live store no longer compares frame.event against a quoted literal — move this pin's reader with it")
	}
	// The TUI's stream reader: the one constant its dispatch compares the
	// frame's name against.
	tuiSrc, err := os.ReadFile(filepath.Join("..", "tui", "sse.go"))
	if err != nil {
		t.Fatalf("read the TUI stream reader's source: %v", err)
	}
	tuiName := regexp.MustCompile(`const resumeReset = "([A-Za-z:-]+)"`).FindStringSubmatch(string(tuiSrc))
	if tuiName == nil {
		t.Fatal("the TUI stream reader no longer names its reset constant `resumeReset` — move this pin's reader with it")
	}
	if webName[1] != server || tuiName[1] != server {
		t.Fatalf("the reset frame's name must be one name on every surface: server %q, web live store %q, TUI stream reader %q",
			server, webName[1], tuiName[1])
	}
}
