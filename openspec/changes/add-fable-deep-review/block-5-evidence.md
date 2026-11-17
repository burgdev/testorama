# Block 5 evidence digest — PERFORMANCE: ingest throughput, query latency, SSE, bundle, memory

Gatherer lane (advisor protocol), read-only over `internal/` + `web/`,
plus LIVE probes: read timings against the demo (127.0.0.1:8670,
auth=none) and a THROWAWAY server (127.0.0.1:8681, fresh sqlite under
`.review/block5-tw/`, since deleted — logs + metrics kept). Fable
judges THIS document; every claim cites file:line (HEAD-of-lane
accurate) or a named probe output. No product code was changed; the
demo DB was never written (49 runs / 8,667 results before and after;
verified post-probe).

The product bar (review-plan.md:72-76): *would a team with 500+
runs/day and 50k results/run be happy?* Block 3 handed this block two
numbers to own: **B3-07** ("writer hold time per batch on the 25k
fixture, and p95 for 8 parallel uploads" — block-3-fable.md:190) and
**B3-05** (the per-attachment post-commit transactions). Both are
answered with measurements in §2.3-2.4.

Probe scripts + raw outputs (kept, gitignored): `.review/probe-block5a
.mjs` (+`block5-probeA.txt`), `probe-block5d.mjs` (idle/writer-held
txt), `probe-block5c*-sse.mjs`, `probe-block5e-web.mjs`,
`block5-gen-results.mjs`, `block5-ingest-probe.sh`,
`block5-tw/{serve.log,metrics-final.txt,*-upload.log,burst-times.txt,
bigb-times.txt}`.

---

## 1. THE BUDGET MAP — every hot path and its expected cost class

| # | Hot path | Code | Cost class | Measured (§2) |
|---|---|---|---|---|
| M1 | Ingest, per batch | `internal/ingest/service.go:1053` `commitBatch` — ONE write tx: registry reads per file (`:1240` latestRegistryTx), raw storage Put per new file **inside the tx** (`:1270`), per-result INSERT (`:1591`), per-result outbox event (`:1647`), per-distinct-case ensureCase (`:1769`) + latestResultForCase (`:2080`), recountTx full-run scan (`:1838`), case-layer Maintain + requirements reconcile per affected case (`:1717-1735`) | O(batch files + batch results + **run rows** for recount + affected cases) in ONE serialized write tx | 288s @50k fresh; 1,197s @50k on a grown instance; ~18s effective @2k under 8-way contention |
| M2 | Ingest, per attachment (post-commit) | `service.go:2106` `storeAttachments` — B3-05: each attachment = 1 read + 1 write tx + 1 standalone outbox tx | 3 transactions × attachments, OUTSIDE the batch tx | 6,250 attachments per 50k batch ⇒ ~18.7k extra txs; the SQLITE_BUSY 500 in §2.4 came from this lane |
| M3 | Query: report tree | `internal/query/tree.go:624` `ResultsTree`; the load `:729-733` — ALL latest results of the run into memory (no SQL LIMIT; children capped at 200/1000 after grouping) + label join `:789-799` | O(run latest rows) rows scanned + O(run rows) label pairs, per request, no cache | 19ms @2.7k; 97-110ms @9k-latest/50k-rows; ~linear ⇒ ~0.5s @50k-latest |
| M4 | Query: results list (flat set) | `internal/query/service.go:867` `ListResults` — COUNT + LIMIT/OFFSET + keyset cursor (`:921-942`) | O(page) + one COUNT over the filtered set | 3.7ms @2.7k; 16-19ms @9k-latest/50k-rows |
| M5 | Query: RSQL compile + FTS | `internal/query/compile.go` (parser), FTS lane `:453-465` (dictionary MATCH IN-subquery) | compile O(filter); FTS O(matches) | broad filter 5.1ms; FTS term 5.3ms @2.7k, 63-66ms @50k-rows run |
| M6 | Query: compare | `internal/query/compare.go:449-457` `scanCompareRows` — both runs' latest results streamed through sha256 digests (fixed 32B/row, `:460-466`); default-base scan keyset-paged 64 (`:516-540`) | O(latest rows of both runs), memory O(rows) for the 32B digests + maps | 26ms @758×758; 30-52ms @2k×2k |
| M7 | Dashboard widgets | `internal/query/dashboards.go:1175` `WidgetData` (batch ≤16, `:80`); trends/pie/KPI read precomputed `cnt_*` columns with LIMIT ≤200 (`:1277-1310`, `:1327-1345`); counts-bar runs-groupby is a GROUP BY over testruns (`:1428-1440`); counts-bar results-groupby joins label pairs of ALL visible runs' latest results (`:1467-1520`) | runs-source: O(runs in window); results-source: O(label pairs of visible population) — the ONE widget that scans results | batch of 6 widgets: 2.6ms p50 (demo); grows with run count, not precomputed |
| M8 | SSE fan-out | `internal/live/manager.go:382` tail (≤1000 outbox rows / 200ms poll); `broadcast` `:345-363` per-subscriber 1024-frame buffer, overflow ⇒ drop+reconnect; outbox window 4096 (`finisher.go:225-237` prune on 30s sweep) | O(events) per poll; every `result.ingested` = 1 frame to each matching subscriber | §2.5: silent during a batch tx; 50k frames burst on commit |
| M9 | Usage / storage view | `internal/ops/usage.go` + `usage_refresh.go:73` (15s poll job); perf pin `usage_perf_test.go:7-11` (40k refs budget 62ms, scales to ~500ms @300k) | precomputed snapshots; read = indexed | 1.3-1.9ms (demo), 1-6ms (throwaway) |
| M10 | Web first paint | `web/vite.config.ts:117-160` manualChunks: entry = app + vendor-vue + vendor(naive-ui closure); views lazy per route; echarts→metricCharts and allure web-components→result-detail chunks lazy | entry ~1.15MB raw (~331KB gz) — but NO wire compression (§2.6) | 1,302KiB transferred, FCP 184ms loopback |
| M11 | TUI render | `internal/tui/ttable.go:33,155` — lazy mode styles only the visible window (virtualized) | O(visible rows) | not re-probed (design already virtualized) |
| M12 | GC / retention jobs | `internal/ops/jobs.go:43-45` (GC 24h, quota 1h, audit-prune 1h), `analytics.go:49` (rollup 1h); sweepBlobs/gc on the same SQLite write pool | per-project scans on the write pool; the burst showed job-vs-writer BUSY (`serve.log`: state-snapshot failed) | §2.4 |

---

## 2. THE MEASUREMENTS (real, this machine, 2026-11-16)

### 2.1 The demo DB's real scale (`.demo/testorama.db`, 209MiB, WAL)

- 49 testruns (largest project run counts: 2,698 / 1,129 / 810 results);
  **8,667** test_results; **64,902** attachments; **22,545** blobs;
  **53,411** upload_files; 2,100 case_aggregates; 11 analytics_daily;
  101 defect_occurrences. Biggest run: `run_01M7ABZAFQTFV7WFJDEA044NFR`
  (avantgarde-system-integration-test) with 2,698 results.
- The demo is ~2 orders of magnitude below the bar (50k results/run);
  every demo number below is therefore labeled with its scale, and the
  throwaway server supplies the at-scale numbers.

### 2.2 Read-path latency — demo (2,698-result run) vs throwaway (9,000-latest / 50,000-row run)

Warm, 12 (demo) / 8 (throwaway) iterations, loopback, p50/p95 ms
(probeA / probeD-{idle,writer-held}):

| Surface | demo @2.7k | throwaway @9k-latest/50k-rows idle | same, while the writer is HELD by a 50k batch |
|---|---|---|---|
| tree root `group_by=suite` | 19.3 / 24.1 | 97 / 110 | 98 / 101 |
| tree root `group_by=behaviors` | 16.3 / 17.9 | 97 / 102 | 98 / 103 |
| tree root `group=defect` | 6.8 / 9.5 (**150.5KiB payload**) | 51 / 57 (**160.8KiB**) | 51 / 59 |
| results page (limit 50) | 3.7 / 4.2 (25.1KiB) | 17 / 19 (26.4KiB) | 16 / 17 |
| results + RSQL `status==failed` | 5.1 / 5.9 | 18 / 20 | 18 / 20 |
| results + FTS `message~="…"` | 5.3 / 6.5 | 63 / 67 | 66 / 67 |
| run detail | 3.6 / 4.3 | 15 / 28 | 2 / 3 |
| testruns list (limit 50) | 0.9 / 3.4 | 15 / 15 | 1 / 1 |
| compare (run × base) | 26.3 / 32.6 @758×758 | 30-52ms @2k×2k (curl ×8) | — |
| dashboards/data (6 widgets) | 2.6 / 2.8 | — | — |
| admin usage | 1.3 / 1.9 | 1 / 6 | 1 / 4 |
| suggest (keystroke path) | 0.9 / 1.5 | — | — |

Reads (a) scale ~linearly with run rows on the tree/compare family,
(b) are UNAFFECTED by a held writer (WAL snapshot reads — the
"writer-held" column matches idle), (c) stay single-digit-ms on every
list/facet/usage surface. The read plane is healthy at 10× demo scale;
the tree at a true 50k-latest run projects to ~0.5s/request/uncached
(§5 P3). Note the defect tree root returns ~10× the payload of the
suite root (child cap 1000 vs 200, `tree.go:28-29`).

### 2.3 The ingest burst — B3-07's numbers, answered

Setup (`block5-ingest-probe.sh`): throwaway server (sqlite+fs, auth=none),
synthetic Allure2 results (`block5-gen-results.mjs`: 1.4KiB/file, 6
labels, 3 steps, failures carry message+trace, 1 attachment per 8
results), uploads via the shipped CLI (`testo upload --results-dir`,
the one-batch POST lane, `internal/commands/upload.go:432-446`).

**8 parallel 2,000-result uploads (project perf-burst, 8 distinct
runs — the 8-parallel-CI-lanes shape):**

- Client wall: **every** upload took ~142-143s (burst-times.txt:
  141.8-143.5s ×8); total 143.5s — fully serialized by the single
  SQLite writer (busy_timeout absorbs, `service.go:978-982`).
- Server-side per-batch (`testorama_ingest_batch_duration_seconds`):
  9 attempts (8 ok + 1 rejected), all in the 60-120s buckets; sum
  634.7s ≈ 4.4× the 143.5s wall — the batches' server time overlaps
  in busy-wait.
- **1 of 9 attempts returned a 500** (serve.log 09:14:27): `ingest
  internal error … attachment result link …: database is locked (5)
  (SQLITE_BUSY)` — the post-commit attachment lane (M2/B3-05) is the
  surface that leaked BUSY; the CLI retried silently and converged
  (all 8 rc=0, no retry lines in the -q logs).
- Collateral BUSY failures in the same window: `job failed
  job=state-snapshot … database is locked` and `analytics: run
  lookup … database is locked` (serve.log 09:14:27/53) — background
  jobs share the write pool and lose to ingest under contention.
- **p95 for 8 parallel uploads (B3-07's exact ask): ~143s client wall
  per upload; server-side each batch 60-120s; ~18s effective service
  time per 2k batch when serialized.**

### 2.4 The 50k batch — writer hold, the timeout rollback, the verify cap

**Run A (project perf-50k, 56,250 files: 50k results with duplicate
historyIds → 9,000 distinct cases + 6,250 attachments):**

- FIRST batch POST: committed; server writer hold ≈ 300s (bucket
  ≤300s; sum for the project 331.5s over 4 attempts). The upload
  client then FAILED anyway (rc=2): `upload failed: response exceeds
  the 4 MiB client cap (GET …/uploads?title=…)` (big-upload.log) —
  the post-upload verify LIST of the committed batch carries ~56k
  file outcomes and exceeds the CLI's 4MiB response cap
  (`internal/cli` client cap). The CLI then re-POSTed the full batch
  3 more times (retries=4 default); each re-POST was a cheap dedupe
  noop server-side (≤5s buckets) **but each still wrote a full set of
  upload_files shadow rows** — the DB ended with **218,000 upload_files
  rows for 66,000 ingested results** (probe: `SELECT COUNT(*)` on the
  throwaway DB). Idempotent re-upload is NOT row-free.
- Client-visible outcome: "upload failed" for a batch whose results
  were committed and announced.

**Run B (project perf-50kb, 56,250 files: 50,000 DISTINCT cases):**

- Attempt 1 (default `--timeout 5m`): client canceled at 300s while
  awaiting headers → the whole write tx rolled back
  (`registry read: context canceled`, serve.log 09:24:08) → **the run
  has zero results; ~5 minutes of ingest work destroyed**. The
  heartbeat-timeout finisher later closed the empty run
  (finish_reason=timeout).
- Attempt 2 (`--timeout 20m`): the batch held the writer **1,197.5s**
  (batch_duration sum 1485.8 − 288.3), ~20 minutes on a DB whose file
  had grown to 289MB with a 65-71MB WAL (no checkpoint is possible
  mid-tx). The client timed out at 1,200.0s — 2.5s before the commit
  would have landed — and the tx rolled back again
  (upload_batches=0, test_results=0 for the project; verified).
- **Writer hold per 50k batch: 288s on the fresh instance; 1,197.5s
  on the same instance after one burst + one rolled-back 50k attempt
  (≈4.2KB/result DB, freelist + WAL pressure). B3-07's 25k fixture
  interpolates to ~145s fresh / ~10min grown.** Server RSS during the
  tx: 503→762MB (from 165MB post-burst); ~360MB retained after.
- Metrics honesty: `testorama_ingest_results_total` counted 100,000
  results for perf-50kb — two attempts that BOTH rolled back
  (`metrics-final.txt`); `batch_duration` likewise counts rolled-back
  attempts. The ingest counters are attempt-counters, not
  commit-counters.

**Cross-check at demo scale:** the demo's own biggest upload
(`.demo/large-upload.jsonl`, the 25k-file fixture the review plan
cites) and the plan's known p95 "view 2.2s / 25k files" are consistent
with this table's cost classes (M1 dominates; the view side is M3).

### 2.5 SSE under ingest + the slow consumer

- During BOTH 50k batch attempts the stream was silent for the whole
  tx window (probeC: 10s and 20s windows, 2-3 chunks, 0 events): the
  batch is ONE transaction (`service.go:1053-1735`), so nothing is
  visible to the tailer (`manager.go:382`, reads committed rows only)
  until commit. **A "live" run streaming a 50k batch shows zero
  progress for minutes, then the whole run appears at once.**
- On commit, the outbox tail broadcasts **one frame per ingested
  result** (`result.ingested` emitted per result, `service.go:1647`)
  to every matching subscriber (any open projects overview or report
  page on that project — `manager.go:73-95` topic matching). For 50k
  results that is 50k frames per subscriber; the per-subscriber
  buffer is 1024 frames (`manager.go:326`) — overflow closes the
  subscriber for reconnect (`:353-360`), and replay is bounded by the
  4096-row outbox window (`finisher.go:225-237`) ⇒ `resume:reset`.
  The tailer itself reads ≤1000 rows per 200ms poll (`:382-387`), so
  the drain takes ~10s for 50k events even without slow consumers.
- The web client is well-behaved here: report true-ups are debounced
  1.2s and seq-guarded (`web/src/views/TestRunReportView.vue:1654-
  1690`), finished runs do a cheap 45s summary check instead of heavy
  refetches (`:1700+`). Dashboard auto-refresh floors at 30s
  (`DashboardBoardView.vue:271-278`) and each tick is one batched
  widget POST (2.6ms measured) — no per-widget request storm.

### 2.6 The web bundle + first paint + wire compression

`web/dist` (built this lane): 77 JS + 54 CSS, 4.9MB total.

| Chunk | raw | gzip (zlib) | loads |
|---|---|---|---|
| vendor (naive-ui closure) | 699.5KB | 209.6KB | entry, modulepreload |
| vendor-vue | 118.6KB | 46.0KB | entry, modulepreload |
| app entry index | 128.7KB | 42.2KB | entry |
| entry CSS | 206.8KB | 33.6KB | entry |
| metricCharts (echarts) | 645.9KB | 220.8KB | lazy — metric surfaces |
| result-detail shared (allure web-components + diff + prism) | 575.4KB + 87.8KB prism | ~180KB | lazy — first detail open |
| DefectsView | 243.3KB | — | lazy |
| DashboardBoardView | 189.7KB | — | lazy |

- Code-splitting is correct and deliberate (vite.config.ts:117-160:
  the vendor walker keeps static cycles in one chunk; lazy families
  stay lazy). **First paint = 1.15MB raw / ~331KB gz.**
- **PROBE-FINDING: the server ships NO compression** — `curl -H
  'Accept-Encoding: gzip'` on `/assets/index-*.js` returns the raw
  128,714 bytes with no `Content-Encoding` (measured); the Playwright
  load shows transferSize ≈ raw size on every resource, and API
  responses are likewise uncompressed. Loopback first paint:
  **1,302KiB transferred / 29 resources / FCP 184ms** (landing),
  1,333KiB (runs list), **2,901KiB / 67 resources (report view)**.
  On a real network the entry's 1.15MB raw (vs 331KB gz) and the
  report's 2.9MB are the mobile payload the bar team would feel.
- The defect-tree root's 150-161KiB JSON (§2.2) rides the same
  uncompressed wire on every tree refresh.

### 2.7 Memory + disk posture

- Server RSS: 2MiB idle start → 165MB after 8×2k burst → 503-762MB
  during a 50k batch tx (all file bytes + parsed results + pending
  outbox rows are held in the tx) → ~360MB retained after (Go heap
  retention; no shrink observed before the probe ended).
- DB growth: 66k results + 8.25k attachments + 218k upload_files +
  6.25k blobs ⇒ **289MB ≈ 4.4KB/result**. At the bar (500 runs/day ×
  50k results) that compounds to ~100GB/day of SQLite on this shape
  (the demo's own 209MB for 8.7k results ≈ 24KB/result is worse —
  attachment-heavy; both shapes dwarf the "SQLite default" comfort).
- WAL: grows unbounded during a long write tx (65-71MB observed mid/
  post-50k; checkpoint impossible while the tx is open), then one
  massive checkpoint at commit.

---

## 3. THE N+1 AND FULL-SCAN AUDIT (grep-level pass + targeted reads)

**Unbounded per-request reads (by design, cost O(run)):**
- The tree: `tree.go:729-733` — `SELECT … FROM test_results r JOIN
  testruns l … WHERE <run+boundary> AND r.is_latest=1 ORDER BY r.seq`
  — no LIMIT; ALL latest rows scanned into `[]ResultItem` (message
  text included, `service.go:783-786` resultCols), then grouped in
  Go. Plus the label join over the same population (`:789-799`).
- Compare: `compare.go:449-457` — both runs' latest rows streamed
  (digest-folded; memory fixed 32B/row by design, `:460-466`).
- These two are THE scaling surfaces; everything else is bounded.

**Correctly bounded (verified):** ListResults (COUNT + LIMIT/OFFSET +
keyset `service.go:921-942`, MaxOffset guard `:869`), ListTestRuns
(`:436` pageTestRuns), ListCases (keyset `:1132`), history label/prop
fills are batched IN-lists (`:1544-1575`, `:1596+` — one query per
page, not per row), case owner enrichment is one IN-probe
(`service.go` CaseItem comment `:960-963`), widget trends LIMIT ≤200
(`dashboards.go:1277-1310`), default-base compare keyset pages of 64
(`compare.go:516-540`).

**Per-row work inside the ONE write tx (M1) — the ingest N+1
families, all in `commitBatch`:**
- per file: `latestRegistryTx` (`:1240`), raw `Put` under the lock
  (`:1270` — B3-07's finding, still true), `attachmentsLinkedTx`
  probe for blob-plane files (`:1253`);
- per distinct case: `ensureCase` SELECT(+INSERT) (`:1769`) and
  `latestResultForCase` SELECT (`:2080`);
- per result: `test_results` INSERT (`:1591`), message+trace dict
  INSERTs (`:1573-1580`, memoized per distinct text), 6 label pairs ×
  (memoized dict lookup + `result_labels` INSERT) (`:1619-1634`),
  defect-matcher call for every failed/broken result (`:1610-1618`),
  and one `event_outbox` INSERT per result whose SQL embeds a
  correlated `(SELECT org_id FROM projects WHERE id=?)` subquery
  (`:2976-2984`) — ~10-12 statements per result, ~600k statements for
  a 50k batch;
- per batch regardless of size: `recountTx` rescans EVERY row of the
  run (`:1838-1846`) and rebuilds the case map in Go — O(run rows)
  per batch, so the 10th incremental batch of a live 50k run pays
  the same 50k-row scan as the first;
- case-layer `Maintain` + `reconcileRequirements` run per affected
  case in the same tx (`:1717-1735`).

**Post-commit per-attachment transactions (M2 / B3-05):**
`storeAttachments` (`:2106`) — per attachment: 1 read tx, 1 write tx,
1 standalone outbox tx (`emitStandalone` `:2455`). At the burst's
BUSY moment this lane produced the only client-visible 500 (§2.3).

**Blob ledger / reconcile (B3-04 family):** `internal/ops/gc.go:812`
sweepBlobs + `:951` orphaned(); quota `ops/quota.go:213`
SnapshotUsage. The usage read path is pinned by
`usage_perf_test.go:7-11` (40k refs / 62ms budget, linear to ~500ms
at the 300k owner shape) and measured 1-6ms here — this family is
pinned and healthy; B3-04's ownership finding stands as architecture,
not as a measured cost.

**The B3 numeric-property projection (B3-01):** fixed lane —
`num_value` is projected at WRITE time (`service.go:1437`
`model.PropNumProjection`), no CAST left in the compiler's property
lane (`compile.go` numeric lanes).

---

## 4. THE CACHING INVENTORY

**Cached / precomputed (write time or jobs):**
- `testruns.cnt_*` + verdict (recomputed per batch inside the tx —
  M1) — every dashboard widget's runs-source and the lists read these;
- `case_aggregates` (case layer), `analytics_daily` (hourly rollup
  job, `ops/analytics.go:49`), usage snapshots (15s poll,
  `usage_refresh.go:73`), `metric_run_summaries` (per extract);
- message/trace dictionaries + FTS5 indexes (write-time triggers,
  00044);
- HTTP: attachments are immutable with content-hash ETags
  (`routes_artifacts.go:243-256`); run detail + result document
  support ETag/If-None-Match (ETag = MAX(outbox id) for the run,
  `service.go:638-643`).

**Recomputed on EVERY request (no server-side cache at all):**
- the report tree (M3), every list/facet/suggest query, compare, all
  dashboard widget data, the defect tree. No in-memory result cache,
  no HTTP cache for JSON (API plane is `Cache-Control: no-store` by
  default, `middleware_headers.go:43-52`).
- Client-side compensations: the report view's finished-run cheap
  check (45s, summary-projection compare — `TestRunReportView.vue:
  1700+`), sessionStorage board mirror, the no-flicker array
  identity guard (`:431-434`). These keep polling cost bounded
  client-side but every viewer still pays full server compute per
  refresh.

**Nothing caches the tree across users or over time** — at 50k
results/run and a 30s auto-refresh board + several viewers, the M7
results-source widgets and any tree usage re-scan per tick.

---

## 5. THE PROBE LIST — highest-value suspicions, with what the probes found

The PROBE-FINDING register (real problems, each traced to its probe):

- **PROBE-FINDING 5-1** — a 50k-result batch holds the SQLite write
  lock 288s (fresh instance) to 1,197.5s (grown instance) — every
  other write on the instance stalls behind it (§2.4).
- **PROBE-FINDING 5-2** — a client timeout mid-batch rolls back the
  ENTIRE ingest: both 50k attempts died this way (default 5m and a
  20m override, the latter 2.5s short); no partial progress, no
  resume (§2.4 Run B).
- **PROBE-FINDING 5-3** — the CLI's post-upload verify GET caps at
  4MiB; a committed 56k-file batch's outcome payload exceeds it, the
  upload reports FAILURE for landed data, and each retry re-POSTs
  everything — leaving 218k upload_files shadow rows for 66k results
  (idempotent re-upload is not row-free) (§2.4 Run A).
- **PROBE-FINDING 5-4** — under 8 parallel 2k uploads: 1/9 attempts
  returned a 500 (SQLITE_BUSY leaking through the post-commit
  attachment lane), and a state-snapshot job + an analytics lookup
  failed BUSY (§2.3).
- **PROBE-FINDING 5-5** — no wire compression anywhere (statics and
  API): 1.15MB raw entry, 2.9MB report open ship uncompressed;
  first paint 1,302KiB transferred on loopback (§2.6).
- **PROBE-FINDING 5-6** — SSE is silent for the WHOLE batch tx (no
  incremental progress for a live run), then fans out one frame per
  ingested result — 50k frames against a 1024-frame subscriber
  buffer and a 4096-row replay window (§2.5).
- **PROBE-FINDING 5-7** — the ingest metrics are attempt-counters,
  not commit-counters: 100k results and 2 batch durations were
  counted for two batches that rolled back (§2.4).

- **P1 — the 50k single batch on SQLite (DONE, §2.4 → PROBE-FINDINGs
  5-1/5-2/5-3).** Suspicion:
  the single-writer tx + per-result statement fan makes 50k
  un-uploadable in practice. CONFIRMED, twice over: 288s/1,197s
  writer hold; both attempts rolled back by client timeout; the one
  committed 50k-shape upload (Run A) reported failure via the 4MiB
  verify cap and left 3 extra shadow-row sets.
- **P2 — 8 parallel CI lanes (DONE, §2.3 → PROBE-FINDING 5-4).** Suspicion: busy_retry
  (4 attempts × 100ms base, `service.go:981-983`) cannot absorb 8-way
  contention. CONFIRMED as serialization + one leaked BUSY 500 (the
  attachment lane) + two job failures; no data loss.
- **P3 — the report tree at 50k latest results (PARTIAL).** Measured
  19ms@2.7k → 97-110ms@9k-latest/50k-rows, linear ⇒ ~0.5s@50k-latest
  per request per viewer, uncached, uncompressed wire. The 50k-latest
  point itself could not be committed (P1's rollback ate both
  attempts; a third ~20min upload was judged not worth the lane's
  time — the 50k-ROW scan is measured, only the group-by fan is
  extrapolated).
- **P4 — SSE under a slow consumer during ingest (PARTIAL, §2.5).**
  Silence-during-tx + per-result frames measured; the overflow →
  drop → reconnect → resume:reset path is code-cited
  (`manager.go:326,353-360`, `finisher.go:225-237`), not forced live.
- **P5 — wire compression + first paint (DONE, §2.6 → PROBE-FINDING
  5-5).** CONFIRMED missing; entry 1.15MB raw ships uncompressed.
- **P6 — metrics honesty under rollback (DONE, §2.4 → PROBE-FINDING
  5-7).** CONFIRMED: attempt-counters, not commit-counters.

---

## 6. THE BAR VERDICT INPUTS (500+ runs/day, 50k results/run)

- **Ingest is the wall.** One 50k batch = 5-20 minutes of EXCLUSIVE
  writer on the default SQLite deployment; 8 concurrent 2k-lane
  uploads already serialize to ~18s effective per batch and leak
  BUSY 500s through the attachment lane. At 500 runs/day the write
  path is a queue, not a pipe: the fix directions B3-03/B3-05/B3-07
  already name (chain + raw bytes + attachment blobs OUT of the tx;
  batched result inserts; per-run incremental recount) are the ones
  the measurements back — plus client-side: a resumable/chunked
  batch protocol so a timeout is not a full-work rollback, and a
  verify response that pages (or drops) file outcomes below the 4MiB
  client cap.
- **Reads are fine at 10× demo scale and honest at the projected
  50k** (sub-100ms lists everywhere; tree/compare the only linear
  surfaces; ~0.5s tree @50k is livable but should be cached or
  grouped server-side before the bar).
- **The wire and the bundle are the cheapest wins**: gzip/brotli on
  statics + JSON (3.5× first-paint reduction, one middleware), and
  the defect-tree child cap parity (200 vs 1000).
- **Disk/memory shape**: ~4.4KB/result measured (attachment-heavy
  demo: 24KB/result) — retention/GC cadence and the blob plane's
  single-copy law (already landed) are load-bearing at the bar; the
  65MB+ WAL during long txs argues for bounded batch sizes more than
  for checkpoint tuning.
- **SQLite vs Postgres**: every hot query is portable SQL through
  the same compiler; the single-writer serialization and the BUSY
  class are SQLite-specific — the Postgres lane (row-level locking,
  NOTIFY wake-up) removes M1's instance-global exclusivity but keeps
  the per-batch statement fan. Not probed live (no Postgres fixture
  this lane); flagged as the natural P1 follow-up on the Postgres
  twin.

## 7. CROSS-BLOCK LEDGER

- **B3-07 (raw staging under the lock)** — number delivered: §2.4
  (288s/1,197s @50k; 25k ≈ half); raw `Put` still inside the tx
  (`service.go:1270`). OPEN, now with its number.
- **B3-05 (attachments after commit, 3 tx each)** — number
  delivered: §2.3/§2.4 (18.7k extra txs per 50k batch; the BUSY 500
  surface). OPEN.
- **B3-03 (plugin IPC in tx)** — FIXED before this lane (chain
  pre-applied, `service.go:1066-1072` comment + code shape);
  performance-relevant because it removed 5s/plugin from the lock.
- **B3-04 (blob ledger)** — architecture finding stands; the usage/
  sweep cost family is pinned healthy (§3).
- **B3-01 (numeric CAST)** — fixed lane verified at the write seam
  (§3).

— Gatherer, 2026-11-16. Probe artifacts under `.review/` (gitignored):
`block5-probeA.txt`, `block5-probeD-{idle,writer-held}.txt`,
`block5-probeC.txt`, `block5-probeE.txt`, `block5-tw/*`.

---

## Judgment (the advisor, opus 5.5, 2026-11-16)

Read: review-plan.md + this digest. Spot-checked four claims in code,
all CONFIRMED: no compression middleware anywhere in `internal/server`
(the only `compress` hits are the zip-bomb guard + attachment
decompress-on-get); `apiclient/client.go:140` `MaxResponseBytes = 1<<22`;
`commitBatch` opens ONE `s.db.Write.BeginTx` for the whole batch
(`ingest/service.go:1060`); the subscriber channel is `make(chan Frame,
1024)` with drop-on-overflow (`live/manager.go:326,345-363`).

### Two corrections to the digest's reading (the numbers stand)

- **FABLE-DECIDED: the 288s → 1,197s jump is NOT cleanly "instance
  growth".** Run A had 50k results over **9,000** distinct cases; Run B
  had **50,000** distinct cases. Every per-case cost in M1 (`ensureCase`
  INSERT, `latestResultForCase`, case-layer `Maintain`,
  `reconcileRequirements`, `:1717-1769`) fans ~5.5× wider in Run B. The
  workload changed AND the DB grew — the two are confounded. Record
  both numbers as delivered; attribute the 4.2× to "distinct-case fan
  + grown DB", and treat the per-case work as a first-class suspect in
  the tx diet (below), not just WAL/freelist pressure.
- The 218k shadow-row count does not reconcile exactly (4 × 56,250 +
  the 18k burst = 243k ≠ 218k). The direction (each re-POST writes a
  fresh shadow set) is trusted; the exact multiplier is not. Re-show
  must report rows-per-re-POST directly.

### Findings

| ID | Grade | Surface | Problem | Proposed fix | Owner-decision? |
|---|---|---|---|---|---|
| B5-01 | **must** | `ingest/service.go:1053` commitBatch + `commands/upload.go:432-446` | One batch = one write tx; a 50k batch holds the instance-global SQLite writer 288s-1,197s; every other write (other CI lanes, triage, jobs) stalls; RSS 503→762MB and a 65-71MB un-checkpointable WAL ride along. Evidence §2.4. | (a) CLI chunks `--results-dir` uploads into bounded batches against the SAME testrun (default ≤2,000 results/chunk, flag-tunable); (b) server caps results-per-batch and rejects over-cap with a 413 that names the chunk flag; (c) tx diet: raw `Put` out of the tx (B3-07), multi-row INSERTs for results/labels/outbox, per-case Maintain/reconcile deferred to a post-commit job, incremental recount. Acceptance: shipped CLI, default flags, 50k-result upload → rc=0; p95 writer hold per tx ≤30s; a concurrent 2k upload completes. | n |
| B5-02 | **must** | same tx; client ctx cancels the server tx (`registry read: context canceled`) | A client timeout rolls back ALL work; both 50k attempts lost 5 and 20 minutes; no partial progress, no resume. Evidence §2.4 Run B. | Falls out of B5-01(a): chunks commit independently, the server's idempotent dedupe makes a re-run a resume (already-landed chunks noop). Add a CLI test: kill mid-upload → re-run → the remaining chunks land, committed ones are not re-ingested. FABLE-DECIDED: do NOT detach the server tx from the client ctx as the fix — bounded chunks are the cure; a detached 20-minute tx would only hide B5-01. | n |
| B5-03 | **must** (false failure) / should (shadow rows) | `apiclient/client.go:140` 4MiB cap vs the post-upload verify LIST; upload retry loop | The CLI reports FAILURE (rc=2) for a batch that committed and was announced — CI goes red on landed data — then re-POSTs the full batch 3×, each writing a fresh upload_files shadow set (218k rows for 66k results). Evidence §2.4 Run A. | Verify reads a summary (counts + failed-file list only, paged) not 56k per-file outcomes; a verify-read failure is a WARNING, never a re-POST (retries belong to the POST failing, not the read-back); dedupe-noop re-POSTs write no new shadow rows (or reuse the existing set). Adversarial test: a batch whose outcome list exceeds the cap → rc=0 + exactly one shadow set. | n |
| B5-04 | **must** | `service.go:2106` storeAttachments (B3-05) + jobs on the write pool | BUSY leaks as a 500 under 8 parallel 2k uploads — a NORMAL sharded-CI shape — and background jobs (state-snapshot, analytics lookup) fail BUSY silently. The CLI's retry hid it; any non-CLI client (curl, CI plugin, reporter) sees a 500. Evidence §2.3. | Cheap: wrap the attachment lane in the same busy-retry the batch tx uses; map any residual SQLITE_BUSY to 503 + Retry-After (never 500); jobs retry on BUSY next tick with a logged counter. Structural (with B5-01c): batch the per-attachment 3 txs into one post-commit tx per batch. Acceptance: 8×2k burst → 0 5xx, 0 job BUSY failures. | n |
| B5-05 | **must** (cheap, universal) | `internal/server` static + API plane | No wire compression: 1.15MB raw entry (331KB gz), 2.9MB report open, 150-161KiB defect-tree JSON per refresh — every user at every scale pays it, worst on the Block-0 mobile law's 390 viewport. Evidence §2.6. | Precompress embedded assets at build (gzip + brotli siblings, served by Accept-Encoding with `Vary`), gzip middleware on JSON above ~1KiB. EXCLUDE `text/event-stream` (or flush-aware), attachments (already-compressed/opaque — serve stored encoding), and any response that reflects user input next to a secret (token-mint endpoints: BREACH). Acceptance: landing first paint ≤400KiB transferred. | n |
| B5-06 | should | `ingest/service.go:1647` per-result outbox; `live/manager.go:326,382` | Silent for the whole tx, then one frame per result: 50k frames vs a 1024-frame buffer and a 4096-row replay window ⇒ overflow → reconnect → `resume:reset`. Also bites at normal scale: an 8×2k burst = 16k events > the 4096 window. Evidence §2.5. | Silence: fixed by B5-01(a) (progress per chunk). Flood: coalesce to one `results.ingested{testrun, batch, count, cnt_*}` frame per batch (the web client already debounces + true-ups, `TestRunReportView.vue:1654-1690`, so it needs only the summary); keep per-result rows only if a consumer truly needs them (MCP/webhooks — check before removing). | n |
| B5-07 | should | ingest metrics | `ingest_results_total` + `batch_duration` count attempts incl. rollbacks (100k results counted for two rolled-back batches). Operators sizing a 500-runs/day instance read lies. Evidence §2.4. | Count on commit; add `ingest_batches_total{outcome=committed|rolled_back|rejected}` and a `writer_hold_seconds` histogram (the B5-01 acceptance number becomes a scraped metric). | n |
| B5-08 | should | `query/tree.go:729-733`, `compare.go:449` | The tree is O(run latest rows) per request per viewer, uncached: 19ms @2.7k, ~100ms @9k, projected ~0.5s @50k-latest × N viewers × 30s boards. Livable, not yet a wall. Evidence §2.2, P3. | Cache the grouped tree per (run, group_by, filter, MAX(outbox id)) — the run ETag already exists (`service.go:638-643`); serve 304s to repeat viewers. Measure the real 50k-latest point once B5-01 makes it uploadable. | n |
| B5-09 | should | deployment truth (docs) | At the bar, ~4.4KB/result ⇒ ~100GB/day on SQLite, and single-writer serialization is the SQLite class. Postgres removes the instance-global lock but was NOT probed. | FABLE-DECIDED: the docs name the bar shape (500 runs/day × 50k) as a Postgres deployment, SQLite as the small/medium default, with the measured numbers; the B5-01 re-show runs the P1/P2 probes on the Postgres twin too. | n |
| B5-10 | nice | `tree.go:28-29` | Defect-tree child cap 1000 vs 200 elsewhere ⇒ ~10× payload. | Align to 200 with the existing "show more" path (check Allure parity for the defect tree first). | n |

### The scale question — what a NORMAL team feels (demo scale: 49 runs / 8,667 results, biggest run 2.7k)

- **Reads: happy.** Every read surface is single-digit to ~30ms at
  demo scale and unaffected by a held writer (WAL). Nothing to fix
  for them on the read plane.
- **Ingest solo: fine.** ~5.8ms/result (288s/50k) ⇒ a 2.7k run lands
  in ~16s.
- **What does bite them:** B5-05 (every page load, every user), B5-04
  (8 sharded CI lanes is ordinary — each lane waits ~143s and the
  non-CLI clients eat 500s), B5-06's replay-window reset (16k events
  from one 8-lane burst), B5-07 (their capacity dashboard is wrong).
- **50k-pathology** (only the bar team): B5-01, B5-02, B5-03's false
  failure (the 4MiB cap trips near ~50k files), the RSS/WAL spikes,
  B5-08, B5-09.

### Sequencing

1. **Cheap wave (parallel lanes, disjoint zones):** B5-05 compression
   (server static/middleware zone); B5-04 busy-retry + 503 mapping +
   job retry (ingest attachment lane + ops jobs); B5-07 commit-side
   metrics (ingest metrics); B5-03 verify summary + no re-POST on
   read-back failure + shadow-row reuse (CLI/apiclient zone).
2. **Structural-cheap:** B5-01(a)+(b) CLI chunking + server batch cap
   → closes B5-02 and the silence half of B5-06; bounds RSS + WAL.
   This single lane turns 50k from "un-uploadable" into "slow but
   safe" — the highest value per line in the block.
3. **Structural:** B5-01(c) tx diet (B3-07 Put out, B3-05 attachments
   batched, multi-row INSERTs, deferred case layer — the distinct-case
   fan is the prime suspect per the correction above), B5-06 frame
   coalescing.
4. **Then:** B5-08 tree cache + the real 50k-latest measurement; B5-09
   Postgres twin probe + docs; B5-10.

### Cross-block ledger (recorded)

- **B3-07 — number DELIVERED:** writer hold per 50k batch 288s (fresh,
  9k cases) / 1,197.5s (grown DB, 50k cases — confounded, see above);
  25k ≈ 145s fresh; 8 parallel 2k uploads: p95 ~143s client wall,
  60-120s server per batch, ~18s effective serialized service time.
  The measurement ask is CLOSED; the fix (raw Put out of the tx) stays
  OPEN under B5-01(c).
- **B3-05 — number DELIVERED** (3 txs × 6,250 attachments ≈ 18.7k txs
  per 50k batch; the BUSY-500 surface). Fix OPEN under B5-04.

VERDICT: NOT-HAPPY (round 1) — musts: B5-01 (bounded batches + writer hold ≤30s p95), B5-02 (no full-work rollback; chunk resume), B5-03 (no false failure on committed uploads), B5-04 (no BUSY 500s / job failures under 8-way), B5-05 (wire compression); open should/nice: B5-06, B5-07, B5-08, B5-09, B5-10.

---

## Postgres re-run (tier 4, 2026-11-17 — B5-09's probes + B5-08's measurement, this lane)

Setup: docker `postgres:17-alpine` (the test suites' testcontainers
image) on 127.0.0.1:54333; a throwaway server on it (port 8685,
`postgres://…?sslmode=disable`, fs storage, auth=none) and a
**same-binary SQLite twin** (port 8686, fresh sqlite+fs) so every
comparison below is same-binary / same-machine / same-ambient-load
(the tier-3 fix lane runs concurrently on this host — all three
columns carry that load; ratios between the twins are the honest
signal, absolute walls are not idle-machine numbers). Throwaway-only
env: `TESTORAMA_MAX_BATCH_FILES=60000` (so the classic single-batch
shape is POSTable past the shipped 20000 cap) and
`TESTORAMA_DISK_CAP=0.95` (the host FS sits at 90.2% used — the 0.90
default alarm refuses ingest; 135GiB actually free). Fixtures: the
digest's exact shapes regenerated deterministically — Run-A (50k
results, dup historyIds → 9k distinct cases, +6,250 attachments =
56,250 files), Run-B (50k DISTINCT cases + 6,250 attachments), and 8 ×
2,250-file burst dirs (2k results + 250 attachments each). The demo
(8670) was never touched. Probe scripts + raw outputs under
`.review/block5pg/` (gitignored): `tw-pg/` and `tw-lite/` stage logs,
`probe-reads.mjs`, `stage{1,3,4}-*.sh`, `b508-cache-timings.txt`.

Binary state: chunked uploads (B5-01/02), the busy-retry/503 mapping
(B5-04), commit-side metrics (B5-07) and the verify-summary fix
(B5-03) are all LANDED at this HEAD — the re-run measures the fixed
product, which is what B5-09's docs decision needs.

### The ingest comparison (all uploads rc=0, first-attempt commits, zero rollbacks)

| Probe | digest SQLite (old binary, quieter host) | SQLite twin (this binary) | Postgres (this binary) |
|---|---|---|---|
| single 50k batch (Run-A, cap raised) — batch tx | 288s fresh / 1,197.5s grown (both attempts rolled back by client timeout) | **560.9s** (client 567.6s; RSS peak ~706MiB, settles 294) | **762.1s** (client 775.6s; RSS peak ~522MiB, settles 71) |
| 8 parallel 2k uploads | total 143.5s, each 142-143s (serialized), 1 BUSY 500 + 2 job failures | total **86.6s**, each 81-87s (serialized), **0 errors** | total **62.8s**, each 47-63s (**true parallelism**), 6 transient 500s — see PG-2 |
| chunked 50k (Run-B, shipped defaults: 2000 files/20MB) | n/a (un-uploadable then) | wall 1,391.3s, 29 chunks, sum 1,380.9s, per-chunk p95 in (60,120]s, RSS 190→282MiB | wall **728.5s**, 29 chunks, sum 699.7s, per-chunk p95 in (30,60]s, RSS 73→76MiB |
| shadow rows (upload_files vs landed files) | 218k rows for 66k results (the B5-03 pathology) | exact 1:1 per project (50,000 / 50,000+2,000 / 16,000) | exact 1:1 (50,000 / 51,878 / 16,000) — **zero re-POST multiplication anywhere** |
| outbox rows for ~116-118k results | per-result fan (50k events/batch) | — | **4,100 total** (per-result fan gone — B5-06 coalescing landed) |
| DB size | 289MB / 66k results ≈ 4.4KB/result | 369MB / 116k ≈ 3.2KB/result | 526MB / 118k ≈ **4.5KB/result** |

Reads (warm, 8 iters, p50 ms; the digest's SQLite idle numbers quoted
for scale, the twin for same-ambient):

| Surface | demo @2.7k (digest) | twin @9k-latest/50k-rows | PG @9k-latest | twin @50k-latest | PG @50k-latest |
|---|---|---|---|---|---|
| tree root suite | 19.3 | 187.2 | 109.0 | **1,028.8** | **390.2** |
| tree root behaviors | 16.3 | 172.4 | 105.5 | 752.5 | 391.5 |
| tree root defect | 6.8 (150.5KiB) | 103.0 (160.8KiB) | 69.3 | 397.5 (151.4KiB) | 252.6 (151.4KiB) |
| results page 50 | 3.7 | 36.0 | 26.8 | 58.6 | 32.0 |
| results + RSQL failed | 5.1 | 37.1 | 26.3 | 62.8 | 35.3 |
| results + FTS message~="error" | 5.3 | 77.1 (0 hits) | 54.2 (50 hits — see PG-4) | 99.3 (0 hits) | 61.3 (50 hits) |
| run detail | 3.6 | 38.4 | **435.6** (PG-3) | 85.7 | **453.8** |
| testruns list 50 | 0.9 | 36.1 | **347.2** (PG-3) | 99.9 | **384.8** |
| dashboards batch (6 widgets) | 2.6 | 110.1 | 76.7 | 107.5 | 106.9 |
| reads while writer held | unaffected (WAL) | — | **unaffected (MVCC)**: tree 333-380ms, results 36-74ms, all 200s during a concurrent 2k batch | — | — |

### Findings (PG re-run register)

- **PG-1 (must for the PG tier, confirmation of the digest's shape
  note).** Postgres removes the instance-global writer — the burst
  parallelizes (62.8s vs 86.6s wall; each upload 47-63s vs a hard
  serialization at 81-87s) — but the per-batch statement fan now pays
  a round trip per statement: the SAME single 50k batch that SQLite
  commits in 560.9s takes **762.1s on PG (1.36×)** at ~600k
  statements. B5-01(c)'s multi-row INSERT diet is therefore a
  POSTGRES fix at least as much as a SQLite one: every statement it
  removes saves a round trip, not just lock time.
- **PG-2 (must — new bug, PG-only, reproducible).** 8 concurrent
  first-sighting uploads on a fresh project: 6 of 8 die with
  `ingest internal error … insert testRun: sql: transaction has
  already been committed or rolled back` (serve.log 23:41:44.38x),
  all converging via the CLI's silent retry (rc=0 ×8; zero data loss;
  `uploads_total{ok}` = the clean 16). Mechanism (code-cited):
  `CreateTestRun` (`internal/ingest/service.go:2885`) loses the
  concurrent PROJECT-insert race, does `_ = tx.Rollback()`
  (`:2961`), then FALLS THROUGH to the testRun INSERT on the dead tx
  (`:2970`) → `ErrTxDone` → 500. Any non-CLI client (curl, CI
  reporter plugin) sees a 500 on an ordinary sharded-CI start. The
  lost-project-race path must re-begin (or return the 503 race
  signal) instead of continuing on the rolled-back tx. SQLite never
  hits it (single serialized writer). Tier-3 zone (internal/ingest).
- **PG-3 (should — PG read-path regression, measured).** The live
  known-fails badge (`ResolvedSinceFails`, `internal/ingest/
  verdict.go:77`) is a per-request COUNT over the run's failed/broken
  latest results with correlated defect EXISTS/COUNT subqueries, and
  the testruns LIST enriches EVERY finished row with its own call
  (`internal/query/service.go:413-431` — an N+1 over the page). On
  PG @ a 50k-row run: **run-detail 435-454ms, testruns-list
  347-625ms** (the badge query seq-scans test_results — 50k rows,
  47k filtered — then probes defects per failed row; EXPLAIN cited
  in the probe notes). SQLite pays the same shape at 38-86ms (raw
  in-process scan speed hides it). Fix directions: batch the page's
  badges into one query, bound it, or ride the run marker (a badge
  snapshot invalidates exactly when defect-plane state moves — same
  seam as B5-08's defect-mode exclusion). Query-plane half is this
  lane's zone; the SQL is internal/ingest's.
- **PG-4 (should — cross-backend FILTER SEMANTICS divergence).**
  `message~=` (and any dictionary-FTS field) compiles to `ILIKE
  '%term%'` on Postgres but FTS5 token-prefix `"term"*` on SQLite
  (`internal/query/compile.go:436-465`, both lanes intentional per
  their comments). Same data, same query, different answers —
  verified on the twins: `message~="error"` → PG 50 hits ("Assertion
  **Error**" mid-token substring), SQLite 0; `message~="tion"` → PG
  50, SQLite 0; whole words (`expected`) and word prefixes (`asser`)
  agree on both. A saved filter silently changes meaning with the
  deployment backend — against the portable-SQL law's spirit.
  Alignment is a semantics decision (make PG prefix-match, or make
  SQLite substring-scan), not a one-liner; flagged for the spec.
- **PG-5 (shape parity).** DB size ≈ 4.5KB/result (PG) vs 3.2KB
  (twin SQLite) vs the digest's 4.4KB — same class, PG no thinner.
  Chunked-ingest RSS is flat on both (73→76 / 190→282MiB); the
  single-batch RSS spike survives on both (peaks ~522/~706MiB).
- **PG-6.** Reads under a held writer: unaffected on PG (MVCC),
  matching the digest's WAL finding for SQLite — the read plane
  stays healthy on both backends under ingest.
- **Shadow rows re-show (the judgment's correction, delivered):**
  rows-per-re-POST is now **zero** on both backends — no re-POST
  occurred in any probe (every upload rc=0 first try), and the
  counts table above is exact 1:1. The 218k pathology is closed by
  the landed verify-summary fix (B5-03).
- Probe incident (honesty note): an EXTERNAL `docker stop` killed
  the PG container mid-lane at 00:32 local (clean shutdown, another
  workspace's cleanup — not a crash; data intact, server pool
  recovered on container restart). One mid-write read probe was
  invalidated by it (fast 5xx read as "fast reads") and re-run with
  status checks — the numbers above are from the valid run.

### B5-08 — the tree cache: measured, then built (this lane)

**The missing P3 point is now real.** With chunking landed, a true
50k-latest run uploads cleanly on both backends; the uncached tree
root costs **390-556ms on PG and 753-1,029ms on SQLite per request
per viewer** (the digest's ~0.5s projection confirmed, both sides).
At demo scale it stays 19-24ms — the cache was rightly NOT built
then; at bar scale it is a wall-class cost × every viewer × every
open.

**The ETag seam audit (what invalidates what).** The run marker
(`TestRunETag` = MAX(event_outbox.id) for the run,
`internal/query/service.go:638-643`; 0.1ms on PG — backward pkey
scan, bounded by the 4096-row prune window worst-case) is bumped by
EVERY write that reshapes a classic-grouped tree: ingest events,
result hide/unhide and run hide/unhide (`internal/ingest/hide.go:283`
emits run-scoped), flaky marks (in-tx). Two write families move NO
run marker and reshape trees: **defect state changes**
(`defect.updated` is project-scoped — empty testrun_id,
`internal/triage/defects.go:538,901,972`) and **settings-derived
custom grouping levels**. A hidden run never reaches the cache (the
existence/visibility gate runs first and 404s).

**Built (`internal/query/tree_cache.go` + `tree.go` + service
wiring, this lane):** an LRU (16 entries) of built `*TreeResult`
keyed on (org, project, run, resolved groupBy/mode, node, filter,
limit, **marker**) consulted after the gate. Classic groupers only —
defect mode and custom tokens BYPASS by design (their invalidation
clocks do not exist yet; documented in the code). No write-seam
hooks needed: the outbox IS the invalidation.

Acceptance (the 50k-latest runs, same machines):

| tree root suite @50k-latest | cold (miss) | warm (hit) |
|---|---|---|
| Postgres | 556.2ms | **6.9ms p50 / 12.2 p95** (80×) |
| SQLite twin | 777.4ms | **1.3ms p50 / 2.2 p95** (600×) |

Pinned at scale: the defect-mode tree stays uncached (531.5ms then
524.6ms — both full computes); a REAL ingest onto the cached run
(2k chunk → marker bump) forces the recompute (739.6ms, fresh data)
and re-warms (11.4ms). Unit+race tests:
`internal/query/tree_cache_test.go` (hit-serves-same-pointer,
marker invalidation, per-shape keys, defect/custom bypass, hidden-run
404-before-cache, LRU eviction/promotion, nil-safety) — green.

Served 304s to repeat viewers (the judgment's variant) would need
the handler to speak If-None-Match (`internal/server` zone, not this
lane's); the service-side cache already removes the compute, which
is the measured cost. The marker could additionally ride the
response as the ETag when that lane happens.

### B5-10 — the defect-tree cap: premise corrected, NO change (the reasoned exception)

The finding said "child cap 1000 vs 200 elsewhere ⇒ ~10× payload"
citing `tree.go:28-29`. Those two constants are the SHARED pair:
`DefaultTreeChildren = 200` (the default for EVERY grouping,
`tree.go:674-678`) and `MaxTreeChildren = 1000` (the shared hard
ceiling a client may ask for). The web sends `TREE_PAGE = 200` for
all groupings and load-mores to `TREE_MAX = 1000` the same way
(`web/src/components/report/ResultsTreeSidebar.vue:268-269`). There
is no 1000-vs-200 divergence to align. The ~10× payload is real but
has a different mechanism, verified live: the defect root's children
are RESULT LEAVES (defectless results live at the root by design —
`defectGroupTree`, `tree.go:450-474` "a leaf at its nearest known
ancestor"), each carrying the full ResultItem, while the suite
root's children are group summaries. Measured on the demo's biggest
run: suite root 2,989B vs defect root 154,096B = 200 leaves × ~770B,
truncated=true, totalChildren=758 — the cap already bounds it. The
defect-tree grouping itself is Testorama's own V3-E surface (Allure
has no defect-grouped results tree; the parity oracle's tree pages
its own children), so no Allure-parity cap exists to match. Payload
relief comes from B5-05's wire compression (151.4KiB → 15.1KiB gz,
measured this lane) — tier-1's lane. **No code change; nothing to
align.**

### B5-09 disposition (numbers delivered; docs edit belongs to its own lane)

The bar deployment question now has both sides measured: SQLite
serializes all writers (the 8-lane burst is a queue: 86.6s this
binary) and PG parallelizes them (62.8s) but costs ~1.36× per batch
on the statement fan (PG-1) while its OWN read plane regresses on
the live badge (PG-3) — "Postgres for the bar" is directionally
right (PG-2 must fix first; PG-3 should) and the honest docs
sentence is: *Postgres removes the single-writer queue and keeps
reads MVCC-clean under ingest, at ~1.4× per-batch ingest cost until
the B5-01(c) statement diet lands; SQLite remains the right default
for single-box/small teams.* The deployment-docs edit (DEVELOPMENT/
README) is the B5-09 fix lane's to make against these numbers.
