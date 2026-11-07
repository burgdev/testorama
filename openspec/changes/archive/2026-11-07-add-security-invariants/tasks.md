# Tasks

- [x] 1. Foreign-project isolation sweep (route-table-driven,
       byte-identical 404/401 assertions, never data/400/500) —
       `internal/server/it_security_sweep_internal_test.go`
       `TestSecuritySweepForeignProjectIsolation`: 88 derived-id + 144
       project probes × 3 principals over the full mux walk, plus the
       non-project ref surfaces (uploads/exports/events/bare mounts).
       Found INV-1A (uploads byte-split) + INV-1B (bare-mount oracle) —
       both ledgered as exact known findings.
- [x] 2. Standing-filter visibility sweep (read AND write planes,
       the async/export/resolver seams) — same file,
       `TestSecuritySweepStandingBoundary`: 47 governed probes × 3
       bounded principals + list planes + admin controls. Found INV-2A
       (the mutes list ignores the standing boundary) — ledgered.
- [x] 3. Scope monotonicity property (all role/scope combos; the
       wildcard-flattening + partial-wildcard families) —
       `internal/auth/scope_monotonicity_property_test.go`: 2 520 mint
       attempts → 371 distinct bearer shapes × the full specs table
       through the real middleware. Found INV-3A (projects:write
       self-mint from a role wildcard) — ledgered with drift checks.
       The space-granted minter is skipped while the orgs slice-1
       migration is mid-flight (in-file note; restored by that lane).
- [x] 4. Ref-grammar property fixtures (encoding/normalization/
       suffix/backslash/unicode attack shapes) —
       `internal/server/it_refgrammar_property_test.go` (31-row /files
       table with declared honest classes, tracker names, %-encoded
       project segments) + `web/tests/security/sanitize-option-grammar.spec.ts`
       (widget-option grammar, 18 fixtures).
- [x] 5. Hostile-snapshot corpus (standing import test) —
       `internal/snapshot/hostile_corpus_test.go`: 7 corpus entries ×
       both authorization postures, byte-identity invariants.
- [x] 6. Browser-driven layer: lift run-6's toolchain; href-sink
       regression (stays-rejected), ECharts tooltip PoC regression,
       standing CSP assertion (both variants) — `web/tests/security/`:
       serve-src.mjs (mini-serve lifted: de-hardened paths, shipped-CSP
       read at startup, UMD/tslib serve-time neutralizations),
       probe-init.js (the run-6 payloads + in-page execution flags),
       security.e2e.ts (8 tests, all CSP variants, chromium-only),
       README.md (the lineage table: what store-import.cjs is
       superseded by). All 8 green headless locally.
- [x] 7. Rate-limiter load properties (cardinality bound, no O(n)
       sweep) — `internal/auth/ratelimit_load_property_test.go`:
       181 500 Allows in bounded budget (3.26 µs/op), overflow
       containment, race-backed concurrency.
- [x] 8. _ci wiring for the browser harness (chromium-only,
       documented) — `.github/workflows/ci.yaml` `web-security` job +
       `just security-browser` (append-only justfile section, FLAGGED
       as shared wiring in the lane report).
- [ ] 9. Review (sonnet-5-5), fix round, commit, archive — the
       orchestrator's step (implementer does not commit).
