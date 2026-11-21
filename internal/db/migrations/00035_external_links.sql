-- +goose Up
-- Typed external links (openspec add-defect-typed-links): the GENERIC
-- paste-a-URL store replacing defect_issues (born-issue rewrite under
-- the alpha fresh-schema policy — defect_issues' rows become
-- owner_kind='defect', type_key='issue'; dev DBs regenerate).
--
-- external_links is polymorphic BY DESIGN: owner_kind + owner_id point
-- at a defect (dfc_) or a test case (c-hash24) and carry NO FK — the
-- owners live in different tables, so cleanup is EXPLICIT (defect
-- purge lanes + gc.purgeCases + the orphan sweep; see internal/links
-- and internal/ops/gc.go). UNIQUE(owner_kind, owner_id, url) keeps the
-- re-paste refresh semantics the old table had.
--
-- link_types is the org-wide registry (v1: one per instance org stamp —
-- per-project overrides are explicitly not in v1): seeded with issue
-- (builtin — the tracker plane depends on it; relabelable, never
-- deletable, its open/closed lifecycle is the owner's closed-button
-- ask), requirement and other. Rows store the icon NAME (the TorIcon
-- LINK_ICONS palette resolves it client-side; unknown falls back to
-- link). tracker_issues (00011) stays the tracker sync mapping —
-- untouched, rendered read-only as type issue.
--
-- org stamping follows the defect_issues/tracker_issues house pattern:
-- child rows carry the schema default org; org derives from the owner's
-- project chain.
CREATE TABLE external_links (
    id         VARCHAR(30) PRIMARY KEY, -- lnk_ + ULID body (LNK-XXXXXXX display)
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    owner_kind TEXT NOT NULL CHECK (owner_kind IN ('defect', 'testcase')),
    owner_id   TEXT NOT NULL,             -- polymorphic: NO FK (explicit cleanup)
    type_key   TEXT NOT NULL,             -- link_types.key; unknown renders as other
    url        TEXT NOT NULL,
    tracker    TEXT NOT NULL DEFAULT '',  -- issue-type parse: github | gitlab; else ''
    ref        TEXT NOT NULL DEFAULT '',  -- issue-type parse: owner/repo#N; else ''
    title      TEXT NOT NULL DEFAULT '',  -- row label; '' falls back to ref/url
    state      TEXT NOT NULL DEFAULT '' CHECK (state IN ('', 'open', 'closed')),
    state_at   BIGINT NOT NULL DEFAULT 0, -- last state flip (gated by the type's has_state)
    state_by   TEXT NOT NULL DEFAULT '',
    added_by   TEXT NOT NULL DEFAULT '',
    added_at   BIGINT NOT NULL,
    UNIQUE (owner_kind, owner_id, url)    -- re-pasting a URL refreshes its row
);
CREATE INDEX ix_external_links_owner ON external_links(owner_kind, owner_id, added_at DESC);
CREATE INDEX ix_external_links_type ON external_links(type_key);

CREATE TABLE link_types (
    key        TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    label      TEXT NOT NULL,
    icon       TEXT NOT NULL DEFAULT 'link',
    has_state  INTEGER NOT NULL DEFAULT 0,
    builtin    INTEGER NOT NULL DEFAULT 0,  -- server-owned: the seeded issue row only
    position   INTEGER NOT NULL DEFAULT 0,  -- registry render order (the editor drags it)
    updated_at BIGINT NOT NULL DEFAULT 0,
    updated_by TEXT NOT NULL DEFAULT ''
);

-- The seed registry (the owner's default set: Issue, Requirement,
-- Other). issue is BUILTIN with has_state — the manual close button
-- lives on it and the tracker plane renders its rows; it is relabelable
-- but never deletable (the registry replace refuses to drop it).
INSERT INTO link_types (key, org_id, label, icon, has_state, builtin, position, updated_at, updated_by) VALUES
    ('issue',       'org_00000000000000000000000001', 'Issue',       'bug',             1, 1, 0, 0, 'system'),
    ('requirement', 'org_00000000000000000000000001', 'Requirement', 'clipboard-check', 0, 0, 1, 0, 'system'),
    ('other',       'org_00000000000000000000000001', 'Other',       'link',            0, 0, 2, 0, 'system');

-- +goose Down
DROP TABLE link_types;
DROP TABLE external_links;
