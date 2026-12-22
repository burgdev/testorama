# Design: fix-storage-trust-registered-blobs

The spec lane's design. Symbols, never line numbers. The rulings are
gathered in §10, each with its why; the pins and their mutants in §8.

## 1. The law as it stands, and what reversing it must keep

`storage.Storage.PutIfAbsent`'s contract gives two whys: (a) "a corrupt
or truncated object under a content-addressed key is repaired by
construction"; (b) "the sweep race is closed by construction". A
reversal must keep a net for each: for (a) a way to DETECT a bad object
and a path that REPAIRS it; for (b) a closure at least as strong as the
re-write was. Both whys are answered lazily (§4, §5); neither is
answered on the upload any more, which is the client's ask.

What makes the reversal sound is the write order (proposal, "What the
code says today"): every ledger row is written in a transaction that
starts AFTER its object's PUT completed, on every writer, and
`blobledger.Reconcile` only re-creates a row for a referrer row that
was itself written after a landing. So a ledger row with a live
reference is a WITNESS that the object's write completed. The two
backends make that write atomic (fs: stage, fsync, rename; S3:
`PutObject`, or a multipart upload completed in one request), so a
landed key never holds a torn object. What the row cannot witness is
what happens to the object afterwards (a lost bucket, a restored
database against an emptied store, the sweep's own residual window,
bitrot): that is the lazy net's share.

## 2. THE HOT PATH's RULE (rulings 1, 2)

ONE DOOR. A new package, `internal/blobstore`, is the registry-aware
write; it imports `storage`, `db` and `blobledger` and nothing imports
it from `storage`. Its write takes the caller's hash (every writer
already computes it over the uncompressed bytes), the uncompressed
size and the content, and answers, per hash, whether the hash was
REGISTERED and the stored size the ledger should carry.

REGISTERED means: a `blobs` row for `(org_id, hash)` exists, its
`refcount` is greater than zero and its `missing_at` is zero. Each
clause earns its place:

- the row exists: the witness of §1;
- `refcount > 0`: a row whose last reference was tombstoned is the only
  state the sweep deletes in (`sweepBlobs` re-checks
  `blobledger.LiveRefs` and drops the row guarded on `refcount = 0`).
  An upload that trusted such a row could skip its write into the
  sweep's window and lose the object (§5). So that hash is written,
  exactly as today;
- `missing_at = 0`: a flagged row is the ledger's own statement that
  the object is gone; the write restores it and the landing clears the
  flag (§4).

THE PROBE. The ledger is asked ONCE per pass for the pass's distinct
hashes (`blobledger.Registered`: one `SELECT` per chunk of 500, the
bounded IN-list law every ingest probe already follows), never per
link. The ingest attachment pass asks before its prepare pool starts;
`insertRunArtifactsTx` asks inside the batch transaction it already
holds (a read on the same transaction).

THE WRITE. Every hash that is not registered lands exactly ONE write:
`Storage.Put` on the bounded pool the pass already runs. No `Exists`
precedes it on any path. On S3 the write is one `PutObject` below the
transfer manager's multipart threshold (16 MiB at the pinned version)
and the multipart requests above it; the SDK's own retryer may resend
a failed request, as today.

CONCURRENT WRITERS. Two writers of one new hash (two batches, two
replicas) both find it unregistered and both write. No lock: content
addressing makes the second write identical bytes over identical
bytes, both backends publish atomically, and a reader never sees a
torn object. The cost is one duplicate write in a rare case; a
per-hash lock would only cover one process and would put a lock on
the hot path to save that one write.

THE LANDING. After a successful `Put` the door runs
`blobledger.Landed`: it clears the hash's flag and records the stored
size when the row's is unknown or the row was flagged (one statement;
it changes nothing for the common new blob whose row the caller's
transaction is about to insert). It runs on the executor the caller
names: the transaction already held where one is held (the batch
transaction of `insertRunArtifactsTx`, whose writer IS the write pool's
one connection, so a second writer there would await itself), the
write pool otherwise. The caller's transaction is unchanged: the
referrer row, then `blobledger.Ref` for a NEW ref row.

THE VERDICT. The door's `existed` IS the ledger's verdict (true for a
registered hash); the `attachment.stored` and tus events' `dedup` flag
reads it. The one visible difference from today's HEAD: an object
present in storage with no live, unflagged ledger row (tombstoned and
awaiting the sweep, an orphan of a crashed write) now reports
`dedup: false`, and a write happens: more truthful, since a write did
happen. Nothing consumes the flag beyond the event payloads.

## 3. THE INTERFACE (ruling 3)

`Storage.PutIfAbsent` is REMOVED, with `S3.PutIfAbsent` (the HEAD and
the unconditional PUT: cause 2 verbatim), `FS.PutIfAbsent` (its own
stat), `Compressed.PutIfAbsent` and `MeteredStore.PutIfAbsent`. The
brief imagined fs keeping a stat-based answer; with every caller at the
door, a backend-level answer would be a second source for a question
the ledger has already answered. No caller remains, so no method
remains; the `var _ Storage` assertions and `TestS3InterfaceConformance`
keep the backends to the smaller interface. The conformance suite
(`runConformance`, against fs and Garage) replaces its rewrite-always
block ("a CORRUPT object ... is repaired") with the write-path pin P1.
The metered store loses `op="put_if_absent"`. The remote-import report
snapshot (`registerReportSnapshot`) keeps no ledger row, so it has
nothing to ask: `Put` once per import, no probe (ruling 9).

## 4. THE LAZY VERIFICATION (rulings 4, 5, 8)

THE FLAG. The ledger gains `missing_at` (migration `00066`: one
`BIGINT NOT NULL DEFAULT 0` column in the house's ADD COLUMN form, and
one partial index `WHERE missing_at > 0` so the report's freshness
check never scans the ledger). Zero means trusted. The flag is the
ONLY record of absence: the ledger never probes for it.

ON A READ. The server wraps its store once (`server.NewWithOptions`,
outside the metered store) in a `blobstore` reader. For a blob key:

- a GET that answers `storage.ErrNotFound` flags the row when it is
  live and unflagged (`blobledger.FlagMissing`: a read of the row,
  then one `UPDATE`, so a storm of misses on one hash costs one write
  between two clears and a miss on an unregistered key costs none). Any
  other error is not evidence and flags nothing. The read's own
  answer is unchanged (`ErrNotFound` flows on);
- the stream is hashed as it is read (sha256 over the bytes the
  wrapper sees, which are the decompressed bytes: the wrapper sits
  outside `Compressed`); at EOF a hash that differs from the key's
  flags the row and logs both hashes at WARN. A read that stops before
  EOF (the client gone, a cancelled context) gives no verdict.

A flagged row is never trusted by a write (§2) and is missed by the
report (§6). The flag is set, never cleared, by a read.

BY THE SWEEP. `RunGC` gains a verify phase after `sweepBlobs`'s
deletes, over the listing the sweep already made (`sweepBlobs` lists
`org/blobs/` per org; the listing is passed on, not taken twice):

- NOMINATE: every live ledger row (`refcount > 0`, the `ix_blobs_live`
  partial index) whose `(org, hash)` is absent from the listing;
- CONFIRM: one `Exists` per nominated row, under the sweep's own
  delete throttle (a lazy probe is never a storm); absent flags the
  row. The confirm is what makes a stale listing harmless: a row first
  registered, or a repair landed, after the listing was taken is
  absent from it and present to the probe, and is not flagged;
- CLEAR: a row flagged BEFORE this sweep started whose `Exists`
  answers present (the object returned: a restored bucket, or a flag
  that lost its race to a repair, §11 R2) is cleared. A flag set
  during this sweep is left alone: the listing is stale for an object
  the sweep itself just deleted;
- DRY RUN (`GCOptions.DryRun`) counts both and writes nothing.

Cost bound: ZERO storage requests on a healthy instance (every live
row is in its listing); at most one `Exists` per row the phase
changes; one streamed read of the live rows. Cadence: the GC job's
(daily, 02:00 by default), so a registered-but-absent blob is flagged
within one interval with no reader at all. The summary
(`GCSummary`, the `job.finished` payload) gains
`blobs_missing_flagged` and `blobs_flag_cleared`.

THE SWEEP's OWN CONFESSION. In `sweepBlobs`, a delete after which
`blobledger.DropRowIfUnreferenced` removed no row while a fresh
`blobledger.LiveRefs` count is above zero (a reference landed between
the re-check and the delete: §5) flags that row in the same step: the
sweep knows it deleted a live object and says so. A drop refused by a
drift-high refcount with no referrer left is not that case.

WHAT REPAIRS. Nothing fabricates or restores bytes: the blob plane
holds the only copy of a deduped attachment. A flag repairs by
UN-TRUSTING: the next landing of the same content, from any writer,
writes the object and `blobledger.Landed` clears the flag; the resume
seam (§6) makes a resuming client re-send a flagged hash. An object
that never returns stays flagged and shows the placeholder, as a swept
blob does today.

## 5. THE SWEEP's RACE, RE-CLOSED (ruling 6)

The standing scenario ("No live blob deletion") has three windows,
named by where the racing upload's reference row lands relative to
the sweep's mark, re-check and delete:

| the ref row lands | today | under trust |
|---|---|---|
| before the mark | marked, never a candidate | the same |
| between mark and re-check | the re-check spares it (`TestGCNoLiveBlobDeletion`) | the same, byte for byte |
| between re-check and delete | the object is deleted under a live ref; the next re-upload of the same content re-wrote it | the row's refcount was 0 until the ref landed, so the racing writer never trusted it and DID write; the sweep's refused row drop flags the row (§4); the next landing or the resume seam repairs, and the report is honest meanwhile |

The third window is as wide as today's; its outcome is now visible
(the flag) and repaired by a defined path, where today it stayed
invisible until a reader hit the missing object and only an unsolicited
re-upload healed it.

## 6. THE REPORT and THE RESUME SEAM (rulings 7, 8)

`Synthesizer.Build` no longer calls `s.blobs.Exists`. `Missing` comes
from the ledger, per attachments row (`store.results` loads the rows;
one left join on the ledger's primary key per row, or the equivalent
in Go, is the implementer's choice):

| the attachments row | the ledger row | `Missing` |
|---|---|---|
| live | flagged | true |
| live | absent or unflagged | false |
| tombstoned | absent (the sweep dropped it with the object) | true |
| tombstoned | present, unflagged (the bytes are alive, kept by another ref or awaiting the sweep) | false |
| tombstoned | flagged | true |

The table reproduces today's visible answer at every state a healthy
instance reaches: a tombstoned attachment stays viewable until its
bytes die, and turns to the placeholder exactly when they do (the
sweep's delete and row drop are one step). `Partial()` and
`synthesis_ok` keep their meaning: some attachment is missing. With
`blobs == nil` (tests) every attachment stays missing, as today. A
storage hiccup is no longer a miss: it is not even a call.

THE MEMO. `SnapshotFor`'s stamp (`etagFor`, fed by `store.attStamp`)
gains the run's flagged set, so a flag set or cleared after a cached
build moves the stamp and the next fetch rebuilds. The check must cost
no join while nothing is flagged (the flagged rows are few: read them
from the partial index, and probe the run's attachments against them
only when that set is not empty). The standing caveat keeps one
residue, no worse than today: a tombstoned reference whose row the
sweep drops after a cached build is not missed in the memo until the
stamp next moves (the status endpoint calls `Build`, as today).

THE LIVE READ. `AttachmentLive` is unchanged: it GETs, and answers
not-streamed on any error, so the URL is honest at the moment of the
read. Through the server's store it also flags (§4).

THE SNAPSHOT. `ReportArtifact` keeps the property and the ownership
check and drops `s.blobs.Exists`; `ArtifactStream`'s open is the
probe. `ErrArtifactStale` answers from a `storage.ErrNotFound`, and
`serveReportArtifact` opens BEFORE every answer that depended on the
probe (the sub-path takeover 404 and the download alike), so the
mount's status, message and guidance are unchanged, at one request per
download and none per page load. The open's other errors answer the
server-error path (the probe-error class today).

THE RESUME SEAM. `LandedHashes`' blob-plane half adds the flag to
"landed": a live attachments row whose ledger row is flagged is NOT a
landing, so a flagged hash is absent from the probe's answer and a
resuming client re-sends its chunk (the result and the attachment
together: the blob-plane path, the door, the write, the landing).

THE LONE RE-SEND of linked bytes keeps its standing answer (a
blob-plane noop: no raw copy, no `upload_files` row) because the
attachments row IS the record and still stands. `attachmentsLinkedTx`
also reports the flag, and a linked-but-flagged hash adds a REPAIR JOB
to the attachment pass: the staged bytes go through the door (the door
writes, since the row is flagged; `blobledger.Landed` clears), with no
referrer row and no event. Un-linking the hash instead would send the
re-send down the raw path: an unreferenced raw copy, a registry row,
and no repair, since the result's declared ref was retired at the
first link and the late-link pass would find nothing to link.

## 7. THE RAW FILES (ruling 10)

Nothing changes. `stageRawFiles` already writes each raw file with
plain `Put`: no HEAD, one PUT. Their dedup is the registry compare per
run (`landed`, noop outcomes); across runs the same bytes are a new
object under a new `rawKey` (the retry-parity law). Their count is the
client's cause 1, `add-ingest-batch-packs`'s; a same-batch-referenced
attachment never reaches the raw plane (`add-storage-v3`).

## 8. THE PINS AND THE MUTANTS

A counting store wraps a real fs store at each seam (the
`timedStorage` shape: `Put`, `Exists`, `Get` counted by method; on fs
an `Exists` is a stat and stands for S3's HEAD). Every mutant is a
byte-recorded edit, run, logged red, restored.

| pin | what it pins | the mutant that reds it |
|---|---|---|
| P1 `storage` | S3: a `Put` on a new key issues one `PUT` and no `HEAD`; a `Get` one `GET`; counted at the HTTP boundary | M1 a `HeadObject` restored on a write path |
| P2 `storage` | no method named `PutIfAbsent` is declared under `internal/` (a source walk) | M2 a backend regains one |
| P3 `blobstore` | a registered hash: 0 `Exists`, 0 `Put`; `existed` true; the stored size is the ledger's | M3 the probe skipped (a `Put` counted); M4 an `Exists` before the `Put` |
| P4 `blobstore` | no row, a `refcount = 0` row, a flagged row: 1 `Put`, 0 `Exists`, `existed` false (three legs) | M5 trust without `refcount > 0` (leg two); M6 trust without the flag guard (leg three) |
| P5 `ingest` | the attachment pass through `ingest.Service`: batch A (a result and a new attachment) 1 blob `Put`, 0 `Exists`; batch B (the same bytes under a second result) 0 and 0; refcount 2; the events' `dedup` false then true; the raw PUTs counted apart | M7 the service writes a registered hash outside the door |
| P6 `ingest` | a flagged hash: `LandedHashes` omits it; a lone re-send reports noop, writes no raw copy and no registry row, re-lands the blob with exactly one `Put`, clears the flag, emits no event | M8 the flag guard removed from `LandedHashes`; M9 the repair job removed |
| P7 `reports` | `Build` over N distinct attachments: 0 storage calls of any kind | M10 the probe restored |
| P8 `reports` | the truth table of §6, all five rows; `Partial()` true on a missed row | M11 the tombstoned-and-dropped leg removed; M12 tombstoned read as missed |
| P9 `reports` | a flag set after a cached build moves the stamp and the next `SnapshotFor` rebuilds missed; a clear moves it back | M13 the flagged-set input removed from the stamp |
| P10 `reports` | `AttachmentLive` on a registered-but-absent blob: not streamed, the row flagged once (a second read writes nothing), the next `Build` missed; a tampered object flags at EOF; a cancelled read flags nothing | M14 the not-found flag removed; M15 the hash check removed |
| P11 `server` | a snapshot-linked run: a page load issues 0 requests, a download 1 `GET`; a gone snapshot answers the stale-link 404 and its guidance; a sub-path the takeover 404 | M16 the probe restored |
| P12 `ops` | the verify phase: an absent live row flagged with one `Exists`; a present one untouched, 0 probes; a flag older than the sweep cleared for a returned object; dry run the same counts, no write | M17 the confirm removed (a row landed after the listing is flagged); M18 the clear removed; M19 dry run writes |
| P13 `ops` | the ref row lands between re-check and delete: the object is deleted, the row survives live and flagged, the summary counts it | M20 that flag removed |
| P14 `ops` | `TestGCNoLiveBlobDeletion` green, untouched | (the re-check's leg; none) |
| P15 `server` | run artifacts (`AddRunArtifact`), tus, a comment attachment, a space icon: 0 requests for a registered hash, one `Put` for a new one (a table) | M21 a writer reverted to an unconditional `Put` |
| P16 `storage` | `TestS3ConformanceGarage` through a counting proxy: no `HEAD` on any write path; the suite's explicit `Exists` calls are the only ones | M1 again, at the e2e |

P1's docker-free form (an in-package S3 endpoint fake that counts
by method) is the implementer's to add where cheap; P16 is the
required count. P8 and P10 re-cut the cells that pin today's probe
semantics by deleting an object behind the ledger's back
(`TestPrunedAttachmentDegrades`, the pruned-blob legs of
`synthesize_result_test.go`): the first read flags, the NEXT build
reports the miss.

## 9. THE ZONE, THE MIGRATION AND THE SEAMS

The zone is the proposal's. The seams: `blobledger` gains
`Registered`, `Landed` and `FlagMissing` (SELECTs and the two flag
statements; `Ref`, `Unref`, `DropRowIfUnreferenced` and `Reconcile`
unchanged; `TestBlobLedgerSingleOwner` keeps the flag statements
inside the seam); `blobstore` holds the door and the verifying reader;
`ops` the verify phase; `reports` the table; the server the one
wrapping site. The migration appends its line to `sqlc.yaml`'s schema
list and `dev sqlc` regenerates the models. The handbook page
(`docs-site/docs/self-hosting/database-storage.md`, the Retention
bullets) gains one bullet: what a flagged attachment looks like, what
clears it, and that a restored database against an emptied store is
flagged by the first read or the next sweep.

## 10. Rulings (the spec lane's; each with its why)

1. REGISTERED needs a live refcount, not a row: the sweep deletes
   only in the `refcount = 0` state, and a writer that trusted that
   state could skip into the sweep's window (§5).
2. No per-hash lock: identical bytes over identical bytes, on both
   backends; a lock would guard one process and sit on the hot path.
3. `PutIfAbsent` leaves the interface for every backend: no caller
   remains, and a backend-level answer is a second source for a
   question the ledger owns. The fs stat the brief imagined is
   subsumed (§3).
4. The report reads the ledger, never the object store: cause 3's
   storm was one HEAD per attachment per page refresh; the truth table
   reproduces today's visible answer at every healthy state (§6).
5. The sweep verifies from its OWN listing with one confirming
   `Exists` per changed row: a second listing would double the sweep's
   requests, a HEAD per live row would be the storm again, and the
   confirm makes a stale listing harmless (§4).
6. The refused row drop flags: it is the one moment the sweep knows it
   deleted a live object; a stat-before-delete would cost a request
   per candidate to learn less.
7. `ReportArtifact`'s probe is folded, not kept: every caller opens
   the stream right after, so the probe guarded nothing the open does
   not; opening before every dependent answer keeps each message
   byte-identical (§6).
8. A landing clears the flag (not `Ref`): `Ref` runs only for a NEW
   ref row, and a repair of a flagged hash whose referrer rows already
   exist writes no new ref row; the landing is true as soon as the PUT
   completed, so it opens no transaction of its own (§2).
9. The remote-import snapshot writes once and keeps no ledger row: one
   object per import, outside the hot path; giving it a row is the
   queued fix's (proposal, returned).
10. The raw files are untouched: they cost no HEAD today, and their
    count is `add-ingest-batch-packs`'s (§7).
11. A hash check on read, no size check in the sweep: the hash covers
    truncation and corruption alike at CPU cost only, on the reader's
    own stream; a size from the listing would catch neither bitrot
    nor a same-size corruption and would need a fresh probe to be
    trusted (§4).
12. The memo's stamp carries the run's flagged set, read from the
    partial index only when it is non-empty: a global count would
    rebuild every viewed report on any flag anywhere; a per-attachment
    join would tax every data fetch (§6).
13. A lone re-send of linked-but-flagged bytes stays a noop and gains a
    repair job, rather than losing its noop: the attachments row is
    the record and stands; un-linking it would park an unreferenced raw
    copy and repair nothing, the declared ref being long retired (§6).

## 11. Risks and their bounds

- R1 An object removed BEHIND the ledger's back is listed as present
  in the data files until a read or the sweep flags it: at most one GC
  interval without a reader, the first read with one. The stream is
  honest on every read. This is the deliberate trade (the client's
  ask), and P8's table is its statement.
- R2 A flag that lost the race to a repair (the reader's flag lands
  after a landing cleared it) shows the placeholder until the next
  sweep clears it (one interval) or the content lands again. The
  window is a not-found read racing a re-upload of the same hash.
- R3 A corrupt object reaches the reader that discovers it; today the
  same reader receives the same wrong bytes (the HEAD said present) and
  only a later re-upload repaired. The flag makes the next view honest
  sooner.
- R4 The sweep's third window (§5): as wide as today's, now flagged.
- R5 SQLite writes: the probe is a read; `Landed` writes only when it
  changes something, on the caller's transaction where one is held;
  `FlagMissing` once per row between clears.
- R6 The ETag of every report changes once at the upgrade (the stamp
  has a new input); clients re-fetch their data files once.
- R7 Several replicas share the ledger through the database; no trust
  rests on in-process state.

## 12. Returned to the queue (A16)

The proposal's list, each with its why there; none swells this lane.

## 13. A18: the review owed

No pixel moves, no screen reached changes: `web/src` is untouched (the
empty diff is the proof) and the report mount's answers are unchanged
in every case (P11); the data files at rest are byte-identical modulo
the ETag (R6). The code review alone is owed; for the cheap form the
pair is a run with a swept attachment, before and after: the same
`missed` flags, the same placeholder.
