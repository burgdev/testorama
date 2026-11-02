# storage-ops Specification

## Purpose
TBD - created by archiving change add-storage-ops. Update Purpose after archive.
## Requirements
### Requirement: Mark-and-sweep GC
GC SHALL delete unreferenced blobs only under the maintenance lock with pre-delete
re-check and a grace period; blob delete time is max retention over referrers.

#### Scenario: No live blob deletion
- **WHEN** GC runs while a concurrent upload references an old unreferenced blob
- **THEN** the blob survives (put-if-absent re-write + pre-delete re-check)

### Requirement: Layered retention ladder
Retention SHALL be configurable as a monotonic ladder (large attachments, attachments,
passed raw, failed raw, result rows, test run rows; aggregates forever); purged layers leave
tombstones so test run views and rendered reports stay coherent.

#### Scenario: Passed raw expires first
- **WHEN** a test run is older than the passed-raw TTL but younger than the failed-raw TTL
- **THEN** its passed results' raw files are purged, failed raw remains, and the test run view
  shows counters plus "raw pruned" markers for the passed results

### Requirement: Attachment pattern rules per project
Attachment pruning SHALL honor per-project first-match-wins rules on name globs and type
prefixes: `keep` exempts an attachment from attachment-layer pruning until its result row
itself expires; `purge_after` prunes earlier than the ladder default; unmatched attachments
follow the ladder.

#### Scenario: Logs kept, videos dropped early
- **WHEN** a project configures `*.log` as keep and `type:video/*` as purge_after 1d
- **THEN** after one day video attachments are tombstoned while log attachments survive
  attachment-layer pruning until their result rows expire

### Requirement: Transparent compression on by default
Compressible blobs SHALL be zstd-compressed at write time (config: enabled + level),
content-addressed by uncompressed hash, transparently decompressed on read (including report
viewing); types on the skip-list (already-compressed media) SHALL be stored uncompressed;
behavior identical on fs and S3 backends.

#### Scenario: Compressed round-trip
- **WHEN** a JSON result or trace attachment is stored and later fetched through the storage
  abstraction (with compression enabled, the default)
- **THEN** the fetched bytes equal the original and the stored object is zstd-compressed

#### Scenario: Media skipped
- **WHEN** a PNG screenshot or MP4 video is stored
- **THEN** it is stored byte-identical without recompression (skip-list)

### Requirement: Rebuild
`testorama rebuild` SHALL reconstruct the DB from storage (raw-internal timestamp order,
deterministic-first transform replay, newest state snapshot) and emit a rebuild.report;
CI asserts rebuild equals steady-state incremental.

#### Scenario: Rebuild parity
- **WHEN** a scenario is ingested incrementally and also rebuilt
- **THEN** rows and aggregates match the golden comparison

