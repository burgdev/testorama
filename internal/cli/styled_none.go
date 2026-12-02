//go:build nostyle

// styled_none.go — the `nostyle` build's backend selector (openspec
// add-thin-client): the thin client compiles without the charm stack,
// so the plain backend answers for every writer. `UI.Styled()` is
// always false; output is byte-identical to the default build piped
// into a file (the parity law, promoted to a build flavor).
package cli

import (
	"fmt"
	"io"
	"sync"
)

func newStyleBackend(io.Writer) styleBackend { return plainBackend{} }

// plainBackend is the zero-dependency renderer: every fragment passes
// through unchanged. It backs the `nostyle` build alone, this file
// being its only constructor; the default build renders its plain path
// through lipglossBackend (styled.go), whose color profile is forced
// to plain when the writer is not a color-capable terminal, so the two
// paths write the same bytes.
type plainBackend struct{}

func (plainBackend) styled() bool               { return false }
func (plainBackend) header(title string) string { return title }
func (plainBackend) meta(s string) string       { return s }
func (plainBackend) accent(s string) string     { return s }
func (plainBackend) bold(s string) string       { return s }
func (plainBackend) status(s string) string     { return s }
func (plainBackend) marker(level string) string {
	// Plain markers pad OK to the WARN/FAIL width so columns line up.
	if level == "OK" {
		return "OK  "
	}
	return level // WARN / FAIL are already 4 chars
}
func (plainBackend) fail(s string) string { return s }
func (plainBackend) warn(s string) string { return s }
func (plainBackend) good(s string) string { return s }
func (plainBackend) countsLine(c Counts) string {
	return fmt.Sprintf("passed=%d failed=%d broken=%d skipped=%d unknown=%d total=%d flaky=%d",
		c.Passed, c.Failed, c.Broken, c.Skipped, c.Unknown, c.Total, c.Flaky)
}
func (plainBackend) table(w io.Writer, headers []string, rows [][]string) {
	tablePlain(w, headers, rows)
}
func (plainBackend) errorPrefix(cmd string) string                               { return cmd + ":" }
func (plainBackend) spinnerLoop(io.Writer, string, <-chan struct{}, *sync.Mutex) {}
