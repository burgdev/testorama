# Design: add-storage-backpressure

THE LAWS THIS DESIGN KEEPS: A4 (behaviour and acceptance; code by symbol;
test mechanics the implementer's); A16 (one class, one change; the items
it returns are named in the proposal); A18 (no pixel moves); hard rule 4
(no migration); hard rule 5 (the docs ship). The pins are in section 9 and
two in their sections (1, 2); the decisions in section 10, the zone in 11.

## 1. Where the limit lives: the wire

A `Put` is not one request (the proposal's fact: five 8 MiB parts at a
time above 16 MiB) and the SDK's retries are new requests; a gate around
the `Storage` method would bound CALLERS, not writes. So the gate sits
in the S3 client's transport, a `RoundTripper` wrapping the SDK's
(installed by `openS3` through `s3.Options.HTTPClient`), classifying by
METHOD: PUT, POST (the multipart's create and complete) and DELETE take
a slot; GET and HEAD never do. One gate per `*S3`, hence per process.

THE RULE FOR READS. Reads take no slot and never wait: a burst of report
refreshes must not make an ingest answer 429 for a read load, and a
report page must not queue behind uploads. Reads get the budgets and
the retries (section 2) and nothing else.

THE BOUNDED WAIT. `(*Gate).acquire` waits up to `inflight_wait` for a
slot and then answers `storage.ErrBusy` without sending: the error
implements `RetryableError() bool` as false, so the SDK's retryer
refuses it, and the caller's own retry, the client's, is the backoff.
The slot is taken before the attempt's budget starts and released when
the response body closes or the attempt fails.

THE ADMISSION IS A RESERVATION. `(*ingest.Service).process` calls
`Options.Admit` (wired by the server from `storage.GateOf(st)`; nil for
fs and bare constructors) before `commitBatchRetryBusy` opens the
transaction: `(*Gate).Reserve` takes k slots with the bounded wait
(k = `min(max_inflight, the uploader's part concurrency)`, the
uploader's `Concurrency` set to k when the gate is on), answers
`ErrBusy` without them (the `admission` 429, NOTHING written), and
holds them until the transaction ends, commit or rollback; the
transaction's own writes (the pack PUT and its parts, k at a time;
today's raw puts) run under the reservation and are never refused and
never wait, so the writer is never parked on a slot (packs' R3). The
post-commit attachment pass takes slots as ordinary writes (the `gate`
429). The client's sentence rules the order: "A storage that is slow
should slow down uploads (429/`Retry-After` to the client), not fail
batches with 500." Pin, THE RESERVATION: the fake holds every other
slot; a batch reserves k and its transaction's PUT lands with no
`ErrBusy`, the high-water at most `max_inflight`; a second batch in the
same window answers the `admission` 429. Mutant: the reservation
released at the probe, the first batch reds at stage `gate`.

## 2. The budgets and the retries

THE SDK's AMBIENT DEFAULTS (the proposal's facts): three attempts about
25 ms and 50 ms apart, no backoff at all; no request timeout; a
cancelled context never retried (`NoRetryCanceledError`).

THE RETRYER, CONFIGURED (one retry layer, at the wire, covering every
request the SDK issues, the parts and the control requests alike):
`retry.NewStandard` with `MaxAttempts` 4, `BaseDelay` 500 ms,
`MaxBackoff` 8 s, the SDK's full-jitter formula and token bucket kept
(500 tokens, 14 a retry, 5 a throttled retry, 1 back per success: a
retry storm is self-limited, and a dry bucket ends the op with
`RetryQuotaExceededError`, classified slow). Retried: 500, 502, 503,
504; connection errors and timeouts; the throttle codes (`SlowDown`,
`Throttling`, `RequestLimitExceeded`, the unmodelled 429). WHY: expected
waits of 0.25 s, 0.5 s and 1 s give a saturated disk the 1.3 s its p95
asks for without adding a second to a healthy request that met a blip;
the 8 s cap is unreachable at three retries and bounds the formula.

THE PER-ATTEMPT BUDGETS (the transport derives `context.WithTimeout`
per request for every class but GET; its `ResponseHeaderTimeout` covers
every request): put 30 s + 1 s per MiB of body (an 8 MiB part 38 s, the
16 MiB single-PUT ceiling 46 s); head 10 s; delete 10 s; post 30 s (the
multipart's control requests); list 60 s; get 30 s to its first byte,
the stream keeping the caller's context alone (a GET's budget on its
context would cut a long download). WHY: the client measured a
saturated PUT p95 at 1.3 s and a healthy one at 0.2 s; 30 s says "not
answering", never "slow"; 1 MiB/s is the body floor; HEAD and DELETE
are metadata round-trips; a LIST page carries a thousand keys. A budget
hit is a timeout error (`Timeout()` true), retried by the SDK inside
the remaining attempts.

THE MULTIPART's SHARE. The uploader's `Concurrency` is `min(5,
max_inflight)` when the gate is on (5 when off), and a part request's
wait at the gate is its own budget, not `inflight_wait`: the parts of
ONE object never refuse each other. A pin: the fake delays each part
300 ms at `max_inflight` 2; one 40 MiB object lands, the high-water at
most 2, no `ErrBusy`; mutant: the five-at-a-time uploader restored, the
object fails busy.

NEVER RETRIED: a cancelled or expired CALLER context (the SDK's own
rule, and `(*S3)` returns the caller's `ctx.Err()` unwrapped of every
storage verdict: never busy, never slow, never a 429); a 4xx outside
408 and 429; the gate's `ErrBusy`.

THE CLASSES. `storage.ErrBusy` (the gate) and `storage.ErrSlow` (the
last attempt's failure: a timeout, a 5xx, a connection error, a dry
retry bucket) wrap their cause; `storage.Classify` names the class (the
storage delta's eight) for the series and the logs; `ErrNotFound` stays
`ErrNotFound` (a read's normal answer).

## 3. The batch's life against the client

THE RULING FROM THE TREE: the ingest outlives the request once accepted;
the client's timeout does not grow. The server already detaches the
lifetimes it owns (`lifecycleCtx`, the planes' `AfterFunc` derivations)
and the CLI's shutdown uploads on a fresh context because an upload on a
cancelled one "would fail with context canceled instead of landing"; a
longer `--timeout` would only make the client wait longer for an answer.

THE SHAPE. The three upload routes read the body and check the cap on
the request as today, then call ONE helper: the batch runs on
`context.WithoutCancel(r.Context())` (the values kept) under
`context.WithTimeout(…, IngestBatchTimeout)` whose cancellation
`context.AfterFunc` ties to the server's `baseCtx`, in a goroutine the
server counts; the handler selects the result, or `r.Context().Done()`
and returns without writing. The two Info lines are the ingest delta's
(project, files, ref; then outcome, batch id, testrun). An accepted
batch lands whatever the client does; the retry converges: every file
answers noop.

THE BUDGET. `[ingest] batch_timeout`, default 10 m, validated at boot to
be at least 1 s and LESS than `[ingest] heartbeat_timeout` (the error
names both spellings): ten minutes bound the detached goroutine's life
and the budget a 429 can be owed on, ride a twenty-fold slowdown of a
50-file batch (about 21 s at the saturated p95), and stay under the
15 m lease grace so a detached batch never outlives its run's lease.
The budget expiring is the `storage-slow` 429, logged `ingest: batch
budget exhausted` (Warn, once a minute).

THE 429s: ONE CODE, THREE STAGES, counted on
`testorama_storage_backpressure_total{stage}`: `admission` (the
reservation: "the object storage is slow or saturated; the batch was not
accepted"), `gate` (a write's `ErrBusy` mid-batch) and `budget` (`ErrSlow`
after the retries, or the batch budget; the in-transaction message says
nothing was indexed, and raw objects already written stay and are reused
by the retry). `Retry-After` is `inflight_wait` rounded up to whole
seconds, the one number the operator tunes. The refusal and the
mid-batch failure log at Warn at most once a minute per stage.

THE OUTCOME AND THE MESSAGE OF A MID-BATCH 429. The batch outcome is decided
by whether the write transaction rolled back, never by the status: the
`admission` 429 counts `rejected` (nothing written); a `gate` or `budget`
429 inside the transaction counts `rolled_back` and its message says nothing
was indexed; a `gate` or `budget` 429 from the post-commit attachment pass
counts `committed` (the transaction did land) and its message says the
results were indexed, the attachments did not land, and re-sending the same
batch completes them. `Ingest counters count committed work` is MODIFIED for
it (its rolled-back scenario gains the storage gate's 429).

WHY 429 AND NOT 503. The client asked for "429/`Retry-After`": a
saturated write gate IS a rate limit on the writers, the sense every
other 429 in this tree has; a read's `ErrSlow` answers 503
`storage-slow` with the same header (a reader slows nothing down). The
SQLite class keeps its 503 `storage-busy` (another plane, the DB writer).

ONE WRITER. `(*ingest.Service).internalErr` builds the envelope for the
ingest; `(*Server).writeErr` classifies `storage.ErrBusy` and
`storage.ErrSlow` reaching any other route the same way, so no route can
500 a slow storage.

CLOSE. The detached ingests are a plane that writes to the database:
`Close` cancels them through `baseCtx` and waits on their count for at
most `ingestCloseWait` (10 s), after the tus pool's wait; a cancelled
ingest ends at its next request. The `Server.Close` requirement is
MODIFIED for it (three replaced spans; the worst case 25 s).

## 4. The metrics

THE INTERFACE PLANE (every backend; `MeteredStore`):
`testorama_storage_op_duration_seconds{backend, op}` (a histogram; the
storage duration buckets run 5 ms to 120 s: the healthy PUT (0.2 s) and
the saturated one (1.3 s) fall in different buckets, and the 30 s
budget, the 38 s part and the 46 s ceiling sit inside),
`testorama_storage_op_bytes_total{backend, op}` (put: the body bytes;
get: the bytes the caller read, counted when the body closes),
`testorama_storage_op_errors_total{backend, op, class}`
(`storage.Classify`). The existing `testorama_storage_ops_total
{backend, op, outcome}` stays, its op vocabulary (`put`, `get`,
`exists`, `delete`, `list`; `put_if_absent` leaves with
`fix-storage-trust-registered-blobs`) kept on every new interface
series: the `exists` op IS the client's "head".

THE WIRE PLANE (S3 only; the transport reports through an interface
`storage` defines and `obs` implements, since `storage` must not import
`obs`): `testorama_storage_s3_requests_total{method, outcome}` (method:
`put`, `head`, `get`, `delete`, `post`; outcome: `ok` or the class),
`testorama_storage_s3_request_duration_seconds{method}`,
`testorama_storage_s3_retries_total{method}` (the SDK's own record,
`retry.GetAttemptResults`, read after each call by an API-options
middleware), `testorama_storage_s3_inflight{class="write"|"read"}` (a
gauge). The gate keeps its high-water mark for the tests.

THE INGEST PLANE: `testorama_ingest_batch_objects_written{project,
outcome}` and `testorama_ingest_batch_bytes_written{project, outcome}`
(custom buckets: objects 0, 1, 2, 5, 10, 25, 50, 100, 250, 500, 1000,
2500, 5000; bytes 1e3 to 1e9 by tens), observed at the end of EVERY
attempt that reached the store stage with its outcome (committed,
rolled_back, rejected): the objects a rolled-back batch wrote are the
client's churn, and they are the ones to see.

THE CAPPED LAW. Every new vec is a `Capped*Vec` on the one limiter and
the one `testorama_metric_series_capped_total` warning: backend (2) x
op (6) x outcome (3) x class (8), method (5) x outcome (9): tens of
series; the two ingest histograms carry `{project}` like every ingest
histogram, three outcomes each. No run id, key or filename is a label.

THE TALLY AND THE RUN. `storage.WithBatchTally(ctx)` hands the batch's
context a `*BatchTally` the metered store adds to on every write op;
`IngestBatch` opens one and observes it in its deferred block.
`storage.WithTestRun(ctx, id)` stamps the resolved testrun; the store
and the transport read it per op, so the p95 window can name the run.

THE WARN (the storage delta's third requirement states the law). The
mechanics: per S3 method, a ring of the window's (time, latency, testrun)
samples, evaluated at the first sample after each one-minute boundary (no
goroutine); the p95 is the ceil of 0.95 n, 1-based; the line's law is slog,
camelCase keys, the package prefix; the threshold reaches the metrics
through `SetStorageSlowThreshold` at the server's construction.

## 5. The client

THE ADAPTIVE SIZE (words a test can pin). `agent.liveSize` starts at
`min(50, batchFiles)` and doubles after TWO consecutive batches answered
2xx within 2 s each, up to `--batch-files` (the ceiling, default 500 on
`run` and `watch`; `upload`'s own flag does not move); a slow 2xx resets
the consecutive count without shrinking. On a 429 `storage-slow`
`postBatch` does NOT re-send the body: the cli delta's path (the files
to the pending head, `liveSize` halved to a floor of 10, the next flush
at `now + max(Retry-After, 1 s)`, the once line, the `throttled` event
with `retryAfter` and the new `batchFiles`).

THE SHARED RETRY. `Retry` (`internal/commands/watch.go`) keeps its
attempts, base delay and 30 s cap; its wait becomes `backoff x (1 +
U[0, 0.5])`, raised to `APIError.RetryAfterSeconds` when larger (the
apiclient captures it from the header as `BatchCap`; capped at 30 s, the
import lane's `retryAfterCap`). Other retryable answers re-send the
same body; the six attempts and the journal are unchanged.

WHY THE CEILING AND NOT THE AGE. At the client's rate (about seven
results a second) batches flush at `--batch-wait`, so the ceiling moves
nothing until a burst; the lever at a low rate is the max age, a ruling
on the live view's lag this change returns to the owner. The docs name it.

## 6. The other callers (returned)

Returned as `classify-storage-busy-slow-other-callers` (named in the
proposal): the jobs, the tus promote and the volume watcher keep today's
behaviour on a busy or slow storage; the gate and the budgets reach them.

## 7. The settings (the config's law)

Four keys, boot-time like the storage URL, through every layer the law
has: the mirror struct's field with an operator-facing doc comment
(`internal/config/cfgfile/file.go`: the hover and the generated
reference), `cfgfile.KeySet`, the exporters (`export.go`: `ExportTOML`,
`ExportJSON` and `ExportEnv`, beside `disk_cap` and `heartbeat_timeout`),
the file overlay (`file.go`), `defaultConfig` and `applyEnv` with the
validation (`config.go`), the schema hints, defaults and minor bump
(`schema.go`, 1.8 to 1.9), the two goldens, the docs table.

| Key | Env | Default | Validation |
| --- | --- | --- | --- |
| `[storage] max_inflight` | `TESTORAMA_STORAGE_MAX_INFLIGHT` | 8 | an integer, 0 or more (0 = off) |
| `[storage] inflight_wait` | `TESTORAMA_STORAGE_INFLIGHT_WAIT` | 2s | a duration, 100ms or more |
| `[storage] slow_p95_ms` | `TESTORAMA_STORAGE_SLOW_P95_MS` | 1000 | an integer, 0 or more (0 = the WARN off) |
| `[ingest] batch_timeout` | `TESTORAMA_INGEST_BATCH_TIMEOUT` | 10m | a duration, 1s or more, under `heartbeat_timeout` |

The client's spelling `TESTORAMA_STORAGE_MAX_INFLIGHT` is carried
verbatim. The storage receives the three through `storage.OpenWith(raw,
storage.OpenOptions)` (`Open` stays as `OpenWith(raw, OpenOptions{})`;
`(*config.Config).StorageOptions` builds the struct: `config` may import
`storage`, never the reverse); the six production call sites pass it.

## 8. The fake S3 (the ruling)

Garage has no latency injection and `tc netem` is not portable. The
deterministic legs run against a fake (task 1.0: an `httptest.Server` with
per-request delays, a failure script and in-flight counters) driving the
REAL SDK client, gate, retryer and budgets. Garage keeps the wire's truth:
the request-count assertion and a throttled run at `max_inflight` 2 and 1.

## 9. The pins and their mutants (A4)

1. THE LIMIT HOLDS. The fake delays every PUT 50 ms; 200 puts from
   eight workers at `max_inflight` 2 land and the fake's high-water is
   at most 2. Mutant: the acquire removed, the high-water exceeds 2.
2. THE BOUNDED WAIT. One holder takes the only slot, `inflight_wait`
   200 ms; three more puts answer `ErrBusy` within about 200 ms each
   and the fake sees nothing of them. Mutant: the wait unbounded.
3. READS NEVER WAIT. The same holder; a `Get` and an `Exists` on the
   fast fake answer within milliseconds. Mutant: reads take slots.
4. RETRIES AND JITTER. The fake fails attempts one and two of every PUT
   with 503; 200 puts land; three attempts per key; the first gap in
   (0, 500 ms], the second in (0, 1 s], with at least a tenth of each
   gap under a quarter of its range and a tenth over three quarters; a
   `SlowDown`-coded first failure puts the first gap in (0, 1 s].
   Mutants: attempts 2 (no third attempt); the jitter removed.
5. THE BUDGETS. The fake hangs a DELETE 30 s; it answers `ErrSlow` of
   class `timeout` within 4 x 10 s plus the backoffs; a caller
   cancelled mid-PUT gets `context.Canceled` within milliseconds, one
   attempt counted. Mutants: the budget removed; the caller's
   cancellation kept off the attempt's context.
6. THE ADMISSION. The gate saturated for the test's life; `IngestBatch`
   answers 429 `storage-slow` with `RetryAfterSeconds` the rounded wait;
   the fake saw zero requests and the DB has no row; the service is
   built through `server.NewWithOptions` so a `GateOf` that stops short
   of `*S3` reds it. Mutant: the reservation removed, the batch walks
   into the gate.
7. THE 429 END TO END. The server on the fake (200 ms a PUT,
   `max_inflight` 1, `inflight_wait` 100 ms); three concurrent 20-file
   batches; at least one 429 with `Retry-After: 1`; every file in the
   DB exactly once at the end. Mutant: the classification removed.
8. THE CLIENT RETRIES. The agent's `postBatch` against a server that
   answers 429 `storage-slow` twice then 200: the files return to the
   pending head, the next flush waits at least the `Retry-After`, the
   sizes read 50, 25, 12 (10 next), the line prints exactly once, the
   batch lands; a 503 re-sends the same body after `max(backoff x (1 +
   U), Retry-After)`. Mutants: the header ignored; the line per 429.
9. THE ADAPTIVE GROWTH. A server answering in 100 ms: the sizes read
   50, 50, 100, 100, 200, 200, 400, 400, 500, 500, 500; one slow (3 s)
   answer resets the consecutive count without shrinking. Mutant:
   growth without the two-fast rule (the second batch reads 100).
10. THE ACCEPTED BATCH SURVIVES. The fake delays a PUT 300 ms; the
    request is cancelled after the fake sees the first PUT; the results
    are in the DB, `ingest_batches_total{outcome="committed"}` gained
    one and `rolled_back` none, no ERROR line, the two Info lines.
    Mutant: the ingest on `r.Context()`.
11. THE METRICS. One batch of ten results and three attachments on the
    fake (after both siblings: one pack PUT and three blob PUTs): the
    interface counters gain put 4, the duration counts the same,
    `op_bytes_total` the bytes; the wire plane reads put 4, head 0, post
    0, retries 0; `ingest_batch_objects_written{outcome="committed"}`
    one sample of 4. Mutant: the tally skips the pack PUT (3).
12. THE WARN. `slow_p95_ms` 200, every PUT 300 ms; 25 puts in one
    minute and the first PUT of the next minute: one WARN with
    `op=put`, `p95Ms` at least 300, `thresholdMs` 200 and the testrun
    id (the closed minute's); more puts in the same minute add none;
    the next minute's 25 puts and the minute after's first PUT add a
    second; a minute with 19 adds none. Mutants: the rate limit
    removed; the stamp removed; the minimum removed.
13. CLOSE WAITS. A detached ingest in flight at `Close`; `Close` returns
    after it ended, within the bound, and no goroutine of it remains
    (the Close test's own shape). Mutant: the wait removed.
14. GARAGE. 2,000 small objects at `max_inflight` 2 all land;
    `s3_requests_total{method="put", outcome="ok"}` reads 2,000, `head`
    0, `retries_total` 0, the high-water at most 2; the throttled run at
    1 holds the high-water at 1 and lands all. Mutant: a HEAD before
    each Put.
15. THE CONFIG. File and env precedence; a negative `max_inflight` and
    a `batch_timeout` at or over `heartbeat_timeout` each fail boot
    naming both spellings; the schema golden reads 1.9.0; `config
    export` prints the four. Mutants: the cross-key guard removed (a
    `batch_timeout` at the heartbeat boots); an env name misspelled (the
    env set changes nothing).

## 10. The decisions (what the facts were silent on), RULED for now

Each with its why in its section: 1. the wire holds the limit, not the
method (1); 2. reads unbounded (1); 3. the SDK's retryer configured, not a
module loop (2); 4. the budgets per attempt on the context, GET excepted
(2); 5. detached, not a longer client timeout; 10 m under the lease grace,
validated against it (3); 6. 429 for writes, 503 for reads, one code; the
client's ask rules the writers' status (3); 7. `Retry-After` is
`inflight_wait` rounded up: the one number an operator tunes, and the honest
"the wait you would need" (3); 8. the interface plane keeps its op
vocabulary, the wire plane speaks methods (4); 9. per-batch writes observed
on every attempt with its outcome; the WARN evaluated lazily (4); 10. the
ceiling 500, the age unchanged (a ruling on the live view's lag, returned),
growth needs two fast batches, only a 429 shrinks (5); 11. boot-time
settings, no dir mirror, no hot gate; the fake for the deterministic legs,
Garage for the wire (7, 8); 12. the admission a reservation, not a probe
(1); 13. the multipart's parts never refuse each other (2); 14. a mid-batch
429's outcome read off the transaction, never the status (3).

## 11. The zone, the shared files, the order

THE ZONE: `internal/storage` (the gate and the transport in new files beside
`s3.go`, the classes, `OpenWith`, `GateOf`, the stamp and the tally, the
fake and the legs), `internal/obs` (the series, the metered store, the
reporter, the window), `internal/ingest/service.go` (the admission, the
classification, the tally, the stamp), `internal/server` (`handlers.go`,
`server.go`, `openapi.go`, tests), `internal/config` (the law's files and
goldens), `internal/apiclient/client.go`, `internal/commands` (`watch.go`,
`run.go`, tests), `api/openapi-v1.json`, `schemas/config.v1.json` and
`schemas/config.latest.json`, the dated docs artifact
`docs-site/static/openapi-specs/2026-11-09.json` (recut with the rolling
spec by `just openapi`; whoever lands last regenerates both), and five docs
pages.

THE SHARED FILES, each one seam: `server.go` (the wiring in
`NewWithOptions` and the wait in `Close`), `config.go` and `schema.go`
(the law's own files), `watch.go` (the shared `Retry`), the six
`storage.Open` sites (`cmd/testorama-srv/serve.go`,
`cmd/testorama-srv/jobs.go`, `internal/commands/full/serve.go`,
`internal/commands/full/job.go`, `internal/commands/full/doctor.go`,
`internal/commands/full/upload_duplicates.go`).

THE ORDER: storage, config, obs, ingest, server, the client, the docs;
focused cells per step, `dev lint` once at the end.
