// Spinner: the Bubbles spinner behind long CLI operations (uploads,
// testRun creation). Styled TTYs get an animated line that resolves into a
// final message; non-TTY callers get a silent no-op — CI logs never
// receive carriage-return animation. The spinner's frames are advanced
// manually (no Bubble Tea runtime: this is a plain CLI, and the full
// runtime stays reserved for the TUI dashboard change).
package cli

import (
	"fmt"
	"sync"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/lipgloss"
)

// Spinner drives one animated label. Stop replaces it with a final line.
// The value returned on plain output is a safe no-op whose Stop still
// prints the final message once.
type Spinner struct {
	ui     *UI
	done   chan struct{}
	once   sync.Once
	stopMu sync.Mutex
}

// Spinner starts an animated label on styled output; on plain output it
// returns the no-op (Stop still prints final).
func (u *UI) Spinner(label string) *Spinner {
	s := &Spinner{ui: u, done: make(chan struct{})}
	if !u.styled {
		return s
	}
	sp := spinner.New()
	sp.Spinner = spinner.Dot
	sp.Style = u.rend.NewStyle().Foreground(lipgloss.Color(colAccent))
	fps := 100 * time.Millisecond
	if sp.Spinner.FPS > 0 {
		fps = sp.Spinner.FPS
	}
	go func() {
		// Advance frames on our own ticker: TickMsg with zero ID/tag
		// passes the model's guards, so no Bubble Tea runtime is needed.
		fmt.Fprintf(u.w, "\r%s %s", sp.View(), label)
		for {
			time.Sleep(fps)
			select {
			case <-s.done:
				return
			default:
			}
			sp, _ = sp.Update(spinner.TickMsg{Time: time.Now()})
			s.stopMu.Lock()
			fmt.Fprintf(u.w, "\r%s %s", sp.View(), label)
			s.stopMu.Unlock()
		}
	}()
	return s
}

// Stop finalizes the spinner: the animated line is overwritten by final.
// Safe to call more than once.
func (s *Spinner) Stop(final string) {
	if s == nil {
		return
	}
	s.once.Do(func() {
		if s.done != nil {
			close(s.done)
		}
		if s.ui.styled {
			s.stopMu.Lock()
			// overwrite the animation line, then newline
			fmt.Fprintf(s.ui.w, "\r\033[K%s\n", final)
			s.stopMu.Unlock()
		} else {
			s.ui.Line("%s", final)
		}
		// give the goroutine a beat to observe done before the caller
		// potentially exits the process
		time.Sleep(20 * time.Millisecond)
	})
}
