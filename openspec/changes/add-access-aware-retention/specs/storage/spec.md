# storage Specification (delta)

## MODIFIED Requirements

### Requirement: Layered retention ladder
Retention SHALL be configurable as a monotonic ladder (large attachments, attachments,
passed raw, failed raw, result rows, test run rows; aggregates forever); purged layers leave
tombstones so test run views and rendered reports stay coherent. Every TTL tier SHALL
ALSO demand the access grace: a layer is deleted only when BOTH hold — its age is past
the tier's TTL AND its effective last access is older than the grace, a ladder rung
(`access_grace_days`, default 14, 0 = off and the ladder is age-only as before this
change). A never-read object's effective access is its own write (its stamp reads 0 and
the sweep reads 0 as the row's creation, so a never-read object is deletable at its TTL
exactly as before this change); a test run's effective access is the newest of its own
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
  the effective access is its creation, which is past the grace), and the guard's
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
  its day number ("14d access grace"; 0 renders as the off value), never an
  empty-number rung

## ADDED Requirements

### Requirement: The access stamp
The server SHALL record the last access of a test run, of a blob and of a pack in one
column per table (testruns, blobs, raw_packs: `last_accessed_at`, unix seconds, 0 =
never read, read as the row's own write so a never-read object is deletable at its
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
  its flushed value or its write) and the set stays bounded
