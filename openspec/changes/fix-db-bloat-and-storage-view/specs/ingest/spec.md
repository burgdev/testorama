# ingest Specification

## MODIFIED Requirements

### Requirement: Raw storage
Uploaded file bytes SHALL be staged to the run's raw plane append-only (immutable
versions, registry hash always matching bytes) — with the single-copy exception:
an attachment-class file (no parsed results/props/globals — the binary payloads
results reference) referenced by a result in the SAME batch SHALL be stored exactly
once, content-addressed on the blob plane, with its registry row's storage key
pointing at the blob ({org}/blobs/{sha256}). The blob key SHALL remain servable
through /files and readable through the registry lookup (cross-batch linking);
raw retention SHALL NOT delete blob-keyed objects (the blob plane's refcount sweep
owns those bytes — one copy, one TTL). Files not referenced by a same-batch result
(late arrivals, orphans, context files, unparsable inputs) keep their raw copies
exactly as before.

#### Scenario: One batch, result plus its attachment
- **WHEN** a batch uploads a result file and the attachment file it references
- **THEN** the attachment's bytes exist once (the content-addressed blob), the
  registry row carries the blob key, and no raw copy is written

#### Scenario: Cross-batch registry read
- **WHEN** a later batch's result references an attachment stored by an earlier
  batch
- **THEN** the registry lookup resolves the bytes from the blob plane

#### Scenario: Late or orphan binaries keep raw copies
- **WHEN** an attachment-class file arrives with no same-batch referencing result
- **THEN** its raw copy is staged exactly as before (no behavior change)

#### Scenario: Raw purge spares blob-keyed rows
- **WHEN** the retention sweep walks a run's registry rows for raw deletion
- **THEN** blob-keyed rows lose their registry rows but their blob objects are
  untouched (refcount-governed), while raw-keyed rows delete their objects as
  before
