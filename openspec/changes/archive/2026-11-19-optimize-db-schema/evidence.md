# optimize-db-schema — evidence

The owner-facing audit: every schema decision with its planner evidence,
every N+1 suspect with its verdict, and the scale table for "millions of
test runs, TB or more of data". Mandate: **"Do it if no functionality
drops."**

## PART A — the schema decisions

### A1. `ix_upload_files_latest` — DROPPED (migration 00048)

The full index on `(testrun_id, filename, version)` duplicated the
partial unique `uq_upload_files_version` (`WHERE status != 'noop'`).
EXPLAIN QUERY PLAN (SQLite, seeded with stored + noop rows; Postgres twin
in `internal/db/upload_registry_index_test.go`):

| consumer | query shape | plan with both indexes | after the drop |
|---|---|---|---|
| dedup probe (ingest `latestRegistryTx`) | `testrun_id=? AND filename=? AND status != 'noop'` | `SEARCH … uq_upload_files_version` | unchanged (same partial index) |
| landed-hashes scan | `testrun_id=? AND status != 'noop'` | `SEARCH … uq_upload_files_version` | unchanged |
| attachment read-back | `testrun_id=? AND filename=? AND status != 'noop'` | `SEARCH … uq_upload_files_version` | unchanged |
| hash IN-list probe | `testrun_id=? AND status != 'noop' AND content_hash IN (…)` | `SEARCH … uq_upload_files_version` | unchanged |
| batch view | `batch_id=?` | `sqlite_autoindex` (the UNIQUE constraint) | unchanged |
| GC raw sweep scan | `testrun_id=?` (all rows) | `SEARCH … ix_upload_files_latest` | **two-arm UNION ALL**: non-noop arm `SEARCH … uq_upload_files_version`, noop arm `SEARCH … ix_upload_files_noop` |
| GC per-name delete | `testrun_id=? AND filename=?` (all rows) | `SEARCH … ix_upload_files_latest` | two DELETEs: `SEARCH … uq_upload_files_version` + `SEARCH … ix_upload_files_noop` |
| artifact ownership probe | `testrun_id=? AND storage_key=?` | `SEARCH … ix_upload_files_latest` | `+ AND status != 'noop'` → `SEARCH … uq_upload_files_version` |
| remote-import version ceiling | `MAX(version) … testrun_id=? AND filename=?` | `COVERING … ix_upload_files_latest` | `+ AND status != 'noop'` → `SEARCH … uq_upload_files_version` |

Four consumers legitimately read `noop` rows; each was reshaped onto the
noop-anchor invariant — **every `status='noop'` shadow row carries its
anchor row's version and storage key** (`stagedFile.registryVersion()` /
`registryKey()`, the only noop writers; cross-filename dedupes anchor by
content hash via `landedVersionTx`, so the anchor's filename may differ —
the invariant is same `(testrun_id, version, storage_key)`). The GC arms
need no invariant at all (both arms return/delete every row); the
artifact probe and the version ceiling lean on it. The invariant is
pinned by `TestUploadNoopAnchorInvariant` (internal/ingest, both noop
shapes seeded through the real batch path); the plans are pinned by
`TestUploadRegistryIndexPlannerSQLite/Postgres` (internal/db), which also
cycles the migration Down (to 47) + Up on both dialects.

Net effect: −21 MB at the owner shape (~300k rows; scales with the
table), one fewer index write per non-noop upload row, and the noop rows
— a minority by construction (one shadow per content-dedupe hit;
registry-skip/blob-plane files write no row) — ride a far smaller partial
index.

Behavior note (documented, not silent): the remote-import version
ceiling for a filename that previously nooped against ANOTHER filename's
content now allocates from the non-noop ceiling — matching the main
ingest path's allocator (`latestRegistryTx` has always read non-noop
rows only). Same content identity, same dedupe semantics; the two
allocators now agree.

### A2. `ix_upload_files_project` — KEPT (load-bearing)

Exactly one consumer: `ops.ProjectDBBytes`'s
`SELECT project_id, COUNT(*) FROM upload_files GROUP BY project_id` (the
per-project DB-bytes ESTIMATE the usage snapshots and storage view
carry). EXPLAIN: `SCAN … USING COVERING INDEX ix_upload_files_project` —
a narrow covering-index scan. Dropping it sends the rollup back to the
wide heap scan (filename/content_hash/storage_key/detail per row) that
migration 00041 was created to prevent. The pin lives in the planner
test (`usage-rollup`); the verdict is KEEP.

### A3. Partial-index / PRAGMA note — CONFIRMED, already shipped

`auto_vacuum=INCREMENTAL` is the SQLite connection default; `Migrate`
one-time VACUUMs pre-existing files into the mode; the GC sweep runs
chunked `PRAGMA incremental_vacuum(2048)` (~8 MiB per sweep) after its
delete passes, so retention purges actually return pages to the OS.
Postgres reclaims via its own autovacuum. No change needed.

## PART B — the N+1 sweep (every named suspect, verdict'd)

**Fixed this lane, red-first** (the counting-driver seam +
`TestRequirementMatrixQueryCount` / `TestFailureCensusQueryCount` fail on
the pre-fix code with deltas of exactly +42 / +147 queries and pass
after):

| # | site (pre-fix) | shape | fix |
|---|---|---|---|
| 1 | `query/requirements.go` `RequirementMatrix` cell pass | ONE aggregate query PER requirement (a 500-requirement page = 500 queries) | one `(requirement_id, testrun_id)` GROUP BY per 200-requirement IN-chunk (`matrixReqChunk`) |
| 2 | `query/failures.go` census since-probe | ONE first-occurrence query PER message key, each sorting its key's whole index range for `LIMIT 1` | one `ROW_NUMBER() OVER (PARTITION BY message_key ORDER BY created_at, id)` batched query per 200-key chunk (`censusKeyChunk`); arg-min in one pass over `ix_results_message_key` |

**Verified batched already (holds):**

| # | site | shape |
|---|---|---|
| 3 | live-badge enrich `query/service.go:421` | ONE batched read per page (fix-list-performance PG-3); per-row fallback only on batch error |
| 4 | report tree `query/tree.go:624` | ONE results query + ONE labels join + ONE defect-links query; grouping in-memory; classic groupers response-cached (tree_cache, marker-keyed) |
| 5 | dashboards `query/dashboards.go:1175` | batch API; per-widget aggregates are heterogeneous shapes (trend/pie/kpi/counts/metric) — N queries for N widgets REQUESTED, each window-bounded (`LIMIT 30-200` over `created_at DESC`); the wire is one request |
| 6 | defect occurrence listing `triage/defect_views.go:166` | keyset cursor `(created_at, result_id)` + limit+1 probe |
| 7 | subject-runs walk `triage/subject_runs.go:70` | keyset cursor `(created_at, id, full_name, case_id)`; retry attempts fetched in ONE `(case_id, testrun_id)` OR-pair batch; the `branch` fold is a per-row correlated subselect — an indexed probe, ≤ limit+1 per page |
| 8 | case history `reports/store.go:425` | one IN-list query |
| 9 | result labels / history props `query/service.go:1651,1690` | one IN-list query each |
| 10 | result params `query/results_params.go:86` | chunked IN (200) |
| 11 | comment attachments + blob presence `query/collab.go:281,320` | two IN-list queries |
| 12 | defect links for run `query/tree.go:553` | one query |
| 13 | suggestion runs universe `triage/subject_runs.go` | indexed `message_key` prefilter, capped scan (`suggRunsScanCap` 10k), per-row fingerprint under config |
| 14 | labels dictionary / message+trace dictionaries (ingest) | content-addressed `INSERT ON CONFLICT` with per-batch memo — no read-back |

**Bounded by construction (holds, with the reason):**

| # | site | why it holds |
|---|---|---|
| 15 | requirements link write `query/requirements.go:649` | per-case check+insert inside one tx; N = cases in the request; per-case 404 wording is the point |
| 16 | comment attachments write `query/collab.go:196` | per-attachment insert + ledger ref in tx; N = attachments on the comment |
| 17 | milestone derived backfill `query/milestones.go:1939` | maintenance path; bounded by the runs window (`runsLimit`), newest-first |
| 18 | virtual member validation `query/virtual.go:432` / `typedPropDefs` `query/milestones.go:2027` | one PK probe / one registry read per member project; members are few by product law |
| 19 | ingest per-result inserts `ingest/service.go:1829+` | the data itself; retry-latest seeding already slimmed to ≤500-case slices; defect match stamps in-tx |

## PART B — the scale shapes (millions of runs, TB blobs)

| surface | current shape | at the stated scale | verdict |
|---|---|---|---|
| runs list (`query/service.go:355`) | keyset `?after=` cursor (next links drop offset) + OFFSET capped at `MaxOffset=100000` with a 400 guard | OFFSET pages cost O(offset) index entries — bounded at 100k; cursor pages are O(page) | **holds** |
| results / cases / history lists | same cursor + cap shape | same | **holds** |
| per-request `COUNT(*)` totals (list envelopes, census/occurrence totals) | exact count per request over the compiled filter | O(scope) index scan per request — a runs-list COUNT at millions of rows is the biggest per-request read (tens of ms, every page) | **holds, honestly costly** — fix shape when it bites: marker-keyed cached totals (the tree_cache pattern) or approximate counts |
| triage lists (defects `triage/defects.go:204`, mutes `:86`, suggestions `triage/service.go:419`, activity `defect_views.go:601`) | raw OFFSET, no cap, no cursor | degradation linear in offset — but bounded by PER-PROJECT cardinality (defects ≈ failure-signature count: thousands, not millions) | **holds at per-project scale**; fix shape if queues ever grow: the keyset cursor the entity lists use |
| `test_results` fanout (50k results × millions of runs) | every hot path filters `testrun_id` FIRST: `ix_results_testrun(testrun_id, seq)`, `ix_results_filename(testrun_id, filename)`, `ix_results_raw_live(testrun_id) WHERE raw_deleted_at IS NULL` | run-scoped reads touch one run's slice, never the table | **holds** (index-leading law verified) |
| GC attachment tombstones `ops/gc.go:408` | ONE TRANSACTION per tombstoned attachment (BEGIN/UPDATE/ledger-unref/COMMIT) | a mass-expiry sweep (1M rows) = 1M small transactions on the serialized SQLite writer — throughput, not correctness | **the top follow-up**: chunk K rows per tx (idempotent `WHERE deleted_at IS NULL` retry); left unchanged this lane (failure-granularity semantics deserve their own change) |
| GC result/run row purges `ops/gc.go:670,724` | set-based single DELETEs + tombstone INSERT…SELECT | O(matched rows), no per-row traffic | **holds** |
| GC raw sweep `ops/gc.go:453` | per-run loop, run-scoped indexed queries; candidate run ids in memory | bounded per run; ids-only list | **holds** |
| blob sweep `ops/gc.go:812` | mark set (every live `(org,hash)`) in RAM + full per-org object listing in RAM + 2 queries + 1 exec per delete candidate | at millions of blobs the mark map + listing are memory pressure (hundreds of MB) | **holds until ~millions of blobs**; fix shape: chunked listing + a temp mark table |
| page reclaim | `auto_vacuum=INCREMENTAL` + chunked `incremental_vacuum(2048)` per sweep | bounded reclamation per sweep | **holds** (A3) |
| `audit_log` growth | retention-pruned (default 180d, `ops.pruneAudit`; org wipe deletes org rows) | bounded by window × write rate | **holds** |
| `event_outbox` growth | finisher prunes to a trailing window (`live/finisher.go:236`) | bounded | **holds** |
| report snapshots | per-run `upload_files` rows + `run_artifacts`; reads run-scoped and batched | bounded per run | **holds** |
| usage rollups `ops/usage.go` | 5 full GROUP BY scans over narrow covering indexes (`ix_results_project`, `ix_upload_files_project`, …) on the maintenance path (hourly/daily + manual refresh) | full-index scans, off the wide heaps; cost independent of the interactive budget | **holds** — this is WHY `ix_upload_files_project` stays (A2) |
| storage-v2 read paths (labels join, params, dictionaries) | dictionary joins through `uq_results_rid` / covering pairs | run-scoped or id-chunked | **holds** |

## Verification

- Planner pins + inventory + migration Down/Up: `just testf
  TestUploadRegistryIndexPlanner ./internal/db` (SQLite + Postgres
  container) — green.
- Noop-anchor invariant: `just testf TestUploadNoopAnchorInvariant
  ./internal/ingest` — green.
- Query-count pins (red on the pre-fix tree — reproduced on a clean
  `git archive HEAD` copy: deltas +42/+147; green here):
  `just testf 'TestRequirementMatrixQueryCount|TestFailureCensusQueryCount' ./internal/query`.
- Behavior parity: `TestVirtualFailureGroupsSince` (the since-scope law),
  the requirements/matrix suites, the server `TestFailureGroups*` API
  suites, the ops GC battery, the ingest dedupe battery — all green.
- Pre-existing flake (NOT this lane; reproduced on clean HEAD under the
  combined `-run 'TestRemoteImport|TestITRemoteImport|Snapshot'` pattern):
  `TestRemoteImportJobE2E` / `TestRemoteImportMaxFilesOverrideRaisePastDefault`
  can time out their 20s job budget when the whole pattern runs under
  `-race` — each passes in isolation and in the CI shard grouping.
