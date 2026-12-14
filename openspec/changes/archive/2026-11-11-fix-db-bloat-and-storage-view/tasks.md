# Tasks: fix-db-bloat-and-storage-view

## 1. Evidence (measure before fixing)

- [x] Owner-shape seeder via the real ingest path (env-gated
      `TESTORAMA_OWNER_SHAPE` test + `_work/seed.log`): 6 runs, 700
      cases, 16,002 results, 304,038 live refs, outbox pruned like the
      live sweep — BEFORE and AFTER (new writer) runs recorded.
- [x] dbstat per-table + per-index byte breakdown at that shape AND on
      the owner's specimen DB (read-only): upload_files 19.4+12.6 ix /
      test_results 19.3 (steps_json 10.4 inline) / attachments 13.3+8.7
      / test_labels 8.3+7.3 (78,104 rows, ~780 distinct pairs) —
      attachment metadata ≈ 52% of the specimen file.
- [x] Explained the 300,991 refs: allure2 result-level + step-scoped
      refs at the reporter's legitimate rate (owner-confirmed ~70/test
      incl. retries); no duplicate-ref writer. event_outbox verified
      server-pruned (4096 window) — not the bloat.
- [x] EXPLAIN QUERY PLAN for the storage view's queries at that shape:
      ProjectUsageAll 14.0s (temp-b-tree DISTINCT + 300k blobs dives),
      PinnedUsageAll full hash-index scan for all-zeros, alloc scans
      over wide tables.

## 2. Fixes (per the evidence)

- [x] Ladder wire contract: `ops.Ladder` JSON tags — the "d large
      attachments" render bug (regressions: TestLadderWireContract +
      storageView ladder spec).
- [x] Storage-view crash: `ops.UsageHistory` non-nil slice (contract:
      array) + null-tolerant sparkline pass (regressions:
      TestUsageHistoryEmptyNonNil + null-trend render spec).
- [x] Storage-view perf: migration 00041 (partial covering
      ix_attachments_live replacing ix_attachments_usage; narrow
      project indexes on upload_files/test_results) + PinnedUsageAll
      zero-pinned EXISTS gate. Measured at owner shape: view read path
      ~16s → ~2.2s (ProjectUsageAll 14.0s → 1.81s; pinned ~0; alloc
      scans ≤0.14s). The <500ms law's last mile (live aggregate floors
      ~1.2s on SQLite at 304k refs) is recorded as the precompute
      follow-up with the measurement. Pins: TestStorageViewReadPathBudget
      (index presence + gate timing + catastrophic budget),
      TestPinnedUsageAllZeroPinned.
- [x] Object-plane bloat: writer raw-dedupe — same-batch-referenced
      attachment files store ONCE (blob plane; registry row carries the
      blob key). Measured at owner shape: objects 885.9 → 458.9 MiB
      (−48%). purgeRaw spares blob-keyed objects (refcount owns them).
      Regressions: TestAttachmentBytesSingleCopy,
      TestAttachmentRegistryReadServesBlob, TestUnreferencedBinaryKeepsRaw,
      TestPurgeRawSparesBlobKeyedObjects.
- [x] DB pages return after purges: auto_vacuum=INCREMENTAL (DSN at
      creation; one-time disk-guarded VACUUM conversion at Migrate with
      WAL truncate + logging, advisor-hardened), chunked
      incremental_vacuum(2048) in the gc sweep, journal_size_limit(64MiB)
      + cache_size(64MiB) + mmap_size(128MiB) in the DSN. Conversion
      verified live on the specimen copy (auto_vacuum 0→2, VACUUM shrank
      the file 14 MiB).
- [x] Size-truth law preserved: ProjectUsage/ProjectUsageAll keep the
      LEDGER size join (legacy healed-ledger invariant pinned by
      TestQuotaLedgerSizeHealedEnforcement — the attachments.size
      covering shortcut was tried and REJECTED on this law).

## 3. Specs + report

- [x] specs/storage-ops delta (wire contract, null-trend law, perf law,
      page-reclaim requirement) + specs/ingest delta (single-copy
      exception, blob-keyed registry rows, purgeRaw interplay).
- [x] design.md: evidence tables, search-safety + defect-safety
      confirmations, advisor-ranked follow-up levers with projected
      owner-shape savings (labels/tags dictionaries keyed through
      label_kinds; message/trace dictionary + FTS-over-dictionary;
      attachment registry slimming ~190 MiB; precomputed usage;
      audit noise source; upload_files index/key slimming;
      attachments int blob_id).
- [x] Lane report with before/after numbers (below).

## BLOCKED / environmental

- `just check fast` e2e boots (offline, cmd/testorama, two server
  integrations) fail on the SHARED BOX disk state: cap 0.90 vs /home at
  90.4% (statfs-driven 507 disk-full at boot; same failure on the bare
  tree; 133G actually free). Not this lane's diff — needs box-level
  disk headroom or a cap override.
- docs (operator how-to for the one-time VACUUM conversion): docs/**
  is closeout-live — recorded as the docs-lane delta.
