-- +goose Up
-- optimize-read-paths: the read-path index set (migration 00049),
-- every decision EXPLAIN-evidenced against the seeded scale baseline
-- (openspec/changes/optimize-read-paths/evidence.md, TASK 1's gaps).
-- DIALECT-SPLIT FILE (the 00043 pattern): SQLite keeps the
-- defects-list ordering index; Postgres does NOT (see the SQLite
-- twin's DIALECT note — measured, both sides, in evidence.md's
-- write-cost section).
--
--   ix_occurrences_run        the defect-mode report tree's
--                             defectLinksForRun join — before, NO
--                             testrun-leading index existed on
--                             defect_occurrences, so the planner SCANned
--                             the whole defects table and probed
--                             occurrences per defect (75ms at 30
--                             defects; the whole defects table per
--                             report load at 10k). Covering trio
--                             (testrun_id, defect_id, result_id): the
--                             run's links answer index-only.
--   ix_occurrences_defect_time the occurrence walk's keyset
--                             (created_at, result_id) within a defect
--                             (ListDefectOccurrences pages by it, the
--                             census arg-min ORDER rides it, the
--                             last-occurrence probe defects.go
--                             ORDER BY created_at DESC, result_id DESC
--                             LIMIT 1 rides it) — before, the PK's
--                             (defect_id, result_id) order forced a
--                             TEMP B-TREE sort of the defect's whole
--                             occurrence set per page request.
--   ix_defects_project_updated the defects list's ORDER BY
--                             updated_at DESC, id within a project —
--                             before, SCAN defects + TEMP B-TREE. The
--                             DESC-declared (project_id, updated_at
--                             DESC, id) composite serves the MIXED
--                             order natively (updated_at DESC with id
--                             ASC tiebreak — a plain ASC index walks
--                             backward to id DESC and still pays a
--                             last-term sort). Measured at 5000
--                             defects: 4-6ms (index walk) vs 76-103ms
--                             (project-slice walk + sort), stable
--                             across runs — the SQLite-only keep.
--   ix_defect_scopes_defect    the list's scopes subcount probe —
--                             before, defect_scopes carried NO
--                             defect_id index and the correlated
--                             COUNT SCANned the whole table per listed
--                             defect.
--   ix_testruns_project (widened to (project_id, created_at, id)):
--                             the dashboard trend/verdict windows and
--                             the runs list's default ordering walk
--                             (created_at DESC, id DESC) — the
--                             two-column index cannot provide the id
--                             tiebreak, so every window paid a TEMP
--                             B-TREE over the project's run slice
--                             (the whole slice at 1M runs). The
--                             widened prefix is transparent to every
--                             (project_id, created_at…) consumer.
--
-- WRITE COST (the fix-round correction — honest, measured): +2
-- indexes per defect_occurrence row (attach-on-ingest of failing
-- results: +485µs/attach SQLite, +216µs/attach Postgres —
-- defects_attach_cost_test.go, both dialects, in evidence.md). The
-- defects-list index is NOT "rare-write": attachTx bumps
-- updated_at for EVERY newly written occurrence, so each failing
-- result attaching to a known defect rewrites the index entry
-- (+485µs/attach SQLite — and on Postgres it forfeits HOT updates
-- for the defects row, which is exactly why Postgres drops it).
-- defect_scopes (+1 per row, rare — scope edits only) and the
-- testruns REBUILD (one-time during migrate, same columns + id)
-- round it out. Read wins are per-report-load, per-defects-page and
-- per-widget-request.
--
-- DIALECT (ix_defects_project_updated): SQLite KEEPS it — the read
-- win is 16x at realistic counts (76-103ms -> 4-6ms per defects
-- page at 5000 defects, stable), worth the ingest-side cost on the
-- default deployment. Postgres DROPS it — its read path measured
-- IDENTICAL with/without (3.4ms both ways at 5000 defects: PG's
-- sort of a narrow slice is ~free), so there the index is pure
-- per-attach write cost plus HOT-update forfeiture.

CREATE INDEX ix_occurrences_run
    ON defect_occurrences(testrun_id, defect_id, result_id);
CREATE INDEX ix_occurrences_defect_time
    ON defect_occurrences(defect_id, created_at, result_id);
CREATE INDEX ix_defects_project_updated
    ON defects(project_id, updated_at DESC, id);
CREATE INDEX ix_defect_scopes_defect
    ON defect_scopes(defect_id);
DROP INDEX ix_testruns_project;
CREATE INDEX ix_testruns_project
    ON testruns(project_id, created_at, id);

-- +goose Down
DROP INDEX ix_testruns_project;
CREATE INDEX ix_testruns_project ON testruns(project_id, created_at);
DROP INDEX ix_defect_scopes_defect;
DROP INDEX ix_defects_project_updated;
DROP INDEX ix_occurrences_defect_time;
DROP INDEX ix_occurrences_run;
