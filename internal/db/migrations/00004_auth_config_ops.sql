-- +goose Up
-- Auth & config-ops (specs 08/09): project-scoped API keys (hashed at rest,
-- resource:action scopes, pinned API version — spec 10's key-pin carrier),
-- runtime settings (secret-typed values are write-only, never rendered or
-- exported), and the append-only audit log (DB-only, own retention).
--
-- ALPHA FRESH-SCHEMA POLICY: final orgs-tenancy shape from day one.

CREATE TABLE api_keys (
    id          TEXT PRIMARY KEY,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    name        TEXT NOT NULL,
    key_hash    TEXT NOT NULL UNIQUE,      -- sha256(pepper || token), hex
    prefix      TEXT NOT NULL DEFAULT '',  -- display hint: tor_ + first chars
    projects    TEXT NOT NULL DEFAULT '[]',-- JSON array; [] = all projects (admin-issued)
    scopes      TEXT NOT NULL DEFAULT '[]',-- JSON array of resource:action scopes
    pinned_api_version TEXT NOT NULL DEFAULT '', -- spec 10 resolution: header > KEY PIN > default > latest
    expires_at  BIGINT,                    -- unix ms; NULL = no expiry
    revoked     INTEGER NOT NULL DEFAULT 0,
    revoked_at  BIGINT,
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    last_used_at BIGINT,                   -- best effort, throttled writes
    version     INTEGER NOT NULL DEFAULT 1 -- key-version bump invalidates caches
);
CREATE INDEX ix_api_keys_revoked ON api_keys(revoked, id);

CREATE TABLE settings (
    name       TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    value      TEXT NOT NULL,
    secret     INTEGER NOT NULL DEFAULT 0, -- write-only: never rendered back, never exported
    updated_at BIGINT NOT NULL,
    updated_by TEXT NOT NULL DEFAULT ''
);

CREATE TABLE audit_log (
    id         TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    actor      TEXT NOT NULL DEFAULT '',   -- admin | key:<id> | user:<id> | system
    action     TEXT NOT NULL,              -- key.create, key.revoke, config.reload, settings.set, …
    target     TEXT NOT NULL DEFAULT '',
    old_value  TEXT NOT NULL DEFAULT '',   -- bounded JSON snapshot (writer truncates)
    new_value  TEXT NOT NULL DEFAULT '',
    source_ip  TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);
CREATE INDEX ix_audit_created ON audit_log(created_at, id);
CREATE INDEX ix_audit_action ON audit_log(action, created_at);
CREATE INDEX ix_audit_actor  ON audit_log(actor, created_at);

-- +goose Down
DROP TABLE audit_log;
DROP TABLE settings;
DROP TABLE api_keys;
