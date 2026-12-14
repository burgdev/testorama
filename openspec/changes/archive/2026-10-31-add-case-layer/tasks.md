## 1. Aggregates

- [x] 1.1 Aggregate tables + incremental update on result ingest / launch finish
- [x] 1.2 Flaky rollup (spec-01 definition), duration stats, regression/recovered detection
      feeding case.status_changed kinds

## 2. Reconcile

- [x] 2.1 Nightly reconcile job (full recompute + diff + drift metric/warning)
- [x] 2.2 Rebuild integration: aggregates recompute deterministically (ties into storage-ops
      parity test)

## 3. Tests & commit

- [x] 3.1 Integration: aggregate correctness on a scripted scenario (incl. retries,
      late results), reconcile drift detection, event kinds end-to-end
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
