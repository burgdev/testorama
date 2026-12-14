-- +goose Up
-- Notification routing (openspec: add-notifications, slice 2): people-facing
-- subscriptions over the canonical event_outbox, routed to channel PLUGINS
-- (core carries zero channel logic). Portability rules (architecture §3.1):
-- TEXT ids, BIGINT unix-ms, no dialect-specific types.

-- One subscription: WHO (audience) wants WHICH events, delivered to WHICH
-- channel plugin, filtered by an optional predicate, batched per the digest
-- mode, with quiet hours + mute. A subscription is self-service (audience =
-- user:<actor>) or admin-managed (any audience).
CREATE TABLE notify_subscription (
    id           TEXT PRIMARY KEY,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    audience     TEXT NOT NULL,                         -- user:<id> | group:<name> | project:<id>
    project_id   TEXT NOT NULL DEFAULT '',              -- '' = all projects; else scope filter
    event_type   TEXT NOT NULL,                         -- a subscribable event type, or '*'
    channel      TEXT NOT NULL,                         -- channel plugin id (e.g. testorama.email)
    recipient    TEXT NOT NULL DEFAULT '',              -- channel address (email, webhook url, …)
    predicate    TEXT NOT NULL DEFAULT '',              -- '' = match all; e.g. "verdict != passed", "newFails > 0"
    digest       TEXT NOT NULL DEFAULT 'immediate'      -- immediate | per-run | daily
                 CHECK (digest IN ('immediate', 'per-run', 'daily')),
    quiet_start  INTEGER NOT NULL DEFAULT -1,           -- minutes since local midnight; -1 = unset
    quiet_end    INTEGER NOT NULL DEFAULT -1,
    muted        INTEGER NOT NULL DEFAULT 0,            -- 0/1; a muted sub is skipped (audited)
    created_by   TEXT NOT NULL DEFAULT '',
    created_at   BIGINT NOT NULL,
    updated_at   BIGINT NOT NULL
);
CREATE INDEX ix_notify_sub_event ON notify_subscription(event_type);
CREATE INDEX ix_notify_sub_audience ON notify_subscription(audience);

-- Singleton tail cursor over event_outbox (the tracker_consumer pattern):
-- the router advances it once every matching subscription has had a
-- terminal delivery outcome for the event.
CREATE TABLE notify_consumer (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
              REFERENCES orgs(id),
    last_event_id TEXT NOT NULL DEFAULT '',
    updated_at    BIGINT NOT NULL
);
INSERT INTO notify_consumer (id, last_event_id, updated_at) VALUES (1, '', 0);

-- Deferred deliveries: events folded for per-run / daily digests and
-- deliveries held by quiet hours. Flushed per-run when the run is
-- finished (run-less rows — the defect set — flush on the next pass;
-- there is no run to wait for), daily on the jobs-registry digest flush.
-- (subscription_id, event_id, digest) is UNIQUE: re-buffering the same
-- event for the same subscription + bucket after a held-cursor replay
-- no-ops (at-least-once tail, idempotent buffer — counts stay honest).
CREATE TABLE notify_digest (
    id              TEXT PRIMARY KEY,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
              REFERENCES orgs(id),
    subscription_id TEXT NOT NULL,
    digest          TEXT NOT NULL,                      -- per-run | daily (buffer bucket)
    event_id        TEXT NOT NULL,
    event_type      TEXT NOT NULL,
    project_id      TEXT NOT NULL DEFAULT '',
    testrun_id      TEXT NOT NULL DEFAULT '',
    payload         TEXT NOT NULL,                      -- event payload JSON (verbatim)
    created_at      BIGINT NOT NULL
);
CREATE UNIQUE INDEX ux_notify_digest_event ON notify_digest(subscription_id, event_id, digest);
CREATE INDEX ix_notify_digest_flush ON notify_digest(digest, subscription_id, testrun_id);

-- +goose Down
DROP TABLE notify_digest;
DROP TABLE notify_consumer;
DROP TABLE notify_subscription;
