-- +goose Up
-- Grouping presets + property picker hiding (openspec
-- fix-dashboards-grouping): the owner's asks, verbatim — "In general
-- add grouping favorites and template" and "in properties setting
-- make label hide for filters and grouping. Same for envs and
-- executor."
--
-- grouping_presets: the saved-filter pattern applied to the grouping
-- dimension picker — named, one-click, deep-linkable grouping presets.
-- scope 'personal' = the owner's (favorites), 'project' = a
-- maintainer-published template. context is the picker surface
-- ('testruns' | 'dashboard'), group_by the comma-joined group keys
-- (the same grammar the lists/widgets speak).
--
-- property_keys.hidden: picker VISIBILITY only (the data stays;
-- queries referencing hidden keys still compile and answer — saved
-- URLs degrade gracefully, never error). Both the discovery hook and
-- the type scan write with ON CONFLICT clauses that never touch
-- hidden, so the flag is preserved across scans by construction.

ALTER TABLE property_keys ADD COLUMN hidden INTEGER NOT NULL DEFAULT 0;

CREATE TABLE grouping_presets (
    id          TEXT PRIMARY KEY,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    context     TEXT NOT NULL DEFAULT 'testruns'
                CHECK (context IN ('testruns', 'dashboard')),
    group_by    TEXT NOT NULL,
    scope       TEXT NOT NULL DEFAULT 'personal'
                CHECK (scope IN ('personal', 'project')),
    owner       TEXT NOT NULL DEFAULT '', -- audit actor string for personal scope
    favorite    INTEGER NOT NULL DEFAULT 0,
    position    INTEGER NOT NULL DEFAULT 0,
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL
);

CREATE INDEX ix_grouping_presets_project ON grouping_presets(project_id, context, scope, position, name);

-- +goose Down
DROP TABLE grouping_presets;
ALTER TABLE property_keys DROP COLUMN hidden;
