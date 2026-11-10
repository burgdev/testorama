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

- [x] 3.1 B1 internal/triage/matcher.go missing s.db.Rebind on
      overriddenDefectsTx + activeDefectByMessageKeyTx → Postgres
      upload 500s (TestPostgresParity, TestPostgresConcurrentFirstSighting)
      — DELIVERED by the fingerprint round (1ad33f6: the 51-query
      rebind sweep across 9 triage files) and made STANDING by this
      lane's follow-up: TestTriageQueriesRebindSweep
      (internal/server/it_postgres_rebind_sweep_test.go) AST-walks
      every SQL call site in internal/triage (142 at census:
      129 s.db.Rebind + 13 threaded rebind + 2 placeholder-free
      literals), reds on any un-rebound placeholder query with the fix
      in the message, pins the B1 pair BY NAME (red-probed: the exact
      un-wrapped activeDefectByMessageKeyTx shape reds it), and cannot
      pass vacuously (sites floor 120). Postgres parity green on real
      docker (runtime leg). Sibling packages census-verified clean
      same day (query 245/245, auth 74/74, reports 13/13; metrics/
      ingest route through local Rebind closures a static walk cannot
      prove — widening is a future round's call)
- [x] 3.2 B2 the three S4c endpoints (config/milestone-sources,
      projects/{project} single read, testruns/{t}/failure-groups) not
      mounted/documented — MOUNTED+DOCUMENTED by the fingerprint round
      (1ad33f6: 10 milestone-source routes + project GET +
      failure-groups + openapi regen; TestUIPathsSubsetOfGolden green)
      and the TEST COVERAGE GAP closed by this lane (the B2 follow-up
      scope): TestMilestoneSourcesUpdateValidationHTTP (the global
      PATCH success leg — never exercised before, only its 400s — +
      disabled-flag inheritance into the project view + the validation
      family over the wire: bad-source-name / bad-milestone-source /
      bad-source-position / bad-json + unknown-id 404s +
      unhide-not-hidden 404), TestMilestoneSourcesForeignPlaneHTTP
      (the ownership backstops: a foreign project-plane rule is the
      honest 404 on PATCH/DELETE/hide, byte-identical to the unknown
      id — no existence oracle), TestFailureGroupsEmptyAndViewerHiddenLeg
      (empty census [] + viewer ?show=hidden stays the ordinary view:
      ignored, never an error, never a leak)
- [x] 3.3 B3 testRun-detail "milestone" field drift without a dated
      version cut — the 2026-11-09 cut + goldens landed with the
      fingerprint round (1ad33f6); this lane closed the remaining
      drift window: the goldens pinned only the null leg, so shape
      drift INSIDE the assigned block could never red the gate. Gate
      scenario extended (milestone-create / milestone-assign /
      testRun-detail-assigned steps; bare-204 bodies now pin as null;
      {var} substitution in step bodies), goldens regenerated
      (additive diff only, both versions), and
      TestMilestoneFieldCutPinned (internal/server/
      it_milestone_field_drift_test.go) pins the CUT ITSELF: registry
      carries 2026-11-09, its changelog documents the milestone block,
      and every supported version's golden carries BOTH wire legs
      (explicit null + assigned {name, source}) — red-probed on all
      three drift shapes (registry drop / null-leg drop / source rename)
- [x] 3.6 B6 importfmt perf-smoke zero-headroom budget breaches under
      multi-lane load — DELIVERED by this lane (MEASURE FIRST, then
      widen honestly): decomposition showed delivered service time
      stable at ~41s ±2% in every shape while ALL inflation is
      client-side scheduler residual (norace 0.24s idle → ~1.8s storm,
      race 1.6s → 5.9s; GOMAXPROCS irrelevant — the work is
      sleep-bound). The flat budgets are replaced by a measured-
      delivered budget: delivered/workers × overhead + slack (norace
      1.15× + 2s base; race 1.25× + 5s base; slack widens with
      ambient load — +8s / +24s per load unit above the quiet fraction,
      factor capped at 1.0; hard cap 2.5 / 4.2 × delivered/workers;
      a ≤2-worker collapse on a quiet box always reds, under
      saturating load the max-in-flight net carries it), so a slower or loaded box
      grows the budget with the work genuinely delivered. Pool-shape
      detection sharpened instead of weakened: max in-flight ≥
      workers-1 (load-immune, observed exactly 6 in every shape).
      Teeth proven: TestPerfSmokeBudgetRedsOnSerialWalk (width-1 walk
      exceeds the same budget). Full measurement table in
      internal/importfmt/parallel_perf_test.go's header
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
## 4. Ship

- [ ] 4.1 Review, fix round, commit by pathspec (orchestrator), archive
