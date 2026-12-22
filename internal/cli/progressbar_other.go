//go:build !linux && !darwin

// progressbar_other.go — the width query's honest fallback for every
// GOOS without the TIOCGWINSZ pair in reach of the stdlib (windows and
// the exotics): no width known, the bar falls back to the conservative
// barDefaultWidth cap. Frames stay single-line by truncation, never by
// a lucky guess — the one-line redraw invariant holds everywhere.
package cli

import "io"

// terminalWidth reports no width off linux/darwin (0 = unknown).
func terminalWidth(io.Writer) int { return 0 }

// TerminalSize reports no terminal and no size off linux/darwin: the
// wiring keeps the tail tee and the footer falls back to nothing
// (openspec fix-run-wrapper-terminal-and-status, R7: Windows).
func TerminalSize(io.Writer) (rows, cols int, ok bool) { return 0, 0, false }
