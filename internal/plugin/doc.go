// Package plugin is the plugin host core (openspec: add-plugin-system,
// slice 1): manifest discovery and validation, version negotiation, the
// stdio JSON-RPC subprocess lane with crash-restart/backoff and a circuit
// breaker, and the Go-side hook contract (transform, import-format
// registration, issue prefill, request events).
//
// The wire protocol and the operator/author story are documented in
// docs/explanation/plugins.md; examples/plugins/hello is a dependency-free
// reference implementation. Server wiring (event dispatcher, ingest
// activation, registration API + tokens) is slice 2.
//
// Zero-dependency contract: this package depends on stdlib, yaml, and
// leaf internal packages only (model, version) — no data plane imports.
package plugin
