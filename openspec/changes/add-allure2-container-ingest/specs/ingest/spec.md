# ingest Specification (delta)

## ADDED Requirements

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

## MODIFIED Requirements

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
