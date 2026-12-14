# fix-b5-quick tasks

Red-test-first: each fix lands with its failing test written before the
fix (the red evidence goes in the lane report).

- [x] 1. B5-05 wire compression (must)
  - [x] 1.1 RED: `internal/server/it_compression_test.go` — a heavy API
        JSON response (>1KiB) with `Accept-Encoding: gzip` returns
        `Content-Encoding: gzip` and gunzips to the identity body;
        compressed size < identity size.
  - [x] 1.2 RED: exclusions stay identity — SSE (`/api/v1/events`),
        the `/files/` plane, token-mint routes (`/api/v1/auth/*`,
        `/api/v1/me/tokens`, `/api/v1/admin/keys`); sub-threshold
        responses stay identity; `Vary: Accept-Encoding` on eligible
        responses; unit pins for the path classifier.
  - [x] 1.3 GREEN: `middleware_compress.go` — gzip negotiation (q-value
        aware), 1KiB threshold, content-type allowlist, existing
        Content-Encoding passthrough, Flush-safe (identity on
        flush-before-threshold), mounted in Handler() [FLAGGED
        shared-wiring: 1 wrap].
  - [x] 1.4 PROBE: before/after transferred bytes on the heavy
        endpoints (entry asset, a results page, the defect-tree root).
- [x] 2. B5-04 the busy 500s (must)
  - [x] 2.1 RED: residual SQLITE_BUSY → 503 + Retry-After (ingest
        `internalErr` classification; server writeErr header); the
        attachment lane retries busy-class failures (test seam +
        harness).
  - [x] 2.2 GREEN: `db.RetryOnBusy` shared helper; attachment lane +
        standalone analytics pass wrapped; ops job registry retries
        BUSY in place and records outcome `busy` (warn + counter).
  - [x] 2.3 PROBE: 8 parallel 2k uploads — zero 500s (503s or retry
        through), zero job BUSY failures surfaced as errors.
- [x] 3. B5-07 the attempt-counters (should)
  - [x] 3.1 RED: a rolled-back batch adds ZERO to
        `ingest_results_total` (today parse-time counting makes it
        non-zero) and lands `batches_total{rolled_back}` not
        `{committed}`.
  - [x] 3.2 GREEN: counters post-commit; new series
        `ingest_batches_total{committed|rolled_back|rejected}` +
        `ingest_writer_hold_seconds`; `batch_duration` committed-only.
- [x] 4. B5-03 the false failure (must half)
  - [x] 4.1 RED: apiclient default cap errors on a >4MiB ack (pinned,
        unchanged) while a batch-sized cap succeeds — today no
        per-client cap exists.
  - [x] 4.2 GREEN: `SetMaxResponseBytes` + upload lanes size the cap
        to the posted batch (4MiB + files x 512B). Shadow-row dedup
        split documented in proposal.md (rides B5-01).
- [x] 5. Gates: go build ./... ; go vet + gofmt on touched packages;
  the touched suites via `just testf`; the parallel-upload probe green;
  `just check` if time allows. NEVER commit. (Delivered as: build+vet+fmt
  clean; ingest/ops/obs/db/apiclient/commands suites green; server suite
  split A–L/M–Z — the recipe's 20m budget cannot hold the full race
  package on this machine; 32/32 journey green; 2 deterministic failures
  proven pre-existing at HEAD on a clean verification worktree — the
  B1A-14 landing's zone, not this lane's.)

## Carried requirements (restate in the lane report)

- Judgment fix-order tier 1 (B5-05, B5-04, B5-07, B5-03) — the four
  delivered here.
- FABLE-DECIDED corrections recorded: 288s→1,197s = distinct-case fan
  (~5.5x) confounded with DB growth; re-shows report
  rows-per-re-POST directly.
- Compression exclusions the judgment names: SSE streams,
  attachments/blobs, secret-bearing responses.
- "brotli if cheap": DEFERRED (no stdlib; go.mod ownership not granted
  to this lane) — BLOCKED on a lane that owns go.mod.
- B5-03 shadow-row dedup (should half): DEFERRED to the B5-01 chunking
  lane (documented split, judgment-approved seam).
