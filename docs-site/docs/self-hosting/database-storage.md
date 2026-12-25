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

A run's storage delete keeps a pack that a live attachment or
run-artifact row still names a member of, and the response's
`retained` count tells how many packs were kept.

Set `limits.pack_ceiling_kb` to `0` to turn packing off (new batches
store every file as its own object again; earlier packs stay readable).
The ceiling is live: the manager's effective value reaches the ingest
without a restart.

### Slow storage

A slow or saturated object store used to fail batches: the S3 request
had no timeout of its own, the upload ran on the request's context, and
the CLI's 60 s timeout cancelled a PUT mid-flight into a `500`. The
server bounds and waits instead:

- **The write bound.** At most `[storage] max_inflight` storage writes
  (`TESTORAMA_STORAGE_MAX_INFLIGHT`, default `8`, `0` = no bound) are in
  flight per server, counted at the wire: every `PUT`, `POST` and
  `DELETE`, a multipart upload's parts included. A write that finds no
  slot waits `[storage] inflight_wait`
  (`TESTORAMA_STORAGE_INFLIGHT_WAIT`, default `2s`, minimum `100ms`) and
  is then refused without being sent. Reads (`GET`, `HEAD`) never take a
  slot: a burst of report refreshes cannot make an upload wait.
- **Timeouts and retries.** Every request runs on a per-attempt budget
  (a put 30 s plus 1 s per MiB of body, `HEAD` and `DELETE` 10 s, a
  listing 60 s) and the SDK's retryer is configured: four attempts with
  a jittered backoff (0.5 s doubling; a throttling answer starts at 1 s).
  A storage that stays slow answers `ErrSlow`; a cancelled caller is
  never retried and never sees a verdict.
- **The 429.** An upload batch reserves its write slots BEFORE its
  transaction opens (the writer is never parked on a slot). A gate that
  cannot spare them refuses the batch at the door: `429 storage-slow`
  with a `Retry-After` header, nothing written, the re-send safe (ingest
  is idempotent). A batch under the gate reserves `min(5, max_inflight)` write slots,
  so with the default `8` one batch is admitted at a time and a second
  uploader's batch waits and is refused with a `429` the client honours;
  raise `max_inflight` for a store that can take more. A refusal
  mid-batch carries the same code and a
  message saying whether the results were indexed. Slowness is never a
  `500`.
- **An accepted batch outlives its request.** Once a batch's body is
  read, its ingest runs detached from the request under
  `[ingest] batch_timeout` (`TESTORAMA_INGEST_BATCH_TIMEOUT`, default
  `10m`, minimum `1s`, validated under the heartbeat timeout): the CLI's
  own timeout cancels nothing it accepted, and the re-send converges
  (every file answers `noop`). A server shutdown gives the batch ten
  seconds to finish; one still running then is cancelled, a client still
  connected is answered `503 shutting-down` with `Retry-After` — a Warn
  line, never an internal error — and the re-send converges the same way.

The series to watch (all behind the series cap):
`testorama_storage_s3_requests_total{method, outcome}` (a rising
`outcome="busy"` means the bound is too tight for the load),
`testorama_storage_s3_request_duration_seconds{method}`,
`testorama_storage_backpressure_total{stage}` (the refusals by stage)
and `testorama_ingest_batch_objects_written{outcome="rolled_back"}` (the
churn a slow storage causes). When an S3 method's p95 over one minute
exceeds `[storage] slow_p95_ms` the server logs one WARN line per method
per window (`storage: s3 put p95 over threshold`). See
[Monitoring](monitoring.md#alerts-worth-having).

## Back up

The safe backup of a running single-box install is stop, copy, start,
SQLite with WAL needs a quiet moment for a consistent file copy:

```console
$ docker stop -t 60 testorama
$ docker run --rm -v testorama-data:/data -v "$PWD":/backup \
    alpine:3 tar czf /backup/testorama-data.tgz -C /data .
$ docker start testorama
```

A stop is clean and bounded — the HTTP listener shuts down first (10 s
at most), then the telemetry flush (2 s at most, when OpenTelemetry
is on), then the server: the batches it accepted get a grace of 10 s to
finish, and its planes (the tus upload pool, the accepted batches still
running, the plugin host and the analytics loop) close against the
still-open database, then the last read times are written to it (37 s at
most with the grace, each bound logged when crossed), and only then the
database itself — so give `docker stop` the worst case (`-t 60` for the
49 s it can take), not its 10 s default. A
supervisor that kills sooner cuts a batch in flight off as a crash would:
nothing of it is indexed, and the re-send converges.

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
| Access grace (a hold, not a tier) | 14 d (`0` = off) | `…_ACCESS_GRACE_DAYS` |

The **access grace** holds every tier: a layer is deleted only when
its age is past the tier's TTL *and* the run's effective last access
(the newest read of the run itself, its blobs or its packs — every
report view, artifact download and attachment read counts) is older
than the grace, so recently read data survives its TTL; `0` restores
the age-only ladder. Do not front the server with a shared cache or
CDN that strips `private` or holds a data file longer than the access
grace — such a cache would serve readers without the requests entering
the server, and the stamps would go cold while the data stays hot to
its readers.

- **Pin a run** to exempt it from the sweep and quota tiers: through
  the API at `POST /api/v1/projects/{p}/testruns/{id}/pin`, from the
  CLI with `testorama test runs pin <run>` (`unpin` restores the
  ladder), or by opening the run's report and picking **Keep forever**
  in the ⋮ menu. Pins protect against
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
