# storage Specification (delta)

## ADDED Requirements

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
gate per process). The two settings are boot-time like the storage URL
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

### Requirement: Storage requests time out and retry with jitter

Every S3 request SHALL run on a per-attempt budget by op class: put 30
seconds plus 1 second per MiB of body, head 10 seconds, delete 10
seconds, post 30 seconds (the multipart's control requests), list 60
seconds, and get 30 seconds to its first byte (the
body stream keeps the caller's context as its only bound). The SDK's
standard retryer SHALL be configured, not left ambient: 4 attempts, a
full-jitter exponential backoff of 500ms doubling to an 8s cap (a
throttle-class answer starting at 1s), its token bucket kept. The
retried classes SHALL be 5xx answers, timeouts and connection errors,
and throttling answers (429, `SlowDown`, `RequestLimitExceeded`, the
SDK's throttle codes). NEVER retried: a cancelled or expired caller
context (the caller gets its own context error, never a busy or slow
verdict), a 4xx outside 408 and 429, and the gate's `ErrBusy`. The last
failure after the retries SHALL answer `storage.ErrSlow` wrapping its
cause, and `storage.Classify` SHALL name every storage error's class:
busy, timeout, throttled, server, client, not_found, canceled, other.

#### Scenario: Retries with jitter on a 503
- **WHEN** the backend answers 503 to the first two attempts of every
  PUT and 200 to the third
- **THEN** each object lands on its third attempt; the gap before the
  second attempt lies in (0, 500ms] and the gap before the third in
  (0, 1s], each spread over its range (at least a tenth of the samples
  under a quarter of the range and a tenth over three quarters); the
  attempts set to 2 reds it with no third attempt, the jitter removed
  reds the spread

#### Scenario: A throttling answer backs off from one second
- **WHEN** the first attempt answers 503 with the `SlowDown` code
- **THEN** the gap before the retry lies in (0, 1s]

#### Scenario: The budget ends a hung request
- **WHEN** the backend accepts a DELETE and never answers
- **THEN** the call answers `ErrSlow` of class timeout within four
  budgets plus the backoffs (about 40 seconds for a 10-second budget);
  the budget removed reds it

#### Scenario: A cancelled caller is never retried
- **WHEN** the caller's context is cancelled while a PUT is in flight
- **THEN** the call returns the caller's context error within
  milliseconds and the backend counted exactly one attempt for that
  key; the caller's cancellation kept off the attempt's context
  reds it: the call outlives the cancel and answers

#### Scenario: A large body gets its floor
- **WHEN** a 16 MiB object uploads as one PUT
- **THEN** its budget is 46 seconds (30 plus 16), and an 8 MiB part's
  is 38

### Requirement: Storage backpressure is measured and its p95 warned

The server SHALL expose, every series through the capped vectors (the
series cap and `testorama_metric_series_capped_total`): per interface
op `testorama_storage_op_duration_seconds{backend, op}`,
`testorama_storage_op_bytes_total{backend, op}` and
`testorama_storage_op_errors_total{backend, op, class}` (the op
vocabulary of `testorama_storage_ops_total` kept, `exists` being the
HEAD); per S3 wire request `testorama_storage_s3_requests_total{method,
outcome}`, `testorama_storage_s3_request_duration_seconds{method}`,
`testorama_storage_s3_retries_total{method}` and
`testorama_storage_s3_inflight{class}` (method one of put, head, get,
delete, post); and the refusals
`testorama_storage_backpressure_total{stage}`. The in-flight gauge SHALL
move on a reservation's take and release too, not only on a write's end
(an ingest-only process reads its reserved slots while the transaction
runs). No testrun id, key or filename SHALL be a label, and every series
SHALL carry exactly its declared labels. The server SHALL log ONE WARN per S3 method
per one-minute window when the p95 of that method's requests completed
in the window exceeds `[storage] slow_p95_ms`
(`TESTORAMA_STORAGE_SLOW_P95_MS`, default 1000; 0 = off) with at least
20 requests: `storage: s3 <method> p95 over threshold` with `backend`,
`op`, `p95Ms`, `thresholdMs`, `window`, `requests`, `testRun` (the run
with the most requests in the window, its id as every log line prints
it) and `runs`. The window SHALL be evaluated at its boundary on the
next request (no goroutine). A negative `slow_p95_ms` fails at boot.

#### Scenario: A slow method warns once per window
- **WHEN** `slow_p95_ms` is 200, every PUT takes 300ms, 25 puts land in
  one minute and the first PUT of the next minute arrives
- **THEN** exactly one WARN carries `op=put`, `p95Ms` at least 300,
  `thresholdMs` 200 and the testrun id (the closed minute's); more puts
  in the same minute add none; the next minute's 25 puts and the minute
  after's first PUT add a second; a minute with 19 adds none; the rate
  limit removed reds the first count, the stamp removed reds the
  testrun, the minimum removed reds the 19

#### Scenario: The wire counts the requests the backend saw
- **WHEN** a batch writes ten objects and three blobs through the S3
  backend
- **THEN** `s3_requests_total{method="put"}` reads 13 and `retries_total` 0
  (a HEAD before a Put is `fix-storage-trust-registered-blobs`'s P16,
  not this count); a retry added reds `retries_total`

#### Scenario: A refusal is counted by its stage
- **WHEN** a batch is refused at the admission and another fails at the
  gate mid-batch
- **THEN** `storage_backpressure_total{stage="admission"}` and
  `{stage="gate"}` each gained one

#### Scenario: The gauge follows the reservation
- **WHEN** an admission reserves k slots and a write runs under it
- **THEN** `s3_inflight{class="write"}` reads k from the take (before
  any wire request), stays k through the reservation's writes, and
  returns to the gate's count at the release; the take's report or the
  release's report removed reds it

#### Scenario: No label names a testrun, a key or a file
- **WHEN** the vectors of every series above are read
- **THEN** each carries exactly its declared labels; a testrun id, a key
  or a filename added as a label reds it by name
