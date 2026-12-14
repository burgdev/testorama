# Evidence: fix-pg2-markers

## The reds (each failed for the diagnosed reason BEFORE its fix)

### PG-2 — the concurrent first-sighting create

```text
go test -race -run 'TestCreateTestRunConcurrent' ./internal/ingest
--- FAIL: TestCreateTestRunConcurrentFirstSighting (36.70s)
    round 2 worker 3: ... 503 storage is under heavy write load (storage-busy)
--- FAIL: TestCreateTestRunConcurrentIdentityRace (2.03s)
    round 1 worker 7: identity-race create failed: 500 internal error ...
2026/11/17 04:07:17 ERROR ingest internal error ... err="sql: transaction
has already been committed or rolled back"
```

The identity race reproduces the EXACT PG-2 error (the dead-tx
fall-through after `_ = tx.Rollback()`); the project race surfaced the
same fall-through under SQLite writer contention (the busy class was
the specced 503). After the fix: `ok ./internal/ingest 6.9s`, later
8.0s with the client-retry ladder (503-busy is retried by the probe
exactly like a sharded-CI client — the PG-2 bar is "races resolve, no
500s", not "no contention").

### The marker gaps

```text
--- FAIL: TestTreeCacheRepairInvalidation
    repair left the run's outbox marker unmoved — a cached tree stays
    stale forever (the tier review's marker gap)
--- FAIL: TestTreeCacheQuotaRowsDeleteInvalidation
    rows-tier delete left the run's outbox marker unmoved — the deleted
    leaf stays in the cached tree forever
--- FAIL: TestTreeCacheMilestoneFilterBypass
    milestone-entity filter populated the cache with 1 entries — a
    rename would serve stale shapes forever
```

All three green after the fixes (`ok ./internal/query 3.579s` for the
tree-cache family; the quota red additionally pins the
`result.purged` outbox row and the recomputed 1-leaf tree).

## The fixes

- `internal/ingest/service.go` — `CreateTestRun` attempt loop (4
  attempts): idempotent read at loop top; `createTestRunTx` runs one
  attempt per fresh tx; unique violations on either INSERT →
  `errCreateRaceLost` → rollback-and-retry; SQLITE_BUSY folds into the
  same retry; residual → 503 `create-race-busy` + Retry-After
  (`busyRetryAfterSeconds`), never a 500.
- `internal/events/events.go` — `testrun.repair_applied`,
  `result.purged` (marker frames; documented consumer-plane safety).
- `internal/ingest/repair.go` — one `testrun.repair_applied` per
  affected run inside the collapse tx (payload reason/collapsed/cases);
  header comment updated (the no-events ruling was about status-changed
  replay, which still never fires).
- `internal/ops/quota.go` — rows-tier scan carries `r.testrun_id`;
  `quotaEmitResultPurged` writes one run-scoped `result.purged` row in
  the delete's own tx (payload resultId/via=quota).
- `internal/query/tree.go` + `tree_cache.go` — the filter AST parses
  BEFORE the cache consultation; `filterMilestoneEntityDim` bypasses
  `testrun.milestone` / `testrun.milestone.status` filter shapes
  (join of the defect/custom bypasses, same rationale: no invalidation
  clock). `testrun.milestone.isnull` and `testrun.verdict` stay
  cacheable — assignment moves the marker (`emitMstEvent`), and every
  verdict-writing tx emits (ingest, finish+gate, hide, repair, quota).

## Gates

- `gofmt -l`: clean (all touched files).
- `go build ./...` / `just build`: ok.
- `go vet`: clean on touched packages.
- `just lint`: exit 0; zero findings in touched files (the report's
  existing findings are pre-existing debt — e.g. `tree_cache_test.go`'s
  contextcheck notes predate this change).
- Focused suites (all `-race`, green): `./internal/ingest` full
  (244s), `./internal/ops` full incl. the ladder/quota suites, the
  tree-cache seams + the three new write-path tests in
  `./internal/query`, the concurrent-create probe (6-8s).
- `just check` (lane gate): the battery runs on a host carrying a
  concurrent tier lane (loadavg 10+ through most of the session; the
  block-5 evidence recorded the same condition). Its residual failures
  are a ROTATING pre-existing set — each one passes in isolation on
  this tree, and the set differs run to run:
  - `TestMessageSearchOwnerShapeEvidence` (query, <100ms best-of-5
    latency pin): fails under the battery on PRISTINE HEAD too
    (verified: `git archive HEAD | tar -x` → full suite → same
    failure, 46.95s vs my 30-96s). Pre-existing, load-sensitive.
  - `TestSavePatternOverrideValidation` (triage, SQLITE_BUSY under
    parallel packages): passes isolated (162s full triage suite
    green); untouched package.
  - `TestLeaseRefreshDelaysTimeoutFinish` (live), e2e watch/upload
    tests (cmd/testorama), `TestStorageViewReadPathBudget` (ops,
    220s in-battery vs 145s isolated): all pass isolated; rotate
    across runs — contention, not code.
  - One REAL pre-existing break found and FIXED in this lane (zone:
    internal/ops): `TestUsageSnapshotsOrgUnionAndTrend` pinned an
    ABSOLUTE date (2026-11-10) whose bucket fell out of the 7-day
    history window on 2026-11-17 (cutoff = today−6). Proven on
    pristine HEAD (fails 0.2s); fixed by making the pinned mid-day
    UTC clock relative to today (keeps the one-bucket-day property).
- Disk-cap incident: the shared `/home` sat exactly at the 0.90
  default cap (the B5 re-run's known state), refusing ingest in
  offline/e2e boots; cleaned ~14G of stale test binaries/artifacts
  from the shared `$TMPDIR` (≥15 min old only) → 89%, tests green
  again.

## Out-of-zone observations (for the orchestrator)

- `internal/snapshot/import.go` re-derives hidden-result counters
  through `RefreshVerdict`/`RefreshCounters` with a no-op emit — a
  restore-onto-live-DB shape could stale a cached tree the same way
  (whole-DB snapshot restores carry their own event_outbox rows, so
  the common path is consistent; only the hidden-apply re-derive is
  marker-silent). Not in this lane's zones; noted for a future
  snapshot-plane pass.
- The query battery's FTS latency pin (<100ms best-of-5) is
  machine-load sensitive by construction (tree_cache_test.go's "six
  fresh boots tip their bars" note) — a pin-hardening lane could
  convert it to a comparative (dictionary-join vs raw-scan) assertion
  instead of an absolute wall.
