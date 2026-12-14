# Tasks: fix-list-performance

- [x] 1. MEASUREMENT (before): endpoint p50/p95 ×30 per project on the
      live demo; the SQL parts (COUNT / page / per-row badge) with
      EXPLAIN QUERY PLAN; payload size; the first-paint waterfall
      (direct URL + click-through) in a real browser; the 3s poll-loop
      count (38 list GETs / 64s idle tab) and its code cause — all in
      design.md §1
- [x] 2. Spec: openspec change fix-list-performance (proposal, design,
      query-api + live-events deltas, tasks)
- [x] 3. F1 (web): live.ts defaults the transport to the platform
      fetch when no fetcher is injected — SSE restored, poll loop only
      for genuinely broken streams; seam test in web/tests/sse.spec.ts
- [x] 4. F2 (Go): ingest.ResolvedSinceFailsBatch — one query for the
      page's finished runs (JOINed project/finish stamps, shared
      predicates with ResolvedSinceFails); query.enrichResolvedSince
      batches with per-row fallback on batch error
- [x] 5. Parity test (Go): batch == per-row across the defect-state ×
      link-level matrix, multi-project (virtual) pages, live-run
      skipping, empty pages; fallback path exercised
- [x] 6. VERIFICATION (after): same demo, same curl battery — p50/p95
      before/after; the idle-tab request count (list GETs in 64s:
      38 → 1 + one SSE stream); before/after table in evidence.md
- [x] 7. Gates: just check (fmt+lint+race suite+build) + focused
      suites (internal/ingest verdict, internal/query) + the web specs
      for the runs-list surface
- [x] 8. Evidence doc for the owner's "why": evidence.md — the numbers,
      the two causes, the fixes, the before/after
