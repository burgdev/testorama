# Testorama — spec suite index

Working index for the spec suite described in `_work/architecture.md` §0.1.
Each spec = one capability, reviewable in one sitting, building on the ones above it.
Status: **Opus-reviewed** (4 sequential review batches, fixes applied after each).

| # | Spec | Scope (one line) | Depends on | Status |
|---|---|---|---|---|
| 00 | architecture | The map: concepts, decision log, ADRs (→ `_work/architecture.md`) | — | draft (v2.6) |
| 01 | core-concepts | Projects, test runs, cases, properties, defect model, grouping, canonical event registry | 00 | reviewed — ready |
| 02 | ingest | Formats, transports, idempotency, transform pipeline, agent protocol | 01 | reviewed — ready |
| 03 | storage | Layout, content addressing, GC, retention, rebuild, snapshots, rebuild-exclusion list | 01 | reviewed — ready |
| 04 | query | RSQL grammar, endpoints, facets, CSV export, saved filters | 01 | reviewed — ready |
| 05 | live | SSE framing, finish detection, watcher mechanics, live UI contract | 01, 02 | reviewed — ready |
| 06 | reports | link/artifact/dynamic modes, history synthesis, vendored shell, renderer hooks | 02, 03 | reviewed — ready |
| 07 | plugins | HTTP contract, hook taxonomy, lanes (sidecar/in-proc/WASM/JS Actions), UI mounts, SDK, payload schemas | 01, 02, 05 | reviewed — ready |
| 08 | auth-tenancy | resource:action scopes + role mapping, API keys (version-pinned), RBAC, SSO (schema now / UI later) | 01, 10 | reviewed — ready |
| 09 | config-ops | Config-as-code, env, DB overrides, secrets lifecycle, rebuild, snapshots, deployment tiers | all | reviewed — ready |
| 10 | api-versioning | Stripe-style pins, upgraders/shapers, canonical-fixture gate, deprecation, floor policy | 04 | reviewed — ready |
| 11 | observability | Prometheus /metrics (product plane), OTel SDK (self plane), health, audit surface | 04, 09 | reviewed — ready |
| 12 | integrations | Tracker adapters (ownership, matching, sync), GitLab/GitHub, notifiers | 01, 07 | reviewed — ready |
| 13 | documentation | Zensical site, Diátaxis, guides-first, generated API/plugin reference | 07, 10 | reviewed — ready |

Known follow-ups (from final review, non-blocking): field-level event payload schemas ship
with the SDK (Go types → JSON Schema); fingerprint normalization gets its own fixture suite
(12); INDEX deps reconciled with spec headers (done).

Rules:
- Specs are the source of truth once finalized; architecture.md stays the overview + ADR log.
- Implementation happens through OpenSpec changes (proposal → design → tasks) layered as
  deltas on these specs — never as untracked edits.
- Contested decisions get an ADR entry in 00 *before* the dependent spec is finalized.
