# Tasks

## 1. Migration

- [x] hidden/hidden_by/hidden_at/hidden_reason/purge on testruns, test_results, test_cases (00027, partial hidden indexes, portable down)

## 2. API + audit

- [x] POST hide|unhide + DELETE aliases for run/result/case (routes_hiding.go; 202 + guidance on purge)
- [x] Scope table entries + role bundles: testruns:hide (maintainer+), testcases:hide (editor+) [FLAGGED shared wiring: auth tables]
- [x] Every action audited with before-values incl. counters (deferred post-commit — the single-connection write pool forbids in-tx audit writes)
- [x] SSE events testrun/result/testcase .hidden/.unhidden/.resurrected

## 3. The visibility seam

- [x] Query plane: compileTestRunWhere / resultsWhere / caseWhere / CaseHistory / Properties / Suggest / existence checks + RunVisible (hidden run = missing run)
- [x] Dashboards (widgetWhere + label bar), metrics history (visGate unconditional), exports/counts
- [x] Report synthesis: store.go results/priorTestRuns/caseHistory (store-side only — synthesize/routes_reports left to the parallel lane)
- [x] SSE tail filters hidden-run frames
- [x] Triage: consumer skips hidden results; queue reads carry the unconditional hidden tie; scope candidates exclude hidden
- [x] Case layer: computeCase hidden-aware (aggregates exclude hidden results/runs)

## 4. Option A (user-gated)

- [x] Result hide/unhide re-derives parent counters (RefreshVerdict live / RefreshCounters frozen); run hides touch nothing
- [x] Case maintenance rides the same transaction

## 5. Resurrection

- [x] ensureCase auto-unhides hidden cases on NEW ingest (audited actor=system, event test-case.resurrected)
- [x] Runs/results never resurrect (pinned by test)

## 6. Removed detection

- [x] stale_after_days project setting (validated shape, default 30, 0 disables)
- [x] CaseItem.stale facet + envelope stale_after_days

## 7. Snapshot plane

- [x] hidden section (runs/results/cases + purge markers, cap 50k, additive — no schema bump needed)
- [x] Import: clear-then-set, counter re-derivation, case maintenance (the deterministic rebuild replay)

## 8. Purge rides the retention ladder

- [x] GC: attachments/raw/results/runs OR-branches gated on hidden_at + grace; last-tier case purge (FK-safe); summary counts; live-run guard kept

## 9. Web

- [x] Run header hide/unhide/delete + result-row hide button (show=hidden deep links)
- [x] Case view hide/unhide/delete; cases view show-hidden toggle + stale chip; runs view show-hidden toggle + hidden/deleted badges

## 10. Docs

- [x] how-to/hiding.md + zensical nav
- [x] Spec delta specs/deletion-hiding/spec.md
