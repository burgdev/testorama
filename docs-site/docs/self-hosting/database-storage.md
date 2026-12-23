# Database and storage

Testorama keeps a ledger of every stored byte and splits data by
mutability: raw results and attachments live in storage; the database
is a rebuildable index. This page covers choosing backends, backups,
and steering retention. The reasoning behind the split:
[How it works](how-it-works.md).

## Databases: SQLite or Postgres

```console
$ TESTORAMA_DB='postgres://user:pass@db.local:5432/testorama?sslmode=require' \
    ./testorama serve
```

SQLite is the zero-ops default and takes a single serialized writer;
Postgres takes a test run-row lock per batch and serves teams with
concurrent CI. Migrations run on boot for both, or ahead of deploys:

```console
$ TESTORAMA_DB='postgres://…' ./testorama migrate
```

**Create the Postgres database with the `C` collation.** Testorama ids
(`run_…`, `res_…`) sort correctly byte-wise; a locale-aware collation
is slower and breaks that ordering. The server warns on every boot
when `lc_collate` is not `C`:

```console
$ psql -c "CREATE DATABASE testorama LC_COLLATE 'C' LC_CTYPE 'C' TEMPLATE template0" -d postgres
```

### Sizing: when to move to Postgres

SQLite is the small/medium default and stays comfortable into the
thousands of runs per day; the bar shape of **500+ runs/day at 50k
results per run** is a Postgres deployment. Measured on SQLite
at that shape (a load probe, 2026-11): every ingest batch
holds the single serialized writer for the whole transaction, so
concurrent CI uploads queue behind each other, and the database grows
~4.4 KB per stored result, roughly 100 GB/day at the bar. Chunked
uploads (the `testo` default, 2,000 files per batch) keep each
writer hold bounded (~9-12 s per 2,000-result chunk, ~30 min total
wall for a 50k-result run), but the queue, the WAL growth and the
disk rate are the SQLite class; Postgres takes row-level locks per
run and parallelizes the uploads. Keep SQLite for a single team's CI
with moderate run counts; plan the Postgres move when daily ingest
bytes or upload queuing, not page latency, become the
constraint.

## Storage: fs or S3

`fs://<dir>` (default) or `s3://bucket/prefix`, with
`?region=…&endpoint=…&pathstyle=1` for self-hosted S3-compatible
stores (MinIO, R2, B2). Credentials come from the standard
environment (`AWS_ACCESS_KEY_ID` + `AWS_SECRET_ACCESS_KEY`, optional
`AWS_SESSION_TOKEN`), the region from `?region=` or `AWS_REGION`.
With S3 there is no local volume, so the disk-cap alarm is off.

### What a testrun looks like in the store

Under `p/{project}/l/{testrun}/` a testrun keeps its uploaded bytes as
few objects as possible:

- `packs/{batch}.tpk` — **one pack per upload batch**: every file below
  the pack ceiling (`limits.pack_ceiling_kb`, default 64 KiB) is a member
  of it — result files, context files, parse failures, and the small
  attachments the batch references. A member is read back by one ranged
  request (`GET` with a `Range` header on S3, a read at an offset on
  fs); nothing is unpacked on disk. A run of 2,000 small results with
  400 small attachments lands one object per batch, not one per file:
  on an S3 store that charges per object (Garage on an HDD-backed NAS,
  MinIO) this is the difference between 53 writes and 2,404.
- `raw/{name}` — a file **at or above** the ceiling keeps its own
  object (a large screenshot, a video): the earlier layout, for the files
  it suits. The same for every file when the ceiling is `0`.
- `quarantine/` — written by builds before the packs; a parse failure
  is a pack member now (its event names the member's address). Nothing
  writes the prefix any more; a run's storage delete takes what is left.

Attachments at or above the ceiling live on the blob plane
(`{org}/blobs/{sha256}`, deduplicated per org); small attachments live
only in their batch's pack — one copy, addressed by the pack and the
content hash. The database indexes every member (pack, hash, offset,
length): it is rebuilt from the packs themselves, which carry each
member's name, version and hash, so storage stays the source of truth.

Set `limits.pack_ceiling_kb` to `0` to turn packing off (new batches
store every file as its own object again; earlier packs stay readable).
The ceiling is live: the manager's effective value reaches the ingest
without a restart.

## Back up

The safe backup of a running single-box install is stop, copy, start,
SQLite with WAL needs a quiet moment for a consistent file copy:

```console
$ docker stop testorama
$ docker run --rm -v testorama-data:/data -v "$PWD":/backup \
    alpine:3 tar czf /backup/testorama-data.tgz -C /data .
$ docker start testorama
```

A stop is clean and bounded — the HTTP listener shuts down first (10 s
at most), then the telemetry flush (2 s at most, when OpenTelemetry
is on), then the server's planes (the tus upload pool, the plugin host
and the analytics loop) close against the still-open database (15 s at
most, each bound logged when crossed), and only then the database
itself — so give `docker stop` the worst case (`-t 30` for the 27 s
it can take), not its 10 s default.

Restore is the mirror image: empty volume (chowned to 65532), untar
the archive into `/data`, start the container. Storage being the
source of truth, the archive plus the image is a full recovery.

### State snapshots (the human half)

Machine-derived data (cases, aggregates, history) rebuilds from raw
results, but human decisions (mutes, defect classifications, saved
filters, settings, link templates) live only in the database. The
`state-snapshot` job writes them to `meta/{project}/state-v{n}.json`
in the same blob store after mutations settle (30 s debounce); export
on demand:

```sh
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8080/api/v1/projects/myproj/snapshot?store=1"
```

Never snapshotted: API keys, users, sessions, the audit log, and
results tables. Keep a copy of the export outside the storage volume.

### Restore order

```text
1. fresh DB        → testorama migrate
2. re-ingest raw   → replay uploads, or reuse the surviving storage
3. import snapshot → POST /api/v1/projects/{p}/snapshot/import
4. reconcile       → testorama admin reconcile --repair
```

The import is idempotent (upserts by stable ids), so re-running it
after more re-ingested runs heals rows whose test cases did not exist
yet. Re-create by hand: API keys, users, and the config dir (a
deployment artifact, back it up with your normal file backup).

## Retention

The ladder purges old data outer layer first; aggregates (counters,
metric history, case aggregates) live forever. Days per tier via
`TESTORAMA_RETENTION_*` (`0` = keep forever); attachment pattern rules
and per-project overrides may only shorten a tier, never extend it.

| Layer | Default | Knob |
| --- | --- | --- |
| Large attachment blobs | 7 d | `…_ATTACHMENTS_LARGE_DAYS` |
| All attachment blobs | 30 d | `…_ATTACHMENTS_DAYS` |
| Raw of passed/skipped results | 14 d | `…_RAW_PASSED_DAYS` |
| Raw of failed/broken results | 180 d | `…_RAW_FAILED_DAYS` |
| Result rows | raw TTL + 30 d | `…_RESULT_GRACE_DAYS` |
| Testrun rows | 365 d | `…_TESTRUN_DAYS` |

- **Pin a run** to exempt it from the sweep and quota tiers:
  `POST /api/v1/projects/{p}/testruns/{id}/pin`. Pins protect against
  time, not against a human's delete; pinned bytes still count toward
  quota (both actions audited).
- **The sweep guards itself**: `testo admin job run gc --dry-run`
  previews it; the sweep never takes the 2 newest runs of the org, and
  a pass projected to delete more than half the org's runs refuses
  with a `confirm_token` you pass back via `--confirm` to execute.
- **A flagged attachment shows the placeholder**: uploads trust the
  blobs ledger to skip known content (no presence probe and no re-write
  for a hash that already landed) and presence is verified lazily
  instead — on read, and once a day by the sweep. When a read finds an
  attachment's object gone or its bytes wrong, or the sweep finds a
  registered blob missing from storage, the ledger row is **flagged
  missing**: the report shows the attachment's placeholder and the
  server logs one WARN line (`blobstore: blob flagged missing`, or
  `gc: registered blob missing from storage`). Nothing is fabricated or
  restored — the blob store holds the only copy. The flag clears when
  the same content lands again through any upload (the write happens
  once more; a resuming uploader re-sends a flagged attachment by
  itself) or when a sweep finds the object back (a restored bucket).
  A database restored against an emptied or partial store is flagged
  blob by blob, by the first read or the next sweep — not at boot.
- **A pack is kept by what names it**: a pack's bytes leave when the
  last row naming one of its members is gone (its files' registry rows
  purged by the raw ladder, its attachments tombstoned by the
  attachments ladder) and the sweep's grace window has passed — never
  per file, because a pack is immutable. A packed attachment whose
  tombstone has passed is shown as the placeholder from then on: its
  bytes cannot be reclaimed alone, so they leave with the pack. A read
  that finds a pack gone, truncated or failing verification flags the
  PACK (`gc: pack flagged missing`, `blobstore: pack flagged missing`);
  the report then shows the placeholder for the attachments it holds
  until the sweep finds the object back or the same content lands again
  through any upload (the landing repoints the live references to the
  new copy).

## Watch usage

The web UI's **Storage** view (also `:storage` in the TUI) renders the
admin usage API (`GET /api/v1/admin/usage`, scope org or project):
quota state, the effective retention ladder, and a daily trend. Two
label rules: per-project blob bytes are not additive (content-addressed
and deduplicated; the org total is the union of distinct hashes), and
per-project DB bytes are estimates.

### Freshness: the usage rollup and the as-of stamp

Every figure on the view comes from the **usage rollup**, the
per-project, per-day snapshot series the scheduled jobs maintain:
never from aggregating the blob ledger live (a live aggregate floors
around a second per project at ref-heavy shapes; the rollup read is
milliseconds at any shape). The rollup is rewritten by the hourly
quota and analytics-rollup jobs, so the view's **as of** stamp is at
most about an hour old on a normally scheduled instance.

The stamp is the contract: `as of 14:02` means every number on the
page is the world as of 14:02; uploads landing since then appear on
the next hourly pass, not by re-costing the ledger on every open. When
you need the just-now numbers, use **Refresh**: `POST
/api/v1/admin/usage/refresh` recomputes the rollup from the live
ledger on demand (the same grant as the read, `usage:read`; audited)
and answers the same envelope with the advanced stamp. On a fresh
install with no rollup yet, the view answers live once and the stamp
reads **live figures** until the first scheduled pass writes the
snapshot.
