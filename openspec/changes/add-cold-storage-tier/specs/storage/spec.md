# storage Specification (delta)

## MODIFIED Requirements

### Requirement: The blobs ledger decides a blob write
Every writer of a content-addressed blob SHALL ask the blobs ledger before
the object store, through one door: a hash whose ledger row carries a live
reference and no missing flag is REGISTERED and lands no storage request,
neither a presence probe nor a write (the object is there by construction:
every ledger row is written after its object's write completed); any other
hash — no row, a row with no live reference, a flagged row — lands exactly
one write and no presence probe. The ledger SHALL be asked once per pass
for the pass's distinct hashes, never per link. The object store's
interface SHALL carry no put-if-absent: a presence probe before a write is
not a dedup (it costs a request per blob, and a dedup hit still rewrote the
whole object). Writers of one new hash in flight both write; content
addressing makes the second write identical bytes over identical bytes. A
landing SHALL clear its hash's missing flag. The `attachment.stored` event's
dedup flag SHALL report the ledger's verdict.
Every write SHALL go to the hot root. A hash whose row says its object is in
the cold root SHALL count as not registered: it lands exactly one write in the
hot root, and the landing records the place hot with the time of the change.

#### Scenario: Registered content lands no request
- **WHEN** an ingest batch carries an attachment whose hash is registered in
  the org
- **THEN** the attachment pass issues no presence probe and no write for it,
  the reference row lands, the refcount moves by the ref-row rule, and the
  event reports a dedup

#### Scenario: New content lands one write
- **WHEN** an ingest batch carries an attachment whose hash has no ledger row
- **THEN** the pass issues exactly one write for it and no presence probe,
  and the event reports no dedup

#### Scenario: A hash with no live reference, or a flagged one, is written
- **WHEN** every reference to a hash is tombstoned, or the hash's row is
  flagged missing
- **THEN** the pass writes the object once, probes not, and the landing
  clears any flag

#### Scenario: Every ledger-aware writer asks the ledger
- **WHEN** run artifacts, a tus upload, a comment attachment or a space icon
  carry a registered hash
- **THEN** no storage request is issued for it; the remote-import report
  snapshot, which keeps no ledger row, writes once and probes not

#### Scenario: No write path probes presence
- **WHEN** any backend's write path is exercised
- **THEN** it issues no presence probe: on S3 a write is one `PutObject`
  below the multipart threshold and the multipart requests above it, and
  never a `HeadObject`

#### Scenario: Cold content uploaded again returns to hot
- **WHEN** an upload carries a hash whose object is in the cold root
- **THEN** one write lands in the hot root, the row says hot, the event reports
  no dedup, and the object is not moved again before a full cold age has passed

### Requirement: A registered-but-absent blob is flagged, never probed for
The blobs ledger SHALL carry a per-row missing flag and SHALL be the only
record of absence: presence is never probed for on the write path or by
the report. A blob read through the server's store that answers not-found
for a key whose row is unflagged SHALL flag the row, with at most one
write per row between two clears; a read whose bytes do not hash to
the key, or whose stream the store's own decoder rejects, SHALL flag
the row too; any other error flags nothing, and a read that stops
before its end gives no verdict. The GC sweep SHALL verify
registered rows from the listing it already made: a live row absent from
the listing is confirmed with one presence probe and flagged when the probe
agrees; a flag older than the sweep is cleared when the probe finds the
object returned; a dry run counts and writes nothing. A sweep delete after
which a live reference is found by a fresh count SHALL flag the
row. The flag SHALL make the row untrusted by every writer and missed by
the report, and SHALL be cleared only by a landing or a confirmed return;
nothing fabricates or restores bytes.
With a cold root, absent SHALL mean absent from both roots: a read that finds
nothing in the root the row names asks the other root once, serves the object
from there and flags nothing; the sweep flags a row only when both roots answer
absent. A miss at a cold root that is unset or unavailable is no evidence and
SHALL flag nothing. Clearing a flag because the object returned SHALL leave the
row's place as it is.

#### Scenario: A read flags the row
- **WHEN** an attachment read through the server's store answers not-found
  for a registered blob
- **THEN** the row is flagged once, a second such read writes nothing, and
  the next synthesis reports the attachment missed

#### Scenario: A tampered object is flagged at its end
- **WHEN** a registered blob's bytes do not hash to its key and a reader
  reads the object to its end
- **THEN** the row is flagged and both hashes are logged; a read that stops
  before the end flags nothing

#### Scenario: The sweep flags from its listing, confirmed
- **WHEN** a live ledger row's object is absent from the sweep's listing
- **THEN** one presence probe decides: absent flags the row, present leaves
  it unflagged

#### Scenario: The sweep costs nothing on a healthy instance
- **WHEN** every live row's object is in the sweep's listing
- **THEN** the verify phase issues no storage request

#### Scenario: A landing clears the flag
- **WHEN** content whose hash is flagged missing lands again through any
  writer
- **THEN** the object is written, the flag is cleared, and the next
  synthesis reports the attachment present

#### Scenario: A frame the decoder rejects is flagged
- **WHEN** a registered blob's stored frame is rejected by the store's own
  decoder, at the open or mid-stream, by an error that is neither a transport
  failure nor a cancellation
- **THEN** the row is flagged, and the next synthesis reports the attachment
  missed

#### Scenario: The object is in the other root
- **WHEN** a row says hot and the object stands only in the cold root
- **THEN** the read serves it, verified, and flags nothing, and the next sweep
  corrects the row's place

#### Scenario: The cold root is not there
- **WHEN** a row says cold and the cold root is unset, unmounted or empty
- **THEN** the read answers a storage error, not a miss, no row is flagged by
  reads or by the sweep, and the object is served again once the root is back

#### Scenario: A cold object's flag is cleared
- **WHEN** a flagged cold blob is found back in the cold root by the sweep
- **THEN** the flag is cleared and the row still says cold

### Requirement: A packed member is read by range and a failed read flags the pack
A reader SHALL open a stored address by its shape: a blob key or a stored key
as before; a pack ref through the index — the pack and the hash resolve to the
frame's offset and its whole length — and ONE ranged read of exactly that range
(the S3 `Range` header, a read at an offset on the filesystem), never a
whole-pack read. The read SHALL go to the root the pack's row names; a
pack absent there is looked for once in the other root before it counts as
missing, under the rules of the requirement "A registered-but-absent blob is
flagged, never probed for". Before any byte is served the frame SHALL be verified: its
magic, its declared lengths against the range read, and the sha256 of the
decoded bytes
against the ref's hash. A pack object that is missing, a range the object's
real size does not contain (an unsatisfiable range, a short read), or a frame
that fails verification SHALL answer the storage's not-found error — every
caller's standing miss path: the report's placeholder, the 404s and their
guidance — and SHALL flag the PACK on its index row, once between two clears,
with a log line naming the pack, its testRun and the operation. A ref whose
member row the index no longer carries (a purged member) SHALL answer the
storage's not-found error and flag nothing: its pack is whole. A pack of an
unknown format version SHALL be an error, not a miss, and flag nothing; a
read that fails for any other reason (a cancelled context, a backend error)
SHALL flag nothing. An unadapted reader of a pack ref answers the storage
miss, never other bytes. The flag SHALL have the consumers the blobs ledger's
missing flag has, with the same answers: a live attachment whose row names a
member of a flagged pack is missed by report synthesis (extending the
requirement "Missing attachments follow the registry"); a hash landed only in
flagged packs is not answered by the landed-hash probe (extending "Landed-hash
probe (the resume seam)") and the linked-attachment noop adds a repair job for
a re-sent hash whose row names a flagged pack's member, so the re-send lands
the bytes through the door; a member of a flagged pack is not read again (no
request is spent on a known-missing pack). A tombstoned packed attachment is
missed from its tombstone: its bytes cannot be reclaimed alone and leave with
the pack. The next landing of such a hash through the blob plane's one door —
a repair job or any other lane — SHALL repoint the live references that name
the flagged pack's member to the landed copy, in the landing's transaction —
the live attachments and run-artifacts rows;
registry rows and their noop shadows keep the member's ref (raw anchors are
served or missed with their pack, and the noop-anchor invariant is
untouched). The flag SHALL be cleared by the sweep alone, when it finds the
object back.
THE HAND-OFF to `fix-storage-trust-registered-blobs`: that change's flag
records a blob object's absence on the ledger row and is set by a blob-key
read; this one records a pack's absence on the pack's row; a ledger row is
never flagged by a packed read.

#### Scenario: A packed attachment is served by one ranged read
- **WHEN** a reader opens a packed attachment's ref
- **THEN** the object store receives exactly one ranged read of the frame's
  length, the served bytes hash to the ref's hash, and no whole-pack read,
  presence probe or write is issued

#### Scenario: A missing pack
- **WHEN** a read finds a pack object gone
- **THEN** it answers not-found and flags the pack once; the next synthesis
  misses the pack's live packed attachments, the landed-hash probe stops
  answering their hashes, and a second read of the pack writes nothing more

#### Scenario: A range beyond the pack
- **WHEN** the index names a range the object's real size does not contain —
  a truncated or a replaced object
- **THEN** the read answers not-found and the pack is flagged

#### Scenario: A tampered member
- **WHEN** a member's decoded bytes do not hash to its ref, or its frame
  yields more than its declared size
- **THEN** no byte is served and the pack is flagged

#### Scenario: A purged member flags nothing
- **WHEN** a reader opens a ref whose member row the index no longer carries
- **THEN** it answers not-found and writes no flag: the pack is whole

#### Scenario: Another failure flags nothing
- **WHEN** a packed read fails on a cancelled context or a backend error
- **THEN** the error flows on and the pack is not flagged

#### Scenario: A landing repairs and repoints
- **WHEN** a hash whose live attachments rows name a flagged pack's member
  lands again through the blob plane's door
- **THEN** those rows name the landed copy once the landing's transaction
  commits, and the next synthesis reports them present

#### Scenario: A member of a cold pack
- **WHEN** a reader opens a member of a pack whose row says cold
- **THEN** the cold root receives exactly one ranged read, the hot root none,
  and the served bytes hash to the ref's hash

### Requirement: Concurrent storage writes are bounded at the wire

The S3 backend SHALL bound the storage WRITES in flight per process at
`[storage] max_inflight` (`TESTORAMA_STORAGE_MAX_INFLIGHT`, default 8;
0 = no bound): every S3 request whose method mutates (PUT, POST, DELETE;
the multipart's parts and control requests included) SHALL take a slot
before it is sent and SHALL wait for one at most `[storage]
inflight_wait` (`TESTORAMA_STORAGE_INFLIGHT_WAIT`, default 2s, minimum
100ms). A request that gets no slot within the wait SHALL answer
`storage.ErrBusy` without being sent, and the SDK's retryer SHALL NOT
retry it (the caller's own retry is the backoff). Reads (GET, HEAD)
SHALL take no slot and never wait: the 429 an ingest owes is a function
of the write load alone. The fs backend has no gate. The bound is per
process (a deployment that runs the jobs in their own process holds one
gate per process).
With a cold root the bound is per root: each root holds its own gate of
`max_inflight` slots, and the admission of an ingest batch reads the hot root's
gate alone. The two settings are boot-time like the storage URL
and SHALL be validated at boot: a negative `max_inflight` fails startup
naming the key and the env and stating that 0 turns the bound off;
`inflight_wait` under 100ms fails the same way.

#### Scenario: The limit holds under a burst
- **WHEN** 200 puts run from eight workers against an S3 that delays
  every PUT 50ms, at `max_inflight` 2
- **THEN** every object lands and the backend's high-water mark of
  concurrent writes is at most 2; the gate's acquire removed, the
  high-water exceeds 2

#### Scenario: The wait is bounded
- **WHEN** every slot is held and a write waits longer than
  `inflight_wait`
- **THEN** the write answers `ErrBusy` within the wait and the backend
  receives nothing of it; the wait made unbounded, the write waits for
  the holder

#### Scenario: Reads never queue behind writers
- **WHEN** every slot is held and a `Get` and an `Exists` run
- **THEN** both answer within milliseconds, never having taken a slot;
  reads made to take slots, they wait

#### Scenario: A multipart upload counts by its parts
- **WHEN** one object above the multipart threshold uploads at
  `max_inflight` 2 against a backend that delays every part
- **THEN** never more than two of its part requests are in flight at
  once, its control requests (the create and the complete POSTs) take
  their slots in turn, and the object lands; the five-at-a-time
  uploader restored reds it with a busy object

#### Scenario: A negative limit fails at boot
- **WHEN** `TESTORAMA_STORAGE_MAX_INFLIGHT=-1` (or the TOML key) is set
- **THEN** startup fails naming the key and the env and stating that 0
  turns the bound off

#### Scenario: A busy cold root does not refuse uploads
- **WHEN** every write slot of the cold root is held and a batch is uploaded
- **THEN** the batch is admitted and lands in the hot root

### Requirement: Rebuild
`testorama rebuild` SHALL reconstruct the DB from storage (raw-internal timestamp order,
deterministic-first transform replay, newest state snapshot) and emit a rebuild.report;
CI asserts rebuild equals steady-state incremental.
With a cold root the rebuild SHALL read both roots and record for each blob and
pack the root it was found in, hot when it is in both.

#### Scenario: Rebuild parity
- **WHEN** a scenario is ingested incrementally and also rebuilt
- **THEN** rows and aggregates match the golden comparison

## ADDED Requirements

### Requirement: The cold storage root
The server SHALL accept an optional second storage root beside the hot one (the
capability config, "The cold storage settings"). Without it no object moves,
no storage request is added, and no query but one look for cold rows at boot and
one for the run's cold packs at a manual storage delete. Both roots use the same key grammar, the
same compression settings and the same credentials. A cold backend that cannot
write byte-exact and read by range SHALL turn the moves off with one warning;
the check reads the backend itself, not the layer around it.

The cold root SHALL carry a marker object, written before the first move. While
a row says cold and the marker is absent or the root is unset, the cold root is
UNAVAILABLE: nothing moves, nothing is flagged, its objects' reads answer a
storage error, and the server logs one error line at boot and at each sweep.
The server SHALL still start. Before a sweep moves anything or removes a
leftover copy it SHALL prove that the two roots are not one store under two names; if
they are, it does neither.

#### Scenario: An unmounted cold disk
- **WHEN** the cold root's directory is empty after a reboot while rows say cold
- **THEN** the server starts and logs the error, hot data and uploads work, cold
  reads answer an error, and no row is flagged or changed

#### Scenario: One store under two names
- **WHEN** the two URLs spell the same bucket and prefix through two endpoints
- **THEN** the sweep finds its probe object in the hot root, moves nothing, logs
  an error, and removes no copy as a leftover, also when nothing qualified to move

### Requirement: Unread objects move to the cold root
The gc job SHALL move a blob or a pack from the hot to the cold root when it is
held by a live reference, is not flagged missing, and was neither read, written
nor changed in place within `cold_after_days` (the requirement "The access
stamp" carries the read time; the object's own stamp decides, not its run's). A
pinned run's objects SHALL move like any other and are never deleted. A live
run's packs, space icons, standalone raw files, state snapshots and database
rows SHALL never move.

A move SHALL copy the stored bytes unchanged to the same key, read the cold copy
back and verify its hash, record the new place, and only then delete the hot
copy. A cold copy already standing at that key SHALL be read first: when it
verifies it SHALL be recorded as it stands and never written over; when it does
not, it is copied again; when it cannot be read, the object stays hot and the
pass goes on. The record SHALL take effect only if the object still meets the
condition; otherwise the copy this move wrote is deleted and the object stays
hot. An object absent from the
hot root SHALL be left to the object sweeps and no copy of it deleted. A copy SHALL be
deleted only while the other root's copy is known to stand, so that a stop at
any point loses no object and no reader misses one.

The pass SHALL run after the ladder purge and before the object sweeps, one
object at a time, least recently used first, for at most one hour per sweep. A
failure of the cold root SHALL end the pass's moves and not the sweep. The job
summary SHALL report the moved objects and bytes, what is still pending and the
errors; a dry run SHALL report the objects and bytes that would move and write
nothing to either root or to the ledger. A move's own reads SHALL NOT stamp.

#### Scenario: An unread object moves
- **WHEN** a live blob or a held pack was not read for longer than the age
- **THEN** the hot copy is gone, the cold copy verifies against its hash, and
  the row says cold

#### Scenario: A read object stays
- **WHEN** a blob, or any member of a pack, was read within the age
- **THEN** the object stays in the hot root

#### Scenario: A pinned run's objects move
- **WHEN** a pinned run's pack was not read for longer than the age
- **THEN** it moves to the cold root and is not deleted at any age

#### Scenario: The process dies in the middle of a move
- **WHEN** the sweep stops after the copy, after the record or after the delete
- **THEN** every read still serves the object and flags nothing, and later
  sweeps finish the move or remove the spare copy

#### Scenario: The cold copy is bad
- **WHEN** the copy read back from the cold root does not hash to the object
- **THEN** the cold copy is deleted, the hot copy and the row are unchanged, and
  the summary counts an error

#### Scenario: An object is read while it moves
- **WHEN** a read is recorded between the copy and the record
- **THEN** the object stays hot and the copy the move wrote is deleted

#### Scenario: A stopped move left a whole cold copy
- **WHEN** the next sweep moves an object whose cold copy verifies and whose hot
  copy has rotted since
- **THEN** the cold copy is not written over, the row says cold and the hot copy
  is gone

#### Scenario: The first night over a large store
- **WHEN** more objects qualify than an hour can move
- **THEN** the pass stops after the hour, the summary counts the rest as
  pending, the sweep's deletes still run, and the next sweep continues

### Requirement: The ledger records which root holds an object
The blob row and the pack row SHALL each record the object's place, `hot` or
`cold`, and the time it last changed. Every row before this change is hot. Every
reader SHALL open an object in the root its row names, through the one reading
seam, with no change to the readers' routes or answers: the report and its
synthesis, attachments, run artifacts, comment attachments, the file route and
the ingest's own read-backs. A read SHALL never move an object. Cold bytes count
toward quotas like hot ones.

#### Scenario: A report with cold attachments
- **WHEN** a reader opens an attachment whose object is cold
- **THEN** the same bytes and headers are served as from the hot root, and the
  object stays cold

### Requirement: The sweep covers both roots
With a cold root available the sweep SHALL also list the cold root's blobs, and
the cold pack prefix of each run that has a cold pack. This extends
"Mark-and-sweep GC" and "A batch pack is retained by its holds" to two roots;
their conditions for deleting do not read the place. An object due for
deletion SHALL be deleted in both roots before its row goes; a failed delete in
either root keeps the row for the next sweep. A copy in the root its row does
not name SHALL be deleted once it is older than the grace window and a probe
confirms the copy in the named root (a pack's, when its run has a cold pack or when the
pack is deleted). A row whose object stands only in the other
root SHALL be corrected to that root; with the cold root unset or unavailable, a
row that says cold becomes hot only when its object is in the hot root. A failed cold listing SHALL count one error
and leave every cold row and object alone. A run's hard delete and the manual
run-storage delete SHALL cover the run's prefix in both roots, and a run with a
cold pack SHALL NOT be hard-deleted while the cold root is unavailable; the manual
delete of such a run SHALL then answer an error and delete nothing.

#### Scenario: A cold object reaches its delete age
- **WHEN** a cold blob or pack meets the conditions for deletion
- **THEN** no copy remains in either root and its row is gone

#### Scenario: A leftover copy is removed safely
- **WHEN** a second copy of an object stands in the root its row does not name
- **THEN** the sweep deletes it past the grace window if the named copy is
  confirmed, and otherwise keeps it and corrects the row

#### Scenario: A database restored from before the moves
- **WHEN** a restored database says hot for objects that are in the cold root
- **THEN** reads serve them from the cold root, and the next sweep corrects the
  rows without flagging or deleting any of them

#### Scenario: The operator leaves the tier
- **WHEN** the cold objects were copied back to the hot root and the cold root
  was unset
- **THEN** reads serve them from the hot root and the next sweep turns their rows
  hot

#### Scenario: The cold listing fails
- **WHEN** the cold root does not answer the sweep's listing
- **THEN** the hot root is swept as usual, no cold row is flagged, changed or
  deleted, and the summary counts the error
