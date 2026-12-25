# Design: add-cold-storage-tier

## 1. Context

The owner (Dec 24, verbatim, `_work/briefs/ruling-1224-speed-and-pr-flow.md`):

> is it possible to use a different bucket (cold storage) for older data? Can
> this be done automatically, like 3 steps, hot, cold, delete.

The owner: "Only not accesed data should move to cold. E.g. blob not accessed for 2 weeks .."

This change adds a second storage root and moves objects nobody read for N days to it. It is built on
`add-access-aware-retention` (its §6: the stamp per blob and per pack, unix seconds, written by the
request handlers, flushed every 60 s) and is implemented after that change lands. The rulings this
change takes are C1 to C22, collected in §11.

Words used below: the **hot root** is `TESTORAMA_STORAGE`; the **cold root** is the new one; the
**place** of an object is the root its ledger row names; a **residue** is a copy in the root the row
does not name.

## 2. The cold root

### 2.1 The setting

`[storage] cold_url`, env `TESTORAMA_STORAGE_COLD`, config dir key `storage_cold`; the two forms of
the hot URL, parsed by the same function: `fs://dir` or
`s3://bucket/prefix?region=…&endpoint=…&pathstyle=1`. Unset (the default) means no tier: no move, no
extra storage request, and no extra query but the boot's indexed look for cold rows (§5.1) and the
manual storage delete's look for the run's cold packs (§6.2).

- **C1: boot-time, like the hot URL.** It is frozen across reloads (`freezeBoot`), listed as pending
  by `pendingBoot`, redacted in every export. A malformed URL fails the boot naming the key and the
  env. The admin setting `storage.cold_url` is locked by its env and refused with the standing 409
  `storage-move-refused` while any row's place is cold.
- **C2: both roots read the same credentials** (the AWS env pair, or `ambient=1` per URL). Two sets of
  keys would need a second secret surface; nobody asked for it. The docs say so.
- **C3: the roots must be disjoint.** Equal or nested roots fail the boot (fs: the resolved real
  paths; S3: endpoint, bucket and prefix). Why: a move onto the same object ends with deleting it. Two
  spellings of one endpoint escape a string check, so each gc sweep that is not a dry run first writes
  a random probe key to the cold root and asks the hot root for it: found means one store under two
  names, and the cold root is UNAVAILABLE (C5) for that sweep, with an ERROR line: nothing moves and
  no residue is removed (it would be the object itself). A probe that cannot be written (a full disk)
  stops the moves and the residue deletes, not the deletions that are due. The probe key is deleted
  either way.

### 2.2 Capabilities

**C4: the check looks at the backend, not the wrapper.** `Compressed` always satisfies `Stored`
through a fallback, so asking the opened store proves nothing. A cold backend without the capability
turns the moves off with one WARN; objects already cold stay readable. Both shipped backends carry it;
the rule guards a future one.

### 2.3 The cold root's marker

**C5: a miss at the cold root is evidence only when its marker stands.** The first pass that moves
anything writes one small object, `tier/cold-root`, to the cold root. An unmounted cold disk is an
empty directory, and a mistyped bucket is an empty bucket: both answer not-found for every key, and
without the marker one day of reads and one sweep would flag every cold object missing. With no marker
while a row says cold, the cold root is UNAVAILABLE: its reads answer an error, nothing is flagged,
nothing is moved, one ERROR line says so. The marker is checked at boot, at the start of each sweep,
between a copy and its read-back, and before a miss flags a row, by a read or by the sweep (one extra
request, on a miss only).

### 2.4 The construction

One constructor opens the pair and returns a store whose every base method acts on the hot root and
whose `Unwrap` leads to it. Every existing signature (`server.New`, `RunGC`, `ingest.NewService`) and
every existing resolver (`AsFS`, `GateOf`, `BatchWidthOf`) keeps its meaning: hot. The cold root is
reached by one explicit resolver behind the wrappers, as `GateOf` reaches the gate. Why: code that was
not taught about the tier keeps writing hot. Both binaries' serve and jobs, and doctor, open the pair.

## 3. The cold rung

### 3.1 One age for both object kinds

`cold_after_days` in retention.yaml, env `TESTORAMA_RETENTION_COLD_AFTER_DAYS`, default **14** (the
owner's number), a non-negative integer, `0` = no new moves (cold objects stay readable and
deletable).

- **C6: one age, not one per layer.** Only two kinds of object can move, a blob and a pack, and a pack
  mixes the ladder's layers (passed raw, failed raw and small attachments of one batch): a per-layer
  age has no single answer for it. The three steps still hold per layer, because each layer's delete
  age stays its own:

  | Bytes nobody reads | hot | cold | deleted |
  | --- | --- | --- | --- |
  | large attachments | 0 to 7 d | never reached | 7 d |
  | attachments, as blobs or in a pack | 0 to 14 d | 14 to 30 d | 30 d |
  | a pack held by passed raw only | 0 to 14 d | not reached | 14 d |
  | a pack held by failed raw | 0 to 14 d | 14 to 180 d | 180 d |
  | a pinned run's objects | 0 to 14 d | from 14 d | never |

- **C7: global only.** A blob is shared across an org's projects, so no project's file may decide its
  place. The per-project retention block does not know the key and the strict loader refuses it,
  naming the file.
- **C8: it is not a `Ladder` field.** It rides `RetentionView` beside `AuditDays`. `Ladder` is the
  wire contract of the usage view, and moving is not deleting: no shorten-only rule, no monotonic
  check. No screen moves.

### 3.2 The condition

An object moves when ALL of these hold at the pass:

1. its place is hot, it is not flagged missing, and a blob's row is not a `pack` row;
2. it is HELD: a blob with a live reference, a pack with a hold (`loadRunHolds`). An object nothing
   holds is the delete phase's, never moved first;
3. its newest of three times is older than `cold_after_days`: the last access (`last_accessed_at`),
   the row's write (`blobs.stored_at`, `raw_packs.created_at`), and its last change of place
   (`placed_at`, §5). **C9**: the write time in there keeps a new object hot for the full age, so
   there is no separate minimum;
4. a pack's run is not live;
5. a blob is not a live space icon (C10).

- **C10: space icons never move.** The icon route is not in the stamp's closed list of call sites, so
  an icon shown on every page would read as never accessed.
- **C11: the object's own stamp decides, not the run's.** Opening a run's page reads rows, not packs.
  The run's stamp would keep every pack of a visited run hot although no byte of it was read. The
  delete grace keeps using the run's.
- **C12: a pinned run's objects move like any other** (the master's default, kept). The pin promises
  that the bytes exist, not that they are fast.
- **C13: standalone raw objects stay hot.** `raw/{name}` files (at or above the pack ceiling, or
  written with packing off) have no ledger row and no stamp. Snapshots under `meta/` stay hot too, and
  database rows never tier.

## 4. The move

**C14: the order is copy, verify, RECORD, delete.** The brief's order was copy, verify, delete the hot
copy, record. That leaves a window in which the row says hot and the hot root has nothing: every
reader misses and flags the object, and a crash there makes the state last. Recording first leaves
only a duplicate.

For one object, in the gc job, under its lease:

1. **Copy** the STORED bytes unchanged to the same key in the cold root through `PutStored` (no decode
   and re-encode: a blob keeps its zstd frame, a pack is byte-exact, `compressed_size` stays true).
   Streamed, never held in memory. A copy a stopped pass left there is read first (one probe): whole,
   it is kept, never written over (the hot copy may have rotted since); rotten, it is copied again;
   unreadable, the object stays hot and the pass goes on.
2. **Verify** by reading the cold copy back: a blob's decoded bytes hash to its key, a pack's stored
   bytes hash to `raw_packs.sha256`.
3. **Record**: one UPDATE sets the place cold and `placed_at` to now, guarded on the whole condition
   of §3.2 as it stands in the row (hot, unflagged, still referenced, still unread). Zero rows changed
   means the object was read, landed or died meanwhile: the copy this pass wrote is deleted and the
   object stays hot.
4. **Delete** the hot copy.

- **C15: the read-back is worth its request.** Step 4 removes the only other copy. The read-back also
  proves that the cold root answers reads: a storage class that needs a restore first (Glacier
  Flexible, Deep Archive) refuses it, so nothing moves there.

| Stopped after | State | Recovery |
| --- | --- | --- |
| copy or verify | row hot, both copies | reads are hot; the next pass records a whole cold copy, else copies again |
| record | row cold, both copies | reads are cold; the sweep removes the hot residue (§6.2) |
| delete | row cold, cold copy | done |
| a lost commit of the record after the delete (a power cut) | row hot, cold copy only | reads take the second look (§5.3); the sweep corrects the row (§6.2) |

**The invariant**: a copy is deleted only while the other root's copy is known to stand, so no stop
loses an object.

Failures. A hot copy that does not hash to its key is evidence of a bad object, as for any read: the
row is flagged by the standing law and the cold copy this pass wrote is deleted. A hot copy that is
ABSENT may leave the cold copy as the only one (a restored database, a lost commit): the pass deletes
nothing and leaves the row to the object sweeps behind it, which correct its place or flag it (§6.2).
A cold copy that fails its read-back is deleted, the object stays hot, the error is counted. Any
failure of the cold root itself (busy, slow, unreachable, full) ends the pass's moves; the sweep goes
on and the next night tries again. The move's reads never stamp.

## 5. The ledger's place

### 5.1 The columns

NEW migration `00070_cold_storage_place.sql`, one portable file, on `blobs` and on `raw_packs`:

- `place TEXT NOT NULL DEFAULT 'hot' CHECK (place IN ('hot', 'cold'))`;
- `placed_at BIGINT NOT NULL DEFAULT 0`, unix ms, the row's last change of place;
- one partial index per table on the cold rows: "is anything cold?" is asked at every boot, and
  without a tier the empty index answers at once.

No backfill: every existing row is hot, which is true. A `stored_as = 'pack'` row's place says
nothing; its packs' rows carry theirs. Down drops the columns and is for development: a binary before
this change reads only the hot root, so a downgrade after moves follows the retirement steps first
(§9).

### 5.2 The writers

**C16: every write goes hot, and a cold hash counts as not registered.** The door (`Door.Land`,
`LandBatch`) answers `Registered` only for a hot row. A cold hash uploaded again lands one write in
the hot root and `Landed` sets the place hot and `placed_at` to now; the cold copy is a residue.
`Landed` also matches a row with no live reference: with its old times the copy just written would
move the same night. Why: the content is in hand and in use again, and the new run's reader gets it
fast. `placed_at` holds it hot for a full age, so content uploaded in every run and never read costs
at most one move per age, not one per night. The `attachment.stored` event reports the verdict: no
dedup, because a write happened. The resume seam's landed-hash probe still answers a cold hash as
landed.

**C17: clearing a flag is not a landing.** `verifyBlobs` clears a flag today by calling `Landed` with
size 0. `Landed` now sets the place hot, which would declare a cold object hot. Clearing gets its own
statement that leaves the place alone.

### 5.3 The readers

One seam in `internal/blobstore` chooses the root: the blob path of `Reader.Get` and of `OpenRef` (the
ingest service reads run-artifact bodies and its registry read-backs through it on the bare store, not
through the `Reader`), and `readPackMember` behind `Reader.Get`, `OpenRef` and `ReadPackBytes`. Every
byte reader already goes through it: the report and its synthesis, the attachment routes, run
artifacts, `/files`, comments, the ingest's read-backs. None of them changes.

1. The place comes from the row. A pack read has the row in hand. A blob read adds one lookup by
   primary key, only when a cold root is configured.
2. The object is read from that root and verified as today, by one request (a pack member stays one
   ranged read, on either root).
3. **C18: the second look.** A not-found asks the other root once before it means anything. Found
   there, it is served and verified, nothing is flagged, one WARN names the key, and the sweep
   corrects the row. This covers a reader that read the row just before a move finished, a lost
   commit, and a database restored from a backup older than the moves.
4. Missing in both roots: the standing verdict, not-found and one flag. A cold root nothing was moved
   to yet counts as answering absent; an UNAVAILABLE one (C5) is no evidence, and the answer is C19's
   error.
5. **C19: a cold row without a reachable cold root is an error, never a miss.** After the hot look the
   read answers a storage error that says the cold root is not configured or not available. It flags
   nothing, so putting the setting back restores everything. The run-artifact, comment-attachment and
   icon routes keep today's 404 for any failed open (the queued like item of
   `fix-attachment-read-failure-distinction`). The boot logs one ERROR line when cold rows exist and
   `cold_url` is unset; it does not refuse to start, because the hot data and new uploads still work.

**C20: a read never moves an object back.** That would be a write on the read path, and one curious
click should not cost a copy. The read refreshes the stamp, which holds deletion off; content uploaded
again returns to hot (C16).

**The rebuild**: no such command exists today; its storage letter gains the duty to read both roots
and record the place each object was found in.

## 6. The sweep

### 6.1 The tier pass

A pass of the gc job only (never the quota job), after the ladder purge and before the object sweeps:
the purge has released what is due, so nothing is moved that dies the same night. It reads candidates
from the rows and lists nothing. Oldest effective access first, blobs and packs in one order.

- **Width: one object at a time**, its hot delete paced by the sweep's own throttle.
- **Gates: each root has its own**, both sized by `[storage] max_inflight`. The admission of ingest
  batches looks at the hot gate only. A move takes one hot write slot, for its delete, so uploads keep
  their slots.
- **C21: at most one hour of moves per sweep** (checked before each object; the one in flight
  finishes). Turning the tier on over a large store would otherwise hold the maintenance job, and the
  deletes behind it, for days. The rest is counted as pending and continues the next night.
- **Cost per object**: from the hot root one read and one delete, to the cold root one probe, one write,
  one read and one look at the marker; one row update.

### 6.2 The object sweeps over two roots

With a cold root available, `sweepBlobs`, `verifyBlobs` and `sweepPacks` also list the cold root: the
blob prefix of each org, and the pack prefix of each run with at least one cold pack row (on a healthy
instance, with the marker's and the probe's, the only added requests). A cold listing that fails
counts one error and skips every cold decision; hot rows are swept as today.

- **Delete**: an object due for deletion is deleted in both roots, then its row goes; a failure in
  either keeps the row for the next sweep. The delete conditions (grace window, access grace, holds)
  do not read the place.
- **Residue**: a copy in the root the row does not name, older than the grace window, is deleted after
  a probe confirms the copy in the named root. The window protects an upload whose landing is not
  committed yet. A pack's residue in a run with no cold row is not listed: the next move or the pack's
  own deletion takes it.
- **Correct the place**: a row whose object is absent from its root but present in the other (one
  confirming probe each) gets the other place; a flag older than the sweep is cleared with it. With
  the cold root unset or unavailable, a cold row whose object is in the hot listing becomes hot: this
  is how an operator leaves the tier (§9).
- **Flag**: only when both roots answer absent and the cold root is not UNAVAILABLE (C5).
- **A run's death and the manual storage delete** list the run's prefix in both roots. A run holding a
  cold pack is not hard-deleted while the cold root is unavailable: its rows are the only record of
  the objects; the mass-deletion guard's projection excludes it the same way. A pack's row goes only
  after its object left both roots (today `sweepRunPrefix` drops the rows whatever a delete answered).

### 6.3 The report

The summary, the job payload and the CLI print gain: `cold_after_days`, `cold_moved_blobs`,
`cold_moved_blob_bytes`, `cold_moved_packs`, `cold_moved_pack_bytes`, `cold_pending`,
`cold_residues_deleted`, `cold_places_corrected`, `cold_errors`. Bytes are the rows' stored sizes.

The dry run moves nothing and reports every candidate as moved. It judges rows as they stand, so it
also counts what this sweep's purge would release: an upper bound.

## 7. The cost of a cold read (the owner's third question)

- **Moving**: §6.1's six requests and one row update, once per object. Packs keep that small: one per
  upload batch.
- **Reading**: the first byte waits for the cold medium. A second disk or Garage bucket: its own
  latency, milliseconds to a spun-down disk's seconds. S3 Standard-IA or Glacier Instant Retrieval:
  milliseconds, charged per GB read, with a minimum storage time (30 and 90 days) that a shorter
  delete age still pays. Classes that need a restore: not usable (C15).
- **The page is unchanged.** Run page and report tree come from the database. A cold run waits per
  attachment opened, each one read, not for all its packs up front.
- **Operating**: two roots to monitor and to back up. Cold bytes count toward quotas like hot ones: a
  quota limits what is kept, not where.

## 8. Health and metrics

- `/readyz` probes the hot root only: a dead cold root must not stop a server that can still ingest.
  Doctor reports the cold root and its marker.
- The cold root's operations count in the interface plane's existing series under the backend label
  `cold-fs` or `cold-s3`. It does not feed the S3 wire series or their p95 WARN: a cold store is slow
  on purpose, and the WARN would fire for ever.
- The disk cap watches the hot volume; a full cold disk only ends the pass (§4).

## 9. The docs

- `self-hosting/database-storage.md`, a "Cold storage" section: what moves and what does not, the
  setting, the age and the table of §3.1, the move's order, the read cost, the shared credentials,
  backing up both roots, and that a fresh upgrade has no access history yet (objects older than the
  age move first even if someone read them last week; set the root two weeks later to avoid that).
  "Leaving the tier": `cold_after_days: 0` stops new moves; to remove the root, stop the server, copy
  its objects over the hot root (the same kind of backend, the same keys), unset the key and start:
  reads find them hot and the next sweep corrects the rows. **The operator's other option**: the
  provider's own lifecycle rules on the hot bucket, for S3 providers with storage classes (Garage has
  none), by age and not by access, invisible to Testorama, and only to classes that answer a GET at
  once.
- `self-hosting/configuration.md`: the two keys.
- `self-hosting/troubleshooting.md`: one row for the boot's ERROR line and the read error of C19 and
  C5: restore the setting or the mount; nothing is lost.

## 10. The acceptance

Each cell names its pin and the mutant that reds. Roots: fs and fs, then the fake S3 as the cold root
(`internal/testutil/fakes3`); K20 on Garage.

- **K1 An unread blob past the age moves**: hot copy gone, cold copy hashes to the key, place cold,
  `placed_at` set. The same for a pack, byte for byte. MUTANT: the hot delete dropped.
- **K2 A blob read yesterday stays**; so does a pack read through one member. MUTANT: the stamp
  dropped from the maximum.
- **K3 A never-read young object stays.** MUTANT: a stamp of 0 read as infinitely old.
- **K4 An unheld object is not moved**, it is left to the delete phase; an icon and a live run's pack
  stay. MUTANT: each exclusion dropped, one at a time.
- **K5 A pinned run's objects move and are never deleted.** MUTANT: the pin excluding them from the
  pass.
- **K6 Age 0 moves nothing; an unset root issues no cold request and no extra query** on a read, a
  write or a sweep (counted). MUTANT: 0 read as "at once".
- **K7 The order**: a store that stops the pass after each step yields §4's table; at every stop a
  reader gets the bytes and no flag is set. MUTANT: the record moved after the delete reds the stop
  between them.
- **K8 A corrupt cold copy never costs the hot one**: the read-back fails, the object stays hot and
  readable, one error counted. MUTANT: verify removed.
- **K9 A corrupt hot copy is flagged, not moved.** MUTANT: verify comparing the two copies instead of
  the hash.
- **K10 A read between copy and record keeps the object hot** and removes the cold copy. MUTANT: the
  UPDATE without its guard.
- **K11 Every reader serves a cold object**: a table over the report's attachment, `/files`, the run
  artifact, the comment attachment, the synthesis, the ingest's read-back, each in every shape it can
  have (blob, pack member); one ranged read for a member. MUTANT: `OpenRef`'s blob path left on the
  hot root; the seam reading hot always, with the second look disabled.
- **K12 The second look**: row hot, object only cold: served, no flag, and the next sweep corrects the
  row, also when the row is past the age and the tier pass meets it first. MUTANT: the second look
  removed; the tier pass deleting the cold copy.
- **K13 Missing in both roots flags once** and shows the placeholder, also before the first move, when
  no marker exists. MUTANT: the flag keyed to the hot root only; the flag waiting for the marker
  whatever the rows say.
- **K14 An empty cold root flags nothing** (marker gone): reads answer an error, the sweep flags
  nothing and moves nothing; the marker back, reads serve. The same with the root unset; there,
  objects copied back to the hot root are served and the sweep turns their rows hot. MUTANT: the
  marker check removed.
- **K15 A cold hash uploaded again** lands one hot write, the place turns hot, the event reports no
  dedup, the next sweep does not move it back, and past the grace window the cold copy is gone.
  MUTANT: `placed_at` left out of the maximum; the door trusting a cold row.
- **K16 A cleared flag keeps the place cold.** MUTANT: `Landed` used to clear.
- **K17 The residue sweep keeps the last copy**: a residue whose named copy is absent is not deleted.
  MUTANT: the confirming probe removed.
- **K18 Deletion covers both roots**: an expired cold blob, an unheld cold pack, a run's death and the
  manual delete leave no object in either root, and the first three no row (the manual delete keeps
  the rows, as today); a cold delete that fails keeps the row. MUTANT: the cold delete dropped.
- **K19 The boot and the pass refuse one store twice**: equal and nested roots fail the boot; two
  spellings of one fake endpoint are caught by the probe and no object is deleted, with and without an
  object to move. MUTANT: the probe removed; the probe run only before a move. A backend without
  `Stored` behind the compression wrapper turns the moves off with one WARN. MUTANT: the check made on
  the wrapper.
- **K20 Garage** (where docker answers): a pack and a framed blob move to a second bucket; the ranged
  read of a cold member returns its bytes.
- **K21 The dry run** reports K1's counts and bytes, both roots and all rows unchanged. MUTANT: a
  write in the dry path.
- **K22 The hour's bound** (an injected clock): the pass stops, the rest is pending, the deletes
  behind it still run; a cold root failing every write ends the moves at the first failure and the
  sweep completes.
- **K23 Each root has its own gate**: every cold slot held, a hot upload is admitted. MUTANT: one gate
  shared.
- **K24 The migration**: up and down on both engines, existing rows hot, a value outside the two
  refused.

## 11. The rulings

Each with its why at its place above. §2: C1 a boot-time setting, 409 while cold rows exist; C2 one
set of credentials; C3 disjoint roots, plus a probe; C4 the capability of the backend, not the
wrapper; C5 the marker makes a miss evidence. §3: C6 one age, 14 days, 0 = off; C7 global only; C8 not
on the ladder's wire; C9 no separate minimum age; C10 space icons stay hot; C11 the object's stamp,
not the run's; C12 pinned runs move; C13 standalone raw stays hot. §4: C14 record BEFORE the hot
delete; C15 the cold copy is read back. §5: C16 a cold hash is written hot again; C17 clearing a flag
keeps the place; C18 the second look before a flag; C19 no cold root is an error, not a miss; C20 no
move back on a read. §6: C21 one hour of moves per sweep.

**C22: no screen in this change.** The job summary has the figures. A hot and cold split on the
storage page moves pixels; it returns to the queue as `add-cold-usage-view`.
