-- +goose Up
-- Run-purge tombstones (openspec add-storage-analytics-retention, the
-- "run purged" state): purgeTestRunRows records every testrun id it
-- hard-deletes BEFORE the delete, so baseline-bearing read surfaces
-- (compare's ?base=, the case history, gate metric baselines) can
-- answer an explicit purged state — never a generic 404 for a run that
-- existed, never a silently-empty listing, never a 500.
--
-- No FK on run_id BY DESIGN: the tombstone outlives the run row (it is
-- written exactly when that row dies). project_id is denormalized for
-- the project-scoped existence checks. Rows are tiny and permanent —
-- the deletion machinery's "re-import never resurrects" law is
-- identity-based ((project, external_ref)), so these markers are pure
-- read-surface evidence, never a GC input or a resurrection guard.
CREATE TABLE run_purge_tombstones (
    run_id     TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
           REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    purged_at  BIGINT NOT NULL
);

CREATE INDEX ix_run_purge_tombstones_project
    ON run_purge_tombstones(project_id, purged_at);

-- +goose Down
DROP TABLE run_purge_tombstones;
