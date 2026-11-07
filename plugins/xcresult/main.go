// Command xcresult is Testorama's first-party Xcode result bundle
// format plugin (openspec: add-format-plugins-2). It is a
// protocol-speaking process: provider:results.format serving the
// "xcresult" format over the public stdio JSON-RPC wire
// (docs/reference/plugin-protocol.md). It imports NOTHING from
// internal/ — the plugin speaks only public shapes (plugins/wire is
// the stdlib-only helper this repo's first-party plugins share; the
// sqlite driver is the same pure-Go dependency the host itself uses).
//
// The mapping implements the xcresulttool legacy object-graph
// semantics natively over the bundle's relational store (Xcode 16+
// database.sqlite3): see convert.go's file comment for the pinned
// laws and README.md for the documented divergences.
//
// Identity (dedupe) law: result uuids are DETERMINISTIC —
// uuid = sha256("xcresult:" + bundle-relative path + identifier URL +
// run rowid) — so a re-import of the same tree dedupes through the
// idempotent upserts.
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
// convert (checked between bundles; aborts promptly, never mid-bundle).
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
