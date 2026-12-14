-- +goose Up
-- Spaces (openspec add-spaces): single-level shared containers for
-- projects — navigation grouping, one-grant-covers-many role assignment
-- and a middle settings plane. Single level ONLY: a project belongs to at
-- most one space (nullable space_id, NULL = ungrouped at the root); no
-- nesting, no inheritance chains — one hop everywhere. Project URLs stay
-- FLAT (a space is an index, not a path prefix), so moving a project
-- never breaks links.
--
-- ALPHA FRESH-SCHEMA POLICY: the spaces table itself lives in 00001 (it
-- is the FK root for projects.space_id); this file owns the role grants
-- and the settings plane. Deleting a space UNGROUPS its member projects
-- (SET NULL in 00001) — projects, runs and links are untouched. Space
-- ROLE grants cascade with the space; they also never widen powers
-- beyond member projects (the resolution joins on projects.space_id, so
-- an unassigned project is out of reach by construction).
--
-- Portability rules (architecture §3.1): BIGINT unix-ms, INTEGER
-- position, TEXT JSON. org_id stamped (add-orgs-tenancy).

-- Space-grant role assignment (explicit-beats-inherited): a user or
-- user-group holds ONE role per space; a member project WITHOUT an
-- explicit grant for that principal inherits the space grant (the same
-- role vocabulary + CHECK as the 00019 project-role tables).
CREATE TABLE group_space_roles (
    group_id        VARCHAR(30) NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    space_id        VARCHAR(30) NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'developer', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (group_id, space_id)
);

CREATE INDEX ix_group_space_roles_space ON group_space_roles(space_id);

-- The direct lane (same split as 00019: group union + a personal row).
CREATE TABLE user_space_roles (
    user_id         VARCHAR(30) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    space_id        VARCHAR(30) NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'developer', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (user_id, space_id)
);

CREATE INDEX ix_user_space_roles_space ON user_space_roles(space_id);

-- The space settings plane: resolution becomes user > project > space >
-- global > built-in (the middle plane — a space fills the gap a project
-- has not set). Same KV shape as project_settings/user_prefs.
CREATE TABLE space_settings (
    space_id   VARCHAR(30) NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,
    updated_at BIGINT NOT NULL,
    updated_by TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (space_id, key)
);

-- +goose Down
DROP TABLE space_settings;
DROP TABLE user_space_roles;
DROP TABLE group_space_roles;
