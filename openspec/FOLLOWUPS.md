# Follow-ups ledger (reconstructed by catch-up review #2, 2026-11-06)

## Server plane
- [ ] Tracker leak: initTracker background loops vs closed test DBs (server.go:377) — the
      "sql: database is closed" spam in full suites; also implicated in 20m timeouts under load
- [ ] CSP-test mystery: TestReportStyleSPAsShellCSP fails in clean archives back to 2c8e89c,
      but the demo serves the correct CSP — root cause unknown
- [ ] `isShellPath` route-allowlist drift law: every new client route must add itself
      (fixed for /storage at faef2ac; the LAW needs a guard — a router-table⇄allowlist test)

## Product data
- [ ] N3 flaky-data ingest bug: cnt_flaky=1 but no row flagged
- [ ] N6 dashboards count hidden runs
- [ ] KPI latest-run empty-run targeting

## Web plane
- [ ] CollapsibleSection fold-a11y: the same closed-fold focusability flaw C2 fixed in
      CompareSection (visibility:hidden + inert) — CollapsibleSection has neither
      (the report left pane + run summary surfaces)
- [ ] Em-dash placeholder sweep: ~25 sites render bare —/– as empty-value glyphs
      (CompareResultsView, DashboardView, DefectsView, TestRunTable, CompareSection,
      RequirementsSourcesSection, CasesView) — decide: glyph carve-out or sweep
- [ ] "launch" vocabulary gate: not exactly 0 — playwright chromium.launch (legitimate),
      docs/spec explanations; either allowlist the gate or reword the prose
- [ ] Nav-collapse placement: user prefers next-to-logo before Projects (awaiting designer slot)

## Archived changes with open remainders (check: deferred or half-done?)
- [ ] add-spaces: 6.1 (space landing page), 6.2 (space scope for dashboards/metrics/exports)
- [ ] add-import-parallel: 3 unticked items
- [ ] add-report-redesign + add-integration-hardening: 1 unticked each
- [ ] add-case-collaboration: 3.3b BLOCKED (manual authoring — expected)
