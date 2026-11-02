// Spinner: the animated label behind long CLI operations (uploads,
// testrun creation). Styled TTYs get an animated line (the Bubbles
// spinner, driven by the styled backend — styled.go) that resolves into
// a final message; non-TTY callers get a silent no-op — CI logs never
// receive carriage-return animation. The `nostyle` build has no styled
// backend at all, so the thin client is a no-op Spinner by construction.
package cli

import (
	"fmt"
	"sync"
	"time"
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
	if u.styled {
		go u.sb.spinnerLoop(u.w, label, s.done, &s.stopMu)
	}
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
