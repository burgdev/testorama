// run.go — the TUI entrypoint: builds the model, starts the SSE reader
// (one goroutine, canceled when the program exits), and runs Bubble Tea
// on the alternate screen. The caller (internal/commands/full/tui.go)
// owns the connection flags and the terminal gate.
package tui

import (
	"context"

	"github.com/charmbracelet/bubbletea"
)

// Run drives the dashboard until the user quits. It owns the SSE reader's
// context: canceled here, after p.Run returns — no reader leaks.
func Run(cfg Config) error {
	m := New(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ch := make(chan sseMsg, 64)
	rd := newSSEReader(cfg.Base, cfg.Project, cfg.APIKey, ch)
	go rd.run(ctx)
	m.sse = ch
	m.sseRefetch = rd.Refetch()

	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	cancel()
	return err
}
