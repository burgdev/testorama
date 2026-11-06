# Tasks

- [ ] 1. Protocol v1: EXTEND the existing `import-format` capability
       with detect/convert (not a parallel capability) + new
       `analytics-provider` in the closed set; handshake negotiation;
       forward-tolerance test (host ignores unknown fields from
       newer plugins)
- [ ] 2. RPC methods: format.describe/detect/convert (control-plane
       small payloads; data via scratch-dir native allure-results
       layout, host-side Emitter ingest + attachment path-safety) +
       analytics.describe/forwardEvent
- [ ] 3. JUnit migration: internal/importfmt/junit.go →
       plugins/junit/ (external process, protocol-speaking; tests
       move; detection-order seam in core; dist bundling)
- [ ] 4. OTR plugin: plugins/otr/ — hierarchical + event-based,
       schema 0.2.0, namespace detection (oracle: allure3 PR #1117)
- [ ] 5. Analytics provider migration: umami/plausible code targets
       the analytics-provider capability (coordinate with the
       analytics lane's fix round)
- [ ] 6. Auto-generated docs: schemas/plugin-protocol.v1.json +
       docs/reference/plugin-protocol.md generated from source; docs
       drift test (stale docs fail the lane gate)
- [ ] 7. Hand-written author guide rewrite: manifest, lifecycle,
       versioning law, Go example + one non-Go example (language
       independence proven)
- [ ] 8. Compat gate: protocol test matrix vs previous-minor
       fixture responses
- [ ] 9. Review (sonnet-5-5), fix round, commit, archive

Review round 1 additions:
- [ ] 10. Per-method timeouts: format.convert large budget + progress
       notification (deadline reset) + cancel notification; the hang
       breaker never trips on a slow healthy convert
- [ ] 11. Plugin-down path: distinct 503 "format plugin X
       unavailable" (never generic 422, never fallthrough, never
       silent skip) + tests
- [ ] 12. Adversarial scratch-output tests: symlinks, oversize,
       file-count caps, path traversal, result JSON schema rejection
- [ ] 13. Detection rules: priority → plugin-id tie-break; confidence
       wins, confidence ties ERROR; importFormats.list deprecation
       adapter (one cycle)
- [ ] 14. Handshake: api-field highest-common-version + host range in
       InitializeParams; wire-tolerant/manifest-strict split with
       min-protocol gates; manifest scopes → registry-checked
