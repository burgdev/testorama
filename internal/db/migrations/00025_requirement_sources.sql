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

-- Milestone source rules (add-analytics-foundations): the SAME plane
-- pattern as requirement_sources — project_id='' is the global base list,
-- per-project rows are adds, milestone_source_hides hide globals — walked
-- global-first then project by (position, name, id). A rule names one RUN
-- property key (labels are result-level and rejected at the service
-- layer), an optional regex (group 1 names the milestone when groups
-- exist, else the whole match — requirement_sources.key_pattern
-- semantics), and an optional name_template over the group vars
-- ({g0} = whole match, {g1..} = groups; '' = the extracted name). The
-- effective default when NO row exists anywhere is the code-level rule
-- (model.DefaultMilestoneSourceRule): property key 'milestone', whole
-- value — seeded in code, never as a row (the requirement-sources law).
CREATE TABLE milestone_sources (
    id            TEXT PRIMARY KEY,
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                  REFERENCES orgs(id),
    project_id    TEXT NOT NULL DEFAULT '',   -- '' = the global plane
    name          TEXT NOT NULL,              -- unique within its plane
    property_key  TEXT NOT NULL DEFAULT 'milestone',
    key_pattern   TEXT NOT NULL DEFAULT '',   -- regex; g1 if groups else whole match ('' = whole value)
    name_template TEXT NOT NULL DEFAULT '',   -- '' = the extracted name; else {g0}/{g1..} template
    kind          TEXT NOT NULL DEFAULT 'milestone'
                  CHECK (kind IN ('milestone', 'iteration')),
    enabled       INTEGER NOT NULL DEFAULT 1,
    position      INTEGER NOT NULL DEFAULT 0,
    created_at    BIGINT NOT NULL DEFAULT 0,
    updated_at    BIGINT NOT NULL DEFAULT 0,
    updated_by    TEXT NOT NULL DEFAULT '',
    UNIQUE (project_id, name)
);
CREATE INDEX ix_milestone_sources_plane ON milestone_sources(project_id, position, name);

-- Per-project hides of GLOBAL milestone rules (the G3 mirror).
CREATE TABLE milestone_source_hides (
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source_id  TEXT NOT NULL REFERENCES milestone_sources(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    hidden_at BIGINT NOT NULL DEFAULT 0,
    hidden_by TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, source_id)
);

-- +goose Down
DROP TABLE milestone_source_hides;
DROP TABLE milestone_sources;
DROP TABLE requirement_source_hides;
DROP TABLE requirement_sources;
