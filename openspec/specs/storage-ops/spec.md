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
- **THEN** its passed results' raw files are purged, failed raw remains, and the test run view
  shows counters plus "raw pruned" markers for the passed results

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

### Requirement: Run-purge tombstones and the purged state
The retention sweep SHALL record a durable tombstone (run id, project, purged_at) in the
same transaction that hard-deletes a test run row. Baseline-bearing read surfaces SHALL
answer the explicit purged state — the state name is `purged` — never a 500, never a
silently-empty listing, and never a generic miss that reads as "never existed":
compare's explicit base answers 404 with code `run-purged`; a case history whose every
attempt died with its runs answers 200 with page.state = "purged" (a surviving hidden
carrier is view-shaped emptiness, not purged; a filtered empty is the filter's answer);
a gate delta rule whose baseline carrier was purged skips with a reason naming the purge.
A re-import of the same external_ref SHALL land as a new run — never a resurrection.

#### Scenario: Compare against a purged base
- **WHEN** GET /projects/{p}/testruns/{run}/compare?base=X names a run whose row was
  purged by retention (tombstoned)
- **THEN** the API answers 404 with code run-purged and guidance, while a never-existed
  id keeps the generic miss

#### Scenario: The case history that retention emptied
- **WHEN** a case's every attempt was removed with its runs and the history is read
- **THEN** the listing answers 200 with an empty page carrying state "purged", and a case
  whose only surviving carrier run is hidden answers the ordinary empty listing (hidden
  is not purged)

#### Scenario: The gate baseline that vanished
- **WHEN** a metricMaxDeltaPercent rule's most recent earlier carrier was purged
- **THEN** the rule is skipped with a reason naming the purge (the run-purged state),
  never the "a first run cannot regress" reading

### Requirement: Usage snapshots and the storage analytics read
A scheduled job SHALL snapshot the existing blobs-ledger usage (plus DB bytes and row
counts) into a daily per-project and org-total series; the analytics read
(GET /api/v1/admin/usage, admin scope usage:read, audited) SHALL serve org and project
views from the ledger, the snapshots and DB probes — zero storage-backend calls — and
SHALL label the two laws: per-project blob bytes are non-additive (the org total is the
union of distinct hashes) and per-project DB bytes are row-proportional estimates (the
org total is measured). The view SHALL carry quota state (incl. quota_unreachable), the
effective retention ladder per scope, a labeled next-sweep estimate, and the snapshot
trend.

#### Scenario: The shared blob counts once at the org
- **WHEN** two projects reference the same content-addressed blob
- **THEN** each project's card counts it fully, and the org total counts the distinct
  hash once with blob_bytes_additive false

#### Scenario: Every read is audited
- **WHEN** an admin reads the usage view
- **THEN** a usage.read audit row names the scope, and a viewer wildcard never reaches
  the admin plane

