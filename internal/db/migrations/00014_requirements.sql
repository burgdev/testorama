-- +goose Up
-- Requirements & traceability (openspec add-requirements-traceability,
-- slice 1 — DB + API; GUI later): per-project requirement entities,
-- case-level links with a source column (code | manual | import), the
-- per-project extraction config (settings plane), and the scan-notes log
-- of ignored non-matching values (recorded, never fatal).
--
-- Portability rules (architecture §3.1, same as 00005/00009): TEXT ids,
-- BIGINT unix-ms, INTEGER 0/1 booleans, TEXT JSON; DOUBLE PRECISION only
-- where a float must round-trip Go float64 on both dialects (none needed
-- here — coverage percentages are computed at read time from integer
-- counters).

CREATE TABLE requirements (
    id           TEXT PRIMARY KEY,
    project_id   TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    key          TEXT NOT NULL,           -- free-form: REQ-42 / S001 / PROJ-123
    title        TEXT NOT NULL DEFAULT '',
    description  TEXT NOT NULL DEFAULT '', -- markdown
    status       TEXT NOT NULL DEFAULT 'draft'
                 CHECK (status IN ('draft', 'active', 'deprecated')),
    source       TEXT NOT NULL DEFAULT 'manual'
                 CHECK (source IN ('manual', 'code', 'import')),
    external_url TEXT NOT NULL DEFAULT '', -- optional; code stubs fill it via the url template
    created_at  BIGINT NOT NULL,           -- unix ms
    updated_at  BIGINT NOT NULL,
    updated_by  TEXT NOT NULL DEFAULT '',
    UNIQUE (project_id, key)
);
CREATE INDEX ix_requirements_project ON requirements(project_id, status, key);

-- Case-level links. One row per (requirement, case, source): source is
-- WHO claims the coverage — a code link and a manual link on the same
-- pair are two independent claims, and code reconciliation only ever
-- touches source='code' rows (manual/import are never modified by it).
-- Coverage counts DISTINCT (requirement, case) across sources.
CREATE TABLE requirement_links (
    requirement_id TEXT NOT NULL REFERENCES requirements(id) ON DELETE CASCADE,
    case_id        TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    project_id     TEXT NOT NULL,
    source         TEXT NOT NULL CHECK (source IN ('code', 'manual', 'import')),
    created_at    BIGINT NOT NULL,        -- unix ms
    created_by    TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (requirement_id, case_id, source)
);
CREATE INDEX ix_requirement_links_case ON requirement_links(case_id);
CREATE INDEX ix_requirement_links_project ON requirement_links(project_id);

-- Per-project requirement extraction config (settings plane; absent row =
-- the documented defaults: label_name='requirement', link_type=
-- 'requirement', no pattern, no url template). label_name and link_type
-- are INDEPENDENT toggles — an empty value disables that source; both
-- empty = extraction off (existing source='code' links reconcile away).
CREATE TABLE requirement_config (
    project_id   TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    label_name   TEXT NOT NULL DEFAULT 'requirement', -- '' = label source off
    link_type    TEXT NOT NULL DEFAULT 'requirement', -- '' = link source off
    key_pattern  TEXT NOT NULL DEFAULT '',            -- regex; g1 if groups else whole match
    url_template TEXT NOT NULL DEFAULT '',            -- renders external_url; {g1..} = capture groups
    updated_at   BIGINT NOT NULL DEFAULT 0,
    updated_by   TEXT NOT NULL DEFAULT ''
);

-- Values seen at extraction that did NOT match the key pattern (or were
-- otherwise ignored): recorded for the operator, never fatal for the
-- batch. One row per (project, source-kind, value); last_result_id makes
-- re-ingesting the same result idempotent (the defect-occurrence
-- pattern — a replay of the same result does not re-count).
CREATE TABLE requirement_scan_notes (
    project_id    TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    source        TEXT NOT NULL CHECK (source IN ('label', 'link')),
    value         TEXT NOT NULL,
    occurrences  BIGINT NOT NULL DEFAULT 1,
    first_seen_at BIGINT NOT NULL,
    last_seen_at  BIGINT NOT NULL,
    last_result_id TEXT NOT NULL DEFAULT '',
    last_case_id   TEXT NOT NULL DEFAULT '',
    PRIMARY KEY (project_id, source, value)
);

-- +goose Down
DROP TABLE requirement_scan_notes;
DROP TABLE requirement_config;
DROP TABLE requirement_links;
DROP TABLE requirements;
