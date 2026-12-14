# Proposal: fix-pg2-markers — the PG-2 create race + the tree-cache marker gaps

## Why

The B5 tier review's Postgres re-run
(`openspec/changes/add-fable-deep-review/block-5-evidence.md`, §Postgres
re-run) left one MUST and a pair of SHOULDs against the tree cache that
landed in the same block:

1. **PG-2 (must, new bug, PG-shaped but dialect-independent).** 8
   concurrent first-sighting creates on a fresh project: 6 of 8 died
   with `insert testRun: sql: transaction has already been committed or
   rolled back` (the CLI's silent retry hid them; any non-CLI client —
   curl, a CI reporter plugin — sees a 500 on an ordinary sharded-CI
   start). Mechanism: `CreateTestRun` loses the concurrent
   PROJECT-insert race, rolls the attempt's tx back, then falls through
   to the testRun INSERT on the dead tx. The same code path executes on
   SQLite whenever two first-sighting creators interleave (the losing
   side rolls back explicitly before continuing) — only the single
   serialized writer makes the window rare there.
2. **The marker gaps (should).** Two write paths reshape a classic-
   grouped tree without bumping the run's outbox marker
   (`TestRunETag` = MAX(event_outbox.id) for the run — the B5-08 tree
   cache's ONLY invalidation clock): the upload-duplicates repair
   (`repair.go` — hides rows, re-threads is_latest, re-derives counters,
   deliberately emitted no events) and the quota rows-tier hard delete
   (`ops/quota.go` — deletes result rows in their own txs). A cached
   tree survives both unchanged: viewers keep seeing collapsed-away
   rows and quota-deleted leaves until some unrelated write bumps the
   marker.
3. **The filter case (cheap, honest).** A verdict/milestone-FILTERED
   tree can go stale the same way when only the filter's underlying
   dimension changes without the marker. Verdict writes all ride
   marker-moving transactions (ingest, hide, finish, gate, repair after
   this change); milestone ASSIGNMENT already emits run-scoped events
   (`emitMstEvent`). The surviving gap is the milestone ENTITY plane:
   a rename, a status flip, or an @current/@previous token shift moves
   no run marker, so a cached `testrun.milestone==…` /
   `testrun.milestone.status==…` tree serves stale data.

## What Changes

- `internal/ingest` — `CreateTestRun` runs each attempt on a FRESH
  transaction: a lost project-insert race or a lost
  (project, external_ref)-identity race rolls back and retries (the
  loop's idempotent read lands the winner's row for identity races);
  a residual race after the bounded attempts answers 503 with a stable
  code, never a 500.
- `internal/ingest` — the duplicate-collapse repair emits ONE
  run-scoped `testrun.repair_applied` outbox event inside the collapse
  transaction (the case layer still fires no status-changed events —
  history is never replayed; the marker frame is not history).
- `internal/events` — two canonical types: `testrun.repair_applied`
  and `result.purged` (both run-scoped marker frames; neither is in the
  notify router's closed subscribable set, and the SSE tail passes
  event types through opaquely).
- `internal/ops` — the quota rows-tier delete emits one run-scoped
  `result.purged` event per hard-deleted result row, in the same
  transaction as the delete (the marker moves exactly when a cached
  tree's leaf set changes).
- `internal/query` — tree shapes whose filter references a milestone
  ENTITY dimension (`testrun.milestone`, `testrun.milestone.status`)
  bypass the response cache, joining the existing defect-mode and
  custom-token bypasses: their invalidation clock does not exist.
  `testrun.milestone.isnull` and `testrun.verdict` filters stay
  cacheable (assignment and verdict writes move the marker).

## ZONES

`internal/ingest` + `internal/ops` + `internal/query` + `internal/events`.
The web zone is untouched.

## evidence

- Red (PG-2): the concurrent first-sighting probe — 8 parallel
  `CreateTestRun` calls, distinct external_refs, a fresh project per
  round — asserts zero error responses; before the fix it reproduces
  the dead-tx 500s on SQLite through the explicit-rollback seam.
- Red (markers): for each path (repair apply, quota rows-tier delete)
  a warmed tree is re-requested after the write; the response must be a
  fresh compute reflecting the new data (before the fix the cached
  pointer is served).
- Red (filter): a milestone-filtered tree must not populate the cache;
  a milestone rename then changes the answer (before the fix the stale
  cached shape is served).
