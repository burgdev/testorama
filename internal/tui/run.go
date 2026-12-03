// run.go — the TUI entrypoint: builds the model, wires the SSE manager
// (one stable channel pair across project switches), and runs Bubble Tea
// on the alternate screen with cell-motion mouse enabled (wheel scrolls,
// click selects/activates, header-click sorts). The startup wizard (or
// the flags) resolves the connection before any stream opens. The caller
// (internal/commands/full/tui.go) owns the terminal gate.
package tui

import (
	"context"
	"errors"
	"fmt"
	"runtime/debug"

	"github.com/charmbracelet/bubbletea"
)

// Run drives the dashboard until the user quits. It owns the SSE
// manager's lifecycle: stopped here, after p.Run returns — no reader
// leaks.
//
// The crash lane (the bug-3 law): Bubble Tea recovers panics inside
// p.Run and its command goroutines (restoring the terminal) but reports
// them only to stdout, where the next repaint scrolls them away — and
// anything it lets through would exit the process mid-alt-screen. The
// backstop here catches that: the panic + stack land in the crash log
// (crashLogPath), the terminal walks back to a sane primary screen, and
// the panic returns as a readable error instead of a goroutine dump.
func Run(cfg Config) (err error) {
	defer func() {
		if r := recover(); r != nil {
			logCrash("tui run", r, debug.Stack())
			restoreTerminalBestEffort()
			err = fmt.Errorf("TUI crashed: %v (panic and stack logged to %s)",
				r, crashLogPath())
		}
	}()
	// The run's context (openspec fix-lint-context, R-LC-4): the model's
	// viewers ($EDITOR, $PAGER) run on it, and the program derives its own
	// from it, so the run's end reaches both; it ends when Run returns,
	// never before. The openers (xdg-open, $BROWSER) detach from it.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := New(cfg)
	m.ctx = ctx
	m.gfx = probeGraphics() // before the program owns the tty (4.2)
	if m.begun {
		m.sseMgr = newSSEManager(cfg.Base, cfg.APIKey, cfg.Project)
		m.sse = m.sseMgr.out
		m.sseRefetch = m.sseMgr.refetch
	}
	// all-motion mouse: wheel + click + RELEASE-style button-less motion
	// (the hover column wash needs motion reports; cell-motion only
	// reports while a button is held)
	p := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen(), tea.WithMouseAllMotion())
	_, err = p.Run()
	if errors.Is(err, tea.ErrProgramPanic) {
		// Bubble Tea caught a panic itself and restored the terminal —
		// mirror the incident into the crash log so the file always
		// carries the report, and tell the user where it is.
		logCrash("bubbletea caught a panic (see terminal output)", err, debug.Stack())
		err = fmt.Errorf("%w (also logged to %s)", err, crashLogPath())
	}
	if m.sseMgr != nil {
		m.sseMgr.stop()
	}
	return err
}
