# Follow-ups ledger

Small follow-ups surfaced from archived changes with no active owner.
Consulted when opening new lanes; items leave this file when a change adopts them.

- tus uploads (client-lane): staging quota visibility; api-only-role janitor registration; mid-transfer server-lifecycle re-check; big-JSON structural lossiness (add-tus-uploads 3.1-3.4)
- MCP stdio server: offset exposure on list tools (>1000 rows); clean-exit-on-EOF e2e; viewer-key get_report_data guard (add-mcp-server)
- report iframe: Esc relay from iframe to parent; per-row viewer reboot via ?r=; theme flash on load (add-ui-refactor)
- API versioning: webhook registration version pins + admin pins-per-key view (add-api-versioning 1.3)
- state snapshots: cross-replica ?store=1 write race; steady-state churn scenario (add-state-snapshots)
- metric history: shell augmentation script for metric attachments (add-metric-history 2.2)
- agent publishing: server-side watcher dirs + mapping config (add-agent-publishing 2.1)
- demo: swap demo-serve env spray -> --config testorama.toml (add-demo-examples 4.1)
- JS actions UI: goja engine + iframe slots bridge (add-js-actions-ui) — large; needs its own proposal review before scheduling
- core data plane: mark-and-sweep GC + disk cap alarm if unlanded (verify first) (add-core-data-plane 3.2)
- reports: charts-deltas serves zero transitions — computable from caseHistory per-case prior statuses; a policy decision wanted (compute vs document) (sweep review a1900b3)
- reports/conformance: two weak pins — stepsConform checks count not node content for folded attachments; errorOf passes vacuously for statuses the corpus lacks — strengthen when the corpus next grows
- reports: stepTimes treats time:{duration:null} as present, blocking derived duration — no known adapter writes it; guard when convenient
- case-collab: owner-race second PUT can 500 instead of 409 case-owner-exists (map UNIQUE via the internalQ precedent — 5-line fix); changelog target arm unindexed (audit_log target scan x2 per request); ops blob-ref tests unpinned for case_comment_attachments; edit-comment TOCTOU cosmetic (check RowsAffected)
- gates: per-key baseline queries inside the finish tx (2/metric key — batch into one run-level query at scale)
- query: history rows carry no labels — one Go column/join in CaseHistory (internal/query/service.go) lights up the (landed) badge render path
- settings: multi-source requirements config G1-G4 (sources[] storage, global-plane list, project hide-list, default-empty) — the web gap cards await this
- query: run-level label.* filter matching + label value-suggest (the type-first builder wants both)
- reports: step statusDetails + description in the synthesized doc (the TracebackView inline mounts + DescriptionSection await them)
- query: group_by + latest_per_group list-query params (the query-builder-v2 proposal backend line — the web builder awaits them for result grouping)
- reports: sync the served brand.css (internal/reports/assets/, 94 lines/19 props) from the app\x27s web/src/styles/brand.css (174 lines/75 props) — the vendored viewer\x27s theme lags the app brand
- server: grouping-consumption gap — the tree API (/results/tree) has FIXED groupers; the settings-driven grouping_options vocabulary needs server-side expansion (option (a): the tree API reads the project KV + label-kind registry) — the web UI is ready

- [ ] envBool silently defaults on typos (TESTORAMA_MIGRATE_ON_BOOT=flase keeps true) — for migrate_on_boot a typo re-enables the boot-time race the knob exists to prevent; make bool env parsing loud on invalid values (review observation, no-migrate review 2026-11-04)
- [ ] dashboards KPI 'latest run' targets empty runs blindly (attachment-only upload zeroed every KPI tile) — skip zero-result runs when selecting latest, or pin the KPI to a chosen run (query-plane change; blocked behind deletion-hiding lane)

- [ ] TRACKER LEAK (root cause of the 20m full-suite timeouts): initTracker starts 2 loops on context.Background() (server.go:377) that retry against every closed test DB for the whole run (291k-1M WARN lines) — needs a lifecycle-bound context; flagged by integration-hardening lane
- [ ] Existence oracle: POST /requirements/sources/{id}/hide classifies before ownership-check (400-vs-404) — flagged by the foreign-id matrix

- [ ] TestReportStyleSPAsShellCSP fails at clean-HEAD archives back to at least 2c8e89c (style shell CSP = "" in tests) — BUT the live demo (HEAD binary) serves the full CSP incl. script-src 'self' on the same path. Equality-contract test (style == app shell). Environment-vs-ancient-break undetermined: bisect data + repro dirs in /tmp/bisect-*; needs a lane with server-history context.

- [ ] ux-overhaul carry-notes (Opus after-walk, post-batch-4): P1-7 leftovers (unnamed settings NSelects, tree-badge concatenated names, message-toggle name noise); P1-9 crowding (first test ~69% viewport); grid-template-rows + width animation exceptions need an owner decision; blank-then-loading detail swap; runs-list 60px rows + empty Lifecycle column; defects fingerprint chips + 23x-vs-8 + hash titles; Dashboard-vs-Dashboards nav naming; N3 flaky DATA bug (cnt_flaky=1 but no test_results.flaky=1 — ingest-side); N4 unlabeled flaky count in CounterBar (+ sr label); N6 dashboard counts hidden runs (24 vs 23)
