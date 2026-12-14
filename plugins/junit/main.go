// Command junit is Testorama's first-party JUnit XML format plugin
// (openspec: add-plugin-platform). It is a protocol-speaking process:
// provider:results.format serving the "junit" format over the public
// stdio JSON-RPC wire (docs/reference/plugin-protocol.md). No internal
// imports — the plugin speaks only public shapes (plugins/wire is the
// stdlib-only helper this repo's first-party plugins share).
//
// MIGRATED from internal/importfmt/junit.go: the dialect mapping is the
// SAME normative mapping the batch parser implements (failure→failed,
// error→broken, skipped→skipped, Surefire flaky/rerun→passed+flaky).
// Where the old path passed JUnit XML byte-identical and let the batch
// lane parse it, the plugin CONVERTS to the native allure-results
// layout in the host-created scratch dir (the claim-check data plane).
//
// Identity (dedupe) law: result uuids are DETERMINISTIC —
// uuid = sha256("junit:"+source-relative path), historyId =
// sha256("history:"+fullName) — so a re-import of the same tree
// dedupes through the idempotent upserts exactly like the old
// pipeline's filename-derived keys.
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

// resultUUID derives the deterministic result uuid for one source file.
func resultUUID(relPath string) string { return shaHex("junit:" + relPath) }

// historyID derives the deterministic history id for a full name.
func historyID(fullName string) string { return shaHex("history:" + fullName) }
