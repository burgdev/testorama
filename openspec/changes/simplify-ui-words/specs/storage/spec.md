## MODIFIED Requirements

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

A bucket's rows SHALL be written in ONE transaction: every project row and the
org-total row together, the probes and counts read before the transaction opens.
A read SHALL never find a day with project rows and no org row, and never a
half-overwritten day: a read during a write sees the day as it stood before the
write, whole, or as it stands after the commit, whole. Two passes racing (the quota
job's, the analytics job's, the refresh's) SHALL leave the last writer's bucket
WHOLE, never a row-by-row mix; a write that fails midway SHALL leave the day's
previous set whole. The precomputed figures MAY LAG the ledger, as before: a change
to the ledger appears only after the next scheduled pass or a manual refresh, and a
project created between a pass's project list and its write gets its row on the
next pass.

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
result_grace_days, testrun_days, access_grace_days, large_size_bytes) — the embedded ops.Ladder struct's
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

#### Scenario: A bucket lands whole
- **WHEN** a read falls between two rows of a bucket's write
- **THEN** it finds either no row of that day (a fresh day) or the day's previous
      set complete with its org row (a rewrite), never project rows without the org
      row and never new project rows under the old org row

#### Scenario: Two passes racing leave the last writer whole
- **WHEN** two passes write the same day and the first is paused after one of its
      rows while the second runs
- **THEN** the day that stands after both returned is exactly one pass's set, every
      project row and the org-total row from the same pass

#### Scenario: The access grace renders as a rung
- **WHEN** the usage view renders the retention ladder for any scope
- **THEN** the access-grace rung serializes snake_case (access_grace_days) and renders
  its day number ("14d after the last view"; 0 renders as the off value, "no extra
  time after a view"), never an empty-number rung
