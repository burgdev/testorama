# storage Specification

## Purpose

The storage plane: the blob ledger and raw bytes, dictionary-compressed result storage, GC, retention and rebuild, quotas, run artifacts, sharding, and versioned state snapshots.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `storage` — 16 requirements — the blob ledger, failure dictionaries, schema-optimized reads
- `storage-ops` — 9 requirements — mark-and-sweep GC, the retention ladder, rebuild, usage snapshots
- `run-artifacts` — 4 requirements — run-artifact storage and API — secondary: the Allure3 globals ingest convention serves ingest
- `storage-quotas` — 2 requirements — byte quotas via the blob ledger and the rows tier
- `fs-sharding` — 1 requirement — the sharded filesystem blob layout
- `state-snapshots` — 1 requirement — versioned state snapshots for disaster recovery
## Requirements
### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged under p/{project}/l/{test run}/raw/… and
referenced from the DB; attachments are content-addressed and deduplicated through the
blobs ledger (the requirement "The blobs ledger decides a blob write").

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw files exist under the test run prefix and identical attachments share one blob

#### Scenario: A re-sent attachment lands no request
- **WHEN** an attachment's content hash is registered in the blobs ledger
- **THEN** its landing issues no storage request, neither a presence probe nor a write,
  and identical attachments still share one blob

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

### Requirement: Mark-and-sweep GC
GC SHALL delete unreferenced blobs only under the maintenance lock with pre-delete
re-check and a grace period; blob delete time is max retention over referrers.
The same sweep SHALL verify registered blobs from the listing it already made,
flag and clear as the requirement "A registered-but-absent blob is flagged, never
probed for" states, and report both counts in its job summary.

#### Scenario: No live blob deletion
- **WHEN** GC runs while a concurrent upload references an old unreferenced blob
- **THEN** the blob survives the mark and the re-check (the pre-delete re-check;
  the racing writer never trusted a row with no live reference and wrote its
  bytes), and a reference that lands between the re-check and the delete, so
  that the ledger-row drop is refused, flags the row in the same step: the
  report shows the loss until the content lands again

#### Scenario: The sweep verifies registered blobs from its own listing
- **WHEN** the sweep finds a live ledger row whose object is absent from the listing
  it made, and the confirming presence probe agrees
- **THEN** the row is flagged missing; a row whose object is in the listing costs no
  probe, and a row first landed after the listing was taken is never flagged

#### Scenario: A sweep that deleted a live object flags it
- **WHEN** a reference lands between the pre-delete re-check and the delete, so the
  ledger-row drop is refused
- **THEN** the row is flagged missing in the same step and the summary counts it

#### Scenario: A returned object clears its flag
- **WHEN** a row flagged before the sweep started has its object back
- **THEN** the sweep clears the flag with one confirming probe; a flag set during
  the sweep is left alone

#### Scenario: The dry run writes nothing
- **WHEN** the sweep runs with the dry-run option
- **THEN** it reports the rows it would flag and would clear, and writes neither

#### Scenario: A reference that lands after the sweep's count
- **WHEN** a reference lands after the fresh count that follows the sweep's
  delete, so that the ledger row was dropped and the reference's own landing
  re-creates it
- **THEN** the row stands unflagged with its object gone, and the loss is flagged
  by the first read of the blob or by the next sweep's verify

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
result_grace_days, testrun_days, large_size_bytes) — the embedded ops.Ladder struct's
JSON tags ARE the wire contract shared by the OpenAPI schema, the web client and
the TUI; trend arrays SHALL serialize as arrays (never null) on an empty snapshot series;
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

### Requirement: Run-artifact storage
The platform SHALL store run-scoped artifacts in a `run_artifacts` table
with kind (stdout | stderr | error | attachment), name, provenance
source (ingested | api | cli), org_id on every row (the tenancy law),
inline TEXT bodies for text kinds capped at write time, and
content-addressed blob-plane refs (`{org}/blobs/{sha256}` + the blobs
ledger, deduped within the org only) for attachment rows. Row identity
is (testrun_id, kind, name, source): a re-write from the same lane
replaces (latest stdout wins), identical re-ingests are idempotent, and
distinct lanes never clobber each other.

#### Scenario: Idempotent re-ingest
- **WHEN** the same results batch (same `*-globals.json` bytes) uploads
  twice
- **THEN** the run's run_artifacts rows are unchanged (the registry
  noop gates the row pass, exactly like executor.json properties)

#### Scenario: Provenance-scoped replace
- **WHEN** the API lane writes stdout and later the CLI lane writes
  stdout with different content
- **THEN** both rows exist (their source columns differ) and each lane's
  next write replaces only its own row

### Requirement: Allure3 globals ingest convention
The ingest pipeline SHALL read the allure3 results-dir convention — any
file matching `*-globals.json` with `{attachments: [{name, type, source,
environment}], errors: [{message, trace, expected, actual,
environment}]}` — matching the allure3 reader's shapes field-for-field:
unknown fields tolerated, absent members empty, malformed JSON
quarantined like a bad result file. Entries anchor to the run the batch
belongs to (the executor.json journal discipline). Global attachment
bytes resolve from the same batch, an earlier batch's registry, or a
later batch (late linking); a never-arriving source stays an honestly
PENDING row (ref empty), never fabricated bytes.

#### Scenario: Same-batch bytes
- **WHEN** a batch carries a globals file and the attachment file its
  source names
- **THEN** the attachment row lands resolved (hash + blob ref + size)

#### Scenario: Late bytes
- **WHEN** the referenced attachment file arrives in a LATER batch on
  the same run
- **THEN** the pending row fills (blob + ledger + updated row) — never a
  second row

### Requirement: Run-artifacts API
`POST /api/v1/projects/{p}/testruns/{r}/artifacts` (results:write — the CI key lane) SHALL
register global errors and stdout/stderr captures from JSON bodies and global attachments
from multipart file parts; `GET …/artifacts` SHALL answer the globals section (per-kind
counts + 4 KiB capped previews); `GET …/artifacts/{id}` SHALL serve full bodies — inline
text verbatim for text kinds, the blob stream for attachments under the attachment serving
policy (allowlisted inline types, svg CSP pin, active types inert, everything else
downloads). A closed run refuses writes 409. Foreign-org and foreign-project runs answer
404s byte-identical to missing ones; every write is org-stamped.

#### Scenario: Crash capture from CI
- **WHEN** `testo upload --global-stderr crash.log --global-error 'segfault'`
  runs with `--testrun-ref` and no results dir
- **THEN** the ref's run resolves idempotently, both globals register,
  and the run finishes (a complete run with no results)

#### Scenario: Byte-identical foreign 404
- **WHEN** one org's principal probes another org's run id on any
  artifact route
- **THEN** the response is byte-identical to the same probe with a
  nonexistent run id

### Requirement: Globals surfaces
The run detail envelope SHALL carry a `globals` key (the same counts +
previews section) whenever the run has artifacts, absent otherwise; the
TUI run detail SHALL expose the same section as a fold (the [a] plane:
cursor-walkable rows, full-body open via the attachment opener ladder,
esc closes the fold before the detail); `testo run` SHALL auto-capture
the wrapped command's exit code as a run-level error global on
failure, and each output tail as its stdout/stderr global wherever
that stream flows through the wrapper (a pipe, a file: a CI runner
without a pty); where a stream is the terminal itself (cli, "The
wrapped command keeps its terminal": the wiring's test per stream,
CI or not), that global is absent, and a terminal on both streams
leaves the error global alone (best-effort — the finish must land
even when the capture lane is down).

#### Scenario: The fold
- **WHEN** a run with global errors is open in the TUI run detail and
  [a] is pressed
- **THEN** the globals fold renders (errors first, counts line, previews)
  and enter on a row opens its full body

#### Scenario: Failed command capture
- **WHEN** the command wrapped by `testo run` exits non-zero
- **THEN** the run carries a global error naming the exit code (signal
  context included) plus a stdout tail global when the command's
  stdout was wired through the wrapper and a stderr tail global
  likewise (a terminal on a stream drops that stream's global: a
  mixed wiring keeps the piped stream's tail); a terminal on both
  leaves the error global alone

#### Scenario: The capture under a pipe is unchanged
- **WHEN** the wrapper's stdout and stderr are pipes or files (every
  CI runner without a pty) and the command exits non-zero
- **THEN** both tail globals hold the command's bytes exactly as before
  `fix-run-wrapper-terminal-and-status`: the narrowing is the terminal
  case alone

### Requirement: Byte quotas via blob ledger
Storage usage SHALL be accounted exactly through a blob ledger (dedup-aware) and
bounded by global and per-project byte quotas enforced by the retention ladder
oldest-first, with keep rules never violated and usage exposed without storage
backend calls.

#### Scenario: Hard quota enforcement
- **WHEN** a project exceeds its quota and the quota job runs
- **THEN** attachments.large are deleted oldest-first until under limit; results
  and aggregates remain queryable; usage metric reflects the freed bytes

#### Scenario: Keep rules block the quota
- **WHEN** quota cannot be met without deleting keep-rule-protected items
- **THEN** nothing protected is deleted, and the job reports quota-unreachable
  (metric + status flag) instead

### Requirement: The rows tier moves the run's marker
The quota ladder's rows tier (the final rung: hard-deleting result rows oldest-first, age-blind, live-testRun-guarded, keep-rule-spared) SHALL emit
one run-scoped `result.purged` outbox event per hard-deleted result row, inside the same
transaction as the delete — the affected run's outbox marker (the ETag / tree-cache
invalidation clock) must move exactly when the run's tree shape changes. The earlier tiers
(attachment tombstones, raw prune marks) reshape no tree (the tree query reads neither
deleted_at-tombstoned attachment refs nor raw columns) and emit nothing.

#### Scenario: A rows-tier delete invalidates a cached tree

- **WHEN** quota enforcement hard-deletes a result row of a finished
  run whose grouped tree response is cached
- **THEN** the run's outbox marker advances (one `result.purged` row
  carrying the run's id) and the next tree request recomputes without
  the deleted leaf

#### Scenario: Tiers that reshape no tree emit nothing

- **WHEN** enforcement only tombstones attachment refs or marks raw
  files pruned
- **THEN** no outbox rows are written by those tiers

### Requirement: Sharded filesystem blob layout
The filesystem backend SHALL store content-addressed blobs under a 2-hex fanout
(blobs/{hash[:2]}/{hash}), keeping leaf directories bounded, while the S3 backend
stays flat.

#### Scenario: Million-blob store
- **WHEN** a busy installation accumulates millions of blobs
- **THEN** no directory holds more than ~1/256th of them and standard tooling
  (rsync, tar, backup agents) operates without pathological directory scans

### Requirement: Versioned state snapshots
Human-entered project state SHALL be persisted as versioned JSON snapshots in the
project's blob storage (event-driven debounced + explicit export), importable into
a fresh database through schema-version transformers, with secrets excluded.

#### Scenario: Disaster recovery
- **WHEN** the DB is lost and restored via migrate → re-ingest raw → import
  latest snapshot → reconcile --repair
- **THEN** mutes, defect classifications, issue links, saved filters, pattern
  rules, and project settings are all present; keys/users must be re-created

#### Scenario: Older snapshot imports
- **WHEN** a snapshot with schema_version 1 is imported by a binary at v2
- **THEN** the v1→v2 transformer runs and import succeeds; a snapshot claiming a
  FUTURE version is rejected with a clear error

### Requirement: A test of the usage view's instance plane forces the rollup state it asserts

A test that asserts the instance plane's usage figures (`GET /api/v1/admin/usage`, read by an instance-plane principal) EQUAL the ledger SHALL
first force the rollup state by calling the refresh verb after its
ledger seeds, SHALL assert the figure on the refresh verb's own response
and on the read after it, each with an `as_of` not earlier than the
wall-clock time (epoch ms) the test took immediately before the refresh,
and SHALL compare `blob_bytes` with `SUM(size)` over the live `blobs`
rows (`refcount > 0`) read after the refresh. It SHALL NOT depend on
whether a boot pass of the job registry has written a bucket before its
read. A test that pins the lag by design (a snapshot it writes, a ledger
it moves) is the archived law's own pin and is not bound here. The LAW
of the instance plane's figures is the archived requirement `Usage
snapshots and the storage analytics read`
(`openspec/specs/storage/spec.md`, with its scenarios `The view reads
the rollup, not the ledger` and `The manual refresh verb`): this
requirement restates none of it and changes none of it.

#### Scenario: The test forces the rollup state
- **WHEN** a test seeds live blobs into the ledger, calls the refresh
  verb as an instance-plane principal, then reads
  `GET /api/v1/admin/usage?scope=org`
- **THEN** the refresh response and the read after it both carry an
  `as_of` not earlier than the wall-clock time taken immediately
  before the refresh, `org_id` null, and a
  `blob_bytes` equal to `SUM(size)` over the live `blobs` rows read
  after the refresh

#### Scenario: The test does not race the boot passes
- **WHEN** `TestOrgsUsageViewOrgBound` asserts the instance plane's
  `blob_bytes` in a race-built run whose boot takes longer than the
  registry's first boot slot
- **THEN** the assertion does not depend on whether a boot pass wrote a
  bucket before the seeds, because the test forced the rollup state
  first; the one residual window (a boot pass reading the ledger before
  the seeds and writing after the refresh, overwriting the org row)
  is named in the design, not claimed away

### Requirement: A connection opened under a writer does not stall

A SQLite read-pool connection SHALL NOT take the database's write lock when it opens: no pragma in the read pool's DSN SHALL require it. The auto-vacuum setting SHALL be applied by the write pool's single connection (so a fresh file is created INCREMENTAL) and SHALL persist in the file header. A read connection first opened while a write transaction is open SHALL answer its query without waiting for the busy timeout.

#### Scenario: A reader opens under a writer
- **WHEN** a write transaction is open and a new read-pool connection
  runs its first query
- **THEN** the query answers within a second and no `SQLITE_BUSY` is
  raised

#### Scenario: A fresh file is created incremental
- **WHEN** a new SQLite file's first connection is the write pool's and its first table is created through it, with no Migrate conversion run
- **THEN** `PRAGMA auto_vacuum` reads 2

#### Scenario: An existing database keeps its setting
- **WHEN** a file whose header reads INCREMENTAL is opened by this build and served
- **THEN** `PRAGMA auto_vacuum` still reads 2, and a file still NONE converts once through Migrate as before

### Requirement: The write pool's one connection is never awaited twice

The SQLite write pool SHALL keep exactly one open connection (the
single serialized writer). A call that holds that connection in an open
transaction SHALL NOT issue a statement on the write pool outside that
transaction (directly, or through a writer bound to the pool such as the
audit writer) before the transaction has committed or rolled back: such
a statement waits for a second connection that cannot be granted while
the transaction holds the only one. An audit row such a call writes
SHALL go either through the transaction itself or, collected inside
it, after its commit on the same call's context — never through the
read pool (which cannot write under the lock the transaction holds from
its BEGIN) and never by widening the pool. A pattern save's
claim-release rows take the second road.

#### Scenario: A save that releases a claim completes

- **WHEN** a pattern save splits an occurrence off a defect, the split-off shape's registry claim on that defect is deleted inside the save's transaction, and the transaction commits
- **THEN** the save answers its result, and its audit row for the released claim is written after the commit

#### Scenario: Nothing waits behind a pattern save's transaction

- **WHEN** a pattern save holds the SQLite write pool's connection in an open transaction
- **THEN** no statement is issued on the write pool outside that transaction until it has committed or rolled back

### Requirement: A pattern save locks its defect rows before its pattern row

A pattern save's transaction SHALL hold the row lock of every
`defects` row it writes that a live attach can also lock before it
writes an existing `custom_patterns` row: the deprecated per-defect
verb's save and clear, a custom pattern's edit or delete, a plugin
rule's accept and revoke, and a merge's broaden alike. The lock SHALL
be taken with a portable statement on every supported engine and SHALL
write no value and emit no event. The live attach's order (the defect
row, then the pattern row) is the family's one order.

#### Scenario: A narrowing save and a live attach do not deadlock

- **WHEN** on Postgres a live attach holds the defect row of a shape a
  narrowing save is splitting off, and the save starts
- **THEN** the save waits for the defect row before locking its pattern
  row, the live attach's pattern bump succeeds, both transactions
  commit, and neither is aborted as a deadlock

#### Scenario: The pattern row is never locked first

- **WHEN** a pattern save waits for a defect row another transaction
  holds
- **THEN** a third transaction can still lock that save's pattern row:
  the save has not written it

### Requirement: The blobs ledger decides a blob write
Every writer of a content-addressed blob SHALL ask the blobs ledger before
the object store, through one door: a hash whose ledger row carries a live
reference and no missing flag is REGISTERED and lands no storage request,
neither a presence probe nor a write (the object is there by construction:
every ledger row is written after its object's write completed); any other
hash — no row, a row with no live reference, a flagged row — lands exactly
one write and no presence probe. The ledger SHALL be asked once per pass
for the pass's distinct hashes, never per link. The object store's
interface SHALL carry no put-if-absent: a presence probe before a write is
not a dedup (it costs a request per blob, and a dedup hit still rewrote the
whole object). Writers of one new hash in flight both write; content
addressing makes the second write identical bytes over identical bytes. A
landing SHALL clear its hash's missing flag. The `attachment.stored` event's
dedup flag SHALL report the ledger's verdict.

#### Scenario: Registered content lands no request
- **WHEN** an ingest batch carries an attachment whose hash is registered in
  the org
- **THEN** the attachment pass issues no presence probe and no write for it,
  the reference row lands, the refcount moves by the ref-row rule, and the
  event reports a dedup

#### Scenario: New content lands one write
- **WHEN** an ingest batch carries an attachment whose hash has no ledger row
- **THEN** the pass issues exactly one write for it and no presence probe,
  and the event reports no dedup

#### Scenario: A hash with no live reference, or a flagged one, is written
- **WHEN** every reference to a hash is tombstoned, or the hash's row is
  flagged missing
- **THEN** the pass writes the object once, probes not, and the landing
  clears any flag

#### Scenario: Every ledger-aware writer asks the ledger
- **WHEN** run artifacts, a tus upload, a comment attachment or a space icon
  carry a registered hash
- **THEN** no storage request is issued for it; the remote-import report
  snapshot, which keeps no ledger row, writes once and probes not

#### Scenario: No write path probes presence
- **WHEN** any backend's write path is exercised
- **THEN** it issues no presence probe: on S3 a write is one `PutObject`
  below the multipart threshold and the multipart requests above it, and
  never a `HeadObject`

### Requirement: A registered-but-absent blob is flagged, never probed for
The blobs ledger SHALL carry a per-row missing flag and SHALL be the only
record of absence: presence is never probed for on the write path or by
the report. A blob read through the server's store that answers not-found
for a key whose row is unflagged SHALL flag the row, with at most one
write per row between two clears; a read whose bytes do not hash to
the key, or whose stream the store's own decoder rejects, SHALL flag
the row too; any other error flags nothing, and a read that stops
before its end gives no verdict. The GC sweep SHALL verify
registered rows from the listing it already made: a live row absent from
the listing is confirmed with one presence probe and flagged when the probe
agrees; a flag older than the sweep is cleared when the probe finds the
object returned; a dry run counts and writes nothing. A sweep delete after
which a live reference is found by a fresh count SHALL flag the
row. The flag SHALL make the row untrusted by every writer and missed by
the report, and SHALL be cleared only by a landing or a confirmed return;
nothing fabricates or restores bytes.

#### Scenario: A read flags the row
- **WHEN** an attachment read through the server's store answers not-found
  for a registered blob
- **THEN** the row is flagged once, a second such read writes nothing, and
  the next synthesis reports the attachment missed

#### Scenario: A tampered object is flagged at its end
- **WHEN** a registered blob's bytes do not hash to its key and a reader
  reads the object to its end
- **THEN** the row is flagged and both hashes are logged; a read that stops
  before the end flags nothing

#### Scenario: The sweep flags from its listing, confirmed
- **WHEN** a live ledger row's object is absent from the sweep's listing
- **THEN** one presence probe decides: absent flags the row, present leaves
  it unflagged

#### Scenario: The sweep costs nothing on a healthy instance
- **WHEN** every live row's object is in the sweep's listing
- **THEN** the verify phase issues no storage request

#### Scenario: A landing clears the flag
- **WHEN** content whose hash is flagged missing lands again through any
  writer
- **THEN** the object is written, the flag is cleared, and the next
  synthesis reports the attachment present

#### Scenario: A frame the decoder rejects is flagged
- **WHEN** a registered blob's stored frame is rejected by the store's own
  decoder, at the open or mid-stream, by an error that is neither a transport
  failure nor a cancellation
- **THEN** the row is flagged, and the next synthesis reports the attachment
  missed

