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
views from the rollup (the latest usage_snapshots bucket), the snapshots series and DB
probes — zero storage-backend calls — and SHALL label the two laws: per-project blob
bytes are non-additive (the org total is the union of distinct hashes) and per-project
DB bytes are row-proportional estimates (the org total is measured). The view SHALL
carry quota state (incl. quota_unreachable), the effective retention ladder per scope,
a labeled next-sweep estimate, and the snapshot trend.

The rollup SHALL be maintained by the existing scheduled jobs — the quota job's
snapshot write and the analytics-rollup job's per-pass write (one cadence family, no
second scheduler) — and by a manual refresh verb (POST
/api/v1/admin/usage/refresh, usage:read plane, audited) that recomputes the rollup
from the live ledger on demand and returns the fresh view. The read at open SHALL NOT
aggregate the ledger live: every byte/row figure is the rollup's state, stamped with
its as-of time (as_of, epoch ms; 0 = the live fallback answered because no rollup
exists yet — small databases answer live once, and the next scheduled pass or a
manual refresh writes the first rollup). Org-bound principals keep the live unions
until the tenancy plane gets its own precompute. The view read SHALL answer within
the interactive budget (<500ms at the owner shape) and one rollup maintenance pass
SHALL stay under its maintenance budget (<2s at that shape).

The retention ladder in the payload SHALL serialize its rungs snake_case
(attachments_large_days, attachments_days, raw_passed_days, raw_failed_days,
result_grace_days, testrun_days, large_size_bytes) — the embedded ops.Ladder struct's
JSON tags ARE the wire contract shared by the OpenAPI schema, the web client and the
TUI; trend arrays SHALL serialize as arrays (never null) on an empty snapshot series;
and the pinned-usage pass inside the rollup build SHALL gate on the existence of
pinned runs before scanning attachments.

#### Scenario: The shared blob counts once at the org
- **WHEN** two projects reference the same content-addressed blob
- **THEN** each project's card counts it fully, and the org total counts the distinct
  hash once with blob_bytes_additive false

#### Scenario: Every read is audited
- **WHEN** an admin reads the usage view
- **THEN** a usage.read audit row names the scope, and a viewer wildcard never reaches
  the admin plane

#### Scenario: Ladder rungs render with numbers
- **WHEN** the usage view renders the retention ladder for any scope
- **THEN** every rung serializes snake_case and renders its day number ("7d large
  attachments"), never an empty-number rung ("d large attachments")

#### Scenario: First open during the first upload
- **WHEN** the storage view is opened before the first usage snapshot exists
- **THEN** the trend is an empty array, the sparkline pass degrades to "no snapshots
  yet", the figures answer live with as_of 0, and the page renders without error

#### Scenario: No pinned runs anywhere
- **WHEN** the pinned-usage pass runs and no testRun is pinned
- **THEN** both pinned unions answer zero without scanning the attachments table

#### Scenario: The view reads the rollup, not the ledger
- **WHEN** the storage view is opened and the ledger has changed since the last
      rollup pass
- **THEN** every byte/row figure matches the latest rollup bucket, the payload stamps
      its as_of time, and the ledger changes appear only after the next scheduled
      pass or a manual refresh

#### Scenario: The manual refresh verb
- **WHEN** an admin triggers refresh on the storage view
- **THEN** the rollup is recomputed from the live ledger, the response carries the
      fresh figures with an advanced as_of stamp, the action is audited, and a
      failure leaves the previously rendered figures in place

#### Scenario: The hourly cadence carries the rollup
- **WHEN** the analytics-rollup job passes
- **THEN** today's usage snapshot is rewritten from the ledger (best effort — a
      failure never fails the analytics pass) alongside the quota job's existing
      write


### Requirement: Database pages return after retention purges
The SQLite database SHALL run with auto_vacuum=INCREMENTAL (fresh databases from
creation; existing databases converted once at migration, best-effort and retried on
the next boot on failure), and the retention sweep SHALL run incremental_vacuum after
its delete phases so page_count*page_size — the DB-bytes probe and the operator's on-disk
file — shrinks after purges instead of being a write high-water mark. Postgres reclaims
through its own autovacuum; a reclaim failure SHALL NOT fail the sweep.

#### Scenario: Retention purge shrinks the file
- **WHEN** the retention sweep deletes a mass of rows on SQLite
- **THEN** the database file size decreases after the sweep completes

#### Scenario: Existing database converts once
- **WHEN** a database created before the change opens and migrates
- **THEN** it is converted to auto_vacuum=INCREMENTAL one time, and later boots skip
  the conversion


### Requirement: Job run observability rows

Every executed jobs-registry run SHALL writes one job.finished event_outbox
row (windowed, metrics-fed); the job.run audit_log row is written for
every FAILED run and every doing-work OK run, and MAY be suppressed
for an OK run the job itself declares a quiet no-op (Job.QuietWhen —
e.g. the 30 s schedule.tick pass with due=0 and fired=0). A suppressed
row never suppresses the event. The audit-prune job (hourly, retention
default 180 d) bounds the audit_log table for everything that remains.

#### Scenario: The no-op scheduler pass is quiet

- **WHEN** schedule.tick runs with nothing due and nothing fired
- **THEN** no job.run audit row is written for the pass while its
  job.finished event still lands

#### Scenario: Failures always audit

- **WHEN** a job fails, even in the shape its QuietWhen would match
- **THEN** its job.run audit row is written with the error payload
