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
