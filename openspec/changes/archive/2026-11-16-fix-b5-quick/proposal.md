# fix-b5-quick: the Block 5 quick-fix wave (judgment tier 1)

## Why

The Block 5 judgment (openspec/changes/add-fable-deep-review/block-5-evidence.md,
VERDICT NOT-HAPPY round 1) fixed a tier-1 order: four cheap, high-leverage
fixes that every Testorama user feels at every scale, before the structural
lanes (B5-01 chunking, B5-01c tx diet) land. Each is backed by a live probe
in the evidence digest:

- **B5-05 (must, wire compression)** — the server ships NO compression
  anywhere: 1.15MB raw entry (~331KB gzipped), 2.9MB report open, 150-161KiB
  defect-tree JSON per refresh (PROBE-FINDING 5-5; §2.6). Worst on the
  Block-0 mobile law's 390 viewport.
- **B5-04 (must, the busy 500s)** — under 8 parallel 2k uploads (an ordinary
  sharded-CI shape) one attempt leaked a SQLITE_BUSY as a client-visible 500
  through the post-commit attachment lane (M2/B3-05), and a state-snapshot
  job plus an analytics lookup failed BUSY (PROBE-FINDING 5-4; §2.3). Any
  non-CLI client sees the 500; the CLI's silent retry hid it.
- **B5-07 (should, the attempt-counters)** — `testorama_ingest_results_total`
  and `batch_duration` count attempts including rollbacks: two dead 50k
  attempts counted 100,000 "results" (PROBE-FINDING 5-7; §2.4). Operators
  sizing a 500-runs/day instance read lies.
- **B5-03 (must half, the false failure)** — the CLI reports FAILURE (rc=2)
  for a batch that committed and was announced: the batch POST ack carries
  ~56k per-file outcomes and exceeds the apiclient 4MiB response cap
  (PROBE-FINDING 5-3; §2.4 Run A), then the retry loop re-POSTs everything.

The two FABLE-DECIDED corrections ride along as recorded context: the
288s→1,197s writer-hold scaling is per-testcase workload fan (~5.5x wider
distinct-case fan in Run B) confounded with DB growth, and the 218k
shadow-row count is directionally trusted but not exactly reconciled — a
re-show must report rows-per-re-POST directly.

## What changes

1. **B5-05 — gzip wire compression** (`internal/server`): one compression
   middleware over the whole handler tree (API JSON + UI statics + docs),
   negotiated on `Accept-Encoding: gzip` (proper q-value parse), applied to
   compressible content types (JSON, text/*, JavaScript, SVG) above a 1KiB
   threshold, with `Vary: Accept-Encoding` on every eligible response.
   EXCLUSIONS (the judgment's named set, enforced at the request path AND
   the content type): the SSE live stream (`text/event-stream`), the
   `/files/` byte plane and run-artifact bodies (opaque/already-compressed
   attachment bytes), and every secret-bearing/token-mint route (BREACH:
   `/api/v1/auth/*`, `/api/v1/me/tokens`, `/api/v1/admin/keys`). Brotli is
   DEFERRED: no stdlib implementation, and adding a dependency needs go.mod
   ownership this lane does not hold.
2. **B5-04 — the busy class surfaces honestly**: residual SQLITE_BUSY maps
   to **503 + Retry-After** (never 500) on the ingest plane
   (`internalErr` classification + the server error writer honoring a new
   `APIError.RetryAfterSeconds`); the post-commit attachment lane gets the
   same bounded `retryOnBusy` the batch seam already has; background jobs
   (`internal/ops` registry — state-snapshot, analytics rollup, GC, quota)
   retry BUSY in place and record a distinct `busy` outcome (warn log +
   counter, next tick retries naturally); the ingest-side standalone
   property/analytics pass retries BUSY the same way.
3. **B5-07 — commit-side counters**: `testorama_ingest_results_total` moves
   from parse-time to post-commit (only committed work counts);
   `batch_duration` observes committed batches only; NEW series
   `testorama_ingest_batches_total{project, outcome=committed|rolled_back|rejected}`
   and `testorama_ingest_writer_hold_seconds{project}` (the B5-01 acceptance
   number becomes a scraped metric). `uploads_total{ok|rejected}` keeps its
   attempt-plane semantics, disambiguated by the new batches counter.
4. **B5-03 — no false failure on landed uploads**: the apiclient response
   cap becomes per-client (`SetMaxResponseBytes`), and the upload lanes size
   it to the batch they just posted (`4MiB + files x 1KiB` per-file ack
   budget): a 56k-file ack (~10MB) no longer trips the 4MiB default, so a
   committed batch can never report failure via the cap, and the cap-exceeded
   re-POST loop (the shadow-row multiplier) loses its trigger.

## The B5-03 split (user-decided, recorded)

The judgment's must half for B5-03 is the FALSE FAILURE (this lane). The
should half — shadow-row dedup (idempotent re-POSTs writing a fresh
upload_files set per attempt) — **rides the B5-01 chunking lane**, which
restructures the batch protocol (chunked POSTs, paged verify) and is the
natural seam for making dedupe-noop re-POSTs row-free. This lane documents
the split; the B5-01 lane owns the rest. The response-slimming variant of
the fix (summary-only acks above a file threshold) is likewise deferred to
that lane — it changes the wire contract (openapi, MCP, web consumers) and
is not quick-wave-shaped.

## Impact

- Files: `internal/server/middleware_compress.go` (new) + tests,
  `internal/server/server.go` (1 wrap, shared wiring, flagged),
  `internal/server/handlers.go` (Retry-After), `internal/ingest/service.go`
  (busy retry, 503 mapping, post-commit counters), `internal/ingest/analytics.go`
  (standalone busy retry), `internal/obs/metrics.go` (new series),
  `internal/ops/jobs.go` (job busy retry + outcome), `internal/apiclient/client.go`
  (per-client cap), `internal/commands/upload.go` (batch-sized cap),
  `internal/db/db.go` (shared RetryOnBusy helper).
- Specs: deltas on static-ui (compression), ingest (busy 503),
  observability (commit-side counters), thin-client (response cap),
  storage-ops (job busy outcome).
- Gates: build + vet + gofmt on touched packages; the touched suites
  (`just testf`); the 8-parallel 2k upload probe (zero 500s); the
  compression probe (before/after wire sizes on the heavy endpoints).
