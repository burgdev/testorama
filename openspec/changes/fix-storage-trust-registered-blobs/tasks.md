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

- [ ] 1.1 `internal/db/migrations/00066_blobs_missing_at.sql`: ONE
  portable file (the house's ADD COLUMN ... NOT NULL DEFAULT form):
  `blobs.missing_at BIGINT NOT NULL DEFAULT 0`, and the partial index
  `ix_blobs_missing ON blobs(missing_at) WHERE missing_at > 0`; the
  Down drops both. The file's comment carries the why (the flag is the
  only record of absence; zero is trusted). Append the file to
  `sqlc.yaml`'s schema list; `dev sqlc` regenerates the models.
  Evidence: the migration's up/down cycle in the `internal/db` tests
  (`migrations_complete_test.go`, `TestSqlcSchemaListIsTheSQLiteView`,
  the sqlc diff pin); `dev sqlc`'s log.
- [ ] 1.2 `internal/blobledger` gains three statements, inside the
  seam (`TestBlobLedgerSingleOwner` stays green):
  `Registered(ctx, q, rebind, org, hashes)` (a SELECT per chunk of 500
  hashes: the registered subset with its `compressed_size`; registered
  = `refcount > 0 AND missing_at = 0`);
  `Landed(ctx, ex, rebind, org, hash, storedSize, now)` (clears the
  flag, records a nonzero stored size where the row's is unknown or the
  row was flagged: one UPDATE, changing nothing otherwise);
  `FlagMissing(ctx, ex, rebind, org, hash, now)` (flags a live,
  unflagged row; reports whether it wrote). `Ref`, `Unref`,
  `DropRowIfUnreferenced` and `Reconcile` are untouched.
  Evidence: unit cells for the three statements (the package's test
  shape); `TestBlobLedgerSingleOwner` green; `blobledger` log.

## 2. The door: `internal/blobstore` (design §2, §4)

- [ ] 2.1 The registry-aware write: takes the caller's hash, the
  uncompressed size and the content (bytes or a reader); asks
  `blobledger.Registered` once per call set (the batched form takes
  the pass's distinct hashes); a registered hash answers `existed`
  true with the ledger's stored size and issues no request; every other
  hash calls `Put` once, then `blobledger.Landed`, and answers
  `existed` false with the written object's size. No `Exists` on any
  path. The landing runs on the executor the caller names: the open
  transaction where one is held, the write pool otherwise (design §2:
  the write pool's one connection). The header comment states the law
  (the write order is the witness; the three clauses of registered;
  why no lock).
  Evidence: P3, P4 with their three legs (M3 to M6 each red, logged);
  a cell that the landing inside an open transaction runs on that
  transaction (the batch transaction stays the one writer).
- [ ] 2.2 The verifying reader: a `storage.Storage` wrapper around the
  server's store. `Get` on a blob key: `storage.ErrNotFound` calls
  `blobledger.FlagMissing` (one write per row between clears: a read
  of the row first, a write only when it is live and unflagged) and
  returns the error unchanged; any other error flags nothing; a
  successful open returns a stream that hashes what it yields and, at
  EOF only, flags and logs both hashes when they differ from the key's.
  Every other method delegates, `Unwrap` included (`storage.AsFS`
  keeps finding the fs root through it: the tus staging plane and the
  disk checks read it).
  Evidence: unit cells (not-found flags once; a second miss writes
  nothing; a tampered object flags at EOF; a cancelled read and a
  short read flag nothing; a non-blob key is never flagged).

## 3. The interface (design §3)

- [ ] 3.1 `Storage.PutIfAbsent` is removed with `S3.PutIfAbsent`,
  `FS.PutIfAbsent`, `Compressed.PutIfAbsent` and
  `MeteredStore.PutIfAbsent`; `storage.go`'s package comment and the
  backends' headers restate the law (the ledger decides; the backends
  write; presence is never probed for on a write path). The
  `op="put_if_absent"` label leaves the metered store; its test
  follows.
  Evidence: `dev build`; P2 (the source walk: no method named
  `PutIfAbsent` declared under `internal/`; M2 red).
- [ ] 3.2 The conformance suite (`runConformance`) drops its
  rewrite-always block ("a CORRUPT object ... is repaired") and the
  three storage-package test files' `PutIfAbsent` legs move to `Put`
  (`storage_test.go`, `fs_shard_test.go`, `zstd_test.go`).
  Evidence: `TestFSConformance` green; the diff.
- [ ] 3.3 The request counts: P1 on S3 (a `Put` on a new key: one
  `PUT`, no `HEAD`; a `Get`: one `GET`), counted at the HTTP boundary;
  P16: `TestS3ConformanceGarage` through a counting reverse proxy in
  front of the container's endpoint (the proxy keeps the signed Host),
  asserting no `HEAD` on any write path and that the suite's explicit
  `Exists` calls are the only `HEAD`s (M1 red at either).
  Evidence: the counts in the test logs; docker unavailable is the
  suite's existing skip, named in the handoff.

## 4. The writers through the door (design §2, §3)

- [ ] 4.1 The ingest attachment pass: `storeAttachments` asks the door
  for the pass's distinct hashes before the prepare pool; the pool
  writes the unregistered ones; `storeAttachmentBlob` (the one-link
  form) uses the single-hash form; `commitAttachmentChunk` reads the
  door's `existed` and stored size; the event's `dedup` flag is the
  ledger's verdict.
- [ ] 4.2 Run artifacts: `insertRunArtifactsTx` (the probe and the
  landing inside the batch transaction), `fillRunArtifactBlob`,
  `AddRunArtifact`.
- [ ] 4.3 `tusPlane.finish` (the reader form: the staged file) through
  `insertAttachment`; `handleCommentCreate` (at most five hashes);
  `setSpaceIcon`.
- [ ] 4.4 `registerReportSnapshot` calls `Put` (no ledger row to ask).
  Evidence for 4.1 to 4.4: P5 (batch A one blob `Put`, zero `Exists`;
  batch B zero and zero; refcount 2; the events' flags) with M7 red;
  P15 (the four other writers: zero requests for a registered hash,
  one `Put` for a new one) with M21 red for the reverted row; the
  existing ingest, tus, collab and icon cells green.

## 5. The resume seam and the lone re-send (design §6)

- [ ] 5.1 `LandedHashes`' blob-plane half excludes a flagged hash.
- [ ] 5.2 `attachmentsLinkedTx` also reports the flag; the staging
  loop's two linked arms (the same-batch arm and the mirror-guard arm)
  keep the blob-plane noop and mark a linked-but-flagged hash;
  `storeAttachments` adds a repair job for it (the door writes, the
  landing clears; no referrer row, no event).
  Evidence: P6 (M8, M9 red); `TestLoneAttachmentResendIsBlobPlaneNoop`
  (`resume_attachment_test.go`) and `TestRegistrySkipClassification`
  (`raw_dedupe_test.go`) green.

## 6. The sweep (design §4, §5)

- [ ] 6.1 `sweepBlobs`: a delete after which
  `blobledger.DropRowIfUnreferenced` removed no row and a fresh
  `blobledger.LiveRefs` count is above zero flags the row and counts
  it (design §4: a drift-high refcount with no referrer left is not
  that case).
- [ ] 6.2 The verify phase, after the deletes, over the listing the
  sweep made (`sweepBlobs` hands it on): the live rows absent from the
  listing are confirmed with one `Exists` each, under the sweep's
  throttle; a flag older than the sweep's start is cleared when one
  `Exists` finds the object; dry run counts and writes nothing.
  `GCSummary` gains `blobs_missing_flagged` and `blobs_flag_cleared`.
  Evidence: P12 (four legs; M17, M18, M19 red), P13 (the third window:
  the ref row lands between re-check and delete; M20 red), P14
  (`TestGCNoLiveBlobDeletion` untouched, green); `TestGCDryRunMutatesNothing`
  still green.

## 7. The report (design §6)

- [ ] 7.1 `Synthesizer.Build` marks `Missing` from the ledger by the
  truth table (`store.results` loads the rows; one left join on the
  ledger's primary key, or the flagged set read first: yours); the
  `s.blobs.Exists` probe is gone; `Partial()` keeps its meaning.
  Evidence: P7 (M10 red), P8's five rows (M11, M12 red);
  `TestPrunedAttachmentDegrades` re-cut: the object removed behind the
  ledger's back, `AttachmentLive` answers not-streamed and flags, the
  NEXT build reports partial.
- [ ] 7.2 `store.attStamp` (and `etagFor`) carry the run's flagged set,
  read from the partial index, probing the run's attachments only when
  that set is not empty.
  Evidence: P9 (M13 red).
- [ ] 7.3 `server.NewWithOptions` wraps the metered store in the
  verifying reader before the synthesizer, tus, the comment attachment
  route, the icon route and the artifact routes receive it.
  Evidence: P10 through the server (M14, M15 red); the attachment-serving
  cells of `it_reports_test.go` and `it_result_viewer_test.go` green.
- [ ] 7.4 `ReportArtifact` keeps the property and the ownership check
  and drops `s.blobs.Exists`; `serveReportArtifact` opens before every
  answer that depended on the probe; `storage.ErrNotFound` from the
  open answers the stale-link 404 with its guidance; any other open
  error answers the server-error path.
  Evidence: P11 (M16 red); `it_report_negotiation_test.go` and
  `dims_test.go`'s stale-link cells green.

## 8. The docs (design §9)

- [ ] 8.1 `docs-site/docs/self-hosting/database-storage.md` gains one
  bullet under Retention: a flagged attachment (the placeholder, the
  log line), what clears it (a landing of the same content; a sweep
  that finds the object back), and that a database restored against an
  emptied store is flagged by the first read or the next sweep.
  Evidence: the diff; `dev docs`'s link check if the page links.

## 9. The handoff

- [ ] 9.1 The handoff names: the files touched (the master's
  pathspec), every pin's log line, every mutant's red, the cells
  re-cut, the web surfaces (none: an empty diff under `web/src`), the
  migration and its sqlc regeneration, and anything the spec was
  silent on.
