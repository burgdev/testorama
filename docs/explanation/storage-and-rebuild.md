# Storage and rebuild

Why Testorama's data plane is shaped the way it is: what gets written where,
why nothing is ever overwritten, and what that buys you when things go wrong.
This is the plain-language version of design spec 03; see also
[Self-host](../tutorials/self-host.md) for the on-disk view.

## The one-line invariant

> **Storage is the source of truth and it is immutable; the database is a
> rebuildable index.**

Every upload flows through the same two-step commit:

1. **Raw bytes land first, unchanged** — exactly what you sent, under
   `p/{project}/l/{test run}/raw/…`. No normalization, no rewriting, no
   deletion. This commit is append-only and happens before parsing matters.
2. **The DB indexes second, per batch** — parsed results, counters, case
   chains, batch receipts. If indexing fails (or a future transform rejects
   the batch), raw is already safe; the batch is retried as a unit.

The visible consequences you rely on:

- **Idempotent uploads.** The registry keys files by `(test run, filename)` and
  hashes content: identical re-uploads are no-ops, changed content becomes a
  new immutable version (`…-v2`), and the superseded version's index rows are
  replaced — counters can never double-count.
- **Quarantine instead of drops.** Unparsable files or uploads to a closed
  test run are parked under `quarantine/` with a receipt batch — a broken file
  never silently vanishes, and it never half-indexes either.
- **Nothing to reconcile.** The bytes you can download from `/files/{ref}`
  are the bytes that were uploaded, byte for byte.

## What lives in storage

```text
p/{project}/l/{testrunId}/raw/…        uploaded bytes, immutable (…-v2, -v3 …)
p/{project}/l/{testrunId}/quarantine/… rejected files, kept for retry
blobs/{sha256[:2]}/{sha256}           attachments, content-addressed (fs fanout;
                                       S3 stores the same logical key flat)
tmp/…                                 staging; atomic rename into place
```

Two deliberate choices deserve explanation:

**Attachments are content-addressed, not path-addressed.** A screenshot is
stored once per *content* (`blobs/<sha256>`, fanned out on disk as
`blobs/<sha256[:2]>/<sha256>` — 256 leaf directories so backups and rsync
never face a million-entry folder), no matter how many test runs
reference it — the same failure screenshot across a 50-shard matrix job costs
one blob. Deletion is correspondingly careful: a blob dies only when nothing
references it (today via the manual test run-storage delete, which never
removes blobs; reference-aware garbage collection lands with the
`add-storage-ops` change).

**Raw keeps everything, including context files.** `executor.json`,
`environment.properties`, even `categories.json` (which is not parsed yet)
are stored raw alongside results. The format grammar can change; the archive
you uploaded cannot — a future parser can always re-read what an old one
stored.

## The disk cap: fail loudly, not silently

A CI results box filling its disk is the classic quiet death (SQLite
corrupts, uploads 500 spuriously). Testorama watches the storage volume and
at `TESTORAMA_DISK_CAP` (default 90%):

- ingest pauses — every upload answers `507 disk-full` with guidance,
- the alarm state is visible in `GET /api/v1/health`
  (`disk.over: true`, `status: degraded`),
- an alarm event is recorded.

Recovery is manual and boring: free space (the per-test run storage delete is
the surgical tool — see
[Inspect uploads and health](../how-to/seed-and-inspect.md)), or raise the
cap. The point is that the failure mode is loud and early, before the
filesystem makes it weird.

## The rebuild promise

Because raw is immutable and complete, the DB is *derivable*: ids are
deterministic (test run ids hash from `(project, external_ref)`, case ids from
`(project, case key)`, result ids from `(test run, filename, occurrence)`), so
replaying raw through the pipeline lands on identical rows. That is the
design's insurance policy — a corrupt DB, a bad migration, or a normalizer
upgrade can be recovered from the storage volume alone.

What exists today versus what the promise still owes you:

| Piece | State |
| --- | --- |
| Immutable raw storage, per-test run layout | shipped |
| Deterministic ids (rebuild parity by construction) | shipped |
| Content-addressed attachment blobs | shipped |
| Disk-cap alarm + manual deletes | shipped |
| `testorama rebuild` command (walk raw, replay, report) | lands with the `add-storage-ops` change |
| Nightly state snapshots + restore | shipped — the debounced snapshot job writes `meta/{project}/state-v{n}.json`; [Back up and restore](../how-to/backup-restore.md) |
| Reference-aware GC and TTLs | shipped — the nightly `gc` job walks the retention ladder (`TESTORAMA_RETENTION_*`, [Configure the server](../how-to/configure-server.md#retention-and-maintenance-jobs)); `testorama admin job run gc --dry-run` previews it |

Until `rebuild` ships, treat your backups ([Self-host](../tutorials/self-host.md),
step 5) as the recovery path: DB + raw together is always sufficient.

One subtlety the rebuild model accepts by design: state that is *decided*
rather than *derived* (a test run you closed via API, mutes, triage) lives
only in the DB today. The snapshot mechanism exists precisely so a rebuild
can restore it — with a documented staleness window — once it lands.
