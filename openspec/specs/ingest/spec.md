# ingest Specification

## Purpose

The ingest plane: idempotent batch ingest with leases and dedup, the format registry, remote URL imports with SSRF guards, tus resumable uploads, volume watching, and the ingest-time projections.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `ingest` — 16 requirements — idempotent batch ingest, upload leases, dedup, run resolution
- `remote-import` — 18 requirements — URL imports, server-side jobs, SSRF guards, byte caps
- `tus-uploads` — 3 requirements — resumable large-artifact uploads and completion recovery
- `failure-projection` — 3 requirements — ingest-time projections: message_key, defect_id snapshot, the AI-verdict contract
- `import-formats` — 2 requirements — JUnit and Allure 3 import formats
- `volume-watcher` — 1 requirement — server-side volume ingest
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
versions, registry hash always matching bytes) as ONE pack object per ingest batch:
every file below the pack ceiling is a framed member of its batch's pack, indexed in
the DB and read by range (the storage requirement "Raw files of a batch form one
pack"); a file at or above the ceiling keeps its own object; a batch with nothing to
store writes no pack — with the single-copy + single-record exception: an
attachment-class file (no parsed results/props/globals — the binary payloads results
reference) referenced by a result in the SAME batch SHALL be stored exactly once — a
content-addressed blob object at or above the ceiling, otherwise a member of the
batch's pack — AND SHALL NOT mint an upload_files
registry row — the blob plane's refcount plus the attachments row ARE the record
(add-storage-v3). Files needed for re-parse (result JSONs of every format), context
files, globals, parse failures (quarantine), orphans and late arrivals keep their
raw copies (a pack member below the ceiling, their own object at or above it) AND
registry rows exactly as before; a `*-container.json` (parsed for a test's
fixtures) is one of those files, a member of its batch's pack below the ceiling
as a result file's bytes are. A parse failure's bytes are that raw member: no
second object is written under a quarantine prefix (the quarantine event's key names
the member, a servable ref). Legacy blob-keyed registry rows
written by earlier builds remain readable through the registry lookup (cross-batch
linking on upgraded DBs); raw retention SHALL NOT delete blob-keyed objects (the
blob plane's refcount sweep owns those bytes — one copy, one TTL).

#### Scenario: One batch, result plus its attachment
- **WHEN** a batch uploads a result file and the attachment file it references
- **THEN** the attachment's bytes exist once (a content-addressed blob object, or a
  member of the batch's pack below the ceiling), no raw object is written, and no
  upload_files row exists for it — the attachments row +
  blobs refcount are the record

#### Scenario: Classification keeps re-parse anchors
- **WHEN** a batch uploads result JSONs, a `*-container.json`, context files
  (executor.json, environment.properties, categories.json), *-globals.json, an
  unparsable file, an unreferenced binary, or an attachment with no same-batch
  referencing result
- **THEN** every one of those keeps its raw copy (in the batch's pack, or its own
  object at or above the ceiling) and its upload_files row — only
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
- **THEN** the registry lookup resolves the bytes by the row's own shape — a stored
  key, or a pack and a range — from the blob/raw plane; a
  registry-skipped file (no row) honestly misses and its declared ref stays
  inert — real adapter attachment sources are unique per attach event

#### Scenario: Late or orphan binaries keep raw copies
- **WHEN** an attachment-class file arrives with no same-batch referencing result
- **THEN** its raw copy is staged exactly as before (no behavior change)

#### Scenario: Raw purge spares blob-keyed rows
- **WHEN** the retention sweep walks a run's registry rows for raw deletion
- **THEN** blob-keyed rows lose their registry rows but their blob objects are
  untouched (refcount-governed), raw-keyed rows delete their objects as before,
  and pack-member rows lose their rows without a per-member object delete (the
  pack dies with its last hold: the storage requirement "A batch pack is retained
  by its holds"); registry-skipped files contribute nothing to the sweep (no row,
  no object — nothing leaks)

#### Scenario: A 2,000-file run lands one object per batch

- **WHEN** 2,000 result files of 1–10 KB, 400 attachments of 8 KB referenced by
  results of their own batch and 4 attachments of 200 KB are uploaded in batches
  of 50 files (49 batches, each holding files below the ceiling) at the default
  ceiling
- **THEN** storage holds 49 pack objects and 4 blob objects — 53, not one per file —
  the writes number 53 (one per pack, one per attachment above the ceiling), and
  every file's bytes read back byte-identical through its registry row or its
  attachments row

#### Scenario: A file at the ceiling is its own object

- **WHEN** a batch carries a 70 KB orphan binary and a 63 KB one
- **THEN** the first keeps its own object under the raw key law and the second is
  a member of the batch's pack

#### Scenario: A re-sent batch writes no pack

- **WHEN** a batch is re-sent whole and every file reports noop against its
  registry row or its attachments-plane anchor
- **THEN** no pack is written, no object is added, and the response is unchanged

#### Scenario: A failed pack write commits nothing

- **WHEN** the pack's write fails, under a cancelled context or a backend error
- **THEN** no batch row, registry row, pack index row or attachments row commits,
  the batch answers its error, and the client's retry lands it once: no duplicate
  result, attachment or object survives a write that landed and was rolled back
  (the writer deletes the pack when it can; the sweep deletes what it cannot)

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
is a legitimate re-store; nor does a hash the blobs ledger flags
missing — its bytes are gone, and a re-send re-stores them; nor a hash
that landed only as a member of a flagged pack — its bytes are gone
with the pack, and a re-send re-stores them). The probe lets a
resuming uploader skip already-committed files client-side
instead of re-POSTing them —
results AND attachment bytes alike: a re-run after a mid-upload
failure writes no new `upload_files` shadow rows for landed work,
re-sends zero bytes for landed attachments, and only the remaining
chunks are transmitted.

#### Scenario: A flagged hash is not landed

- **WHEN** an attachment's hash has a live `attachments` row in the run
  and its blobs ledger row is flagged missing
- **THEN** the probe does not answer that hash — a resuming uploader
  re-sends it, and the blob-plane path re-stores the bytes

#### Scenario: A hash landed only in a flagged pack is not landed

- **WHEN** a hash's only landing in the run is a member of a pack whose
  `raw_packs.missing_at` is set
- **THEN** the probe does not answer it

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
upload outcome reports noop; when the linked bytes' ledger row is
flagged missing, the attachment pass also re-lands the blob (one write,
no referrer row, no event). Files whose bytes are not linked (fresh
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

#### Scenario: A lone re-send of linked-but-flagged bytes repairs

- **WHEN** a client re-sends alone an attachment whose bytes are linked
  in the testrun and whose blobs ledger row is flagged missing
- **THEN** the file reports noop, no raw object is written, no
  `upload_files` mirror row appears, and the blob is written once and
  the flag cleared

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

### Requirement: URL as an upload source
The `testo upload` command MUST accept an HTTP(S) URL as the source. The
client MUST resolve the location shape — single archive (zip/tar.gz),
HTTP directory listing, or published Allure 2/3 report — classify the
format, transform to results, and upload through the existing batch/tus
lanes. Static-report marker probing MUST try `widgets/summary.json`
(allure2, first) and the report root's `summary.json` and
`test-results.json` (allure3) — the root `summary.json` marker
complements the widgets probe, never replaces it. The allure3 result
index (`test-results.json`) MUST be accepted in every shape allure3 CLI
versions emit — the `{byId:{}}` map, `{results:[{id}…]}`, a bare array
of `{id}` objects, and `{testResults:…}` variants — with ids
charset-validated whatever shape delivered them. With `--include-report`
the client uploads the zipped location to the run-level snapshot lane
(`POST …/testruns/{ref}/remote-import/snapshot`, scope `imports:write`)
— the tus lane is result-scoped by contract and cannot carry a run-level
zip.

#### Scenario: Archive URL ingests as raw results

- **WHEN** the URL serves a zip containing `allure-results/*-result.json`
- **THEN** the archive is stream-unzipped, results parse through the
  allure2 lane, and the batch response reports imported/deduped counts

#### Scenario: Published report URL ingests test data

- **WHEN** the URL is an Allure 2 report root (has `data/test-cases/`
  and `widgets/`)
- **THEN** per-test records, attachment bytes, executor, and environment
  properties import as results with attachments
- **AND** history depth beyond the report's aggregates is absent, not
  synthesized

#### Scenario: Owner-shaped allure3 index still classifies

- **WHEN** a static-hosted allure3 report serves a `test-results.json`
  that is not the 3.16.0 `{byId:{}}` map (a `results` wrapper, a bare
  entry array, or a `testResults` variant) and its `widgets/` tree
  carries no `summary.json`
- **THEN** the index parses, ids are charset-validated, and the location
  classifies and imports exactly like the fixture shape (hostile ids in
  any shape are dropped selectively — never a fetch path)

#### Scenario: Root summary.json marks a static report

- **WHEN** a static host serves a published report whose root carries
  `summary.json` but whose `widgets/summary.json` and result index are
  absent or unparsable
- **THEN** the root summary classifies the location as a static report
  tree; the classify-error envelope (when formats still do not match)
  names every probe tried, markers included

#### Scenario: Unrecognized location fails honestly

- **WHEN** the location matches no registered format and none is forced
- **THEN** the command exits non-zero with a classification error naming
  what was probed

### Requirement: Pluggable import formats

Import formats MUST live in a registry keyed by format ID. Core MUST
register `allure-results` and `allure2-report`. The `--format` flag MUST
bypass sniffing. Additional formats (e.g. internal report styles) MUST be
able to register via the plugin extension point without modifying core.

#### Scenario: Forced format skips sniffing

- **WHEN** `--import-format allure2-report` is given
- **THEN** sniffing is skipped and the format imports directly

(Shipped as `--import-format`: `--format` is the CLI's pre-existing
output-format flag text|json — renaming it would break CI scripts. The
API body field stays `format`.)

#### Scenario: Custom format via plugin

- **WHEN** a plugin registers an import format with an ID
- **THEN** `--format <id>` resolves to it and its results ingest like any
  other format

### Requirement: Attachment size gate

Imports MUST accept a max-attachment size in human units (b/kb/mb/gb/tb,
IEC 1024); a bare number MUST mean megabytes. Attachments larger than
the cap MUST be skipped and recorded; the import MUST NOT fail on the
gate alone.

#### Scenario: Oversized attachment skips with a record

- **WHEN** `--max-attachment 512kb` and an attachment is 600 KB
- **THEN** the result imports without that attachment
- **AND** the import report lists it under skipped_attachments with name,
  size, and limit

#### Scenario: Bare number is megabytes

- **WHEN** `--max-attachment 10` is given
- **THEN** the cap is 10 MiB

### Requirement: Report snapshot artifact

`--include-report` MUST preserve the fetched location as a zip artifact
on the target testrun, stored in blob storage, subject to retention and
byte quotas, and linked as the run's report snapshot. The snapshot zips
exactly what the import fetched (static report hosts are not walkable:
the recorded open set is the faithful file list, plus the browsable root
document).

#### Scenario: Snapshot attaches to the run

- **WHEN** an import with `--include-report` completes
- **THEN** the testrun exposes a downloadable report-snapshot artifact
  whose bytes round-trip to the original location

#### Scenario: A snapshot whose blob is gone is stale at the open

- **WHEN** the report mount of a snapshot-linked testrun is asked for its
  base or its download and the snapshot's object is gone
- **THEN** the mount answers the stale-link error with its guidance from
  the open's own not-found, with one storage request for the
  download and none for a page load

### Requirement: Server-side remote import job

The run-scoped route (`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`, `{ref}` = external_ref of an existing run) SHALL keep its existing behavior; both routes SHALL share the enqueue validation, the job machinery (late `TestRunID` binding), and the finish semantics (default finish, reason implicit-batch; `finish:false` keeps the run live — the job, never a mid-stream batch, owns the finish). On the run-scoped route
(`POST /api/v1/projects/{p}/testruns/{ref}/remote-import`), local
request validation, target-run resolution (`404 testrun-not-found` for
missing or foreign-project refs), and closed-run refusal
(`409 testrun-closed`) SHALL execute before the destination SSRF
pre-check, so missing, foreign, or closed run refs never trigger
outbound DNS resolution or answer `400 ssrf-refused` ahead of `404` or
`409`; on the project-scoped route
(`POST /api/v1/projects/{p}/remote-import`), local validation and the
`ref` length bound (`400 bad-ref`) SHALL precede the destination SSRF
pre-check, while the SSRF pre-check continues to refuse private or
unresolvable destinations (`400 ssrf-refused:*`) before job enqueue on
every valid target (`fix-test-mechanics-batch-6`).

#### Scenario: Run-scoped route binds the named run

- **WHEN** a remote import is enqueued on the run-scoped route
- **THEN** the job binds the named run exactly as before (explicit-bind path), and its status answers on both the run-scoped and project-scoped status routes while the serving process owns the job in memory

#### Scenario: Target run ownership, closed state, and ref bounds precede destination pre-check

- **WHEN** a caller posts to `POST /api/v1/projects/{p}/testruns/{ref}/remote-import`
  with a missing, foreign-project, or closed `{ref}` and a private IP
  or unresolvable destination URL, or posts to
  `POST /api/v1/projects/{p}/remote-import` with an oversized `ref` and
  a private IP or unresolvable destination URL
- **THEN** a missing or foreign `{ref}` answers `404 testrun-not-found`,
  a closed owned `{ref}` answers `409 testrun-closed`, and an oversized
  project-scoped `ref` answers `400 bad-ref` without performing
  destination DNS resolution or answering `400 ssrf-refused:*`, while
  an existing live owned `{ref}` or valid project-scoped request still
  fails fast with `400 ssrf-refused:*` before job enqueue

### Requirement: SSRF guard on server-side fetches

Server-side imports MUST deny private destinations by default (loopback,
link-local, RFC1918, ULA, IPv6-mapped), MUST re-check the resolved IP
before connecting (DNS rebinding), and MUST follow only same-host
redirects. Credentials MUST be server-held and referenced by name; raw
secret values MUST NOT be accepted in requests. Opt-in via config
explicitly allows private hosts. The deprecated Teredo IPv6 prefix (`2001::/32`) SHALL be refused
outright in `netguard.deny6` (with the Teredo branch removed from
`netguard.embeddedIPv4`, while `AllowPrivate` and `AllowHosts` still
override `deny6`), closing RFC 4380 XOR-obfuscated client IPv4 octets
(`^b[12..15]`), raw trailing octets (`b[12..15]`), and private Teredo
server IPv4 addresses (`b[4..7]`) alike (`fix-codeql-first-sweep`).

#### Scenario: Private destination refused

- **WHEN** a request targets `http://10.0.0.5/report` without the
  allow-private opt-in
- **THEN** the job fails fast with an SSRF-refusal envelope and no
  connection is made

#### Scenario: Cross-host redirect refused

- **WHEN** a public URL redirects to a different host
- **THEN** the fetch stops and the job reports the redirect refusal

#### Scenario: Client-supplied secret rejected

- **WHEN** a request body carries raw credential header values — at any
  nesting depth (maps and arrays; the refusal names the field path)
- **THEN** the API rejects it; only server-held named credentials resolve

#### Scenario: URL-embedded credentials refused

- **WHEN** the request URL carries user info (`user:pass@host`)
- **THEN** the API refuses it with a pointed envelope, no fetch happens,
  and nothing persists (no job row, no event, no audit row) — the HTTP
  client would auto-send user info as Basic auth and the URL persists
  with the job

#### Scenario: Unknown body fields refused

- **WHEN** the request body carries fields outside the remote-import
  schema
- **THEN** the API rejects it with the known-field list instead of
  silently dropping them

#### Scenario: Teredo 2001::/32 destinations refused outright
- **WHEN** `netguard.Guard.CheckIP` evaluates any Teredo `2001::/32`
  address — including RFC 4380 XOR-obfuscated loopback (`80ff:fffe`),
  link-local metadata (`5601:5601`), private Teredo server IPv4
  (`2001:0000:7f00:0001:...`), or raw trailing loopback (`...7f00:0001`)
- **THEN** the guard refuses the destination with `KindPrivateIP`

#### Scenario: A refused destination is never contacted, by connection as by request
- **WHEN** a remote import of a private destination (the loopback fixture, whose listener counts every connection it accepts) is posted through the run-scoped route without the allow-private opt-in
- **THEN** the POST is refused with the SSRF envelope before any job is enqueued, and the listener counts zero connections: a server that dials the destination before refusing it and sends nothing is caught by that count, as one that sends a request is, and a pin that would pass a tree carrying either defect is a defect of the pin
- **AND** a probe in the handler's destination pre-check (`checkImportDestination`) that dials the destination and closes without a request reds the pin naming the connection count, and so does one that sends a request; a count taken on the call that waits for a connection instead of on a connection accepted reds the clean tree and is no cure

### Requirement: Idempotent re-import

Re-importing the same URL MUST re-produce identical result identities;
the existing idempotent upserts MUST dedupe and the import report MUST
state imported/deduped counts.

#### Scenario: Same URL twice

- **WHEN** the same location imports twice
- **THEN** no duplicate results appear and the second report counts them
  as deduped

### Requirement: Project-scoped import identity

`POST /api/v1/projects/{p}/remote-import` SHALL accept an import with no run named and resolve the testrun identity server-side in tier order: an explicit body `ref` (resolve-or-create, the batch-lane ref semantics), else the report's executor context (`buildName`+`buildOrder` → `job#buildOrder`, probed from the classified source before the stream so a late-batch executor cannot be missed), else a server-assigned ref `UP-<8hex>` = hex(sha256(normalized-url))[:8]. The `UP-` prefix SHALL mark server-assigned provenance as a convention, not a reserved namespace.

The enqueue's project gate SHALL carry the same auto-create awareness the batch-upload lane has (resolve-or-create provisioning): with auto-create on, an enqueue for a not-yet-seen project name SHALL answer `202` and the job's first ingest batch SHALL provision the project row; with auto-create off, it SHALL answer `404 project-not-found` with guidance naming the explicit-create door. The project-scoped STATUS route SHALL ride the same gate so a poll in the window between enqueue and first batch answers the job rather than a project 404. The run-scoped enqueue keeps the plain existence gate (an import targets an existing run).

#### Scenario: Explicit ref resolve-or-create

- **WHEN** the body carries `ref` on a project-scoped import and no run with that external_ref exists in the project
- **THEN** the first ingest batch creates the run under exactly that ref and the import lands there

#### Scenario: URL import into a NEW project (the auto-create seam)

- **WHEN** auto-create is on and a project-scoped import is enqueued for a project that does not exist yet
- **THEN** the enqueue answers `202`, the first ingest batch provisions the project row, and the import lands there — exactly like a `--results-dir` upload to the same name
- **WHEN** auto-create is off and the project was not created explicitly
- **THEN** the enqueue answers `404 project-not-found` with guidance pointing at `POST /api/v1/projects` or the auto-create flag, and no job state is minted

#### Scenario: Executor-derived identity wins over assignment

- **WHEN** a report over one streaming batch (executor context rides a late batch) is imported with no ref
- **THEN** the job still resolves the executor-derived `job#buildOrder` — never the `UP-` fallback

#### Scenario: Transient probe failure is not absence

- **WHEN** the pre-stream executor probe meets a merely unavailable source (5xx/timeout — a definitive 404 is genuine absence) and ONE bounded retry recovers it
- **THEN** the executor tier still wins; when the retry also fails, the job demotes to the assigned ref and RECORDS the demotion (an `import.progress` frame with the tier and the unreadable paths, `probe_unavailable` in the audit summary) — a transient hiccup must never silently mint a second identity for one source

#### Scenario: Same URL converges

- **WHEN** the same executor-less URL is imported twice with no ref
- **THEN** both jobs resolve the same `UP-<8hex>` ref and land on ONE run, the second import deduping every file

### Requirement: Returned-ref contract

The project-scoped job status GET (`GET /api/v1/projects/{p}/remote-import/{id}`, ownership bound by project — the run id is not knowable before the first batch resolves it) and the final SSE `import.progress` done frame SHALL carry the resolved-or-assigned `ref` explicitly; the 202 SHALL carry it when the explicit tier made it known at enqueue. The CLI ref-less URL upload SHALL print the completion line naming the ref and the `--testrun-ref` reuse.

#### Scenario: Status and done frame carry the ref

- **WHEN** a project-scoped import reaches done
- **THEN** the project-scoped status GET and the done frame both answer the same `ref` (and `testrunId`), and a wrong-project status read answers the same 404 envelope as an unknown job id

### Requirement: URL normalization for assigned identity

The assigned-ref hash input SHALL normalize the URL: scheme and host lowercased, default ports (`:80`/`:443`) dropped and non-default ports kept, the path kept as-is (case-sensitive, never slash-folded), the query re-encoded with sorted keys and values, and the fragment dropped.

#### Scenario: Mirror URLs converge, path variants do not

- **WHEN** two URLs differ only by host case, default port, or query parameter order
- **THEN** they mint the same `UP-` ref; URLs differing by path case, trailing slash, or query values mint different refs

### Requirement: Ref-optional CLI URL uploads

`testo upload <URL>` SHALL accept the omission of `--testrun-ref` by enqueueing the project-scoped server job and polling it to completion (gentle poll backoff; the overall wait bounded by `--job-timeout`, default 30m, `0` = unbounded), printing the resolved ref; `--testrun-ref` SHALL remain required for `--results-dir` uploads. Client-held request headers — `--header` flags and `TESTORAMA_IMPORT_HEADER_<NAME>` env entries alike — SHALL be refused on the ref-less lane (the server fetches; secrets never cross the API); on interrupt or timeout the CLI SHALL say the server job continues and that re-running the same command converges on the same run.

#### Scenario: Ref-less upload prints the identity back

- **WHEN** `testo upload --project P <URL>` runs without `--testrun-ref`
- **THEN** the completion line prints `Imported as ref <ref> — reuse --testrun-ref <ref> to add further imports to the same testrun.` and a re-run of the same URL converges on the same run

#### Scenario: A stuck job does not hang the CLI forever

- **WHEN** the server job stays `running` past `--job-timeout`
- **THEN** the CLI exits naming the job id and the status route to re-check, stating that the server job continues — never implying the import died

### Requirement: Ref salting opt-in

The server SHALL support a boot-time imports.ref_salt_url (default false) and a per-project override: when active, tier-2 (executor-derived) refs are salted as <job>#<order>@<8hex> (the normalized-URL sha256 prefix - the same hash tier 3 mints). Explicit refs and UP- assignments SHALL NOT be salted. Same-URL imports converge under the salt; distinct artifact URLs split branch collisions.

#### Scenario: salt splits branch collisions, converges same URL
- WHEN two branch jobs share a bare buildName+buildOrder but publish at distinct URLs
- AND ref_salt_url is active
- THEN the two imports land as distinct runs (different salts)
- WHEN the same URL is re-imported
- THEN the runs converge (deterministic salt)

### Requirement: Failed imports finalize landed work

A remote-import job that fails after at least one batch landed SHALL finalize its run (lifecycle finished, reason implicit-batch, honest landed counts). A failure before any batch landed SHALL leave no run. finish:false SHALL be honored on the failure path.

#### Scenario: mid-stream failure finalizes with honest counts
- WHEN a job fails after N batches landed
- THEN the run is finished with those counts and a healed re-import converges to completeness

### Requirement: Static-host known path set
Static report hosts MUST serve a discoverable report vocabulary: the location's listing
surface MUST enumerate the report vocabulary the import formats read:
the widget files (`widgets/executor.json`, `widgets/executors.json`,
`widgets/environment.json`, `widgets/allure_environment.json`,
`widgets/summary.json`) and the known root files (`index.html`,
`summary.json`, `test-results.json`). Enumeration MUST be
existence-checked — a static listing never names a file the host does
not serve — and a Walk from the root MUST cover exactly that set. The
report data directories keep their index-driven enumeration; hash-named
attachment bytes remain reachable by reference only.

#### Scenario: Widget files enumerate on a static host

- **WHEN** a static-hosted Allure 2 report carries
  `widgets/executors.json` and `widgets/environment.json` but no
  `widgets/executor.json`
- **THEN** listing `widgets` names the two served files (and every other
  known name the host serves), never the absent one

#### Scenario: Environment and executor land in the ingested run

- **WHEN** a static-hosted Allure 2 report imports and its batch ingests
- **THEN** the batch carries `executor.json` (from the executor widget,
  array form resolved by latest buildOrder) and `environment.properties`
  (from the environment widget), and the run's property rows carry the
  executor facts (executor source) and the environment keys (file
  source)

### Requirement: Bounded concurrent walk fetches
The import's walk-based fetches (directory listing walks and the report formats' per-file fetch passes) MUST fetch
files through a bounded worker pool — default 6 workers, operator-tunable via
`TESTORAMA_IMPORT_CONCURRENCY` (validated at boot, bounds 1..16; 1 restores the serial path)
— while preserving every serial-path contract: results are emitted strictly in WALK order
(the resume journal's keys, batch composition and report counters never see completion
order), every worker fetch passes the same fetch boundary (per-request timeout, path safety
checks, SSRF netguard), and a cancelled import drains in-flight fetches promptly without
emitting.

#### Scenario: Thousands of small files import in parallel

- **WHEN** a listing location holds thousands of result files on a
  high-latency host
- **THEN** the import fetches up to the configured worker count
  concurrently and emits every file in the same order a serial import
  would have produced

#### Scenario: A mis-tuned concurrency knob fails at boot

- **WHEN** the server boots with `TESTORAMA_IMPORT_CONCURRENCY` set
  outside 1..16 or not an integer
- **THEN** startup fails with an error naming the knob and its bounds

#### Scenario: Cancellation mid-walk

- **WHEN** the import's context is cancelled while workers are
  mid-fetch
- **THEN** in-flight fetches abort through their request contexts and
  the import returns the context error without hanging or leaking

#### Scenario: Big bodies do not multiply unbounded

- **WHEN** the walked files are large relative to the batch budget
- **THEN** a byte-claim damper degrades the pool toward fewer
  in-flight fetches (the streaming lane's batch-bounded memory story
  holds; the per-file fetch cap remains absolute)

### Requirement: Total-byte cap lanes
The import total-byte cap (`imports.max_total_mb` / `--max-total`) MUST
be SOFT for attachments: results and perf files always land; once the
remaining budget cannot fit an attachment, that attachment and every
subsequent attachment MUST be skipped and recorded in the ImportReport's
`skipped_attachments` (name, size, and the remaining budget at the lane
closure), never fatal, with one lane-closure warning naming the cap. The
cap MUST stay HARD (`ErrTooManyBytes`) for non-attachment streams —
result/perf/context bytes crossing the cap refuse the import. The
preflight MUST distinguish the two wherever the transport carries
names+sizes: a projection over the cap whose RESULT bytes stay in-cap
proceeds (soft) with a warning in the preflight event; a result-byte
overage refuses, carrying the projected figures; an unknown split keeps
the conservative total refusal. Every total-cap failure envelope MUST
carry guidance naming `imports.max_total_mb` and `--max-total`.

#### Scenario: Attachments over the cap skip, the import lands

- **WHEN** a source's attachments sum past the total cap but its result
  bytes fit, on any transport
- **THEN** the import succeeds, every result lands, each non-fitting
  attachment (and every later one, smaller included) is recorded in
  `skipped_attachments`, and the job summary carries the skipped count
  and bytes

#### Scenario: Results over the cap refuse with named knobs

- **WHEN** a source's RESULT bytes alone project or cross past the cap
- **THEN** the import refuses with `ErrTooManyBytes` carrying the
  result-byte figures, and the failure envelope's guidance names
  `imports.max_total_mb` and `--max-total`

#### Scenario: Preflight warns and proceeds on the attachment-shaped overage

- **WHEN** the preflight projects a total over the cap, the transport
  measured the attachment split, and the result bytes stay in-cap
- **THEN** the job proceeds, the preflight event carries the soft-cap
  warning, and the import lands with soft attachment skipping

### Requirement: Progress result dimension
Preflight estimates and import progress MUST carry a RESULT dimension
alongside the file/byte counters (transport truth): the estimate
projects result records where the transport or the report's own index
can know them, static-report branches NEVER project a result count as a
file total (the file total stays unknown when attachment density is
unmeasurable), and job progress carries the classified result count as
batches land. Rendered lines show the file total only when it is a
file-kind projection.

#### Scenario: Results, not files, answer "how many tests"

- **WHEN** a static-report source projects ~N results with an
  unmeasurable attachment density
- **THEN** the projection carries ~N as the RESULT dimension, the file
  total stays unknown, and progress lines read `↓ N files · ~R test
  results (B)` — never `↓ N/~R files`

### Requirement: Transient fetch retry
Per-file fetches MUST retry TRANSIENT transport failures a bounded
number of times (default 3 attempts, exponential backoff, Retry-After
honored and capped): connection refused/reset/aborted, EOF, and 429 /
502 / 503 / 504. Non-transient failures — 404, 403, DNS, TLS, other
statuses — MUST fail immediately without retry.

#### Scenario: A throttling origin recovers mid-walk

- **WHEN** an origin refuses the first connections for a file
  mid-import and then serves it
- **THEN** the import completes cleanly, having retried within bounds

#### Scenario: A definitive absence never retries

- **WHEN** a fetched file answers 404
- **THEN** the fetch fails fast with the typed not-found error — exactly
  one request, no retry

### Requirement: Resumable large-artifact uploads
Large artifacts SHALL upload through a tus-protocol endpoint (embedded tusd)
with byte-level resume, checksum verification, and staged completion into the
content-addressed blob store via the standard attachment pipeline, while small
files continue on the batch path.

#### Scenario: Interrupted video upload resumes
- **WHEN** a 2GB recording upload drops at 60% and the client reconnects
- **THEN** tusgo Sync() resumes from the server offset without re-sending bytes,
  and the finished file lands in the blob store with an attachments row

#### Scenario: Small files stay batched
- **WHEN** a results batch of 30 small JSONs uploads
- **THEN** it uses the existing batch POST unchanged (journal retry, idempotent
  upserts)

### Requirement: Completion-pool lifecycle
The tus completion consumer SHALL run on the server's lifecycle context
(worker pool over tusd's completion events): cancellation stops accepting
new events, waits out in-flight workers, and — before `Server.Close`
returns — the whole consumer (recovery pass + pool) SHALL have returned,
bounded by a close wait (a few seconds) so a wedged pool cannot hang
shutdown; on the bound's expiry Close SHALL log-and-proceed. A completion
canceled mid-promote SHALL keep its staged bytes (never delete the only
recoverable copy of a client-acknowledged upload), EXCEPT a fully
successful promote, which SHALL remove its staged bytes even under a
canceled context.

#### Scenario: Close waits for the drain

- **WHEN** a worker is mid-promote and the caller runs `Server.Close`
- **THEN** Close returns only after the worker observed the cancel and
  returned (or the bounded wait expired), never with a promotion still
  running against the caller's next teardown step (DB close)

#### Scenario: Successful promote cleans up even at shutdown

- **WHEN** the promote fully landed but the context is already canceled
- **THEN** the staged file is removed anyway — the next boot must not
  re-feed a finished upload through recovery

### Requirement: Boot-time recovery of completed leftovers
A server boot over an existing tus staging directory SHALL run a recovery
pass before the completion pool consumes live events: every staged upload
whose data file holds its full declared size (the durable offset — tusd's
filestore never re-persists the `.info` offset after chunks) SHALL be fed
through the same promote path as live completions (binding, checksum and
linkage resolved from the staged metadata). Recovery SHALL be idempotent
without a database pre-check (blob and row dedup make re-feeding safe),
SHALL log one line per recovered upload, and SHALL NOT touch partial
uploads (the client resumes those via the protocol) or foreign/corrupt
staging entries (the TTL sweep owns those).

#### Scenario: Shutdown-mid-drain salvaged by the next boot

- **WHEN** a burst of completed uploads is interrupted by server close
  mid-drain and a fresh server boots over the same staging directory
- **THEN** every interrupted upload eventually appears as an attachment
  row — promoted before the shutdown or recovered at boot — and its
  staged bytes are cleaned up by the successful recovery

#### Scenario: Partial uploads are never boot-recovered

- **WHEN** a boot finds a staged upload whose data file is short of the
  declared size
- **THEN** recovery leaves it untouched; the client resumes it through
  the tus protocol (byte-exact HEAD offset across the restart)

### Requirement: message_key frozen at result insert
Every test_results row SHALL carry `message_key` written ONCE at insert —
the hash of status + the first normalized message line, byte-identical to
the triage message tier's key at the default config (pinned by parity
test), frozen like every snapshot column and never recomputed. An empty
message SHALL still hash to its stable synthetic key (empty message lines
participate like the triage tier's do); the grouping read surface SHALL
exclude rows whose message_key is the empty string (legacy/default
guards: no '' bucket may ever group unrelated failures), and the failures
by-reason surface SHALL group by the projection with representative
message, count, since and drill-down — one honest "(no message)" group
for genuinely empty messages, never a synthetic catch-all.

#### Scenario: The grouping never buckets on an empty key
- **WHEN** legacy or hand-written rows carry message_key='' and the
  failures-by-reason census runs
- **THEN** those rows are excluded by the guard — no group forms around
  the empty string

#### Scenario: Byte parity with the triage tier
- **WHEN** a result ingests and the triage consumer later computes its
  message-tier key at the default config
- **THEN** both values are identical (the projection is the same hash,
  stored at insert, not a second formula)

### Requirement: defect_id as the match-time snapshot
`test_results.defect_id` SHALL be the match-time defect snapshot: written
only into an empty prior value, frozen at match time like
cnt_known_fails, re-stamped only on an explicit re-match. The snapshot
alone SHALL NOT mean "known" — known-ness follows the open-defect law
(defect_occurrences OR defect_links to an OPEN defect), so a defect that
closes makes the fail no longer known on every surface that computes it.

#### Scenario: The snapshot never overwrites
- **WHEN** a result already carries defect_id D1 and a later match
  resolves D2
- **THEN** the stored snapshot stays D1 (the guarded update touches only
  empty values)

### Requirement: The AI-verdict ingest contract
Results SHALL accept an optional free-text AI verdict + next-action (one
column, both wire forms accepted — JSON object or bare string, 4KiB bound
at parse, store and pass-through) supplied by external AI runners. The
contract is a format doc plus a plugin example (a transform), NEVER a
runner: Testorama never executes or interprets verdicts.

#### Scenario: The object form no longer quarantines files
- **WHEN** a results file carries aiVerdict as a JSON object
- **THEN** the file ingests normally with the verdict stored, instead of
  being rejected the way a malformed payload would be

### Requirement: JUnit import format

The import registry MUST classify and import JUnit XML sources
(directory, listing, archive, or single file) through the existing
ingest JUnit parser, subject to the same gates and idempotency as
allure sources.

#### Scenario: JUnit URL import

- **WHEN** a URL serving `TEST-*.xml` JUnit reports is imported
- **THEN** results enter the same batch lane as file-based JUnit
  uploads with matching counters

### Requirement: Allure 3 import formats

The import registry MUST support allure3 output where its shapes
differ from allure2: raw allure3 results and/or published allure3
reports, verified against genuine allure3 CLI output (fixtures with
recorded provenance).

#### Scenario: allure3 report import

- **WHEN** a URL serving an allure3-generated report is imported
- **THEN** tests, steps, and attachments import with the same fidelity
  guarantees as allure2 reports

#### Scenario: cloned retry entries do not multiply results

- **WHEN** a generated report's record carries `retries[]` entries that
  are clones of the parent attempt — same `historyId` AND same
  `start`/`stop` as the record holding the block, under fresh ids
  (generator output the owner's reports carried: 758 tests imported as
  ~4,700 results before this law)
- **THEN** the import emits exactly ONE result for the parent attempt:
  cloned entries are skipped at the retries expansion, never fetched by
  id and never converted from the block
- **AND** a REAL retry — an earlier attempt whose `start` differs —
  still lands (its own file, or the retries-block conversion on hosts
  where the file is unreachable), with its own identity and the retry
  chain intact (shared `historyId`)
- **AND** the clone read requires a non-zero shared start: two records
  with absent timing (0/0) never read as clones, because dropping a
  possible real retry is worse than counting a duplicate

### Requirement: Server-side volume ingest
Mapped results directories SHALL be watched by the server and ingested without
any CI-side tooling, with settle/debounce batching, quarantine for unparsable
files, lease-protected single-watcher semantics across replicas, and auto-finish
when a volume goes quiet.

#### Scenario: Compose CI mount
- **WHEN** CI writes allure results into a directory mapped by volumes.yaml
- **THEN** batches ingest as they settle (no client software), the testrun
  auto-finishes when the volume goes quiet per the shared staleness rules, and
  a second replica does not double-ingest (registry lease)

### Requirement: A slow object storage answers 429 storage-slow, never 500

A batch SHALL be refused with **429 `storage-slow`** and a `Retry-After`
header BEFORE anything is written when the storage's write gate cannot
spare the batch's reservation through `inflight_wait`: the admission is
a reservation, taken before the batch's transaction opens.
`(*ingest.Service).process` calls `Options.Admit` before
`commitBatchRetryBusy` opens the transaction: `(*Gate).Reserve` takes k
slots with the bounded wait (k = `min(max_inflight, the uploader's part
concurrency)`, the uploader's `Concurrency` set to k when the gate is
on), answers `ErrBusy` without them (the `admission` 429, NOTHING
written), and holds them until the transaction ends, commit or
rollback; the transaction's own writes (the pack PUT and its parts, k
at a time; today's raw puts) run under the reservation and are never
refused and never wait, so the writer is never parked on a slot (packs'
R3). The post-commit attachment pass takes slots as ordinary writes (the
`gate` 429). Mid-batch, a write's `storage.ErrBusy`, a `storage.ErrSlow`
after the retries, and the batch budget's expiry
SHALL answer the same 429, never a 500; the message says whether the
batch was accepted, and the guidance names the retry (ingest is
idempotent) and the CLI's automatic wait. The batch outcome of a 429
SHALL be decided by whether the write transaction rolled back, never by
the status: the `admission` 429 counts `rejected` (nothing written); a
`gate` or `budget` 429 inside the transaction counts `rolled_back` and
its message says nothing was indexed; a `gate` or `budget` 429 from the
post-commit attachment pass counts `committed` (the transaction did
land) and its message says the results were indexed, the attachments
did not land, and re-sending the same batch completes them.
`Retry-After` SHALL be
`inflight_wait` rounded up to whole seconds. Every refusal SHALL be
counted on `testorama_storage_backpressure_total{stage}` (admission,
gate, budget) and logged at WARN at most once a minute per stage. The
server's one error writer SHALL classify `storage.ErrBusy` and
`storage.ErrSlow` on every route: a write answers the 429, a read
answers **503 `storage-slow`** with the same header; no route answers
a 500 for a slow storage. The SQLite busy class keeps its 503
`storage-busy` (the DB writer, another plane).

#### Scenario: A saturated gate refuses the batch at the door
- **WHEN** every slot is held for the whole wait and a batch arrives
- **THEN** the answer is 429 `storage-slow` with `Retry-After` the
  rounded wait, the backend received nothing, the DB holds no row of
  the batch, and the counter's `admission` stage gained one; the
  reservation removed reds it (the batch walks into the gate)

#### Scenario: A busy write mid-batch is a 429
- **WHEN** a batch's third raw write gets no slot within the wait
- **THEN** the batch answers 429 `storage-slow` (stage `gate`), its
  transaction rolled back, the files safe to re-send, no 500 logged,
  and `ingest_batches_total` counts one `rolled_back`; the
  classification removed reds it with a 500, the outcome read off the
  status reds it with `rejected`

#### Scenario: A busy attachment pass after the commit is a committed batch
- **WHEN** a batch's transaction commits and a write of its post-commit
  attachment pass gets no slot within the wait
- **THEN** the batch answers 429 `storage-slow` (stage `gate`), its
  message says the results were indexed and the attachments did not
  land, `ingest_batches_total` counts one `committed`, and re-sending
  the same batch completes the attachments; the outcome read off the
  status reds it with `rejected`

#### Scenario: Under load the 429s and the landed files balance
- **WHEN** three 20-file batches post concurrently against a backend at
  `max_inflight` 1 whose PUTs take 200ms
- **THEN** at least one answer is 429 with `Retry-After`, and once the
  retries land every file is in the DB exactly once

#### Scenario: A read of a slow storage answers 503
- **WHEN** an attachment download's `Get` answers `ErrSlow` after its
  retries
- **THEN** the route answers 503 `storage-slow` with `Retry-After`,
  never a 500

### Requirement: An accepted batch outlives its client's request

The ingest of an accepted batch SHALL outlive its client's request:
once the three upload routes have read a batch's body and checked its
cap, the ingest SHALL run on a context detached from the request (the
request's values kept, its cancellation dropped) under a budget of
`[ingest] batch_timeout` (`TESTORAMA_INGEST_BATCH_TIMEOUT`, default 10m,
minimum 1s, validated at boot to be under `[ingest]
heartbeat_timeout`, the error naming both keys and both env spellings;
the default under a shorter heartbeat follows it at two thirds and
keeps the minimum — a heartbeat whose two thirds is under 1s fails at
boot the same way):
the client going away, timing out or cancelling SHALL NOT cancel the
batch, which lands and is logged (`ingest: client went away; the
accepted batch continues`, then `ingest: batch finished without its
client` with the outcome). The handler SHALL answer a client that
waits as today and SHALL write nothing to a client that left. The
budget's expiry SHALL be the `storage-slow` 429 (stage `budget`),
logged `ingest: batch budget exhausted` at WARN once a minute.
`Server.Close` SHALL first let the detached ingests finish within its
shutdown grace, and only then cancel those still running with the
server's lifecycle and wait for them within its bound (the
`Server.Close` requirement states both). A batch the server's lifecycle cancels
before it ends SHALL answer 503 `shutting-down` with `Retry-After` — its
message saying whether the results were indexed — with one Warn line and
no ERROR line: a shutdown is not an internal error.

#### Scenario: A cancelled request does not 500 an accepted batch
- **WHEN** a client posts a batch, the backend delays its first PUT
  300ms, and the client cancels its request after that PUT was seen
- **THEN** the batch's results are in the DB,
  `testorama_ingest_batches_total{outcome="committed"}` gained one and
  `{outcome="rolled_back"}` none, no ERROR line was logged, and the two
  Info lines are present; the ingest left on the request's own context
  reds it with a rolled-back batch

#### Scenario: The client's retry converges
- **WHEN** the client re-posts the same batch after its timeout
- **THEN** every file answers noop, no storage write is counted
  (`storage_op_bytes_total` and `s3_requests_total` unchanged) and no
  row is written; a re-write reds the bytes counter

#### Scenario: The budget ends a wedged batch
- **WHEN** a batch's storage calls stall past `batch_timeout`
- **THEN** the ingest ends with the 429 `storage-slow` (stage
  `budget`), its line is logged once a minute, and no goroutine of it
  remains

#### Scenario: The budget over the lease fails at boot
- **WHEN** `TESTORAMA_INGEST_BATCH_TIMEOUT` is set at or above the
  heartbeat timeout
- **THEN** startup fails naming both keys and both env spellings

#### Scenario: The derived budget keeps its minimum
- **WHEN** `[ingest] heartbeat_timeout` is 1s and no `batch_timeout` is
  set
- **THEN** startup fails naming both keys and both env spellings and the
  1s minimum (two thirds of a 1s heartbeat is under it, and no budget of
  1s or more stays under that heartbeat); the minimum's guard removed
  reds it with a 666ms budget

#### Scenario: A shutdown's cancellation is not an internal error
- **WHEN** `Close` cancels an accepted batch still in flight when its
  shutdown grace ends, while its client is still connected
- **THEN** the client receives the 503 `shutting-down` with
  `Retry-After`, the log carries one Warn line naming the cancellation
  and no ERROR line, the batch counts `rolled_back` and nothing was
  indexed; a cancellation answered as an internal error reds it with an
  ERROR line and a 500

### Requirement: The writes of an ingest batch are measured

The server SHALL observe, per ingest batch attempt that reached the
store stage, the objects and bytes its storage writes put on the
backend: `testorama_ingest_batch_objects_written{project, outcome}` and
`testorama_ingest_batch_bytes_written{project, outcome}` (outcome
committed, rolled_back or rejected), through the capped vectors. A
rolled-back batch's objects count: they are the churn an operator must
see. The batch's testrun id SHALL ride the batch's context so the
storage meter attributes the ops to it (never as a label).

#### Scenario: A batch of results and attachments
- **WHEN** a batch of ten results and three attachments lands on the
  S3 backend
- **THEN** `testorama_ingest_batch_objects_written{outcome="committed"}`
  gained one sample of the objects the tree wrote (13 today, 4 after
  `add-ingest-batch-packs`) and the bytes histogram the bytes written; a
  tally that skips a write op reds it short

#### Scenario: A rolled-back batch still counts its objects
- **WHEN** a batch writes eight objects and then rolls back
- **THEN** the histograms gain one sample each under
  `outcome="rolled_back"` and none under `committed`

### Requirement: Allure 2 container files are parsed and stored raw

A `*-container.json` file of an Allure 2 results directory SHALL be a
result-bearing file: the ingest SHALL parse it (`uuid`, `children`,
`befores`, `afters`), store its bytes raw with its registry row as a
result file's are stored (never on the blob plane, never without a row),
and report it `stored`, `noop` or `quarantined` by the standing
file-outcome law. A container that fails to decode SHALL quarantine
whole and the batch SHALL proceed. A container SHALL write no result,
case, label, counter or verdict.

#### Scenario: A container lands with its results directory
- **WHEN** a batch carries a result file, a container and an attachment
  that only a fixture of the container references
- **THEN** the container reports stored with its raw copy and its
  upload_files row, the attachment exists once (content-addressed: a
  member of the batch's pack below the ceiling, else a blob object; no
  registry row), and the container moves no counter but its file outcome

#### Scenario: A container that is not JSON quarantines
- **WHEN** a `*-container.json` fails to decode
- **THEN** it reports quarantined with its raw copy staged, the batch's
  other files land, and a byte-identical re-send reports noop

#### Scenario: The URL import carries containers
- **WHEN** an allure-results location is imported through the
  `allure-results` format
- **THEN** every `*-container.json` is emitted verbatim under the resume
  journal as a context file is, and none counts as ignored

#### Scenario: The watchers already carry it
- **WHEN** a container file is written into a directory the `run`
  watcher or a mapped volume watches
- **THEN** it rides the next settled batch by the watchers' standing
  rule (every non-dot regular file); neither watcher changes

### Requirement: A container's fixtures pair by children to the result's source uuid

The ingest SHALL pair a container's fixtures to the result rows of the
same testrun whose source uuid (the result file's own `uuid` field) is
named in the container's `children`: one row per child per landed
container version, carrying the `befores` and `afters` entries verbatim.
The file name SHALL NOT be a pairing key, the container's own uuid SHALL
NOT be a pairing key, and a container without `children` SHALL attach to
nothing. The pairing SHALL survive every arrival order: the same batch,
the container after its result, and the container before its result (the
rows wait keyed by the child uuid and join the moment the result lands).
A changed container SHALL replace the rows of the container it is (its
wire uuid, else its file name); a byte-identical re-send or the same
bytes under another name SHALL change nothing.

#### Scenario: Pairing by children, not by name
- **WHEN** a container's children name a result whose file name carries
  another uuid, beside a decoy result FILE-named like the child, a decoy
  result whose uuid equals the container's own, and a decoy result whose
  uuid equals the container's FILE NAME
- **THEN** only the named result pairs; all three decoys pair with nothing

#### Scenario: The three arrival orders
- **WHEN** the result and its container land in one batch, or the
  container in a later batch, or the container in an earlier batch
- **THEN** the result's document carries the same fixtures in all three
  orders

#### Scenario: The idempotent re-send
- **WHEN** the same directory is sent again
- **THEN** every file reports noop, the container's rows are unchanged
  and the document is byte-identical

#### Scenario: The changed container replaces
- **WHEN** a container file lands with changed content
- **THEN** its earlier version's rows are gone, the document shows the
  new fixtures alone, and the result's own status is unchanged

#### Scenario: The container without children
- **WHEN** a container carries no children
- **THEN** it reports stored, writes no row, and no result gains a
  fixture

### Requirement: A fixture's attachment refs are the result's refs

Every attachment a fixture's steps reference SHALL be declared on the
paired result exactly as a step-scoped ref of the result file is
(collected from the fixture's tree, deduped by name and source, declared
after the result's own refs), so the three arrival orders a result's own
refs survive SHALL serve them unchanged, and their rows SHALL be the
result's. The late-link pass SHALL treat a container as a context file.

#### Scenario: The three arrival orders of a fixture's attachment
- **WHEN** the bytes of an attachment a fixture references ride the same
  batch as the container, an earlier batch, or a later batch
- **THEN** the attachment row links to the paired result in each case,
  under the name the fixture gave it

#### Scenario: The late-link pass ignores containers
- **WHEN** a container lands in a batch without any result
- **THEN** the late-link pass scans nothing for it and no attachment row
  is written

