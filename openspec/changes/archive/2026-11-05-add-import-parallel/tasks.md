# Tasks

- [x] 1.1 The worker pool (order-preserving, cancel-safe, knob)
      (verified landed: orderedPool + knob + all four walks —
      add-review-hygiene task 10 re-verification; every sub-item was
      already ticked, only the parent bookkeeping had lagged)
  - [x] orderedPool primitive: bounded reorder window, walk-order
        emission, single-goroutine sink, byte-claim damper
        (internal/importfmt/parallel.go)
  - [x] Options.Concurrency + TESTORAMA_IMPORT_CONCURRENCY
        (default 6, bounds 1-16; config validates at boot,
        importfmt resolves defensively for the CLI lane)
  - [x] Wired into: allure-results walk, junit walk, allure2 case
        pass + attachments, allure3 records + attachments
- [x] 1.2 The estimate pagination/count fix (verified landed —
      add-review-hygiene task 10; sub-items were already ticked)
  - [x] Listing walk skips unlistable subtrees, counts the rest,
        marks partial counts ~ (never a partial-exact lie)
  - [x] Static-report projection samples index cases and
        extrapolates attachments (~-marked, evidence in notes)
- [x] 1.3 Tests + the perf smoke (verified landed —
      add-review-hygiene task 10; sub-items were already ticked,
      including the race-hammer and both perf budgets)
  - [x] Emission order under jittered latency == serial order
  - [x] Cancel-mid-walk drains and returns context.Canceled
  - [x] Knob bounds (importfmt + config)
  - [x] Estimate: unlistable-subdir skip, a2/a3 attachment
        projection, no-samples fallback, over-cap sample exclusion
  - [x] Perf smoke: 2000 files @20ms — pooled(6) 9.98s under race
        standalone vs 40s serial floor (4.0x; norace budget 8s = ≥5x,
        race budget 20s = ≥2x under full-suite load)
  - [x] Byte-window damper + race-hammer (300 files, 16 workers)
- [x] 1.3a Adversarial-review fix round: all four findings (pool
      data race, partial-listing exactness, over-cap sample parse,
      zero-Concurrency wiring) verified FALSE against the landed code
      with invariant comments + pinning tests added; one REAL finding
      fixed — the remoteimport failure fixture's unsynchronized
      `healed` flag raced under concurrent fetches (atomic CAS now);
      tarFetcher's shared staged file got an Open→Close lock (the
      pool never overlaps staged archives — local file, no latency).
- [x] 1.4 Review (claude-sonnet-5-5) inline → all findings closed → commit → demo (no UI change, binary rebuilt) → archived
