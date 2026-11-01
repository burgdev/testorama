-- +goose Up
-- Storage ops (openspec add-storage-ops, specs 03/09): the DB-leased job
-- registry, retention tombstones, and the launch-gauge indexes carried over
-- from the add-observability review.
--
-- jobs: one row per registered maintenance job (spec 09 "Background jobs").
-- The lease (lease_until, unix ms) IS the single-instance lock: a run claims
-- the row with an atomic conditional upsert, heartbeats extend it, and a
-- crashed worker's lease simply expires — the next worker steals on expiry.
-- No external cron, no separate worker binary in the default deployment.

CREATE TABLE jobs (
    name        TEXT PRIMARY KEY,   -- e.g. "gc", "audit-prune"
    owner       TEXT NOT NULL DEFAULT '',    -- instance id of the lease holder
    lease_until BIGINT NOT NULL DEFAULT 0,   -- unix ms; 0 = unleased
    heartbeat_at BIGINT NOT NULL DEFAULT 0,  -- last heartbeat (observability)
    runs        BIGINT NOT NULL DEFAULT 0,   -- claimed runs (successful claim = 1)
    last_run_at BIGINT,
    last_outcome TEXT NOT NULL DEFAULT '',   -- ok | error
    last_duration_ms BIGINT NOT NULL DEFAULT 0
);

-- Retention tombstones (spec 03 ladder): purged layers leave markers so
-- launch views and rendered reports stay coherent until the launch row
-- itself expires (tombstone → hard-delete-on-launch-delete).
--
-- attachments.deleted_at: the ref row is tombstoned (metadata kept: name,
-- mime, size, hash); the tombstone stops referencing the blob for GC mark
-- purposes — the blob dies with its last live referrer (max retention over
-- referrers, spec 03).
ALTER TABLE attachments ADD COLUMN deleted_at BIGINT;

-- test_results.raw_deleted_at: "raw pruned" marker — the result row survives
-- (launch counters stay exact) but its raw upload objects are gone.
ALTER TABLE test_results ADD COLUMN raw_deleted_at BIGINT;

-- Indexes.
-- (a) obs scrape gauges (carried over from the add-observability review,
--     see the INDEX NOTE in internal/obs/collector.go):
--     launch_active filters lifecycle='live' and groups by project_id;
--     launch_success_ratio picks the latest (project_id, finished_at).
CREATE INDEX ix_launches_lifecycle ON launches(lifecycle, project_id);
CREATE INDEX ix_launches_project_finished ON launches(project_id, finished_at);
-- (b) retention/GC walk: attachment candidates by age among live refs.
--     The purge scan is per project (WHERE project_id = ? AND deleted_at
--     IS NULL AND stored_at < ?), so project_id leads; deleted_at next
--     keeps the live refs contiguous, stored_at bounds the age range.
CREATE INDEX ix_attachments_purge ON attachments(project_id, deleted_at, stored_at);
-- (c) raw-prune scan: live raw per launch. Partial index on the
--     raw_deleted_at filter; NOTE: planners may fall back to a plain
--     launch_id lookup / seq scan (small tables, cheap stats) — accepted,
--     the index exists for the per-launch probe as raw-pruned history
--     grows, not for tiny scans.
CREATE INDEX ix_results_raw_live ON test_results(launch_id) WHERE raw_deleted_at IS NULL;

-- +goose Down
DROP INDEX ix_results_raw_live;
DROP INDEX ix_attachments_purge;
DROP INDEX ix_launches_project_finished;
DROP INDEX ix_launches_lifecycle;
ALTER TABLE test_results DROP COLUMN raw_deleted_at;
ALTER TABLE attachments DROP COLUMN deleted_at;
DROP TABLE jobs;
