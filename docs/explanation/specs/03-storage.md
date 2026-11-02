# Spec 03 — Storage

Status: draft v1 · Depends on: 01, 02 · Feeds: 06 (reports), 09 (ops/rebuild)

## Scope

Object storage layout, content addressing, the storage abstraction, GC/retention, rebuild
semantics, state snapshots. The DB is *not* this spec's concern except where invariants couple
them (GC, rebuild).

## Invariant (the whole spec in one line)

**Storage is the source of truth and is immutable; the DB is a rebuildable index; nothing
non-derivable is stored only in the DB (it goes to nightly state snapshots).**

## Layout

```text
p/{project}/l/{testrunId}/raw/…        uploaded bytes, unchanged (result jsons, zips, executor.json, env props…)
p/{project}/l/{testrunId}/derived/…    post-transform normalized views (versioned by chain hash)
p/{project}/l/{testrunId}/report/…     rendered report artifacts (derived cache, NOT source of truth)
blobs/{sha256}/…                      content-addressed attachments (cross-test run dedup)
state/{yyyy-mm-dd}/…                  nightly snapshots of non-derivable DB state (05/09)
tmp/…                                 staging; atomic rename into final paths
```

Paths are opaque to clients; **this spec owns the file-serving contract**: `GET /files/{ref}`
(read-scoped) and pre-signed variants for S3 — specs 04/06 reference refs only.

## Abstraction

`Storage` interface: `Put(stream, len) (hash, ref)`, `Get(ref)`, `List(prefix)`, `Delete(ref)`,
`Exists`. Two backends, same interface:

* **fs** (default): data dir, atomic writes (tmp+rename), fsync on close; works on a volume.
* **s3**: any S3-compatible (AWS, R2, MinIO, B2…); multipart above 8 MB; ETag ≠ hash → we
  compute sha256 client-side; List used only by rebuild/GC scans.

Chosen by `TESTORAMA_STORAGE=fs://data | s3://…`. No mixed mode in v1 (one backend per install).

## Attachments & dedup

Attachment uploaded → hash computed → `blobs/{sha256}` written if absent; test run keeps a ref
row. Identical traces across matrix shards cost one blob. Refs feed a **blob ledger**
(`blobs` table: hash, size, refcount = live refs, maintained transactionally at put/tombstone
and drift-reconciled by the quota job) — the accounting truth for usage and quotas; the GC
sweep still marks its own reference set from the ref rows, never from the refcount.

## GC & retention

* **Mark-and-sweep with grace period** — never a mutable refcount column as truth:
  1. Mark: derive the referenced-hash set from the DB index (one scan).
  2. Sweep (**under the maintenance lock**): list `blobs/`, **re-check the reference set
     immediately before each delete**, delete unreferenced **and older than grace** (default
     7 d). Ingest's dedup path uses **put-if-absent** (never skip-on-exists), so a concurrent
     ingest referencing an old blob re-writes it rather than trusting presence — the sweep race
     is closed by construction; grace covers the residue.
  3. Per-blob delete time = **max retention over all referrers** (a blob referenced by a
     30-day test run and a keep-forever test run is kept forever).
* **Retention is a layered ladder** (per project; config validated monotonic — each layer
  expires no earlier than the layer above it):

  | Layer (purge what/when) | Default | Notes |
  |---|---|---|
  | `attachments.large` — blobs over `max_size` | 7 d | videos/traces; tombstone keeps metadata |
  | `attachments` — all blobs | 30 d | floor: blob dies with its last referrer (max over referrers) |
  | `raw.passed` — raw of passed/skipped results | 14 d | failures matter longer than successes |
  | `raw.failed` — raw of failed/broken/unknown results | 180 d | debugging window |
  | `result_rows` — result rows | with their raw + 30 d grace | test run keeps counters/verdict/properties + "raw pruned" tombstones |
  | `testrun_rows` — test run metadata rows | 365 d | counters already live in aggregates |
  | aggregates / case stats | **forever** | tiny; power trends, flaky, history synthesis |
  | metrics — scalar rows + per-run summaries | **forever** | case_aggregates sibling (reduce at ingest); dense point rows (wide-CSV columns, JSON `points[]`, long-CSV rows carrying a `t` value) prune with their result/blob — the summaries keep the trend |

  Rendered reports (artifact mode) are **self-contained** — they stay fully usable until their
  own `reports` TTL (30 d) even after the raw beneath them is purged.

* **Attachment pattern rules (per project, first-match-wins)**: beyond size/TTL layers,
  `attachments.rules` matches on attachment name (glob) or declared type (`type:video/*`):
  `keep` — exempt from all attachment-layer pruning, lives as long as its result row does
  (e.g. `*.log`, `trace-*`); `purge_after: <dur>` — pruned earlier than the ladder default
  (e.g. `type:video/*` after 1 d). Unmatched attachments follow the ladder below. Rules live
  in `projects/*.yaml` (spec 09); invalid patterns rejected at config load.
* **Transparent compression, ON by default (storage layer)**: compressible blobs are
  zstd-compressed at Put time (`storage.compression: on|off`, `compression_level` default 3 —
  zstd decompression speed is level-independent, so reads stay cheap at any level).
  `content-encoding: zstd` + uncompressed-size in object metadata; GET decompresses
  transparently (report viewing included). **Hashing/dedup is over uncompressed bytes** —
  refs and rebuild stay stable regardless of encoding. A **type-aware skip-list** avoids
  wasting CPU on already-compressed media (jpeg/png/gif/webp/avif, mp4/webm, zip, pdf, woff2;
  config-extensible): JSON, traces, logs, XML, HTML/JS compress 5–15x. S3 offers NO
  transparent compression (verified 2026-10) — enable Intelligent-Tiering on the raw prefix
  instead (not Glacier: rebuild reads must stay cheap). A cold max-level re-squeeze pass
  (~20–30% extra on aged data) is a possible future knob, deliberately NOT in v1 — one
  write-time code path, no rewrite machinery.
* Crude **disk cap** + manual delete land before full GC in M0 (a pilot box must not fill silently).
* GC runs in maintenance windows (config), rate-limited deletes, dry-run mode.

## Byte quotas

Retention bounds by age; quotas bound by **bytes** (the disk/S3 bill). One blob ledger, one
deletion policy — two triggers.

* **Accounting is dedup-aware and ledger-only** (zero storage-backend calls): global usage =
  `SUM(blobs.size)` over hashes with live refs — a blob referenced by five test runs costs
  once; per-project usage = the same sum over the distinct hashes the project's live refs
  point at (a blob shared with another project counts fully for both projects — dedup only
  collapses the *global* bill and the disk).
* **Knobs** (quotas are OFF by default — `0`):

  | Where | Key | Meaning |
  |---|---|---|
  | config dir `storage.yaml` | `quota.global_bytes` | fleet-wide ceiling |
  | config dir `projects/<id>.yaml` | `storage.quota_bytes` | explicit per-project ceiling — the project key is **exact** (the file name), no glob/pattern matching like attachment rules |
  | env | `TESTORAMA_QUOTA_GLOBAL_BYTES` | global ceiling; wins over `storage.yaml`; `0` = off |
  | env | `TESTORAMA_QUOTA_INTERVAL` | quota job cadence (default 1 h); `0` disables the in-process schedule — `testorama job run quota [--dry-run]` stays first-class |

  The global ceiling is a **fleet total**, not a per-project default: a project without its
  own ceiling is bounded only by the global quota. Usage is reported even with quotas off
  (`testorama_storage_usage_bytes{scope,project}` gauges + `/api/v1/status`).
* **Soft limit at 80%**: at usage ≥ 80% of a scope's quota the job flags pressure
  (`soft_over` in the job summary, run state and `/api/v1/status`) before the hard ceiling
  hits.
* **Hard enforcement walks the retention ladder verbatim, oldest-first, age-blind** — the
  same tiers in the same order, swapping the age cutoff for oldest-first-within-tier:
  `attachments.large` → `attachments` → `raw.passed` → `raw.failed` → result rows, stopping
  the moment the scope is within its limit. Live test runs are never touched (same guard as
  the GC purge); aggregates live forever. Attachment refs tombstone (bytes leave the disk at
  the next GC sweep); raw is marked pruned; result rows hard-delete with their children —
  the last resort after everything above them was sacrificed.
* **Keep rules are never violated — any tier.** A `keep` rule protects an attachment through
  the whole walk (a result carrying one is never hard-deleted). If the limit still cannot be
  met, the scope is reported **quota-unreachable** (`testorama_quota_unreachable{scope,project}`
  gauge + `unreachable` in the run state and status) instead of deleting protected data —
  the operator raises the quota or relaxes the rule.


## Rebuild

`testorama rebuild --storage s3://bucket [--project p] [--from 2026-01-01]`:

1. Fresh DB (or per-project namespace), migrations applied.
2. Walk `raw/` in **timestamp order — the timestamp comes from inside the raw bytes**
   (result `start`/`stop`, executor.json build timestamps), never from listing order.
3. Replay ingest pipeline per batch: parse (record `normalizer@version`) → **deterministic-first
   transform replay**: if a `derived/` record exists whose recorded chain hash matches, consume
   the stored derived view; only if missing, re-call transforms (wasm/js by content hash —
   guaranteed replayable; sidecar best-effort, flagged in `rebuild.report` when plugin
   version/config changed) → upsert. (The 07 async-worker path writes the chain record
   **before DB commit**, same as the inline path — replay determinism holds either way.)
4. Import newest state snapshot for non-derivable state; replay the event log? — **no**: state
   snapshots + raw re-derivation are the two sources; snapshots are authoritative for
   non-derivables (mutes, triage, links, test run `lifecycle`/finish set by API action).
5. Emit `rebuild.report`: rows in/out, chain-replay mismatches, aggregates drift delta.

Golden test in CI: `rebuild(everything) == steady-state incremental` (Opus risk #3 guard).

## State snapshots

Nightly (config): `defects.json`, `defect_links.json`, `defect_scopes.json`, `mutes.json`,
`triage.json`, `testrun_lifecycle.json`, `saved_filters.json`, `settings_runtime.json`,
`api_keys.meta.json` (never secrets — keys are hashed in DB, rotation policy in 08/09).
Snapshots are JSON, gzipped, immutable per date, pruned to N (default 30). **Audit history is
not snapshotted** (operational state, own retention — 08/09); **secrets are never
snapshotted** (re-provisioned post-restore — 09 secrets lifecycle).

**Rebuild exclusion list (authoritative — referenced by 08/09; what a rebuild does NOT
restore):** (1) **secrets** — re-provisioned post-restore (09); (2) **audit history** —
DB-only, 180 d retention (08); (3) **non-derivable state newer than the last snapshot** —
≤ 24 h window by default, tightenable via `snapshot_interval` (09); (4) **metric history
beyond attachment retention** — `metric_rows` scalars, `metric_run_summaries` and
`metric_chart_prefs` become non-derivable once their attachment blob prunes (the dense
points that could re-derive them are gone); a rebuild replays raw but MUST NOT wipe
these tables (they are excluded from rebuild deletes; snapshot export/import coverage
tracks with add-state-snapshots). Everything else re-derives from raw + newest snapshot.

## Failure modes

| Failure | Behavior |
|---|---|
| S3 flake mid-Put | Retries; partial object never visible (tmp+rename / multipart abort) |
| Blob deleted while still referenced | Prevented by lock + pre-delete re-check + put-if-absent dedup; if ever detected (missing blob on read) → tombstone + alarm, never a 500 loop |
| Rebuild after last nightly snapshot | Non-derivable actions newer than the snapshot are lost (≤24 h window) — **documented accepted risk** (09 runbook); paranoid installs: `snapshot_interval: 1h` or snapshot-on-significant-action |
| Rebuild across a normalizer upgrade | Case keys may shift — expected, reported in `rebuild.report`; pinning `normalizer@version` per record documents what changed |
| Two maintenance jobs racing GC | Single-instance lock (SQLite table / PG advisory lock) |
| Snapshot write fails | Alarm; last-good retained; rebuild uses previous snapshot (bounded staleness) |

## Security notes

Storage bucket is private; access only through the app (or pre-signed URLs with expiry for
direct attachment download at scale). No executable content is ever interpreted from storage.

## Open questions

1. Cold tiering (glacier-class for raw > 1 y)? Config knob, deferred.
2. Per-project storage backend (mixed fs+S3)? Deferred — one backend per install.
3. Client-side encryption for attachments? Deferred; server-side (S3 SSE) supported day one.
