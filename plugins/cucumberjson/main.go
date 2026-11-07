// Command cucumberjson is Testorama's first-party Cucumber JSON format
// plugin (openspec: add-format-plugins-2). It is a protocol-speaking
// process: provider:results.format serving the "cucumberjson" format
// over the public stdio JSON-RPC wire (docs/reference/plugin-protocol.md).
// No internal imports — the plugin speaks only public shapes (plugins/wire
// is the stdlib-only helper this repo's first-party plugins share).
//
// The mapping is the allure3 cucumberjson reader's, verbatim in spirit
// (see convert.go's file comment for the pinned laws); the fixtures the
// oracle's tests use are vendored under testdata/oracle/ as parity
// evidence.
//
// Identity (dedupe) law: result uuids are DETERMINISTIC —
// uuid = sha256("cucumberjson:" + source-relative path + feature idx +
// element idx), historyId = sha256("cucumber-history:" + fullName) —
// so a re-import of the same tree dedupes through the idempotent
// upserts.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"sync/atomic"
)

func main() {
	cancelled := &cancelFlag{}
	srv := newServer(cancelled)
	srv.Serve()
}

// cancelFlag carries the host's cancel notification into an in-flight
// convert (checked between files; aborts promptly, never mid-file).
type cancelFlag struct {
	v atomic.Bool
}

func (a *cancelFlag) set()      { a.v.Store(true) }
func (a *cancelFlag) get() bool { return a.v.Load() }

// shaHex renders a sha256 hex digest.
func shaHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}
