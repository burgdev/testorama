package main

// Command otr is Testorama's first-party Open Test Reporting format
// plugin (openspec: add-plugin-platform): provider:results.format
// serving the "otr" format (BOTH flavors — event-based and
// hierarchical — at schema 0.2.0) over the public stdio JSON-RPC wire
// (docs/reference/plugin-protocol.md). No internal imports.
//
// ORACLE: the mapping is ported from Allure 3's open-test-reporting
// reader (allure-framework/allure3 PR #1117) — namespace-based
// recognition (any prefix, any producer), statuses
// SUCCESSFUL→passed / FAILED→failed / ERRORED→broken /
// SKIPPED|ABORTED→skipped, suite labels from the hierarchy, Java
// source identities, tags, infrastructure labels, data/output/file
// attachments (file attachments confined to the report's directory),
// and older schema versions NOT supported.

import "sync/atomic"

func main() {
	cancelled := &cancelFlag{}
	newServer(cancelled).Serve()
}

// cancelFlag carries the host's cancel notification into an in-flight
// convert (checked between nodes; aborts promptly).
type cancelFlag struct {
	v atomic.Bool
}

func (a *cancelFlag) set()      { a.v.Store(true) }
func (a *cancelFlag) get() bool { return a.v.Load() }
