# Proposal: fix-list-performance — the runs list, measured then fixed

## Why (the owner's words)

> "It can take a long time until I see test runs, why? We need to improve
> performance. Start a task for performance measurement and improvements .."

A measurement-first lane: name the causes with numbers before touching
anything. The measurement (below, and in `design.md` / `evidence.md`)
against the LIVE demo (52 testruns / 23,367 results / 256,804
upload_files / 27 defects) plus the fable review's bar-scale PG numbers
(`add-fable-deep-review/block-5-evidence.md`, PG-3) names exactly two
causes worth fixing:

1. **F1 — the SPA's live stream never connects; every live page polls
   the full list every 3 seconds forever.** `web/src/stores/live.ts`
   requires an injected `fetcher` for its fetch-based SSE transport, but
   NO production caller passes one (all pass only `{ apiKey }`), so
   `connect()` throws synchronously, four instant "failures" trip the
   poll fallback within ~2s, and the page refetches the ENTIRE list
   endpoint (COUNT + page query + per-row badge enrich) every 3s for
   every open tab. Measured on the demo: **38 identical
   `GET /projects/{p}/testruns?limit=50` in 64s on an idle page** (20
   req/min/tab; the SSE endpoint itself answers in ~1ms). At the
   review's bar scale on Postgres each of those polls costs
   **347–625ms** (PG-3) — several tabs = a permanently busy read plane,
   and the run the owner actually waits for queues behind the noise.
2. **F2 — the list enriches EVERY finished row with its own badge
   query (N+1).** `ListTestRuns` calls `ingest.ResolvedSinceFails` once
   per finished row (`internal/query/service.go` enrich loop). At demo
   scale each read is 1–12ms (indexed) but ×28 rows × every poll; on
   Postgres at a 50k-result run the badge query seq-scans test_results
   **per row** — the review measured the whole list at 347–625ms with
   the badge the dominant term (PG-3, `internal/query/service.go`
   enrich + `internal/ingest/verdict.go`). One batched query for the
   page's runs collapses ≤51 round trips into 1 with identical
   semantics.

Measured and explicitly NOT fixed (numbers do not name them — see
`design.md`): the list payload (11.7KB raw / 2.1KB gzip for 28 rows,
already omitempty-slim), the first-paint serialization (the list fetch
is NOT blocked by projects/auth — parallel, first response ~115ms warm
direct-URL), the COUNT+page query pair (2ms/2ms demo, indexed), and the
auxiliary mount fetches (properties/filters×2/settings×2/label-kinds,
each ≤12ms warm — noted, in-zone dedup deferred).

## What Changes

- `internal/ingest/verdict.go` — `ResolvedSinceFailsBatch`: ONE query
  computing the live badge for a page of finished runs (per-run project
  + finish stamp joined from the testruns row, GROUP BY testrun_id),
  semantics identical to `ResolvedSinceFails` (same predicates, same
  shared `knownFailLinkExists` constant — no second copy to drift).
- `internal/query/service.go` — `enrichResolvedSince` uses the batched
  read for the page; on a batch-level query error it falls back to the
  existing per-row loop (one bad read must not zero the page's badges).
- `web/src/stores/live.ts` — the shared live connection defaults its
  transport to the platform `fetch` when no test fetcher is injected,
  restoring SSE-first on every healthy deployment (the 3s poll remains
  the proxy-stripped fallback it was designed to be).
- Tests: Go parity test (batch == per-row across defect states, both
  link levels, multi-project pages, live-run skipping) + a web seam
  test (no injected fetcher ⇒ platform fetch used ⇒ SSE connects, no
  poll loop).
- `evidence.md` — the numbers: endpoint p50/p95 before/after on the
  same demo data, the request-count drop (polls → SSE), the EXPLAIN
  plans, and the first-paint waterfall.

## Impact

Specs: `query-api` (ADDED requirement — the list's live-badge enrich is
one batched read), `live-events` (ADDED requirement — the shared live
transport defaults to the platform fetch). Zones: internal/query,
internal/ingest (one function beside its sibling — flagged in the lane
report), web/src/stores/live.ts (the runs list's data path).
