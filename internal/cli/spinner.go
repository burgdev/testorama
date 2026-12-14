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
// returns the no-op (Stop still prints final). Info-class narration
// (add-cli-verbosity): quiet suppresses animation and Stop's final
// line — use StopFail for failures, which print at every level. The
// animation and final line render on the UI's narration writer
// (stderr in production) so pipes keep stdout clean.
func (u *UI) Spinner(label string) *Spinner {
	s := &Spinner{ui: u, done: make(chan struct{})}
	if u.styled && u.level >= LevelInfo {
		go u.sb.spinnerLoop(u.logw, label, s.done, &s.stopMu)
	}
	return s
}

// Stop finalizes the spinner: the animated line is overwritten by final.
// Safe to call more than once. Hidden below info (quiet).
func (s *Spinner) Stop(final string) {
	s.finish(final, false)
}

// StopFail finalizes the spinner with a FAILURE — error-class: prints
// at every level so a failed operation is never swallowed by -q.
func (s *Spinner) StopFail(final string) {
	s.finish(final, true)
}

func (s *Spinner) finish(final string, always bool) {
	if s == nil {
		return
	}
	s.once.Do(func() {
		if s.done != nil {
			close(s.done)
		}
		if !always && s.ui.level < LevelInfo {
			return // quiet: the narration lane is closed
		}
		if s.ui.styled {
			s.stopMu.Lock()
			// overwrite the animation line, then newline
			fmt.Fprintf(s.ui.logw, "\r\033[K%s\n", final)
			s.stopMu.Unlock()
		} else {
			fmt.Fprintf(s.ui.logw, "%s\n", final)
		}
		// give the goroutine a beat to observe done before the caller
		// potentially exits the process
		time.Sleep(20 * time.Millisecond)
	})
}
