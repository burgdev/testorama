// run.go — the TUI entrypoint: builds the model, wires the SSE manager
// (one stable channel pair across project switches), and runs Bubble Tea
// on the alternate screen with cell-motion mouse enabled (wheel scrolls,
// click selects/activates, header-click sorts). The startup wizard (or
// the flags) resolves the connection before any stream opens. The caller
// (internal/commands/full/tui.go) owns the terminal gate.
package tui

import (
	"github.com/charmbracelet/bubbletea"
)

// Run drives the dashboard until the user quits. It owns the SSE
// manager's lifecycle: stopped here, after p.Run returns — no reader
// leaks.
func Run(cfg Config) error {
	m := New(cfg)
	m.gfx = probeGraphics() // before the program owns the tty (4.2)
	if m.begun {
		m.sseMgr = newSSEManager(cfg.Base, cfg.APIKey, cfg.Project)
		m.sse = m.sseMgr.out
		m.sseRefetch = m.sseMgr.refetch
	}
	// all-motion mouse: wheel + click + RELEASE-style button-less motion
	// (the hover column wash needs motion reports; cell-motion only
	// reports while a button is held)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion())
	_, err := p.Run()
	if m.sseMgr != nil {
		m.sseMgr.stop()
	}
	return err
}
