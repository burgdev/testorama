# ingest Specification (delta)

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
registry rows exactly as before. A parse failure's bytes are that raw member: no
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
- **WHEN** a batch uploads result JSONs, context files (executor.json,
  environment.properties, categories.json), *-globals.json, an unparsable file,
  an unreferenced binary, or an attachment with no same-batch referencing result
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
