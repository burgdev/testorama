# Task list — add-run-verdict-known-fails

## 1. Backend

- [x] 1.1 Find where the run verdict lives today (query/service.go reads a
      verdict column; finish path sets it) — trace it, note the seam in the
      final message
- [x] 1.2 Derivation: unstable = fails exist AND all link to open defects;
      failed = any unknown fail; passed = zero fails; broken counts as
      fail; skipped never counts. Single source of truth function.
- [x] 1.3 Snapshot-at-finish: verdict + knownFails/newFails counters stored
      at the lifecycle=finished transition (defect state AT that moment);
      live read adds knownFailsResolvedSince without mutating stored values
- [x] 1.4 API: list/detail rows carry the counters; RSQL verdict==unstable
      and newFails>0; SSE testrun.finished carries verdict+counters; report
      status JSON
- [x] 1.5 Tests: each verdict branch; defect-resolved-after-finish (stored
      verdict unchanged, live badge counts); broken-with-link; all-known
      except one new; empty run (zero results — finished verdict = passed,
      honest); RSQL filters; SSE payload
- [x] 1.6 Docs: how-to triage/defects cross-link, API docs field list
- [x] 1.7 Review, fix, commit (orchestrator) — landed long ago, ledger catch-up

## 2. UI (rides the interactive web lane — steered when 1 lands)

- [x] 2.1 Amber unstable rows + verdict chips; "N new" emphasis; known/new — amber chip shipped in 056ee82 (ECharts batch), ledger catch-up
      split in run detail; knownFailsResolvedSince badge
