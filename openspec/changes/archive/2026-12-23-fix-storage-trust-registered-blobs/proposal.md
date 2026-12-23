# Proposal: fix-storage-trust-registered-blobs

<change type="fix" scope="internal/storage, internal/blobstore (new), internal/blobledger, internal/ingest (service.go, globals.go), internal/reports (synthesize.go, store.go, artifact.go), internal/ops (gc.go, defaults.go), internal/obs/store_meter.go, internal/server (server.go, tus.go, routes_comments.go, routes_remoteimport.go, spaceicon.go, routes_reports.go), internal/query (tree_cache_quota_test.go, one comment of collab.go), internal/db/migrations/00066_blobs_missing_at.sql, sqlc.yaml, docs-site/docs/self-hosting/database-storage.md">THE CLIENT's P0 of Dec 22 (alpha.5 on Garage over an HDD-backed NAS): every blob costs a HEAD and a PUT, a dedup hit still writes the whole object, and the report's synthesis probes every attachment on every build. The code agrees: `S3.PutIfAbsent` is `Exists` (a `HeadObject`) and then an unconditional `Put`; `Compressed.PutIfAbsent` is the same one layer up; `Synthesizer.Build` calls `s.blobs.Exists` once per distinct attachment ref, on every synthesis; `ReportArtifact` probes once per report-page load of a snapshot-linked run. The storage package's founding law, "presence is never trusted to skip the write", buys the repair of an object that is corrupt, or lost in a window of milliseconds, at the price of two requests per blob on every upload. This change reverses the law: the blobs ledger decides a blob write (a registered hash lands no request at all; a new one lands one write and no probe), the `Storage` interface loses `PutIfAbsent`, presence is verified lazily (on a read: a not-found or a hash mismatch; once a day by the GC sweep, from the listing it already makes), and the report marks a missing attachment from the ledger. The bytes that move, the screens a reader settles on and the data files at rest do not change; the requests do.</change>

## Why

THE CLIENT's words (Dec 22, forwarded by the owner; verbatim, the parts
this change takes; the whole record is
`~/.tmp-ci/trust-blobs-logs/user-report-1222-ingest-s3-churn.md`):

> **P0: no write for known content.** Trust the DB's blob registry (hash already landed) and skip HEAD and PUT. Only verify lazily, e.g. a repair sweep or on read failure, instead of "presence is never trusted" on the hot path.

> 2. `S3.PutIfAbsent` (`internal/storage/s3.go`) always does HEAD **and** an unconditional PUT. So a dedup hit still writes the whole object, and every blob costs two requests. `Compressed.PutIfAbsent` does the same through the wrapper.

> 3. HEAD runs at up to 20× the PUT rate, also in minutes with almost no PUT. Something else polls object existence per file or per hash; please find out what and stop it.

The measurement the words explain (Garage's own metrics, before the
runs and during them): `S3 PutObject 0.02/s → 15–19/s; HeadObject 0.3/s
→ 120–300/s. Testorama sends only 0.1–0.3 MB/s.` And the acceptance the
client named, of which this change takes the last clause (the object
count and the request budget of a whole run are
`add-storage-backpressure`'s):

> **Test.** An e2e test against Garage (`s3_garage_test.go` exists) that ingests an Allure run of ~2,000 small results. It asserts the number of S3 objects and requests (e.g. ≤ batches × 2 + attachments) and that no HEAD+PUT happens for content already registered.

THE MASTER's verification (Dec 22, 17:00 CET; read-only on `main`
`89e45fd4`; the same record): cause 2 HOLDS (`S3.PutIfAbsent` calls
`Exists` and then `Put` unconditionally; `Compressed.PutIfAbsent` calls
`inner.Exists` and then its own `Put`); cause 3 FOUND (besides the HEAD
before every PUT, `internal/reports/synthesize.go` probes EVERY DISTINCT
ATTACHMENT REF with `s.blobs.Exists` on each synthesis, and
`internal/reports/artifact.go` probes the report snapshot's blob per
download: a live run's report page, refreshed while the run uploads,
costs one HEAD per attachment per refresh).

WHAT THE CODE SAYS TODAY (read by the spec lane; every claim by symbol):

- THE LAW AND ITS ORIGIN: `storage.Storage.PutIfAbsent`'s contract reads
  "Presence is never trusted to skip the write: a corrupt or truncated
  object under a content-addressed key is repaired by construction (spec
  03 dedup semantics — the sweep race is closed by construction)"; the
  same sentence stands on `S3.PutIfAbsent`, `FS.PutIfAbsent` and
  `Compressed.PutIfAbsent`. It was born with the first storage change
  (`add-core-data-plane`: "Storage interface per spec 03; local fs
  first, S3 via aws-sdk-go-v2; put-if-absent dedup") and the first GC
  change (`add-storage-ops`: the scenario "No live blob deletion ...
  the blob survives (put-if-absent re-write + pre-delete re-check)",
  still the standing letter). The standing specs never say "never
  trusted": they say "deduplicated put-if-absent" (`storage`, "Raw
  bytes persisted") and name the re-write as one leg of the GC's race
  closure.
- THE WRITE ORDER: every ledger-aware writer completes the object's PUT
  BEFORE the transaction that records the reference. The ingest
  attachment pass (`ingest.Service.storeAttachments`) PUTs on the
  prepare pool and then lands rows in `commitAttachmentChunk`: ONE
  transaction per chunk of links, the attachments row (`ON CONFLICT DO
  NOTHING`), the ledger increment `blobledger.Ref` for a NEW ref row
  only, the `attachment.stored` event. `insertRunArtifactsTx`,
  `fillRunArtifactBlob` and `AddRunArtifact` (run artifacts),
  `tusPlane.finish` then `insertAttachment` (tus),
  `handleCommentCreate` then `query.CreateComment` (comment
  attachments) and `setSpaceIcon` (a space icon) all follow the same
  order. No referrer row is written without a landing before it
  (`handleCommentEdit` edits the body alone).
- THE REGISTRY: the `blobs` ledger, keyed `(org_id, hash)`, with
  `refcount` (live refs), `size` (uncompressed), `compressed_size`
  (stored, where known) and `stored_at` (first put). `blobledger` is
  its one owning seam (`Ref`, `Unref`, `DropRowIfUnreferenced`,
  `Reconcile`; `TestBlobLedgerSingleOwner` forbids a raw write
  elsewhere). `Reconcile` re-derives refcounts hourly (the quota job)
  and inserts a row for a live hash that has none.
- THE SWEEP: `ops.RunGC` (daily, anchored at 02:00; `DefaultGCInterval`,
  `DefaultGCAnchor`, `TESTORAMA_GC_AT`) runs `sweepBlobs`: mark from
  `blobledger.MarkScans`, list `org/blobs/` per org, and for each
  unmarked object past the grace window: `blobledger.LiveRefs`, then
  `store.Delete`, then `blobledger.DropRowIfUnreferenced` (guarded on
  `refcount = 0`). It is the only code that deletes a blob object. The
  existing `TestGCNoLiveBlobDeletion` pins the ref row landing between
  the mark and the re-check.
- THE OTHER HEADS: the readiness probe (`obs.Readiness.Check`, one
  `Exists` per check) and the metered store's pass-through. Inside
  `S3.PutIfAbsent` the HEAD is the backend's own method call, so the
  metered store never counted it: today's `op="exists"` series misses
  every pre-PUT HEAD.
- THE RAW PLANE: `stageRawFiles` writes raw files with plain `Put`: one
  PUT each and no HEAD today. Their key is `rawKey` (run, name,
  version): per-run content identity lives in the registry compare
  (`landed`, noop rows), never across runs. They are the PUT volume,
  not the HEAD storm.
- THE REPORT: `Synthesizer.Build` probes; `SnapshotFor` memoizes on
  `etagFor(meta, statsV, policy, VendoredVersion, attCount, attMax)`
  whose `store.attStamp` moves with every landed attachment, so a live
  run rebuilds, and re-probes, on every page load. The live read
  (`Synthesizer.AttachmentLive`) GETs and answers not-streamed on any
  error. `store.results` loads every attachments row of the run,
  tombstoned ones included, and the probe alone decides `Missing`.
- THE SNAPSHOT: `Synthesizer.ReportArtifact` resolves the
  `report_snapshot` property, checks ownership in `upload_files`, and
  probes `s.blobs.Exists`; every caller (`Server.serveReportArtifact`
  through the report mount) opens the stream right after.

## What Changes

- **THE HOT PATH's RULE** (design §2): a new seam, `internal/blobstore`,
  is the one door to the blob plane's writes. It asks the ledger once
  per pass for the pass's distinct hashes (`blobledger.Registered`,
  bounded IN-lists): a REGISTERED hash (a row with a live reference and
  no missing flag) lands no storage request; every other hash lands ONE
  write (`Put`) and no probe. The eight ledger-aware writers go through
  it (`storeAttachments`, `storeAttachmentBlob`, `insertRunArtifactsTx`,
  `fillRunArtifactBlob`, `AddRunArtifact`, `tusPlane.finish`,
  `handleCommentCreate`, `setSpaceIcon`).
- **THE INTERFACE** (design §3): `storage.Storage` loses `PutIfAbsent`;
  `S3`, `FS`, `Compressed` and `MeteredStore` lose theirs. The
  conformance suite's rewrite-always block is replaced by the pin that
  no write path probes presence.
- **THE LAZY VERIFICATION** (design §4): the ledger gains a per-row
  missing flag (migration `00066`, `missing_at`). A blob read that
  answers not-found, returns bytes that do not hash to the key, or meets a
  frame the store's own decoder rejects, flags the row (the server's store
  is wrapped once). The daily GC sweep
  verifies registered rows from the listing it already makes: the
  listing nominates, one `Exists` confirms; it flags and it clears; a
  delete after which a fresh count finds a live reference flags too. A
  landing clears.
- **THE SWEEP's RACE, RE-CLOSED** (design §5): trust needs a live
  refcount, so an upload racing the sweep always writes; the count after
  the sweep's delete is the sweep's own confession and flags the row.
- **THE REPORT** (design §6): `Build` marks `Missing` from the ledger
  (a flagged row, or a tombstoned reference whose row the sweep
  dropped) and issues no storage call; the memo's stamp moves when the
  run's flagged set changes; `AttachmentLive` stays the honest read.
  `ReportArtifact`'s probe is folded into the open: one request per
  download, none per page load, the mount's answers unchanged.
- **THE RESUME SEAM and THE LONE RE-SEND** (design §6): `LandedHashes`
  stops answering a flagged hash (a resuming client re-sends its
  chunk, and the blob-plane path repairs). A lone re-send of
  linked-but-flagged bytes keeps its noop and gains a repair job: the
  blob is re-landed, no raw copy, no registry row.
- **THE RAW FILES**: nothing (design §7).
- **THE PINS AND THE MUTANTS** (design §8): counted stores at every
  seam (zero probe and zero write for registered content; one write and
  zero probe for new content; zero storage calls per synthesis), the
  read-failure and the sweep paths, each with its named mutants; the
  Garage e2e counts requests through a counting proxy.

## The client's asks: the answers

| The client's words | The answer |
|---|---|
| "Trust the DB's blob registry (hash already landed) and skip HEAD and PUT." | `blobstore` asks `blobs` once per pass; a registered hash issues no request (design §2) |
| "Only verify lazily, e.g. a repair sweep or on read failure" | on read: not-found, a hash mismatch or a frame the decoder rejects flags the row; the daily sweep verifies from its own listing, one confirming `Exists` per row it changes (design §4) |
| "`S3.PutIfAbsent` ... always does HEAD and an unconditional PUT" | the method leaves the interface; S3's write path is `Put` alone (design §3) |
| "`Compressed.PutIfAbsent` does the same through the wrapper" | the wrapper's method leaves with it |
| "Something else polls object existence per file or per hash; please find out what and stop it." | found and stopped: `Synthesizer.Build`'s per-ref probe, `ReportArtifact`'s probe, the pre-PUT HEAD (design §3, §6) |
| "no HEAD+PUT happens for content already registered" | the pins P3, P5 and P16 count zero of each (design §8) |

## Decisions the brief was silent on (recorded for the review; design §10)

1. REGISTERED needs a live refcount, not a row (the sweep deletes only
   in the `refcount = 0` state).
2. No per-hash lock: identical bytes over identical bytes.
3. `PutIfAbsent` leaves the interface for every backend; the fs stat is
   subsumed.
4. The report reads the ledger, never the object store (a truth table
   reproduces today's visible answer); the read's flag asks no live refcount.
5. The sweep verifies from its own listing, one confirming `Exists`
   per row it changes; the confirm makes a stale listing harmless.
6. A live reference found by the count after the delete flags: the sweep's own confession.
7. `ReportArtifact`'s probe is folded into its own open, which precedes
   every answer that depended on it (the mount's answers unchanged).
8. A landing clears the flag (`blobledger.Landed`), not `Ref`: a repair
   of a flagged hash writes no new ref row.
9. The remote-import snapshot writes once, no ledger row (its row is
   the queued fix's).
10. The raw files are untouched.
11. A hash check on read, the decoder's own rejection a verdict too, no
    size check in the sweep.
12. The memo's stamp carries the run's flagged set, read from the
    partial index only when non-empty.
13. A lone re-send of linked-but-flagged bytes keeps its noop and gains
    a repair job (un-linking it would repair nothing).

## Not this change (the master's grouping, A16)

- **The object layout**: one object per ingest batch, small attachments
  into the pack or the DB: `add-ingest-batch-packs`. It owns the raw
  plane's PUT volume.
- **The slow storage's behaviour end to end**: the write limit, the
  timeouts and retries, 429 with `Retry-After`, the storage metrics
  (count, bytes, latency, errors per op), the p95 WARN, the client's
  batches and the Garage e2e's object and request budget for a whole
  run: `add-storage-backpressure`.

## Returned to the queue (design §12)

- The report-snapshot blob is outside the ledger: `registerReportSnapshot`
  records an `upload_files` row, which is not a `blobledger.Referrer`,
  so the quota never counts the zip and `sweepBlobs` reaps it as an
  orphan once it is past the grace window (pre-existing; found while
  reading; its own fix).
- The readiness probe's HEAD per check, and the metered store's blind
  spot for a backend's internal probe: `add-storage-backpressure`
  (metrics).
- The trace placeholder's copy says "pruned ... by retention"; a flagged
  attachment shows the same placeholder (one data flag): the copy's
  precision is a micro item.
- An operator command to flag a hash for re-store by hand (today the
  flag is earned by a read or the sweep alone).
- The PUT inside the batch transaction for NEW run-artifact bytes
  (`insertRunArtifactsTx`): under trust a registered hash issues none;
  a new one still writes under the write lock (a batching concern).
- The report memo's standing residue (its "PRUNED-BLOB CAVEAT"): a
  tombstoned reference whose ledger row the sweep drops after a cached
  build is not missed in the memo until the stamp next moves. This
  change moves the stamp for the new flag only; the tombstone's own
  input is a follow-up (design §6).

## The two tables the design reads (design §5, §6)

The design cites both by name; they are its letter, kept here so the
design stays within its 400 lines (A4).

### The sweep's race: the interleavings (design §5)

The standing scenario ("No live blob deletion") has three windows, named
by where the racing upload's reference row lands relative to the sweep's
mark, re-check and delete; the third has two interleavings of its own,
split by whether the reference's transaction commits before or after the
sweep's row drop (`Ref` is an upsert: a reference committing after the drop
re-creates the row).

| the ref row lands | today | under trust |
|---|---|---|
| before the mark | marked, never a candidate | the same |
| between mark and re-check | the re-check spares it (`TestGCNoLiveBlobDeletion`) | the same, byte for byte |
| between re-check and delete | the object is deleted under a live ref; the next re-upload of the same content re-wrote it | the row's refcount was 0 until the ref landed, so the racing writer never trusted it and DID write; the row is flagged in the same step when the reference has landed by the count after the delete (the refused drop, or a row its own landing re-created: design §4); a reference that lands after that count re-creates the row unflagged, and the loss is the lazy net's: the first read, or the next sweep's verify (R1) |

The third window is as wide as today's and no wider, and its outcome is
flagged at the sweep whenever the reference has landed by the count that
follows the delete (the reference's own write is an upsert, so the flag must
not hinge on the drop's row count). A reference that lands after that count
is R1's residue: flagged by the first read or the next sweep's verify within
one interval, where today it stayed invisible until a reader hit the missing
object and only an unsolicited re-upload healed it.

### The report's truth table (design §6)

`Synthesizer.Build` marks `Missing` from the ledger, per attachments row:

| the attachments row | the ledger row | `Missing` |
|---|---|---|
| live | flagged | true |
| live | absent or unflagged | false |
| tombstoned | absent (the sweep dropped it with the object) | true |
| tombstoned | present, unflagged (the bytes are alive, kept by another ref or awaiting the sweep) | false |
| tombstoned | flagged | true |

The table reproduces today's visible answer at every state a healthy
instance reaches: a tombstoned attachment stays viewable until its bytes
die, and turns to the placeholder exactly when they do (the sweep's
delete and row drop are one step).

## The zone (the implementation's files)

`internal/storage/{storage,s3,fs,zstd,storage_test,fs_shard_test,zstd_test,s3_garage_test}.go`,
`internal/obs/store_meter.go` and `internal/obs/obs_test.go` (the `stubStore`),
`internal/blobstore/` (new) and `internal/blobledger/blobledger.go` and its
test, `internal/db/migrations/00066_blobs_missing_at.sql`, `sqlc.yaml` (the
schema list) and the `dev sqlc` regeneration, `internal/ingest/{service,globals}.go`
and their tests (`profile_harness_test.go`'s `timedStorage` and
`raw_dedupe_test.go`'s `failOnceStorage` lose the method with the interface),
`internal/reports/{synthesize,store,artifact}.go` and their tests,
`internal/ops/gc.go`, `internal/ops/defaults.go` (the `job.finished` payload's
two keys) and the package's tests (`gc_test.go`'s `listHook` and `deleteHook`,
`quota_test.go`, `case_purge_comment_image_test.go`,
`storage_analytics_test.go`: their `PutIfAbsent` fixtures move to `Put`),
`internal/server/{server,tus,routes_comments,routes_remoteimport,spaceicon,routes_reports}.go`
and their tests (`it_obs_test.go`'s `errStore`, `it_serving_cache_test.go`, the
comments of `it_tus_test.go` and `it_serverless_test.go`),
`internal/query/tree_cache_quota_test.go` (one fixture call: the method leaves
the interface its double embeds) and the one comment of
`internal/query/collab.go`, `docs-site/docs/self-hosting/database-storage.md`,
and this change's own directory. No `web/src` file: an empty diff there is
the proof (design §13).

## Impact

- Spec deltas: `storage` ("Raw bytes persisted" and "Mark-and-sweep GC"
  MODIFIED; "The blobs ledger decides a blob write" and "A
  registered-but-absent blob is flagged, never probed for" ADDED);
  `ingest` ("Landed-hash probe (the resume seam)", "Lone re-send of
  linked attachment bytes is a blob-plane noop" and "Report snapshot
  artifact" MODIFIED); `web-ui-reports` ("Missing attachments follow
  the registry" ADDED). `server-ops` is untouched: no letter there
  moves.
- One migration (`00066`: one column, one partial index; portable).
- The `op="put_if_absent"` value leaves `testorama_storage_ops_total`
  (no dashboard, doc or test reads it).
- The report's ETag string changes once for every run (the stamp gains
  an input); the data files at rest are byte-identical.
- Pixels: none; the UI review is the code review alone (A18: an empty
  diff under `web/src`; design §13).
