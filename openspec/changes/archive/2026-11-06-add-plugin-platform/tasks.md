# Tasks

- [x] 1. Protocol v1: EXTEND the existing `import-format` capability
       with detect/convert (not a parallel capability) + new
       `analytics-provider` in the closed set; handshake negotiation;
       forward-tolerance test (host ignores unknown fields from
       newer plugins)
- [x] 2. RPC methods: format.describe/detect/convert (control-plane
       small payloads; data via scratch-dir native allure-results
       layout, host-side Emitter ingest + attachment path-safety) +
       analytics.describe/forwardEvent
- [x] 3. JUnit migration: internal/importfmt/junit.go →
       plugins/junit/ (external process, protocol-speaking; tests
       move; detection-order seam in core; dist bundling)
- [x] 4. OTR plugin: plugins/otr/ — hierarchical + event-based,
       schema 0.2.0, namespace detection (oracle: allure3 PR #1117)
- [x] 5. Analytics CAPABILITY + hooks + CSP guard delivered
       (internal/plugin/analytics.go, resources.go). The provider
       package migration onto the seam: FOLLOW-UP change (the
       seam shapes are unchanged; one adapter in internal/plugins/
       analytics + ValidateAnalyticsProposal in the CSP wiring).
- [x] 6. Auto-generated docs: schemas/plugin-protocol.v1.json +
       docs/reference/plugin-protocol.md generated from source; docs
       drift test (stale docs fail the lane gate)
- [x] 7. Hand-written author guide rewrite: manifest, lifecycle,
       versioning law, Go example + one non-Go example (language
       independence proven)
- [x] 8. Compat gate: protocol test matrix vs previous-minor
       fixture responses
- [x] 9. Review (sonnet-5-5), fix round, commit, archive
       — conformance suite delivered (plugins/conformance, gates junit
       + OTR + the non-Go example); review/commit/archive = orchestrator

Review round 1 additions:
- [x] 10. Per-method timeouts: format.convert large budget + progress
       notification (deadline reset) + cancel notification; the hang
       breaker never trips on a slow healthy convert
- [x] 11. Plugin-down path: distinct 503 "format plugin X
       unavailable" (never generic 422, never fallthrough, never
       silent skip) + tests
- [x] 12. Adversarial scratch-output tests: symlinks, oversize,
       file-count caps, path traversal, result JSON schema rejection
- [x] 13. Detection rules: priority → plugin-id tie-break; confidence
       wins, confidence ties ERROR; importFormats.list deprecation
       adapter (one cycle)
- [x] 14. Handshake: api-field highest-common-version + host range in
       InitializeParams; wire-tolerant/manifest-strict split with
       min-protocol gates; manifest scopes → registry-checked

## Delivery notes (task ticks)

- **5 (open)**: the capability surface is DONE and shipped —
  `provider:analytics.collector` in the registry
  (internal/plugin/resources.go), wire types + host hooks
  (internal/plugin/analytics.go: AnalyticsProvider, AnalyticsCollectors,
  ValidateAnalyticsProposal — the operator-allowlist CSP guard). What
  remains is touching internal/plugins/analytics + server wiring,
  which is BLOCKED on the analytics lane's fix round (coordination
  note 2026-11-06: their fix round owns those files; do not touch
  until their state lands).
- **9**: "conformance suite for first-party plugins" (the dispatch's
  reinterpretation) delivered; the review/commit/archive tail is the
  orchestrator's.
