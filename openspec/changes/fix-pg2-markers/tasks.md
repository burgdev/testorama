# Tasks: fix-pg2-markers

## 1. PG-2 — the create race (must)

- [x] 1.1 Red: the concurrent first-sighting probe (8 parallel creates,
      distinct external_refs, fresh project, repeated rounds) — zero
      error responses (`internal/ingest/create_race_test.go`; the
      identity-race twin shares the harness). RED confirmed: the
      identity race reproduced the dead-tx 500 verbatim
      (`insert testRun: sql: transaction has already been committed or
      rolled back` → 500 internal)
- [x] 1.2 Fix: every create attempt runs on a fresh transaction
      (`createTestRunTx` + the bounded attempt loop,
      `internal/ingest/service.go`); lost project/identity races roll
      back and retry (the loop-top idempotent read lands identity-race
      winners, executor props included); SQLITE_BUSY folds into the
      same fresh-tx retry; residual races answer 503 `create-race-busy`
      with `Retry-After`, never a 500
- [x] 1.3 The touched ingest suites stay green (full package suite
      `-race` green, 244s; create/upload-focused runs green throughout)

## 2. The marker gaps (should)

- [x] 2.1 Red: `TestTreeCacheRepairInvalidation` — RED confirmed ("repair
      left the run's outbox marker unmoved — a cached tree stays stale
      forever")
- [x] 2.2 Red: `TestTreeCacheQuotaRowsDeleteInvalidation` — RED confirmed
      ("rows-tier delete left the run's outbox marker unmoved — the
      deleted leaf stays in the cached tree forever")
- [x] 2.3 Canonical event types `testrun.repair_applied` +
      `result.purged` (`internal/events/events.go`; neither is in the
      notify router's closed subscribable set — never routed; the SSE
      tail passes types opaquely)
- [x] 2.4 Fix: the repair emits one run-scoped marker event per affected
      run inside the collapse tx (`internal/ingest/repair.go`); the
      case layer still fires no status-changed events
- [x] 2.5 Fix: the quota rows-tier delete emits one run-scoped marker
      event per deleted row in the delete tx
      (`internal/ops/quota.go`: scan carries `r.testrun_id`;
      `quotaEmitResultPurged`); the exhaustion-suite expectations
      (RawMarked/RowsDeleted/attachment counts) unchanged and green

## 3. The filter case (cheap, honest)

- [x] 3.1 Red: `TestTreeCacheMilestoneFilterBypass` — RED confirmed
      ("milestone-entity filter populated the cache with 1 entries")
- [x] 3.2 Fix + code documentation: `filterMilestoneEntityDim` (AST
      walk) bypasses `testrun.milestone` / `testrun.milestone.status`
      filter shapes (`internal/query/tree.go` consults it;
      `internal/query/tree_cache.go` documents the bypass set and why
      `testrun.milestone.isnull` + `testrun.verdict` stay cacheable)

## 4. Verify + handoff

- [x] 4.1 `just build` + fmt/vet/lint clean (gofmt: zero files; build:
      ok; lint: exit 0, no findings in touched files)
- [x] 4.2 Focused suites for every touched package + the concurrent
      probe green under `-race` (ingest full 244s; ops full incl. the
      ladder suites; query tree-cache seams + write-path reds; events
      compiles into all)
- [x] 4.3 `just check` (lane gate): code-clean; the battery's residual
      failures are a rotating pre-existing set under host saturation —
      see evidence.md §Gates (each passes isolated; the FTS pin fails
      on PRISTINE HEAD under the same battery; the ops usage-trend
      date-rot — a fixed calendar date expiring out of the 7-day
      window on 2026-11-17, proven on pristine HEAD — was fixed in
      this lane as a zone-local test repair)
- [x] 4.4 Lane report: the reds, both fixes, the filter decision, gates
      evidence; every touched file listed
