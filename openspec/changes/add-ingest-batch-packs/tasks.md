# Tasks: add-ingest-batch-packs

The implementer's map (A4: the spec states the behaviour and names the
pins and the mutants, design §9; the mechanics are yours). Work in your
clone on the lane's branch; logs under the lane's logs dir; never commit
(the master lands by pathspec); `dev lint` ONCE, at the end; the focused
cells through the devtool (`dev test <Focus> <pkg>` under the compile
slot); never a raw `go test`; never a full suite (the whole-package runs
are the master's quiet-window job). Every mutant is a byte-recorded edit,
run, logged red, restored byte for byte.

SEQUENCING IS A PRECONDITION (design §14): this change lands AFTER
`fix-storage-trust-registered-blobs`, and most of its tasks assume it.
Stand alone today: tasks 1.1 to 1.3, 2.1, 2.2, 3.1. Every task that stores a
member or reads one by its row (3.2 to 3.4, 4.1, 4.2, 5.1, 5.2, 6.1, 6.2,
7.1, 8.1 to 8.4, 10.1, 10.2) needs the predecessor's tree: its report no
longer probes `Exists` per attachment (a pack ref is a guaranteed miss), its
door is where a large attachment goes, and its `Ref` carries `stored_as`. If
the predecessor has not landed, STOP after task 3.1 and report it to the
master; then rebase (task 7.2) and continue.

THE CARRIED LETTERS (task 7.2): this change carries three of the
predecessor's letters MODIFIED — `storage`'s "Raw bytes persisted", `ingest`'s
"Landed-hash probe (the resume seam)" and `web-ui-reports`' "Missing
attachments follow the registry" — each cut whole from its delta at
`8c584ab9` (the rev the round 1 record reviewed) by the lane's assembler
(`build-deltas.py --pred-root … --pred-rev …`). Per that record: the two
deltas are written at the rebase onto the landed predecessor (the base lacks
the web-ui-reports letter until then; a MODIFIED of an absent requirement
does not validate). Precisely, at this tip: `openspec validate --strict`
passes such a file structurally; the ARCHIVE is what refuses it (its apply
step: "MODIFIED failed for header … not found"), so all three are re-derived
from the predecessor's archived letter before the archive step.

## 1. The storage capability and the format (design §3, §5)

- [x] 1.1 `internal/storage`: the optional capability `Stored`
  (`PutStored`, `GetRange`) on `FS` and `S3` (a `GetObject` with
  `Range: bytes=off-last`; a 416 and a `NoSuchKey` both answer
  `storage.ErrNotFound`), forwarded by `Compressed` (never re-framed) and
  `MeteredStore` (counted `put`, `get_range`); the resolver that walks
  `Unwrap()` as `AsFS` does; the fallback over a plain `Storage`. The
  package comment's layout gains the `packs/` line and marks the
  `quarantine/` line as written by earlier builds. Evidence: P1 with M1;
  the conformance suite's ranged block. DONE (lane leg 1, at the base
  `2264d67b`): `stored.go` (the capability, `FS`/`S3`, `Compressed`'s and
  `MeteredStore`'s forwarding, `AsStored`/`StoredOr`, the fallback), the
  layout comment, the suite's ranged block (`runStoredConformance`, one
  Put and four GetRange). Evidence: P1 green (`100-storage-p1.log`), P1
  red at the base (`101-storage-p1-red-at-base.log`), M1 red and restored
  (`mutants/M1-putstored-through-framing-put.log`), the metered counts
  (`105-obs-metered-stored.log`).
- [x] 1.2 `internal/storage/pack.go`: the frame (encode on the prepare
  pool with a one-goroutine encoder, decode with a size cap and a hash
  check, the whole-pack walk), the magic and the version error.
  Evidence: P2 with M2, M3. DONE (lane leg 1): `pack.go`. Evidence: P2
  green (`102-storage-p2.log`), red at the base
  (`103-storage-p2-red-at-base.log`), M2 and M3 red and restored
  (`mutants/M2-size-cap-removed.log`, `mutants/M3-hash-check-skipped.log`).
- [x] 1.3 The Garage leg in `s3_garage_test.go`: the ranged block (206,
  `ErrNotFound` past the end) and the fixture's object count by listing;
  the request count through the counting proxy the predecessor adds
  there, or the leg's own. Evidence: P14 with M4, where docker answers.
  Never skipped as optional: Garage's Range support is verified here alone
  (the round 1 record's Q7); where docker does not answer, the leg runs on
  the first machine that has it, before the landing. DONE (leg 1 the
  ranged block, leg 2 the count): the ranged block on a real Garage —
  `PUT 200, GET 200, GET 206 x4, GET 416, GET 404`, no HEAD
  (`104-storage-p14-garage.log`); a range straddling the end is Garage's
  clamped 206 (a short body, the same miss). The fixture of P3 through
  the real service over a real Garage: 53 objects by listing (49 packs,
  4 blobs), 53 PUT requests, no HEAD, 404 attachment rows, members read
  back by range (`381-storage-p14-garage-count.log`); the record: the
  earlier layout (ceiling 0) 2,404 objects and 2,404 PUTs. M4 red at the
  e2e (`mutants/M4-at-the-e2e-per-file-put-restored.log`). The
  predecessor's P16 and this leg read ONE ledger (the folded proxy:
  status and Range added beside method and key).

## 2. The migration and the index (design §3)

- [x] 2.1 `internal/db/migrations/00067_ingest_batch_packs.sql`: ONE
  portable file (the house's form): `raw_packs`, `raw_pack_members` (the
  member's offset, frame_len, size, encoding), the
  three indexes, `blobs.stored_as` with its CHECK and default `blob`; the
  Down drops them in reverse. The file's comment carries the why. Append
  it to `sqlc.yaml`'s schema list; `dev sqlc` regenerates the models.
  Evidence: the migration up/down cycle in the `internal/db` tests
  (`TestSqlcSchemaListIsTheSQLiteView`, the sqlc diff pin); `dev sqlc`'s
  log. DONE (lane leg 1): `00067_ingest_batch_packs.sql`, `sqlc.yaml`, the
  regenerated models. Evidence: both engines' pins (`120-db-00067.log`,
  `121-db-00067-verbose.log`: the shape, the CHECKs, both cascades,
  Down/Up, Postgres with zero skips), `dev sqlc` (`110-dev-sqlc.log`),
  the sqlc diff pin and the list pin in the same logs. The column the
  design's sketch calls `offset` is `frame_offset` (a keyword in both
  engines); the pack row carries `format_version` so a reader meets an
  unknown version before it spends a request.
- [x] 2.2 The ref grammar, in one place: the pack key builder, the pack
  ref builder (`{pack key}/{hash}`), a strict `IsPackRef` (seven segments:
  `p`, `l`, `packs`, the `.tpk` id, 64 lowercase hex) next to
  `ingest.IsBlobKey`, and the member lookup by `(pack key, hash)` and by
  hash. Evidence: unit cells for the grammar, including a raw key whose
  name contains `packs/` (never a pack ref). DONE (lane leg 1): the
  grammar in `helpers.go` beside `IsBlobKey`; the lookups in
  `ingest/packs.go`. Evidence: `130-ingest-pack-grammar.log`.

## 3. The write path (design §4)

- [x] 3.1 The ceiling: `limits.pack_ceiling_kb` in `internal/config` (the
  limits block, the file schema, the manager, env
  `TESTORAMA_PACK_CEILING_KB`, default 64, 0 off), plumbed to
  `ingest.Options` as bytes, live as `MaxBatchFilesFn` is (the two
  construction sites: `internal/commands/full/serve.go`,
  `cmd/testorama-srv/serve.go`). Evidence: the config schema and file tests;
  the schema's generated reference. DONE (lane leg 1): the knob through
  every layer (`envKeys`, `envKeyPath`, the env export included), the two
  golden artifacts regenerated by `just config-schema`, `ingest.Options`
  (`PackCeiling`, `PackCeilingFn`) and the two construction sites.
  Evidence: `141-config-pack-ceiling.log`, `140-config-schema-golden.log`,
  `131-ingest-pack-ceiling-option.log`.
- [x] 3.2 `ingest.Service.commitBatch`: `writePack` replaces
  `stageRawFiles` (the staged files whose bytes are stored and below the
  ceiling are members, one per distinct hash; frames on the prepare pool;
  one `PutStored`; the returned hash and size); the `raw_packs` and
  `raw_pack_members` rows inserted with the `upload_batches` row; the
  registry rows carry the pack ref; a member's `stagedFile.key` is the
  ref; an empty member list writes no pack and no row; a transaction that
  fails for good after a landed PUT deletes the pack before answering.
  The above-ceiling files' puts and the pack PUT share the prepare pool's
  wall, never PUT-then-pack serially (the writer-hold law; the code review
  checks it). Evidence: P3 (M4, M5), P4 (M6), P5 (M7, M8), P7 (M11).
  DONE (leg 2): `writePack` in `ingest/packs.go` (the frames beside the
  above-ceiling puts on the prepare pool, one `PutStored`), the staging
  loop's three arms deciding membership where the key is decided, the
  pack rows with the batch row, the compensation after a failure for
  good (`commitBatchRetryBusy`). Evidence: P3 (`330-ingest-p3-p7.log`;
  M4, M5), P4 (M6), P5 (M7, M8), P7 (M11); the mutants under the lane's
  logs.
- [x] 3.3 Parse failures and the closed run: `quarantineStore` writes no
  object (the event's `quarantineKey` is the member's ref);
  `quarantineAll` and `recordQuarantineBatch` write one pack before their
  rows. Evidence: P6's last clause; the re-cut quarantine cells (task 10).
  DONE (leg 2): `quarantineEvent` writes no object (the event's key is the
  member's ref); `quarantineBatch` is one transaction for a closed run
  (the batch id first, one pack before the rows, above-ceiling files
  under the raw key law at their next version). Evidence: P6's last
  clause and the event's key (`330-ingest-p3-p7.log`); the re-cut
  quarantine cells (`362-server-recut.log`).
- [x] 3.4 `attachmentFromRegistry` answers the row's shape (a locator, or
  the legacy key read) through the reader seam of task 5.1. Evidence:
  `resume_attachment_test.go`, `raw_dedupe_test.go` green.

## 4. Attachments and run artifacts (design §7)

  DONE (leg 2): the read-back answers the row's ref and opens through the
  seam (`blobstore.OpenRef`). Evidence: `resume_attachment_test.go` and
  `raw_dedupe_test.go` green in the ingest package's whole run
  (`501-whole-packages-of-the-zone.log`).
- [x] 4.1 `storeAttachments` and `commitAttachmentChunk`: a small
  attachment's link carries the member's ref and issues no storage
  request; a large one goes through the door as before; a sibling statement
  beside `blobledger.Ref` (its signature unchanged: the three callers
  outside the zone do not move) carries the row's `stored_as`. Evidence: P6
  (M9, M10).
  DONE (leg 2): a link carries its address (`attStage.ref`); the door is
  asked only for the blob plane's hashes; `blobledger.RefPacked` beside
  `Ref` (its signature unchanged). Evidence: P6 (`330-ingest-p3-p7.log`),
  M9 red, P10 (`317-blobledger-p10.log`; M10).
- [x] 4.2 `insertRunArtifactsTx`, `resolveRunArtifacts` and
  `fillRunArtifactBlob`: an entry whose bytes are a member names it, no
  blob write; `RunArtifactBody` opens by the row's shape. Evidence: the
  run-artifact cells in `internal/ingest`, plus the storage delta's
  scenario "A small ingested globals attachment is a pack member".
  DONE (leg 2): an entry whose bytes are a member names it (no door
  item, `RefPacked` through `bumpBlobLedger`); `RunArtifactBody` opens by
  the row's shape. Evidence: the run-artifact cells in the ingest
  package's whole run (`501-whole-packages-of-the-zone.log`).
- [x] 4.3 The `attachment.stored` event's `dedup` flag for a packed member
  is the ledger's verdict. Evidence: a cell with a hash new to the org
  and one already registered.

## 5. The read path: every reader of a DB-sourced ref (design §5)

  DONE (leg 2): the in-transaction ledger probe for a packed link.
  Evidence: `TestP6EventDedupFlagForAPackedMember`
  (`372-ingest-p6-dedup.log`).
- [x] 5.1 One dispatch seam (the pack reader: `IsPackRef`, the member row,
  one `GetRange`, the frame verified) used by `server.handleFiles` and
  `serveFileBytes` (one shared open; the serving headers unchanged),
  `reports.Synthesizer.AttachmentLive` (with `store.attachmentByHash`
  carrying the row's ref), and the offline export's attachment copy.
  Evidence: P8 (first clause), P13's first clause; `AttachmentLive`
  unchanged for blob refs.
  DONE (leg 2): the seam is the server's store — the verifying Reader's
  `Get` dispatches a pack ref (`blobstore/packreader.go`: the index row,
  ONE `GetRange`, the frame verified whole; `OpenRef` for readers outside
  that store); the Synthesizer reads through it; the offline export wraps
  its store with it. Evidence: P8 (`340-blobstore-p8.log`), P13's first
  clause (`380-server-p13.log`), the export cell
  (`385-offline-packed-export.log`; a witness mutant red).
- [x] 5.2 The test helper `assertRegistryBytesMatch` and its kin open a
  row's ref by its shape. Evidence: the server spec scenarios green.

## 6. The failure path (design §6)

  DONE (leg 2): the helper already opens a row's ref through the server's
  store, which is the seam — unchanged and green; the server spec
  scenarios in the package's whole run (`502-server-whole.log`).
- [x] 6.1 The reader answers `ErrNotFound` on a missing pack, a range the
  object's size does not contain and a frame that fails verification,
  flags `raw_packs.missing_at` once between clears and logs one WARN; a ref
  whose member row the index no longer carries (a purged member) answers
  not-found and flags nothing (its pack is whole); an unknown version
  errors and flags nothing; other errors flag nothing. Evidence: P8 (M12,
  M13); the storage delta's scenario "A purged member flags nothing".
  DONE (leg 2): `readPackMember`'s failure path and `FlagPackMissing`
  (once between two clears, one WARN naming the pack, its testRun and the
  operation). Evidence: P8's six cells (`340-blobstore-p8.log`; M12, M13
  red).
- [x] 6.2 The consumers: report synthesis misses a live attachment of a
  flagged pack and every tombstoned packed attachment (one probe per
  distinct pack); the memo's stamp carries the run's flagged-pack set (one
  probe per distinct pack), as it carries the flagged ledger set;
  `LandedHashes` omits a hash landed only in flagged packs; the staging
  loop's two linked arms keep their noop and mark a hash whose live row
  names a member of a flagged pack, and `storeAttachments` adds a repair
  job for it (the door writes the object; the landing repoints); a flagged
  pack is not read again; a landing of the hash through the door repoints
  the live references that name the flagged member, in the landing's
  transaction — the live attachments and run-artifacts rows;
  registry rows and their noop shadows keep the member's ref. Evidence:
  P9 (M14, M15, M24, M25); the storage delta's scenario "A landing repairs
  and repoints", the ingest delta's "A hash landed only in a flagged pack is
  not landed", the web-ui-reports delta's "A packed attachment of a flagged
  pack is missed".

## 7. The boundary with the predecessor (after it lands; design §7)

  DONE (leg 2): the report's truth table gains the two pack rules and its
  stamp the flagged-pack set; `LandedHashes` omits a hash landed only in
  flagged packs; `attachmentsLinkedTx` marks a live row on a flagged pack
  (the repair job through the door); the landing repoints the live rows
  (`Door.repoint`). Evidence: P9 (`370-ingest-p9.log`; M14, M15, M24,
  M25 red).
- [x] 7.1 `internal/blobledger`: a sibling statement beside `Ref` (which
  keeps its signature) carries `stored_as` (writes `pack` only when it
  creates the row; never changes an existing row);
  `Landed` sets `blob`; `Reconcile`'s insert carries `pack` when every
  live reference of the hash is pack-shaped; `Registered` (the door's
  predicate, `internal/blobstore`) requires `stored_as = 'blob'`; the
  sweep's verify phase nominates `blob` rows only. `TestBlobLedgerSingleOwner`
  stays green. Evidence: P10 (M16, M17); P15 of the predecessor still
  green.
  DONE (leg 2): `RefPacked`, `Landed` sets `blob` (a pack row is always a
  target), `Standing.StoredAs` and `Registered()` for a blob row only,
  the reconcile's insert choosing by the refs' shape, the sweep's verify
  nominating blob rows. Evidence: P10 (`317-blobledger-p10.log`; M16, M17
  red), the predecessor's pins in the packages' whole runs
  (`501-whole-packages-of-the-zone.log`).
- [x] 7.2 The carried letters at the rebase (the preamble's second
  paragraph): the three predecessor letters this change carries MODIFIED are
  re-derived from the predecessor's ARCHIVED letter by the lane's assembler
  (`build-deltas.py --root <clone> --pred-root <main> --pred-rev <landed>`);
  its `--check --root` rc 0 and `openspec validate
  add-ingest-batch-packs --strict` green at the rebased tip.

## 8. Retention and deletion (design §8)

  DONE (leg 2): the assembler against the landed letters
  (`--base-rev 578e51dc --pred-root . --pred-rev 155f60e2`, the merge
  that carries the predecessor's final delta): rc 0, zero lost words,
  every delta byte for byte its derivation
  (`311-assembler-check-on-landed.log`); `openspec validate --strict`
  green; the archive-apply probe on the landed tree applies cleanly
  (`312-task-7-2-validate-and-archive-probe.log`).
- [x] 8.1 `ops.purgeRaw`: a pack-member row dies without an object delete;
  when a file's rows die and no other registry row, attachments or
  run-artifacts row names its member (a content-deduped twin's noop row
  carries the anchor's key), the member's index row dies too. Evidence:
  P11's clause with M26; the storage delta's scenarios "A purged file
  leaves nothing that names it" and "A content-deduped twin keeps the
  member".
  DONE (leg 2): a pack ref skips the object delete; `releaseUnheldMembers`
  after a run's files. Evidence: P11's clauses (`374-ops-p11-p12.log`;
  M26 red).
- [x] 8.2 The pack phase of the sweep: the holds per member, the delete
  (object, then rows) past the grace window, a failed delete keeping the
  rows; one listing per run with packs of its `packs/` prefix; orphans
  past the grace deleted; an absent object flagged after one confirming
  `Exists`; a flag older than the sweep cleared when the object is back;
  the dry run counts and writes nothing; `GCSummary` gains the pack
  counts. Evidence: P11 (M18, M19), P12 (M20, M21).
  DONE (leg 2): `sweepPacks` in `ops/gc_packs.go` (the holds per member,
  object then rows past the grace, one listing per run with packs,
  orphans, the confirming probe, the clear; the dry run counts);
  `GCSummary` gains six pack counts. Evidence: P11, P12
  (`374-ops-p11-p12.log`; M18, M19, M20, M21 red).
- [x] 8.3 The dying run: when the GC hard-deletes a run's rows, one
  listing of the run's prefix and a delete of everything under it.
  Evidence: P12's last clause.
  DONE (leg 2): `purgeTestRunRows` reads the doomed runs before the delete
  and sweeps each prefix once after (`sweepRunPrefix`, the pack rows with
  their objects). Evidence: P12's last clause (`374-ops-p11-p12.log`).
- [x] 8.4 `server.handleStorageDelete`: a pack goes when no live
  attachment or run-artifact row names a member, stays otherwise; the
  response carries `retained` beside `deleted`; the OpenAPI entry names
  it. Evidence: P13's last clause (M22, M23).

## 9. Docs ship with the change

  DONE (leg 2): `ops.PackHeld` keeps a pack a live attachment or
  run-artifact row names; `retained` beside `deleted`; the OpenAPI
  artifact and its dated twin regenerated through `./devtool openapi`.
  Evidence: P13's last clause (`380-server-p13.log`; M23 red). M22 (the
  isolation bypassed) is `auth.FilesRoute`'s, untouched by this change:
  not runnable inside the zone; the pin asserts the refusal
  (`TestP13ForeignProjectsPackRefRefused`).
- [x] 9.1 `docs-site/docs/self-hosting/database-storage.md`: the layout
  (the `packs/` prefix, what an operator sees under a run), the knob and
  its 0, the manual delete's `retained`, the retention paragraph's one
  sentence on packed bytes leaving with the pack;
  `how-it-works.md`: the batch pack in the ingest section;
  `configuration.md`: the config reference for `limits.pack_ceiling_kb`
  (the page that carries `limits.max_body_mb`);
  `monitoring.md`: the op `get_range` beside `storage_ops_total`'s ops;
  `api/openapi-v1.json`: the manual delete's `retained` (task 8.4).
  Evidence: `dev docs`' gates.

## 10. The cells to re-cut, and the gates

  DONE (leg 2): the layout subsection (packs/, raw/, the quarantine prefix
  of earlier builds, the knob and its 0), the retention bullet on packed
  bytes and the pack flag, how-it-works' pack paragraph, the
  configuration row, monitoring's `retained` and the op list. Evidence:
  the docs build (`510-dev-docs-build.log`).
- [x] 10.1 Re-cut, never deleted: the quarantine-object reads
  (`internal/server/spec_scenarios_test.go`'s quarantine prefix cell,
  `internal/ops/gc_test.go`'s orphan-quarantine cell) open the registry
  row's ref; `TestUploadNoopAnchorInvariant` stays green untouched;
  `internal/storage`'s conformance suite gains the ranged block.
  DONE (leg 2): the two quarantine cells open the registry row's ref
  (`362-server-recut.log`); `TestUploadNoopAnchorInvariant` green
  untouched (its packed twin added); `internal/storage`'s conformance
  suite carries the ranged block; `internal/ops/gc_test.go`'s
  orphan-quarantine cell seeds a legacy quarantine key by hand and stays
  the legacy shape's pin, green untouched.
- [x] 10.2 The measure, in `internal/ingest`: the fixture of design §9
  through `IngestBatch` against a counting store over a real fs store:
  53 objects, 53 writes, every file read back by its row. The baseline
  (the earlier layout: one object per file) is logged from `main` for
  the record, not asserted.
  DONE (leg 2): `TestP3TheMeasure` (`330-ingest-p3-p7.log`); the baseline
  logged on Garage (`381-storage-p14-garage-count.log`), not asserted.
- [x] 10.3 `dev build`, then the focused cells of every touched package
  through the compile slot; `dev sqlc`; `dev lint` ONCE, at the end; the
  handoff names the files touched, the pins with their logs, the mutants
  red and restored, and the server started for any cell by its recorded
  pid.
  DONE (leg 2): `dev build` green (`500-devtool-build.log`); the whole
  packages of the zone once, both dialects (the Postgres and Garage legs
  on Docker): storage, obs, blobledger, blobstore, db, ingest, config,
  reports, ops, offline (`501-whole-packages-of-the-zone.log`) and the
  server (`502-server-whole.log`); `dev lint` once — 22 findings, all in
  code this change wrote or touched, fixed, the re-check clean
  (`520-dev-lint.log`, `522-…-2.log`); the docs build cold, `"ok": true`
  after one fix round (a heading my edit had swallowed:
  `542-dev-docs-build.log`, `543-dev-docs-build-after-fix.log`); the
  assembler rc 0 with zero lost words against the landed letters, the
  strict validation green, the vocabulary gate OK, typos at the recorded
  count (`550-spec-gates-final.log`, `551-devtool-typos-final.log`). No
  server left running: every one stopped by its recorded pid. The
  evidence pair: `scripts/packs-evidence-pair.sh`, its shots and manifest
  untracked under `_work/shots/add-ingest-batch-packs/`.

## 11. The fix round (the code review's D1 and F1, the UI read's F1; Q1, Q4 and Q5 by the master's calls)

- [x] 11.1 D1 (the compensation missed "the pack PUT landed, a sibling
  above-ceiling PUT failed"): `writePack` answers the landed pack BESIDE
  a sibling's error (never beside its own); `commitBatch` names the landed
  pack before the error is read, so the retry wrapper's one discard
  reaches it; `quarantineBatch` discards it on the sibling's error. The
  exact shape, not the reviewer's (a): only a LANDED pack is deleted (a
  write that never landed issues no Delete and no WARN). P5 gains two
  cells: the open run's batch and a closed run's rejected batch — nothing
  commits, no object survives unnamed, exactly one delete — with the
  race inside `writePack` pinned to the one order (the pack lands, then
  the sibling fails). Evidence: `702-p5-cells-after-d1-race-pinned.log`
  green; red at the tip's writer (`mutants/D1-at-tip.log`); M28, M29, M30
  and M8r red at their clauses (`mutants/M28-…`, `M29-…`, `M30-…`,
  `M8r-…`).
  DONE (fix round).
- [x] 11.2 The code review's F1 (`TestP9FlaggedPackIsMissedAndRepaired`'s
  dead statement and overstated comment): the exact patch, the anchor
  once on disk. DONE (fix round).
- [x] 11.3 The UI read's F1 (design §13): the exact replacement. Applied;
  it takes the design to 405 lines against the assembler's cap of 400
  (A4) — the one unreconciled item, carried to the master with its
  numbers (the fold alone outgrows the headroom: 11 lines for 4).
- [x] 11.4 Q4: `releaseUnheldMembers` reads the run's packs first and
  returns before the three hold scans when it holds none. No behaviour
  change: the package's cells green (`710-ops-cells-after-q4.log`).
- [x] 11.5 Q5: the two pack rules of the truth table pinned in
  `internal/reports`'s own files on both engines, on the writer's own
  rows (`TestP9PackRulesTruthTable`, its Postgres twin). M14 and M15 red
  there on both engines (`711-reports-pack-rules.log`,
  `mutants/M14r-…-in-reports`, `M15r-…-in-reports`).
- [x] 11.6 Q1 LEFT, by the master's "else": the comparison is the one the
  reviewer describes, but no mutant is honestly red on it — a lying
  declared size is refused today as a frame failure after the decode,
  which the reader answers not-found and one flag, exactly the
  pre-decode answer; the declaration never drives an allocation (the
  decode is bounded by the decoder's cap, and a matching declaration
  still decodes up to it). Measured: `720-q1-scratch-declared-size.log`.
- [x] 11.7 The gates at the fix round's tip: the whole packages of the
  zone (`740-whole-packages-of-the-zone.log`), the Garage leg's count,
  53 objects and 53 PUTs, unchanged (`741-storage-p14-garage-count.log`),
  `dev lint` once, 0 issues (`750-dev-lint.log`), the strict validation,
  the vocabulary gate, typos and the assembler
  (`760-spec-gates-final.log`: the assembler red on the design's line
  count alone, 11.3).

## 12. The landing read's fix round (the two red cells on the packed tree; the master's ruling)

- [x] 12.1 THE LAZY CELLS' FIXTURE ABOVE THE CEILING (the cure (a)):
  `MISSED_TRACE_ZIP` gains ONE stored padding entry (`padding.bin`, a run
  of one character, `MISSED_TRACE_PADDING_BYTES` = 72 KiB; the zip lands
  at about 74 KB), so under the default world (64 KiB,
  `limits.pack_ceiling_kb`; the journey recipe sets no ceiling) the trace
  keeps its own blob object — the standalone file `pruneTraceBlob` moves
  away — and the fix's staging works as it stands; `stageRemovedTraceFixture`
  pins the size against the knob at its top (a later ceiling change reds
  there naming it and the remedy) and, on a kept world, the listing's
  size (a fixture made before the ceiling carries another hash: `just
  journey-clean`). The cells' assertions are the landed law's, untouched.
  DONE: the two cells green on every fresh world (`923-…`, `926-…`) and
  on every kept one (`924-…`, `927-…`: repaired and pruned again).
- [x] 12.2 THE PACKED ATTACHMENT's OWN TRUTH (the cure (b)): a new cell,
  `trace-blocked-notice-tombstone`, and its fixture `journey-trace#3` in
  the dedicated project `journey-trace-pack` (the ceiling that tombstones
  it is per project). THE DOOR, found: no attachment delete route exists;
  the ladder's TTL branch needs a day (`purge_after` is positive) and its
  delete-intent branch the seven-day grace (`DefaultGCGraceDays`, not
  configurable); the QUOTA job is the ladder's own verb a fresh fixture
  can reach — `projects/journey-trace-pack.yaml` in the journey config
  dir (`storage.quota_bytes: 1`) and `admin job run quota`, age-blind,
  oldest-first, the tombstone statement and the ledger's hand-back in one
  transaction (`ops.quotaWalkAttachments`); raw bytes never count toward a
  project's usage (`ProjectUsage`), so the run, its results and its raw
  stay. The staging: the trace read back PACKED (no blob file for its
  hash; one pack object under `p/<project>/l/<run>/packs/` carrying
  `TPK1`; the reader `storedPackPaths` — only blob keys fan out per org,
  every other key maps 1:1 from the store's root), the listing read
  BEFORE the door (present; the read builds the memoized snapshot), the
  ceiling file, the door (exit 0, `sweep_refused` false, the pass counting
  the row), the listing AFTER (missed), no read of the bytes and no gc run
  between; then the mount's vendored row (missed, download disabled). No
  door un-tombstones: on a kept world the tombstone stands and the cell
  re-asserts it, its fresh-world legs named in its log.
  DONE: green on every fresh world and kept one (the logs of 12.1 and
  `926-…`); M15 (the tombstone rule's packs clause removed) and M31 red at
  the listing after the door on the journey (`mutants/M15-journey.log`,
  `mutants/M31-journey.log`, each restored byte for byte).
- [x] 12.3 THE FINDING beyond the brief (ruling 8's "at once"): the memo's
  stamp (`reports.store.attStamp`: the attachments' count and newest
  `stored_at`, the flagged set, the flagged-pack set) moved on no
  tombstone, and the API's listing reads the memoized `SnapshotFor` — so a
  run viewed before the ladder ran kept "present" until the stamp next
  moved. The cell's before-leg found it; P9 gained the memo leg
  (`TestP9PackRulesTruthTable`, both engines: red at the tip
  `900-p9-memo-leg-red-at-tip.log`, green after `901-…`); the stamp
  carries the run's tombstones (their count and the newest `deleted_at`,
  folded into `flags`); M31 (the input dropped) red on both engines
  (`mutants/M31-tombstones-dropped-from-the-stamp.log`). The
  `web-ui-reports` letter gains the clause and the scenario "The memo
  follows the tombstone"; the predecessor's PRUNED-BLOB CAVEAT (the sweep
  dropping a ledger row after caching) stands as it was, named.
- [x] 12.4 EVERY OTHER JOURNEY CELL (the cure (c)): `web/tests/journey` and
  `web/scripts` grepped for `storedBlobPaths`, `org_*/blobs/`, `.journey/
  data`: only this file reads the store's files by path (the fix's
  `storedBlobPaths`, the new `storedPackPaths`); the other files' `.journey/`
  reads are the plugin cells' `plugins/` and `conf/plugins.yaml`, the
  seed's scratch and the captures — they stand. The standing fixture's
  three small attachments are pack members now; the cells that read them
  walk the mount's own doors (`data/attachments/{hash}` through the pack
  reader): the five standing cells green on every fresh world.
- [x] 12.5 THE EVIDENCE (the twice-green law): the journey file WHOLE on a
  fresh world — `926-journey-whole-fresh-4.log`, 8 of 8 — and the changed
  cells AGAIN on the kept worlds — `924-…` (with the house-laws cell) and
  `927-…`, green. The earlier fresh runs: `921-…` (the new cell red at my
  first pack-path reader, `org_*/p/…` — the layout is `p/…` at the root;
  fixed), `923-…` (7 of 8: the house-laws cell's motion timing, 120 ms
  against `< 115` under the box's load — green in `924-…` and `926-…`; the
  cell touches none of this round's fixtures, and the change moves no
  pixel). The server: `just _journey-serve` on port 8896, no compile slot
  (`GOFLAGS=-p=4 GOMAXPROCS=4`), the SPA built by the recipe's own steps
  (`910-web-build.log`), stopped by its recorded pid (`928-journey-stop.log`).
- [x] 12.6 THE GATES at the landing read's fix round tip (HEAD 5c60b542,
  the merged tree; the lane died on the provider's pool mid-gate, the
  continuation closed them): the whole `internal/reports` package
  (`941-reports-whole.log`, ok); the Garage leg with its object count —
  the earlier layout (ceiling 0) 2404 objects and 2404 PUTs, the packs 53
  objects and 53 PUTs, unchanged
  (`940-storage-p14-garage-count.log`, its `-v` twin's record line); the
  whole zone packages once — storage, obs, blobledger, blobstore, db,
  ingest, config, reports, ops, offline, all ok
  (`942-whole-packages-of-the-zone.log`) — and the server, the one the
  lane's death cut, rerun whole (`943-server-whole.log`, ok 922 s; the
  merge brought the pins' two server test files in, so the package was
  owed afresh); `dev lint` once, 0 issues (`944-dev-lint.log`); the
  strict validation (the change valid), the assembler (rc 0: 93 checks
  ok, lost words 0, gained outside the declared spans 0, the design at
  400 lines, the cap), the vocabulary gate (`951-spec-gates-final.log:
  OK, 3390 files walked) and typos, 2 findings at the recorded count,
  both pre-existing outside the zone (`952-devtool-typos.log`). No server left running: the journey's
  stopped by its recorded pid (12.5), and no stray process of this lane
  under the clone (the sweep at the continuation's start).
