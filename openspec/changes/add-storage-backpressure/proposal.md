# add-storage-backpressure: the slow storage's behaviour end to end

## Why

The client's report (Dec 22, alpha.6, forwarded by the owner verbatim in
`user-report-1222-ingest-s3-churn.md`): on an HDD-backed Garage (RAID 5
over three 5400 rpm WD Red disks, ARM64, 4 GB) a live upload made the
NAS 96 % busy, PutObject p95 rose from 0.2 s to 0.8-1.3 s and block
writes to 1.4-3.3 s, every other user of the same S3 got slow, and two
batches failed with `ingest internal error ... storage: s3 put "...":
operation error S3: PutObject, StatusCode: 0, canceled, context
canceled`. The master verified the client's cause 4: the S3 request has
no timeout and no retry of its own, and the ingest runs on the batch
request's own context, so the client's 60 s timeout cancels a PUT
mid-flight and the batch answers 500.

This change is the third of three the master grouped from the report
(A16). It takes the client's P1 "limit S3 concurrency and back off",
the P1 "metrics", the P2 "client", and the REQUEST-COUNT and
BACKPRESSURE halves of the client's "Test". The client's words are spec
content and are carried into the deltas verbatim where they rule.

## What the tree does today (the facts, verified at `main` c4137882)

- `openS3` (`internal/storage/s3.go`) builds the client on the SDK's
  ambient defaults: the standard retryer with THREE attempts (one try and
  two retries), the 2026 backoff formula `rand x min(b x 2^i, 20 s)` with
  `b` = 50 ms for an ordinary failure and 1 s for a throttle-class code,
  and a token bucket of 500 (a retry costs 14, a throttled retry 5); the
  transport dials in 3.1 s and negotiates TLS in 3.1 s (the standard
  defaults mode), keeps idle connections 90 s, and has NO overall request
  timeout and NO response-header timeout (the 2026 read timeout is
  opt-in by `AWS_ENABLE_DEFAULT_SOCKET_TIMEOUT_2026`). A stalled S3 hangs
  a PUT until the caller's context ends. The SDK never retries a
  cancelled context (`NoRetryCanceledError` heads its retryable set).
- The multipart path: `transfermanager.New(client)` with 8 MiB parts and
  FIVE concurrent part uploads per object above 16 MiB: one `Put` call is
  up to five concurrent wire writes.
- `stageRawFiles` (`internal/ingest/service.go`) runs up to eight
  workers INSIDE the batch's open write transaction (`commitBatch`
  opens it before the staging): its puts' wall time is writer-hold
  time. The post-commit attachment pass (`storeAttachments`) runs its
  eight workers after the commit.
- The three upload routes (`internal/server/handlers.go`) call
  `IngestBatch` on `r.Context()`: the client's timeout cancels the
  ingest; `internalErr` answers the opaque 500 for everything but the
  SQLite busy class (503 `storage-busy` + `Retry-After`, B5-04).
- The client: `postBatch` retries the same body through `Retry(ctx, 6,
  500 ms, ...)`, a doubling wait with no jitter and no `Retry-After`
  (the apiclient does not read the header); after six failures the files
  go to the offline journal. `--batch-files` defaults to 50 on `run` and
  `watch`, `--batch-wait` to 2 s, `--debounce` to 500 ms; `run`'s
  `--timeout` to 60 s.
- The metrics: `testorama_storage_ops_total{backend, op, outcome}` (a
  counter, no latency, bytes or error class); every ingest histogram
  carries `{project}`; every series goes through the capped vectors (the
  20k-series law, `internal/obs/limiter.go`).

## What changes

1. THE LIMIT (`storage`): a per-process bound on concurrent storage
   WRITES at the wire (`[storage] max_inflight`, env
   `TESTORAMA_STORAGE_MAX_INFLIGHT`, default 8, 0 = off): every S3
   request whose method mutates (PUT, POST, DELETE) takes a slot before
   it is sent and waits for one at most `[storage] inflight_wait`
   (`TESTORAMA_STORAGE_INFLIGHT_WAIT`, default 2 s); a request that gets
   none answers `storage.ErrBusy` and is never sent. Reads (GET, HEAD)
   never take a slot: the 429 an ingest owes is a function of the write
   load alone.
2. THE TIMEOUT AND THE RETRY (`storage`): every S3 request runs on a
   per-attempt budget by op class (put 30 s + 1 s per MiB of body, head
   10 s, delete 10 s, post 30 s (the multipart's control requests), list
   60 s; get 30 s to its first byte through the
   transport's response-header timeout, the stream keeping the caller's
   context), and the SDK's retryer is configured, not ambient: four
   attempts, a 500 ms full-jitter backoff doubling to an 8 s cap (the
   throttle class starts at 1 s). A cancelled caller is never retried
   and never answers busy or slow.
3. THE BATCH's LIFE (`ingest`, `server-ops`): the three upload routes
   run the batch on a context detached from the request once the body is
   read (`context.WithoutCancel` plus `[ingest] batch_timeout`,
   `TESTORAMA_INGEST_BATCH_TIMEOUT`, default 10 m, under the lease
   grace); the client going away no longer cancels an accepted batch,
   and `Server.Close` cancels and waits for the detached ingests like
   its other writing planes. A slow storage answers 429 `storage-slow`
   with `Retry-After` BEFORE the batch is accepted (an admission
   reservation at the gate, before the transaction opens) and,
   mid-batch, for a busy gate, an exhausted retry or the batch budget;
   never a 500 for slowness. The server's one error writer classifies
   `storage.ErrBusy` and `storage.ErrSlow` on every route (writes 429,
   reads 503).
4. THE METRICS (`storage`, `server-ops`): per interface op
   (`testorama_storage_op_duration_seconds{backend, op}`,
   `testorama_storage_op_bytes_total{backend, op}`,
   `testorama_storage_op_errors_total{backend, op, class}`), per S3
   wire request (`testorama_storage_s3_requests_total{method, outcome}`,
   `testorama_storage_s3_request_duration_seconds{method}`,
   `testorama_storage_s3_retries_total{method}`,
   `testorama_storage_s3_inflight{class}`), the refusals
   (`testorama_storage_backpressure_total{stage}`), and the writes per
   ingest batch
   (`testorama_ingest_batch_objects_written{project, outcome}`,
   `testorama_ingest_batch_bytes_written{project, outcome}`), all
   through the capped vectors. A WARN with the op and the testrun when
   an S3 method's p95 over a one-minute window exceeds
   `[storage] slow_p95_ms` (`TESTORAMA_STORAGE_SLOW_P95_MS`, default
   1000; 0 = off), one line per method per window.
5. THE CLIENT (`cli`): the live agent's batch size is adaptive (starts
   at 50, doubles after two consecutive batches answered within 2 s, up
   to `--batch-files`, now the ceiling, default 500; halves on a 429
   `storage-slow`, floor 10, the files returning to the pending head and
   the next flush waiting the `Retry-After`); the shared `Retry` honours
   `Retry-After` and spreads its waits with jitter; one stderr line per
   run says the storage is slow. `--timeout` stays 60 s. The docs name
   the levers for a slow storage.
6. THE ACCEPTANCE (design section 9): a fake S3 (an `httptest.Server`
   speaking the subset the module uses, with per-request delays, a
   failure script and in-flight counters) pins the limit, the bounded
   wait, the retries and their spread, the budgets, the 429 end to end
   with the client's retry, the accepted batch that survives a cancelled
   request, the metrics and the WARN; the Garage e2e gains the
   request-count assertion and a throttled run.

## Not this change (returned to the queue by name)

- The hot path's requests (the client's P0 "no write for known content"
  and cause 3): `fix-storage-trust-registered-blobs`. After
  `fix-storage-trust-registered-blobs` lands a blob is one `Put` and no
  HEAD (its P16 pins it): this change's series count whatever the tree
  issues, and its request count is the WRITES plus their retries.
- The object layout (the client's P0 "fewer objects per run"): the raw
  files stay one object each until `add-ingest-batch-packs`.
- The ingest-level Garage harness that feeds ~2,000 Allure results
  through the service and asserts the OBJECT count: `add-ingest-batch-packs`
  builds it (it owns the count); this change's request-count assertion
  is written at the storage layer and moves into that harness when it
  exists.
- The staging inside the write transaction: `stageRawFiles` holds the
  single SQLite writer while its puts run; the reservation (design
  section 1) keeps those puts off the gate's wait, so the writer is never
  parked on a slot; `add-ingest-batch-packs` shrinks the staging to one
  pack PUT inside the transaction (its R3: the writer holds through it),
  and moving the staging out is a change of its own, returned with the
  reasoning.
- The live max-age default (`--batch-wait`, 2 s): the lever that makes
  batches bigger at a low arrival rate is a ruling on the live view's
  lag; this change documents the lever and does not move the default.
- The other callers on a busy or slow storage (the jobs' `busy` outcome,
  the tus promote's `storage-slow` reason, the volume watcher's wait on
  the header): `classify-storage-busy-slow-other-callers`; the wire's
  gate and budgets reach them here, their own classification does not.
- The tus promote's in-place retry on a busy or slow storage (the staged
  bytes are the retry material): a retry queue is its own change
  (`fix-tus-promote-retry`).
- A hot-reloadable gate (the `storage.yaml` mirror): the three storage
  keys are boot-time like the storage URL; returned unless an operator
  asks.
- A bound on reads: reads are unbounded by ruling (design section 2);
  returned with the reasoning.

No pixel moves: the diff under `web/src` is empty, so no UI review is
owed (A18). The docs pages are docs.

## Impact

- Specs: deltas on `storage` (the gate, the budgets and retries, the
  metrics and the WARN), `ingest` (the 429 class, the detached batch,
  the per-batch writes), `server-ops` (`Server.Close` settles the
  detached ingests; the counters requirement's rolled-back scenario
  gains the gate's 429), `cli` (the adaptive live agent; the retry
  policy), `docs` (slow storage documented); no `test-harness` delta:
  the fake S3 is test mechanics, the Garage legs ride `ci-release`'s
  skip law unchanged.
- Code: `internal/storage` (the client construction, the gate, the
  classes, `OpenWith`, the testrun stamp and the batch tally, the fake
  S3 and the Garage legs), `internal/obs` (the new series, the metered
  store's latency, bytes and classes, the p95 window, the wire
  reporter), `internal/ingest` (the admission, the classification, the
  tally and the stamp), `internal/server` (the detached ingest, the
  error writer, the Close wait, the OpenAPI descriptions),
  `internal/config` (four keys through the config's law),
  `internal/apiclient` and `internal/commands` (the client),
  `api/openapi-v1.json`, `schemas/config.*.json` (regenerated) and the
  dated docs artifact `docs-site/static/openapi-specs/2026-11-09.json`
  (recut with the rolling spec by `just openapi`; whoever lands last
  regenerates both), five docs pages.
- Shared files, each with one surgical seam: `internal/server/server.go`
  (the wiring in `NewWithOptions`, the wait in `Close`),
  `internal/config/config.go` and `schema.go` (the config law's own
  files), `internal/commands/watch.go` (the shared `Retry`), the six
  `storage.Open` call sites (the `OpenWith` seam).
- Gates: `openspec validate --strict`; the vocabulary gate; the typos
  gate; the design under 400 lines; no `file:line` citations.
