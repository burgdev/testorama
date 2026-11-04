-- +goose Up
-- Deletion & hiding (openspec add-deletion-hiding): reversible HIDE flags
-- on the three data granularities — testrun, result, case — plus the
-- purge-eligible marker (DELETE = hide + purge intent; the retention
-- ladder's GC pass does the irreversible raw/row removal after its grace
-- window, anchored at hidden_at).
--
-- hidden_* columns are DECISION state (not derived data): they ride the
-- state-snapshot plane so a rebuild replays them (re-ingest → re-apply
-- flags → re-derive counters — the deterministic rebuild order), while
-- purged entities vanish from every future rebuild by construction.
--
-- Portability rules (architecture §3.1): INTEGER 0/1 booleans, BIGINT
-- unix-millisecond timestamps, TEXT actors/reasons. hidden_at is NULL
-- while visible (the anchor only exists once something is hidden).

ALTER TABLE testruns ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;
ALTER TABLE testruns ADD COLUMN hidden_by TEXT NOT NULL DEFAULT '';
ALTER TABLE testruns ADD COLUMN hidden_at BIGINT;
ALTER TABLE testruns ADD COLUMN hidden_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE testruns ADD COLUMN purge INTEGER NOT NULL DEFAULT 0;

ALTER TABLE test_results ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;
ALTER TABLE test_results ADD COLUMN hidden_by TEXT NOT NULL DEFAULT '';
ALTER TABLE test_results ADD COLUMN hidden_at BIGINT;
ALTER TABLE test_results ADD COLUMN hidden_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE test_results ADD COLUMN purge INTEGER NOT NULL DEFAULT 0;

ALTER TABLE test_cases ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;
ALTER TABLE test_cases ADD COLUMN hidden_by TEXT NOT NULL DEFAULT '';
ALTER TABLE test_cases ADD COLUMN hidden_at BIGINT;
ALTER TABLE test_cases ADD COLUMN hidden_reason TEXT NOT NULL DEFAULT '';
ALTER TABLE test_cases ADD COLUMN purge INTEGER NOT NULL DEFAULT 0;

-- The hidden minority is the interesting set: the ?show=hidden
-- maintainer view, the GC purge walk and the snapshot export all select
-- WHERE hidden = 1 — partial indexes keep exactly that set cheap while
-- the visible majority never pays for the flag.
CREATE INDEX ix_testruns_hidden ON testruns(project_id) WHERE hidden = 1;
CREATE INDEX ix_results_hidden ON test_results(project_id) WHERE hidden = 1;
CREATE INDEX ix_cases_hidden ON test_cases(project_id) WHERE hidden = 1;

-- +goose Down
DROP INDEX ix_cases_hidden;
DROP INDEX ix_results_hidden;
DROP INDEX ix_testruns_hidden;
ALTER TABLE test_cases DROP COLUMN purge;
ALTER TABLE test_cases DROP COLUMN hidden_reason;
ALTER TABLE test_cases DROP COLUMN hidden_at;
ALTER TABLE test_cases DROP COLUMN hidden_by;
ALTER TABLE test_cases DROP COLUMN hidden;
ALTER TABLE test_results DROP COLUMN purge;
ALTER TABLE test_results DROP COLUMN hidden_reason;
ALTER TABLE test_results DROP COLUMN hidden_at;
ALTER TABLE test_results DROP COLUMN hidden_by;
ALTER TABLE test_results DROP COLUMN hidden;
ALTER TABLE testruns DROP COLUMN purge;
ALTER TABLE testruns DROP COLUMN hidden_reason;
ALTER TABLE testruns DROP COLUMN hidden_at;
ALTER TABLE testruns DROP COLUMN hidden_by;
ALTER TABLE testruns DROP COLUMN hidden;
