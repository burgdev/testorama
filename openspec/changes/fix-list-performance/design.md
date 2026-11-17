# Design: fix-list-performance — the measurement, then the two fixes

## 1. THE MEASUREMENT (BEFORE, live demo @ 8670, SQLite, warm)

Demo DB at measurement time: 52 testruns, 23,367 test_results,
256,804 upload_files, 27 defects, 101 defect_occurrences. Biggest
latest-per-case run: 1,077 results (demo), biggest raw-results run
9,400 rows (avantgarde).

### 1a. The endpoint, broken down

`GET /api/v1/projects/{p}/testruns?limit=50` (30 iterations, curl):

| project | p50 | p95 | max |
|---|---|---|---|
| demo (28 runs) | 4.3ms | 6.5ms | 10.4ms |
| avantgarde (4 runs, 3 finished) | 15.9ms | 54.7ms | 82.8ms |
| examples-large (10 runs) | 19.1ms | 22.2ms | 23.8ms |
| examples-js (7 runs) | 2.3ms | 3.4ms | 5.5ms |

Parts (SQLite `.timer`, demo DB):

- COUNT: 2.0ms (covering index `ix_testruns_project_verdict`)
- page query: 2.0ms (`ix_testruns_project` + temp B-tree for the
  ORDER BY tail)
- badge enrich: 28 rows → 28 × `ResolvedSinceFails`; per-row 0.1–12ms
  (indexed `ix_results_filename` SEARCH + 4 correlated defect
  subqueries — EXPLAIN QUERY PLAN in evidence.md). The avantgarde p95
  (54.7ms) IS the enrich term: 3 finished runs × 758/952-result scans.

EXPLAIN QUERY PLAN shapes (evidence.md has the full text):

- badge: `SEARCH r USING INDEX ix_results_filename (testrun_id=?)` +
  4 CORRELATED SCALAR SUBQUERY blocks over defects/defect_links per
  failing row. Cheap on SQLite at ≤1k results/run; on Postgres at a
  50k-result run the review measured the SAME shape seq-scanning
  test_results (50k rows, 47k filtered) per row — 347–625ms per page.
- page: `SEARCH l USING INDEX ix_testruns_project (project_id=?)` +
  `USE TEMP B-TREE FOR LAST TERM OF ORDER BY`.
- count: `SEARCH l USING COVERING INDEX ix_testruns_project_verdict`.

Payload: 11,724B raw / 2,120B gzip for 28 rows (≈75B/row gzipped,
omitempty already applied). NOT a number-named cost.

### 1b. The first-paint path (browser, headless Chromium 157)

Direct URL `/spaces/testing/projects/demo/testruns` (warm, measured via
performance.getEntriesByType):

- document → DCL 58ms; TestRunsView chunk starts 55ms (11.8KB);
  `/api/v1/projects` + `/api/v1/me` at 54ms **in parallel** (the list
  is NOT serialized behind them);
- first list fetch starts 96ms, response ~19ms ⇒ **first rows at
  ~115ms** after navigation start;
- auxiliary mount fetches: properties, filters ×2, settings ×2,
  label-kinds, property-keys — each 1–12ms warm, parallel, off the
  critical path (they feed the filter builder, not the table).

Click-through from the dashboards landing (the owner's path — a fresh
visit to `/` lands on a project's DASHBOARD, never the runs list):
click → list starts +24ms (chunk + mount), response 59–68ms ⇒
**~85ms click-to-rows**. The list's first render is NOT the owner's
wait — the wait is the steady-state hammering below.

### 1c. THE cause the numbers name first: the 3-second poll loop

Resource-timing on an idle, visible runs tab (nothing ingesting, no
live runs): **the list endpoint is re-fetched every 3,000ms, forever**
— 38 identical `GET .../testruns?limit=50` in 64s; plus
`/me/nav-badges` every 60s. No `/api/v1/events` request EVER appears:
the SSE transport never runs. Cause (code): `live.ts` keeps
`this._fetcher` unset unless a caller passes `opts.fetcher`; every
production caller passes only `{ apiKey: () => storedKey() }`
(TestRunsView ×2, TestRunReportView, CaseChangelogPanel,
CaseCommentsPanel). `connect()` does `await this._fetcher!(url, …)` —
a synchronous TypeError, caught as a transport failure; four strikes
in ~2s (backoff 300/600/1200ms) ⇒ `_startPolling()` ⇒ every 3s tick
fires every consumer's `onResume` ⇒ the runs view's 1.5s-debounced
FULL refetch. The server's SSE endpoint is healthy (`: connected`
frames, ~1ms).

Cost model: demo scale ≈ 5–55ms × 20/min/tab of pure waste (invisible
locally, but the avantgarde p95 shows it scales with run size); at the
review's bar scale on Postgres each poll is 347–625ms of DB time ×
20/min × N tabs — a permanently busy read plane. This is the "why is
it slow" the owner feels: their real navigation queues behind noise.

### 1d. The second cause: the N+1 badge enrich (PG-3, list half)

`ListTestRuns` → `enrichResolvedSince` → one `ResolvedSinceFails` per
finished row. At bar scale (PG @ 50k-result run) the review measured
the list at **347.2ms (9k-latest) / 384.8ms (50k-latest)** with the
badge the dominant term (PG-3: per-row seq-scan of test_results +
per-fail defect probes). SQLite hides the same shape behind raw
in-process scan speed (38–100ms @ 50k). Fix direction chosen (the
review's own): **batch the page's badges into ONE query** — ≤51 round
trips → 1, one scan of the page's failing results. The deeper PG-3
half (badge snapshot on the run marker seam) stays with
internal/ingest's tier-3 lane; this change ships the query-plane fix.

## 2. THE FIXES (only what the numbers named)

### F1: default the live transport to the platform fetch

`web/src/stores/live.ts`: `connect()` uses `this._fetcher ?? fetch`.
Injected fetchers (tests, jsdom guards) keep working; healthy
deployments get SSE-first — the 3s poll loop only engages for
proxy-stripped streams, which is the designed fallback. The steady
state on an idle page drops from 20 full-list reads/min to zero
requests (the SSE connection idles on server keepalives).

### F2: one batched badge query for the page

`internal/ingest/verdict.go` — `ResolvedSinceFailsBatch(ctx, q,
rebind, runIDs []string) (map[string]int64, error)`:

```sql
SELECT r.testrun_id, COUNT(*)
FROM test_results r JOIN testruns l ON l.id = r.testrun_id
WHERE r.testrun_id IN (…page's finished ids…)
  AND r.is_latest = 1 AND r.status IN ('failed','broken') AND r.hidden = 0
  AND NOT (…knownFailLinkExists with d.project_id = l.project_id…)
  AND (…closed-after-close-time subqueries with
       d.project_id = l.project_id AND
       COALESCE(d.fixed_at, d.verified_at, d.updated_at) > l.finished_at…)
GROUP BY r.testrun_id
```

Per-run project and finish stamp come from the JOINED testruns row —
exactly the values the per-row call bound (`items[i].ProjectID`,
`items[i].FinishedAt`). `finished_at IS NULL` can never satisfy the
`>` predicate, and only finished ids are passed, so semantics are
identical. The predicates share `knownFailLinkExists` and the state
sets with the single-run version — one home, no drift copy.

`internal/query/service.go` — `enrichResolvedSince` collects the
page's finished ids, calls the batch once, applies per-row counts; on
a batch-level error it logs once and falls back to the per-row loop
(the existing posture — one bad read must not zero the page's badges).

NOT done (numbers said no): payload slimming (2.1KB gzip), first-paint
re-ordering (already parallel), COUNT elimination (2ms), auxiliary
fetch dedup (≤12ms each; noted for a UI-hygiene lane).

## 3. THE VERIFICATION

- BEFORE/AFTER endpoint p50/p95 on the same demo data (curl ×30).
- The request-count proof: idle runs tab, 64s window — list fetch
  count BEFORE (38) vs AFTER (1 + SSE connect).
- Determinism-first tests (no timing assertions): Go parity test
  batch-vs-per-row across the defect-state × link-level matrix,
  multi-project pages, live-run skipping, empty-page; web seam test —
  no injected fetcher ⇒ platform fetch ⇒ conn goes live, no poll
  timer.
- Gates: `just check` + touched suites (`internal/ingest`,
  `internal/query`, web vitest for the runs-list surface).
