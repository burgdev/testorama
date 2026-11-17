# Design: fix-pg2-markers

## 1. The create race (PG-2)

`CreateTestRun` first-sights a project inside the create transaction:
when the project does not exist yet it INSERTs the projects row, and a
concurrent creator winning that insert surfaces a unique violation. The
old code treated that violation as "the race resolved itself" —
`_ = tx.Rollback()` then FALL THROUGH — but the fall-through continued
on the rolled-back tx: the testRun INSERT (or the executor-props
upsert after an identity-race loss) failed with `sql: transaction has
already been committed or rolled back` → client-visible 500. On
Postgres, 6 of 8 concurrent first-sighting uploads hit it; SQLite only
rarely hits the interleave (single serialized writer) but executes the
same dead-tx code when it does.

The fix restructures the create into a bounded attempt loop:

- the idempotent read (`loadTestRunByRef`) runs at the TOP of every
  attempt — an identity-race loss means the winner's row is committed
  (a unique violation only surfaces after the winner's commit), so the
  retry lands the idempotent path, executor props included (claiming
  semantics preserved);
- each attempt begins its OWN transaction; a unique violation on the
  projects insert OR the testruns insert rolls back and returns the
  sentinel `errCreateRaceLost` — never a fall-through;
- the next attempt re-runs the idempotent read, then a fresh create in
  which the project now exists (the project-race loser skips the
  project insert entirely — the in-tx existence check sees the
  winner's committed row);
- a race that survives the bounded attempts (4) answers 503
  `create-race-busy` with `Retry-After` — the same honesty shape as
  the landed SQLITE_BUSY mapping (ingest spec: "busy-class … never an
  opaque 500"), because sustained create contention is a retryable
  state, not a server fault.

Non-goals: no changes to idempotent-create semantics, executor-props
claiming, mint-space resolution, or the virtual-project refusal — the
loop only replaces the tx lifecycle around them.

## 2. The marker events

The B5-08 tree cache keys built tree responses on
`MAX(event_outbox.id) WHERE testrun_id = ?` — "invalidation IS the
outbox, with no new write-seam hooks to maintain". Two write families
violated that premise by design or omission:

- the upload-duplicates repair hid rows, re-threaded is_latest and
  re-derived counters while deliberately emitting NO events ("a repair
  must not replay history" — the original no-events ruling was about
  the CASE layer's status-changed frames);
- the quota rows-tier ladder hard-deletes result rows in per-row
  transactions that never touch the outbox.

Fix: each path emits a run-scoped marker frame INSIDE its transaction:

- `testrun.repair_applied` — ONE per affected run per repair pass,
  payload `{reason: "upload-duplicate-repair", collapsed, cases}`. The
  case layer still fires no status-changed events (history is never
  replayed); this single frame is a cache-invalidation signal, not a
  replay.
- `result.purged` — one per hard-deleted result row, payload
  `{resultId, via: "quota"}`. The rows tier deletes page-by-page under
  quota pressure; per-row frames give each affected run exactly the
  marker movement its tree needs.

Both types are absent from the notify router's closed subscribable
set (never routed), and the SSE tail passes event types through
opaquely (frame = payload + type/project/testrun context) — new types
are additive on every consumer plane. The raw-tier marks
(`raw_deleted_at`) do NOT reshape a tree (the tree query never reads
the raw columns) and emit nothing.

Consistency law (pinned by the red tests): any committed transaction
that changes a run's classic-grouped tree shape MUST leave the run's
outbox marker moved. After this change the known write families all
comply: ingest, hide/unhide, flaky marks, finish/gate, milestone
assign/clear, repair, quota row deletes.

## 3. The filter case — bypass, not key-extension

A filtered tree's cache key already includes the filter string; the
risk is a filter whose SEMANTICS depend on data that moves without the
run marker. Audited per filter dimension:

- results-grammar fields (status, name, message~=, …): every write
  path moves the marker (ingest, hide, repair, quota after §2);
- `testrun.verdict` / counters: every verdict-writing transaction
  emits (ingest commit, implicit/explicit/heartbeat finish + gate
  outcome, hide re-derive, repair after §2; the counters are a
  finish-time snapshot that never rewrites);
- `testrun.milestone.isnull`: tracks the assignment — `emitMstEvent`
  already carries the run (the run-detail ETag seam's own fix);
- `testrun.milestone` (name/alias match) and `testrun.milestone.status`:
  depend on milestone ENTITY state (rename, status flip) and the
  per-request @current/@previous token resolution — NONE of it moves
  any run marker. Emitting on changed dimensions would fan events onto
  every affected run per entity edit (the write-seam hook the cache
  was designed to avoid); keying each dependency's own clock needs a
  clock per dimension that does not exist.

Cheapest honest option: these two filter shapes BYPASS the cache, the
same design move as defect mode and custom tokens ("their invalidation
clocks do not exist yet; documented in the code"). The bypass walks
the parsed filter AST (the parse already happens per request, just
after the lookup — it moves before it); any `testrun.milestone` /
`testrun.milestone.status` reference makes the request a per-request
compute. Milestone-filtered trees are rare; unfiltered and
plain-status-filtered trees (the hot paths) stay cached.
