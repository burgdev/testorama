# ingest Specification — DELTA for fix-pg2-markers

## MODIFIED Requirements

### Requirement: Test run resolution and finish

Uploads MUST carry a resolvable external_ref (else 400 with guidance);
project-level batch uploads auto-finish the test run unless `?live=1` —
EXCEPT while the run's upload lease is warm (the ADDED lease requirement
below): the implicit batch finish never fires under a warm lease; the
uploader finishes explicitly (the lease handshake's close).

A chunked upload (one logical report split into bounded batches against
one testrun) keeps the same law per batch: intermediate chunks carry
`?live=1`; the FINAL chunk carries the finish semantics — the implicit
batch finish when no lease session is armed, or the explicit close when
one is. An intermediate chunk never finishes the run.

The run-creation handshake (the wrapper's create call that resolves
(project, external_ref) and first-sights the project) SHALL survive a
concurrent first-sighting race without surfacing an internal error:
every create attempt runs on its own transaction, and a lost race —
the project INSERT's unique violation or the (project, external_ref)
identity INSERT's unique violation — rolls back and retries on a
FRESH transaction (the retry's idempotent read lands the identity
race's winner). A race that survives the bounded attempts answers 503
with a stable machine code and `Retry-After` — the same honesty shape
as SQLITE_BUSY mapping — because sustained create contention is a
retryable state, not a server fault. (PG-2: the pre-fix code rolled
the attempt's tx back and fell through to the testRun INSERT on the
dead tx; 6 of 8 concurrent first-sighting uploads answered 500.)

#### Scenario: Batch upload finishes test run

- **WHEN** a batch upload succeeds without `?live=1` and the run has no
  warm upload lease
- **THEN** the test run lifecycle becomes `finished` with reason
  `implicit-batch`

#### Scenario: Warm lease suppresses the implicit batch finish

- **WHEN** a batch upload succeeds without `?live=1` on a live run whose
  upload lease was refreshed within the lease grace
- **THEN** the test run stays `live` (the upload session continues) and
  the batch's own response reports `lifecycle: live`

#### Scenario: Intermediate chunks never finish the run

- **WHEN** a chunked upload's intermediate chunk commits with `?live=1`
- **THEN** the run stays live and already-committed chunks are visible
  (progress per chunk); only the final chunk's landing can finish the run

#### Scenario: Concurrent first-sighting creates all succeed

- **WHEN** several clients create runs against the same FRESH project
  concurrently (each first-sighting the project, distinct
  external_refs)
- **THEN** every create returns a run view (created, or the idempotent
  path when an identity race lost) — never a 500 from a dead
  transaction; the losing project race re-runs its insert set on a
  fresh transaction

#### Scenario: Residual create contention answers 503, never 500

- **WHEN** a create race survives the bounded retry attempts
- **THEN** the response is 503 with a stable machine code and
  `Retry-After` — any non-CLI client (curl, CI plugin, reporter) can
  retry honestly

### Requirement: The duplicate collapse repair

A repair command SHALL collapse content-identical result rows within
each run (keeping the earliest per identity), recompute the affected
aggregates, and offer a dry-run mode.

A repair that collapses rows SHALL emit exactly ONE run-scoped
`testrun.repair_applied` outbox event inside the collapse transaction
(payload: the repair reason and the collapsed/case counts) — the
run's outbox marker (the ETag / tree-cache invalidation clock) must
move exactly when the run's shape changes. The case layer still fires
no status-changed events (a repair never replays history); the marker
frame is an invalidation signal, not a replay. A dry run writes
nothing, events included.

#### Scenario: Repairing a multiplied run

- **WHEN** the repair runs on a run with 2698 rows of which most are
  content-identical re-landings
- **THEN** the run collapses to its true result set and history
  shows one entry per real attempt per run

#### Scenario: The collapse moves the run's marker

- **WHEN** a repair pass collapses rows in a run
- **THEN** the run's MAX(event_outbox.id) marker advances (one
  `testrun.repair_applied` row carrying the run's id), and a
  response cached on the pre-repair marker is recomputed on the next
  request

#### Scenario: Dry-run writes nothing

- **WHEN** the repair runs in dry-run mode
- **THEN** no rows are hidden and no outbox rows are written
