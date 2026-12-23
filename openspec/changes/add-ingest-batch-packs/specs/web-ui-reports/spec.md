# web-ui-reports Specification (delta)

## MODIFIED Requirements

### Requirement: Missing attachments follow the registry
Report synthesis SHALL mark an attachment missed from the blobs ledger and
issue no storage request: a flagged ledger row is missed; a tombstoned
reference whose hash has no ledger row (the sweep dropped it with the
object) is missed; a tombstoned reference whose row stands, and every live
reference with an unflagged or absent row, is not — but a live attachment
whose row names a member of a flagged pack is missed, and a tombstoned
packed attachment is missed from its tombstone. A storage error is never
a miss. The memoized snapshot's stamp SHALL move when the run's flagged set
changes, when the run's flagged-pack set changes, and when a reference of
the run is tombstoned. The live attachment read SHALL stay the honest answer
of the moment: it reads the object and answers not-streamed when the object
is gone.

#### Scenario: Synthesis makes no storage call
- **WHEN** a testrun with attachments is synthesized, freshly or after a
  memoized build
- **THEN** the object store receives no request from the synthesis; a
  restored per-attachment probe reds the pin

#### Scenario: A flagged attachment is missed
- **WHEN** an attachment's ledger row is flagged missing
- **THEN** the attachment carries `missed` in the data files and the report
  status is partial

#### Scenario: A swept attachment turns to the placeholder when its bytes die
- **WHEN** an attachment row is tombstoned by retention and its blob is
  still alive
- **THEN** the attachment is not missed; when the sweep deletes the blob
  and drops the ledger row, it is missed

#### Scenario: The memo follows the flag
- **WHEN** a row of the run's attachments is flagged, or its flag is
  cleared, after the snapshot was cached
- **THEN** the next fetch rebuilds, and the attachment's `missed` follows
  the ledger

#### Scenario: An object removed behind the ledger's back
- **WHEN** an object is removed from storage without the ledger knowing it
- **THEN** the data files still list the attachment until a read or the
  sweep flags the row, and the live read answers not-streamed from the
  first attempt

#### Scenario: A packed attachment of a flagged pack is missed
- **WHEN** a live attachment's row names a member of a pack whose
  `raw_packs.missing_at` is set
- **THEN** the attachment carries `missed` in the data files and the report
  status is partial, and no request is spent on the pack

#### Scenario: The memo follows the tombstone
- **WHEN** a reference of the run is tombstoned after the snapshot was
  cached
- **THEN** the next fetch rebuilds, and a tombstoned packed attachment
  carries `missed` with no read of its bytes and no sweep between; with
  the run's tombstones dropped from the stamp the cached snapshot's word
  stands and the attachment reads present (red)
