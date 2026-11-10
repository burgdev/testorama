# storage Specification

## Purpose
TBD - created by archiving change add-core-data-plane. Update Purpose after archive.
## Requirements
### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged under p/{project}/l/{test run}/raw/… and
referenced from the DB; attachments are content-addressed and deduplicated put-if-absent.

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw files exist under the test run prefix and identical attachments share one blob

### Requirement: Disk hygiene floor
M0 SHALL ship a disk-cap alarm and manual delete; full GC/rebuild/snapshots land in
add-storage-ops (architecture §12 phasing).

#### Scenario: Disk pressure
- **WHEN** storage exceeds the configured cap ratio
- **THEN** ingest pauses with an alarm event rather than silently filling the disk

### Requirement: Blobs-ledger refcount exactness

The blobs ledger's refcount for an (org, hash) SHALL equal the number
of live run_artifact (and attachment) ref rows naming that hash —
exact on every write path, so a zero-ref blob is GC-able and a live
blob is never reaped. A re-write of identical bytes never moves the
count. A hash-state change of a ref row reconciles BOTH sides: a new
or changed hash takes its +1, and a superseded hash hands its ref
back (floor at zero). A real-hash → PENDING rewrite (hash='',
bytes not in the same batch) is a supersede like any other — PENDING
is 'unknown bytes', not 'no bytes' — so the previous real hash's ref
comes back at rewrite time; the post-commit resolve (registry or
later batch) then bumps whatever hash it heals to, returning the
count to exact.

#### Scenario: Changed bytes replace
- **WHEN** an attachment row's bytes are replaced by different bytes
- **THEN** the new hash's refcount is +1 and the superseded hash's
  refcount returns to its prior value (the row no longer references
  it)

#### Scenario: PENDING rewrite over-hold (the fixed leak)
- **WHEN** a resolved attachment row is rewritten PENDING by a
  re-uploaded globals file whose attachment bytes are not in the same
  batch
- **THEN** the previous hash's refcount drops by one at the rewrite
  (the row references it no longer), and when the post-commit resolve
  heals the row the count returns to exactly one ref per live row —
  never one extra

#### Scenario: Identical bytes re-write
- **WHEN** the same attachment bytes are re-POSTed or re-declared
- **THEN** the refcount does not move (the replace path must not
  bump)

