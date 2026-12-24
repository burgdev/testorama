# Proposal: add-access-aware-retention

<change type="add" scope="internal/ops (retention.go: the ladder's access rung; gc.go, gc_packs.go, jobs.go: the grace's conditions, the held-back report and its job.finished payload; a new access recorder beside them: the touched set, the cadence flush, the close flush), internal/server (the run-scoped read handlers and the byte planes stamp; the recorder wired at boot, flushed at close), internal/config (retention.yaml's key, the projects override, the env knob), internal/db (00069_access_stamps.sql, the migration cells), api/openapi-v1.json (the ladder's new rung), web/src/api/usage.ts and web/src/views/StorageView.vue (one line in the retention band), the TUI's usage struct, docs-site/docs/self-hosting/database-storage.md (the cache sentence)">THE OWNER's rulings of Dec 24: the owner: "Only not accesed data should move to cold. E.g. blob not accessed for 2 weeks .." and the owner: "the access metrics should also be used for the dekete retention, dont delete if recently accessed .." The retention ladder today is AGE-ONLY: a layer dies when its age passes its TTL, whatever a reader did an hour before. The tree tracks NO access time (no such column on testruns, blobs or packs). This change adds THE ACCESS STAMP (the last read of a testrun, a blob and a pack: taken at the request handlers, never inside the computed path; an in-memory touched set flushed on a cadence and at close; never a write per read) and THE DELETE GRACE (a ladder rung, access_grace_days, default 14, 0 = off: a layer is deleted only when its age is past its TTL AND its effective last access is older than the grace). The cold tier is the NEXT change (add-cold-storage-tier): it reads the same stamp ("not accessed for N days", per object and per run) and adds no migration of it; this change states that contract. No second storage here: the grace is valuable alone.</change>

## Why

THE OWNER's words (Dec 24, verbatim; the record
`_work/briefs/ruling-1224-speed-and-pr-flow.md`):

The owner: "Only not accesed data should move to cold. E.g. blob not accessed for 2 weeks .."

The owner: "Sounds good, the access metrics should also be used for the dekete retention, dont delete if recently accessed .."

THE OWNER's question of 13:00, answered by this change's design (§2, the
cache rules) — the owner: "How does acces work with cache? Is this sn issue?" — the
stamp is taken at the request handlers, so a server-side cache hit and a
304 still count; the client-side caches hold at most five minutes or
revalidate every time, invisible against a grace of days; internal reads
never stamp.

WHAT THE CODE SAYS TODAY (read by this lane; every claim by symbol):

- THE LADDER IS AGE-ONLY: `purgeAttachments`, `purgeRaw`, `purgeResultRows`
  and `purgeTestRunRows` (internal/ops/gc.go) gate every tier on the row's
  age against the ladder's TTLs (`Ladder`, internal/ops/retention.go:
  large attachments 7 d, attachments 30 d, passed raw 14 d, failed raw
  180 d, result rows raw + 30 d, testrun 365 d). Nothing in any WHERE
  reads an access time; the columns do not exist.
- THE EXEMPTIONS THAT STAND: the pin (`pinnedRunGuard`), the org
  keep-floor of the newest two non-live runs (`ttlRunWhere`), the
  mass-deletion guard above 50 % with its confirm token (`guardSweep`,
  `sweepConfirmToken`), the live-run guard, the keep rules.
- THE OBJECT SWEEPS: `sweepBlobs` deletes unreferenced blobs past the
  sweep's own grace window (`GCOptions.GraceDays`, default 7); `sweepPacks`
  (internal/ops/gc_packs.go) deletes an unheld pack past that same
  window, the pack retained by its holds (`loadRunHolds`).
- THE READ PATHS THAT WOULD STAMP: the run-scoped GET family
  (`handleTestRunDetail`, `handleTestRunResults`, `handleResultsTree`,
  `handleTestRunFailureGroups`, `handleReportStatus`,
  `handleTestRunCompare`, the report viewer family under
  `handleReportViewer` and `handleResultViewer`, the attachment entries
  `serveAttachment`, the run-artifact list and body
  `handleRunArtifactList` and `handleRunArtifactBody`) and the byte
  planes that stream object bytes (`serveAttachmentRow`,
  `handleRunArtifactBody`). The reader (`internal/blobstore`) verifies
  and flags but records no access; the writer's law
  (add-storage-backpressure) forbids a write per read on the hot path.
- THE CACHES IN FRONT OF THE READS: the API plane answers no-store by
  default (`internal/server/middleware_headers.go`); the byte planes
  answer `private, no-cache` (`handleRunArtifactBody`); a finished run's
  data answers `private, max-age=300` (five minutes); the report snapshot
  is memoized (`SnapshotFor`, internal/reports) and conditional requests
  answer 304 off the ETag.

## What Changes

- **THE ACCESS STAMP** (design §2): one column per table
  (`last_accessed_at` on testruns, blobs, raw_packs), unix seconds, 0 =
  never read (read as the row's own write, so a never-read object is
  deletable at its TTL exactly as today). The stamp is taken at the
  REQUEST HANDLERS: the run-scoped reads stamp the run; the byte planes
  stamp the blob or the pack they serve. An in-memory touched set (the
  newest read per key, capped, the oldest dropped on overflow) is
  flushed on a cadence (60 s) and at the server's close; the flush
  merges and never regresses a stamp; a failed flush or a crash loses
  at most one cadence — acceptable against day-scale graces. NEVER a
  write per read: the read paths issue zero DB writes.
- **THE CACHE RULES** (design §2, the owner's 13:00 question): a request
  that enters the server counts, whatever cache answers it (the
  memoized snapshot, the ETag 304); the client-side caches hold minutes
  against a grace of days; internal reads never stamp (the sweep's
  probes, the rebuild, the jobs, the health checks: a closed list of
  stamping call sites, pinned by a mutant).
- **THE DELETE GRACE** (design §3): `access_grace_days`, a ladder rung
  (default 14 — the owner's "2 weeks", the passed-raw rung's number; 0 =
  off, the ladder age-only as today). Every TTL tier deletes only when
  BOTH hold: age past the tier's TTL AND the effective last access
  older than the grace. A run's effective access is the newest of its
  own reads and its objects' reads (its blob rows and pack rows its
  live refs name). The object sweeps gain the object's own condition
  (a recently read unreferenced blob or unheld pack stands one grace).
  The pin, the keep-floor, the mass-deletion guard (its projection
  mirrors the access predicate) unchanged; the quota tiers and the
  delete-intent lane stay access-blind (design §3's rulings with the
  why).
- **THE DRY RUN AND THE SUMMARY** (design §4): per-tier held-back counts
  and bytes (new summary keys named there), the effective grace
  reported, the same keys riding the job.finished event.
- **THE USAGE VIEW** (design §4): the retention band gains one line (the
  access grace rung, snake_case on the wire as the ladder's other rungs).
- **THE MIGRATION** (design §5): one NEW portable file (00069): three
  columns, default 0, no data rewritten; the Postgres and SQLite cells.

## The next change's contract (stated, not built)

`add-cold-storage-tier` reads the same stamp — per object (blob, pack),
per run — at second granularity, written by the request handlers and
flushed on the stated cadence, and adds no migration of it (design §6).

## Impact

- **specs**: storage (the ladder, the object sweeps, the stamp, the
  usage view's rung list), testruns (the run-read stamp), server-ops
  (the recorder's close), config (the key's resolution).
- **API**: the usage envelope's ladder gains `access_grace_days` (the
  Ladder wire contract, snake_case); no new routes; no route changes
  shape.
- **web**: one line in the storage page's retention band (the ladderKeys
  list); the UsageRetention type gains the field.
- **ops**: a new background plane (the recorder's cadence loop) closed
  with the server; the GC summary and the dry-run report gain keys.
- **migrations**: 00069 (three columns; both engines; no rewrite).
- **docs**: the storage self-hosting page gains the grace and the
  one-sentence cache warning (an operator must not front the server
  with a shared cache or CDN that strips `private` or holds a data file
  longer than the access grace).
- **risks**: the guard projection and the purge must stay mirrors (the
  confirm token binds the access-aware set); the stamp's flush must
  never regress; the grace must not reach the quota tiers or the
  delete-intent lane.
