-- +goose Up
-- User management (openspec add-user-management): roles as scope bundles
-- assigned PER PROJECT (via groups or directly), login with bcrypt
-- passwords + long-lived bearer sessions (the key model: hashed tokens,
-- no cookie/CSRF surface), and the standing-filter columns that the
-- visibility slice wires into the query plane's WHERE seam.
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER 0/1 booleans, TEXT JSON.

-- The global-admin flag (slice 1): a global-admin user holds every scope
-- in every project — the user-plane equivalent of the bootstrap admin
-- token. Everything else is per-project assignment.
ALTER TABLE users ADD COLUMN is_admin INTEGER NOT NULL DEFAULT 0;

-- Groups (slice 1): named bundles of users; a group carries one role per
-- project (plus that assignment's standing filter — slice 3).
CREATE TABLE groups (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL
);

CREATE TABLE group_members (
    group_id  TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    user_id   TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    added_at  BIGINT NOT NULL,
    PRIMARY KEY (group_id, user_id)
);

CREATE INDEX ix_group_members_user ON group_members(user_id);

-- Per-project role assignment. Effective roles in a project = union of
-- the user's groups' roles here and the user's direct row; the role
-- expands to a scope bundle in code (internal/auth ProjectRoleScopes).
-- standing_filter (wired by slice 3) is the row-visibility RSQL predicate
-- this assignment imposes in this project: group predicates OR together,
-- the user predicate ANDs on top, empty = no restriction.
CREATE TABLE group_project_roles (
    group_id        TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    project_id      TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'editor', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (group_id, project_id)
);

CREATE INDEX ix_group_project_roles_project ON group_project_roles(project_id);

-- The direct lane: a user row overriding/adding roles per project
-- (personal standing predicate ANDs over the group union).
CREATE TABLE user_project_roles (
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_id      TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'editor', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, project_id)
);

-- Login sessions (slice 2): the 00002 sessions table gains the key-model
-- columns — the bearer token exists only at mint time, the row stores its
-- peppered sha256 like api_keys. csrf stays unused (bearer model, no
-- cookie surface, nothing to forge cross-site).
ALTER TABLE sessions ADD COLUMN token_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN name TEXT NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN last_used_at BIGINT;

-- Partial UNIQUE: token_hash defaults to '' (the column ADDs onto
-- existing rows), and pre-PW rows or hand-inserted empties would
-- collide on a plain unique index and brick every later mint — only
-- real token hashes participate. (Partial indexes: SQLite 3.8+,
-- Postgres 9.0+ — portable per §3.1.)
CREATE UNIQUE INDEX ix_sessions_token ON sessions(token_hash) WHERE token_hash <> '';
CREATE INDEX ix_sessions_user ON sessions(user_id);

-- Saved-filter scoping (slice 4; columns land now so the visibility and
-- favorites work needs no second migration): every existing filter keeps
-- its behavior via the 'project' default. owner = user id for personal
-- scope; group_id = group id for group scope; the per-viewer favorite
-- flag moves to filter_favorites (favoriting a shared filter is a
-- personal act — the favorite is yours, the filter is shared).
ALTER TABLE saved_filters ADD COLUMN scope TEXT NOT NULL DEFAULT 'project'
    CHECK (scope IN ('personal', 'group', 'project'));
ALTER TABLE saved_filters ADD COLUMN owner TEXT NOT NULL DEFAULT '';
ALTER TABLE saved_filters ADD COLUMN group_id TEXT NOT NULL DEFAULT '';

CREATE TABLE filter_favorites (
    filter_id  TEXT NOT NULL REFERENCES saved_filters(id) ON DELETE CASCADE,
    viewer     TEXT NOT NULL, -- principal actor (user:<id> | key:<id> | admin)
    created_at BIGINT NOT NULL,
    PRIMARY KEY (filter_id, viewer)
);

CREATE INDEX ix_filter_favorites_viewer ON filter_favorites(viewer);

-- Standing-filter boundary indexes (slice 3, review fix): a boundary
-- predicate compiles to per-run EXISTS subqueries over
-- testrun_properties — the grammar's label.*/env.*/build.* keys are
-- PROPERTY keys (runs carry no label/env columns; the props table IS
-- the label/env surface). The PK (testrun_id, key, source) already
-- serves the per-run probe; the key/value index serves the key-listed
-- shapes (the properties CTE, bulk boundary scans that enter by key
-- instead of by run). The lifecycle/verdict composites cover the
-- built-in columns boundary grammars commonly target — the existing
-- (project_id, created_at) index cannot serve equality on them.
CREATE INDEX ix_testrun_properties_key_value ON testrun_properties(key, value);
CREATE INDEX ix_testruns_project_lifecycle ON testruns(project_id, lifecycle);
CREATE INDEX ix_testruns_project_verdict ON testruns(project_id, verdict);

-- +goose Down
DROP TABLE filter_favorites;
ALTER TABLE saved_filters DROP COLUMN group_id;
ALTER TABLE saved_filters DROP COLUMN owner;
ALTER TABLE saved_filters DROP COLUMN scope;
DROP INDEX ix_testruns_project_verdict;
DROP INDEX ix_testruns_project_lifecycle;
DROP INDEX ix_testrun_properties_key_value;
DROP INDEX ix_sessions_user;
DROP INDEX ix_sessions_token;
ALTER TABLE sessions DROP COLUMN last_used_at;
ALTER TABLE sessions DROP COLUMN name;
ALTER TABLE sessions DROP COLUMN token_hash;
DROP TABLE user_project_roles;
DROP INDEX ix_group_project_roles_project;
DROP TABLE group_project_roles;
DROP INDEX ix_group_members_user;
DROP TABLE group_members;
DROP TABLE groups;
ALTER TABLE users DROP COLUMN is_admin;
