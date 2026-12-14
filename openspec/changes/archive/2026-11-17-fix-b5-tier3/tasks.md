# Tasks: fix-b5-tier3

- [x] 1. Baseline probe (BEFORE): server probe + Go probe at the 50k shape
      (per-chunk holds, total wall, SSE frame count) recorded in evidence.md
- [x] 2. Profile the batch transaction at the 50k shape; name the hot
      per-testcase seams (CPU profile + EXPLAIN QUERY PLAN) in evidence.md
      — latestResultForCase, 90.3% of ingest CPU, quadratic per-chunk
- [x] 3. Red test: a batch of N results emits exactly ONE live frame
      (batch.ingested), zero result.ingested frames (server-level +
      live-level) — confirmed RED on pristine behavior first
- [x] 4. B5-06 coalescing in internal/live: tail + replay skip
      result.ingested rows (SQL-level); SSE-contract tests updated;
      testo watch E2E readiness wait moved to batch.ingested
- [x] 5. Slim the top seam in internal/ingest (batched retry-chain
      seeding via latestResultsForCasesTx); Go probe re-run — see 6
- [x] 6. AFTER probe: same server shape; deltas recorded (wall 1805.9s →
      290.8s; hold sum 1682.6s → 215.7s; result.ingested frames 49,947 →
      0, batch.ingested 29 → 29)
- [x] 7. Docs: deployment-modes bar-scale paragraph
      (docs/self-hosting/database-storage.md — "Sizing: when to move to
      Postgres")
- [x] 8. Gates: build/vet/fmt/docs green; touched suites + reds green
      (pre-existing box failures documented in evidence.md §5)
