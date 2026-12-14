-- +goose Up
-- User management (openspec add-user-management): roles as scope bundles
-- assigned PER PROJECT (via groups or directly), login with bcrypt
-- passwords + long-lived bearer sessions (the key model: hashed tokens,
-- no cookie/CSRF surface), and the standing-filter columns that the
-- visibility slice wires into the query plane's WHERE seam.
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER 0/1 booleans, TEXT JSON.

-- (The global-admin users.is_admin flag lives on the 00002 CREATE —
-- fresh-schema policy.)
--
-- Groups (slice 1): named bundles of users; a group carries one role per
-- project (plus that assignment's standing filter — slice 3).
-- (Groups + group_members live in the 00002 identity plane —
-- fresh-schema policy.)

-- Per-project role assignment. Effective roles in a project = union of
-- the user's groups' roles here and the user's direct row; the role
-- expands to a scope bundle in code (internal/auth ProjectRoleScopes).
-- add-rbac-model: roles are OVERRIDES on the org role (org_members.role
-- is the default across all org projects; these rows only RAISE) and
-- the vocabulary says developer (the GitLab-muscle-memory rename of
-- the pre-RBAC "editor" — fresh-schema law, dev DBs regenerate).
-- standing_filter (wired by slice 3) is the row-visibility RSQL predicate
-- this assignment imposes in this project: group predicates OR together,
-- the user predicate ANDs on top, empty = no restriction.
CREATE TABLE group_project_roles (
    group_id        VARCHAR(30) NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    project_id      TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'developer', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (group_id, project_id)
);

CREATE INDEX ix_group_project_roles_project ON group_project_roles(project_id);

-- The direct lane: a user row overriding/adding roles per project
-- (personal standing predicate ANDs over the group union).
CREATE TABLE user_project_roles (
    user_id         VARCHAR(30) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    project_id      TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'developer', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, project_id)
);

-- Saved-filter scoping lives on the 00003 CREATE (fresh-schema policy);
-- the per-viewer favorite flag rides filter_favorites below (favoriting a
-- shared filter is a personal act — the favorite is yours, the filter is
-- shared). The sessions key-model columns live on the 00002 CREATE.

CREATE TABLE filter_favorites (
    filter_id  TEXT NOT NULL REFERENCES saved_filters(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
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
DROP INDEX ix_testruns_project_verdict;
DROP INDEX ix_testruns_project_lifecycle;
DROP INDEX ix_testrun_properties_key_value;
DROP TABLE user_project_roles;
DROP INDEX ix_group_project_roles_project;
DROP TABLE group_project_roles;
