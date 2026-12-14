# Evidence: fix-list-performance — the numbers

All measurements on the live demo (`.demo/`, SQLite) unless labeled
otherwise. Demo DB at measurement: 52 testruns, 23,367 test_results,
256,804 upload_files, 27 defects (all open — no closed-defect badges
exist on live data, so badge values are 0 everywhere both before and
after; semantics parity is pinned by test, not by live data).

## 1. BEFORE — the endpoint, broken down

`GET /api/v1/projects/{p}/testruns?limit=50`, 30 iterations (curl),
old binary:

| project | p50 | p95 | max |
|---|---|---|---|
| demo (28 runs, 27 finished) | 4.3ms | 6.5ms | 10.4ms |
| avantgarde-system-integration-test (4 runs, 3 finished, 758/952-result runs) | 15.9ms | **54.7ms** | 82.8ms |
| examples-large (10 runs) | 19.1ms | 22.2ms | 23.8ms |
| examples-js (7 runs) | 2.3ms | 3.4ms | 5.5ms |

Parts (SQLite `.timer`): COUNT 2.0ms (covering index) · page query
2.0ms (index + temp B-tree for the ORDER BY tail) · badge enrich =
one `ResolvedSinceFails` per finished row, 0.1–12ms per row
(`SEARCH r USING INDEX ix_results_filename` + 4 CORRELATED SCALAR
SUBQUERY blocks per failing row). The avantgarde p95 IS the enrich
term: N per-row scans.

The fable review's bar-scale numbers for the same endpoint on
Postgres (`add-fable-deep-review/block-5-evidence.md`, PG-3):
**347.2ms @ 9k-latest / 384.8ms @ 50k-latest per page**, the badge
query the dominant term (per-row seq-scan of test_results — 50k rows,
47k filtered — plus per-fail defect probes).

Payload: 11,724B raw / 2,120B gzip for 28 rows — not a named cost.

## 2. BEFORE — the first-paint path (headless Chromium 157)

Direct URL `/spaces/testing/projects/demo/testruns` (warm): DCL 58ms;
`/api/v1/projects` + `/api/v1/me` fire at 54ms IN PARALLEL with the
view chunk (the list is NOT serialized behind them); first list fetch
starts 96ms, responds ~19ms ⇒ **first rows ~115ms after nav start**.
Click-through from the dashboards landing: **~85ms click-to-rows**.
The auxiliary mount fetches (properties, filters ×2, settings ×2,
label-kinds, property-keys) are each 1–12ms, parallel, off the
critical path. First paint was never the wait.

## 3. BEFORE — the real finding: the 3-second poll loop

Resource-timing on an idle, visible runs tab (nothing ingesting, no
live runs): the list endpoint is re-fetched **every 3,000ms, forever**
— 38 identical `GET …/testruns?limit=50` in 64s — and NO
`/api/v1/events` request ever appears. Code cause: `live.ts` dials
through `this._fetcher!` but no production caller passes a fetcher
(all pass only `{ apiKey }`) ⇒ synchronous TypeError ⇒ 4 failures in
~2s ⇒ permanent poll fallback ⇒ every 3s tick fires `onResume` ⇒ full
list refetch (COUNT + page + N×badge). The server's SSE endpoint is
healthy (`: connected` in ~1ms).

Cost model: demo scale 5–55ms × 20/min/tab of invisible waste; at the
review's bar scale on Postgres each poll is 347–625ms of DB time ×
20/min × every open tab — a permanently busy read plane that the
owner's real navigation queues behind. **This is the "why" the owner
feels.**

## 4. THE FIXES

- **F1** `web/src/stores/live.ts` — the transport defaults to the
  platform `fetch` (normalized through the same `new URL(input,
  window.location.origin)` seam the API client uses; absolute
  split-deployment bases pass through unchanged). Injected fetchers
  keep precedence. The 3s poll remains the genuine proxy-stripped
  fallback it was designed to be.
- **F2** `internal/ingest/verdict.go` `ResolvedSinceFailsBatch` +
  `internal/query/service.go` `enrichResolvedSince` — ONE query for
  the page's finished runs (per-run project + finish stamp JOINed
  from the testruns row, `GROUP BY r.testrun_id`), per-row fallback
  on a batch-level error. The predicates share `knownFailLinkExists`'s
  state sets via a column-bound twin (`knownFailLinkExistsBatch`) —
  no second copy to drift, parity pinned by test.

## 5. AFTER — same demo, same battery (new binary, batched enrich)

| project | p50 | p95 | max |
|---|---|---|---|
| demo | 2.6ms | 3.1ms | 4.6ms |
| avantgarde-system-integration-test | 9.4ms | **11.8ms** | 55.9ms* |
| examples-large | 15.5ms | 16.5ms | 23.6ms |
| examples-js | 1.1ms | 1.7ms | 1.7ms |

avantgarde p95 **54.7ms → 11.8ms (−78%)**; demo p50 4.3 → 2.6ms.
Structural: ≤51 badge reads → 1 per page (the win compounds with run
size — the PG bar-scale page drops 50 seq-scan round trips to 1; the
deeper PG-3 half, a badge snapshot on the run-marker seam, stays with
the ingest tier-3 lane).
*one cold outlier (first request after restart); the p50/p95 are the
honest warm numbers, same as the BEFORE battery.

## 6. AFTER — the request-count proof (the F1 fix)

Same idle-tab protocol, dev server (current source, HMR) proxying to
the demo API: `GET /api/v1/events?topics=project.demo` **[200,
streaming]** appears immediately; the live dot renders ON; list
fetches over **114s of idle visibility: exactly 2** (the initial load
+ the one connect-established true-up) — vs 38 in 64s before
(≈70 extrapolated to the same window). **20 list GETs/min/tab → 0.**

## 7. What the numbers did NOT name (measured, left alone)

- Payload slimming: 2.1KB gzip for a 50-row page; already
  omitempty-slim.
- First-paint re-ordering: the list fetch is already parallel with
  projects/auth; first rows at ~115ms warm.
- COUNT elimination: 2ms, covering index.
- Auxiliary fetch dedup (`filters` ×2, `me/prefs` ×3–4 per nav):
  each ≤12ms warm, off the critical path — noted for a UI-hygiene
  lane.
- The dashboards landing a fresh visitor sees (the runs list needs a
  click): a product question (default landing), not a perf bug.

## 8. Tests

- `internal/ingest` `TestResolvedSinceFailsBatchParity` — batch ≡
  per-row across fixed/verified/invalid × case-link/occurrence ×
  before/after finish, open-defect and defect-free and broken-fail
  runs, live-run exclusion, multi-project pages (per-run project
  isolation), shuffled page order, empty page. (Writing it surfaced a
  real semantic fact: cases are per-project STABLE entities — one
  run's open case-defect "knows" another run's same-case fail; the
  matrix uses distinct cases per run.)
- `internal/query` `TestListBadgeBatched` (badges arrive through the
  list's one batched source; live rows badge-free) and
  `TestListBadgeDegradedNeverBreaksRows` (a dead read pool leaves
  rows badge-less and whole — the additive-badge posture).
- `web/tests/sse.spec.ts` "connects with the platform fetch when no
  fetcher is injected" — platform fetch dials, zero failure streak,
  no poll timer, injected-fetcher precedence intact.

## 9. Gates

fmt rc=0 · lint rc=0 · `just build` + `just build thin` green ·
`internal/query` FULL at -race green (211s) · `internal/ingest` FULL
at -race green (250s) · web vitest: 2,201 passed, sse.spec 15/15.
Full `just check`: 3 attempts, each failing in `_test-tier2` on
ROTATING packages (triage SQLITE_BUSY, ops budget, version binary) —
every failing test green in isolation, none in touched code; this
worktree's box runs sibling lanes' batteries concurrently (their
files changed mid-lane). The demo DB was never mutated (read-only
probes; demo server restarted on the new binary, data kept).
