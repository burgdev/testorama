-- +goose Up
-- Storage ops (openspec add-storage-ops, specs 03/09): the DB-leased job
-- registry plus the testrun-gauge indexes carried over from the
-- add-observability review.
--
-- ALPHA FRESH-SCHEMA POLICY: the retention tombstone COLUMNS this change
-- once ALTERed onto core tables (attachments.deleted_at,
-- test_results.raw_deleted_at) are folded into 00001's CREATEs; this file
-- owns the jobs table and the indexes below. org_id stamped.

-- jobs: one row per registered maintenance job (spec 09 "Background jobs").
-- The lease (lease_until, unix ms) IS the single-instance lock: a run claims
-- the row with an atomic conditional upsert, heartbeats extend it, and a
-- crashed worker's lease simply expires — the next worker steals on expiry.
-- No external cron, no separate worker binary in the default deployment.
CREATE TABLE jobs (
    name        TEXT PRIMARY KEY,   -- e.g. "gc", "audit-prune"
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    owner       TEXT NOT NULL DEFAULT '',    -- instance id of the lease holder
    lease_until BIGINT NOT NULL DEFAULT 0,   -- unix ms; 0 = unleased
    heartbeat_at BIGINT NOT NULL DEFAULT 0,  -- last heartbeat (observability)
    runs        BIGINT NOT NULL DEFAULT 0,   -- claimed runs (successful claim = 1)
    last_run_at BIGINT,
    last_outcome TEXT NOT NULL DEFAULT '',   -- ok | error
    last_duration_ms BIGINT NOT NULL DEFAULT 0
);

-- Obs scrape gauges (carried over from the add-observability review,
-- see the INDEX NOTE in internal/obs/collector.go): testrun_active filters
-- lifecycle='live' and groups by project_id; testrun_success_ratio picks
-- the latest (project_id, finished_at).
CREATE INDEX ix_testruns_lifecycle ON testruns(lifecycle, project_id);
CREATE INDEX ix_testruns_project_finished ON testruns(project_id, finished_at);
-- Retention/GC walk: attachment candidates by age among live refs. The
-- purge scan is per project (WHERE project_id = ? AND deleted_at IS NULL
-- AND stored_at < ?), so project_id leads; deleted_at next keeps the live
-- refs contiguous, stored_at bounds the age range.
CREATE INDEX ix_attachments_purge ON attachments(project_id, deleted_at, stored_at);
-- Raw-prune scan: live raw per testrun. Partial index on the
-- raw_deleted_at filter; NOTE: planners may fall back to a plain
-- testrun_id lookup / seq scan (small tables, cheap stats) — accepted,
-- the index exists for the per-testrun probe as raw-pruned history
-- grows, not for tiny scans.
CREATE INDEX ix_results_raw_live ON test_results(testrun_id) WHERE raw_deleted_at IS NULL;

-- +goose Down
DROP INDEX ix_results_raw_live;
DROP INDEX ix_attachments_purge;
DROP INDEX ix_testruns_project_finished;
DROP INDEX ix_testruns_lifecycle;
DROP TABLE jobs;
