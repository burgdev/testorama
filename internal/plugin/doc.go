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
// Dependencies, truthfully: the standard library, go.yaml.in/yaml/v3 (the
// manifest), santhosh-tekuri/jsonschema/v6 (the JSON Schema validator the
// policy's config path shares, add-detector-plugin-protocol; the
// describe's schema compile installs a loader that refuses every
// location, design 5.3, so the validator's default file:// reading is
// never used), and three internal packages: model, version and db
// (tokenstore.go keeps the plugin token store in the server's database,
// a data-plane import this package makes in that one direction).
// triage imports this package for its detector seam; this package never
// imports triage.
package plugin
