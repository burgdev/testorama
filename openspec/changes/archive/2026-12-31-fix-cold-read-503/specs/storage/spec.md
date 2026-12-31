# storage Specification (delta)

## ADDED Requirements

### Requirement: A request the cold root cannot serve answers its own 503
The server's one error writer SHALL answer 503 `storage-cold-unavailable`, never
the opaque 500, on every route whose request ends in
`storage.ErrColdUnavailable`: an object the cold root would have to answer for
while that root is unset, has no marker, or refuses the request. A request that
its caller ended is not this condition. The message SHALL say that the cold
storage is not available right now and that the request was not served; the
guidance SHALL say to try again once it is back and whom to tell. The answer
SHALL carry no `Retry-After`, no correlation id and nothing of the cause: no
path, no bucket and none of the storage's own text. It SHALL NOT claim that the
file is safe, because an object that is in neither root gets the same answer
while the cold root is away.

The request SHALL flag nothing and change no row, and the object SHALL be served
again once the root is back. A cold root that is slow (`storage.ErrSlow` after
the retries) SHALL keep the answer of a slow storage, 503 `storage-slow` with
`Retry-After`. An object absent from both roots while the cold root's marker
stands is a miss as before, and an error of the hot root keeps its own answer.

The server SHALL log the condition at ERROR with its cause when a request meets
it, at most once a minute, beside the lines of the boot and of the sweep. A
request that its caller ended SHALL NOT be logged as this condition.

The manual delete of a run with a cold pack SHALL give the same answer while the
cold root is away, and the manual delete of any run SHALL give it when a
configured cold root refuses the look at the marker or the listing. It SHALL
then delete nothing.

#### Scenario: A cold file while the cold root is away
- **WHEN** an attachment or a file whose object is cold is read, as a blob or as
  a pack member, with the cold root unset, unmounted or refusing
- **THEN** the answer is 503 `storage-cold-unavailable` with `Cache-Control:
  no-store`, no `ETag` and no `Retry-After`, no row is flagged or changed, and
  the same bytes are served once the root is back; with the writer's case
  removed the cell reds on the 500, and with an unavailable root read as a miss
  it reds on the 404 and on the flag

#### Scenario: A slow cold bucket
- **WHEN** the cold root answers the slow verdict after its retries
- **THEN** the answer is 503 `storage-slow` with `Retry-After`; with the cold
  case asked before the storage's verdicts the cell reds

#### Scenario: Many reads during one outage
- **WHEN** three cold files are read within a minute while the cold root is away,
  and one more after that minute
- **THEN** the log holds one ERROR line for the first three and one for the last,
  each with the cause, and no answer holds that cause

#### Scenario: The manual delete during an outage
- **WHEN** the storage of a run with a cold pack is deleted by hand while the
  cold root is unset, unmounted or refusing, or that of any run while the cold
  root refuses its listing
- **THEN** the answer is 503 `storage-cold-unavailable` and no object leaves
  either root

### Requirement: A run file and a comment's file answer their read by cause
The read of a run file's stored bytes and of a comment's file SHALL answer by
the cause of its failure. An object the storage does not have, and a frame the
decoder rejects at the open, SHALL keep the route's own 404
(`run-artifact-unavailable`, `comment-attachment-unavailable`), byte-identical
to the standing one. An open of the object that fails because the request ended
SHALL write nothing and log nothing at WARN or ERROR. Every other failure SHALL
answer through the server's one error writer as a read: 503 `storage-cold-unavailable`
for a cold root that is away, 503 `storage-slow` with `Retry-After` for a slow
storage (never the 429 of a write), the opaque 500 for the rest. The API
reference SHALL name these answers on both routes.

#### Scenario: A run file while the cold root is away
- **WHEN** a run file or a comment's file whose object is cold is read with the
  cold root unset, unmounted or refusing
- **THEN** the answer is 503 `storage-cold-unavailable`, never the 404 that says
  the file was pruned, and nothing is flagged; with either route's fold restored
  the cell reds on the 404

#### Scenario: A run file from a slow storage
- **WHEN** the read of a run file or a comment's file ends in the storage's slow
  verdict
- **THEN** the answer is 503 `storage-slow` with `Retry-After`; with the run
  file's error answered by the ingest's own writer the cell reds on the 429

#### Scenario: A file that is gone keeps its 404
- **WHEN** the object is absent from the storage, or its frame is rejected at
  the open
- **THEN** each route answers its own 404, byte-identical to the standing one

#### Scenario: A run file's row in the app
- **WHEN** a run file's row on the report is answered 503
  `storage-cold-unavailable`
- **THEN** the row shows the server's message and offers Retry; under the 404 it
  shows the 404's words and offers none
