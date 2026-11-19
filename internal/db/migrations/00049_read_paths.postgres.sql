-- +goose Up
-- optimize-read-paths on Postgres: the SAME read-path index set as the
-- SQLite twin (00049_read_paths.sqlite.sql — the decisions and their
-- EXPLAIN evidence live there and in the change's evidence.md), with
-- ONE deliberate divergence:
--
--   ix_defects_project_updated is NOT created on Postgres. attachTx
--   bumps updated_at for EVERY newly written defect occurrence, so
--   the index sits on the hot ingest path; on Postgres an indexed
--   updated_at also forfeits HOT updates for the defects row (every
--   attach re-enters ALL the defects indexes — measured: +216µs per
--   attach, defects_attach_cost_test.go). The read side measured
--   IDENTICAL with/without the index on PG (3.4ms both ways for the
--   defects list at 5000 defects — PG's sort of a narrow project
--   slice is effectively free), so on this dialect the index is pure
--   write cost. SQLite keeps it: there the read win is 16x
--   (76-103ms -> 4-6ms at 5000 defects) and SQLite is the default
--   deployment — the DIALECT note in the SQLite twin carries the
--   full reasoning.
--
--   (defects-list ordering on PG: the planner walks a project-leading
--   defects index — fingerprint/message_key/root_cause all lead
--   project_id — and sorts the state-filtered slice; the sort is the
--   ~free part per the measurement.)

CREATE INDEX ix_occurrences_run
    ON defect_occurrences(testrun_id, defect_id, result_id);
CREATE INDEX ix_occurrences_defect_time
    ON defect_occurrences(defect_id, created_at, result_id);
CREATE INDEX ix_defect_scopes_defect
    ON defect_scopes(defect_id);
DROP INDEX ix_testruns_project;
CREATE INDEX ix_testruns_project
    ON testruns(project_id, created_at, id);

-- +goose Down
DROP INDEX ix_testruns_project;
CREATE INDEX ix_testruns_project ON testruns(project_id, created_at);
DROP INDEX ix_defect_scopes_defect;
DROP INDEX ix_occurrences_defect_time;
DROP INDEX ix_occurrences_run;
