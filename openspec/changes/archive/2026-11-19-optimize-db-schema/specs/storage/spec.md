# storage Specification (delta) — optimize-db-schema

## ADDED Requirements

### Requirement: The upload registry carries no redundant full index

The upload-file registry (`upload_files`) SHALL NOT carry a full index
over `(testrun_id, filename, version)` alongside the partial unique
`uq_upload_files_version` (`WHERE status != 'noop'`): the partial unique
index serves every status-filtered consumer, and the consumers that read
`noop` shadow rows (the GC raw sweep's scan and per-name deletes, the
report-artifact ownership probe, the remote-import version ceiling)
SHALL read their landed rows through the partial index and their noop
rows through the small partial index over `WHERE status = 'noop'`. The
planner's choice per consumer SHALL be pinned by EXPLAIN-based
regression tests on both dialects (a silent degradation to a table scan
at millions of rows fails the build, not production), and the migration
MUST be reversible (Down restores the dropped index).

Rationale (optimize-db-schema A1): the full index duplicated the partial
unique triple − 21 MB at the owner shape of ~300k rows, one extra index
write per non-noop upload row, and zero queries that needed it after the
noop-anchor reshape.

#### Scenario: The planner keeps every consumer on a partial index

- **WHEN** the pinned consumer queries run against a migrated database
  (dedup probe, landed-hashes scan, attachment read-back, artifact
  ownership probe, remote-import ceiling, both GC scan arms, both GC
  delete arms)
- **THEN** EXPLAIN names `uq_upload_files_version` or
  `ix_upload_files_noop` as the serving index and no plan degrades to a
  table scan

#### Scenario: The noop-anchor invariant holds

- **WHEN** content dedupes within a testrun (same-name idempotent
  re-upload or cross-filename identical bytes) and a `noop` shadow row
  is written
- **THEN** a non-noop row of the same testrun exists carrying the same
  `(version, storage_key)` — the ownership probe and the version ceiling
  read landed rows only and answer identically

### Requirement: The usage rollup keeps its covering project index

The per-project DB-bytes estimate (`SELECT project_id, COUNT(*) FROM
upload_files GROUP BY project_id` and its sibling scans) SHALL keep a
narrow project-leading covering index on every wide data table it scans
(`ix_upload_files_project`, `ix_results_project`): the rollup is the
maintenance path's own cost, and dropping the index would send it back
to wide heap scans. The covering-scan plan SHALL be pinned by the same
EXPLAIN regression suite — the KEEP verdict is living evidence, not a
comment.

#### Scenario: The rollup never scans the heap

- **WHEN** the usage rollup's GROUP BY project_id runs
- **THEN** EXPLAIN shows a covering-index scan over
  `ix_upload_files_project`, never a table scan of `upload_files`

### Requirement: The requirement matrix answers its grid in bounded batches

The traceability matrix SHALL compute every requirement × testRun cell
in ONE grouped query per bounded requirement chunk (IN-list, GROUP BY
(requirement, run)) — never one aggregate query per requirement. A
query-count regression test SHALL pin that the read count does not grow
with the requirement count.

#### Scenario: Matrix reads are entity-count independent

- **WHEN** the matrix renders 3 requirements and then 45 (both under one
  chunk) on the same fixture
- **THEN** the service issues the same number of read queries (the old
  per-requirement loop paid one aggregate per requirement)

### Requirement: The failure census answers first occurrences in bounded batches

The run's failure-reason census SHALL compute every message key's first
occurrence (since / sinceRun) in ONE windowed query per bounded key
chunk (ROW_NUMBER partitioned per key, arg-min on (created_at, id)) —
never one first-occurrence query per group. The member-set scope law
(virtual projects report the earliest occurrence across EFFECTIVE
members) is unchanged, and a query-count regression test SHALL pin that
the read count does not grow with the group count.

#### Scenario: Census reads are group-count independent

- **WHEN** the census serves a run with 3 distinct failure keys and then
  150 (both under one chunk)
- **THEN** the service issues the same number of read queries, and each
  group's since/sinceRun still names the scope's earliest occurrence
