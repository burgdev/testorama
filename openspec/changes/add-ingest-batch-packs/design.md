# Design: add-ingest-batch-packs

The spec lane's design. Symbols, never line numbers. The rulings are gathered in
§10, each with its why; the pins and their mutants in §9.

## 1. The readers: who needs raw bytes after the parse

| reader | what it needs | when |
|---|---|---|
| `ingest.Service.attachmentFromRegistry` (from `storeAttachments` pass 1 and `resolveRunArtifacts`) | the bytes of an orphan attachment-class file that landed raw in an EARLIER batch, by `upload_files.storage_key` | to link the row and sniff the mime; after the link the raw copy is never read again |
| `reports.Synthesizer.AttachmentLive`, `server.handleFiles` and `serveFileBytes`, `ingest.RunArtifactBody`, the offline export | attachment bytes by the row's `ref` (never a raw key) | every view and download |
| `ops.purgeRaw`, `server.handleStorageDelete` | the key, to delete | the sweep, the operator |

Nothing else reads the raw plane: no re-parse command exists, the standing rebuild
requirement has no command in the tree, `importfmt` reads results directories, the
repair lanes read the DB. A raw copy is an ANCHOR (the source-of-truth law) that
one flow ever reads: it stays, whole, and only its cost moves, per batch.

## 2. The shape: the pack, and why not the alternatives (rulings 1, 2)

ONE PACK PER BATCH: every file a batch stages below the ceiling is a member, raw
members and attachment members together; a file at or above the ceiling keeps its
own object under the earlier key laws.

- "Raw only for files the parser could not handle" repeals the law that storage is
  the source of truth and the `ingest` letter that re-parse anchors keep their raw
  copies. It saves bytes, which the client's hardware has ("lots of space, few
  IOPS"), and costs the law's reach: a repeal is the owner's ruling, not a side
  effect of a P0.
- A zstd tar is one stream over the archive: no range addresses a member, no
  per-file integrity, 512 bytes of header per 2 KB member, names capped at 255
  bytes where `sanitizeName` accepts 512.
- Bytes in the DB break the package law (the DB is the index), repeat the mirror
  rows `add-storage-v3` removed, and ride the single writer's transaction on
  SQLite (the writer-hold law of `add-ingest-batching`).
- Two packs per batch double the objects for nothing: one holds predicate (§8)
  covers both planes.

## 3. The format, the ceiling and the index (rulings 1, 3, 4)

THE CEILING: `limits.pack_ceiling_kb` (env `TESTORAMA_PACK_CEILING_KB`), default
64 (64 KiB = 65,536 bytes), live like its neighbours in the limits block (the
manager's `Effective()` view); 0 turns packing off (every file its own object
under the earlier key laws; earlier packs still read). One knob for raw files and
attachments alike: the client's "size threshold" and the bound on a member's size
are one number. 64 KiB because the ceiling also bounds what dedup loses (§7 writes
a small attachment once per landing batch): at most one member per hash per batch,
for the raw ladder's days.

THE PACK, format version 1, big-endian throughout:

| bytes | field |
|---|---|
| 6 | magic `TPK1\r\n` (the version rides the digit) |
| 4 + 1 | then per member, in declaration order: frame magic `TPKM`; encoding (1 = a zstd frame, 0 = raw bytes) |
| 2 + 8 + 8 + 4 | name length n; original size; stored length (the payload that follows); the file's registry version |
| 32 | sha256 of the ORIGINAL bytes |
| n, then stored length | the file's name (UTF-8, as `sanitizeName` accepted it); the payload: its own zstd frame (RFC 8878 magic) or the raw bytes |

No trailer: every frame carries its own length, so a whole pack walks frame by
frame to EOF without the DB (the rebuild's need) and one member decodes alone (a
ranged read's need). A frame that decodes to more than its declared size fails; a
magic of another version fails loudly and flags nothing. Members are unique by
hash within a pack (one member serves a raw file and the attachment link of the
same bytes); a pack's bytes are deterministic for one member list (each frame from
a one-goroutine encoder), so a busy restart rebuilds the same object under the
same key.

BYTE-EXACT: `storage.Compressed` frames a WHOLE object as one zstd stream, which
no range can enter, so the pack does not go through that framing. A new optional
capability, `storage.Stored`, carries `PutStored(ctx, key, r)` (a byte-exact
write) and `GetRange(ctx, key, offset, length)` (a ranged read). `FS` and `S3`
implement it (`PutStored` is each backend's own `Put`; `GetRange` is a read at an
offset, and a `GetObject` with `Range: bytes=off-last`); `Compressed` and
`MeteredStore` forward both without re-framing and count them (`put`,
`get_range`); a resolver walks `Unwrap()` as `storage.AsFS` does, and a `Storage`
without the capability gets a fallback that writes with `Put` and slices a whole
`Get` in memory (correct on every fake, unused by a real backend). A missing
object and an unsatisfiable range (S3's 416, a short read) both answer
`storage.ErrNotFound` from `GetRange`. Each payload follows the wrapper's own law:
a zstd frame at `TESTORAMA_ZSTD_LEVEL`, or raw when `TESTORAMA_ZSTD=off` or the
skip-list names the media.

THE INDEX, migration `00067_ingest_batch_packs.sql` (portable; after the first
change's `00066`), sketched (the real DDL spells the id columns out):

```sql
CREATE TABLE raw_packs (id TEXT PRIMARY KEY,  -- the upload batch id
    org_id, project_id, testrun_id TEXT NOT NULL, storage_key TEXT NOT NULL UNIQUE,
    sha256 TEXT NOT NULL, size BIGINT NOT NULL, members INTEGER NOT NULL,
    created_at BIGINT NOT NULL, missing_at BIGINT NOT NULL DEFAULT 0);
CREATE TABLE raw_pack_members (pack_id TEXT NOT NULL, hash TEXT NOT NULL,
    offset BIGINT NOT NULL, frame_len INTEGER NOT NULL, size BIGINT NOT NULL,
    -- offset: the frame's first byte; frame_len: the whole frame, header plus payload (the one range a reader asks for); size: the original bytes' length
    encoding TEXT NOT NULL CHECK (encoding IN ('zstd', 'raw')), PRIMARY KEY (pack_id, hash));
ALTER TABLE blobs ADD COLUMN stored_as TEXT NOT NULL DEFAULT 'blob'
    CHECK (stored_as IN ('blob', 'pack'));
```

Three indexes ride along: packs by testrun, the flagged packs (partial, on
`missing_at`), members by hash. The storage key is
`p/{project}/l/{run}/packs/{id}.tpk`; the member row carries no name (it is in the
frame and in the registry row; the owner shape showed what a per-file table
costs).

THE REF: `{pack key}/{sha256hex}`, seven segments. It carries no offset (a future
rewrite moves offsets, never a ref), is servable under `/files/` (`filesRefRe`
admits every `p/{project}/…` ref, `validateFileRef` its segments) and resolves
through the index by primary key. The pack key sits under `packs/`, never under
`raw/`: `rawKey` and `quarantineKey` fix the fifth segment to `raw` or
`quarantine`, so no client-chosen name makes a stored key whose fifth segment is
`packs` (the `IsBlobKey` lesson). An `IsPackRef` classifies a ref; an unadapted
reader that calls `Get` on a pack ref gets the storage miss (no object carries the
hash suffix): it fails closed, never serving other bytes. The noop-anchor
invariant holds: a shadow row copies its anchor's `storage_key` verbatim.

## 4. The write path (rulings 5, 6)

In `commitBatch`, where `stageRawFiles` PUTs today: once the registry loop has
decided every file (noop, deduped, blob-plane, raw), the staged files whose bytes
are stored and whose size is below the ceiling become members, and `writePack`
(the new `stageRawFiles`) builds the frames on the prepare pool and PUTs one
object through `PutStored`. The staging loop changes in one place: a member's
`stagedFile.key` is the pack ref. The `raw_packs` and `raw_pack_members` rows are
inserted with the `upload_batches` row (the pack's id IS the batch id); the
registry rows carry the ref. An empty member list writes nothing and inserts no
pack row. Inside the transaction, because the members are known only after the
registry compare (which needs the write lock), because today's raw puts already
run there, and because a busy restart carries the same batch id and overwrites the
same key with the same bytes; the writer's hold shrinks from the pool's wall over
N puts to one put.

BYTES BEFORE ROWS, as today. A PUT that fails (a cancelled context, a backend
error) fails `commitBatch` before any row: the transaction rolls back, no batch,
registry, index or attachments row exists, and no object is visible (S3's
`PutObject` is atomic; `FS.stage` removes its temp file). A PUT that succeeds
and the batch then fails for good (the busy restarts spent, a cancelled context
before the commit, an above-ceiling sibling's PUT): the service deletes the pack
before it answers, best effort, one `Delete`; a crash in that window leaves an
orphan the sweep takes (§8). The client retries the batch as today; a new batch
id is a new key; the registry compare makes every file of a batch that DID
commit a noop. The timeouts, the retries and the 429 are
`add-storage-backpressure`'s. The attachments pass runs after the commit as
today and, for a small attachment, issues no storage request: the bytes are in
the pack and the row names the member (§7).

PARSE FAILURES: the raw member is the file's bytes; `quarantineStore` writes no
second object; the `ingest.quarantine` event's `quarantineKey` is the member's ref
(a servable path; nothing in the tree reads the old prefix; the cells that read
the quarantine object by its key are re-cut to open the registry row's ref). A
closed run's rejected batch (`quarantineAll`, then `recordQuarantineBatch`) writes
one pack before its rows, the same order (a retry against a closed run is a new
pack, bounded by the ladder: accepted).

## 5. The read path (ruling 7)

Every reader of a DB-sourced ref dispatches on the row's shape through one seam, a
pack reader taking the store, the index lookup and the ref. `IsPackRef` false:
`Get(ref)` as before (a blob key, a legacy raw key). True: the member row by
`(pack key, hash)`, then
one `GetRange` of `[offset, offset + frame_len)`, exactly the frame, verified
(magic, declared lengths against the bytes read, sha256 of the decoded bytes
against the ref's hash), the bytes served. The sites:
`attachmentFromRegistry` (the row at hand carries the ref; the member row resolves
it), the registry-bytes test helper, `AttachmentLive`, `handleFiles` and
`serveFileBytes` (one shared open; `p/{project}/…` refs stay project-isolated by
`auth.FilesRoute`, as every raw ref is today), `RunArtifactBody`, the offline
export. A whole member is read and verified before any byte is served: members are
at most the ceiling.

## 6. The failure path and the hand-off (ruling 8)

A packed read answers `storage.ErrNotFound` when the pack object is missing, when
the range is not inside the object's real size (a 416, a short read: a truncated
or a replaced pack, an index that drifted), or when the frame fails verification.
Every caller's standing miss path then runs: the report's placeholder
(`AttachmentLive` answers not-streamed), the 404s and their guidance, the unlinked
declared ref. In the same step the reader flags the PACK (`raw_packs.missing_at`,
one write between two clears) and logs one WARN naming the pack, its testRun and
the operation. Other errors flow on and flag nothing; an unknown format version is
an error, not a miss.

THE FLAG'S CONSUMERS are the first change's, with its answers, each a delta on its
letter (ingest "Landed-hash probe", web-ui-reports "Missing attachments follow the
registry"): report synthesis misses a live attachment whose row names a member of
a flagged pack (one primary-key probe per distinct pack; the memo's stamp carries
that set) and a tombstoned packed attachment from its tombstone (its bytes cannot
be reclaimed alone); `LandedHashes` does not answer a hash landed only in flagged
packs, so a resuming client re-sends it — and the staging loop's two linked arms
keep their noop and mark a hash whose live row names a member of a flagged pack;
`storeAttachments` adds a repair job for it (the door writes the object; the
landing repoints); a flagged pack is not read again (no request on a known-missing
pack); a repair job or any other landing of the hash through the blob plane's door
writes the object and repoints the live references that name the flagged member to
the landed copy, in the landing's transaction (one bounded update per hash) — the
live attachments and run-artifacts rows; registry rows and their noop shadows keep
the member's ref (raw anchors are served or missed with their pack, and the
noop-anchor invariant is untouched). A pack is immutable and a ref is stable, so
nothing else repoints.

THE HAND-OFF: `fix-storage-trust-registered-blobs` flags a LEDGER ROW when a BLOB
KEY reads back missing or wrong, clears it on a landing, and verifies it from the
sweep's listing. This change flags a PACK ROW when a packed read fails, clears it
in the sweep, and never touches a ledger row: the ledger says a hash is
registered, which stays true of its other copies. That change's verify phase
nominates `blob` rows only (§7): a `pack` row has no object in the `blobs/`
listing to be absent from.

## 7. Attachments and the ledger (rulings 9, 10)

A same-batch-referenced attachment-class file below the ceiling is a member (no
`upload_files` row, as before); at or above it, a blob object through the door. A
late or orphan attachment-class file is a raw member with its registry row; when
its result arrives, the attachments row names the SAME member (no blob write, one
copy). A run-artifact attachment entry whose bytes are the batch's own or an
earlier batch's registry names that member; the API and CLI lanes
(`AddRunArtifact`), tus, comments and space icons are single-object lanes and keep
their blob objects. `commitAttachmentChunk` takes the link's ref; a sibling
statement beside `blobledger.Ref` (signature unchanged) carries the row's
`stored_as`.

DEDUP: within a batch one member serves every link of a hash (the pass's
`contentByHash`). Across batches and runs the bytes are written again as a member
of each landing batch's pack. A reference from run B into run A's pack would
couple their retention and break the manual delete's law that shared attachment
bytes are never deleted with a run; the cost is bounded by the ceiling and is
bytes, not objects. Large attachments keep the ledger's cross-run dedup untouched.

THE LEDGER: `blobs.stored_as` says where the hash's canonical copy lives. `blob`:
an object exists at `{org}/blobs/{hash}` or is trusted to (the first change's
law). `pack`: only pack members exist. `Ref` writes `pack` when it creates the row
for a packed reference and never changes an existing row's value; the door's
`blobledger.Landed` sets `blob`; `Reconcile`'s re-created row carries `pack` when
every live reference of the hash is pack-shaped (a ref under `p/` with a `packs/`
segment: no blob key can match). The event's `dedup` flag for a packed member is
the ledger's verdict, as for a blob write. A `pack` row with no live reference is
dropped by `Reconcile` as any unreferenced row; the blob sweep's mark stays by
hash, so a packed reference keeps a same-hash blob object alive until the ladder
tombstones it (at most one object per hash, on the safe side).

THE BOUNDARY with the first change: its door's REGISTERED (a row, a live refcount,
no missing flag) is true of a `blob` row only; a `pack` row is not registered, so
a blob-plane writer writes the object and the row becomes `blob`, while the packed
references keep serving from their members.

## 8. Retention and deletion (rulings 11, 12)

A HOLD on a pack is a row that names one of its members: an `upload_files` row of
any status, a live attachments row, a live run-artifacts row. Every purge keeps
its letter at the row level and releases only its own rows:

- `purgeRaw`: the per-file decision unchanged. A raw-keyed row deletes its object
  as before; a blob-keyed row spares it as before; a pack-member row just dies.
  When a file's registry rows die and no other registry row, no live attachments
  or run-artifacts row names its member, the member's index row dies with them:
  nothing resolves a purged member, and its bytes leave with the pack.
- the attachments ladder, the quota tiers, delete intent: tombstones and row
  deletes as before; each releases its hold. The delete-intent lane keeps its
  tier-by-tier pass: a packed file's registry row and index row die there, and its
  bytes follow the pack.

THE PACK PHASE of the sweep (after the ladder purge and the blob sweep, under the
same lock): for each pack row of the runs the sweep touched, holds checked per
member (the registry by the run's own scan; attachments and run-artifacts by hash
and ref on their indexes): no hold and older than the grace window (seven days,
the blob sweep's) → `Delete` the object, then the pack and member rows; a failed
delete keeps the rows. Then one listing per run that holds a pack row, of its
`packs/` prefix (paged): an object with no row past the grace window is an orphan
and is deleted; a row whose object is absent is flagged after one confirming
`Exists`; a flag older than the sweep is cleared when the object is back. A
healthy instance spends one listing per run and no probe.

THE DYING RUN: when the GC hard-deletes a run's rows, one listing of
`p/{project}/l/{run}/` and a delete of everything left under it (no blob lives
there). It closes today's row-less raw leak at the run's death and takes any pack
the phases above never saw.

THE MANUAL DELETE (`handleStorageDelete`): the same listing as today; standalone
objects go as before; a pack goes when no live attachment or run-artifact row
names a member, stays otherwise, and the response counts the kept packs as
`retained` beside `deleted`.

NOT HERE: compaction: a member whose bytes a delete-intent purge or the manual
delete wants gone while its pack-mates stay becomes unreachable, not absent, until
`add-pack-compaction` (§12).

## 9. The pins and the mutants

A counting store wraps a real fs store at each seam (puts, ranged reads, whole
gets, deletes and listings counted by method). Every mutant is a byte-recorded
edit, run, logged red, restored.

| pin | what it pins | the mutant that reds it |
|---|---|---|
| P1 `storage` | `PutStored` is byte-exact through `Compressed`; `GetRange` returns exactly the range on fs; a range past the end answers `ErrNotFound`; the fallback slices a plain store correctly | M1 `PutStored` routed through the framing `Put` |
| P2 `storage` | the frame: encode, decode round-trips for zstd, raw and skip-list media; an over-yielding frame, a bad magic and a wrong hash fail; a whole pack walks to EOF without the DB | M2 the size cap removed from the decoder; M3 the hash check skipped |
| P3 `ingest` | THE MEASURE: the fixture below lands 53 objects (49 packs, 4 blobs) with 53 writes, no object per file; every file reads back byte-identical by its row; a pack's bytes are deterministic | M4 a per-file put restored in `writePack`; M5 the per-hash dedupe removed |
| P4 `ingest` | a file at the ceiling is its own object, one below is a member; ceiling 0 stores every file as its own object and reads earlier packs | M6 the comparison off by one (`<=` for `<`) |
| P5 `ingest` | an all-noop re-sent batch writes no pack and no row; a failed pack PUT commits nothing and deletes the pack when it can: a landed pack and a transaction that fails for good, or a landed pack and a failed above-ceiling sibling's PUT (an open run's batch, a closed run's rejected one); a pack that never landed is deleted by nothing; a retry lands once | M7 the empty-pack guard removed; M8 the compensation delete removed; M28 the landed pack dropped beside a sibling's error; M29 the closed run's sibling discard removed; M30 the landed pack's key read only after the error check |
| P6 `ingest` | a small attachment: no blob object, the row names the member, `stored_as` is `pack`; a large one is a blob with `blob`; a late attachment links without a second copy; a parse failure writes one member and no quarantine object | M9 a small attachment sent through the door; M10 `Ref` writing `blob` for a packed row |
| P7 `ingest` | the noop-anchor invariant (`TestUploadNoopAnchorInvariant`) green over pack refs; a run mixing one-per-file and packed batches reads per row | M11 a shadow row re-keyed |
| P8 `storage`+`ingest` | a packed read is one ranged read; a missing pack, a range beyond it and a tampered member answer not-found and flag once; a ref whose member row the index no longer carries answers not-found and flags nothing; a cancelled read flags nothing; an unknown version errors and flags nothing | M12 the flag write removed; M13 the flag written on any error |
| P9 `reports`+`ingest` | `Missing` for a live packed attachment of a flagged pack and for a tombstoned packed one; a healthy packed attachment is not missed; the memo's stamp moves with the run's flagged-pack set (these four pinned in `internal/reports`'s own files on both engines, on the writer's own rows, and in `internal/ingest` end to end); `LandedHashes` omits a hash landed only in flagged packs; a re-sent hash whose live row names a flagged pack's member lands through the door and the live rows repoint, registry rows and noop shadows keeping the member's ref | M14 the pack probe removed; M15 a tombstoned packed row read as present; M24 the linked-to-flagged-pack repair job removed (the re-sent bytes stay unlanded); M25 the repoint removed (the rows keep the pack ref after the landing) |
| P10 `blobledger` | a packed reference creates a `pack` row and never changes a `blob` row; the door's landing sets `blob`; `Reconcile` re-creates `pack` for an all-packed hash; a `pack` row with no reference is dropped | M16 `Landed` not setting `blob`; M17 the reconcile inserting `blob` for a packed hash |
| P11 `ops` | the holds: a pack with a registry row, a live attachment or a live run-artifact survives; a content-deduped twin's noop row keeps the member after the anchor's own rows die; the last hold gone, the sweep past the grace deletes object then rows; a failed delete keeps the rows; a purged file's member row dies when nothing else names it; the dry run writes nothing | M18 the holds check reduced to registry rows; M19 rows deleted before the object; M26 the registry-row hold dropped from the check (the twin's row outlives the member's index row) |
| P12 `ops` | the listing: an orphan past the grace is deleted, inside it is not; an absent object is flagged after one probe; a returned one is cleared; a healthy run costs one listing and no probe; a dying run's prefix is swept in one listing | M20 the confirming probe removed; M21 the grace window ignored |
| P13 `server` | `handleFiles` serves a packed attachment by one ranged read with the standing headers; a foreign project's pack ref is refused as before; the manual delete keeps a pack with a live attachment member and reports `retained` | M22 the project isolation bypassed; M23 a held pack deleted |
| P14 `storage` | the Garage leg (where docker answers): `GetRange` on a real Garage returns the range (206) and `ErrNotFound` past the end; the fixture of P3 listed on the bucket shows 53 objects; the request count reads through the counting proxy `fix-storage-trust-registered-blobs` adds to `s3_garage_test.go`, or the leg's own | M4 again, at the e2e |

THE FIXTURE (P3, P14): 2,000 `*-result.json` of 2 KB, 400 attachments of 8 KB each
referenced by a result of its own batch, 4 attachments of 200 KB, batched 50 files
at a time (49 batches, each holding files below the ceiling), the default ceiling.
Objects: 49 packs + 4 blobs = 53 (the earlier layout: 2,404). Writes: 53. Every
file is read back by its row. At the client's measured 15–19 PUT/s the earlier
layout saturated the NAS for about two and a half minutes per run; 53 writes take
seconds. The HEAD half of the client's test sentence is the first change's P16.

## 10. Rulings (the spec lane's; each with its why)

1. ONE CEILING for raw files and attachments, 64 KiB, 0 off: the client's
   threshold and the member-size bound are one number; 64 bounds the dedup loss
   and keeps every file above it out of a pack, so a lost pack costs small files
   only; a result file is 1–10 KB and an attachment above 64 KiB is mostly
   compressed media the blob plane dedups across runs, so the ceiling packs the
   per-object cost where it bites; 0 is the way back (§3).
2. ONE PACK per batch, both planes in it: the holds predicate covers both; two
   packs double the objects (§2, §8).
3. The pack key under `packs/`, the ref pack plus hash and never an offset: a ref
   no uploaded name can forge (the `IsBlobKey` lesson), stable under a rewrite,
   servable, resolved by primary key (§3).
4. Per-member zstd frames, the object byte-exact: a whole-object frame cannot be
   entered by range; members follow the wrapper's settings (§3).
5. The PUT inside the batch transaction, bytes before rows, compensation after:
   the members are known only after the registry compare, today's raw puts run
   there, and the same batch id on a busy restart overwrites the same key (§4).
6. Parse failures and a closed run's rejection are members: one object per batch
   holds on every path; nothing reads the quarantine prefix (§4).
7. One dispatch seam for every reader of a DB-sourced ref, whole-member verify
   before serve: members are at most the ceiling (§5).
8. The PACK is flagged, never the ledger row: the ledger's word stays true of a
   hash's other copies. The flag's consumers are the first change's plus one
   repoint, and a tombstoned packed attachment is missed from its tombstone: its
   bytes cannot be reclaimed alone (§6).
9. No reference crosses a run's packs: retention couples runs otherwise, and the
   manual delete's law for shared bytes breaks (§7).
10. `stored_as` on the ledger row, and the dedup flag as the ledger's verdict
    for a packed member too: the first change's trust needs to know whether
    an object exists at the blob key; the event keeps one meaning (§7).
11. A pack is retained by its holds, never compacted here; a purged file's
    member row dies with its registry rows: compaction is a second mechanism
    (A16 returns it), and nothing may resolve a purged member (§8).
12. One listing per run with packs and one confirming probe per flagged
    pack; the dying run's prefix swept once: a flat listing of `p/` walks
    every legacy raw object, and an orphan of a batch that never committed
    is otherwise invisible forever (§8).
13. The server packs: every transport funnels through `IngestBatch` with the
    bytes in memory; a client-side pack would be a new protocol and would
    still need this writer for the other lanes.

## 11. Risks and their bounds

- R1 Bytes outlive rows: a packed member's bytes stay until the pack's last hold,
  bounded by the longest ladder rung that touches the pack (failed raw or
  attachments, 180 days by default); an operator who wants bytes gone sooner
  lowers the rungs or waits for compaction (§12).
- R2 A lost pack loses a batch's small files at once: the event that loses a
  batch's N objects today; flagged at the first read; the results are in the DB.
- R3 The writer holds through one PUT of up to the batch's body
  (`limits.max_body_mb`, 100 MiB by default; multipart above the SDK's threshold).
  `add-storage-backpressure`'s write limit must take its slot before the
  transaction opens, never while the writer is held.
- R4 DB growth: one member row (about 110 bytes) per stored file, against the
  per-file object it replaces. The events' `ref` and `quarantineKey` values change
  shape for new rows (pack refs): servable paths, opaque to consumers.

## 12. Returned to the queue (A16)

The proposal's list: `add-pack-compaction` (rewrite without purged members: delete
intent and the manual delete get their bytes back), cross-batch member dedup
within a run (bytes, not objects), the rebuild's pack walk.

## 13. A18: the review owed

No pixel moves: `web/src` is untouched (the empty diff is the proof); no
screen renders the manual delete's response; the report's data files change
only where a packed attachment is missed, which is the standing placeholder.
But ONE reachable condition replaces a state with a state: a testrun past its
attachments TTL, inside the grace window, showed the attachment's bytes on
`main` and shows the standing placeholder here (ruling 8: a tombstoned packed
attachment is missed from its tombstone). The master's Q6 ruling (round 1's
review): that one condition owes the cheap form — the evidence pair
`scripts/packs-evidence-pair.sh` shoots both sides by the one recipe, its
shots and manifest untracked under `_work/shots/add-ingest-batch-packs/`;
the code review is owed alongside it, not instead of it.

## 14. Sequencing, the zone and the migration

Sequenced AFTER `fix-storage-trust-registered-blobs` (a precondition, the tasks'
preamble): its migration is `00066`, this one `00067`. Both changes MODIFY
`storage`'s "Raw bytes persisted": the layout clause and the dedup clause are both
rewritten here, on the predecessor's archived letter (as its ingest "Landed-hash
probe" and web-ui-reports "Missing attachments follow the registry" are, §6). The
zone is the proposal's; the handbook page
(`docs-site/docs/self-hosting/database-storage.md`) gains the layout, the knob and
the manual delete's `retained`, and `how-it-works.md` the pack.
