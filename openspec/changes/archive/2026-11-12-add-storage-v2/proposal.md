# Proposal: add-storage-v2 (the dictionary + compression wave)

## Why (owner rulings, verbatim)

> "Yrs, also do all other follow ups and improvements.." — approving the
> storage v2 wave and the follow-up list.

> "Db backup is important, but compressed it seems fine." (steps stay in
> the DB, compressed; full blob relocation stays a later S3 option)

The evidence (the specimen + the advisor's column-level analysis, full
detail in openspec/changes/archive/2026-11-11-fix-db-bloat-and-storage-view/design.md):
labels are 78,104 rows per report carrying 780 distinct pairs (the bytes
are the text keys and the repeated org_id, not the strings); steps_json
is 10.9 MB per report uncompressed, never filtered, read only on detail.

## What changes

1. **Labels dictionary**: label_values(id, project_id, kind, value,
   UNIQUE(project_id, kind, value)) keyed through the existing
   label_kinds registry (tag = a kind; ONE taxonomy); pair table
   result_labels(result_rid INT, label_id INT) PK both columns WITHOUT
   ROWID (SQLite dialect-split; PG layout decided explicitly against
   the (created_at,lid) partition comment) + secondary
   (label_id, result_rid); NO org_id (derived via result/project);
   test_results gains UNIQUE(rid) for the integer join; compatibility
   VIEW test_labels(result_id,name,value) over the new tables (the ~10
   reader sites migrate incrementally); tie-break parity test (first
   value wins must sort by TEXT value, not id).
2. **Dashboards group-by-value seek fix**: project-scope the dictionary
   so the value->results path (dashboards.go:1503) stops scanning every
   same-named label across all projects.
3. **steps_json compression**: zstd BLOB column, decoded in Go on
   detail fetch only; JSON step trees compress 5-10x.
4. **attachments_json retirement**: keep only still-unlinked declared
   refs (the linking state); linked refs live in the attachments table
   alone.
5. **DSN pragmas**: cache_size(-65536) + mmap_size (pure speed).

## Verification bar (the advisor's, binding)

dbstat before/after at the owner shape; EXPLAIN QUERY PLAN for the 8
label reader sites (covering-PK seeks, no SCAN, no unscoped name=?
seek); timing benchmarks for tree group_by, report load, dashboards
group-by-value <= pre-change; the tie-break parity test; migration on
a 971 MB-shaped DB with the WAL/VACUUM hygiene (journal_size_limit,
checkpoint TRUNCATE after, chunked incremental_vacuum).

## Deferred (later waves, not this change)

Full steps relocation to the blob plane (S3-deployment option; the
fail-batch/retry discipline already makes it safe); message dictionary
+ FTS5 search (needs this wave's dictionary infrastructure).
