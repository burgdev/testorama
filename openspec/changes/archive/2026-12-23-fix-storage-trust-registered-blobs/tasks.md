# Tasks: fix-storage-trust-registered-blobs

The implementer's map (A4: the spec states the behaviour and names the
pins and the mutants, design §8; the mechanics are yours). Work in your
clone on the lane's branch; logs under the lane's logs dir; never
commit (the master lands by pathspec); `dev lint` ONCE, at the end;
the focused cells through the devtool (`dev test <Focus> <pkg>` under
the compile slot); never a raw `go test`; never a full suite (the
whole-package runs are the master's quiet-window job). Every mutant is
a byte-recorded edit, run, logged red, restored byte for byte. The
cells that pin today's probe semantics by deleting an object behind the
ledger's back are RE-CUT (design §8's last paragraph), never deleted.

## 1. The ledger: the flag and its three statements (design §4, §9)

- [x] 1.1 `internal/db/migrations/00066_blobs_missing_at.sql`: ONE
  portable file (the house's ADD COLUMN ... NOT NULL DEFAULT form):
  `blobs.missing_at BIGINT NOT NULL DEFAULT 0`, and the partial index
  `ix_blobs_missing ON blobs(missing_at) WHERE missing_at > 0`; the
  Down drops both. The file's comment carries the why (the flag is the
  only record of absence; zero is trusted). Append the file to
  `sqlc.yaml`'s schema list; `dev sqlc` regenerates the models.
  Evidence: the migration's up/down cycle in the `internal/db` tests
  (`migrations_complete_test.go`, `TestSqlcSchemaListIsTheSQLiteView`,
  the sqlc diff pin); `dev sqlc`'s log.
  Done: `internal/db/upgrade_00066_test.go` added (the house's per-migration pin: SQLite + Postgres/Docker legs); logs `03-db-migration-00066.log` (TestUpgrade00066Shape, TestUpgrade00066Postgres, TestSqlcSchemaListIsTheSQLiteView, TestSqlcGeneratedIsCurrent, TestMigrationUpDownUpCycle all PASS), `01-dev-sqlc.log` (models.go regenerated: Blob.MissingAt).

- [x] 1.2 `internal/blobledger` gains three statements, inside the
  seam (`TestBlobLedgerSingleOwner` stays green):
  `Registered(ctx, q, rebind, org, hashes)` (a SELECT per chunk of 500
  hashes answering per hash: registered, with its `compressed_size`
  (`refcount > 0 AND missing_at = 0`); a row not trusted; no row);
  `Landed(ctx, ex, rebind, org, hash, storedSize, now)` (clears the
  flag, records a nonzero stored size where the row's is unknown or the
  row was flagged: one UPDATE, changing nothing otherwise, and run only
  where a row stands, design §2);
  `FlagMissing(ctx, ex, rebind, org, hash, now)` (flags an unflagged
  row, whatever its refcount, design §4; reports whether it wrote).
  `Ref`, `Unref`,
  `DropRowIfUnreferenced` and `Reconcile` are untouched.
  Evidence: unit cells for the three statements (the package's test
  shape); `TestBlobLedgerSingleOwner` green; `blobledger` log.

  Done: `blobledger.Registered` (map of Standing per hash WITH a row; absent = no row; `Standing.Registered()`), `Landed` (reports whether it wrote; runs on the caller's executor), `FlagMissing` (guarded on `missing_at = 0`; reports whether it wrote); cells `TestRegisteredProbe`, `TestLandedClearsFlagAndRecordsSize`, `TestFlagMissingWritesOnce`; log `02-blobledger.log` (incl. TestBlobLedgerSingleOwner PASS).
## 2. The door: `internal/blobstore` (design §2, §4)

- [x] 2.1 The registry-aware write: takes the caller's hash, the
  uncompressed size and the content (bytes or a reader); asks
  `blobledger.Registered` once per call set (the batched form takes
  the pass's distinct hashes); a registered hash answers `existed`
  true with the ledger's stored size and issues no request; every other
  hash calls `Put` once, then `blobledger.Landed` where a row stands (a
  hash with no row runs no statement: its row is the caller's `Ref`'s to
  insert with its size; on SQLite the write pool is one `immediate`
  connection and an UPDATE matching nothing still takes the lock for a
  turn), and answers
  `existed` false with the written object's size. No `Exists` on any
  path. The landing runs on the executor the caller names: the open
  transaction where one is held, the write pool otherwise (design §2:
  the write pool's one connection). The header comment states the law
  (the write order is the witness; the three clauses of registered;
  why no lock).
  Evidence: P3, P4 with their three legs (M3 to M6 each red, logged);
  a cell that the landing inside an open transaction runs on that
  transaction (the batch transaction stays the one writer).
  Done: `internal/blobstore/blobstore.go`: `Door.Land` (one hash; `ex` = the caller's open transaction or nil) and `Door.LandBatch` (one probe for the pass's distinct hashes; a bounded pool of puts; the landings serially after, on the write pool; the first error in declaration order). P3 `TestP3RegisteredHashLandsNoRequest`, P4 `TestP4UntrustedHashesLandOneWrite` (three legs), the in-transaction cell `TestLandingRunsOnTheCallersTransaction`, `TestLandBatchAsksOnceAndWritesTheUnregistered`, `TestLandBatchFirstErrorInDeclarationOrderFailsThe`; green log `04-blobstore.log`; M3–M6 red under `mutants/M3-*.log`, `M4-*.log`, `M5-*.log`, `M6-*.log` (each restored byte for byte, sha256 in the log).

- [x] 2.2 The verifying reader: a `storage.Storage` wrapper around the
  server's store. `Get` on a blob key: `storage.ErrNotFound` calls
  `blobledger.FlagMissing` (one write per row between clears: a read
  of the row first, a write only when it is unflagged) and
  returns the error unchanged; any other error flags nothing; a
  successful open returns a stream that hashes what it yields and, at
  EOF only, flags and logs both hashes when they differ from the key's.
  A decode failure marked `storage.ErrCorrupt` by `Compressed` (at the open or
  in the stream) flags the row too; `internal/storage/zstd.go` gains the
  sentinel on `Get`'s reset error and the framed reader's `Read` error.
  Every other method delegates, `Unwrap` included (`storage.AsFS`
  keeps finding the fs root through it: the tus staging plane and the
  disk checks read it).
  Evidence: unit cells (not-found flags once; a second miss writes
  nothing; a tampered object flags at EOF; a frame the decoder rejects
  flags; a cancelled read and a short read flag nothing; a non-blob
  key is never flagged).

  Done: `internal/blobstore/reader.go` (`Reader`: Get flags on ErrNotFound / ErrCorrupt at the open, hashes the stream and flags at EOF or on ErrCorrupt mid-stream; every other method delegates, `Unwrap` included); `internal/storage/zstd.go`: `ErrCorrupt`, the tagged stream (a transport error passes unmarked), the frame header read AT THE OPEN (`zstd.Header.Decode` — the decoder itself reads it lazily on the first Read), `framedReadCloser.Read` marked; cells `TestReaderNotFoundFlagsOnce`, `TestReaderOtherErrorsFlagNothing`, `TestReaderTamperedObjectFlagsAtEOF`, `TestReaderDecoderRejectionFlags` (open + mid-stream + stopped-before), `TestReaderTruncatedFrameAtRestIsFlagged`, `TestReaderPassesNonBlobKeysThrough` (log `04-blobstore.log`); storage-level `TestCompressedDecodeErrorsAreCorrupt` (log `06-storage-errcorrupt.log`; the package's compressed cells green in `05-storage-zstd-after-marks.log`).
## 3. The interface (design §3)

Order: do §4 first. The door (§2) lands beside the old method, the writers
move (§4), and only then does the method leave (3.1) together with 3.2's
fixture moves: a tree with 3.1 done and §4 not done does not build
(`storeAttachments`, `tusPlane.finish` and the rest still name the method), so
3.1's `dev build` evidence is read after 4.4.

- [x] 3.1 `Storage.PutIfAbsent` is removed with `S3.PutIfAbsent`,
  `FS.PutIfAbsent`, `Compressed.PutIfAbsent` and
  `MeteredStore.PutIfAbsent`; `storage.go`'s package comment and the
  backends' headers restate the law (the ledger decides; the backends
  write; presence is never probed for on a write path). The
  `op="put_if_absent"` label leaves the metered store; its test
  follows.
  Evidence: `dev build`; P2 (the source walk: no method named
  `PutIfAbsent` declared under `internal/`; M2 red).
  Done: `Storage.PutIfAbsent` gone with `S3.PutIfAbsent`, `FS.PutIfAbsent`, `Compressed.PutIfAbsent`, `MeteredStore.PutIfAbsent`; `storage.go`'s package comment and the backends' headers restate the law; the `put_if_absent` op label left the metered store with its method. Evidence: `dev build` (log `20-dev-build.log`); P2 `TestNoPutIfAbsentDeclared` (an ast walk of every `.go` under `internal/`: methods and interface methods) green in `15-storage-p1-p2.log`; M2 red `mutants/M2-backend-regains-put-if-absent.log`.

- [x] 3.2 The conformance suite (`runConformance`) drops its rewrite-always
  block ("a CORRUPT object ... is repaired") and every `PutIfAbsent` under the
  tree moves to `Put`: the three storage-package test files (`storage_test.go`,
  `fs_shard_test.go`, `zstd_test.go`), the six test doubles that override the
  method (`timedStorage`, `failOnceStorage`, `stubStore`, `listHook`,
  `deleteHook`, `errStore`), the fixture calls of `internal/ops` (four files),
  `internal/query/tree_cache_quota_test.go` and
  `internal/server/it_serving_cache_test.go`, and the comments that name it
  (`internal/query/collab.go`, `it_tus_test.go`, `it_serverless_test.go`,
  `internal/ingest/service.go`).
  Evidence: `dev build`; `TestFSConformance` green; the diff.
  Done: `runConformance`'s rewrite-always block replaced by the write-path pin (a method-counting wrapper: one Put and no probe on a new key); every `PutIfAbsent` under the tree moved to `Put`: `storage_test.go`, `fs_shard_test.go` (`TestFSBlobDedupAndRepairSharded` re-cut: a plain Put repairs a corrupt sharded object), `zstd_test.go`, the six doubles (`timedStorage`, `failOnceStorage` (now fails the first blob-key Put, wrapped BEFORE the service is built: `newBareServiceOver`), `stubStore`, `listHook`, `deleteHook`, `errStore`), the ops fixtures (four files), `tree_cache_quota_test.go`, `it_serving_cache_test.go`, and the comments in `collab.go`, `it_tus_test.go`, `it_serverless_test.go`, `ingest/service.go`, `tus.go`. Evidence: `dev build`; `TestFSConformance` green (`15-storage-p1-p2.log`); the diff.

- [x] 3.3 The request counts: P1 on S3 (a `Put` on a new key: one
  `PUT`, no `HEAD`; a `Get`: one `GET`), counted at the HTTP boundary;
  P16: `TestS3ConformanceGarage` through a counting reverse proxy in
  front of the container's endpoint (the proxy keeps the signed Host),
  asserting no `HEAD` on any write path and that the suite's explicit
  `Exists` calls are the only `HEAD`s (M1 red at either).
  Evidence: the counts in the test logs; docker unavailable is the
  suite's existing skip, named in the handoff.

  Done: P1 `TestP1S3WritePathCountsAtTheHTTPBoundary` (an in-package S3 endpoint fake behind the real SDK client: `PUT, PUT, GET, HEAD` — the HEAD the explicit Exists alone) in `16-storage-p1-http.log`; P16 `TestP16GarageConformanceCountsThroughTheProxy` (the suite against a Garage container through a counting reverse proxy that keeps the signed Host; Docker available on this box; the request log in `17-storage-p16-garage.log`: `DELETE, PUT, GET, PUT, HEAD, HEAD, GET(list), DELETE, DELETE, GET` — 2 HEADs, none before the last PUT); M1 red at both: `mutants/M1-s3-head-restored-on-the-write-path-p1.log`, `mutants/M1-s3-head-restored-on-the-write-path-p16.log`.
## 4. The writers through the door (design §2, §3)

- [x] 4.1 The ingest attachment pass: `storeAttachments` asks the door
  for the pass's distinct hashes before the prepare pool; the pool
  writes the unregistered ones; `storeAttachmentBlob` (the one-link
  form) uses the single-hash form; `commitAttachmentChunk` reads the
  door's `existed` and stored size; the event's `dedup` flag is the
  ledger's verdict.
  Done: `Service.door` (`blobstore.NewDoor`, rebuilt in `AttachMetrics` with the re-wrapped store); `storeAttachments` builds the pass's distinct items and calls `door.LandBatch` (ONE probe, a bounded pool of puts, the landings serially after); `blobPrep{storedSize, existed}` carries the ledger's verdict and size into `commitAttachmentChunk`; `storeAttachmentBlob` uses `door.Land`. Evidence: P5 `TestP5AttachmentPassThroughTheDoor` (batch A 1 blob Put / 0 Exists; batch B 0 / 0; refcount 2; dedup false then true; the raw PUTs apart) in `08-ingest-door-pins.log`; the ingest families green in `07-ingest-families.log`.

- [x] 4.2 Run artifacts: `insertRunArtifactsTx` (the probe and the
  landing inside the batch transaction), `fillRunArtifactBlob`,
  `AddRunArtifact`.
  Done: `insertRunArtifactsTx` collects the pass's distinct hashes and lands them through `door.LandBatch(..., BatchOptions{Tx: tx})` — the probe reads ON the batch transaction (it sees the transaction's own rows), the writes run sequentially, the landing on the transaction; `fillRunArtifactBlob` and `AddRunArtifact` use `door.Land`. Evidence: P15's run-artifact row (1 then 0) in `09-server-p15.log`; M21 red `mutants/M21-artifact-reverted-to-unconditional-put.log`; the ingest artifact families green in `07-ingest-families.log`.

- [x] 4.3 `tusPlane.finish` (the reader form: the staged file) through
  `insertAttachment`; `handleCommentCreate` (at most five hashes);
  `setSpaceIcon`.
  Done: `Server.blobs` (the door over the server's final store); `tusPlane.finish` lands the staged file through `door.Land` (the reader form); `handleCommentCreate` asks the door once for its ≤5 hashes (`LandBatch`); `setSpaceIcon` through `door.Land`. Evidence: P15's tus, comment and icon rows in `09-server-p15.log`; M21 red for each: `mutants/M21-tus-*.log`, `M21-comment-*.log`, `M21-icon-*.log`.

- [x] 4.4 `registerReportSnapshot` calls `Put` (no ledger row to ask).
  Evidence for 4.1 to 4.4: P5 (batch A one blob `Put`, zero `Exists`;
  batch B zero and zero; refcount 2; the events' flags) with M7 red;
  P15 (the four other writers: zero requests for a registered hash,
  one `Put` for a new one) with M21 red for the reverted row; the
  existing ingest, tus, collab and icon cells green.

  Done: `registerReportSnapshot` calls `Put` once (no ledger row to ask). Evidence: `it_report_negotiation_test.go` green in `14-server-report-pins.log`; M7 (the service writing a registered hash outside the door) red `mutants/M7-service-writes-outside-the-door.log`; P5 and P15 as above.
## 5. The resume seam and the lone re-send (design §6)

- [x] 5.1 `LandedHashes`' blob-plane half excludes a flagged hash.
  Done: `LandedHashes`' blob-plane half excludes a hash whose ledger row is flagged (`NOT EXISTS … missing_at > 0`). Evidence: `TestP6LandedHashesOmitsAFlaggedHash` in `08-ingest-door-pins.log`; M8 red `mutants/M8-LandedHashes-without-flag-guard.log`.

- [x] 5.2 `attachmentsLinkedTx` also reports the flag; the staging
  loop's two linked arms (the same-batch arm and the mirror-guard arm)
  keep the blob-plane noop and mark a linked-but-flagged hash;
  `storeAttachments` adds a repair job for it (the door writes, the
  landing clears; no referrer row, no event).
  Evidence: P6 (M8, M9 red); `TestLoneAttachmentResendIsBlobPlaneNoop`
  (`resume_attachment_test.go`) and `TestRegistrySkipClassification`
  (`raw_dedupe_test.go`) green.

  Done: `attachmentsLinkedTx(ctx, tx, org, run, hash)` also reports the flag; the two linked arms set `stagedFile.repair`; `storeAttachments` adds a repair item for a linked-but-flagged hash not already in the pass (the door writes, the landing clears; no referrer row, no event). Evidence: `TestP6LoneResendOfFlaggedBytesRepairs` (noop, no raw copy, no registry row, exactly one blob Put, flag cleared, no event; the chunk re-send in a second run: one write, dedup false) in `08-ingest-door-pins.log`; M9 red `mutants/M9-repair-job-removed.log`; `TestLoneAttachmentResendIsBlobPlaneNoop` and `TestRegistrySkipClassification` green in `07-ingest-families.log`.
## 6. The sweep (design §4, §5)

- [x] 6.1 `sweepBlobs`: after the delete and the row-drop attempt, a fresh
  `blobledger.LiveRefs` count above zero flags the row and counts it (design
  §4: a count of zero is not that case; `DropRowIfUnreferenced` is unchanged).
  Done: The confession after the delete and the row-drop attempt: one fresh `LiveRefs` count above zero flags the row and counts it (`afterBlobDrop`, a test seam never set outside tests, lets P13 stage the second interleaving). Evidence: P13 `TestP13SweepConfessesADeletedLiveObject` (both interleavings) in `10-ops-sweep-pins.log`; M20 red `mutants/M20-sweep-confession-removed.log`.

- [x] 6.2 The verify phase, after the deletes, over the listing the
  sweep made (`sweepBlobs` hands it on): the live rows absent from the
  listing are confirmed with one `Exists` each, under the sweep's
  throttle; a flag older than the sweep's start is cleared when one
  `Exists` finds the object; dry run counts and writes nothing, and
  `internal/ops/defaults.go`'s `job.finished` payload gains both keys.
  `GCSummary` gains `blobs_missing_flagged` and `blobs_flag_cleared`.
  Two notes: the ops package's fixtures that seed ledger rows with
  `refcount > 0` and no object are nominated and flagged (a cell that
  counts ledger writes stages the object or expects the flag); a
  nominee whose `stored_at` is later than the listing's start may be
  skipped without a probe (its object landed after the listing was
  taken; a repair's clear then costs one `Exists` at most).
  Evidence: P12 (four legs; M17, M18, M19 red), P13 (the third window:
  the ref row lands between re-check and delete; M20 red), P14
  (`TestGCNoLiveBlobDeletion` untouched, green); `TestGCDryRunMutatesNothing`
  still green.

  Done: `verifyBlobs` (gc.go): nominate the live rows absent from the listing the sweep handed on, one throttled `Exists` confirms, the Q4 skip for rows stored after the sweep started, the clear of flags older than the sweep for a returned object, the dry run counting both; `GCSummary` and `defaults.go`'s payload gain `blobs_missing_flagged` and `blobs_flag_cleared`. Evidence: P12's six legs in `10-ops-sweep-pins.log`; M17, M18, M19 red (`mutants/M17-*.log`, `M18-*.log`, `M19-*.log`); P14 `TestGCNoLiveBlobDeletion` untouched and green, `TestGCDryRunMutatesNothing` green (same log).
## 7. The report (design §6)

- [x] 7.1 `Synthesizer.Build` marks `Missing` from the ledger by the
  truth table (`store.results` loads the rows; one left join on the
  ledger's primary key, or the flagged set read first: yours); the
  `s.blobs.Exists` probe is gone; `Partial()` keeps its meaning.
  Evidence: P7 (M10 red), P8's five rows (M11, M12 red);
  `TestPrunedAttachmentDegrades` re-cut: the object removed behind the
  ledger's back, `AttachmentLive` answers not-streamed and flags, the
  NEXT build reports partial.
  Done: `store.results` left-joins the ledger (flagged → missed; tombstoned and row absent → missed); `Build` issues no storage call and folds `partial` from the rows. Evidence: P7 `TestP7SynthesisMakesNoStorageCall`, P8 `TestP8TruthTable` (five rows) in `13-reports-pins.log`; M10, M11, M12 red (`mutants/M10-*.log`, `M11-*.log`, `M12-*.log`); `TestPrunedAttachmentDegrades` and the two pruned-blob legs of `synthesize_result_test.go` re-cut (the first read through `blobstore.Reader` flags, the NEXT build misses: `12-reports-recut.log`).

- [x] 7.2 `store.attStamp` (and `etagFor`) carry the run's flagged set,
  read from the partial index, probing the run's attachments only when
  that set is not empty.
  Evidence: P9 (M13 red).
  Done: `attStamp` answers (count, max stored_at, the flagged-set digest) — read from the `ix_blobs_missing` partial index only when something is flagged; `etagFor` carries it. Evidence: P9 `TestP9MemoFollowsTheFlag` in `13-reports-pins.log`; M13 red `mutants/M13-stamp-blind-to-the-flag.log`.

- [x] 7.3 `server.NewWithOptions` wraps the metered store in the
  verifying reader before the synthesizer, tus, the comment attachment
  route, the icon route and the artifact routes receive it.
  Evidence: P10 through the server (M14, M15 red); the attachment-serving
  cells of `it_reports_test.go` and `it_result_viewer_test.go` green.
  Done: `server.NewWithOptions` wraps the metered store in `blobstore.NewReader` before the synthesizer, tus, the comment attachment route, the icon route and the artifact routes receive it; the door is built over that final store. Evidence: P10 through the server `TestP10ThroughTheServer` (404 read flags once, the second writes nothing, the status reports partial) in `14-server-report-pins.log`; M14 red through the server `mutants/M14-reader-not-found-flag-removed-through-the-server.log`; `TestReportViewerAttachments` and the report negotiation cells green (same log; `it_result_viewer_test.go`'s cells in the zone run below).

- [x] 7.4 `ReportArtifact` keeps the property and the ownership check, drops
  `s.blobs.Exists`, and opens the stream (the resolved artifact carries it):
  `storage.ErrNotFound` answers `ErrArtifactStale` (the mount's stale-link
  message, unchanged); any other open error answers the probe-error class.
  `serveReportArtifact` takes the open stream: the sub-path takeover 404 and
  the 304 close it unread, the download streams it.
  Evidence: P11 (M16 red); `it_report_negotiation_test.go` and
  `internal/reports/dims_test.go` (its unowned-link and pruned-blob cells) green.

  Done: `ReportArtifact` keeps the property and the ownership check, drops the probe and opens the stream (`ReportArtifact.Stream`, `Close`); `ErrNotFound` → `ErrArtifactStale`; `ArtifactStream` hands the carried stream over; `serveReportArtifact` closes it unread for the sub-path 404 and the 304. Evidence: P11 `TestP11ReportMountSnapshotRequests` (page load 0; download, sub-path, 304 one GET each; the gone snapshot's stale-link 404 with its guidance; its sub-path the stale link) in `14-server-report-pins.log`; M16a/M16b red (`mutants/M16a-snapshot-probe-restored.log`, `M16b-snapshot-open-moved-back-into-the-download.log`); `it_report_negotiation_test.go` and `reports/dims_test.go` green (`11-reports-existing.log`, `14-server-report-pins.log`).
## 8. The docs (design §9)

- [x] 8.1 `docs-site/docs/self-hosting/database-storage.md` gains one
  bullet under Retention: a flagged attachment (the placeholder, the
  log line), what clears it (a landing of the same content; a sweep
  that finds the object back), and that a database restored against an
  emptied store is flagged by the first read or the next sweep.
  Evidence: the diff; `dev docs`'s link check if the page links.

  Done: `docs-site/docs/self-hosting/database-storage.md` gains the bullet **A flagged attachment shows the placeholder** under Retention (the placeholder, the WARN line, what clears the flag, the restored-database case). Evidence: the diff; `dev docs build` cold (`41-dev-docs-build.log`: `"ok": true`; the tree clean after); the page adds no link.
## 9. The handoff

- [x] 9.1 The handoff names: the files touched (the master's
  pathspec), every pin's log line, every mutant's red, the cells
  re-cut, the web surfaces (none: an empty diff under `web/src`), the
  migration and its sqlc regeneration, and anything the spec was
  silent on.

  Done: The handoff is `/home/tobias/.tmp-ci/trust-blobs-impl-logs/70-handoff.md` (the files touched, every pin's log, every mutant's red, the cells re-cut, the web surfaces: none, the migration and its sqlc regeneration, what the spec was silent on).
## 10. The fix round (the code review's record: D1, D2, F1 to F3)

- [x] 10.1 D1: the verify phase's CLEAR scan binds its `?` through
  `d.Rebind` (it reached Postgres as a bare `?`: SQLSTATE 42601 on every
  sweep). The pin: P12's and P13's bodies run on BOTH engines
  (`verifyPhasePin`, `confessionPin` over a SQLite or a disposable-Postgres
  env: `TestPostgresP12VerifyPhase`, `TestPostgresP13SweepConfessesADeletedLiveObject`),
  and every other hand-written statement of this change that reaches both
  engines through one path gains its Postgres leg: `blobledger`'s three
  (`TestRegisteredProbePostgres`, `TestLandedClearsFlagAndRecordsSizePostgres`,
  `TestFlagMissingWritesOncePostgres`), the report's truth-table join and
  the stamp (`TestP8TruthTablePostgres`, `TestP9MemoFollowsTheFlagPostgres`),
  `LandedHashes`' flag guard, the staging loop's probe on the transaction,
  the globals batch's in-transaction door and the API lane's ledger
  (`TestP6LandedHashesOmitsAFlaggedHashPostgres`,
  `TestP6LoneResendOfFlaggedBytesRepairsPostgres`,
  `TestIngestGlobalsSameBatchAndPendingPostgres`,
  `TestAddRunArtifactLedgerExactnessPostgres`).
  Done: `70-fix-D1-red-before-the-fix.log` (the two standing Postgres cells
  red at the tip), `71-fix-D1-green-after-the-fix.log` (green after the
  cure), `72-fix-pg-legs.log`, `73-fix-blobledger-both-dialects.log`,
  `74-fix-reports-both-dialects.log`, `75-fix-ingest-landedhashes-both-dialects.log`,
  `76-fix-ingest-both-dialects.log` (every Postgres leg ran, none skipped);
  the mutant `mutants/M22-D1-rebind-removed-on-the-postgres-leg.log` red,
  `mutants/M22-D1-rebind-removed-the-sqlite-leg-alone-is-blind.log` NOT red
  (the SQLite cells could not see it).
- [x] 10.2 D2: P13's world seeds the orphan's ledger row at refcount 0,
  so the sweep's drop removes it and the reference landing after the drop
  re-creates it (design §5's fourth interleaving).
  Done: the mutant `mutants/M20b-D2-confession-keyed-on-the-drop-row-count-sqlite.log`
  and `…-postgres.log` red on exactly the second leg (the first stays
  green); `M17`, `M18`, `M19`, `M20` replayed red on the Postgres legs.
- [x] 10.3 F1 to F3: the three comments stating the old law carry the
  reviewer's exact texts (`DropRowIfUnreferenced`'s doc,
  `storeAttachmentBlob`'s doc, `sweepBlobs`'s doc); each OLD 0 and each
  NEW 1 on disk. Q1 to Q3 are outside this change's zone (the handoff
  confirms each in a line); nothing changed for them.
  Done: the handoff `/home/tobias/.tmp-ci/trust-blobs-impl-logs/80-fix-round-handoff.md`;
  the gates: `81-fix-whole-ops-both-dialects.log` (the whole package, both
  dialects, the Postgres leg of the GC ran: no skip),
  `80-fix-whole-storage-blobstore-blobledger-obs-reports.log`,
  `82-fix-ingest-touched-families.log`, `83-fix-dev-build.log`,
  `90-fix-dev-lint.log` (once: 0 issues), `91-fix-openspec-validate.log`,
  `92-fix-assembler-check.log`, `93-fix-vocabulary.log`, `95-fix-typos.log`.
