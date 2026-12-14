## 1. Slice 1 — headless (dispatch after add-storage-quotas lands; migration = 00009)

- [x] 1.1 Parsers: long CSV (reserved header), wide CSV (name convention + t column,
      fan-out), JSON envelope(s); typed values number/state/categorical; strict errors
- [x] 1.2 Migration 00009: metrics rows (result grain: result_id, case_id, testrun_id,
      name, unit, type, value, captured_at, dims JSON, quarantine flag) + per-run
      summaries; indexes for case/window queries
- [x] 1.3 Transform hook in the ingest pipeline; project toggle off|auto|strict
      (settings surface shared with retention rules); captured_at from result start_ms
- [x] 1.4 Dim allowlist (key, class identity|breakdown) in project settings; unknown
      dims stored as annotations; unit-drift quarantine; cardinality cap drop-and-log
- [x] 1.5 Rebuild-exclusion + state-snapshot registration (add-state-snapshots
      sections; coordinate if that change has not landed — land the exclusion list entry
      and note the snapshot section as follow-up)
- [x] 1.6 Query API: metric registry + filtered series queries + chart prefs
      (auto-propose by type, user override, JSON-safe validation); OpenAPI regen
- [x] 1.7 Adapter helper: examples/python `allure_metrics()` fixture emitting long CSV
      with dims/units; demo suite gains metrics USING EVERY CARRIER (long CSV via
      helper, wide CSV via text/csv+metrics, JSON envelope) + tags/env labels on the
      producing tests so grouped charts are demoable (group boot_ms by label.env /
      env.serial_number); demo docs section shows the resulting charts
- [x] 1.8 docs/how-to/metrics.md: carriers table (with MIME markers + auto-infer
      rules), value types, dim allowlist vs grouping context (env./label./param. incl.
      tags + custom test-env labels), chart prefs JSON example (grouped histogram),
      retention story (survives pruning), adapter snippets (pytest helper); nav +
      tutorial cross-link

## 2. Slice 2 — visual (with/after add-ui-shell)

- [x] 2.1 Plot page: time window, dims multi-select, breakdown-by, status overlay,
      deep links; vue-echarts with the stored option JSON
      HARD REQUIREMENT (review F5): the render path MUST sanitize ECharts
      tooltip/formatter HTML — stored prefs are function-safe (JSON-safe
      subset), NOT HTML-safe; metric names/dim values are user input
      (see the rendering note in docs/how-to/metrics.md)
- [ ] 2.2 Shell augmentation script: detect metric attachments (nonce-injected, vendored  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      viewer untouched), same-origin mini-plot iframe (CSP frame-src 'self') +
      open-series link; headless test asserting viewer bytes unchanged + augmentation
      present; goldens extended

## 3. Tests & commit

- [ ] 3.1 Integration: three carriers round-trip, wide fan-out, drift quarantine,  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->
      allowlist gating, breakdown vs identity, cardinality cap, rebuild preservation,
      API filters, chart default/override/fallback
- [x] 3.2 Review, fix, test-verify, commit (slice-1 commit; slice-2 with ui-shell)  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->

## 4. Review follow-ups (recorded — not slice-1 blockers)

- F4 cardinality-cap fail-open is deliberate: a DB error counting series logs and
  lets the batch through (worst case = one batch past the cap); noted in code.
- F7 Total honesty: series `total` is capped at `limit+1` — an exact match count
  beyond that needs a COUNT query or keyset continuation.
- F8 Intra-attachment drift: unit drift is detected per series against STORED rows;
  one attachment mixing units for a brand-new series lands unflagged (first-seen
  unit wins) and merges into that run's summary — a per-series pre-insert
  consistency check is the follow-up.
