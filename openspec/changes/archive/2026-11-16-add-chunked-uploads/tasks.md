# add-chunked-uploads tasks

Red-test-first: each task lands with its failing test written before
the fix (red evidence in the lane report). The probe (task 5) is the
B5-01 acceptance bar: writer hold per tx ≤30s p95 at the 50k shape.

- [x] 1. B5-01b the server cap (config-gated max files per batch)
  - [x] 1.1 RED: `internal/ingest` — Options.MaxBatchFiles set, a
        batch above it is refused with 400 `batch-too-large` naming the
        cap + chunking guidance; a batch at the cap ingests normally.
  - [x] 1.2 RED: `internal/server` — the upload routes (project,
        testrun-scoped, per-result) refuse an over-cap decoded batch
        with the same envelope (hot-reloadable limits), and the error
        carries `X-Max-Batch-Files`.
  - [x] 1.3 GREEN: `config.Limits.MaxBatchFiles` (default 20,000; env
        TESTORAMA_MAX_BATCH_FILES; `[limits] max_batch_files`;
        runtime override key), the ingest entry check, the route check,
        wiring in both serve flavors [FLAGGED shared wiring: config,
        serve paths].
- [x] 2. The landed-hashes seam (B5-02 resume + B5-03's shadow-row half)
  - [x] 2.1 RED: `internal/ingest` — LandedHashes returns the run's
        landed content hashes (stored rows only — noop shadows never
        landed), scoped to the run; unknown run → 404 envelope.
  - [x] 2.2 RED: `internal/server` — `POST .../uploads/landed` answers
        the landed subset of a hash probe; malformed hashes → 400
        [FLAGGED shared wiring: auth table + openapi entries].
  - [x] 2.3 GREEN: route + handler + service method, bounded IN-lists.
- [x] 3. B5-01a the CLI chunking + resume (`internal/commands`)
  - [x] 3.1 RED: the chunk planner — result+attachments stay in one
        chunk, bounds honored (files + uncompressed bytes), oversized
        unit rides alone, one-chunk sets stay one chunk.
  - [x] 3.2 RED: the chunked dir lane against a fake server — N POSTs
        partition the dir, `?live=1` on every chunk but the last, the
        finish semantics ride the final chunk (lease: explicit close;
        leaseless: implicit finish), one outcome line.
  - [x] 3.3 RED: resume — the landed probe skips landed files (none
        re-POSTed), full resume takes the zero-batch finish path, a
        404 probe degrades to the full upload.
  - [x] 3.4 RED: the cap 400 (with X-Max-Batch-Files) re-chunks below
        the advertised cap and retries once.
  - [x] 3.5 GREEN: `--chunk-files`/`--chunk-bytes` flags (defaults
        5,000 / 20mb; env spellings; 0 disables), the planner, the
        chunked batch lane, the tus lane's small-file batches chunked
        the same way, per-chunk ack cap sizing.
- [x] 4. B5-06's cheap half — the per-batch summary event
  - [x] 4.1 RED: a committed batch emits one `batch.ingested` outbox
        event carrying batch/files/results/counters [FLAGGED shared
        wiring: one events.go const].
- [x] 5. THE PROBE (B5-01 acceptance; throwaway server, never .demo)
  - [x] 5.1 The 50k+attachments shape uploads through the shipped CLI
        with default flags → rc=0; writer_hold p95 across chunks ≤30s.
  - [x] 5.2 Resume-after-interrupt: kill mid-upload, re-run →
        completes; committed chunks not re-POSTed; upload_files rows ==
        distinct files (no shadow-row multiplier).
  - [x] 5.3 Gates: build + vet + gofmt, the touched suites, `just check`.
