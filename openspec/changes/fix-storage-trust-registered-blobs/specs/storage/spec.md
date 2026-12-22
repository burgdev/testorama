# storage Specification (delta)

## MODIFIED Requirements

### Requirement: Raw bytes persisted
Every uploaded byte SHALL be stored unchanged under p/{project}/l/{test run}/raw/… and
referenced from the DB; attachments are content-addressed and deduplicated through the
blobs ledger (the requirement "The blobs ledger decides a blob write").

#### Scenario: Upload then inspect storage
- **WHEN** a test run with attachments is ingested
- **THEN** raw files exist under the test run prefix and identical attachments share one blob

#### Scenario: A re-sent attachment lands no request
- **WHEN** an attachment's content hash is registered in the blobs ledger
- **THEN** its landing issues no storage request, neither a presence probe nor a write,
  and identical attachments still share one blob

### Requirement: Mark-and-sweep GC
GC SHALL delete unreferenced blobs only under the maintenance lock with pre-delete
re-check and a grace period; blob delete time is max retention over referrers.
The same sweep SHALL verify registered blobs from the listing it already made,
flag and clear as the requirement "A registered-but-absent blob is flagged, never
probed for" states, and report both counts in its job summary.

#### Scenario: No live blob deletion
- **WHEN** GC runs while a concurrent upload references an old unreferenced blob
- **THEN** the blob survives the mark and the re-check (the pre-delete re-check;
  the racing writer never trusted a row with no live reference and wrote its
  bytes), and a reference that lands between the re-check and the delete, so
  that the ledger-row drop is refused, flags the row in the same step: the
  report shows the loss until the content lands again

#### Scenario: The sweep verifies registered blobs from its own listing
- **WHEN** the sweep finds a live ledger row whose object is absent from the listing
  it made, and the confirming presence probe agrees
- **THEN** the row is flagged missing; a row whose object is in the listing costs no
  probe, and a row first landed after the listing was taken is never flagged

#### Scenario: A sweep that deleted a live object flags it
- **WHEN** a reference lands between the pre-delete re-check and the delete, so the
  ledger-row drop is refused
- **THEN** the row is flagged missing in the same step and the summary counts it

#### Scenario: A returned object clears its flag
- **WHEN** a row flagged before the sweep started has its object back
- **THEN** the sweep clears the flag with one confirming probe; a flag set during
  the sweep is left alone

#### Scenario: The dry run writes nothing
- **WHEN** the sweep runs with the dry-run option
- **THEN** it reports the rows it would flag and would clear, and writes neither

#### Scenario: A reference that lands after the sweep's count
- **WHEN** a reference lands after the fresh count that follows the sweep's
  delete, so that the ledger row was dropped and the reference's own landing
  re-creates it
- **THEN** the row stands unflagged with its object gone, and the loss is flagged
  by the first read of the blob or by the next sweep's verify

## ADDED Requirements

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
