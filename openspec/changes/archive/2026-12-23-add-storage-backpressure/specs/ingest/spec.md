# ingest Specification (delta)

## ADDED Requirements

### Requirement: A slow object storage answers 429 storage-slow, never 500

A batch SHALL be refused with **429 `storage-slow`** and a `Retry-After`
header BEFORE anything is written when the storage's write gate cannot
spare the batch's reservation through `inflight_wait`: the admission is
a reservation, taken before the batch's transaction opens.
`(*ingest.Service).process` calls `Options.Admit` before
`commitBatchRetryBusy` opens the transaction: `(*Gate).Reserve` takes k
slots with the bounded wait (k = `min(max_inflight, the uploader's part
concurrency)`, the uploader's `Concurrency` set to k when the gate is
on), answers `ErrBusy` without them (the `admission` 429, NOTHING
written), and holds them until the transaction ends, commit or
rollback; the transaction's own writes (the pack PUT and its parts, k
at a time; today's raw puts) run under the reservation and are never
refused and never wait, so the writer is never parked on a slot (packs'
R3). The post-commit attachment pass takes slots as ordinary writes (the
`gate` 429). Mid-batch, a write's `storage.ErrBusy`, a `storage.ErrSlow`
after the retries, and the batch budget's expiry
SHALL answer the same 429, never a 500; the message says whether the
batch was accepted, and the guidance names the retry (ingest is
idempotent) and the CLI's automatic wait. The batch outcome of a 429
SHALL be decided by whether the write transaction rolled back, never by
the status: the `admission` 429 counts `rejected` (nothing written); a
`gate` or `budget` 429 inside the transaction counts `rolled_back` and
its message says nothing was indexed; a `gate` or `budget` 429 from the
post-commit attachment pass counts `committed` (the transaction did
land) and its message says the results were indexed, the attachments
did not land, and re-sending the same batch completes them.
`Retry-After` SHALL be
`inflight_wait` rounded up to whole seconds. Every refusal SHALL be
counted on `testorama_storage_backpressure_total{stage}` (admission,
gate, budget) and logged at WARN at most once a minute per stage. The
server's one error writer SHALL classify `storage.ErrBusy` and
`storage.ErrSlow` on every route: a write answers the 429, a read
answers **503 `storage-slow`** with the same header; no route answers
a 500 for a slow storage. The SQLite busy class keeps its 503
`storage-busy` (the DB writer, another plane).

#### Scenario: A saturated gate refuses the batch at the door
- **WHEN** every slot is held for the whole wait and a batch arrives
- **THEN** the answer is 429 `storage-slow` with `Retry-After` the
  rounded wait, the backend received nothing, the DB holds no row of
  the batch, and the counter's `admission` stage gained one; the
  reservation removed reds it (the batch walks into the gate)

#### Scenario: A busy write mid-batch is a 429
- **WHEN** a batch's third raw write gets no slot within the wait
- **THEN** the batch answers 429 `storage-slow` (stage `gate`), its
  transaction rolled back, the files safe to re-send, no 500 logged,
  and `ingest_batches_total` counts one `rolled_back`; the
  classification removed reds it with a 500, the outcome read off the
  status reds it with `rejected`

#### Scenario: A busy attachment pass after the commit is a committed batch
- **WHEN** a batch's transaction commits and a write of its post-commit
  attachment pass gets no slot within the wait
- **THEN** the batch answers 429 `storage-slow` (stage `gate`), its
  message says the results were indexed and the attachments did not
  land, `ingest_batches_total` counts one `committed`, and re-sending
  the same batch completes the attachments; the outcome read off the
  status reds it with `rejected`

#### Scenario: Under load the 429s and the landed files balance
- **WHEN** three 20-file batches post concurrently against a backend at
  `max_inflight` 1 whose PUTs take 200ms
- **THEN** at least one answer is 429 with `Retry-After`, and once the
  retries land every file is in the DB exactly once

#### Scenario: A read of a slow storage answers 503
- **WHEN** an attachment download's `Get` answers `ErrSlow` after its
  retries
- **THEN** the route answers 503 `storage-slow` with `Retry-After`,
  never a 500

### Requirement: An accepted batch outlives its client's request

The ingest of an accepted batch SHALL outlive its client's request:
once the three upload routes have read a batch's body and checked its
cap, the ingest SHALL run on a context detached from the request (the
request's values kept, its cancellation dropped) under a budget of
`[ingest] batch_timeout` (`TESTORAMA_INGEST_BATCH_TIMEOUT`, default 10m,
minimum 1s, validated at boot to be under `[ingest]
heartbeat_timeout`, the error naming both keys and both env spellings;
the default under a shorter heartbeat follows it at two thirds and
keeps the minimum — a heartbeat whose two thirds is under 1s fails at
boot the same way):
the client going away, timing out or cancelling SHALL NOT cancel the
batch, which lands and is logged (`ingest: client went away; the
accepted batch continues`, then `ingest: batch finished without its
client` with the outcome). The handler SHALL answer a client that
waits as today and SHALL write nothing to a client that left. The
budget's expiry SHALL be the `storage-slow` 429 (stage `budget`),
logged `ingest: batch budget exhausted` at WARN once a minute.
`Server.Close` SHALL cancel the detached ingests with the server's
lifecycle and wait for them within its bound (the `Server.Close`
requirement is modified for it). A batch the server's lifecycle cancels
before it ends SHALL answer 503 `shutting-down` with `Retry-After` — its
message saying whether the results were indexed — with one Warn line and
no ERROR line: a shutdown is not an internal error.

#### Scenario: A cancelled request does not 500 an accepted batch
- **WHEN** a client posts a batch, the backend delays its first PUT
  300ms, and the client cancels its request after that PUT was seen
- **THEN** the batch's results are in the DB,
  `testorama_ingest_batches_total{outcome="committed"}` gained one and
  `{outcome="rolled_back"}` none, no ERROR line was logged, and the two
  Info lines are present; the ingest left on the request's own context
  reds it with a rolled-back batch

#### Scenario: The client's retry converges
- **WHEN** the client re-posts the same batch after its timeout
- **THEN** every file answers noop, no storage write is counted
  (`storage_op_bytes_total` and `s3_requests_total` unchanged) and no
  row is written; a re-write reds the bytes counter

#### Scenario: The budget ends a wedged batch
- **WHEN** a batch's storage calls stall past `batch_timeout`
- **THEN** the ingest ends with the 429 `storage-slow` (stage
  `budget`), its line is logged once a minute, and no goroutine of it
  remains

#### Scenario: The budget over the lease fails at boot
- **WHEN** `TESTORAMA_INGEST_BATCH_TIMEOUT` is set at or above the
  heartbeat timeout
- **THEN** startup fails naming both keys and both env spellings

#### Scenario: The derived budget keeps its minimum
- **WHEN** `[ingest] heartbeat_timeout` is 1s and no `batch_timeout` is
  set
- **THEN** startup fails naming both keys and both env spellings and the
  1s minimum (two thirds of a 1s heartbeat is under it, and no budget of
  1s or more stays under that heartbeat); the minimum's guard removed
  reds it with a 666ms budget

#### Scenario: A shutdown's cancellation is not an internal error
- **WHEN** `Close` cancels an accepted batch mid-flight while its client
  is still connected
- **THEN** the client receives the 503 `shutting-down` with
  `Retry-After`, the log carries one Warn line naming the cancellation
  and no ERROR line, the batch counts `rolled_back` and nothing was
  indexed; a cancellation answered as an internal error reds it with an
  ERROR line and a 500

### Requirement: The writes of an ingest batch are measured

The server SHALL observe, per ingest batch attempt that reached the
store stage, the objects and bytes its storage writes put on the
backend: `testorama_ingest_batch_objects_written{project, outcome}` and
`testorama_ingest_batch_bytes_written{project, outcome}` (outcome
committed, rolled_back or rejected), through the capped vectors. A
rolled-back batch's objects count: they are the churn an operator must
see. The batch's testrun id SHALL ride the batch's context so the
storage meter attributes the ops to it (never as a label).

#### Scenario: A batch of results and attachments
- **WHEN** a batch of ten results and three attachments lands on the
  S3 backend
- **THEN** `testorama_ingest_batch_objects_written{outcome="committed"}`
  gained one sample of the objects the tree wrote (13 today, 4 after
  `add-ingest-batch-packs`) and the bytes histogram the bytes written; a
  tally that skips a write op reds it short

#### Scenario: A rolled-back batch still counts its objects
- **WHEN** a batch writes eight objects and then rolls back
- **THEN** the histograms gain one sample each under
  `outcome="rolled_back"` and none under `committed`
