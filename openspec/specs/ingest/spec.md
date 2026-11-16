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

#### Scenario: Repairing a multiplied run

- **WHEN** the repair runs on a run with 2698 rows of which most are
  content-identical re-landings
- **THEN** the run collapses to its true result set and history
  shows one entry per real attempt per run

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

