# Proposal: fix-db-bloat-and-storage-view

## Why (owner report, verbatim numbers)

> "My db is already at almost 1000MiB, and blobs at 480MB (expected). I have
> only around 4-6 runs with 700 tests, why is the DB already soo big? I have
> 15986 rows (what rows?)"
>
> "Also the storage view is very slow to open."
>
> "I also have 300,991 live attachment refs"

Screenshot facts: DATABASE 971.8 MiB (page_count*page_size); ORG BLOBS
474.3 MiB; ROWS 16,002 (15,986 avantgarde + 16 demo — the per-project row
ESTIMATE); "300,991 live attachment refs"; retention ladder renders
corrupted ("d large attachments · d attachments · …" — bare `d`, numbers
missing); next sweep ~9h; no quota configured.

## The questions to answer with evidence (dbstat per-table breakdown first)

1. **Where are the ~500 MiB of non-blob DB bytes?** Prime suspect: inline
   attachment content (error/stdout/stderr text) stored in DB rows rather
   than the blob plane. Second: the attachments/upload_files rows and
   their indexes at 300k scale.
2. **Why 300,991 attachment refs for ~4-6 runs x 700 tests (~70 refs per
   result)?** Identify the writer: which ingest path creates refs (per
   step? per stage? per retry? a duplicate registration?). If refs are
   legitimately emitted at that rate by the reporter, the storage model
   must still not double the blob payload in DB bytes.
3. **Why is the storage view slow?** EXPLAIN QUERY PLAN the usage queries
   (ProjectUsageAll/GlobalUsage, the blob/pinned unions, the 14-day trend
   from analytics_daily) against a DB at this shape; fix with indexes or
   query shape.
4. **The retention ladder renders with bare `d`** (numbers missing) —
   find the format bug (likely a template/format-string mismatch in the
   ladder renderer) and fix it.

## What changes

- Evidence first: a dbstat/table-size breakdown command or test artifact;
  the report states where every MiB lives (per-table bytes + index bytes).
- The bloat fix per the evidence: inline content moves to the blob plane
  (or compresses) OR the ref writer stops duplicating — whichever the
  evidence shows; a migration or backfill for existing rows if the schema
  changes; the demo/owner DB shape shrinks accordingly.
- The perf fix: the storage view's queries get the indexes/shape they
  need (measure before/after with a DB at the owner's shape: ~300k refs,
  6 runs, 700 tests — a synthetic seeder is fine); the view opens in
  interactive time (<500ms at that shape).
- The ladder render fix + its spec.
- Regressions: a perf test (or benchmark) pinning the storage-view query
  cost at the owner's shape; a size test asserting inline content never
  lands in DB rows at ingest (if that's the fix).

## Impact

Storage/ingest internals + one view. No API shape change. The owner's DB
shrinks toward blob-payload + modest metadata.
