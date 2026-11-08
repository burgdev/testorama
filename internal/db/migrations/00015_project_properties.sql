-- +goose Up
-- Settings planes & project properties (openspec add-project-properties,
-- backend slice): the per-project settings plane the requirements change
-- started, generalized — a typed KV for project properties
-- (default_group_by, theme/density project defaults, …), per-project
-- template vars (project > global resolution), the label-kind registry
-- (with draft auto-discovery at ingest), and filter groups. Plus the
-- user plane: per-principal prefs stored server-side. SavedFilter gains
-- a group assignment (column group_name — "group" is reserved SQL).
--
-- Template vars: template_vars (00010) STAYS the global scope unchanged
-- — no data copy is needed; project_vars is the new per-project layer
-- resolved over it (project > global > deployment-locked, the locked
-- layer still wins). Existing behavior is preserved byte-for-byte.
--
-- Portability rules (architecture §3.1, same as 00014): TEXT ids,
-- BIGINT unix-ms, INTEGER 0/1 booleans, TEXT JSON.

-- Per-project settings KV (the project plane; absent row = code default).
CREATE TABLE project_settings (
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
            REFERENCES orgs(id),
    key         TEXT NOT NULL,
    value       TEXT NOT NULL,            -- JSON value
    updated_at  BIGINT NOT NULL,
    updated_by  TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, key)
);

-- Per-project template vars ({var.*} project scope).
CREATE TABLE project_vars (
    project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    name         TEXT NOT NULL,
    value        TEXT NOT NULL DEFAULT '',
    description  TEXT NOT NULL DEFAULT '',
    updated_at   BIGINT NOT NULL,
    updated_by   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, name)
);

-- Label-kind registry (per project). Absent rows = the code-level default
-- registry (model.DefaultLabelKinds); rows here override or extend it.
-- status: 'default' materializes a default kind with edits, 'draft' is an
-- ingest-discovered kind (hidden from facets/grouping until confirmed),
-- 'confirmed' is an operator-approved kind. Kinds are NEVER deleted by
-- ingest — discovery only ever inserts drafts.
-- type (add-analytics-foundations): the label's confirmed VALUE type in
-- the one type system shared with property_keys (text|int|float|semver|
-- date|enum|commit; 'text' = untyped, the pre-existing behavior). Inferred
-- by the property-type scan on draft/unconfirmed rows; an operator
-- override is the truth and is never re-inferred over.
CREATE TABLE label_kinds (
    project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    kind         TEXT NOT NULL,
    display_name TEXT NOT NULL DEFAULT '',
    type         TEXT NOT NULL DEFAULT 'text'
                 CHECK (type IN ('text', 'int', 'float', 'semver', 'date', 'enum', 'commit')),
    position     INTEGER NOT NULL DEFAULT 0,
    use_tree     INTEGER NOT NULL DEFAULT 1,  -- offered as a tree group_by
    use_metadata INTEGER NOT NULL DEFAULT 1,  -- shown in metadata columns
    use_facet    INTEGER NOT NULL DEFAULT 1,  -- offered as a filter facet
    hidden       INTEGER NOT NULL DEFAULT 0,
    status       TEXT NOT NULL DEFAULT 'confirmed'
                 CHECK (status IN ('default', 'draft', 'confirmed')),
    first_seen_at BIGINT NOT NULL DEFAULT 0,  -- drafts: discovery time
    updated_at   BIGINT NOT NULL,
    updated_by   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, kind)
);

-- Property-key registry (add-analytics-foundations): the typed-dimension
-- twin of label_kinds for RUN property keys — the confirmed type drives
-- RSQL comparison semantics (version.major > 1, git.commit == abc1234).
-- status: 'inferred' rows come from the type scan (confidence carried by
-- values_seen/values_matching — "seen 47 values, all match"); 'confirmed'
-- rows are operator truth (settings override), never re-inferred over.
-- parent_key != '' marks a DERIVED field: one named group of the parent
-- key's regex (version.major of version); derived rows register the
-- group's own type and are queryable through testrun_derived rows.
CREATE TABLE property_keys (
    project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    key          TEXT NOT NULL,
    parent_key   TEXT NOT NULL DEFAULT '',  -- '' = base key; parent for derived groups
    type         TEXT NOT NULL DEFAULT 'text'
                 CHECK (type IN ('text', 'int', 'float', 'semver', 'date', 'enum', 'commit')),
    regex        TEXT NOT NULL DEFAULT '',  -- named-group derivation pattern (base keys)
    status       TEXT NOT NULL DEFAULT 'inferred'
                 CHECK (status IN ('inferred', 'confirmed')),
    values_seen     BIGINT NOT NULL DEFAULT 0, -- scan confidence basis
    values_matching BIGINT NOT NULL DEFAULT 0, -- how many matched the type
    distinct_values BIGINT NOT NULL DEFAULT 0, -- enum suggestion surface
    first_seen_at  BIGINT NOT NULL DEFAULT 0,
    updated_at   BIGINT NOT NULL,
    updated_by   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, key)
);
CREATE INDEX ix_property_keys_parent ON property_keys(project_id, parent_key);

-- Filter groups (the settings-surface half of saved-filter grouping;
-- SavedFilter carries the group NAME — session-local builder groups can
-- exist without a row here, the row is the persisted, ordered surface).
CREATE TABLE filter_groups (
    id         TEXT PRIMARY KEY,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    position   INTEGER NOT NULL DEFAULT 0,
    created_at BIGINT NOT NULL,
    updated_at BIGINT NOT NULL,
    UNIQUE (project_id, name)
);

-- (Saved-filter group assignment + ordering live on the 00003 CREATE —
-- fresh-schema policy; the scope/owner/group_id columns from
-- add-user-management are folded there too.)

-- User plane: per-principal prefs (principal = the audit actor string:
-- "admin" | "key:<id>" | "anonymous"). Values are JSON.
CREATE TABLE user_prefs (
    principal  TEXT NOT NULL,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
             REFERENCES orgs(id),
    key        TEXT NOT NULL,
    value      TEXT NOT NULL,             -- JSON value
    updated_at BIGINT NOT NULL,
    updated_by TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (principal, key)
);

-- +goose Down
DROP TABLE property_keys;
DROP TABLE user_prefs;
DROP TABLE filter_groups;
DROP TABLE label_kinds;
DROP TABLE project_vars;
DROP TABLE project_settings;
