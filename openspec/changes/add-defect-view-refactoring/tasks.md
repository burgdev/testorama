# Tasks: add-defect-view-refactoring

Design: design.md (claude-opus-5-5). Slices from §6. Zone law per slice;
shared wiring (routes.ts, api/types.ts, router/index.ts,
TestRunReportView.vue header) has exactly one owner at a time.

## S0 backend (BLOCKED until the rbac/orgs lane commits internal/server)

- [ ] GET /defects/{id}/occurrences (keyset; run name, branch, case
      name, duration, message first line, bodyDiffers) + adversarial
      tests (foreign-project ids, hidden runs, virtual-project 400,
      defects:write scope)
- [ ] GET /defects/{id}/timeline + batched GET /defects/timeline?ids=
      &runs=N (the registry sparkline source)
- [ ] GET /defects/{id}/activity (the triage log feed)
- [ ] POST /defects/{id}/merge {into, invalidate} - the ATOMIC merge
      (replaces the non-atomic client path; the design's finding 8)
- [ ] PATCH /defects/{id} {title?, category?} (inline rename)
- [ ] POST /mutes accepts defectId (Until-fixed mutes from the defect)
- [ ] GET /defects?result=<rid> (the report's known-defect chip)
- [ ] GET /defects/{id}/compare (the star pairing, rid-keyed; body
      digests split message/trace/other; envelope delta; keyset)
- [ ] OpenAPI + it_ tests for every endpoint above

## S1 shell split (can start once the defect-pattern-ui lane lands)

- [x] Cut DefectsView (2272 lines) into the §2.3 components with NO
      behavior change; useDefectsRoute (URL<->state, replace vs push);
      routes defects/defect-detail/defect-compare; nav.ts
      DETAIL_SECTIONS
- [x] ConsequenceStrip extraction; PatternEditor + MergeDefects adopt

## S2 workflows

- [x] StateStepper (5 chips; allowed transitions as buttons; 409
      impossible from the UI)
- [x] useDeferredAction (T1: hold 6s, undo sends NOTHING, flush on
      leave/pagehide/next action; keepalive fetch)
- [x] Every §1.3 action with the exact copy (T0/T1/T2 tiers); verify
      the dismiss reminting claim in the consumer before shipping
      (verified: the fingerprint unique index is partial on state=open,
      so a dismissed shape re-mints; verify-kind rows pin to anchor_at
      and never re-mint for the same fix — both copies shipped)
- [x] Link/unlink UI; mute-from-defect (Until fixed); queue + registry
      bulk; the keyboard map (§2.5)
      (Until-fixed expiry hidden until S0's POST /mutes defectId: the
      endpoint exists but silently ignores defectId, so a stand-in
      expiry would promise a lift it cannot run; queue bulk Category…
      absent: BulkSuggestions accepts only confirm/dismiss)

## S3 detail + the navigation loop

- [ ] OccurrenceTimeline (brushable; kills the N+1 run fetches),
      OccurrenceTable (paged, differs mark, row actions, multi-select),
      DefectActivity, age chips, registry sparklines, pagination
- [ ] ReturnChip + from on every outbound link (validated: defect
      routes, same project only); scrollBehavior savedPosition;
      sessionStorage scroll restore
- [ ] CaseDetailView Defects section; report header known-defect chip;
      Defects-tab deep links (report header ONLY - no Allure panes;
      screenshot pair to prove no drift)

## S4 defect compare

- [ ] DefectCompareView + OccurrenceRail + CompareTimeAxis + the
      PairHeader adapter; reuse PairDiffPane/DualReport/fetchResultDoc
- [ ] Base selection (oldest default, newest, any row); Split-these-off
      handoff into the PatternEditor

## S5 docs + spec

- [ ] docs/how-to/defects.md + zensical nav; the triage-defects spec
      delta (states, tiers, routes); lands with each slice (rule 6)
- [ ] Review (sonnet-5-5), fix round, commit, archive
