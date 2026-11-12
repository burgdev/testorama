# add-usage-precompute — tasks

## 1. Rollup (read side)

- [x] 1.1 `LatestUsageRollup` (internal/ops/usage.go): the newest
      usage_snapshots bucket — per-project rows + the org-total row + the
      as-of stamp (MAX(created_at) over the bucket) — one PK-range read;
      nil (= no rollup yet) is the live-fallback signal
- [x] 1.2 `UsageHistoryAll` (internal/ops/usage.go): every project's
      trailing-N-days trend in ONE query (the per-card N+1 goes away)
- [x] 1.3 The storage view read path (internal/server/routes_storage.go,
      instance plane): summary strip + per-project rows + the 14-day trend
      all read the rollup; org-bound principals keep the live unions
      (their precompute is the tenancy lane's work — recorded)
- [x] 1.4 Just-now delta policy (owner ruling in proposal): NO live
      aggregation at open — every byte/row figure is the rollup's as-of
      state; the only live reads are cheap metadata (project list, quota +
      retention config, jobs registry, in-memory quota-run state). Stated
      in the view copy, the spec delta and the API description
- [x] 1.5 Fresh install fallback: no snapshot rows → the legacy live path
      answers once (small DBs are fast) with as_of=0 rendered "live"

## 2. Rollup (maintenance)

- [x] 2.1 The analytics-rollup job (the existing analytics_daily cadence,
      hourly) writes today's usage snapshot every pass — NO second
      scheduler; the quota job's existing write (00030 phase E) stays
- [x] 2.2 `RecomputeUsageRollup` (internal/ops/usage.go): one build verb
      = ledger usage (GlobalUsage/ProjectUsageAll) + WriteUsageSnapshots +
      the fresh rollup — shared by the job carrier and the refresh verb
- [x] 2.3 NO migration: usage_snapshots (00030) IS the rollup — it already
      carries blob/pinned/DB/row figures per project per day + the as-of
      stamp; analytics_daily stays untouched (decision recorded in
      proposal terms: reuse beats new columns)

## 3. Freshness + refresh verb

- [x] 3.1 `as_of` epoch-ms field on the usage payload (the only API shape
      change; 0 = live fallback); OpenAPI table + golden regenerated
- [x] 3.2 POST /api/v1/admin/usage/refresh: recomputes the rollup now,
      returns the fresh view envelope; usage:read plane (recomputed
      derived data, no content mutation); audited (usage.read rows with
      refresh=true)
- [x] 3.3 StorageView renders the as-of stamp ("as of HH:MM", date when
      older than today, "live" on fallback) + a Refresh verb that swaps in
      the fresh envelope without blanking the page

## 4. Acceptance + evidence

- [x] 4.1 Server it test: figures pin to the snapshot (ledger mutations
      do not move the view until refresh), refresh advances as_of and the
      numbers, fallback renders live figures, refresh audited
      (TestUsageViewReadsRollupNotLedger, TestUsageViewLiveFallbackWhenNoRollup,
      TestUsageRefreshAuthBoundary)
- [x] 4.2 Ops tests: rollup reader semantics, one-query history, the
      analytics job carrier writes the snapshot (usage_rollup_test.go +
      TestAnalyticsRollupCarriesUsageSnapshot)
- [x] 4.3 Web spec: as-of stamp, live label, refresh verb, policy copy
      (10 tests green, 5 new)
- [x] 4.4 The measured numbers in the lane report: view read path at the
      owner-shape specimen <500ms law = 22.7ms measured; rollup
      maintenance per sweep <2s law = 178ms measured; legacy live path on
      the same DB = 140ms at today's 33,994 live refs (≈1.26s extrapolated
      at the 304k owner peak — the reported ~1.2s floor). Specimen opened
      READ-ONLY (mode=ro .backup to $TMPDIR/usage-evidence.db), never
      written
- [x] 4.5 Docs: the Watch usage section carries the rollup cadence, the
      as-of stamp, the refresh verb and the delta policy
      (docs/self-hosting/database-storage.md)

## Evidence notes (the lane report carries the full story)

- The full `just check` gate is environmentally blocked on this box:
  /home sits at the disk-cap ratio the guard measures ((total−avail)/total
  = 0.9037 > 0.90 — root-reserved blocks count as used), so every test
  that boots a real server with ingest fails with 507 disk-full
  (internal/tui TestReportDataRealRoute, internal/offline export/fixture/
  listen/boot tests). The TUI real-route test hardcodes DiskCapRatio 0.90
  (api_realroute_test.go:60), so TESTORAMA_DISK_CAP cannot lift it. All
  affected tests pass when the disk is below the cap; none touch this
  change's code.
- internal/reports carries another lane's uncommitted in-flight edits;
  its transient compile break surfaced and resolved during this lane.
