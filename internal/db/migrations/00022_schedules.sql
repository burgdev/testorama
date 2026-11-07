-- +goose Up
-- Project schedules (openspec add-scheduling): one row per project-scoped
-- scheduled action. The FIRE never executes anything itself — the tick
-- (jobs-registry job "schedule.tick", internal/schedule) enqueues the
-- action as the EXISTING job shapes (today: the remote-import job, whose
-- id lands in pending_job for the settle pass to watch on the jobs
-- table). Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER booleans, TEXT JSON action doc.

CREATE TABLE schedules (
    id          TEXT PRIMARY KEY,
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
            REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    cron        TEXT NOT NULL DEFAULT '',   -- 5-field cron ('*/30 9-17 * * 1-5'); '' when every_ms > 0
    every_ms    BIGINT NOT NULL DEFAULT 0,  -- every-N cadence (ms); 0 when cron set
    anchor      TEXT NOT NULL DEFAULT '',   -- optional 'HH:MM' (24h, local) with every_ms
    action      TEXT NOT NULL,              -- JSON {type:'import', url, format?, ref?, credential?, finish?}
    enabled     INTEGER NOT NULL DEFAULT 1,
    last_run_at BIGINT NOT NULL DEFAULT 0,  -- last FIRE (enqueue) time
    next_run_at BIGINT NOT NULL DEFAULT 0,  -- next due slot (persisted: downtime = a stale slot)
    last_outcome TEXT NOT NULL DEFAULT '',  -- '' | ok | error — last SETTLED fire
    consecutive_failures INTEGER NOT NULL DEFAULT 0,
    pending_job TEXT NOT NULL DEFAULT '',   -- import job id awaiting settle ('' when none)
    pending_since BIGINT NOT NULL DEFAULT 0,
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    UNIQUE(project_id, name)
);

-- The tick's due read: enabled rows with a settle pending or a due slot.
CREATE INDEX ix_schedules_due ON schedules(enabled, next_run_at);
CREATE INDEX ix_schedules_list ON schedules(project_id, name);

-- +goose Down
DROP TABLE schedules;
