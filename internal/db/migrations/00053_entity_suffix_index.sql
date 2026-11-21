-- +goose Up
-- The autolink resolver's suffix-expression index (openspec
-- fix-case-view task 3b): the badge's last-7 law (AGENTS.md 9) means
-- resolution probes UPPER(SUBSTR(id, LENGTH(id) - 6, 7)) = ? against
-- runs, defects, triage suggestions and test cases. Without the
-- expression index the probe is a per-project scan; with it, the
-- planner answers from the index on both dialects (SUBSTR/LENGTH/UPPER
-- are deterministic+immutable on SQLite and Postgres, and the query
-- text matches the index expression exactly — the planner's
-- requirement for expression-index use).
--
-- Partial variants would suit the hot prefix (runs) but the resolver
-- probes ALL four kinds per batch; one full expression index per table
-- keeps every probe shaped the same (the conformance matrix hates
-- dialect forks more than it hates one modest index).
CREATE INDEX ix_testruns_suffix ON testruns(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
CREATE INDEX ix_defects_suffix ON defects(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
CREATE INDEX ix_triage_suggestions_suffix ON triage_suggestions(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
CREATE INDEX ix_test_cases_suffix ON test_cases(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));

-- +goose Down
DROP INDEX ix_test_cases_suffix;
DROP INDEX ix_triage_suggestions_suffix;
DROP INDEX ix_defects_suffix;
DROP INDEX ix_testruns_suffix;
