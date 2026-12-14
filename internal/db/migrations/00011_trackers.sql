-- +goose Up
-- (orgs-tenancy: org_id stamped on every table; shapes otherwise unchanged
-- under the alpha fresh-schema policy.)
-- Tracker integrations (openspec add-tracker-integrations): API-managed
-- tracker definitions, the defect↔issue mapping (link-back), the outbound
-- job queue (failures never break triage), webhook replay dedupe, and the
-- outbox-tailer cursor (defect.created / defect.state_changed → tracker
-- ops — the same at-least-once lane the triage matcher uses).
--
-- Secrets NEVER live here: the token / webhook secret ride the locked file
-- layer (trackers.yaml in the config dir) or TESTORAMA_TRACKER_<NAME>_TOKEN
-- / _WEBHOOK_SECRET; the API refuses secret fields outright (spec 09
-- secret posture — write-only, server-held).

CREATE TABLE trackers (
    name         TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    type         TEXT NOT NULL CHECK (type IN ('github', 'jira')),
    enabled      INTEGER NOT NULL DEFAULT 1,
    base_url     TEXT NOT NULL DEFAULT '',  -- api base; "" = type default
    repo         TEXT NOT NULL DEFAULT '',  -- github owner/repo
    project      TEXT NOT NULL DEFAULT '',  -- jira project key
    projects     TEXT NOT NULL DEFAULT '',  -- JSON allowlist; "" = every project
    issue_title  TEXT NOT NULL DEFAULT '',  -- templates; "" = defaults
    issue_body   TEXT NOT NULL DEFAULT '',
    comment_tpl  TEXT NOT NULL DEFAULT '',
    labels       TEXT NOT NULL DEFAULT '[]',-- JSON array
    create_on    TEXT NOT NULL DEFAULT 'known',
    close_map    TEXT NOT NULL DEFAULT '{}',-- JSON: defect state → issue state
    state_map    TEXT NOT NULL DEFAULT '{}',-- JSON: issue state → defect state
    timeout_ms   INTEGER NOT NULL DEFAULT 10000,
    rate_per_min INTEGER NOT NULL DEFAULT 60,
    updated_at   BIGINT NOT NULL,
    updated_by   TEXT NOT NULL DEFAULT ''
);

CREATE TABLE tracker_issues (
    id         TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    tracker    TEXT NOT NULL,
    defect_id  TEXT NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    issue_key  TEXT NOT NULL,               -- github number | jira QA-123
    issue_url  TEXT NOT NULL DEFAULT '',    -- link-back shown in the API
    state      TEXT NOT NULL DEFAULT '',    -- last known issue state
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE (tracker, issue_key),            -- webhook IN: issue → defect
    UNIQUE (defect_id, tracker)             -- one issue per defect+tracker
);
CREATE INDEX ix_tracker_issues_project ON tracker_issues(project_id);
CREATE INDEX ix_tracker_issues_defect ON tracker_issues(defect_id);

-- Outbound queue: async by contract — a tracker outage is a failed job row
-- (visible status), never a failed triage action. dedupe_key (the outbox
-- event id for tailer-driven comment/close) makes replays exactly-once per
-- event; create jobs dedupe through the mapping + the pending-guard index.
CREATE TABLE tracker_jobs (
    id         TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    tracker    TEXT NOT NULL,
    defect_id  TEXT NOT NULL DEFAULT '',
    op         TEXT NOT NULL CHECK (op IN ('create_issue', 'comment', 'close')),
    payload    TEXT NOT NULL DEFAULT '{}',  -- JSON: {title?, body?, note?, issue_key?, state?}
    state      TEXT NOT NULL DEFAULT 'pending'
               CHECK (state IN ('pending', 'running', 'done', 'failed')),
    attempts   INTEGER NOT NULL DEFAULT 0,
    last_error TEXT NOT NULL DEFAULT '',
    dedupe_key TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    done_at    BIGINT
);
CREATE INDEX ix_tracker_jobs_state ON tracker_jobs(state, updated_at);
CREATE INDEX ix_tracker_jobs_defect ON tracker_jobs(defect_id);
CREATE INDEX ix_tracker_jobs_tracker ON tracker_jobs(project_id, tracker, created_at);
CREATE UNIQUE INDEX uq_tracker_jobs_create ON tracker_jobs(tracker, defect_id)
    WHERE op = 'create_issue' AND state IN ('pending', 'running');
CREATE UNIQUE INDEX uq_tracker_jobs_dedupe ON tracker_jobs(tracker, defect_id, dedupe_key)
    WHERE dedupe_key <> '' AND state IN ('pending', 'running', 'done');

-- Webhook replay dedupe: (tracker, external event id) applied once.
-- received_at is indexed for the retention sweep (Plane.Sweep prunes
-- rows older than 30 days — without it the periodic DELETE full-scans).
CREATE TABLE tracker_webhook_events (
    tracker     TEXT NOT NULL,
    event_id    TEXT NOT NULL,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    received_at BIGINT NOT NULL,
    PRIMARY KEY (tracker, event_id)
);
CREATE INDEX ix_tracker_webhook_events_time ON tracker_webhook_events(received_at);

-- Outbox-tailer cursor for tracker ops (single row, triage_consumer shape).
CREATE TABLE tracker_consumer (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                  REFERENCES orgs(id),
    last_event_id TEXT NOT NULL DEFAULT '',
    updated_at    BIGINT NOT NULL
);
INSERT INTO tracker_consumer (id, last_event_id, updated_at) VALUES (1, '', 0);

-- +goose Down
DROP TABLE tracker_consumer;
DROP TABLE tracker_webhook_events;
DROP TABLE tracker_jobs;
DROP TABLE tracker_issues;
DROP TABLE trackers;
