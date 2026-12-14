# Tasks: add-storage-v2

## 1. Labels dictionary (the dictionary wave)

- [x] Migration 00043 (dialect-split pair: `.sqlite.sql` / `.postgres.sql`):
      label_values(project_id, kind, value) dictionary keyed through
      label_kinds' kind keyspace; result_labels(result_rid, label_id)
      WITHOUT ROWID (SQLite) / plain b-tree pair (PG, explicit decision
      vs the (created_at,lid) partition comment); UNIQUE(rid) on
      test_results; SQL backfill from test_labels; compatibility VIEW
      test_labels (+ ORDER BY contract — see the tie-break law) with
      INSTEAD OF INSERT/UPDATE/DELETE triggers; storage_meta marker
      table for the Go backfill pass.
- [x] db.go: dialect-aware migration FS (`MigrationsFS(dialect)`; the
      `.sqlite.sql` / `.postgres.sql` twins are visible only to their
      engine); migrations_complete_test counts CREATE VIEW; the tenancy
      gates assert the new structural keys; the up/down cycle provider
      filters.
- [x] Ingest label writer: dictionary upsert (batch memo) + int pair
      insert (idempotency preserved: ON CONFLICT DO NOTHING on the
      pair).
- [x] The 6 in-zone reader sites migrated off the view
      (fillHistoryLabels, tree label load, dashboards
      widgetCountsByLabel, milestones InferPropertyTypes ×2,
      compareMajorityBranch, reports results()).
- [x] Tie-break parity test: first-value-wins sorts by TEXT value, not
      dictionary id — the tree-shaped query AND the metrics-shaped view
      query (the view's ORDER BY contract restored value order; the
      parity test caught the regression when the view lacked it).

## 2. Dashboards group-by-value seek fix

- [x] widgetCountsByLabel resolves the dictionary under (project, kind)
      first — no unscoped name=? seek over cross-project labels
      (specimen plan: SEARCH lv ... (project_id=? AND kind=?)).
- [x] Cross-project isolation regression test + plan-shape pin (no
      SCAN, project+kind-bound seek).

## 3. steps_json zstd compression

- [x] Shared zstd codec (internal/db content.go), encode at ingest
      ([]byte bind — string binding breaks PG bytea), decode on detail
      fetch only (reports testResult via ResultRow.StepsJSON); compare
      digest decodes.
- [x] Go backfill pass at Migrate (chunked 200-row txs, resumable via
      the storage_meta cursor, WAL-hygienic: checkpoint TRUNCATE after,
      freelist-polling incremental_vacuum loop — the row-returning
      variant, command pragmas yield no rows).

## 4. attachments_json retirement

- [x] Keep only still-unlinked declared refs: one-time backfill retires
      refs with a matching attachments row; ingest retires at link time
      (bounded chunk pass, best-effort).
- [x] tus-side link-time retirement recorded as follow-up (out of
      zone).

## 5. DSN pragmas

- [x] cache_size(-65536) + mmap_size(134217728) + journal_size_limit —
      shipped in 7e809bd (db.go openSQLite DSN); verified, no change.

## 6. Evidence (the advisor's verification bar)

- [x] dbstat before/after at the owner shape — specimen copy (specimen
      = the owner's own DB): labels 15.6 MiB (table + 2 indexes) →
      2.7 MiB pair plane; test_results 19.25 → 7.48 MiB; pages 29312 →
      22602, freelist 0 (returned); steps 10.44 → 1.73 MiB stored;
      attachments_json 3.83 → 0.01 MiB; biggest row 274,415 B JSON →
      25,452 B (10.8x), decode byte-identical. Owner-shape re-seed:
      post-change instrument run (see the lane report).
- [x] EXPLAIN QUERY PLAN for all 8 label reader sites post-change:
      covering seeks only, no SCAN, no unscoped name=? seek (site 3 =
      the fixed dashboards seek; 8a/8b serve out-of-zone readers
      through the view).
- [x] Timing (specimen copy, best-of-5): tree group_by 33.9ms →
      31.1ms; report load 31.3ms → 12.9ms; dashboards group-by-value
      27.9ms → 15.6ms — all <= pre-change.
- [x] Migration on the big DB with WAL/VACUUM hygiene: 2.45s on the
      120 MiB specimen copy (journal_size_limit DSN, post-pass
      checkpoint TRUNCATE, chunked incremental_vacuum — 6,710 pages
      returned, freelist 0).
