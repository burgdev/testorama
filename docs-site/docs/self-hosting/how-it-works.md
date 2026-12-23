# How it works

The architecture in operator terms: what runs where, what gets written
when, and why the failures you can have are the failures you chose.

## One binary, many entrypoints

The same static, CGO-free Go binary is the server, the CLI, and the
job runner, cross-compiled, no runtime, distroless image, &lt;50 MB RAM
idle. The web UI and the Allure-style report viewer are embedded in
it; the serverless flavor (`testorama-srv`) drops the UI, SQLite, and
the client surface to boot fast on scale-to-zero platforms.

```text
              CI job / dev machine
  ┌───────────────────────────────────────────────┐
  │ tests + any allure adapter → allure-results/  │
  │   batch publish at end (default, zero-install)│
  │   shared volume watch (live, single-node CI)  │
  │   testo run wrapper (live + exit code)        │
  └───────────────┬───────────────────────────────┘
                  ▼ results
┌──────────── testorama (one binary) ─────────────────┐
│ ingest: format registry → normalizer → case resolve │
│ query: RSQL → portable SQL (SQLite | Postgres)      │
│ live: SSE stream, heartbeats, finish detection      │
│ jobs: gc, retention ladder, snapshots, quota        │
└───────┬──────────────────────────┬──────────────────┘
        ▼ storage (fs | S3)        ▼ database
        raw + blobs = truth        index, rebuildable
```

Deployment tiers are the same binary with env switches:

| Tier | Setup |
| --- | --- |
| Single box | one binary/container, SQLite, `data/` volume |
| Team | compose: server + Postgres + single sign-on (see [Install](install.md)) |
| Fleet | serverless or replicated API, managed Postgres, S3, scheduled jobs |

## Storage is the truth; the database is an index

> Every upload flows through the same two-step commit: raw bytes land
> first, unchanged; the database indexes second, per batch.

1. **Raw bytes land first**: exactly what you sent — below the pack
   ceiling as members of the batch's ONE pack object
   (`p/{project}/l/{testrunId}/packs/{batch}.tpk`), at or above it as
   their own object under `p/{project}/l/{testrunId}/raw/…`. No
   normalization, no rewriting, no deletion. This commit is append-only
   and happens before parsing matters.
2. **The DB indexes second**: parsed results, counters, case chains,
   batch receipts, and the pack's index — one row per pack, one per
   member (its hash, offset and length in the object). If indexing
   fails or a transform rejects the batch, raw is already safe; the
   batch is retried as a unit.

```text
p/{project}/l/{testrunId}/packs/{batch}.tpk   one pack per upload batch:
                                              every file below the ceiling,
                                              read back by one ranged request
p/{project}/l/{testrunId}/raw/…        files at or above the ceiling, immutable
p/{project}/l/{testrunId}/quarantine/… earlier builds' rejected files
blobs/{sha256[:2]}/{sha256}            attachments at or above the ceiling,
                                       content-addressed
meta/{project}/state-v{n}.json         human-state snapshots
tmp/…                                  staging; atomic rename into place
```

**The batch pack.** A pack is a self-describing, versioned object: a
magic naming the format, then one frame per member carrying the file's
name, version, size and content hash, then the bytes (a zstd frame of
its own, or raw for already-compressed media). Each frame is addressed
by its offset, so reading one attachment costs one ranged request and a
whole pack can be walked without the database — the rebuild promise
holds for packed runs as it does for raw ones. A pack is never
compacted: a purged file's member simply stops being named, and the
pack's bytes leave when nothing names any of its members. Small
attachments (below the ceiling) live only in packs — one copy per
landing batch, never a second one on the blob plane.

The visible consequences you rely on:

- **Idempotent uploads.** Files are keyed by (testrun, filename) and
  content-hashed: identical re-uploads are no-ops, changed content
  becomes a new immutable version (`…-v2`), and counters can never
  double-count.
- **Quarantine instead of drops.** Unparsable files or batches for a
  closed test run are parked with a receipt; nothing silently
  vanishes, and nothing half-indexes either.
- **Attachments are content-addressed.** A screenshot is stored once
  per content (`blobs/<sha256>`), no matter how many runs reference
  it; the same failure screenshot across a 50-shard matrix costs one
  blob. Deletion happens only when nothing references it.
- **Raw keeps everything, including context files.**
  `executor.json`, `environment.properties`. The format grammar can
  change; the archive you uploaded cannot. A future parser can always
  re-read what an old one stored.

## The rebuild promise

Because raw is immutable and complete, the database is *derivable*:
ids are deterministic (testrun ids hash from `(project,
external_ref)`, case ids from `(project, case key)`, result ids from
`(testrun, filename, occurrence)`), so replaying raw through the
pipeline lands on identical rows. A corrupt database, a bad
migration, or a normalizer upgrade can be recovered from the storage
volume alone.

What is *decided* rather than *derived* (mutes, defect
classifications, saved filters, settings) lives only in the DB; the
[state snapshot](database-storage.md#state-snapshots-the-human-half)
job exists precisely so a rebuild can restore it. Until the dedicated
rebuild command ships, treat your backups as the recovery path:
storage + image (or dump) + snapshots together are always sufficient.

## The disk cap: fail loudly

A results box quietly filling its disk is the classic silent death
(SQLite corrupts, uploads 500 spuriously). Testorama watches the
storage volume; at `TESTORAMA_DISK_CAP` (default 90 %) ingest pauses
with `507 disk-full`, health turns `degraded`, and an alarm event is
recorded. Recovery is manual and boring: free space (the per-testrun
storage delete is the surgical tool) or raise the cap. The point is
loud and early, before the filesystem makes it weird.

## Live runs and finish detection

Live updates ride one multiplexed SSE stream per session
(`GET /api/v1/events`, `Last-Event-ID` resume): counters, results,
and lifecycle events stream as they are ingested. A test run is
`live` while its transport keeps heartbeating, `finished` when the
run ends, explicit `POST …/finish` (what `testo run` sends with the
suite's exit code) or a heartbeat timeout. `executor.json` arrival is
deliberately *not* a finish signal: some executors write it at start.

### The upload lease (uploader handshake)

A long batched upload is silent between batches by design, and that
silence used to read as "probably finished". Uploaders that speak the
handshake (`testo upload` does, on every path) open an **upload
lease** on the run: the run is positively *uploading* while the lease
is warm: the UI's pulsing dot says `uploading`, the implicit batch
finish never fires, and the timeout finisher holds off, no matter how
long the pauses between batches run. The lease refreshes on every
batch (`X-Testrun-Lease: 1`), on tus activity, on heartbeats, and on
its own `POST …/testruns/{id}/upload-lease` call (begin and refresh
are one idempotent endpoint; the response carries the grace window).

The warmth window is the heartbeat timeout
(`TESTORAMA_HEARTBEAT_TIMEOUT`, default 15m), one inactivity window.
When an uploader dies, its lease goes cold after exactly that window
and the existing timeout takes over: the run finishes
with `finish_reason: timeout`, never a forever-live zombie.
Clients that never speak the handshake keep today's behavior
unchanged. (`TESTORAMA_UPLOAD_LEASE=0` opts `testo upload` out.)

In serverless or replicated setups, live-run state is database state
(any instance can finish, heartbeat, or read any run) and SSE fan-out
bridges through Postgres notifications, see
[Serverless](serverless.md).

### Chunked uploads (bounded batches, resumable)

One batch is one write transaction, so `testo upload` never sends an
unbounded one. A large results directory uploads as **chunks** against
the same testrun: `--chunk-files` (default 2,000 files) and
`--chunk-bytes` (default 20&nbsp;MB of uncompressed file bytes),
whichever trips first; `--chunk-files 0` restores the classic
single-batch upload. Each chunk is its own batch and its own commit
(intermediate chunks post with `?live=1`; only the final chunk can
finish the run), a result file always travels in the same chunk as the
attachments it references, and a set that fits one chunk posts exactly
as before.

The server caps the other side: `limits.max_batch_files`
(`TESTORAMA_MAX_BATCH_FILES`, default 20,000) refuses an over-cap
batch with a 400 that names the cap; the CLI re-chunks under it
automatically and retries.

**Re-running resumes.** A killed or failed upload is not lost work:
the re-run first asks the server which content hashes already landed
in the run (`POST …/testruns/{id}/uploads/landed`) and skips those
files; already-committed chunks are never re-sent (no duplicate
batches, no shadow rows), only the remaining chunks upload, and the
run finishes when the last one lands. A run where everything already
landed finishes immediately with a full no-op.

## The job registry

The background work (GC and the retention ladder, quota checks,
audit pruning, usage snapshots, the state-snapshot writer,
notification digests) runs in-process behind per-job database leases,
so multiple worker processes never double-run a job. Central
schedulers can trigger the same code paths one-shot:
`testo admin job run gc --dry-run`. The serverless flavor runs them
as the scheduled `jobs` pass instead.

## Where to go next

- Operate the data side: [Database and storage](database-storage.md)
- The request path and auth: [Authentication](auth.md)
- Extending the server: [Write a plugin](../developers/write-a-plugin.md)
