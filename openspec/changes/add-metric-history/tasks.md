## 1. Slice 1 — headless (dispatch after add-storage-quotas lands; migration = 00009)

- [x] 1.1 Parsers: long CSV (reserved header), wide CSV (name convention + t column,
      fan-out), JSON envelope(s); typed values number/state/categorical; strict errors
- [x] 1.2 Migration 00009: metrics rows (result grain: result_id, case_id, launch_id,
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

- [ ] 2.1 Plot page: time window, dims multi-select, breakdown-by, status overlay,
      deep links; vue-echarts with the stored option JSON
- [ ] 2.2 Shell augmentation script: detect metric attachments (nonce-injected, vendored
      viewer untouched), same-origin mini-plot iframe (CSP frame-src 'self') +
      open-series link; headless test asserting viewer bytes unchanged + augmentation
      present; goldens extended

## 3. Tests & commit

- [ ] 3.1 Integration: three carriers round-trip, wide fan-out, drift quarantine,
      allowlist gating, breakdown vs identity, cardinality cap, rebuild preservation,
      API filters, chart default/override/fallback
- [ ] 3.2 Review, fix, test-verify, commit (slice-1 commit; slice-2 with ui-shell)
