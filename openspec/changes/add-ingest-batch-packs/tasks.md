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

- [ ] 1.1 `internal/storage`: the optional capability `Stored`
  (`PutStored`, `GetRange`) on `FS` and `S3` (a `GetObject` with
  `Range: bytes=off-last`; a 416 and a `NoSuchKey` both answer
  `storage.ErrNotFound`), forwarded by `Compressed` (never re-framed) and
  `MeteredStore` (counted `put`, `get_range`); the resolver that walks
  `Unwrap()` as `AsFS` does; the fallback over a plain `Storage`. The
  package comment's layout gains the `packs/` line and marks the
  `quarantine/` line as written by earlier builds. Evidence: P1 with M1;
  the conformance suite's ranged block.
- [ ] 1.2 `internal/storage/pack.go`: the frame (encode on the prepare
  pool with a one-goroutine encoder, decode with a size cap and a hash
  check, the whole-pack walk), the magic and the version error.
  Evidence: P2 with M2, M3.
- [ ] 1.3 The Garage leg in `s3_garage_test.go`: the ranged block (206,
  `ErrNotFound` past the end) and the fixture's object count by listing;
  the request count through the counting proxy the predecessor adds
  there, or the leg's own. Evidence: P14 with M4, where docker answers.
  Never skipped as optional: Garage's Range support is verified here alone
  (the round 1 record's Q7); where docker does not answer, the leg runs on
  the first machine that has it, before the landing.

## 2. The migration and the index (design §3)

- [ ] 2.1 `internal/db/migrations/00067_ingest_batch_packs.sql`: ONE
  portable file (the house's form): `raw_packs`, `raw_pack_members` (the
  member's offset, frame_len, size, encoding), the
  three indexes, `blobs.stored_as` with its CHECK and default `blob`; the
  Down drops them in reverse. The file's comment carries the why. Append
  it to `sqlc.yaml`'s schema list; `dev sqlc` regenerates the models.
  Evidence: the migration up/down cycle in the `internal/db` tests
  (`TestSqlcSchemaListIsTheSQLiteView`, the sqlc diff pin); `dev sqlc`'s
  log.
- [ ] 2.2 The ref grammar, in one place: the pack key builder, the pack
  ref builder (`{pack key}/{hash}`), a strict `IsPackRef` (seven segments:
  `p`, `l`, `packs`, the `.tpk` id, 64 lowercase hex) next to
  `ingest.IsBlobKey`, and the member lookup by `(pack key, hash)` and by
  hash. Evidence: unit cells for the grammar, including a raw key whose
  name contains `packs/` (never a pack ref).

## 3. The write path (design §4)

- [ ] 3.1 The ceiling: `limits.pack_ceiling_kb` in `internal/config` (the
  limits block, the file schema, the manager, env
  `TESTORAMA_PACK_CEILING_KB`, default 64, 0 off), plumbed to
  `ingest.Options` as bytes, live as `MaxBatchFilesFn` is (the two
  construction sites: `internal/commands/full/serve.go`,
  `cmd/testorama-srv/serve.go`). Evidence: the config schema and file tests;
  the schema's generated reference.
- [ ] 3.2 `ingest.Service.commitBatch`: `writePack` replaces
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
- [ ] 3.3 Parse failures and the closed run: `quarantineStore` writes no
  object (the event's `quarantineKey` is the member's ref);
  `quarantineAll` and `recordQuarantineBatch` write one pack before their
  rows. Evidence: P6's last clause; the re-cut quarantine cells (task 10).
- [ ] 3.4 `attachmentFromRegistry` answers the row's shape (a locator, or
  the legacy key read) through the reader seam of task 5.1. Evidence:
  `resume_attachment_test.go`, `raw_dedupe_test.go` green.

## 4. Attachments and run artifacts (design §7)

- [ ] 4.1 `storeAttachments` and `commitAttachmentChunk`: a small
  attachment's link carries the member's ref and issues no storage
  request; a large one goes through the door as before; a sibling statement
  beside `blobledger.Ref` (its signature unchanged: the three callers
  outside the zone do not move) carries the row's `stored_as`. Evidence: P6
  (M9, M10).
- [ ] 4.2 `insertRunArtifactsTx`, `resolveRunArtifacts` and
  `fillRunArtifactBlob`: an entry whose bytes are a member names it, no
  blob write; `RunArtifactBody` opens by the row's shape. Evidence: the
  run-artifact cells in `internal/ingest`, plus the storage delta's
  scenario "A small ingested globals attachment is a pack member".
- [ ] 4.3 The `attachment.stored` event's `dedup` flag for a packed member
  is the ledger's verdict. Evidence: a cell with a hash new to the org
  and one already registered.

## 5. The read path: every reader of a DB-sourced ref (design §5)

- [ ] 5.1 One dispatch seam (the pack reader: `IsPackRef`, the member row,
  one `GetRange`, the frame verified) used by `server.handleFiles` and
  `serveFileBytes` (one shared open; the serving headers unchanged),
  `reports.Synthesizer.AttachmentLive` (with `store.attachmentByHash`
  carrying the row's ref), and the offline export's attachment copy.
  Evidence: P8 (first clause), P13's first clause; `AttachmentLive`
  unchanged for blob refs.
- [ ] 5.2 The test helper `assertRegistryBytesMatch` and its kin open a
  row's ref by its shape. Evidence: the server spec scenarios green.

## 6. The failure path (design §6)

- [ ] 6.1 The reader answers `ErrNotFound` on a missing pack, a range the
  object's size does not contain and a frame that fails verification,
  flags `raw_packs.missing_at` once between clears and logs one WARN; a ref
  whose member row the index no longer carries (a purged member) answers
  not-found and flags nothing (its pack is whole); an unknown version
  errors and flags nothing; other errors flag nothing. Evidence: P8 (M12,
  M13); the storage delta's scenario "A purged member flags nothing".
- [ ] 6.2 The consumers: report synthesis misses a live attachment of a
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

- [ ] 7.1 `internal/blobledger`: a sibling statement beside `Ref` (which
  keeps its signature) carries `stored_as` (writes `pack` only when it
  creates the row; never changes an existing row);
  `Landed` sets `blob`; `Reconcile`'s insert carries `pack` when every
  live reference of the hash is pack-shaped; `Registered` (the door's
  predicate, `internal/blobstore`) requires `stored_as = 'blob'`; the
  sweep's verify phase nominates `blob` rows only. `TestBlobLedgerSingleOwner`
  stays green. Evidence: P10 (M16, M17); P15 of the predecessor still
  green.
- [ ] 7.2 The carried letters at the rebase (the preamble's second
  paragraph): the three predecessor letters this change carries MODIFIED are
  re-derived from the predecessor's ARCHIVED letter by the lane's assembler
  (`build-deltas.py --root <clone> --pred-root <main> --pred-rev <landed>`);
  its `--check --root` rc 0 and `openspec validate
  add-ingest-batch-packs --strict` green at the rebased tip.

## 8. Retention and deletion (design §8)

- [ ] 8.1 `ops.purgeRaw`: a pack-member row dies without an object delete;
  when a file's rows die and no other registry row, attachments or
  run-artifacts row names its member (a content-deduped twin's noop row
  carries the anchor's key), the member's index row dies too. Evidence:
  P11's clause with M26; the storage delta's scenarios "A purged file
  leaves nothing that names it" and "A content-deduped twin keeps the
  member".
- [ ] 8.2 The pack phase of the sweep: the holds per member, the delete
  (object, then rows) past the grace window, a failed delete keeping the
  rows; one listing per run with packs of its `packs/` prefix; orphans
  past the grace deleted; an absent object flagged after one confirming
  `Exists`; a flag older than the sweep cleared when the object is back;
  the dry run counts and writes nothing; `GCSummary` gains the pack
  counts. Evidence: P11 (M18, M19), P12 (M20, M21).
- [ ] 8.3 The dying run: when the GC hard-deletes a run's rows, one
  listing of the run's prefix and a delete of everything under it.
  Evidence: P12's last clause.
- [ ] 8.4 `server.handleStorageDelete`: a pack goes when no live
  attachment or run-artifact row names a member, stays otherwise; the
  response carries `retained` beside `deleted`; the OpenAPI entry names
  it. Evidence: P13's last clause (M22, M23).

## 9. Docs ship with the change

- [ ] 9.1 `docs-site/docs/self-hosting/database-storage.md`: the layout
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

- [ ] 10.1 Re-cut, never deleted: the quarantine-object reads
  (`internal/server/spec_scenarios_test.go`'s quarantine prefix cell,
  `internal/ops/gc_test.go`'s orphan-quarantine cell) open the registry
  row's ref; `TestUploadNoopAnchorInvariant` stays green untouched;
  `internal/storage`'s conformance suite gains the ranged block.
- [ ] 10.2 The measure, in `internal/ingest`: the fixture of design §9
  through `IngestBatch` against a counting store over a real fs store:
  53 objects, 53 writes, every file read back by its row. The baseline
  (the earlier layout: one object per file) is logged from `main` for
  the record, not asserted.
- [ ] 10.3 `dev build`, then the focused cells of every touched package
  through the compile slot; `dev sqlc`; `dev lint` ONCE, at the end; the
  handoff names the files touched, the pins with their logs, the mutants
  red and restored, and the server started for any cell by its recorded
  pid.
