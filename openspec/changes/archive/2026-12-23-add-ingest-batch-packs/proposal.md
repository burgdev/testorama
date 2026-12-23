# Proposal: add-ingest-batch-packs

<change type="add" scope="internal/storage (storage.go, s3.go, fs.go, zstd.go, a new pack.go), internal/obs/store_meter.go, internal/blobledger (Ref keeps its signature; a sibling statement carries stored_as), internal/blobstore (after fix-storage-trust-registered-blobs lands), internal/ingest (service.go, globals.go, helpers.go), internal/commands/full/serve.go, cmd/testorama-srv/serve.go (the ingest.Options plumbing), internal/ops/gc.go, internal/reports (synthesize.go, store.go), internal/server (handlers.go, usercontent.go), internal/offline/export.go, internal/config (the limits block, its schema and docs), schemas/config.v1.json and schemas/config.latest.json (the golden schema artifacts), internal/db (00067_ingest_batch_packs.sql, the migration tests), sqlc.yaml, api/openapi-v1.json, docs-site/docs/self-hosting/{database-storage,how-it-works,configuration,monitoring}.md, web/tests/journey/awesome-trace-opener.e2e.ts (the landing read's fix round: the missed fixture above the ceiling, the packed tombstone cell)">THE CLIENT's P0 of Dec 22 (alpha.5 on Garage over an HDD-backed NAS): every uploaded file becomes its own S3 object, "the cost is per object, not per byte", and a run of thousands of 1–10 KB files saturates the NAS. The code agrees: `rawKey` and `stageRawFiles` put each staged file under `p/{project}/l/{run}/raw/{name}`, one PUT each; each same-batch-referenced attachment is a blob object. This change stores the bytes a batch stages as ONE pack object per batch: every file below a pack ceiling (default 64 KiB) is a framed member, indexed in the DB by pack, hash, offset and length and read by one ranged read; a file at or above the ceiling keeps its own object; small attachments become members instead of blob objects, and the blobs ledger records where a hash's bytes live. Existing runs stay readable without moving a byte. A 2,000-result run with 400 small and 4 large attachments drops from one object per file (2,404) to 53 objects and 53 writes.</change>

## Why

THE CLIENT's words (Dec 22, forwarded by the owner; verbatim, the parts
this change takes; the whole record, the owner's forwarding included, is
`~/.tmp-ci/packs-logs/user-report-1222-ingest-s3-churn.md`):

> **Cause in the code** (alpha.5):
> 1. Every uploaded file becomes its own object: `p/{project}/l/{run}/raw/{name}` (`internal/ingest/helpers.go`, `stageRawFiles`), plus every attachment and large blob under `blobs/{hash}`. An Allure run is thousands of 1–10 KB files. On Garage (and most S3s) each object costs a block file plus several metadata table writes (object, version, block_ref, counters), so the cost is per object, not per byte.

> - **P0: fewer objects per run.**
>   - Store the raw files of an ingest batch as **one object**: a zstd tar or a pack with an index in the DB, read by offset/range.
>   - Or keep raw only for files the parser could not handle; the parsed results are in the DB anyway.
>   - Target: objects per run ≈ number of batches + number of attachments over a size threshold, not the number of files.
>   - Small attachments (< 64 KB?) go into the pack or the DB too.

> **Test.** An e2e test against Garage (`s3_garage_test.go` exists) that ingests an Allure run of ~2,000 small results. It asserts the number of S3 objects and requests (e.g. ≤ batches × 2 + attachments) and that no HEAD+PUT happens for content already registered.

The measurement the words explain (Garage's Prometheus metrics, node-exporter
on the NAS, before and during two runs of about five minutes): `S3 PutObject
0.02/s → 15–19/s`; `NAS RAID busy 3 % → 96 %, disk writes 6/s → 360–430/s,
iowait 0.02 → 1.5 cores`; `Testorama sends only 0.1–0.3 MB/s`. The client
reports what the target hardware is: "A typical on-prem setup: lots of
space, few IOPS." Bytes are cheap there; objects are not.

WHAT THE CODE SAYS TODAY (read by the spec lane; every claim by symbol):

- THE WRITER: `ingest.Service.commitBatch` decides staging in its registry
  loop (`rawKey` per version, `blobKey` for the same-batch-referenced
  attachment-class files), then `stageRawFiles` PUTs each decided file
  inside the write transaction on the prepare pool; `quarantineStore` PUTs a
  second copy of each parse failure under the quarantine prefix; the
  post-commit pass `storeAttachments` PUTs one blob per distinct attachment
  hash through `PutIfAbsent` (a HEAD and a PUT today); `insertRunArtifactsTx`
  and `fillRunArtifactBlob` do the same for run-artifact attachment entries;
  `quarantineAll` plus `recordQuarantineBatch` do it per file for a batch a
  closed run rejects.
- THE READERS of raw bytes after the parse, all of them:
  `ingest.Service.attachmentFromRegistry` (called by `storeAttachments` pass 1
  and by `resolveRunArtifacts`): a result that declares an attachment whose
  file landed raw in an EARLIER batch (an orphan at the time), read back by
  `upload_files.storage_key` to link it and to sniff its mime; nothing else.
  No re-parse or rebuild command reads the raw plane (`List` is the GC's and
  the manual delete's); `importfmt` reads results directories, not storage;
  the repair lanes (`RepairUploadDuplicates`, the fingerprint recompute, the
  reconcile) read the DB. Attachments are served by
  `reports.Synthesizer.AttachmentLive` (the row's `ref`), the server's
  `handleFiles` and `serveFileBytes` (`/files/{ref}`), `ingest.RunArtifactBody`
  and the offline export, each by a ref that is a storage key.
- THE LAW: `storage`'s package comment makes storage the source of truth and
  the DB a rebuildable index with the layout `p/{project}/l/{run}/raw/…`,
  `…/quarantine/…` and `{org}/blobs/{sha256}`; the standing letters say
  "stored unchanged under … raw/…" (`storage`, "Raw bytes persisted") and
  "stored exactly once, content-addressed on the blob plane" for a
  same-batch-referenced attachment (`ingest`, "Raw storage").
- THE WRAPPER: `storage.Compressed` frames a WHOLE object as `TZST1` plus one
  zstd stream, hashing the uncompressed bytes; a zstd stream is not seekable,
  so an object written through it cannot be read by member range.
- THE RETENTION: `ops.purgeRaw` deletes per FILE: a file's objects go when
  every result in it is raw-pruned (no-result files at the run's raw.failed
  age; blob-keyed rows spare their objects); `sweepBlobs` lists
  `{org}/blobs/` per org and deletes unmarked objects past the grace window
  (seven days) under the maintenance lock; `handleStorageDelete` lists a run's
  prefix and deletes everything under it, blobs excepted.
- THE INDEX: `upload_files` (batch, filename, version, hash, size,
  `storage_key`, status) is the staged file's record; `attachments.ref` and
  `run_artifacts.ref` are storage keys; the `blobs` ledger (`blobledger`) is
  keyed `(org_id, hash)` and is refilled by `Reconcile` for a live hash that
  has no row.
- THE BOUNDARY: `fix-storage-trust-registered-blobs` (its spec is written,
  in parallel) makes the ledger decide a blob write: a registered hash lands
  no request; its migration is `00066`; its door is `internal/blobstore`.

## What Changes

- **THE SHAPE** (design §2): one pack object per ingest batch under
  `p/{project}/l/{test run}/packs/{batch id}.tpk`. Every file below the pack
  ceiling is a member; a file at or above it keeps its own object; a batch
  with nothing to store writes no pack. The client's alternative ("raw only
  for files the parser could not handle") is ruled out: storage stays the
  source of truth, and the pack reaches the target without repealing that law.
- **THE FORMAT AND THE INDEX** (design §3): a self-describing, versioned pack
  of per-member frames (name, version, sizes, encoding, the sha256 of the
  original bytes, then a zstd frame of its own or raw bytes), stored
  byte-exact past the compression wrapper; a new migration (`00067`) with one
  row per pack and one per member; a ref grammar naming a member by its pack's
  key and its hash.
- **THE WRITE PATH** (design §4): `commitBatch` builds the pack from the
  staged members and PUTs it where the raw puts land today (inside the batch
  transaction, before the rows); the pack's rows commit with the batch's or
  not at all; parse failures are the raw member (no quarantine object); a
  closed run's rejected batch is one pack too.
- **THE READ PATH** (design §5): a ranged read (the S3 `Range` header, a read
  at an offset on fs) through a new optional storage capability that the
  wrappers forward; the frame is verified before a byte is served; every
  reader of a DB-sourced ref dispatches on the row's shape; existing runs
  read as before.
- **THE FAILURE PATH** (design §6): a missing pack, a range beyond the
  object, or a frame that fails verification answers not-found and flags the
  PACK; the report, the resume seam and the repair treat a flagged pack as
  the first change treats a flagged ledger row; the hand-off is stated.
- **ATTACHMENTS AND THE LEDGER** (design §7): a small attachment is a member,
  never a blob object; the ledger row says where a hash's bytes live
  (`stored_as`); the first change's trust rule is true of a `blob` row only.
- **RETENTION AND DELETION** (design §8): a pack is retained by its holds
  (registry rows, live attachment and run-artifact rows); every purge keeps
  its letter at the row level and releases only its own rows; the sweep
  deletes an unheld pack past the grace window, lists each run's pack prefix
  once to sweep orphans and flag or clear, and sweeps a dying run's prefix;
  the manual run-storage delete keeps packs that hold attachment bytes and
  reports them.
- **THE MEASURE** (design §9): the counting-store pin (2,404 files in 49
  batches: 53 objects, 53 writes) and the Garage leg.

## The client's asks: the answers

| The client's words | The answer |
|---|---|
| "Store the raw files of an ingest batch as one object: a zstd tar or a pack with an index in the DB, read by offset/range." | the pack with the index: a framed member per file, the index in a new migration, one ranged read per member (design §3, §5) |
| "Or keep raw only for files the parser could not handle" | not taken: storage stays the source of truth; the pack reaches the target without repealing that law, and only two readers ever need raw bytes after the parse (design §2) |
| "objects per run ≈ number of batches + number of attachments over a size threshold" | exactly that: 49 batches + 4 large attachments = 53 objects for the pin's run (design §9) |
| "Small attachments (< 64 KB?) go into the pack or the DB too" | the pack, at a 64 KiB default ceiling, one knob (`limits.pack_ceiling_kb`); why not the DB, and why 64, in design §7 and ruling 4 |
| "asserts the number of S3 objects and requests (e.g. ≤ batches × 2 + attachments)" | the pin asserts 53 objects and 53 writes (the client's bound allows 102); the HEAD half of the sentence is `fix-storage-trust-registered-blobs`'s |

## Decisions the brief was silent on (recorded for the review; design §10)

1. One ceiling for raw files and attachments alike, 64 KiB, 0 turns packing
   off.
2. One pack per batch (raw members and attachment members together), not
   two.
3. The pack key under `packs/`, never under `raw/`; a ref names a member by
   pack and hash, never by offset.
4. Per-member zstd frames and a byte-exact pack object past the wrapper.
5. The PUT stays inside the batch transaction, bytes before rows, a
   compensation delete after a failure for good.
6. Parse failures and a closed run's rejection are pack members: no object
   under the quarantine prefix from this build on.
7. One dispatch seam for every reader of a DB-sourced ref.
8. A packed read flags the PACK, never a ledger row; a tombstoned packed
   attachment is missed from its tombstone.
9. No reference crosses a run's packs: a small attachment's bytes are written again
   per landing batch.
10. `stored_as` on the ledger row says where a hash's canonical copy lives;
    the event's dedup flag is the ledger's verdict for a packed member too.
11. A pack is retained by its holds, never compacted in this change (returned
    by name); a purged file's member row dies with its registry rows.
12. The sweep lists once per run that holds packs, with one confirming probe
    per flagged pack; a dying run's prefix is swept once.
13. The server packs; the client's protocol is untouched.
14. The memo's stamp carries the run's tombstones (the landing read's fix
    round): ruling 8's "missed from its tombstone" held at a build and not
    past a cached one — the API's listing reads the memoized snapshot, and
    its stamp moved on no tombstone; the journey cell that reads the
    listing before the door found it (design §6).
15. The journey's door to a tombstone is the quota job under a one-byte
    per-project ceiling in the journey config dir: the ladder's own
    statement and hand-back, the one public door a fresh fixture can reach
    (the TTL branch needs a day, the delete-intent branch the seven-day
    grace; no attachment delete route exists) (tasks 12.2).

## Not this change (the master's grouping, A16)

- **The hot path's requests**: the ledger decides a blob write, no HEAD and no
  PUT for registered content, lazy verification, the report's per-attachment
  probes off the synthesis path: `fix-storage-trust-registered-blobs` (its
  spec is written; this change is sequenced after its landing and names its
  boundary in design §7).
- **The slow storage's behaviour end to end**: the write limit, the timeouts
  and retries, 429 with `Retry-After`, the storage metrics (count, bytes,
  latency, errors per op; objects per batch), the p95 WARN, the client's
  batches and docs, and the Garage e2e's request budget and latency behaviour:
  `add-storage-backpressure` (this change's Garage leg asserts the object count
  alone, P14). One interplay is named for it
  in design §11: the pack PUT runs inside the batch transaction, so a write
  limit must never park the writer on a storage slot.

## Returned to the queue (A16; design §12)

- **Pack compaction** (`add-pack-compaction`): rewriting a pack without
  members whose bytes a delete-intent purge or the manual run-storage delete
  wants gone while other members stay. Until it lands, a purged member is
  unreachable (nothing names it) and its bytes leave with the pack.
- **Cross-batch member dedup within a run** (`add-pack-member-dedup`): a small
  attachment landing in several batches of one run as one member of the
  first, the later batches referencing it. Saves bytes, not objects.
- **A whole-pack read budget for the rebuild**: the standing rebuild
  requirement has no command in the tree; the pack is walkable without the
  DB (design §3) so the requirement stays reachable.
- **The offline and repair lanes packing** (`add-pack-offline-lanes`): the
  offline export (`internal/offline/export.go`) and the repair lane
  (`internal/commands/full/upload_duplicates.go`) build `ingest.Options{}`
  with no ceiling and keep one object per file in this change (the master's
  ruling on round 1's Q5: ruling 13's "the server packs" is the online
  ingest); both sites join a later change with a non-zero default inside
  `Options`.

## The zone (the implementation's files)

`internal/storage/{storage,s3,fs,zstd}.go` and a new `pack.go`, their tests
and `s3_garage_test.go`; `internal/obs/store_meter.go`; `internal/db/
migrations/00067_ingest_batch_packs.sql`, `sqlc.yaml`, the `dev sqlc`
regeneration and `internal/db`'s migration tests;
`internal/blobledger/blobledger.go` (`Ref` keeps its signature; a sibling
statement carries `stored_as`, so no other caller moves); `internal/blobstore`
(the `stored_as` clause of its trust rule and the repoint of task 6.2, after
that change lands); `internal/ingest/{service,globals,helpers}.go` and their
tests; `internal/commands/full/serve.go`, `cmd/testorama-srv/serve.go` (the
`ingest.Options` plumbing); `internal/ops/gc.go` and its tests;
`internal/reports/{synthesize,store}.go` and their tests;
`internal/server/{handlers,usercontent}.go` and their tests;
`internal/offline/export.go`; `internal/config` (the limits block, the file
schema, the manager) and `schemas/config.v1.json` and `schemas/config.latest.json`
(the golden artifacts `just config-schema` regenerates when the limits block
moves: task 3.1's "the schema's generated reference");
`api/openapi-v1.json` (the manual delete's `retained`);
`docs-site/docs/self-hosting/{database-storage,how-it-works,configuration,
monitoring}.md`; this change's own directory. `web/tests/journey/
awesome-trace-opener.e2e.ts` joins the zone at the landing read's fix round
(the journey battery's pins of the packed world: the missed fixture above
the ceiling, the packed tombstone cell; a test, never a screen). No `web/src`
file: the empty diff there is the proof (design §13). The two lanes of Q5 (`internal/offline`,
`RepairUploadDuplicates`: the record's question whether they pack) join the
zone if they pack.

## Impact

- Spec deltas: `storage` ("Raw bytes persisted", "Layered retention ladder"
  and "Run-artifact storage" MODIFIED; "Raw files of a batch form one pack",
  "A packed member is read by range and a failed read flags the pack", "A
  batch pack is retained by its holds" and "Small attachments are pack
  members and the ledger says where a hash's bytes live" ADDED); `ingest`
  ("Raw storage" MODIFIED; "Landed-hash probe (the resume seam)" MODIFIED on
  the predecessor's letter); `web-ui-reports` ("Missing attachments follow the
  registry" MODIFIED on the predecessor's letter; at the landing read's fix
  round its stamp gains the run's tombstones and the scenario "The memo
  follows the tombstone"); `testruns` ("Purge rides the retention ladder"
  MODIFIED: a packed file's rows at the pass, its bytes with the pack);
  `journey-battery` ("A stale journey is brought to the product's truth"
  MODIFIED, on the letter the fix `fix-trace-missed-journey-under-trust`
  landed: the missed fixture's size law, and the scenario "A packed attachment
  is missed from its tombstone through the ladder's own door"). The
  three letters the predecessor writes (`storage`'s "Raw bytes persisted",
  `ingest`'s "Landed-hash probe", `web-ui-reports`' "Missing attachments
  follow the registry") are carried whole from its delta at the landed rev and
  re-derived at the rebase onto its landed letter (the tasks' preamble).
- One migration (`00067`: two tables, three indexes, one column; portable).
- The layout gains a prefix (`…/packs/`) and stops writing another
  (`…/quarantine/`); the layout comment in `internal/storage/storage.go`
  says so.
- One config limit (`limits.pack_ceiling_kb`, env
  `TESTORAMA_PACK_CEILING_KB`, default 64, 0 off).
- `testorama_storage_ops_total` gains the op `get_range`; a pack write counts
  as one `put`.
- The manual run-storage delete's response gains `retained` beside
  `deleted`; no screen renders that response.
- The report's `Missing` gains two inputs for packed attachments (a flagged
  pack; a tombstone); the data files change only where a packed attachment is
  missed, and the memo's stamp gains the run's tombstones so that answer is
  read past a cached build too.
- Pixels: none; the code review alone is owed (A18; design §13).
