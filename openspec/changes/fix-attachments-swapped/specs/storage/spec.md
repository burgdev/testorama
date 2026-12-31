## ADDED Requirements

### Requirement: An attachment ref keeps the file it was linked to

The system SHALL store, for every attachment ref it links, the ref's result, name and source (the file name as the ref writes it) with the content hash linked.
Every lane SHALL do so in the transaction that links: the batch ingest (a
file of the same batch, of an earlier one, of a later one, a fixture's ref)
and the tus completion. Two refs of one name whose files hold the same
bytes SHALL share one attachments row and keep one source each. This SHALL
hold in every arrival order: a file whose bytes the testrun already holds
under another name is stored once and SHALL still link. One known limit: a
file sent before the result that names it, whose bytes the testrun has
already linked, may keep no registry row, and is then not known later. A
second known limit: a ref whose name and source together exceed the storage
bound (2048 bytes: the key's limit on Postgres) SHALL link and keep no
source. A ref linked again to other bytes SHALL name the bytes of its latest
link. A run ingested before this law SHALL keep no source, and no migration
SHALL invent one.

#### Scenario: Two files under one name
- **WHEN** a result declares two refs of one name under two source files of different contents
- **THEN** two attachments rows stand, and each ref's source names its own hash

#### Scenario: One content under two sources
- **WHEN** two refs of one name name two source files of the same bytes
- **THEN** one attachments row stands, its blob counted once, and both sources name its hash

#### Scenario: The same bytes in a later batch
- **WHEN** a result declares two refs of one name and their two files, of the same bytes, arrive in a later batch, together or one after the other
- **THEN** one attachments row stands, both sources name its hash, and no declared ref is left

#### Scenario: A ref linked again to other bytes
- **WHEN** a ref is declared again and its source file arrives with other bytes, new or seen before
- **THEN** the ref's source names the bytes that arrival linked

#### Scenario: A run from before
- **WHEN** a run was ingested before this law
- **THEN** its refs keep no source, and no step of the migration writes one

#### Scenario: A ref past the storage bound
- **WHEN** a linked ref's name and source together exceed the storage bound
- **THEN** its link lands as at the base, and no source names it

## MODIFIED Requirements

### Requirement: attachments_json keeps only the linking state

The system SHALL retain in attachments_json only declared attachment
refs that are not linked yet (matched on result_id + name + source);
linked refs live in the attachments table alone, on BOTH upload lanes:
the batch ingest pass (bounded chunk rewrite post-link) and the tus
completion consumer (the same bounded chunk pass over the links that
landed in the promote, add-storage-v3). Linking one ref SHALL NOT retire
another ref of the same name.

#### Scenario: link retires the ref

- **WHEN** an attachment is linked to a result
- **THEN** its declared ref is removed from that result's
  attachments_json in the same transaction and late-link scans no
  longer see it

#### Scenario: tus promote retires the ref

- **WHEN** a tus-uploaded attachment promotes and its attachments row
  links to the declaring result
- **THEN** the declared ref is retired from that result's
  attachments_json by the same chunked pass the batch lane runs — the
  tus and batch lanes leave identical linking state for identical input

#### Scenario: Two refs of one name, two arrivals

- **WHEN** a result declares two refs of one name and their files arrive one after the other, by batch or by tus
- **THEN** the first arrival retires its own ref alone, and the second links to the result

### Requirement: The upload registry carries no redundant full index

The upload-file registry (`upload_files`) SHALL NOT carry a full index
over `(testrun_id, filename, version)` alongside the partial unique
`uq_upload_files_version` (`WHERE status != 'noop'`): the partial unique
index serves every status-filtered consumer, and the consumers that read
`noop` shadow rows (the GC raw sweep's scan and per-name deletes, the
report-artifact ownership probe, the remote-import version ceiling, the
attachment read-back of a name with no stored row)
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
  (dedup probe, landed-hashes scan, attachment read-back and its noop
  arm, artifact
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
