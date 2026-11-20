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



### Requirement: S3 credentials resolve from env keys by default; the ambient chain is explicit opt-in

The s3 backend SHALL construct its client directly from static env
credentials — `AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY` (plus
`AWS_SESSION_TOKEN` when present) — with the region resolved in order
`?region=` on the storage URL, then `AWS_REGION`, then
`AWS_DEFAULT_REGION`. The AWS SDK's ambient discovery chain (shared
config/credentials files, IMDS instance profiles, web identity, ECS
container credentials, SDK env endpoint/CA discovery) SHALL be available
only behind `?ambient=1` on the storage URL, and SHALL NOT be linked
into the serverless flavor's dependency closure (openspec
reduce-srv-binary: the chain is ~2.4 MB of the flavor's binary).

#### Scenario: Env-key deployment boots unchanged

- **WHEN** the storage URL is `s3://bucket/prefix?region=eu-west-1` and
  `AWS_ACCESS_KEY_ID`/`AWS_SECRET_ACCESS_KEY` are set in the process env
- **THEN** the backend opens with those credentials and that region, and
  every operation (put/get/head/delete/list, multipart above 8 MB)
  behaves as before

#### Scenario: Missing credentials fail closed at open, never silently

- **WHEN** the default lane finds no env keys (or no region from any of
  the three sources)
- **THEN** `storage.Open` returns an error at boot naming the fixes —
  the env keys (and `?region=`/`AWS_REGION` for region), or
  `?ambient=1` for the full chain — and the server never starts into a
  state that would 403 on first write

#### Scenario: Ambient chain is opt-in and flavor-honest

- **WHEN** the storage URL carries `ambient=1`
- **THEN** the full SDK chain resolves credentials exactly as the
  pre-change default did (shared files, IMDS, container creds included),
  provided the build carries the chain (the full `testorama` binary);
  a build without it (the serverless flavor) refuses at open with an
  error naming env keys as the supported path — the chain is not
  silently half-present

#### Scenario: The serverless flavor's closure stays free of the chain

- **WHEN** the srv flavor is built or its closure guard runs
- **THEN** none of `aws-sdk-go-v2/config`, `feature/ec2/imds`,
  `service/sts`, `service/sso`, `service/ssooidc`, `service/signin`
  appears in the dependency closure (pinned by srv_test.go's closure
  guard and the justfile `_build-srv` dep gate)



### Requirement: Labels stored as a project-scoped dictionary

The system SHALL store result labels as integer-keyed pairs over a
project-scoped dictionary (`label_values(project_id, kind, value)`
unique per triple, `kind` = the label name keyspace governed by
label_kinds) instead of per-result text rows. Pair reads in both
directions (result→values, value→results) SHALL be index-only
(covering) seeks: SQLite stores the pair table WITHOUT ROWID with PK
(result_rid, label_id) plus secondary (label_id, result_rid); Postgres
stores a plain pair table with the same two unique indexes.

#### Scenario: dictionary dedupe

- **WHEN** two results in one project carry the same (name, value)
- **THEN** exactly one label_values row exists and both results point
  at it through result_labels

#### Scenario: first-value tie-break parity

- **WHEN** a result carries one label name with several values and a
  surface takes the first value
- **THEN** the winner is the lowest TEXT value (byte-wise), never a
  dictionary-id order



### Requirement: test_labels compatibility view

The system SHALL expose `test_labels(lid, org_id, result_id, name,
value, created_at)` as a view over the dictionary with INSTEAD OF
INSERT/UPDATE/DELETE triggers preserving the legacy writer contract
(duplicate pairs ignored), so unmigrated readers keep working.

#### Scenario: legacy INSERT through the view

- **WHEN** a caller inserts a (result_id, name, value) pair through the
  view
- **THEN** the dictionary and pair rows appear and a duplicate insert
  is a no-op



### Requirement: steps compressed on the result row

The system SHALL store step trees zstd-compressed in steps_json and
decode them only where steps are presented (result detail) or digested
(compare body); the ingest path SHALL compress at write time and a
resumable, WAL-hygienic migration pass SHALL compress pre-existing rows.

#### Scenario: detail decode

- **WHEN** a result detail is fetched
- **THEN** the decompressed step tree is byte-identical to the JSON the
  parser produced at ingest



### Requirement: attachments_json keeps only the linking state

The system SHALL retain in attachments_json only declared attachment
refs that have no attachments row yet (matched on result_id + name);
linked refs live in the attachments table alone — on BOTH upload lanes:
the batch ingest pass (bounded chunk rewrite post-link) and the tus
completion consumer (the same bounded chunk pass over the links that
landed in the promote, add-storage-v3).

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



### Requirement: Failure texts live in content-addressed dictionaries

The system SHALL store result failure texts deduplicated through
content-addressed dictionaries — `messages(hash, text)` and
`traces(hash, text)` with hash = sha256 hex of the text — with
`test_results.message_id` / `trace_id` carrying the referencing hash
('' when the text is empty). The raw `message` / `trace` columns SHALL
be dual-written until every reader migrates (their retirement is a
follow-up change). Dictionary writes SHALL be idempotent
(`INSERT … ON CONFLICT (hash) DO NOTHING`); because the key is
computable from the content, the write path SHALL NOT read the
dictionary back to resolve an id.

#### Scenario: the specimen ratio

- **WHEN** a report carries 802 failed results whose messages collapse
  to 145 distinct texts
- **THEN** the messages dictionary holds exactly 145 rows and each
  result row's message_id is the sha256 of its message

#### Scenario: idempotent re-ingest

- **WHEN** the same upload batch is retried
- **THEN** dictionary inserts conflict away and result ids resolve to
  the same hashes with no new dictionary rows



### Requirement: Existing rows are backfilled chunked and resumable

Pre-existing `test_results` rows SHALL have their dictionaries filled
and `message_id`/`trace_id` set by a chunked Go pass at Migrate —
keyset chunks over `(created_at, rid)` in bounded transactions, the
storage_meta cursor (`message_search_backfill`) advancing inside each
chunk's transaction, one `pending | <created_at>:<rid> | done` marker.
An interrupted pass SHALL resume at the next boot without rescanning
or skipping; a completed pass SHALL be a one-read no-op; rows born
with ids SHALL pass through untouched.

#### Scenario: crash mid-pass

- **WHEN** the process dies after chunk N committed
- **THEN** the next boot resumes at chunk N+1's cursor and the final
  state is byte-identical to an uninterrupted pass



### Requirement: The SQLite full-text index covers the dictionary only

On SQLite the dictionaries SHALL carry FTS5 external-content indexes
(`messages_fts` / `traces_fts`, content = the dictionary,
content_rowid = the dictionary rowid, unicode61 tokenization) kept in
sync by AFTER INSERT/UPDATE/DELETE triggers on the dictionary tables.
No writer SHALL touch the FTS tables directly; the index SHALL never
index result rows or duplicate dictionary text. On Postgres the
dictionaries and columns ship without an FTS twin and the query
surface compiles a portable predicate (see query-api delta).

#### Scenario: index stays in sync by construction

- **WHEN** a new distinct message is ingested
- **THEN** its dictionary insert fires the FTS trigger and the text is
  immediately searchable — no rebuild window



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
The per-project DB-bytes estimate (`SELECT project_id, COUNT(*) FROM upload_files GROUP BY project_id` and its sibling scans) SHALL keep
a narrow project-leading covering index on every wide data table it scans
(`ix_upload_files_project`, `ix_results_project`): the rollup is the maintenance path's own
cost, and dropping the index would send it back to wide heap scans. The covering-scan plan
SHALL be pinned by the same EXPLAIN regression suite — the KEEP verdict is living evidence,
not a comment.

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



### Requirement: Hot read paths are schema-optimized

The report loading, aggregation, defect, and dashboard read paths SHALL
be optimized at the schema level with planner-pinned evidence,
maintaining functionality and the millions-of-runs scale posture.

#### Scenario: The report tree at scale

- **WHEN** a run's report tree loads against a seeded scale fixture
- **THEN** the hot scans run on covering/partial indexes with no heap
  row-loads beyond the data itself, EXPLAIN-evidenced
