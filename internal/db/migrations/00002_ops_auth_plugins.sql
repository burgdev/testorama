-- +goose Up
-- Schema-only tables owned by later changes (added here so the migration set
-- is stable from day one): users/sessions/identities (spec 08), defects /
-- triage / mutes (spec 12 schema via 09), plugin state (spec 07).

CREATE TABLE users (
    id            TEXT PRIMARY KEY,
    login         TEXT NOT NULL UNIQUE,
    display_name  TEXT NOT NULL DEFAULT '',
    email         TEXT NOT NULL DEFAULT '',
    password_hash TEXT NOT NULL DEFAULT '',
    disabled      INTEGER NOT NULL DEFAULT 0,
    created_at BIGINT NOT NULL
);

CREATE TABLE sessions (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    csrf       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    expires_at BIGINT NOT NULL
);

CREATE TABLE identities (
    id         TEXT PRIMARY KEY,
    user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    provider   TEXT NOT NULL,
    subject    TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    UNIQUE (provider, subject)
);

CREATE TABLE defects (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL REFERENCES projects(id),
    title      TEXT NOT NULL DEFAULT '',
    state      TEXT NOT NULL DEFAULT 'new'
               CHECK (state IN ('new', 'known', 'fixed', 'verified', 'invalid')),
    category   TEXT NOT NULL DEFAULT 'product'
               CHECK (category IN ('product', 'test', 'env', 'known')),
    created_by TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL
);

CREATE TABLE defect_links (
    defect_id  TEXT NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    case_id    TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (defect_id, case_id)
);

CREATE TABLE defect_scopes (
    id          TEXT PRIMARY KEY,
    defect_id   TEXT NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    scope_type  TEXT NOT NULL CHECK (scope_type IN ('label', 'rsql', 'project')),
    scope_value TEXT NOT NULL DEFAULT ''
);

CREATE TABLE triage (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    defect_id  TEXT NOT NULL DEFAULT '' REFERENCES defects(id) ON DELETE CASCADE,
    result_id  TEXT NOT NULL DEFAULT '' REFERENCES test_results(id) ON DELETE CASCADE,
    actor      TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);

CREATE TABLE mutes (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    case_id    TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    scope      TEXT NOT NULL DEFAULT '',
    reason     TEXT NOT NULL DEFAULT '',
    until BIGINT, -- unix ms; NULL = no expiry
    created_at BIGINT NOT NULL
);

CREATE TABLE plugin_state (
    plugin     TEXT NOT NULL,
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at BIGINT NOT NULL,
    PRIMARY KEY (plugin, key)
);

CREATE TABLE plugin_registrations (
    id            TEXT PRIMARY KEY,
    kind          TEXT NOT NULL CHECK (kind IN ('wasm', 'js-action', 'sidecar')),
    version       TEXT NOT NULL DEFAULT '',
    config_hash   TEXT NOT NULL DEFAULT '',
    enabled       INTEGER NOT NULL DEFAULT 1,
    registered_at BIGINT NOT NULL
);

-- +goose Down
DROP TABLE plugin_registrations;
DROP TABLE plugin_state;
DROP TABLE mutes;
DROP TABLE triage;
DROP TABLE defect_scopes;
DROP TABLE defect_links;
DROP TABLE defects;
DROP TABLE identities;
DROP TABLE sessions;
DROP TABLE users;
