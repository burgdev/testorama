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
Uploads MUST carry a resolvable external_ref (else 400 with guidance); project-level batch
uploads auto-finish the test run unless `?live=1`.

#### Scenario: Batch upload finishes test run
- **WHEN** a batch upload succeeds without `?live=1`
- **THEN** the test run lifecycle becomes `finished` with reason `implicit-batch`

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

