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
- [x] 3.4 B4 explicit-finish tx emits gate.outcome + testrun.finished
      without an EventSequencer (ids.go contract) — DELIVERED by this
      follow-up lane (routed back): internal/ingest/service.go
      FinishTestRun now mints BOTH ids from one ids.EventSequencer
      (same discipline as commitBatch / the timeout finisher,
      internal/live/finisher.go); pinned deterministically by
      TestGatesFinishEventsSequenced (shared 48-bit nonce + increasing
      seq + lexical order = emission order, gate.outcome first)
- [x] 3.5 B5 plugin evidence-gate same-ms semantics — DELIVERED by
      this lane: DECIDED `<=` — a run finishing in the same ms the
      defect was created is NOT evidence (ms-precision ambiguity is
      under-counted: a false resolve — defect closed while broken —
      costs more than a delayed one; rationale comment at the gate,
      engine.go). Adversarial battery: TestSameMillisecondRunIsNotEvidence
      (boundary both sides + no double-fire + fresh-id replay no-op),
      TestSameMillisecondLateGreenMidStreakNotCounted (the observed
      [run1,run2]-vs-[run2,run3] flip, unit-pinned; evidence note names
      exactly the counted runs),
      TestSameMillisecondFailDoesNotResetLateDeliveredStreak (same-ms
      fail skip is a no-op at birth and temporally honest late;
      distinct-ms fail still resets). tickPastRunFinish() stays as
      belt-and-braces (comments updated)
- [ ] 3.6 B6 importfmt perf-smoke zero-headroom budget breaches under
      multi-lane load — BLOCKED: importfmt battery owner

## 4. Ship

- [ ] 4.1 Review, fix round, commit by pathspec (orchestrator), archive
