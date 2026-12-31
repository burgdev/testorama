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
Every uploaded byte SHALL be stored unchanged on the run's raw plane — one pack
object per ingest batch under p/{project}/l/{test run}/packs/ for the files below
the pack ceiling, a file's own object under p/{project}/l/{test run}/raw/… at or
above it (the requirement "Raw files of a batch form one pack") — and
referenced from the DB; attachments at or above the ceiling are
content-addressed and deduplicated through the blobs ledger (the requirement
"The blobs ledger decides a blob write"), and a small attachment is a member of
its batch's pack (the requirement "Small attachments are pack members and the
ledger says where a hash's bytes live").

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw bytes exist under the test run prefix (in its packs or as
  standalone objects) and identical attachments share one blob at or above the
  ceiling, or one member per batch below it

#### Scenario: A re-sent attachment lands no request
- **WHEN** an attachment's content hash is registered in the blobs ledger
- **THEN** its landing issues no storage request, neither a presence probe nor a write,
  and identical attachments still share one blob

#### Scenario: A pack's members read back unchanged
- **WHEN** a batch's files are stored as members of its pack and read back through
  the storage abstraction
- **THEN** each member's bytes equal the uploaded bytes and its frame's hash,
  whatever the compression setting

### Requirement: Disk hygiene floor
M0 SHALL ship a disk-cap alarm and manual delete; full GC/rebuild/snapshots land in
add-storage-ops (architecture §12 phasing). The manual delete SHALL keep a pack
that a live attachment or run-artifact row still names a member of, and the
response's `retained` count SHALL tell how many packs were kept.

#### Scenario: Disk pressure
- **WHEN** storage exceeds the configured cap ratio
- **THEN** ingest pauses with an alarm event rather than silently filling the disk

#### Scenario: A held pack survives the manual delete
- **WHEN** a run's storage is deleted manually while a live attachment or run-artifact
  row names a member of one of its packs
- **THEN** the pack is kept and counted in the response's `retained`, the run's other
  stored objects go, and once the last hold is gone a later delete takes the pack; a
  manual delete that drops a held pack, or a `retained` that counts anything but the
  kept packs, reds the pin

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
re-check and a grace period, and only when the blob's last access is older than the
access grace (a recently read blob stands one grace past its last reference's release);
blob delete time is max retention over referrers.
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
- **THEN** the sweep clears the flag with one confirming probe; a flag set during the
  sweep is left alone

#### Scenario: The dry run writes nothing
- **WHEN** the sweep runs with the dry-run option
- **THEN** it reports the rows it would flag and would clear, and writes neither

#### Scenario: A reference that lands after the sweep's count
- **WHEN** a reference lands after the fresh count that follows the sweep's
  delete, so that the ledger row was dropped and the reference's own landing
  re-creates it
- **THEN** the row stands unflagged with its object gone, and the loss is flagged
  by the first read of the blob or by the next sweep's verify

#### Scenario: A recently read blob stands one grace
- **WHEN** an unreferenced blob's last read is newer than the access grace
- **THEN** the sweep holds the object and counts it in the dry run, and the first sweep
  past the access deletes it — the reach is the lanes that release a reference without
  the grace (the quota tiers, the delete-intent lane); the TTL branch never strands a
  recently read blob, its reference being held by the same grace

### Requirement: Layered retention ladder
Retention SHALL be configurable as a monotonic ladder (large attachments, attachments,
passed raw, failed raw, result rows, test run rows; aggregates forever); purged layers leave
tombstones so test run views and rendered reports stay coherent. Every TTL tier SHALL
ALSO demand the access grace: a layer is deleted only when BOTH hold — its age is past
the tier's TTL AND its effective last access is older than the grace, a ladder rung
(`access_grace_days`, default 14, 0 = off and the ladder is age-only as before this
change). A never-read object is held by nothing (its stamp reads 0, older than any
grace, so a never-read object is deletable at its TTL exactly as before this change,
also where that TTL is shorter than the grace); a test run's effective access is the newest of its own
reads and its objects' reads — the run row's stamp, the stamps of the blob rows its
live attachment and run-artifact refs name, and the stamps of its pack rows. The quota
tiers and the delete-intent lane stay access-blind (a space trigger and an explicit
user delete are not the age trigger; the pin's quota precedent is the
answer — protected bytes still count, and a quota only protected data
can meet reports quota-unreachable, an honest defined state, never a
hang), while
the object sweeps hold recently read bytes for at most the grace, and the dry run and
the job summary report what the grace holds back, per tier, as counts and bytes (the
requirement "The access stamp" carries the stamp's own law). The ladder SHALL carry a
pin rung: a pinned run is exempt from the TTL sweep and quota tiers, pinned bytes still
count toward quota, and a pin SHALL never change visibility (a hidden pinned run stays
hidden) nor resurrect purged layers. The TTL sweep SHALL shield the newest 2 non-live runs
of the org (the keep-floor; live runs never consume floor slots, hidden runs count) and
SHALL run before quota evaluation. Any sweep projected to delete more than 50% of the
org's runs SHALL refuse unless the caller carries the dry-run confirm token (bound to the
projected run set, the projection carrying the same access predicate as the purge) via
the CLI `job run gc --confirm <token>` flag or the one-shot
`TESTORAMA_GC_CONFIRM` env — the flag wins. Per-project ladders and attachment rules may
only shorten retention (an access-grace override may only shorten or disable the grace,
never lengthen it); a longer override clamps to the org default with a loud warning.

#### Scenario: Passed raw expires first
- **WHEN** a test run is older than the passed-raw TTL but younger than the failed-raw TTL
- **THEN** its passed results' raw files are purged (their registry rows and
  markers; a packed file's bytes leave with its pack, the requirement "A batch
  pack is retained by its holds"), failed raw remains, and the test run view
  shows counters plus "raw pruned" markers for the passed results

#### Scenario: A packed passed result's bytes outlive its row

- **WHEN** a passed result's raw is a member of a pack that a failed result's raw
  or a live attachment still holds
- **THEN** its row and marker die at raw.passed, its member's index row dies with
  them when nothing else names the member, and the pack stays until its last
  hold is released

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

#### Scenario: A never-read run dies at its TTL
- **WHEN** a non-live, unpinned run past its testrun TTL was never read since its write
- **THEN** the sweep deletes it exactly as the age-only ladder did (its stamp reads 0,
  which holds nothing, whatever the TTL and the grace), and the guard's
  projection counts it the same way

#### Scenario: A run read yesterday stands past its TTL
- **WHEN** a run past a tier's TTL carries a last access newer than the access grace
- **THEN** the tier's deletion is held while the grace stands and completes on the
  first sweep past the access, and the held tier is counted in the dry run and the job
  summary (a count and bytes per tier)

#### Scenario: The grace off is the age-only ladder
- **WHEN** access_grace_days is 0
- **THEN** every tier deletes on age alone and every held-back count is zero — the
  behaviour of the ladder before this change

#### Scenario: A shared blob's read holds every referring tier
- **WHEN** a blob is read through one run's report and another run's live attachment row
  names the same blob, that run past its attachments TTL with no read of its own
- **THEN** the other run's attachment tier is held: the blob's stamp is the newest read
  of an object both runs' effective access derives from

#### Scenario: The quota tiers stay access-blind
- **WHEN** an over-quota scope's oldest deletable data was read within the grace
- **THEN** the quota walk still tombstones and deletes rows as before this change (the
  ledger frees at once), while the storage sweeps hold recently read bytes for at most
  the grace — a bounded delay, never a quota hang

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
With a cold root the rebuild SHALL read both roots and record for each blob and
pack the root it was found in, hot when it is in both.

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
content-addressed refs for attachment rows — a blob-plane ref
(`{org}/blobs/{sha256}`) at or above the pack ceiling and for the API and CLI
lanes, a pack member's ref below it when the bytes are the ingest batch's own
(the requirement "Small attachments are pack members and the ledger says where
a hash's bytes live") — each counted in the blobs ledger, deduped within the
org only. Row identity is (testrun_id, kind, name, source): a re-write from the
same lane replaces (latest stdout wins), identical re-ingests are idempotent, and
distinct lanes never clobber each other.

#### Scenario: A small ingested globals attachment is a pack member
- **WHEN** an ingested `*-globals.json` names an attachment whose 20 KB file is
  in the same batch, or landed in an earlier batch of the run
- **THEN** the run_artifacts row's ref names that member, no blob object is
  written, the ledger row carries `pack`, and the body serves by range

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
Every write SHALL go to the hot root. A hash whose row says its object is in
the cold root SHALL count as not registered: it lands exactly one write in the
hot root, and the landing records the place hot with the time of the change.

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

#### Scenario: Cold content uploaded again returns to hot
- **WHEN** an upload carries a hash whose object is in the cold root
- **THEN** one write lands in the hot root, the row says hot, the event reports
  no dedup, and the object is not moved again before a full cold age has passed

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
With a cold root, absent SHALL mean absent from both roots: a read that finds
nothing in the root the row names asks the other root once, serves the object
from there and flags nothing; the sweep flags a row only when both roots answer
absent. A miss at a cold root that is unset or unavailable is no evidence and
SHALL flag nothing. Clearing a flag because the object returned SHALL leave the
row's place as it is.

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

#### Scenario: The object is in the other root
- **WHEN** a row says hot and the object stands only in the cold root
- **THEN** the read serves it, verified, and flags nothing, and the next sweep
  corrects the row's place

#### Scenario: The cold root is not there
- **WHEN** a row says cold and the cold root is unset, unmounted or empty
- **THEN** the read answers a storage error, not a miss, no row is flagged by
  reads or by the sweep, and the object is served again once the root is back

#### Scenario: A cold object's flag is cleared
- **WHEN** a flagged cold blob is found back in the cold root by the sweep
- **THEN** the flag is cleared and the row still says cold

### Requirement: Raw files of a batch form one pack
Every ingest batch SHALL store the bytes it stages as ONE object, its pack,
under `p/{project}/l/{test run}/packs/{batch id}.tpk`: every file below the
pack ceiling (`limits.pack_ceiling_kb`, default 64; 0 stores every file as
its own object under the earlier key laws) is a member — result files of every
format, context files, globals, parse failures, orphans, late arrivals and
attachment-class bytes alike — and a file at or above the ceiling keeps its
own object. A batch with nothing to store SHALL write no pack. Members SHALL
be content-addressed within the pack, one per distinct hash in declaration
order, and a pack's bytes SHALL be deterministic for one member list. The
format SHALL be self-describing and versioned: a magic naming the format and
its version, then one frame per member carrying the file's name, version,
original size, stored length, encoding and the sha256 of its original bytes,
then the payload — its own zstd frame under the storage's compression
settings and skip-list, or its raw bytes for media the skip-list names — so a
whole pack is walkable without the DB and one member is decodable alone. The
pack object SHALL be stored byte-exact: the transparent compression layer,
which frames a whole object as one zstd stream, never re-frames it. The index
SHALL live in the DB, in a new migration: one row per pack (its key, the
batch id, the org, project and testRun, the stored size, the sha256 of the
stored bytes, the member count, the creation time, a missing flag) and one
row per member (the pack, the hash of the original bytes, the frame's offset
and its whole length — header plus payload —, the original size, the
encoding). A registry row, an
attachments row or a run-artifacts row names a member by a REF: the pack's
key followed by the member's hash — a ref carries no offset, is servable
under `/files/`, and cannot be forged by an uploaded file name (no raw key
carries `packs` as its fifth segment). The pack SHALL land before its rows,
in the batch's write transaction where the raw puts land today; the pack's
rows SHALL commit with the batch's or not at all. A pack object whose rows
never committed SHALL be deleted by the writer when it can, and otherwise by
the sweep. Existing runs SHALL stay readable without moving a byte: a row
that names a stored key is read as before, a row that names a pack member by
the pack path, and one run may hold both kinds of row.

#### Scenario: A 2,000-result run leaves one object per batch
- **WHEN** 2,000 result files of 1–10 KB, 400 attachments of 8 KB referenced
  by results of their own batch and 4 attachments of 200 KB are uploaded in
  batches of 50 files (49 batches, each holding files below the ceiling) at
  the default ceiling
- **THEN** storage holds 49 pack objects and 4 blob objects — 53, where the
  earlier layout held one per file — and the writes number 53: one per pack,
  one per attachment above the ceiling; no request or object scales with the
  number of files

#### Scenario: A file at the ceiling is its own object
- **WHEN** a batch carries a 70 KB orphan binary and a 63 KB one
- **THEN** the first keeps its own object under the raw key law and the
  second is a member of the batch's pack

#### Scenario: A re-sent batch writes no pack
- **WHEN** every file of a batch reports noop against its registry row or its
  attachments-plane anchor
- **THEN** no pack object is written and the object count does not move

#### Scenario: A failed pack write commits nothing
- **WHEN** the pack's write fails, under a cancelled context or a backend error
- **THEN** the batch's transaction rolls back whole — no batch row, registry
  row, index row or attachments row — no object is visible, and the client's
  retry lands the batch once

#### Scenario: A pack is walkable without the DB
- **WHEN** a pack object is read whole with no database at hand
- **THEN** every member's name, version and bytes are recovered and hash to
  its frame's hash; a frame that yields more than its declared size, or a
  magic of another format version, fails loudly

#### Scenario: An earlier run reads as before
- **WHEN** a run ingested before this change, one object per file, is read,
  purged or has its storage deleted — or a run mixes batches of both kinds
- **THEN** every path answers by the row's own shape, and no byte moves

#### Scenario: Packing turned off
- **WHEN** the ceiling is set to 0
- **THEN** new batches store every file as its own object under the earlier
  key laws, and earlier packs stay readable

### Requirement: A packed member is read by range and a failed read flags the pack
A reader SHALL open a stored address by its shape: a blob key or a stored key
as before; a pack ref through the index — the pack and the hash resolve to the
frame's offset and its whole length — and ONE ranged read of exactly that range
(the S3 `Range` header, a read at an offset on the filesystem), never a
whole-pack read. The read SHALL go to the root the pack's row names; a
pack absent there is looked for once in the other root before it counts as
missing, under the rules of the requirement "A registered-but-absent blob is
flagged, never probed for". Before any byte is served the frame SHALL be verified: its
magic, its declared lengths against the range read, and the sha256 of the
decoded bytes
against the ref's hash. A pack object that is missing, a range the object's
real size does not contain (an unsatisfiable range, a short read), or a frame
that fails verification SHALL answer the storage's not-found error — every
caller's standing miss path: the report's placeholder, the 404s and their
guidance — and SHALL flag the PACK on its index row, once between two clears,
with a log line naming the pack, its testRun and the operation. A ref whose
member row the index no longer carries (a purged member) SHALL answer the
storage's not-found error and flag nothing: its pack is whole. A pack of an
unknown format version SHALL be an error, not a miss, and flag nothing; a
read that fails for any other reason (a cancelled context, a backend error)
SHALL flag nothing. An unadapted reader of a pack ref answers the storage
miss, never other bytes. The flag SHALL have the consumers the blobs ledger's
missing flag has, with the same answers: a live attachment whose row names a
member of a flagged pack is missed by report synthesis (extending the
requirement "Missing attachments follow the registry"); a hash landed only in
flagged packs is not answered by the landed-hash probe (extending "Landed-hash
probe (the resume seam)") and the linked-attachment noop adds a repair job for
a re-sent hash whose row names a flagged pack's member, so the re-send lands
the bytes through the door; a member of a flagged pack is not read again (no
request is spent on a known-missing pack). A tombstoned packed attachment is
missed from its tombstone: its bytes cannot be reclaimed alone and leave with
the pack. The next landing of such a hash through the blob plane's one door —
a repair job or any other lane — SHALL repoint the live references that name
the flagged pack's member to the landed copy, in the landing's transaction —
the live attachments and run-artifacts rows;
registry rows and their noop shadows keep the member's ref (raw anchors are
served or missed with their pack, and the noop-anchor invariant is
untouched). The flag SHALL be cleared by the sweep alone, when it finds the
object back.
THE HAND-OFF to `fix-storage-trust-registered-blobs`: that change's flag
records a blob object's absence on the ledger row and is set by a blob-key
read; this one records a pack's absence on the pack's row; a ledger row is
never flagged by a packed read.

#### Scenario: A packed attachment is served by one ranged read
- **WHEN** a reader opens a packed attachment's ref
- **THEN** the object store receives exactly one ranged read of the frame's
  length, the served bytes hash to the ref's hash, and no whole-pack read,
  presence probe or write is issued

#### Scenario: A missing pack
- **WHEN** a read finds a pack object gone
- **THEN** it answers not-found and flags the pack once; the next synthesis
  misses the pack's live packed attachments, the landed-hash probe stops
  answering their hashes, and a second read of the pack writes nothing more

#### Scenario: A range beyond the pack
- **WHEN** the index names a range the object's real size does not contain —
  a truncated or a replaced object
- **THEN** the read answers not-found and the pack is flagged

#### Scenario: A tampered member
- **WHEN** a member's decoded bytes do not hash to its ref, or its frame
  yields more than its declared size
- **THEN** no byte is served and the pack is flagged

#### Scenario: A purged member flags nothing
- **WHEN** a reader opens a ref whose member row the index no longer carries
- **THEN** it answers not-found and writes no flag: the pack is whole

#### Scenario: Another failure flags nothing
- **WHEN** a packed read fails on a cancelled context or a backend error
- **THEN** the error flows on and the pack is not flagged

#### Scenario: A landing repairs and repoints
- **WHEN** a hash whose live attachments rows name a flagged pack's member
  lands again through the blob plane's door
- **THEN** those rows name the landed copy once the landing's transaction
  commits, and the next synthesis reports them present

#### Scenario: A member of a cold pack
- **WHEN** a reader opens a member of a pack whose row says cold
- **THEN** the cold root receives exactly one ranged read, the hot root none,
  and the served bytes hash to the ref's hash

### Requirement: A batch pack is retained by its holds
A pack SHALL be retained while any row holds it: an `upload_files` row of any
status naming one of its members, or a live attachments or run-artifacts row
naming one. Every purge SHALL keep its letter at the row level — the raw
ladder's per-result tombstones and per-file row deletes, the attachments
ladder's tombstones, the delete-intent lane's tier-by-tier pass, the quota
tiers — and release only its own rows: a packed member's bytes are never
deleted per member, because a pack is immutable. When a file's registry rows
die and no other registry row, no live attachments or run-artifacts row names
its member, the member's index row SHALL die with them, so nothing resolves
the purged member; its bytes leave when the pack does. The GC SHALL delete a
pack object, then its index rows, when no row holds it and the pack is older
than the sweep's grace window and the pack's last access is older than the
access grace (a recently read pack stands one grace past its last hold's
release); a failed object delete SHALL keep the rows for
the next sweep. The sweep SHALL list each run's pack prefix once (paged): an
object with no index row past the grace window is an orphan and is deleted;
an index row whose object is absent is flagged, after one confirming presence
probe; a flag older than the sweep is cleared when the object is back; a dry
run counts and writes nothing. When the GC hard-deletes a run's rows it SHALL
list the run's prefix once and delete every object left under it. The manual
run-storage delete SHALL keep its law for blobs (never deleted) and apply it
to attachment bytes inside packs: a pack with no live attachment or
run-artifact member is deleted, a pack with one is kept, and the response
counts the kept packs in a `retained` field beside `deleted`.

#### Scenario: The last hold releases the pack
- **WHEN** a pack's last registry row and last live attachment row are gone
- **THEN** the next sweep past the grace window deletes the object and its
  index rows and counts one object; a failed delete keeps the rows and the
  next sweep retries

#### Scenario: A purged file leaves nothing that names it
- **WHEN** a packed file's registry rows die and no other registry row,
  attachments or run-artifacts row names its member
- **THEN** the member's index row dies in the same pass and no read resolves
  the member, while the pack serves its other members

#### Scenario: A content-deduped twin keeps the member
- **WHEN** a packed file's own registry rows die but a twin's noop row (another
  file name, the same bytes) still carries its key
- **THEN** the member's index row stays, the twin's ref resolves, and the
  member dies only when the twin's row dies too

#### Scenario: An orphan pack is swept
- **WHEN** a pack object has no index row
- **THEN** the sweep deletes it past the grace window and leaves it alone
  inside the window (a write whose rows are still in flight)

#### Scenario: The sweep flags and clears from its listing
- **WHEN** a pack's index row names an object its listing does not carry and
  the confirming probe agrees — or a pack flagged before the sweep is back
  in the listing
- **THEN** the first is flagged and the second is cleared, and a healthy
  instance spends one listing per run and no probe

#### Scenario: A run's death sweeps its prefix
- **WHEN** the GC hard-deletes a run's rows
- **THEN** one listing of the run's prefix finds every object left under it
  and each is deleted

#### Scenario: The manual delete keeps attachment bytes
- **WHEN** an operator deletes a run's storage
- **THEN** standalone objects and packs without a live attachment or
  run-artifact member are deleted, a pack with one is kept, and the response
  carries `deleted` and `retained`

#### Scenario: The dry run writes nothing
- **WHEN** the sweep runs with the dry-run option
- **THEN** it reports the packs it would delete, flag or clear and writes
  neither

#### Scenario: A recently read unheld pack stands one grace
- **WHEN** a pack's last hold is released and its last read is newer than the access
  grace
- **THEN** the pack phase holds the object and rows (counted in the dry run), and the
  first sweep past the access takes them

### Requirement: Small attachments are pack members and the ledger says where a hash's bytes live
An attachment-class file below the pack ceiling SHALL be stored as a member of
its batch's pack and never as a blob object: the same-batch-referenced one
(no `upload_files` row, as before), the late and the orphan ones (whose
registry row and, once linked, whose attachments row name the same member —
one copy), and the run-artifact attachment entry whose bytes are the batch's
own or an earlier batch's registry. An attachment at or above the ceiling
SHALL stay a content-addressed blob object written through the blob plane's
one door. Within a batch one member SHALL serve every link of a hash. Across
batches and runs a small attachment's bytes SHALL be written again as a
member of each landing batch's pack — bounded by one member below the ceiling
per hash per batch: a pack belongs to one testRun, and a reference from one
run into another run's pack would couple their retention and break the law
that shared attachment bytes are never deleted with a run. The blobs ledger
SHALL record on its row where a hash's canonical copy lives (`stored_as`):
`blob` — a content-addressed object exists, or is trusted to exist, at the
hash's blob key — or `pack` — the bytes exist only as pack members. A ledger
row first created by a packed reference SHALL carry `pack`; a reference into
a pack SHALL never change an existing row's value; a blob write through the
door SHALL set it to `blob`. A `pack` row with no live reference SHALL be
dropped by the ledger's reconcile as any unreferenced row is, with no object
to delete; a row the reconcile re-creates SHALL carry `pack` when every live
reference of the hash names a pack member. The `attachment.stored` event's
dedup flag for a packed member SHALL report the ledger's verdict — whether
the hash was already registered in the org. THE HAND-OFF to
`fix-storage-trust-registered-blobs`: its rule that a registered hash lands
no storage request is true of a `blob` row only; its door SHALL treat a `pack`
row as not registered, so a blob-plane writer — a tus upload, a comment
attachment, an API or CLI run artifact, a space icon, a repair job — writes
the object and the row becomes `blob`, while the packed references keep
serving from their members.

#### Scenario: A small attachment is stored once
- **WHEN** a batch carries a result and the 8 KB attachment it references
- **THEN** the attachment is a member of the batch's pack, no blob object
  exists for its hash, the attachments row names the member, and the ledger
  row carries `pack` with its refcount

#### Scenario: A large attachment stays a blob
- **WHEN** an attachment of 200 KB lands in a batch
- **THEN** it is a blob object through the door, its row carries `blob`, and
  the ledger's rule for a registered hash is unchanged

#### Scenario: The same small attachment in two batches
- **WHEN** the same 8 KB bytes arrive in two batches of one run, or in two
  runs
- **THEN** each landing batch's pack holds one member and each attachments
  row names its own; no reference crosses a pack

#### Scenario: A packed hash is not trusted at the blob key
- **WHEN** a tus upload, a comment attachment, an API run artifact or a space
  icon carries a hash whose ledger row says `pack`
- **THEN** the writer writes the object once, the row becomes `blob`, and the
  packed references keep serving from their members

#### Scenario: A late attachment links without a second copy
- **WHEN** an attachment file lands in one batch and the result referencing
  it in a later batch
- **THEN** the attachments row names the first batch's member and no blob
  object is written

#### Scenario: The event's dedup flag for a packed member
- **WHEN** a packed member's hash is new to the org, and when the org already
  registered it
- **THEN** the event reports no dedup in the first case and a dedup in the
  second — the verdict a blob write would report

#### Scenario: An unreferenced packed hash leaves the ledger
- **WHEN** every reference to a `pack` row is tombstoned or gone
- **THEN** the reconcile drops the row, with no object to delete, and usage
  no longer counts it

### Requirement: Concurrent storage writes are bounded at the wire

The S3 backend SHALL bound the storage WRITES in flight per process at
`[storage] max_inflight` (`TESTORAMA_STORAGE_MAX_INFLIGHT`, default 8;
0 = no bound): every S3 request whose method mutates (PUT, POST, DELETE;
the multipart's parts and control requests included) SHALL take a slot
before it is sent and SHALL wait for one at most `[storage]
inflight_wait` (`TESTORAMA_STORAGE_INFLIGHT_WAIT`, default 2s, minimum
100ms). A request that gets no slot within the wait SHALL answer
`storage.ErrBusy` without being sent, and the SDK's retryer SHALL NOT
retry it (the caller's own retry is the backoff). Reads (GET, HEAD)
SHALL take no slot and never wait: the 429 an ingest owes is a function
of the write load alone. The fs backend has no gate. The bound is per
process (a deployment that runs the jobs in their own process holds one
gate per process).
With a cold root the bound is per root: each root holds its own gate of
`max_inflight` slots, and the admission of an ingest batch reads the hot root's
gate alone. The two settings are boot-time like the storage URL
and SHALL be validated at boot: a negative `max_inflight` fails startup
naming the key and the env and stating that 0 turns the bound off;
`inflight_wait` under 100ms fails the same way.

#### Scenario: The limit holds under a burst
- **WHEN** 200 puts run from eight workers against an S3 that delays
  every PUT 50ms, at `max_inflight` 2
- **THEN** every object lands and the backend's high-water mark of
  concurrent writes is at most 2; the gate's acquire removed, the
  high-water exceeds 2

#### Scenario: The wait is bounded
- **WHEN** every slot is held and a write waits longer than
  `inflight_wait`
- **THEN** the write answers `ErrBusy` within the wait and the backend
  receives nothing of it; the wait made unbounded, the write waits for
  the holder

#### Scenario: Reads never queue behind writers
- **WHEN** every slot is held and a `Get` and an `Exists` run
- **THEN** both answer within milliseconds, never having taken a slot;
  reads made to take slots, they wait

#### Scenario: A multipart upload counts by its parts
- **WHEN** one object above the multipart threshold uploads at
  `max_inflight` 2 against a backend that delays every part
- **THEN** never more than two of its part requests are in flight at
  once, its control requests (the create and the complete POSTs) take
  their slots in turn, and the object lands; the five-at-a-time
  uploader restored reds it with a busy object

#### Scenario: A negative limit fails at boot
- **WHEN** `TESTORAMA_STORAGE_MAX_INFLIGHT=-1` (or the TOML key) is set
- **THEN** startup fails naming the key and the env and stating that 0
  turns the bound off

#### Scenario: A busy cold root does not refuse uploads
- **WHEN** every write slot of the cold root is held and a batch is uploaded
- **THEN** the batch is admitted and lands in the hot root

### Requirement: Storage requests time out and retry with jitter

Every S3 request SHALL run on a per-attempt budget by op class: put 30
seconds plus 1 second per MiB of body, head 10 seconds, delete 10
seconds, post 30 seconds (the multipart's control requests), list 60
seconds, and get 30 seconds to its first byte (the
body stream keeps the caller's context as its only bound). The SDK's
standard retryer SHALL be configured, not left ambient: 4 attempts, a
full-jitter exponential backoff of 500ms doubling to an 8s cap (a
throttle-class answer starting at 1s), its token bucket kept. The
retried classes SHALL be 5xx answers, timeouts and connection errors,
and throttling answers (429, `SlowDown`, `RequestLimitExceeded`, the
SDK's throttle codes). NEVER retried: a cancelled or expired caller
context (the caller gets its own context error, never a busy or slow
verdict), a 4xx outside 408 and 429, and the gate's `ErrBusy`. The last
failure after the retries SHALL answer `storage.ErrSlow` wrapping its
cause, and `storage.Classify` SHALL name every storage error's class:
busy, timeout, throttled, server, client, not_found, canceled, other.

#### Scenario: Retries with jitter on a 503
- **WHEN** the backend answers 503 to the first two attempts of every
  PUT and 200 to the third
- **THEN** each object lands on its third attempt; the gap before the
  second attempt lies in (0, 500ms] and the gap before the third in
  (0, 1s], each spread over its range (at least a tenth of the samples
  under a quarter of the range and a tenth over three quarters); the
  attempts set to 2 reds it with no third attempt, the jitter removed
  reds the spread

#### Scenario: A throttling answer backs off from one second
- **WHEN** the first attempt answers 503 with the `SlowDown` code
- **THEN** the gap before the retry lies in (0, 1s]

#### Scenario: The budget ends a hung request
- **WHEN** the backend accepts a DELETE and never answers
- **THEN** the call answers `ErrSlow` of class timeout within four
  budgets plus the backoffs (about 40 seconds for a 10-second budget);
  the budget removed reds it

#### Scenario: A cancelled caller is never retried
- **WHEN** the caller's context is cancelled while a PUT is in flight
- **THEN** the call returns the caller's context error within
  milliseconds and the backend counted exactly one attempt for that
  key; the caller's cancellation kept off the attempt's context
  reds it: the call outlives the cancel and answers

#### Scenario: A large body gets its floor
- **WHEN** a 16 MiB object uploads as one PUT
- **THEN** its budget is 46 seconds (30 plus 16), and an 8 MiB part's
  is 38

### Requirement: Storage backpressure is measured and its p95 warned

The server SHALL expose, every series through the capped vectors (the
series cap and `testorama_metric_series_capped_total`): per interface
op `testorama_storage_op_duration_seconds{backend, op}`,
`testorama_storage_op_bytes_total{backend, op}` and
`testorama_storage_op_errors_total{backend, op, class}` (the op
vocabulary of `testorama_storage_ops_total` kept, `exists` being the
HEAD); per S3 wire request `testorama_storage_s3_requests_total{method,
outcome}`, `testorama_storage_s3_request_duration_seconds{method}`,
`testorama_storage_s3_retries_total{method}` and
`testorama_storage_s3_inflight{class}` (method one of put, head, get,
delete, post); and the refusals
`testorama_storage_backpressure_total{stage}`. The in-flight gauge SHALL
move on a reservation's take and release too, not only on a write's end
(an ingest-only process reads its reserved slots while the transaction
runs). No testrun id, key or filename SHALL be a label, and every series
SHALL carry exactly its declared labels. The server SHALL log ONE WARN per S3 method
per one-minute window when the p95 of that method's requests completed
in the window exceeds `[storage] slow_p95_ms`
(`TESTORAMA_STORAGE_SLOW_P95_MS`, default 1000; 0 = off) with at least
20 requests: `storage: s3 <method> p95 over threshold` with `backend`,
`op`, `p95Ms`, `thresholdMs`, `window`, `requests`, `testRun` (the run
with the most requests in the window, its id as every log line prints
it) and `runs`. The window SHALL be evaluated at its boundary on the
next request (no goroutine). A negative `slow_p95_ms` fails at boot.

#### Scenario: A slow method warns once per window
- **WHEN** `slow_p95_ms` is 200, every PUT takes 300ms, 25 puts land in
  one minute and the first PUT of the next minute arrives
- **THEN** exactly one WARN carries `op=put`, `p95Ms` at least 300,
  `thresholdMs` 200 and the testrun id (the closed minute's); more puts
  in the same minute add none; the next minute's 25 puts and the minute
  after's first PUT add a second; a minute with 19 adds none; the rate
  limit removed reds the first count, the stamp removed reds the
  testrun, the minimum removed reds the 19

#### Scenario: The wire counts the requests the backend saw
- **WHEN** a batch writes ten objects and three blobs through the S3
  backend
- **THEN** `s3_requests_total{method="put"}` reads 13 and `retries_total` 0
  (a HEAD before a Put is `fix-storage-trust-registered-blobs`'s P16,
  not this count); a retry added reds `retries_total`

#### Scenario: A refusal is counted by its stage
- **WHEN** a batch is refused at the admission and another fails at the
  gate mid-batch
- **THEN** `storage_backpressure_total{stage="admission"}` and
  `{stage="gate"}` each gained one

#### Scenario: The gauge follows the reservation
- **WHEN** an admission reserves k slots and a write runs under it
- **THEN** `s3_inflight{class="write"}` reads k from the take (before
  any wire request), stays k through the reservation's writes, and
  returns to the gate's count at the release; the take's report or the
  release's report removed reds it

#### Scenario: No label names a testrun, a key or a file
- **WHEN** the vectors of every series above are read
- **THEN** each carries exactly its declared labels; a testrun id, a key
  or a filename added as a label reds it by name

### Requirement: Result fixtures are stored by source uuid

`test_results` SHALL carry `source_uuid` (the result file's own `uuid`
field; empty for a file without one and for every non-Allure-2 format)
under a partial index on (testrun_id, source_uuid). The table
`result_containers` SHALL hold one row per landed container version per
child: the child uuid, the container's identity (wire uuid, else file
name), the registry file name and version, the `befores` and `afters`
entries as written (through the compressed-content codec), unique per
(testrun_id, filename, child_uuid), indexed by (testrun_id, child_uuid),
cascading with its testrun. An empty child string SHALL land no row; a
child named twice SHALL land one row. The result's `steps_json` SHALL stay
the result file's own bytes. No backfill of `source_uuid` SHALL run.

#### Scenario: The column and the table
- **WHEN** a result file carrying a uuid and a container naming it land
- **THEN** the result row carries the uuid, one result_containers row
  stands for the child, and the result's steps_json equals its file's
  steps

#### Scenario: Replacement and the run's purge
- **WHEN** a changed container replaces its rows, and when the testrun
  is purged
- **THEN** the identity's earlier rows are gone at the replacement, and
  every row of the run is gone at the purge

#### Scenario: An empty child pairs with nothing
- **WHEN** a container's children carry an empty string beside a real uuid,
  in a run holding a result without a uuid
- **THEN** the empty child lands no row, the uuid-less result gains no
  fixture, and the real child pairs

#### Scenario: No backfill
- **WHEN** the migration runs over rows ingested before it
- **THEN** their source_uuid stays empty and their stored containers
  pair with nothing

### Requirement: The access stamp
The server SHALL record the last access of a test run, of a blob and of a pack in one
column per table (testruns, blobs, raw_packs: `last_accessed_at`, unix seconds, 0 =
never read, which holds nothing, so a never-read object is deletable at its
TTL). The stamp SHALL be taken at the REQUEST HANDLERS, never inside the computed
path: the run-scoped reads stamp the run named in the path (the requirement "A run
read stamps the run", testruns capability); the byte planes that stream object bytes
stamp the object they serve beside the run — the blob row by org and hash for a
blob-keyed ref, the pack row by the ref's key for a packed member. A request that
answers from a server-side cache SHALL still stamp (the memoized report snapshot, the
ETag memo and a conditional request answered 304 all resolved the run); a miss or a
refusal resolves nothing and stamps nothing; one request stamps the run once. A
listing SHALL stamp nothing. INTERNAL READS SHALL NEVER STAMP: the sweep's probes,
the rebuild's reads, the jobs, the health checks, the export and import planes and
the computed path (the synthesis's reads of attachment bytes) are not accesses — the
stamping call sites are a closed list, and anything not in it never stamps. Stamps
SHALL be written without a write per read: an in-memory touched set records the
newest read per key (capped; an overflow drops the entry with the oldest recorded
read), a flush lands the set on a cadence (default 60 seconds) and at the server's
close, the flush SHALL merge without ever regressing a stamp, and a failed flush or
a crash SHALL lose at most one cadence of stamps — logged, retried at the next
cadence, acceptable against day-scale graces. The stamp SHALL be the contract the
cold tier reads: per object (blob, pack) and per run, second granularity, written by
the request handlers, flushed on the stated cadence, so the cold tier adds no
migration of it.

#### Scenario: No write per read, one flush per cadence
- **WHEN** N reads touch M distinct keys within one cadence and the flush fires
- **THEN** the read paths issue zero DB writes and one flush lands M merged updates
  (the newest read per key), counted as a pair: zero writes on the path, one batch
  at the cadence

#### Scenario: A cached answer and a 304 still stamp
- **WHEN** a run-scoped request is answered from the memoized snapshot or with a
  conditional 304
- **THEN** the run's stamp still lands (the request entered the server and resolved
  the run), while a miss or a refusal lands none

#### Scenario: A pack member's read stamps the pack
- **WHEN** a member is served on a byte plane
- **THEN** the pack's row carries the read's time after the flush, whatever member
  was read; the blob row stamps only on a blob-keyed serve

#### Scenario: A maintenance read never stamps
- **WHEN** the sweep's verify probes, the rebuild, the jobs or the health checks read
  a run's rows or bytes
- **THEN** no stamp lands — the closed list of stamping call sites is the serving
  handlers alone, or everything would stay warm for ever

#### Scenario: The flush never regresses a stamp
- **WHEN** a flush lands a read older than the column's value (a stale retry, a
  clock read twice)
- **THEN** the column keeps its newer value — the merge is a max, never a plain set

#### Scenario: The overflow drops the oldest
- **WHEN** more distinct keys are touched within one cadence than the cap admits
- **THEN** the entry with the oldest recorded read is dropped (its stamp reverts to
  its flushed value) and the set stays bounded

### Requirement: The cold storage root
The server SHALL accept an optional second storage root beside the hot one (the
capability config, "The cold storage settings"). Without it no object moves,
no storage request is added, and no query but one look for cold rows at boot and
one for the run's cold packs at a manual storage delete. Both roots use the same key grammar, the
same compression settings and the same credentials. A cold backend that cannot
write byte-exact and read by range SHALL turn the moves off with one warning;
the check reads the backend itself, not the layer around it.

The cold root SHALL carry a marker object, written before the first move. While
a row says cold and the marker is absent or the root is unset, the cold root is
UNAVAILABLE: nothing moves, nothing is flagged, its objects' reads answer a
storage error, and the server logs one error line at boot and at each sweep.
The server SHALL still start. Before a sweep moves anything or removes a
leftover copy it SHALL prove that the two roots are not one store under two names; if
they are, it does neither.

#### Scenario: An unmounted cold disk
- **WHEN** the cold root's directory is empty after a reboot while rows say cold
- **THEN** the server starts and logs the error, hot data and uploads work, cold
  reads answer an error, and no row is flagged or changed

#### Scenario: One store under two names
- **WHEN** the two URLs spell the same bucket and prefix through two endpoints
- **THEN** the sweep finds its probe object in the hot root, moves nothing, logs
  an error, and removes no copy as a leftover, also when nothing qualified to move

### Requirement: Unread objects move to the cold root
The gc job SHALL move a blob or a pack from the hot to the cold root when it is
held by a live reference, is not flagged missing, and was neither read, written
nor changed in place within `cold_after_days` (the requirement "The access
stamp" carries the read time; the object's own stamp decides, not its run's). A
pinned run's objects SHALL move like any other and are never deleted. A live
run's packs, space icons, standalone raw files, state snapshots and database
rows SHALL never move.

A move SHALL copy the stored bytes unchanged to the same key, read the cold copy
back and verify its hash, record the new place, and only then delete the hot
copy. A cold copy already standing at that key SHALL be read first: when it
verifies it SHALL be recorded as it stands and never written over; when it does
not, it is copied again; when it cannot be read, the object stays hot and the
pass goes on. The record SHALL take effect only if the object still meets the
condition; otherwise the copy this move wrote is deleted and the object stays
hot. An object absent from the
hot root SHALL be left to the object sweeps and no copy of it deleted. A copy SHALL be
deleted only while the other root's copy is known to stand, so that a stop at
any point loses no object and no reader misses one.

The pass SHALL run after the ladder purge and before the object sweeps, one
object at a time, least recently used first, for at most one hour per sweep. A
failure of the cold root SHALL end the pass's moves and not the sweep. The job
summary SHALL report the moved objects and bytes, what is still pending and the
errors; a dry run SHALL report the objects and bytes that would move and write
nothing to either root or to the ledger. A move's own reads SHALL NOT stamp.

#### Scenario: An unread object moves
- **WHEN** a live blob or a held pack was not read for longer than the age
- **THEN** the hot copy is gone, the cold copy verifies against its hash, and
  the row says cold

#### Scenario: A read object stays
- **WHEN** a blob, or any member of a pack, was read within the age
- **THEN** the object stays in the hot root

#### Scenario: A pinned run's objects move
- **WHEN** a pinned run's pack was not read for longer than the age
- **THEN** it moves to the cold root and is not deleted at any age

#### Scenario: The process dies in the middle of a move
- **WHEN** the sweep stops after the copy, after the record or after the delete
- **THEN** every read still serves the object and flags nothing, and later
  sweeps finish the move or remove the spare copy

#### Scenario: The cold copy is bad
- **WHEN** the copy read back from the cold root does not hash to the object
- **THEN** the cold copy is deleted, the hot copy and the row are unchanged, and
  the summary counts an error

#### Scenario: An object is read while it moves
- **WHEN** a read is recorded between the copy and the record
- **THEN** the object stays hot and the copy the move wrote is deleted

#### Scenario: A stopped move left a whole cold copy
- **WHEN** the next sweep moves an object whose cold copy verifies and whose hot
  copy has rotted since
- **THEN** the cold copy is not written over, the row says cold and the hot copy
  is gone

#### Scenario: The first night over a large store
- **WHEN** more objects qualify than an hour can move
- **THEN** the pass stops after the hour, the summary counts the rest as
  pending, the sweep's deletes still run, and the next sweep continues

### Requirement: The ledger records which root holds an object
The blob row and the pack row SHALL each record the object's place, `hot` or
`cold`, and the time it last changed. Every row before this change is hot. Every
reader SHALL open an object in the root its row names, through the one reading
seam, with no change to the readers' routes or answers: the report and its
synthesis, attachments, run artifacts, comment attachments, the file route and
the ingest's own read-backs. A read SHALL never move an object. Cold bytes count
toward quotas like hot ones.

#### Scenario: A report with cold attachments
- **WHEN** a reader opens an attachment whose object is cold
- **THEN** the same bytes and headers are served as from the hot root, and the
  object stays cold

### Requirement: The sweep covers both roots
With a cold root available the sweep SHALL also list the cold root's blobs, and
the cold pack prefix of each run that has a cold pack. This extends
"Mark-and-sweep GC" and "A batch pack is retained by its holds" to two roots;
their conditions for deleting do not read the place. An object due for
deletion SHALL be deleted in both roots before its row goes; a failed delete in
either root keeps the row for the next sweep. A copy in the root its row does
not name SHALL be deleted once it is older than the grace window and a probe
confirms the copy in the named root (a pack's, when its run has a cold pack or when the
pack is deleted). A row whose object stands only in the other
root SHALL be corrected to that root; with the cold root unset or unavailable, a
row that says cold becomes hot only when its object is in the hot root. A failed cold listing SHALL count one error
and leave every cold row and object alone. A run's hard delete and the manual
run-storage delete SHALL cover the run's prefix in both roots, and a run with a
cold pack SHALL NOT be hard-deleted while the cold root is unavailable; the manual
delete of such a run SHALL then answer an error and delete nothing.

#### Scenario: A cold object reaches its delete age
- **WHEN** a cold blob or pack meets the conditions for deletion
- **THEN** no copy remains in either root and its row is gone

#### Scenario: A leftover copy is removed safely
- **WHEN** a second copy of an object stands in the root its row does not name
- **THEN** the sweep deletes it past the grace window if the named copy is
  confirmed, and otherwise keeps it and corrects the row

#### Scenario: A database restored from before the moves
- **WHEN** a restored database says hot for objects that are in the cold root
- **THEN** reads serve them from the cold root, and the next sweep corrects the
  rows without flagging or deleting any of them

#### Scenario: The operator leaves the tier
- **WHEN** the cold objects were copied back to the hot root and the cold root
  was unset
- **THEN** reads serve them from the hot root and the next sweep turns their rows
  hot

#### Scenario: The cold listing fails
- **WHEN** the cold root does not answer the sweep's listing
- **THEN** the hot root is swept as usual, no cold row is flagged, changed or
  deleted, and the summary counts the error

### Requirement: The look for cold rows answers from the cold indexes
The look for any cold blob or pack row SHALL answer from the two partial
indexes on the cold rows, on SQLite and on Postgres, however often it has
run on one connection. On Postgres a bound place value does not meet this
in a generic plan, so the statement names the place as a constant.

#### Scenario: A repeated look on Postgres reads no hot row
- **WHEN** Postgres plans the look's statement generically
- **THEN** both arms scan the partial index on the cold rows

#### Scenario: One cold row in either table
- **WHEN** one blob row, or one pack row, says cold
- **THEN** the look answers yes, and with hot rows alone it answers no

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

### Requirement: A request the cold root cannot serve answers its own 503
The server's one error writer SHALL answer 503 `storage-cold-unavailable`, never
the opaque 500, on every route whose request ends in
`storage.ErrColdUnavailable`: an object the cold root would have to answer for
while that root is unset, has no marker, or refuses the request. A request that
its caller ended is not this condition. The message SHALL say that the cold
storage is not available right now and that the request was not served; the
guidance SHALL say to try again once it is back and whom to tell. The answer
SHALL carry no `Retry-After`, no correlation id and nothing of the cause: no
path, no bucket and none of the storage's own text. It SHALL NOT claim that the
file is safe, because an object that is in neither root gets the same answer
while the cold root is away.

The request SHALL flag nothing and change no row, and the object SHALL be served
again once the root is back. A cold root that is slow (`storage.ErrSlow` after
the retries) SHALL keep the answer of a slow storage, 503 `storage-slow` with
`Retry-After`. An object absent from both roots while the cold root's marker
stands is a miss as before, and an error of the hot root keeps its own answer.

The server SHALL log the condition at ERROR with its cause when a request meets
it, at most once a minute, beside the lines of the boot and of the sweep. A
request that its caller ended SHALL NOT be logged as this condition.

The manual delete of a run with a cold pack SHALL give the same answer while the
cold root is away, and the manual delete of any run SHALL give it when a
configured cold root refuses the look at the marker or the listing. It SHALL
then delete nothing.

#### Scenario: A cold file while the cold root is away
- **WHEN** an attachment or a file whose object is cold is read, as a blob or as
  a pack member, with the cold root unset, unmounted or refusing
- **THEN** the answer is 503 `storage-cold-unavailable` with `Cache-Control:
  no-store`, no `ETag` and no `Retry-After`, no row is flagged or changed, and
  the same bytes are served once the root is back; with the writer's case
  removed the cell reds on the 500, and with an unavailable root read as a miss
  it reds on the 404 and on the flag

#### Scenario: A slow cold bucket
- **WHEN** the cold root answers the slow verdict after its retries
- **THEN** the answer is 503 `storage-slow` with `Retry-After`; with the cold
  case asked before the storage's verdicts the cell reds

#### Scenario: Many reads during one outage
- **WHEN** three cold files are read within a minute while the cold root is away,
  and one more after that minute
- **THEN** the log holds one ERROR line for the first three and one for the last,
  each with the cause, and no answer holds that cause

#### Scenario: The manual delete during an outage
- **WHEN** the storage of a run with a cold pack is deleted by hand while the
  cold root is unset, unmounted or refusing, or that of any run while the cold
  root refuses its listing
- **THEN** the answer is 503 `storage-cold-unavailable` and no object leaves
  either root

### Requirement: A run file and a comment's file answer their read by cause
The read of a run file's stored bytes and of a comment's file SHALL answer by
the cause of its failure. An object the storage does not have, and a frame the
decoder rejects at the open, SHALL keep the route's own 404
(`run-artifact-unavailable`, `comment-attachment-unavailable`), byte-identical
to the standing one. An open of the object that fails because the request ended
SHALL write nothing and log nothing at WARN or ERROR. Every other failure SHALL
answer through the server's one error writer as a read: 503 `storage-cold-unavailable`
for a cold root that is away, 503 `storage-slow` with `Retry-After` for a slow
storage (never the 429 of a write), the opaque 500 for the rest. The API
reference SHALL name these answers on both routes.

#### Scenario: A run file while the cold root is away
- **WHEN** a run file or a comment's file whose object is cold is read with the
  cold root unset, unmounted or refusing
- **THEN** the answer is 503 `storage-cold-unavailable`, never the 404 that says
  the file was pruned, and nothing is flagged; with either route's fold restored
  the cell reds on the 404

#### Scenario: A run file from a slow storage
- **WHEN** the read of a run file or a comment's file ends in the storage's slow
  verdict
- **THEN** the answer is 503 `storage-slow` with `Retry-After`; with the run
  file's error answered by the ingest's own writer the cell reds on the 429

#### Scenario: A file that is gone keeps its 404
- **WHEN** the object is absent from the storage, or its frame is rejected at
  the open
- **THEN** each route answers its own 404, byte-identical to the standing one

#### Scenario: A run file's row in the app
- **WHEN** a run file's row on the report is answered 503
  `storage-cold-unavailable`
- **THEN** the row shows the server's message and offers Retry; under the 404 it
  shows the 404's words and offers none

