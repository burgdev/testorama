# Tasks

## PART A — schema quick wins

- [x] 1. Migration 00048 (`00048_upload_registry_index.sql`, portable SQL,
       goose Up/Down, both dialects): create the tiny partial
       `ix_upload_files_noop ON upload_files(testrun_id, filename, version)
       WHERE status = 'noop'`, then DROP `ix_upload_files_latest`; Down
       reverses both.
- [x] 2. Reshape the four no-status-filter consumers onto the partial
       indexes (behavior-preserving under the noop-anchor invariant):
       ops/gc.go raw sweep scan (two-arm UNION ALL), per-name two-DELETE
       split, reports/artifact.go ownership probe (`AND status != 'noop'`),
       server/routes_remoteimport.go version allocation
       (`AND status != 'noop'`).
- [x] 3. Planner regression pins (internal/db, EXPLAIN QUERY PLAN): the
       dedup probe, both GC arms, both GC deletes, the artifact probe and
       the remote-import MAX all seek a partial index (uq_upload_files_version
       or ix_upload_files_noop) — never a table scan; `ix_upload_files_latest`
       is gone from the index list; the usage rollup's GROUP BY project_id
       still rides ix_upload_files_project (the KEEP evidence).
- [x] 4. Invariant pin (internal/ingest): seed a content-dedupe noop through
       the real batch path and assert every noop row has a non-noop twin
       with the same (testrun_id, filename, version, storage_key).
- [x] 5. Migration up/down cycle evidence on BOTH dialects (SQLite always;
       Postgres via the testcontainers pattern when docker is up).
- [x] 6. Verdict notes: ix_upload_files_project KEEP (its one consumer is
       the covering GROUP BY scan); auto_vacuum/incremental_vacuum already
       the shipped default (confirm, no change) — recorded in evidence.md.

## PART B — N+1 and scale audit

- [x] 7. Counting-driver test seam (internal/query tests): a database/sql
       driver wrapper counting Query/Exec calls per request.
- [x] 8. Fix RequirementMatrix N+1 (one grouped query for all cells) with a
       red-first query-count pin (queries independent of requirement count).
- [x] 9. Fix the failure-reason census N+1 (one windowed batched query for
       every group's since/sinceRun) with a query-count pin.
- [x] 10. evidence.md — the owner-facing tables: every named N+1 suspect
        with file:line + shape + verdict; the scale shapes (pagination
        discipline, index fanout, GC chunking, audit_log/outbox growth,
        report snapshots) with current shape, degradation at millions of
        runs / TB blobs, and fix-or-holds verdicts.

## Gates (all before handoff)

- [x] G1. `just testf` green on every touched package (db, ingest, ops,
       query, reports, server battery when touched).
- [x] G2. `just build`, `just lint`, `just fmt` clean; `just check` (lane
       gate) green.
- [x] G3. Migration up/down both dialects; the query-count pins green.
