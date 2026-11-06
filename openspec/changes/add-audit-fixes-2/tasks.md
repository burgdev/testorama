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
- [ ] 7. Review (sonnet-5-5), fix round, commit, archive; scoped
       re-audit
