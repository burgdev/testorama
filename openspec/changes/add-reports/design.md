## Context

Specs: docs/specs/06 (embedded mode, guardrails), 03 (reports are NOT stored artifacts in
this mode — no reports TTL applies), 07 (render hooks deferred to a future plugin change).

## Goals / Non-Goals

**Goals:** vendored-shell serving + synthesizer covering the pinned build's full fetch set
(golden-tested); history synthesis (3 policies); embedded mount in the SPA; link mode.
**Non-Goals:** allure2 embedding (deprecated upstream), report generation of any kind,
renderer sidecar, singleFile exports, per-env report filters (later).

## Decisions

- Vendor `@allurereport/web-awesome` dist via npm at build time; commit the vendored assets
  (pin) + a VENDORED.md noting version + upgrade checklist.
- Golden contract: headless fetch-recording of the exact vendored build against fixture
  data; synthesizer must satisfy every recorded path/shape (CI-enforced on re-vendor).
- Synthesis reads DB + raw-from-storage on demand; ETag = hash(counters, case-stats version).
- UI mounts the viewer in an iframe (no CSS/JS bleed into the SPA).
