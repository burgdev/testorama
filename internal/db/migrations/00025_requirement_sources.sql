-- +goose Up
-- Requirements traceability sources v2 (openspec add-settings-ux, G1-G4):
-- the single requirement_config row per project becomes a NAMED,
-- multi-entry sources[] table with two planes: project_id='' rows are the
-- GLOBAL base list, per-project rows are the project's own adds. A
-- per-project hide table lets a project hide a global source without ever
-- modifying it (hide + add only). Default-empty: fresh installs seed
-- NOTHING (a new project extracts nothing until a source exists);
-- upgrading deployments seed one explicit global 'requirement' source —
-- the implicit extraction default becomes explicit — and hide it for
-- every project that had its own config row, so migrated behavior is
-- bit-identical (exactly one effective source per project, same fields).
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms,
-- INTEGER 0/1 booleans. The global plane rides project_id='' (NOT NULL +
-- UNIQUE (project_id, name) then enforce name uniqueness per plane on
-- BOTH dialects — NULLs are distinct in a plain UNIQUE and would let two
-- global sources share a name); project existence is a service-layer
-- check, the same posture as the hides table's project FK below.
CREATE TABLE requirement_sources (
    id           TEXT PRIMARY KEY,
    project_id   TEXT NOT NULL DEFAULT '',   -- '' = the global plane
    name         TEXT NOT NULL,              -- unique within its plane
    label_name   TEXT NOT NULL DEFAULT '',   -- which result label kind extracts ('' = off; independent toggle)
    link_type    TEXT NOT NULL DEFAULT '',   -- which result link type extracts ('' = off)
    key_pattern  TEXT NOT NULL DEFAULT '',   -- regex; g1 if groups else whole match
    url_template TEXT NOT NULL DEFAULT '',   -- renders stub external_url; {g1..} = capture groups
    enabled      INTEGER NOT NULL DEFAULT 1, -- 0 = the whole source is off (extraction skips it)
    position     INTEGER NOT NULL DEFAULT 0, -- ordering within the plane (drag-and-drop reorders it)
    created_at   BIGINT NOT NULL DEFAULT 0,
    updated_at   BIGINT NOT NULL DEFAULT 0,
    updated_by   TEXT NOT NULL DEFAULT '',
    UNIQUE (project_id, name)
);
CREATE INDEX ix_requirement_sources_plane ON requirement_sources(project_id, position, name);

-- Per-project hides of GLOBAL sources (G3): a project never modifies a
-- global source — it can only hide it (and unhide). Deletes cascade.
CREATE TABLE requirement_source_hides (
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source_id  TEXT NOT NULL REFERENCES requirement_sources(id) ON DELETE CASCADE,
    hidden_at  BIGINT NOT NULL DEFAULT 0,
    hidden_by  TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, source_id)
);

-- G1 migration half: every existing config row becomes ONE project source
-- named 'requirement'. Deterministic migration-minted ids keep the rows
-- traceable to this pass (ids are opaque TEXT; the API mints random ones).
INSERT INTO requirement_sources
    (id, project_id, name, label_name, link_type, key_pattern, url_template,
     enabled, position, created_at, updated_at, updated_by)
SELECT 'reqsrcmig:' || rc.project_id, rc.project_id, 'requirement',
       rc.label_name, rc.link_type, rc.key_pattern, rc.url_template,
       1, 0, rc.updated_at, rc.updated_at, rc.updated_by
FROM requirement_config rc;

-- G4's upgrade half: the implicit default (absent row = label+link
-- 'requirement', whole value = key) becomes an explicit global source,
-- seeded ONCE and only on upgrading deployments — a fresh install has no
-- projects at migration time and stays default-empty, so extraction
-- never runs silently. created_at/updated_at 0 = "migration-seeded" (the
-- triage_consumer cursor precedent).
INSERT INTO requirement_sources
    (id, project_id, name, label_name, link_type, enabled, position,
     created_at, updated_at, updated_by)
SELECT 'reqsrc:global-default', '', 'requirement', 'requirement', 'requirement',
       1, 0, 0, 0, 'system'
WHERE EXISTS (SELECT 1 FROM projects);

-- Behavior parity guard: a project that HAD its own config row must not
-- also inherit the new global default (its extraction was exactly its
-- row's, not default+row). The hide — G3's own mechanism, no engine
-- special-casing — restores the single-source semantics per project.
INSERT INTO requirement_source_hides (project_id, source_id, hidden_at, hidden_by)
SELECT rc.project_id, 'reqsrc:global-default', rc.updated_at, 'system'
FROM requirement_config rc
WHERE EXISTS (SELECT 1 FROM requirement_sources WHERE id = 'reqsrc:global-default');

DROP TABLE requirement_config;

-- +goose Down
-- Recreate the 00014 config table and back-fill it from the project-plane
-- 'requirement' sources (best effort: projects without that named source
-- fall back to the documented absent-row default). Global sources and
-- hides do not survive the downgrade, and project sources named anything
-- OTHER than 'requirement' are LOST — the single-config model has no slot
-- for a second named source.
CREATE TABLE requirement_config (
    project_id   TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    label_name   TEXT NOT NULL DEFAULT 'requirement',
    link_type    TEXT NOT NULL DEFAULT 'requirement',
    key_pattern  TEXT NOT NULL DEFAULT '',
    url_template TEXT NOT NULL DEFAULT '',
    updated_at   BIGINT NOT NULL DEFAULT 0,
    updated_by   TEXT NOT NULL DEFAULT ''
);
INSERT INTO requirement_config
    (project_id, label_name, link_type, key_pattern, url_template, updated_at, updated_by)
SELECT project_id, label_name, link_type, key_pattern, url_template, updated_at, updated_by
FROM requirement_sources WHERE project_id <> '' AND name = 'requirement';
DROP TABLE requirement_source_hides;
DROP TABLE requirement_sources;
