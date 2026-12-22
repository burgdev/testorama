# storage Specification (delta)

## MODIFIED Requirements

### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged on the run's raw plane — one pack
object per ingest batch under p/{project}/l/{test run}/packs/ for the files below
the pack ceiling, a file's own object under p/{project}/l/{test run}/raw/… at or
above it (the requirement "Raw files of a batch form one pack") — and
referenced from the DB; attachments at or above the ceiling are
content-addressed and deduplicated through the blobs ledger (the requirement
"The blobs ledger decides a blob write"), and a small attachment is a member of
its batch's pack (the requirement "Small attachments are pack members and the
ledger says where a hash's bytes live").

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw bytes exist under the test run prefix (in its packs or as
  standalone objects) and identical attachments share one blob at or above the
  ceiling, or one member per batch below it

#### Scenario: A re-sent attachment lands no request
- **WHEN** an attachment's content hash is registered in the blobs ledger
- **THEN** its landing issues no storage request, neither a presence probe nor a write,
  and identical attachments still share one blob

#### Scenario: A pack's members read back unchanged
- **WHEN** a batch's files are stored as members of its pack and read back through
  the storage abstraction
- **THEN** each member's bytes equal the uploaded bytes and its frame's hash,
  whatever the compression setting

### Requirement: Layered retention ladder
Retention SHALL be configurable as a monotonic ladder (large attachments, attachments,
passed raw, failed raw, result rows, test run rows; aggregates forever); purged layers leave
tombstones so test run views and rendered reports stay coherent. The ladder SHALL carry a
pin rung: a pinned run is exempt from the TTL sweep and quota tiers, pinned bytes still
count toward quota, and a pin SHALL never change visibility (a hidden pinned run stays
hidden) nor resurrect purged layers. The TTL sweep SHALL shield the newest 2 non-live runs
of the org (the keep-floor; live runs never consume floor slots, hidden runs count) and
SHALL run before quota evaluation. Any sweep projected to delete more than 50% of the
org's runs SHALL refuse unless the caller carries the dry-run confirm token (bound to the
projected run set) via the CLI `job run gc --confirm <token>` flag or the one-shot
`TESTORAMA_GC_CONFIRM` env — the flag wins. Per-project ladders and attachment rules may
only shorten retention; a longer override clamps to the org default with a loud warning.

#### Scenario: Passed raw expires first
- **WHEN** a test run is older than the passed-raw TTL but younger than the failed-raw TTL
- **THEN** its passed results' raw files are purged (their registry rows and
  markers; a packed file's bytes leave with its pack, the requirement "A batch
  pack is retained by its holds"), failed raw remains, and the test run view
  shows counters plus "raw pruned" markers for the passed results

#### Scenario: A packed passed result's bytes outlive its row

- **WHEN** a passed result's raw is a member of a pack that a failed result's raw
  or a live attachment still holds
- **THEN** its row and marker die at raw.passed, its member's index row dies with
  them when nothing else names the member, and the pack stays until its last
  hold is released

#### Scenario: Pin exempts the run, not the bill
- **WHEN** a pinned run's layers cross their TTLs and the org is over quota
- **THEN** the sweep spares the pinned run's layers, quota still counts its bytes, and a
  quota that only pinned data exceeds reports quota-unreachable (a defined state with a
  clear error, never a hang)

#### Scenario: The mass-deletion guard
- **WHEN** the guard projects a sweep deleting over 50% of the org's runs and the caller
  carries no confirm token
- **THEN** the sweep refuses without deleting, the dry-run summary reports mass_deletion
  plus the confirm_token bound to the projected run set, and `job run gc --confirm <token>`
  (or TESTORAMA_GC_CONFIRM) carries the confirmed sweep — a changed world invalidates the
  token and refuses again

### Requirement: Run-artifact storage
The platform SHALL store run-scoped artifacts in a `run_artifacts` table
with kind (stdout | stderr | error | attachment), name, provenance
source (ingested | api | cli), org_id on every row (the tenancy law),
inline TEXT bodies for text kinds capped at write time, and
content-addressed refs for attachment rows — a blob-plane ref
(`{org}/blobs/{sha256}`) at or above the pack ceiling and for the API and CLI
lanes, a pack member's ref below it when the bytes are the ingest batch's own
(the requirement "Small attachments are pack members and the ledger says where
a hash's bytes live") — each counted in the blobs ledger, deduped within the
org only. Row identity is (testrun_id, kind, name, source): a re-write from the
same lane replaces (latest stdout wins), identical re-ingests are idempotent, and
distinct lanes never clobber each other.

#### Scenario: A small ingested globals attachment is a pack member
- **WHEN** an ingested `*-globals.json` names an attachment whose 20 KB file is
  in the same batch, or landed in an earlier batch of the run
- **THEN** the run_artifacts row's ref names that member, no blob object is
  written, the ledger row carries `pack`, and the body serves by range

#### Scenario: Idempotent re-ingest
- **WHEN** the same results batch (same `*-globals.json` bytes) uploads
  twice
- **THEN** the run's run_artifacts rows are unchanged (the registry
  noop gates the row pass, exactly like executor.json properties)

#### Scenario: Provenance-scoped replace
- **WHEN** the API lane writes stdout and later the CLI lane writes
  stdout with different content
- **THEN** both rows exist (their source columns differ) and each lane's
  next write replaces only its own row

## ADDED Requirements

### Requirement: Raw files of a batch form one pack
Every ingest batch SHALL store the bytes it stages as ONE object, its pack,
under `p/{project}/l/{test run}/packs/{batch id}.tpk`: every file below the
pack ceiling (`limits.pack_ceiling_kb`, default 64; 0 stores every file as
its own object under the earlier key laws) is a member — result files of every
format, context files, globals, parse failures, orphans, late arrivals and
attachment-class bytes alike — and a file at or above the ceiling keeps its
own object. A batch with nothing to store SHALL write no pack. Members SHALL
be content-addressed within the pack, one per distinct hash in declaration
order, and a pack's bytes SHALL be deterministic for one member list. The
format SHALL be self-describing and versioned: a magic naming the format and
its version, then one frame per member carrying the file's name, version,
original size, stored length, encoding and the sha256 of its original bytes,
then the payload — its own zstd frame under the storage's compression
settings and skip-list, or its raw bytes for media the skip-list names — so a
whole pack is walkable without the DB and one member is decodable alone. The
pack object SHALL be stored byte-exact: the transparent compression layer,
which frames a whole object as one zstd stream, never re-frames it. The index
SHALL live in the DB, in a new migration: one row per pack (its key, the
batch id, the org, project and testRun, the stored size, the sha256 of the
stored bytes, the member count, the creation time, a missing flag) and one
row per member (the pack, the hash of the original bytes, the frame's offset
and its whole length — header plus payload —, the original size, the
encoding). A registry row, an
attachments row or a run-artifacts row names a member by a REF: the pack's
key followed by the member's hash — a ref carries no offset, is servable
under `/files/`, and cannot be forged by an uploaded file name (no raw key
carries `packs` as its fifth segment). The pack SHALL land before its rows,
in the batch's write transaction where the raw puts land today; the pack's
rows SHALL commit with the batch's or not at all. A pack object whose rows
never committed SHALL be deleted by the writer when it can, and otherwise by
the sweep. Existing runs SHALL stay readable without moving a byte: a row
that names a stored key is read as before, a row that names a pack member by
the pack path, and one run may hold both kinds of row.

#### Scenario: A 2,000-result run leaves one object per batch
- **WHEN** 2,000 result files of 1–10 KB, 400 attachments of 8 KB referenced
  by results of their own batch and 4 attachments of 200 KB are uploaded in
  batches of 50 files (49 batches, each holding files below the ceiling) at
  the default ceiling
- **THEN** storage holds 49 pack objects and 4 blob objects — 53, where the
  earlier layout held one per file — and the writes number 53: one per pack,
  one per attachment above the ceiling; no request or object scales with the
  number of files

#### Scenario: A file at the ceiling is its own object
- **WHEN** a batch carries a 70 KB orphan binary and a 63 KB one
- **THEN** the first keeps its own object under the raw key law and the
  second is a member of the batch's pack

#### Scenario: A re-sent batch writes no pack
- **WHEN** every file of a batch reports noop against its registry row or its
  attachments-plane anchor
- **THEN** no pack object is written and the object count does not move

#### Scenario: A failed pack write commits nothing
- **WHEN** the pack's write fails, under a cancelled context or a backend error
- **THEN** the batch's transaction rolls back whole — no batch row, registry
  row, index row or attachments row — no object is visible, and the client's
  retry lands the batch once

#### Scenario: A pack is walkable without the DB
- **WHEN** a pack object is read whole with no database at hand
- **THEN** every member's name, version and bytes are recovered and hash to
  its frame's hash; a frame that yields more than its declared size, or a
  magic of another format version, fails loudly

#### Scenario: An earlier run reads as before
- **WHEN** a run ingested before this change, one object per file, is read,
  purged or has its storage deleted — or a run mixes batches of both kinds
- **THEN** every path answers by the row's own shape, and no byte moves

#### Scenario: Packing turned off
- **WHEN** the ceiling is set to 0
- **THEN** new batches store every file as its own object under the earlier
  key laws, and earlier packs stay readable

### Requirement: A packed member is read by range and a failed read flags the pack
A reader SHALL open a stored address by its shape: a blob key or a stored key
as before; a pack ref through the index — the pack and the hash resolve to the
frame's offset and its whole length — and ONE ranged read of exactly that range
(the S3 `Range` header, a read at an offset on the filesystem), never a
whole-pack read. Before any byte is served the frame SHALL be verified: its
magic, its declared lengths against the range read, and the sha256 of the
decoded bytes
against the ref's hash. A pack object that is missing, a range the object's
real size does not contain (an unsatisfiable range, a short read), or a frame
that fails verification SHALL answer the storage's not-found error — every
caller's standing miss path: the report's placeholder, the 404s and their
guidance — and SHALL flag the PACK on its index row, once between two clears,
with a log line naming the pack, its testRun and the operation. A ref whose
member row the index no longer carries (a purged member) SHALL answer the
storage's not-found error and flag nothing: its pack is whole. A pack of an
unknown format version SHALL be an error, not a miss, and flag nothing; a
read that fails for any other reason (a cancelled context, a backend error)
SHALL flag nothing. An unadapted reader of a pack ref answers the storage
miss, never other bytes. The flag SHALL have the consumers the blobs ledger's
missing flag has, with the same answers: a live attachment whose row names a
member of a flagged pack is missed by report synthesis (extending the
requirement "Missing attachments follow the registry"); a hash landed only in
flagged packs is not answered by the landed-hash probe (extending "Landed-hash
probe (the resume seam)") and the linked-attachment noop adds a repair job for
a re-sent hash whose row names a flagged pack's member, so the re-send lands
the bytes through the door; a member of a flagged pack is not read again (no
request is spent on a known-missing pack). A tombstoned packed attachment is
missed from its tombstone: its bytes cannot be reclaimed alone and leave with
the pack. The next landing of such a hash through the blob plane's one door —
a repair job or any other lane — SHALL repoint the live references that name
the flagged pack's member to the landed copy, in the landing's transaction —
the live attachments and run-artifacts rows;
registry rows and their noop shadows keep the member's ref (raw anchors are
served or missed with their pack, and the noop-anchor invariant is
untouched). The flag SHALL be cleared by the sweep alone, when it finds the
object back.
THE HAND-OFF to `fix-storage-trust-registered-blobs`: that change's flag
records a blob object's absence on the ledger row and is set by a blob-key
read; this one records a pack's absence on the pack's row; a ledger row is
never flagged by a packed read.

#### Scenario: A packed attachment is served by one ranged read
- **WHEN** a reader opens a packed attachment's ref
- **THEN** the object store receives exactly one ranged read of the frame's
  length, the served bytes hash to the ref's hash, and no whole-pack read,
  presence probe or write is issued

#### Scenario: A missing pack
- **WHEN** a read finds a pack object gone
- **THEN** it answers not-found and flags the pack once; the next synthesis
  misses the pack's live packed attachments, the landed-hash probe stops
  answering their hashes, and a second read of the pack writes nothing more

#### Scenario: A range beyond the pack
- **WHEN** the index names a range the object's real size does not contain —
  a truncated or a replaced object
- **THEN** the read answers not-found and the pack is flagged

#### Scenario: A tampered member
- **WHEN** a member's decoded bytes do not hash to its ref, or its frame
  yields more than its declared size
- **THEN** no byte is served and the pack is flagged

#### Scenario: A purged member flags nothing
- **WHEN** a reader opens a ref whose member row the index no longer carries
- **THEN** it answers not-found and writes no flag: the pack is whole

#### Scenario: Another failure flags nothing
- **WHEN** a packed read fails on a cancelled context or a backend error
- **THEN** the error flows on and the pack is not flagged

#### Scenario: A landing repairs and repoints
- **WHEN** a hash whose live attachments rows name a flagged pack's member
  lands again through the blob plane's door
- **THEN** those rows name the landed copy once the landing's transaction
  commits, and the next synthesis reports them present

### Requirement: A batch pack is retained by its holds
A pack SHALL be retained while any row holds it: an `upload_files` row of any
status naming one of its members, or a live attachments or run-artifacts row
naming one. Every purge SHALL keep its letter at the row level — the raw
ladder's per-result tombstones and per-file row deletes, the attachments
ladder's tombstones, the delete-intent lane's tier-by-tier pass, the quota
tiers — and release only its own rows: a packed member's bytes are never
deleted per member, because a pack is immutable. When a file's registry rows
die and no other registry row, no live attachments or run-artifacts row names
its member, the member's index row SHALL die with them, so nothing resolves
the purged member; its bytes leave when the pack does. The GC SHALL delete a
pack object, then its index rows, when no row holds it and the pack is older
than the sweep's grace window; a failed object delete SHALL keep the rows for
the next sweep. The sweep SHALL list each run's pack prefix once (paged): an
object with no index row past the grace window is an orphan and is deleted;
an index row whose object is absent is flagged, after one confirming presence
probe; a flag older than the sweep is cleared when the object is back; a dry
run counts and writes nothing. When the GC hard-deletes a run's rows it SHALL
list the run's prefix once and delete every object left under it. The manual
run-storage delete SHALL keep its law for blobs (never deleted) and apply it
to attachment bytes inside packs: a pack with no live attachment or
run-artifact member is deleted, a pack with one is kept, and the response
counts the kept packs in a `retained` field beside `deleted`.

#### Scenario: The last hold releases the pack
- **WHEN** a pack's last registry row and last live attachment row are gone
- **THEN** the next sweep past the grace window deletes the object and its
  index rows and counts one object; a failed delete keeps the rows and the
  next sweep retries

#### Scenario: A purged file leaves nothing that names it
- **WHEN** a packed file's registry rows die and no other registry row,
  attachments or run-artifacts row names its member
- **THEN** the member's index row dies in the same pass and no read resolves
  the member, while the pack serves its other members

#### Scenario: A content-deduped twin keeps the member
- **WHEN** a packed file's own registry rows die but a twin's noop row (another
  file name, the same bytes) still carries its key
- **THEN** the member's index row stays, the twin's ref resolves, and the
  member dies only when the twin's row dies too

#### Scenario: An orphan pack is swept
- **WHEN** a pack object has no index row
- **THEN** the sweep deletes it past the grace window and leaves it alone
  inside the window (a write whose rows are still in flight)

#### Scenario: The sweep flags and clears from its listing
- **WHEN** a pack's index row names an object its listing does not carry and
  the confirming probe agrees — or a pack flagged before the sweep is back
  in the listing
- **THEN** the first is flagged and the second is cleared, and a healthy
  instance spends one listing per run and no probe

#### Scenario: A run's death sweeps its prefix
- **WHEN** the GC hard-deletes a run's rows
- **THEN** one listing of the run's prefix finds every object left under it
  and each is deleted

#### Scenario: The manual delete keeps attachment bytes
- **WHEN** an operator deletes a run's storage
- **THEN** standalone objects and packs without a live attachment or
  run-artifact member are deleted, a pack with one is kept, and the response
  carries `deleted` and `retained`

#### Scenario: The dry run writes nothing
- **WHEN** the sweep runs with the dry-run option
- **THEN** it reports the packs it would delete, flag or clear and writes
  neither

### Requirement: Small attachments are pack members and the ledger says where a hash's bytes live
An attachment-class file below the pack ceiling SHALL be stored as a member of
its batch's pack and never as a blob object: the same-batch-referenced one
(no `upload_files` row, as before), the late and the orphan ones (whose
registry row and, once linked, whose attachments row name the same member —
one copy), and the run-artifact attachment entry whose bytes are the batch's
own or an earlier batch's registry. An attachment at or above the ceiling
SHALL stay a content-addressed blob object written through the blob plane's
one door. Within a batch one member SHALL serve every link of a hash. Across
batches and runs a small attachment's bytes SHALL be written again as a
member of each landing batch's pack — bounded by one member below the ceiling
per hash per batch: a pack belongs to one testRun, and a reference from one
run into another run's pack would couple their retention and break the law
that shared attachment bytes are never deleted with a run. The blobs ledger
SHALL record on its row where a hash's canonical copy lives (`stored_as`):
`blob` — a content-addressed object exists, or is trusted to exist, at the
hash's blob key — or `pack` — the bytes exist only as pack members. A ledger
row first created by a packed reference SHALL carry `pack`; a reference into
a pack SHALL never change an existing row's value; a blob write through the
door SHALL set it to `blob`. A `pack` row with no live reference SHALL be
dropped by the ledger's reconcile as any unreferenced row is, with no object
to delete; a row the reconcile re-creates SHALL carry `pack` when every live
reference of the hash names a pack member. The `attachment.stored` event's
dedup flag for a packed member SHALL report the ledger's verdict — whether
the hash was already registered in the org. THE HAND-OFF to
`fix-storage-trust-registered-blobs`: its rule that a registered hash lands
no storage request is true of a `blob` row only; its door SHALL treat a `pack`
row as not registered, so a blob-plane writer — a tus upload, a comment
attachment, an API or CLI run artifact, a space icon, a repair job — writes
the object and the row becomes `blob`, while the packed references keep
serving from their members.

#### Scenario: A small attachment is stored once
- **WHEN** a batch carries a result and the 8 KB attachment it references
- **THEN** the attachment is a member of the batch's pack, no blob object
  exists for its hash, the attachments row names the member, and the ledger
  row carries `pack` with its refcount

#### Scenario: A large attachment stays a blob
- **WHEN** an attachment of 200 KB lands in a batch
- **THEN** it is a blob object through the door, its row carries `blob`, and
  the ledger's rule for a registered hash is unchanged

#### Scenario: The same small attachment in two batches
- **WHEN** the same 8 KB bytes arrive in two batches of one run, or in two
  runs
- **THEN** each landing batch's pack holds one member and each attachments
  row names its own; no reference crosses a pack

#### Scenario: A packed hash is not trusted at the blob key
- **WHEN** a tus upload, a comment attachment, an API run artifact or a space
  icon carries a hash whose ledger row says `pack`
- **THEN** the writer writes the object once, the row becomes `blob`, and the
  packed references keep serving from their members

#### Scenario: A late attachment links without a second copy
- **WHEN** an attachment file lands in one batch and the result referencing
  it in a later batch
- **THEN** the attachments row names the first batch's member and no blob
  object is written

#### Scenario: The event's dedup flag for a packed member
- **WHEN** a packed member's hash is new to the org, and when the org already
  registered it
- **THEN** the event reports no dedup in the first case and a dedup in the
  second — the verdict a blob write would report

#### Scenario: An unreferenced packed hash leaves the ledger
- **WHEN** every reference to a `pack` row is tombstoned or gone
- **THEN** the reconcile drops the row, with no object to delete, and usage
  no longer counts it
