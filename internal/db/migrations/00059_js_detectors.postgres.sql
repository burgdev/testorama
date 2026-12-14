-- 00059_js_detectors, Postgres twin (openspec add-js-detector-runtime,
-- Zone C — the table): the JS detector registry's rows and their
-- immutable code generations — see the .sqlite.sql twin for the full
-- reasoning (the four-part key under a PARTIAL unique index: soft
-- delete frees the key, a same-slug re-create mints a NEW row id so
-- the host-side domain tag never matches the old rows' facts; the
-- generations trail survives the deletion, NO cascade; at most one
-- active generation per detector; content immutable by trigger).
--
-- The Postgres shape: plain CREATEs in goose's default transaction —
-- DDL is transactional here too, so a crash mid-flight rolls the whole
-- file back and the re-run converges (every crash point, the one-block
-- law the SQLite twin spells out). No IF NOT EXISTS guards on purpose:
-- the transaction already guarantees convergence, and a pre-existing
-- table of unknown shape must FAIL the migration loudly, never be
-- silently accepted.
--
-- The trigger needs a function (Postgres has no inline trigger bodies):
-- js_detector_generations_immutable(), dropped by name in the Down.

-- +goose Up

CREATE TABLE js_detectors (
    id          VARCHAR(30) PRIMARY KEY, -- det_ + ULID body (DET-<last7> display)
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    -- the lookup plane: js:g. → org, js:s. → space, js:p. → project
    tier        TEXT NOT NULL CHECK (tier IN ('org', 'space', 'project')),
    -- the entity holding the slug at that tier: the org's own id for
    -- tier org, a space id for space, a project id for project
    owner_id    TEXT NOT NULL,
    -- the type name's last segment (js:<g|s|p>.<slug>). No dots: one
    -- detector declares exactly ONE type (the vocabulary law — pinned
    -- here so a dotted slug can never fork one row into two types).
    slug        TEXT NOT NULL CHECK (slug <> '' AND slug NOT LIKE '%.%'),
    name        TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    -- the config JSON Schema, stored as text (authored as text)
    config_schema TEXT NOT NULL DEFAULT '',
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    -- soft delete: NULL = live; a stamp frees the four-part key (the
    -- partial unique index below) while the generations survive
    deleted_at  BIGINT,
    -- org_id is ALWAYS the owning org: at the org tier the owner IS it
    CHECK (tier <> 'org' OR owner_id = org_id)
);
-- THE KEY, live rows only: a second org's same slug is another key
-- (never a conflict); the same org's duplicate is refused; a
-- soft-deleted slug is reusable.
CREATE UNIQUE INDEX uq_js_detectors_key
    ON js_detectors(org_id, tier, owner_id, slug) WHERE deleted_at IS NULL;
-- the ULID display law's reader probe (DET-XXXXXXX → the row), 00053's
-- expression verbatim so the planner answers from the index.
CREATE INDEX ix_js_detectors_suffix
    ON js_detectors(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));

CREATE TABLE js_detector_generations (
    id          VARCHAR(30) PRIMARY KEY, -- dgn_ + ULID body (internal; DET- names detectors only)
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    -- NO cascade: the audit trail outlives the detector's (soft)
    -- deletion, and a detector with history refuses a hard delete
    detector_id VARCHAR(30) NOT NULL REFERENCES js_detectors(id) ON DELETE RESTRICT,
    -- the script. The portable backstop is a CHARACTER count; the
    -- byte-exact 64 KiB cap is the authoring API's (Zone D).
    code        TEXT NOT NULL CHECK (LENGTH(code) > 0 AND LENGTH(code) <= 65536),
    -- codeGen: the ACTIVE generation's code hash is the first segment
    -- of the composite fp_gen (c<codeGen>.e<engineVer>.g<marker>)
    code_hash   TEXT NOT NULL CHECK (code_hash <> ''),
    state       TEXT NOT NULL DEFAULT 'draft'
                CHECK (state IN ('draft', 'active', 'retired')),
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    -- the lifecycle stamps: NULL until the transition names them
    activated_at BIGINT,
    activated_by TEXT NOT NULL DEFAULT '',
    retired_at  BIGINT,
    retired_by  TEXT NOT NULL DEFAULT '',
    -- the ACTIVATION's authorship re-check record (the spec: the check
    -- is re-run at activation and the activation records it)
    acl_recheck_json TEXT NOT NULL DEFAULT '',
    -- each state carries exactly its own stamps: a draft has none, an
    -- active row its activation, a retired row its retirement (a
    -- retired-from-draft row never activated — the abandon path)
    CHECK (
        (state = 'draft'    AND activated_at IS NULL     AND retired_at IS NULL)
     OR (state = 'active'  AND activated_at IS NOT NULL AND retired_at IS NULL)
     OR (state = 'retired' AND retired_at IS NOT NULL)
    )
);
-- AT MOST ONE active generation per detector — the resolver's "the
-- active row" is a single row by construction.
CREATE UNIQUE INDEX uq_js_detector_generations_active
    ON js_detector_generations(detector_id) WHERE state = 'active';
-- the trail, oldest first
CREATE INDEX ix_js_detector_generations_detector
    ON js_detector_generations(detector_id, created_at);

-- THE IMMUTABILITY LAW, at the storage layer: a generation's content
-- never changes. BEFORE UPDATE OF fires when a listed column is NAMED
-- in the SET list — the lifecycle transitions (state, activated_at/by,
-- retired_at/by, acl_recheck_json) never name these, so they pass; an
-- edit of code, code_hash, detector_id, org_id, created_by or
-- created_at is refused whoever writes it. A changed script is a NEW
-- draft row. check_violation: the same class a CHECK would raise.
-- (StatementBegin/End: goose splits on `;` and the function body is
-- dollar-quoted — 00043's recipe.)
-- +goose StatementBegin
CREATE FUNCTION js_detector_generations_immutable() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'js_detector_generations rows are immutable: id, detector_id, org_id, code, code_hash, created_by and created_at never change (a new draft mints a new row; only the lifecycle columns transition)'
        USING ERRCODE = 'check_violation';
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_js_detector_generations_immutable
    BEFORE UPDATE OF id, detector_id, org_id, code, code_hash, created_by, created_at
    ON js_detector_generations
    FOR EACH ROW EXECUTE FUNCTION js_detector_generations_immutable();

-- THE DELETE GUARD (the .sqlite.sql twin's advisory-2 ruling): the
-- trail is append-only — rows are superseded by a new draft, never
-- deleted; holds under any writer.
-- +goose StatementBegin
CREATE FUNCTION js_detector_generations_no_delete() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'js_detector_generations rows are never deleted (the audit trail is append-only; supersede with a new draft)'
        USING ERRCODE = 'check_violation';
END;
$$ LANGUAGE plpgsql;
-- +goose StatementEnd
CREATE TRIGGER trg_js_detector_generations_no_delete
    BEFORE DELETE ON js_detector_generations
    FOR EACH ROW EXECUTE FUNCTION js_detector_generations_no_delete();

-- +goose Down
-- Both tables drop whole (the house rule). The trigger rides its
-- table's drop but is named first for symmetry; the function is
-- dropped BY NAME (a table drop never takes a function with it).
DROP TRIGGER IF EXISTS trg_js_detector_generations_no_delete ON js_detector_generations;
DROP FUNCTION IF EXISTS js_detector_generations_no_delete();
DROP TRIGGER IF EXISTS trg_js_detector_generations_immutable ON js_detector_generations;
DROP FUNCTION IF EXISTS js_detector_generations_immutable();
DROP TABLE IF EXISTS js_detector_generations;
DROP TABLE IF EXISTS js_detectors;
