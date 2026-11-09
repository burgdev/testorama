# add-test-strategy — battery-drift sweep (maintenance round)

## 1. Verify the landed layers (2026-11-05 round)

- [x] 1.1 Catchup battery, token lint, build badge, parity capture,
      journey harness intact at HEAD (recipes + files verified; journey
      suite not rerun this round — UI untouched by this lane and web/
      is under concurrent-lane edits)

## 2. Harness-side reds (this lane's fixes)

- [x] 2.1 SSE dual-frame wait: waitBoth() helper (it_live_test.go) +
      TestGatesFinishReportOnlyOverWire converted — same-ms delivery
      coin flip can no longer discard a pinned frame; 6/6 green -race
- [x] 2.2 Ownership E2E final count 4 → 5 (it_triage_signature_test.go)
      — the vacuous pass broken by the ingest stamp made honest
- [x] 2.3 Defect-automation evidence gate: tickPastRunFinish() pins the
      distinct-millisecond world (it_defectauto_test.go)

## 3. Product regressions routed (BLOCKED for this lane — owned elsewhere)

- [ ] 3.1 B1 internal/triage/matcher.go missing s.db.Rebind on
      overriddenDefectsTx + activeDefectByMessageKeyTx → Postgres
      upload 500s (TestPostgresParity, TestPostgresConcurrentFirstSighting)
      — BLOCKED: internal/triage/* is outside this lane's zone (defect
      lane owns); exact fix named in proposal B1
- [ ] 3.2 B2 the three S4c endpoints (config/milestone-sources,
      projects/{project} single read, testruns/{t}/failure-groups) not
      mounted/documented — BLOCKED: routes_*.go + openapi are the
      analytics lane's zone; TestUIPathsSubsetOfGolden stays red until
      they land
- [ ] 3.3 B3 testRun-detail "milestone" field drift without a dated
      version cut — BLOCKED: spec-10 review call belongs to the
      analytics lane; TestAPIVersionFixtureGate stays red until then
- [ ] 3.4 B4 explicit-finish tx emits gate.outcome + testrun.finished
      without an EventSequencer (ids.go contract) — BLOCKED:
      internal/ingest product code; battery is green either way
      (waitBoth), the wire-order guarantee is the ingest owner's fix
- [ ] 3.5 B5 plugin evidence-gate same-ms semantics (strict < counts a
      same-ms run) — BLOCKED: plugins/examples/defect-automation owner's
      decision (keep < or move to <=); battery now pins distinct-ms
- [ ] 3.6 B6 importfmt perf-smoke zero-headroom budget breaches under
      multi-lane load — BLOCKED: importfmt battery owner

## 4. Ship

- [ ] 4.1 Review, fix round, commit by pathspec (orchestrator), archive
