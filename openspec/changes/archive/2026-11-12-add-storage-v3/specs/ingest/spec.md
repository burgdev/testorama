# ingest Specification

## MODIFIED Requirements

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
