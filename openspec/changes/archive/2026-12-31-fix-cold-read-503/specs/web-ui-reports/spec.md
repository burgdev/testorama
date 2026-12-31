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
of the moment: it reads the object and answers by the cause of the
failure. An object the storage does not have (its not-found), a frame
the store's decoder rejects at the open (`storage.ErrCorrupt`) and a
hash the testrun carries no attachment of SHALL answer the placeholder,
404 `report-attachment-unavailable`, byte-identical to the standing one
(their flags are untouched: a blob key's not-found or rejected frame
flags the ledger row by the reader's law, a pack's failure flags the pack
by the pack law).
A storage that did not answer SHALL answer the one error writer's read
verdict, 503 `storage-slow` with `Retry-After` the gate's wait rounded
up (`Cache-Control: no-store`, no ETag), and SHALL flag nothing: the
attachment stays present in the next synthesis. Its kind is the
storage's own verdict after the retries (`storage.ErrSlow`: a timeout, a
5xx, a connection error, a dry retry bucket; on a `get` or a packed
member's ranged read alike; a read never meets the write gate's
refusal). An object the cold root would have to answer for, while that
root is unset, unmounted or refusing, SHALL answer 503
`storage-cold-unavailable` without `Retry-After` (capability storage, "A
request the cold root cannot serve answers its own 503") and SHALL flag
nothing: the attachment stays present in the next synthesis. Any other
error (a pack of a format this build does not read,
a client-class answer or a disk error of the hot root, a failed index
read) SHALL be the error writer's own answer, the opaque 500 with its
correlation id, and SHALL flag nothing. A read whose request ended
before the store answered (the caller left) SHALL write nothing and log
nothing at WARN or ERROR. No kind SHALL be told from another by its
text: the route reads the typed errors (`errors.Is` against the
sentinels; the writer's own `storage.IsVerdict`), never a message.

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

#### Scenario: A read the storage did not answer is the 503, never the placeholder
- **WHEN** an attachment's read through the server's store answers the
  storage's slow verdict after its retries (a `get`, or a packed
  member's ranged read), on the app plane's mount, the API's
  result-scoped attachment route or the user-content plane
- **THEN** the answer is 503 `storage-slow` with `Retry-After`, the one
  error writer's read envelope (`Cache-Control: no-store`, no ETag), no
  ERROR line is logged, the ledger row stays unflagged and the next
  synthesis lists the attachment present; with the kinds collapsed
  back into the placeholder the cell reds on the status, and with the
  reader flagging the row on a verdict it reds on the flag (red)

#### Scenario: A corrupt object at the open keeps the placeholder
- **WHEN** an attachment's stored frame is rejected by the store's
  decoder at the open (`storage.ErrCorrupt`)
- **THEN** the answer is the placeholder 404, byte-identical to the
  not-found's; with the corrupt kind moved to the 503 or to the 500 the
  cell reds (red)

#### Scenario: Another error is the error writer's own answer
- **WHEN** the read fails by any other error (a pack of a format this
  build does not read), or the request ended before the store answered
- **THEN** the first answers the opaque 500 with its correlation id and
  one ERROR line and flags nothing; the second writes nothing and logs
  nothing at WARN or ERROR; with the fold restored the first reds on
  the status, and with a departure answered through the error writer
  the second reds on its ERROR line (red)

#### Scenario: The app's attachment views say the server's words by kind
- **WHEN** the app's attachment chip is answered the 503 and, separately,
  the placeholder (the server's own envelopes)
- **THEN** the chip's line is its standing one over the server's message
  by kind ("Failed to load attachment: " and the 503's words naming the
  storage that did not answer; the placeholder's words for the absent
  object), never a literal; the embedded report's download meets the
  same table (its notice is the fetch guard's, where that guard has
  landed); with the chip's line replaced by a literal the cell reds
  (red)

#### Scenario: The app's attachment view while the cold storage is away
- **WHEN** a reader opens an attachment on the composed report and its read
  answers 503 `storage-cold-unavailable`
- **THEN** the view reads "Failed to load attachment: the cold storage that
  holds older files is not available right now; the request was not served"
  as an alert and offers Retry, and Retry shows the file once the storage is
  back; with the line made a literal, or Retry hidden for a 503, the cell reds
