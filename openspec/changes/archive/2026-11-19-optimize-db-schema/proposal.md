# Optimize the DB schema: drop the redundant upload-registry index, pin the planner, fix the N+1s

## Why

The owner's mandate (verbatim): **"Do it if no functionality drops."** — the
four schema optimizations reported after the storage waves, PLUS the scale
audit: *"Next check db performance. Make sure no n plus one issues. It must
work with h millions test run. Probably TB or more of data."*

Two `upload_files` indexes were flagged as likely-redundant weight
(−21 MB + −14 MB at the owner shape of ~300k rows; multiples more at the
stated millions-of-runs / TB scale), and the read layer has never had a
systematic per-request query-count audit.

## What changes

### PART A — the schema quick wins (migration-gated, functionality-preserving)

1. **DROP `ix_upload_files_latest`** (migration 00048) — it indexes the same
   `(testrun_id, filename, version)` triple as the partial unique
   `uq_upload_files_version` (`WHERE status != 'noop'`). EXPLAIN already
   prefers the unique index for every status-filtered consumer (the dedup
   probe, the landed-hashes scan, the attachment read-back, the hash IN-list).
   Four consumers read rows WITHOUT a status filter (the GC raw sweep scan +
   per-name delete, the report artifact ownership probe, the remote-import
   version allocation): each is reshaped to its honest non-noop form under
   the noop-anchor invariant (every `status='noop'` shadow row carries the
   anchor row's version and storage key — `stagedFile.registryVersion()` /
   `registryKey()`, the only noop writers), and the noop rows themselves get
   a TINY partial index (`ix_upload_files_noop ... WHERE status = 'noop'`)
   so the GC arms stay index-driven. Net: −21 MB and one fewer index write
   per non-noop upload row (the noop-only partial is far smaller than the
   full index it replaces).
2. **KEEP `ix_upload_files_project`** — traced to exactly one consumer:
   `ops.ProjectDBBytes`'s `SELECT project_id, COUNT(*) FROM upload_files
   GROUP BY project_id` (the per-project DB-bytes ESTIMATE the usage
   snapshots write). It is the covering index for that scan (EXPLAIN: `SCAN
   ... USING COVERING INDEX ix_upload_files_project`); dropping it sends the
   rollup back to the wide heap scan migration 00041 exists to prevent.
   Load-bearing ⇒ kept, with the planner pin as living evidence.
3. **Partial-index/PRAGMA note** — CONFIRMED already shipped:
   `auto_vacuum=INCREMENTAL` is the connection default, Migrate one-time
   VACUUMs pre-existing files, and the GC sweep runs chunked
   `PRAGMA incremental_vacuum(2048)` after its delete passes. No change.
4. **Functionality gate** — the noop-anchor invariant is pinned by a test
   (every noop row has a non-noop twin with the same testrun/filename/
   version/storage_key, seeded through the real ingest dedupe path), and the
   planner regression tests pin the chosen index per reshaped query BEFORE
   the drop counts as delivered.

### PART B — the N+1 and scale audit (millions of runs, TB+ blobs)

1. **The N+1 sweep** over the query layer, handlers, triage views, reports,
   ops and ingest. Fixed red-first (a counting-driver test seam asserts the
   query count per request):
   - `RequirementMatrix` ran ONE aggregate query per requirement
     (query/requirements.go) — one `(requirement_id, testrun_id)` GROUP BY
     query now answers the whole grid.
   - The failure-reason census ran ONE first-occurrence probe per message
     key (query/failures.go) — one windowed (ROW_NUMBER) batched query over
     the census keys now answers every group's since/sinceRun.
   Everything else found is named in `evidence.md` with its shape and
   verdict (batched already / bounded by construction / write-path loop).
2. **The scale shapes** — pagination discipline (keyset vs OFFSET), the hot
   paths' index fanout at 50k results × millions of runs, the GC sweep's
   memory/chunking at TB scale, audit_log and event_outbox growth, the
   report snapshot paths. Each: current shape, degradation at the stated
   scale, the fix or the honest "holds, because ‹reason›" — written to
   `evidence.md` (the owner-facing table).

## Impact

- Migration 00048 (portable SQL, both dialects, reversible Down).
- `internal/ops/gc.go` (scan + delete arms), `internal/reports/artifact.go`
  (ownership probe), `internal/server/routes_remoteimport.go` (version
  allocation), `internal/query/requirements.go` + `failures.go` (the two
  N+1 fixes), tests in `internal/db` (planner pins + up/down cycle),
  `internal/ingest` (invariant pin), `internal/query` (counting seam).
- No API contract changes; no behavior changes beyond the two batched reads
  (identical payloads) and the index drop (identical query answers).
