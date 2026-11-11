# storage-ops Specification

## MODIFIED Requirements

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

The retention ladder in the payload SHALL serialize its rungs snake_case
(attachments_large_days, attachments_days, raw_passed_days, raw_failed_days,
result_grace_days, testrun_days, large_size_bytes) — the embedded ops.Ladder struct's
JSON tags ARE the wire contract shared by the OpenAPI schema, the web client and the
TUI; trend arrays SHALL serialize as arrays (never null) on an empty snapshot series;
and the read path SHALL answer within the interactive budget at ref-heavy shapes (the
pinned-usage pass SHALL gate on the existence of pinned runs before scanning
attachments).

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
  yet", and the page renders without error

#### Scenario: No pinned runs anywhere
- **WHEN** the pinned-usage pass runs and no testRun is pinned
- **THEN** both pinned unions answer zero without scanning the attachments table

## ADDED Requirements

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
