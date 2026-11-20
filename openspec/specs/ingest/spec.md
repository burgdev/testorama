# ingest Specification

## Purpose
TBD - created by archiving change add-core-data-plane. Update Purpose after archive.
## Requirements

### Requirement: Idempotent ingest
Uploads SHALL be idempotent per (test run, filename) + content hash; changed content for the
same filename stores a new immutable raw version without double counting.

#### Scenario: Re-upload identical batch
- **WHEN** the same results directory is uploaded twice to the same test run
- **THEN** counters are unchanged and the second response reports no-op per file



### Requirement: Format registry with allure2 and JUnit

The ingest format registry MUST parse allure2 and JUnit inputs across
local, mounted, and remote-fetched sources. Remote sources MUST classify
through the import-format registry (`allure-results`, `allure2-report`)
whose transformed output enters the same idempotent ingest pipeline; the
two registries share result identities but not sniffing logic.

#### Scenario: Malformed label tolerated

- **WHEN** a result carries a malformed label
- **THEN** ingest keeps the well-formed labels and records the rejection

#### Scenario: Imported report results enter the same pipeline

- **WHEN** results arrive via remote import instead of batch upload
- **THEN** they pass the same parsing, dedupe, and testrun-resolution
  path as batch results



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



### Requirement: Raw storage
Uploaded file bytes SHALL be staged to the run's raw plane append-only (immutable
versions, registry hash always matching bytes) — with the single-copy + single-record
exception: an attachment-class file (no parsed results/props/globals — the binary
payloads results reference) referenced by a result in the SAME batch SHALL be stored
exactly once, content-addressed on the blob plane, AND SHALL NOT mint an upload_files
registry row — the blob plane's refcount plus the attachments row ARE the record
(add-storage-v3). Files needed for re-parse (result JSONs of every format), context
files, globals, parse failures (quarantine), orphans and late arrivals keep their
raw copies AND registry rows exactly as before. Legacy blob-keyed registry rows
written by earlier builds remain readable through the registry lookup (cross-batch
linking on upgraded DBs); raw retention SHALL NOT delete blob-keyed objects (the
blob plane's refcount sweep owns those bytes — one copy, one TTL).

#### Scenario: One batch, result plus its attachment
- **WHEN** a batch uploads a result file and the attachment file it references
- **THEN** the attachment's bytes exist once (the content-addressed blob), no raw
  copy is written, and no upload_files row exists for it — the attachments row +
  blobs refcount are the record

#### Scenario: Classification keeps re-parse anchors
- **WHEN** a batch uploads result JSONs, context files (executor.json,
  environment.properties, categories.json), *-globals.json, an unparsable file,
  an unreferenced binary, or an attachment with no same-batch referencing result
- **THEN** every one of those keeps its raw copy and its upload_files row — only
  same-batch-referenced attachment-class files skip the registry

#### Scenario: Identical re-upload of a registry-skipped attachment
- **WHEN** the same batch content is re-sent (network retry, uncleaned dir)
- **THEN** every file reports noop — result files against their registry
  rows, the attachment against its ATTACHMENTS-plane anchor (a live
  attachments row for the same hash in the run); the blob dedupes, the
  attachments row does not duplicate, and the blobs refcount does not
  move. No upload_files row is minted on either upload.

#### Scenario: Cross-batch registry read (legacy rows)
- **WHEN** a later batch's result references an attachment stored by an earlier
  batch AND a registry row exists (legacy blob-keyed row, or a late-arrival raw
  row)
- **THEN** the registry lookup resolves the bytes from the blob/raw plane; a
  registry-skipped file (no row) honestly misses and its declared ref stays
  inert — real adapter attachment sources are unique per attach event

#### Scenario: Late or orphan binaries keep raw copies
- **WHEN** an attachment-class file arrives with no same-batch referencing result
- **THEN** its raw copy is staged exactly as before (no behavior change)

#### Scenario: Raw purge spares blob-keyed rows
- **WHEN** the retention sweep walks a run's registry rows for raw deletion
- **THEN** blob-keyed rows lose their registry rows but their blob objects are
  untouched (refcount-governed), while raw-keyed rows delete their objects as
  before; registry-skipped files contribute nothing to the sweep (no row, no
  object — nothing leaks)



### Requirement: Upload lease (the uploader handshake)

A live test run SHALL support an upload lease — a per-run "an uploader
session is in flight" signal — scoped by run id (external_ref resolution
unchanged), with the lifecycle: explicit begin opens it (or the first
lease-carrying batch opens it), every lease-carrying batch refreshes it,
every batch refreshes it while open, tus activity (creation, PATCH,
completion) refreshes it where the tus path feeds the same run, the
heartbeat endpoint refreshes it while open, and the uploader's explicit
finish (or lease lapse) ends it. The lease grace MUST equal the
heartbeat timeout (one inactivity law, one knob).

#### Scenario: Explicit begin opens the lease

- **WHEN** `POST /api/v1/projects/{p}/testruns/{t}/upload-lease` hits a
  live run of that project
- **THEN** the run's lease refresh timestamp is stamped, the response
  carries the grace window in ms (so clients pick a refresh cadence),
  and a `testrun.upload_started` event lands on the SSE stream

#### Scenario: Begin refuses non-live runs

- **WHEN** the lease endpoint hits an unknown run, a run of another
  project, or a finished/closed run
- **THEN** the answer is 404 (unknown/foreign run) or 409
  `testRun-not-live` (finished/closed) — the heartbeat endpoint's
  refusal shape

#### Scenario: Lease-carrying batch opens or refreshes

- **WHEN** a batch POST carries `X-Testrun-Lease: 1`
- **THEN** the resolved run's lease refresh timestamp is stamped in the
  same transaction (opening the lease when none was open) while the run
  is live

#### Scenario: Batch without the header refreshes a warm lease

- **WHEN** any batch lands on a live run with a warm lease (no header)
- **THEN** the lease refresh timestamp advances (batch activity is
  uploader activity of a live session); a COLD lease is not refreshed
  by a headerless batch — that upload runs the classic lane (implicit
  finish included) and never resurrects a dead session into a
  live-forever run; on a finished run nothing changes (straggler
  semantics unchanged)



### Requirement: Lease lapse is honest

A lease that stops being refreshed SHALL go cold after the grace window
and hand over to the existing heartbeat/timeout law: the staleness finisher
finishes the run with reason `timeout` — never a forever-live zombie.
While the lease is warm the timeout finisher MUST NOT fire: the lease
refresh counts as testrun activity, so an upload paused between batches
longer than every batch-derived timeout stays live and `uploading` for
as long as its uploader keeps the lease refreshed.

#### Scenario: Killed uploader lapses inside the grace window

- **WHEN** an uploader dies mid-session and its lease is not refreshed
  for longer than the heartbeat timeout
- **THEN** the finisher finishes the run with `finish_reason: timeout`
  within the timeout plus one sweep interval

#### Scenario: Refreshed lease outlives batch-quiet periods

- **WHEN** a live leased run's last batch is older than the heartbeat
  timeout but its lease was refreshed within the grace
- **THEN** the finisher leaves the run live (lease refresh is activity)



### Requirement: The result writer resolves failure texts through the dictionaries

The ingest write path SHALL resolve every non-empty result
message/trace to its dictionary hash at insert time — sha256 of the
text in Go, `INSERT … ON CONFLICT (hash) DO NOTHING` into the
dictionary with no read-back — and write `message_id`/`trace_id`
alongside the raw columns (dual-write). A batch-local memo SHALL
collapse the per-report repeats (the specimen: 802 results over 145
distinct texts attempt at most 145 dictionary inserts per dictionary),
and the dictionary insert SHALL share the batch transaction (a
dictionary failure rolls back with the batch, exactly like a label
insert). Empty texts write '' ids and never touch the dictionary. On
SQLite the dictionary insert SHALL keep the FTS index in sync through
the dictionary's own triggers (the writer never touches the FTS
tables).

#### Scenario: dedupe within a report

- **WHEN** one upload batch carries 802 failed results over 145
  distinct messages
- **THEN** the messages dictionary gains exactly 145 rows and every
  result row carries the matching message_id

#### Scenario: same text across runs

- **WHEN** a later run repeats a message an earlier run already stored
- **THEN** the dictionary insert conflicts away and both runs' results
  reference the one row



### Requirement: Per-run upload content dedup

The direct upload path SHALL skip a result file whose content hash
already landed in the same testrun (counted as deduped in the
response), and SHALL land files with new content normally.

#### Scenario: Uploading the same directory twice

- **WHEN** the same report directory uploads twice to the same
  testrun
- **THEN** the second upload imports 0 results and reports every
  file as deduped; the run keeps exactly one result set

#### Scenario: A real retry still lands

- **WHEN** a result file carries changed content (different status,
  timing, or message) for a case already in the run
- **THEN** it lands as a new result and renders as a retry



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



### Requirement: File-derived properties land from every batch

`environment.properties` (and every file-derived property source) MUST
attach to the testRun from EVERY batch that carries it — the ingest
commit collects the batch's file-derived properties and upserts them
idempotently (`ON CONFLICT … DO UPDATE` for `source=file` rows). The
write never fires only at run mint or only on the first batch: a
multi-batch import whose walker order puts the property file in a LATER
batch (hex-named result files sort before `environment.properties`; the
report walkers emit widgets-derived properties in the FINAL batch, after
every record) must land those properties exactly as a single-batch
import would. Wrapper executor context still claims its keys on arrival
(any batch); file props fill the rest.

#### Scenario: Multi-batch raw-results import keeps environment.properties

- **WHEN** a results directory larger than one sink batch (e.g. 600
  hex-id result files + `environment.properties`, three 256-file batches,
  the env file in the LAST batch) imports through the streaming sink —
  each batch landing through the real ingest path, the run late-bound
  after the first batch, live throughout, finished explicitly at the end
- **THEN** the finished run carries every `environment.properties` key
  as a `source=file` property row

#### Scenario: Generated-report import keeps widget-derived properties

- **WHEN** a generated report imports in multiple batches and its
  environment widget (`widgets/allure_environment.json` /
  `widgets/environment.json` → `environment.properties`) is emitted in
  the FINAL batch — after every result record
- **THEN** the run carries the widget-derived keys as `source=file`
  property rows

#### Scenario: A later batch's re-uploaded file properties update in place

- **WHEN** a property file re-lands in any batch with changed values
  (a CI retry reusing the run)
- **THEN** the `source=file` rows update in place (the existing DO
  UPDATE law), one row per (testRun, key, source)



### Requirement: Batch size cap

The server SHALL cap the number of files one ingest batch may carry
(`[limits] max_batch_files`, default 20,000), refusing an over-cap
batch with a **400 `batch-too-large`** that names the cap and the
chunking guidance, plus an `X-Max-Batch-Files` response header. The
cap is enforced at the HTTP routes (hot-reloadable limits) and at the
ingest seam (boot-time options) so every transport — foreign HTTP
clients, volume mappings, import jobs — gets the same bound. The
shipped CLI chunks below the default (2,000 files per chunk) and
adapts on refusal by re-chunking under the advertised cap.

Rationale (Block 5 B5-01): one batch is one write transaction; an
uncapped batch holds the instance-global SQLite writer for minutes
(288s–1,197.5s measured at the 50k shape), stalls every other write
on the instance, and grows the WAL un-checkpointable mid-transaction.

#### Scenario: A foreign client exceeds the cap

- **WHEN** a client POSTs a batch carrying more files than
  `max_batch_files`
- **THEN** the response is 400 `batch-too-large`, the message names
  the cap and the chunking guidance (split into smaller batches; the
  CLI chunks automatically), and `X-Max-Batch-Files` carries the cap

#### Scenario: A batch at the cap ingests normally

- **WHEN** a batch carries exactly `max_batch_files` files
- **THEN** it ingests exactly like any other batch — the cap refuses
  only strictly larger batches

#### Scenario: The CLI adapts to a lower operator cap

- **WHEN** the server refuses a chunk with `batch-too-large` and the
  advertised cap is below the CLI's current chunk bound
- **THEN** the CLI re-plans its remaining chunks under the cap and
  retries once; a single result+attachment unit larger than the cap
  fails with guidance (raise the server cap or split the directory)
  instead of looping



### Requirement: Landed-hash probe (the resume seam)

The server SHALL answer a content-hash probe for a testrun: given a
set of sha256 hashes, it returns the subset that already landed in
that run — the per-run content-dedup identity, the union of
`upload_files` rows with a stored status (noop shadow rows never
landed) AND the run's live `attachments` rows by hash (blob-plane
landings keep no registry row; the attachments plane is their record;
tombstoned refs do not count — their bytes may be GC'd and a re-send
is a legitimate re-store). The probe lets a resuming uploader skip
already-committed files client-side instead of re-POSTing them —
results AND attachment bytes alike: a re-run after a mid-upload
failure writes no new `upload_files` shadow rows for landed work,
re-sends zero bytes for landed attachments, and only the remaining
chunks are transmitted.

#### Scenario: The probe after a partial upload

- **WHEN** an upload was interrupted after some chunks committed, and
  the uploader probes the run's landed hashes
- **THEN** the answer contains exactly the hashes whose bytes landed
  in that run (stored registry rows in that run, plus hashes with a
  live attachments row in that run), and nothing from other runs

#### Scenario: The probe answers blob-plane attachments

- **WHEN** a chunk committed a result file plus its attachment (the
  attachment landed on the blob plane, no `upload_files` row), and a
  resuming uploader probes the attachment's hash
- **THEN** the probe answers the hash — the CLI skips the attachment
  file and re-POSTs zero attachment bytes for landed chunks

#### Scenario: Tombstoned attachment bytes are not landed

- **WHEN** every `attachments` row carrying a hash in the run is
  tombstoned (retention-deleted)
- **THEN** the probe does not answer that hash — the bytes may no
  longer exist; a re-send is a legitimate re-store

#### Scenario: The probe on an unknown run

- **WHEN** the probe names a testrun that does not exist in the
  project
- **THEN** the response is the run-not-found 404 envelope

#### Scenario: The probe is additive

- **WHEN** an older server answers 404 for the probe route
- **THEN** the uploader degrades to today's idempotent full re-POST
  (server-side dedupe absorbs it) — resume is an optimization, never
  a requirement



### Requirement: Pushed projects resolve a space

The system SHALL resolve a newly minted project's space at push time:
an explicit push parameter wins; else a token-scoped space; else the
pushing identity's single space; else ungrouped. An identity with
multiple spaces and no explicit choice SHALL receive a clear error
naming the spaces.

#### Scenario: The single-space user's first push

- **WHEN** a user belonging to exactly one space pushes results for an
  unknown external_ref
- **THEN** the minted project carries that space

#### Scenario: The explicit space on push

- **WHEN** the push carries a space (slug or id) the identity may use
- **THEN** the minted project carries that space, the explicit choice
  winning over any default

#### Scenario: The multi-space user without a choice

- **WHEN** a user belonging to multiple spaces pushes without an
  explicit space
- **THEN** the push fails with an error naming the spaces



### Requirement: SQLite lock contention surfaces as 503 Retry-After, never 500
The ingest plane SHALL classify SQLite lock contention (SQLITE_BUSY, the
517 snapshot form) distinctly from internal errors: a busy-class failure
that survives bounded retry answers **503** with a `Retry-After` header and
a stable machine code — never an opaque 500 — because contention under
ordinary sharded-CI upload concurrency is a normal, retryable state, not a
server fault.

#### Scenario: The post-commit attachment lane retries busy
- **WHEN** the post-commit attachment store hits SQLITE_BUSY (the single
  SQLite writer is held by a concurrent batch)
- **THEN** the lane restarts with the same bounded busy-retry the batch
  commit seam uses before any error surfaces

#### Scenario: Residual busy answers 503 with Retry-After
- **WHEN** a busy-class error survives the bounded retry and reaches the
  client
- **THEN** the response is 503, carries `Retry-After`, and names the
  storage-busy class — any non-CLI client (curl, CI plugin, reporter)
  can retry honestly

#### Scenario: Background jobs retry busy without error outcomes
- **WHEN** a registry job (state-snapshot, analytics rollup, GC, quota)
  hits SQLITE_BUSY during its pass
- **THEN** the pass retries in place, and a residual busy records a
  `busy` outcome (warn-level, counted) rather than `error` — the next
  tick retries naturally and operators do not page on lock contention



### Requirement: Lone re-send of linked attachment bytes is a blob-plane noop

The ingest staging SHALL treat an attachment-class file (parsed as
nothing structured) whose content hash already has a live attachments
row in the same testrun — even with no same-batch result declaring it
— as a blob-plane no-op: no raw copy, no `upload_files` row, the
upload outcome reports noop. Files whose bytes are not linked (fresh
first uploads, orphans, late arrivals ahead of their results) keep
the raw copy and registry row exactly as before, and files that
parsed as anything structured keep their registry path regardless of
hash collisions with linked attachments.

#### Scenario: A stale client re-POSTs a landed attachment alone

- **WHEN** a client re-sends only an attachment file whose bytes
  already landed and are still linked in the same testrun (no result
  file in the batch)
- **THEN** the file reports noop, no raw object is written, and no
  `upload_files` mirror row appears — the blob plane keeps exactly
  one copy and one record of the bytes

#### Scenario: A pending declared ref still heals

- **WHEN** a lone re-send of linked bytes arrives while some earlier
  result still carries an unlinked declared ref for that source name
- **THEN** the late-arrival link pass links the ref to the blob (the
  no-op shape keeps the heal path reachable)

#### Scenario: An unreferenced binary keeps its raw row

- **WHEN** an attachment-class file's bytes have no live attachments
  row in the testrun
- **THEN** it lands via the raw path with its registry row, exactly
  as before



### Requirement: Batch retry-chain seeding is O(distinct cases), not O(run rows)
The batch transaction's per-case retry-chain seeding (each new result's `retry_of` pointing at the case's current latest result in the same testrun) SHALL be
resolved with queries whose cost is bounded by the batch's distinct cases — batched IN-list
lookups on the case index — never with a per-case probe whose plan walks the run's
accumulated result rows. At the 50k-result / 50k-distinct-case shape the per-case probe was
90.3% of ingest CPU and made chunk holds grow linearly with run size (8.7 s → 79 s per
2,000-file chunk); the batched seeding holds the per-chunk cost flat (~9 s) whatever the
run's size.

Rationale (Block 5 B5-01c, the FABLE-DECIDED correction): the
per-testcase fan is the prime suspect behind the unchunked 50k batch's
~5.5× blowup at 50k distinct cases vs 9k; every seam slimmed compounds
across every chunk of every upload.


#### Scenario: A chunked 50k run holds a flat per-chunk budget

- **WHEN** 50,000 distinct-case results upload in 2,000-file chunks
  against one testrun
- **THEN** each chunk's write-transaction cost stays bounded by the
  chunk (no term growing with the run's accumulated rows), and the
  p95 writer hold per chunk stays well under the 30 s bar

#### Scenario: Retry semantics are unchanged

- **WHEN** a batch carries a case that already has results in the
  testrun
- **THEN** the new result's `retry_of` points at the case's current
  latest visible result and that row loses `is_latest`, exactly as
  the per-case probe resolved it (the `is_latest` flag is the
  visible-chain law's marker — a hidden row never becomes the retry
  target)
