-- +goose Up
-- Requirements traceability sources v2 (openspec add-settings-ux, G1-G4):
-- the named, multi-entry sources[] table with two planes: project_id=''
-- rows are the GLOBAL base list, per-project rows are the project's own
-- adds. A per-project hide table lets a project hide a global source
-- without ever modifying it (hide + add only). Default-empty: fresh
-- installs seed NOTHING (a new project extracts nothing until a source
-- exists).
--
-- (Fresh-schema policy: the pre-tenancy single-config requirement_config
-- table and its upgrade INSERT..SELECT never exist; the fresh-install law
-- is the only behavior.)
--
-- Portability rules (architecture §3.1): BIGINT unix-ms, INTEGER 0/1
-- booleans. The global plane rides project_id='' (NOT NULL + UNIQUE
-- (project_id, name) then enforces name uniqueness per plane on BOTH
-- dialects — NULLs are distinct in a plain UNIQUE and would let two
-- global sources share a name); project existence is a service-layer
-- check.
CREATE TABLE requirement_sources (
    id           TEXT PRIMARY KEY,
    org_id       VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                 REFERENCES orgs(id),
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
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    hidden_at BIGINT NOT NULL DEFAULT 0,
    hidden_by TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, source_id)
);

-- +goose Down
DROP TABLE requirement_source_hides;
DROP TABLE requirement_sources;
