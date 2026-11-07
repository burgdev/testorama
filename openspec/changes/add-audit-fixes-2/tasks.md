# Tasks

- [x] 1. Snapshot-import family (3 findings, one surface): unguarded
       tracker egress lane refs refused (HIGH); global config
       sections cannot bypass project scope (HIGH); id-upsert
       bounded to the importing project - no cross-project
       overwrite (MED). Adversarial: foreign-project bytes never
       land, egress lane with credentials never referenced.
- [x] 2. Reports shell: inline options script breakout closed
       (export.go:80) + test
- [x] 3. StandingResolver KindKey boundary restored (auth/
       routes.go:389) + the boundary test
- [x] 4. Triage prefill marker: exact match, not prefix
       (templates.go:159) + test
- [x] 5. Rider: isHttpUrl guard on the three TestRunReportView
       href sinks (parity with ComposedResultDetail) + spec test
- [x] 6. Rider: TUI render-path control-sequence sanitization
       (wire.go, api.go, steps.go) + test (rendering untrusted
       titles/refs/messages cannot move the cursor or mutate the
       screen via escapes)
- [x] 8. Run-6 addendum: stored widget.option tooltip HTML injection closed
       at BOTH layers — the render path (WidgetRenderer rides the
       metric-pref sanitizeOption/hardenTooltip pass: richText + confine
       at any depth, hostile overrides fall back to the safe built
       option) and the save gate (dashboards.go enforces the JSON-safe
       subset via metrics.ValidateOptionJSON) + Go and stored-PoC web
       tests
- [ ] 7. Review (sonnet-5-5), fix round, commit, archive; scoped
       re-audit
- [ ] 8. (run-6 addendum) MED widgetrenderer-stored-option-echarts-
       tooltip-html-injection (internal/server/routes_dashboards.go:99):
       stored widget.option tooltip.formatter renders raw HTML into
       the ECharts tooltip DOM - cross-principal STORED injection.
       Fix per run-6 FINDINGS-DETAIL (sanitize/escape or restrict
       formatter) + a stored-PoC regression test. Artifacts:
       /home/tobias/git/burgdev/audit-runner/out/run-6/ (READ-ONLY;
       the run preserved re-runnable web toolchain blueprints under
       out/run-6/parent-tmp/).
- [ ] NOTE: task 5's isHttpUrl rider is DOWNGRADED to defense-in-depth
       (run-6 REJECTED the lead with executable evidence: noopener +
       the shipped CSP yield no useful script execution) - KEEP it:
       cheap and consistent with ComposedResultDetail's guard.
