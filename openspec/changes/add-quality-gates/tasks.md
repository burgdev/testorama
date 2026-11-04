# Tasks — add-quality-gates

## 1. Storage + policy model

- [x] 1.1 Migration 00023: `gate_policies` (project PK, policy_json,
      updated_at/by) + `testruns.gate_outcome` (CHECK ''|passed|violated)
      + `testruns.gate_json`
- [x] 1.2 internal/ingest/gates.go: rule/policy/result types, validation
      (kinds, ops, metric shape, finite values, cap), pure evaluation
      (counters + duration + metric mean/max-delta with better-direction
      math, missing-key/missing-baseline posture)
- [x] 1.3 `EvaluateGatesAtFinish`: policy load + inputs read + result
      store + opt-in downgrade + `gate.outcome` event, all inside the
      caller's finish transaction

## 2. Finish-path wiring (the verdict-snapshot seam)

- [x] 2.1 Implicit batch finish (ingest commitBatch): evaluate inside
      the autoFinish block, embed in the finished payload (and the
      BatchResult view — the upload response carries gate like verdict)
- [x] 2.2 Explicit finish (ingest FinishTestRun): same, post-snapshot
- [x] 2.3 Heartbeat-timeout finish (live finisher): same seam
- [x] 2.4 Straggler/idempotence: no re-evaluation (RefreshCounters path
      + already-finished finish) — pinned by TestGatesStragglerNeverReEvaluates

## 3. Surface

- [x] 3.1 Run payloads: TestRunView/TestRunItem carry `gate`;
      loadTestRunView + testRunCols + scanTestRunInto
- [x] 3.2 CSV export: trailing `gate` column
- [x] 3.3 Policy CRUD API: GET/PUT/DELETE /api/v1/projects/{project}/
      gates (project-settings:read|write), auth specs, routes_gates.go
- [x] 3.4 `gate.outcome` joins the subscribable set (notify/model.go +
      plugin/manifest.go)
- [x] 3.5 OpenAPI: routes + Gate schemas; golden regenerated
- [x] 3.6 Settings export/import: `gates` section in the project-plane
      document (validate-before-write, diff, apply; unknown-keys updated)

## 4. Config plumbing

- [x] 4.1 `[gates] max_rules` (TESTORAMA_GATE_MAX_RULES, default 100,
      1..10000): Config field, env read, cfgfile mirror + KeySet +
      validation, schema regen (1.3.0 minor bump, both JSONs)

## 5. Tests + docs

- [x] 5.1 internal/ingest unit: validation matrix; evaluation math
      (ops, duration, metricMax present/missing, delta-percent incl.
      better=higher flip + zero baseline + missing baseline + negative
      baseline), 100-rule policy, payload shape + round-trip
- [x] 5.2 internal/server IT: CRUD over the wire (404 GET, 400s, cap),
      report-only outcome lands atomically with the snapshot (verdict
      untouched), opt-in downgrade passed→failed (counters truthful,
      verdict==failed filter matches), no-policy runs carry no gate,
      SSE finished payload + gate.outcome event (emission order),
      detail/list/CSV carry the outcome, implicit-finish path + outbox,
      metric-gate IT over seeded run summaries (baseline + regression +
      first-run skip), export/import round-trip + invalid-section refusal
- [x] 5.3 Docs: how-to page (docs/how-to/quality-gates.md) + zensical
      nav + configuration reference ([gates] block) + spec deltas
      (specs/gates/spec.md) + design.md
