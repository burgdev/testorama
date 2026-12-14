-- +goose NO TRANSACTION
-- +goose Up
-- 00059_js_detectors (openspec add-js-detector-runtime, Zone C — the
-- table) — the SQLite twin. Two NEW tables, no rebuild, no backfill:
--
--   js_detectors — the JS detector registry's rows. THE FOUR-PART KEY
--   (org_id, tier, owner_id, slug): org_id is ALWAYS the owning org,
--   tier names the lookup plane (org = js:g., space = js:s., project =
--   js:p.), owner_id names the entity holding the slug at that tier
--   (the org itself at the org tier — the CHECK pins owner_id = org_id
--   there; a space id; a project id). The key is unique only among
--   LIVE rows: the partial unique index WHERE deleted_at IS NULL is the
--   soft-delete ruling — deletion stamps deleted_at, the key is freed
--   at once, and a same-slug re-create mints a NEW row id (the host-
--   side domain tag embeds the row id, so the new row's facts can never
--   match the old rows' — the slug-reuse law, storage side). ids are
--   det_ + ULID (DET-<last7> is the reader form — the ULID display law;
--   the suffix index serves it, 00053's expression).
--
--   js_detector_generations — the immutable code generations: the
--   draft → active → retired trail that survives the detector's
--   deletion (detector_id REFERENCES js_detectors ON DELETE RESTRICT —
--   NO cascade: a detector with history cannot be hard-deleted while
--   its generations exist; the trail is the audit record of who drafted,
--   activated and retired what when). Code generations are IMMUTABLE:
--   the trigger below refuses any UPDATE naming a content column
--   (detector_id, org_id, code, code_hash, created_by, created_at) —
--   a changed script is a NEW draft row, never an edit (the spec's
--   "the activated generation row is never edited"). Only the lifecycle
--   columns (state, activated_at/by, retired_at/by, acl_recheck_json)
--   ever transition, and the CHECK ties each state to its stamps. At
--   most ONE active generation per detector (the partial unique index):
--   asyncFactGen learns codeGen from THE active row.
--
-- THE DANCE IS THE 00057 LAW, ONE BLOCK: both tables, their indexes
-- and the trigger commit atomically or not at all. The 00058 per-block
-- shape does not fit here — generations DEPEND on detectors, so a
-- crash between two blocks would leave a half-surface (detectors
-- without generations: every resolver read would 500), and the re-run
-- would die on the first block's CREATE (the 00057 review's fix 6
-- finding). One BEGIN IMMEDIATE block makes EVERY crash point converge:
-- SQLite DDL is transactional, the rollback restores the pre-migration
-- shape whole (no table, no trigger, no index left behind), and goose
-- re-runs the file from its top. NO TRANSACTION keeps the file's own
-- BEGIN IMMEDIATE load-bearing (goose's wrapper would be a plain BEGIN
-- — and BEGIN IMMEDIATE takes the write lock up front, under
-- busy_timeout, the locked-517 discipline in db.go's header).

BEGIN IMMEDIATE;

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
-- created_at is refused whoever writes it (the sqlc surface, hand SQL,
-- a psql session). A changed script is a NEW draft row.
-- +goose StatementBegin
CREATE TRIGGER trg_js_detector_generations_immutable
BEFORE UPDATE OF id, detector_id, org_id, code, code_hash, created_by, created_at
ON js_detector_generations
BEGIN
    SELECT RAISE(ABORT, 'js_detector_generations rows are immutable: id, detector_id, org_id, code, code_hash, created_by and created_at never change (a new draft mints a new row; only the lifecycle columns transition)');
END;
-- +goose StatementEnd

-- +goose StatementBegin
-- THE DELETE GUARD (the review's advisory 2): immutability must hold
-- under ANY writer — a hand-written DELETE (or SQLite's INSERT OR
-- REPLACE, which is a delete+insert) could still remove or replace a
-- generation. The trail is append-only: rows are never deleted, only
-- superseded by a new draft. (The detector's own soft delete keeps
-- its trail — ON DELETE RESTRICT covers the hard delete of the parent.)
CREATE TRIGGER trg_js_detector_generations_no_delete
BEFORE DELETE ON js_detector_generations
BEGIN
    SELECT RAISE(ABORT, 'js_detector_generations rows are never deleted (the audit trail is append-only; supersede with a new draft)');
END;
-- +goose StatementEnd

COMMIT;

-- +goose Down
-- Both tables drop whole (the house rule: the down ships and is
-- tested). The generations go first — the child — then the detectors;
-- the trigger rides its table's drop but is named for symmetry. ONE
-- block again: a crash mid-down restores the full surface and the
-- re-run converges. Nothing is preserved: author-written scripts are
-- the authoring surface's to re-create; the fingerprint tables are not
-- touched (00058's columns already answer, the composite rides the
-- existing fp_gen).

BEGIN IMMEDIATE;
DROP TRIGGER IF EXISTS trg_js_detector_generations_no_delete;
DROP TRIGGER IF EXISTS trg_js_detector_generations_immutable;
DROP TABLE IF EXISTS js_detector_generations;
DROP TABLE IF EXISTS js_detectors;
COMMIT;
