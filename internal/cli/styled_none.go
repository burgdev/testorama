//go:build nostyle

// styled_none.go — the `nostyle` build's backend selector (openspec
// add-thin-client): the thin client compiles without the charm stack,
// so the plain backend answers for every writer. `UI.Styled()` is
// always false; output is byte-identical to the default build piped
// into a file (the parity law, promoted to a build flavor).
package cli

import "io"

func newStyleBackend(io.Writer) styleBackend { return plainBackend{} }
