## MODIFIED Requirements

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
`Server.Close` SHALL first let the detached ingests finish within its
shutdown grace, and only then cancel those still running with the
server's lifecycle and wait for them within its bound (the
`Server.Close` requirement states both). A batch the server's lifecycle cancels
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
- **WHEN** `Close` cancels an accepted batch still in flight when its
  shutdown grace ends, while its client is still connected
- **THEN** the client receives the 503 `shutting-down` with
  `Retry-After`, the log carries one Warn line naming the cancellation
  and no ERROR line, the batch counts `rolled_back` and nothing was
  indexed; a cancellation answered as an internal error reds it with an
  ERROR line and a 500
