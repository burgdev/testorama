# add-chunked-uploads: the Block 5 structural fix (B5-01 + B5-02)

## Why

The Block 5 judgment (openspec/changes/add-fable-deep-review/
block-5-evidence.md, VERDICT NOT-HAPPY round 1) named B5-01 "the best
value in the block": one 50k-result batch is ONE write transaction that
holds the SQLite writer 288s (fresh instance, 9k distinct cases) to
1,197.5s (grown instance, 50k distinct cases) — every other write on
the instance stalls behind it, RSS climbs 503→762MB, the WAL grows
65-71MB un-checkpointable mid-tx, and both 50k probe attempts died to
client timeouts that rolled back ALL ingest work (B5-02: no partial
progress, no resume). The FABLE-DECIDED corrections ride as constraints:

- the 288s→1,197s jump is per-testcase workload fan (~5.5× wider
  distinct-case fan in Run B) confounded with DB growth — the slimming
  target is the per-testcase work, i.e. BOUND THE BATCH;
- B5-02 must NOT be fixed by detaching the server tx from the client
  ctx (a detached 20-minute tx would only hide B5-01) — bounded chunks
  that commit independently ARE the cure.

The quick wave (cea4ca0 + 71d53de) already landed compression, the
busy 503s, the commit-counters and the ack cap. This change is tier 2:
CLI chunking + the server cap + the resume seam.

## What changes

1. **B5-01a — CLI chunking** (`internal/commands`): `testo upload
   --results-dir` splits large result sets into bounded chunks against
   the SAME testrun — `--chunk-files` (default 2,000 — the judgment's
   own number, the measured sweet spot at the 50k shape; env
   TESTORAMA_CHUNK_FILES) and `--chunk-bytes` (default 20mb of
   uncompressed file bytes; env TESTORAMA_CHUNK_BYTES), whichever bound
   trips first; `--chunk-files 0` disables chunking (the classic
   single-batch lane). Chunk composition keeps each result file in the
   same chunk as the attachment files it references (the blob-plane
   same-batch classification — no raw double-copies, no registry mirror
   rows); a shared attachment rides its first referencing result's
   chunk (cross-batch linking already tolerates the rest). Each chunk
   is its own batch + commit; intermediate chunks POST with `?live=1`;
   the run finishes when the LAST chunk lands — the existing finish
   semantics ride the final chunk exactly like the URL-streaming lane
   (implicit finish on the last batch leaseless; warm-lease suppression
   then explicit close when the lease handshake is armed). A set that
   fits one chunk uploads exactly as today (one POST, zero wire change).
2. **B5-02 — resume** (`internal/commands` + `internal/ingest` +
   `internal/server`): re-running after a failure resumes — the CLI
   asks the server which content hashes already landed in the run (the
   per-run content-dedup identity, exposed by a new
   `POST /api/v1/projects/{p}/testruns/{l}/uploads/landed` probe) and
   skips those files client-side: already-committed chunks are never
   re-POSTed, so a re-run writes no new upload_files shadow rows for
   landed work (B5-03's should half) and the remaining chunks land.
   The full-resume zero-batch path resolves + finishes explicitly.
   An older server without the endpoint degrades to today's
   idempotent full re-POST.
3. **B5-01b — the server cap** (`internal/ingest` + `internal/server`
   and `internal/config`): the server caps files-per-batch —
   `[limits] max_batch_files` / TESTORAMA_MAX_BATCH_FILES, default
   20,000 (above today's real-world single-batch shapes; the CLI
   chunks at 5,000 by default). A client exceeding it gets a clear 400
   `batch-too-large` naming the cap and the chunking guidance, plus an
   `X-Max-Batch-Files` header; the route check is hot-reloadable, and
   the ingest seam enforces the same cap (boot-time Options) for every
   non-HTTP transport. The CLI adapts: on the 400 it re-chunks below
   the advertised cap and retries once (a unit larger than the cap
   fails with guidance instead of looping).
4. **B5-06's cheap half — the per-batch summary frame**: every
   committed batch emits one `batch.ingested{testrun, batch, files,
   results, counters}` outbox event (additive; the web store's default
   branch ignores it; consumers/MCP can track chunk progress without
   the per-result frames). With chunking, SSE progress becomes
   per-chunk cadence (the silence half of B5-06 closes); full
   per-result frame coalescing stays B5-06's own pass.
5. **The probe** (acceptance, B5-01): the 50k-shape upload through the
   shipped CLI with default flags completes rc=0, and the measured
   writer hold per transaction lands ≤30s p95 (the quick wave's
   `testorama_ingest_writer_hold_seconds` histogram), with the
   resume-after-interrupt and no-shadow-row-multiplier proofs.

## Impact

- Specs: ingest (batch cap, landed-hashes seam, batch event),
  thin-client (dir-lane chunking + resume), live-events (the additive
  batch.ingested event).
- Code zones: `internal/commands` (CLI chunker + chunked lanes),
  `internal/ingest` (cap at the seam + LandedHashes), `internal/server`
  (route validation + the landed route), probe tooling.
- Shared wiring (flagged in the lane report): `internal/config`
  (Limits.MaxBatchFiles + env/file/runtime spellings),
  `internal/auth/routes.go` (one auth-table line), `internal/server/
  openapi.go` (one doc entry), `internal/events` (one const),
  `server.go` route mount, and the two serve wirings
  (`internal/commands/full/serve.go`, `cmd/testorama-srv/serve.go`).
- Not in scope (named for their own passes): B5-01c tx diet (raw Put
  out of the tx, multi-row INSERTs, deferred case layer), B5-06 full
  frame coalescing, B5-08 tree cache, B5-09 Postgres twin + docs.

## Delivered evidence

See tasks.md and the lane report: red tests per task, the chunking
design (thresholds, finish semantics, resume proof), the 50k probe
numbers (writer-hold p95 per chunk), gates output.
