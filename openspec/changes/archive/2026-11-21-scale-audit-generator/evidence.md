# scale-audit-generator — evidence

The owner-facing audit: the generator's three shapes (single
4000/1GB, the 10000-result budget run, a 6-run recurring-defect
series) seeded into a REAL scratch server, every hot surface
measured against a stated budget, every miss investigated to its
anchor. Mandate (the owner, 2026-11-21, verbatim): *"When the test
generator is ready use it to really test performance and issues in
testorama. Test detail loading, defect stuff and so on.."*

One bug was found and FIXED in this lane (F7: chunked identity
streams truncated at the compression middleware — attachments
delivered 32,784 of 82,130,847 bytes); every other finding lives in
sibling zones and is FILED with numbers below.

## How these numbers were produced

- **Harness**: `examples/synthetic/audit` (task 1) — one command
  seeds + probes + prints:
  `export TMPDIR=$HOME/.tmp-ci && go run ./examples/synthetic/audit`.
  `-skip-build -skip-seed` re-probes a seeded scratch; `-tiny` is a
  dev self-check (not an audit); `-only <group>` filters probes;
  `results.json` in the scratch dir carries every row.
- **Scratch world**: fresh sqlite + fs storage under `$TMPDIR`
  (`testorama-audit/`), `auth=none` loopback, read-rate 6000/min —
  the journey recipe's shape; the demo state (`.demo/`, port 8670)
  was never touched. Server binary built from this worktree
  (`c126db80` plus the sibling lanes' in-flight work present in the
  tree — fingerprint typing, case descriptions, markdown; the
  numbers describe the worktree state, not bare HEAD).
- **Method**: warm p50 over 5 timed reps after 1 warmup; TTFB via
  client trace; wire size is gzip passthrough (the browser's view)
  with decoded size measured separately; peak RSS sampled from
  procfs at 150 ms (server) / 100 ms (clients); direct-SQL probes
  run read-only on the scratch DB (EXPLAIN QUERY PLAN + wall).
  **Load honesty**: this worktree's box also ran sibling lanes'
  full race suites during parts of the audit; where a window was
  polluted the table carries the min-rep (the calm signal) and says
  so. The final probe pass ran on the post-F7-fix binary.
- **The published budgets are this audit's own** (first
  publication): interactive surfaces target sub-second p50 on a
  loopback single-user self-hosted instance; ingest walls are soft
  (2× the generator README's measured baselines).

## The seeded world (the numbers' denominator)

| fact | value |
| --- | --- |
| project results (all runs) | ~46,000 rows / 14 testruns |
| single-4000 | 4,000 results, 12,582 files, 945 MiB, 8,502 attachment rows (8,406 distinct blobs) |
| budget-10000 | 10,000 results, 30,375 files, 1,012 MiB (media thinned) |
| series (6 runs) | 2,000–2,105 results each, ~100 MiB each, 241-case stable failing core across all 6 runs |
| retry chains | 276 chains / 613 attempts (depth 2/3/4) |
| defect world (final) | 7 defects, 156 occurrences, max cross-run spread 11 runs |
| triage queue | ~1.7k open suggestions (per-case aggregation; hundreds recurring) |
| org storage | 6.2 GiB logical attachments → 4.2 GiB stored blobs (64,640 blobs, 31% saved by dedup) |

## PART A — INGEST (wall + peak RSS per shape)

| shape | files | fixture | wall | client peak | server peak | budget | verdict |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- |
| live-600 [run-live] | 1,859 | 33 MiB | 73.3 s | 68 MiB | 360 MiB | 1m30s | PASS |
| batch-600 [upload] | 1,859 | 33 MiB | 34.9 s | 40 MiB | 395 MiB | 1m30s | PASS |
| series-run-1..6 [upload] | ~6.3k | 88–105 MiB | 52–74 s | 45–47 MiB | 350–410 MiB | 2m | PASS ×6 |
| single-4000 [upload] | 12,582 | 945 MiB | 148.7 s | 48 MiB | 798 MiB | 5m | PASS |
| single-4000-twin [upload] | 12,551 | 1,035 MiB | 152.4 s | 48 MiB | 892 MiB | 5m | PASS |
| dedupe-reupload [upload] | 12,582 | 945 MiB | 179.6 s | 47 MiB | 853 MiB | 5m | PASS |
| budget-10000 [upload] | 30,375 | 1,012 MiB | 926.6 s* | 58 MiB | 583 MiB | 5m | FAIL → F8 |

Note: the budget-10000 wall was taken under sibling-suite load
(loadavg 17–52); calm cost is lower but the shape is genuinely
disproportionate — see F8.

Reading the table:

- **~37 ms/result is the ingest constant at 4000 results** (sqlite,
  single writer): single-4000 = 148.7 s / 4,000. MiB/s is a red
  herring across shapes — cost tracks RESULT COUNT and failing-count
  triage, not bytes (the 100 MiB series runs cost 52–74 s ≈ 30
  ms/result).
- **Server peak RSS tracks concurrent batch bytes** (~800–890 MiB
  at the 1 GiB shapes; the 20 MiB chunk cap bounds the writer;
  sqlite's cache carries the rest).
- **Live vs batch at 600 cases (F6)**: live streaming (`testo run`
  wrapping the generator) took **73.3 s** vs **34.9 s** for the
  batch upload of the SAME fixture — the live lane's small batches
  (50 files) and run-status round-trips cost ~2× at small shapes.
  The README's ~22 s live baseline was optimistic.
- **Dedup (F4)**: the byte-identical re-upload took **1.2× the
  fresh upload's wall** (179.6 s vs 148.7 s) — the landed-hash probe
  + registry pass costs more than it saves on a full re-send. At
  the blob plane dedup is PERFECT: all 8,502 re-uploaded hashes hit
  existing blobs; org-level saving 31%.
- **Retry-chain assembly** holds: 276 chains landed with correct
  retry links (depth 2/3/4); flaky verdicts render on finish.

## PART B — HTTP surfaces (warm p50 over 5 reps, post-fix binary)

The owner's named surfaces first. \* = a sibling suite was running
during part of the pass; the min rep is the calm signal.

| surface | ttfb | p50 (min) | wire → decoded | budget | verdict |
| --- | ---: | ---: | --- | ---: | --- |
| **REPORT DETAIL LOADING** | | | | | |
| report status (4000) | 1,335 ms | 1,335 (652)\* | 278 B | 100 ms | **FAIL → F1** |
| report status (10000) | 1,338 ms | 1,338 (1,266)\* | 279 B | 100 ms | **FAIL → F1** |
| tree root suite (4000 / 10000) | 7 / 1 ms | 12 / 3 | 1.0 KiB → 6.4 KiB | 400 ms | PASS |
| tree expand depth-2 | 6 ms | 12 / 5 | 6.8–13.6 KiB | 200 ms | PASS |
| results flat page 1 (4000 / 10000) | 54 / 27 ms | 89 / 52 | 12.4 KiB → 52 KiB | 200 ms | PASS |
| results tail page (offset 3900 / 9900) | 43 / 50 ms | 88 / 101 | 12 KiB | 400 ms | PASS |
| ONE test detail — document (retries ride it) | 31 ms | 65 | 1.6 KiB → 5.6 KiB | 150 ms | PASS |
| ONE test detail — attachments (10–80 MB videos listed) | 32 ms | 32 | 906 B | 100 ms | PASS |
| attachment stream — 82 MB video | 33 ms | 128 (120) | **78.3 MiB full** | 1 s | PASS (F7 fixed) |
| case history (History tab, series depth) | 55 ms | 112 | 2.4 KiB → 11 KiB | 200 ms | PASS |
| **DEFECT STUFF** | | | | | |
| defects tab (open; project & run-scoped) | 1 ms | 2 | 1.8 KiB | 400 ms | PASS |
| defect detail | 5 ms | 11 | 2.1 KiB | 200 ms | PASS |
| defect occurrences (across runs, 50) | 2 ms | 5 | 1.9 KiB | 300 ms | PASS |
| defect timeline (11 runs, 156 occurrences) | 116 ms | 225 (209) | 505 B | 200 ms | **FAIL (borderline) → F8b** |
| triage queue (open, ~1.7k rows → 50) | 20 ms | 49 | 12.4 KiB → 76 KiB | 400 ms | PASS |
| triage queue (dismissed filter) | 4 ms | 7 | 2.0 KiB | 300 ms | PASS |
| confirm-into (write) | — | 162 ms | — | 500 ms | PASS |
| failure census (4000 @ 506 failures) | 71 ms | 148 | 8.0 KiB → 24 KiB | 400 ms | PASS |
| failure census (10000 @ ~1.2k failures) | 85 ms | 170 | 10.9 KiB → 30 KiB | 400 ms | PASS |
| **LISTS / DASHBOARDS** | | | | | |
| runs list (page 50, 14 runs) | 315 ms | 543 (235)\* | 1.2 KiB → 5.9 KiB | 200 ms | **FAIL → F2** |
| dashboards batch (trend + stack + kpi) | 1 ms | 1 | 4.7 KiB | 800 ms | PASS |
| compare 4000×4000 (page 1000) | 60 ms | 123 | 74 KiB → 294 KiB | 1.5 s | PASS |
| **GC** | | | | | |
| gc sweep (dry-run, 1 GiB world) | — | 1.0 s | — | 60 s | PASS |

## PART C — DIRECT SQL (EXPLAIN + timed, scratch DB)

| surface | anchor | rows | wall | plan verdict |
| --- | --- | ---: | ---: | --- |
| census walk (run failures) | query/failures.go:69 | 506 | 8 ms | indexed (testrun index + temp b-tree order) |
| census since-probe (200-key chunk) | query/failures.go:169 | 159 | 206 ms | **project-range scan (`ix_results_project`) → F3** |
| tree results walk | query/tree.go:759 | 4,000 | 8 ms | indexed |
| results flat page (100) | query/service.go:1589 | 100 | <1 ms | indexed |
| runs list COUNT(\*) | query/service.go:355 | 1 | <1 ms | indexed |
| defects page + COUNT | triage/defects.go:191,204 | 7 | <1 ms | indexed |
| defect occurrences page (50) | triage/defect_views.go:206 | 32 | <1 ms | indexed (keyset) |
| case history (IN-list) | reports/store.go:425 | 10 | <1 ms | indexed |
| badge enrich batch (cold) | ingest/verdict.go:130 | ~4.6k fails | 460 ms | per-row correlated counts → F2 |

## PART D — the findings

### F7 — FIXED THIS LANE (red-first): chunked identity streams truncated at the compression middleware

**The bug**: `compressWriter.Write`
(internal/server/middleware_compress.go), on the threshold-crossing
call, wrote the combined buffer but returned ITS length — `n >
len(p)`. Stdlib `io.Copy` treats `nw > nr` as `errInvalidWrite` and
ABORTS the copy. Any identity GET (video/mp4, png — content types
the wire compressor never codes) whose reader emits a small first
chunk then crosses the 1 KiB threshold truncated mid-body: the
audit's 82,130,847-byte video delivered **32,784 bytes** with a 200
status, error-logged as `serve report attachment: invalid write
result` (routes_reports.go:900). Real-world shape: the API-plane
attachment stream on the decompress-on-get reader (16-byte header
chunk first). The gzip lane had the same latent law violation.

**The fix**: the threshold-crossing write reports `len(p)` on
success (the io.Writer contract), both lanes
(internal/server/middleware_compress.go, Write). **Red-first**:
`TestCompressWriterChunkedIdentityCopyDeliversFullBody` +
`TestCompressWriterChunkedGzipCopyDeliversFullBody`
(internal/server/middleware_compress_internal_test.go) fail on the
pre-fix code at io.go:411 and pass after. **Verified live**: the
same URL now streams all 82,130,847 bytes (sha256 == content hash)
in 0.68 s cold / 128 ms warm — and the audit's own probe went from
32 KiB-truncated to full-body PASS. All 8 existing wire-compression
tests stay green.

### F1 — report status runs the FULL synthesis, uncacheable, one fs `Exists` per blob — FILED

`GET …/testruns/{r}/report` (the SPA's report-open call) calls
`reports.Build` deliberately unmemoized (synthesize.go:163's
pruned-blob caveat) and Build's existence loop (synthesize.go:281)
probes `blobs.Exists` once per distinct attachment ref — 8.4k
sequential fs stats + full synthesis per GET. Measured 528 ms calm
/ 652–1,897 ms loaded at 4000 results; ~1.3 s at 10000. Every other
report surface PASSES around it — the status call alone is the
report open's cost. Fix shape (internal/reports — sibling zone):
batched/concurrent probes, or ledger-first (`blobs.refcount > 0`)
with fs fallback. Recommended change: `fix-report-status-synthesis`.

### F2 — runs-list badge enrich: correlated per-failing-result subqueries — FILED

`enrichResolvedSince` (query/service.go:428) is one batched query
(PG-3 held), but `ResolvedSinceFailsBatch` (ingest/verdict.go:130)
runs TWO correlated COUNT subqueries per failing result of every
finished run on the page. Measured: 460 ms cold for 12 runs / ~4.6k
latest failures; HTTP p50 289–543 ms (budget 200 ms). Grows with
the page's runs' failure counts. Fix shape (internal/ingest +
query — sibling zone): precompute the resolved-since-finish delta
at defect transition time, or aggregate into grouped joins.
Recommended change: `fix-runs-list-badge-batch`.

### F3 — census since-probe plan flips to a project-wide scan at volume; no ANALYZE anywhere — FILED

The census's first-occurrence chunk probe (query/failures.go:169)
walks `ix_results_project` over the WHOLE project instead of
per-key `ix_results_message_key` ranges: **206 ms per 200-key chunk
at ~46k results** (calm), planner-verified on the real DB — the
product's plan pin holds only on its small test fixture.
Contributing root: the server never runs `ANALYZE`/`PRAGMA
optimize` on sqlite (no `sqlite_stat1` on the audit DB), so the
planner guesses blind. The census HTTP surface still PASSES
(148–170 ms: the probe covers only the top-50 groups = 1 chunk),
but the cost is project-linear. Fix shape (internal/db + query —
sibling zone): periodic `PRAGMA optimize` in the maintenance pass,
then re-EXPLAIN; or pin the index. Recommended change:
`add-sqlite-planner-maintenance`.

### F8 — the 10000-result ingest is disproportionate; defect timeline is borderline — FILED (two edges of one shape)

- The budget-10000 upload took **926.6 s under load** (budget 5 m)
  — ~93 ms/result vs 37 ms at single-4000. Load inflates it, but
  the shape is real: the 10000 run carries ~1.2k failing results,
  and per-failing-result triage work (matcher + suggestion
  mint/upsert per batch commit) scales with the FAILING count, not
  the byte budget. Needs one calm re-measure to pin the constant;
  the harness re-runs it with `-skip-seed` deleted.
- Defect timeline: 225 ms p50 (budget 200) at 11 runs / 156
  occurrences — the sparkline endpoint is fine for one defect but
  the registry batches up to 50 per request; worth folding into any
  triage-reads pass. Recommended change: `audit-followups-ingest-defects`.

### F4 — byte-identical re-upload costs MORE than a fresh upload — observation

Dedup is CORRECT (8,502/8,502 content hits, zero new blobs) but the
landed-hash probe + registry pass adds ~20% wall over re-sending
the bytes (179.6 s vs 148.7 s at the 1 GiB shape). Not a bug; worth
knowing for CI replay flows. No change recommended without an owner
call.

### F5 — the recurring-defect world works as designed; the queue is the scale surface — observation

The generator's stable core (241 cases failing in all 6 series
runs) carries only **94 stable message_keys — the jitter IS
absorbed**; recurrence does not fragment fingerprints (zero
message-key drift run-over-run). Occurrences attach exactly to
confirmed signatures (cross-run spread up to 11 runs when generic
messages match across fixtures). The cost center is the QUEUE:
~1.7k open suggestions for ~1.7k distinct failing cases (per-case
aggregation, hundreds recurring, max 28 occurrences) — the human
confirms per signature; bulk-confirm exists. Queue surfaces PASS
at this size (49 ms). UX note for the owner, not a perf finding.

### F6 — live streaming is ~2× batch at small shapes — observation

`testo run` wrapping the generator (600 cases / 33 MiB): 73.3 s vs
34.9 s for the batch upload of the same fixture. The live lane's
50-file batches and status round-trips dominate at small shapes;
at larger shapes the gap narrows (batch pays the zip+POST once).
The generator README's live baseline (~22 s) should be re-baselined
or the live batching tuned. No lane taken — flagged for the owner.

## Re-runnability

One command (see the header) re-runs the whole audit; the harness
asserts its own sanity (dashboards must answer real chart data, the
defect world must exist, the big-attachment probe must find the
media) and fails loudly on shape drift. `results.json` in the
scratch dir carries every row for diffing across runs.
