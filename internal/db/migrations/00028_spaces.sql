-- +goose Up
-- Spaces (openspec add-spaces): single-level shared containers for
-- projects — navigation grouping, one-grant-covers-many role assignment
-- and a middle settings plane. Single level ONLY: a project belongs to
-- at most one space (nullable space_id, NULL = ungrouped at the root);
-- no nesting, no inheritance chains — one hop everywhere. Project URLs
-- stay FLAT (a space is an index, not a path prefix), so moving a
-- project never breaks links.
--
-- Deleting a space UNGROUPS its member projects (SET NULL) — projects,
-- runs and links are untouched. Space ROLE grants cascade with the
-- space; they also never widen powers beyond member projects (the
-- resolution joins on projects.space_id, so an unassigned project is
-- out of reach by construction).
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER position, TEXT JSON.

CREATE TABLE spaces (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL DEFAULT '',
    position    INTEGER NOT NULL DEFAULT 0, -- display order in pickers
    created_at  BIGINT NOT NULL
);

-- The single-level membership: NULL = ungrouped (the project picker's
-- trailing "Ungrouped" bucket). ON DELETE SET NULL mirrors the
-- proposal's delete semantics: the space disappears, the projects stay.
ALTER TABLE projects ADD COLUMN space_id TEXT REFERENCES spaces(id) ON DELETE SET NULL;

CREATE INDEX ix_projects_space ON projects(space_id);

-- Space-grant role assignment (explicit-beats-inherited): a user or
-- user-group holds ONE role per space; a member project WITHOUT an
-- explicit grant for that principal inherits the space grant (the same
-- role vocabulary + CHECK as the 00019 project-role tables).
CREATE TABLE group_space_roles (
    group_id        TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
    space_id        TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'editor', 'maintainer', 'admin', 'service')),
    standing_filter TEXT NOT NULL DEFAULT '',
    updated_at      BIGINT NOT NULL,
    updated_by      TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (group_id, space_id)
);

CREATE INDEX ix_group_space_roles_space ON group_space_roles(space_id);

-- The direct lane (same split as 00019: group union + a personal row).
CREATE TABLE user_space_roles (
    user_id         TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    space_id        TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
    role            TEXT NOT NULL
                    CHECK (role IN ('viewer', 'editor', 'maintainer', 'admin', 'service')),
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
    space_id   TEXT NOT NULL REFERENCES spaces(id) ON DELETE CASCADE,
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
DROP INDEX ix_projects_space;
ALTER TABLE projects DROP COLUMN space_id;
DROP TABLE spaces;
