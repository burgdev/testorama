-- JS detector queries (openspec add-js-detector-runtime, Zone C: the
-- table). Written for the sqlc pilot: `?` placeholders, portable SQL
-- (SQLite + Postgres); callers wrap the pool in dbqueries.Rebind so
-- Postgres sees $n.
--
-- ASCII ONLY in this file's comments (sqlc v1.30.0 pins its rewrites
-- by BYTE offset over a RUNE-counted parse: one multi-byte character
-- in a comment shifts every `SELECT *` expansion after it and the
-- output is corrupted SQL -- the house em dash is spelled `--` here on
-- purpose; keys.sql/settings.sql predate the finding).
--
-- THE SURFACE IS THE LAW (specs/plugins "The detectors table and
-- immutable code generations"):
--
--   * js_detectors -- the authoring surface: create, read (by id, by the
--     four-part key, by the DET- suffix, per org / per owner plane),
--     meta update, SOFT delete. There is no hard DELETE: a same-slug
--     re-create mints a new row id, the old row's generations stay as
--     the audit trail, and the key frees the moment deleted_at stamps.
--
--   * js_detector_generations -- INSERT and READ only, plus the THREE
--     lifecycle transitions (activate, retire-the-active, abandon-a-
--     draft), each a compare-and-set on the row's current state
--     (execrows: 1 = transitioned, 0 = the state had moved on). Each
--     transition names ONLY lifecycle columns. NO query edits a
--     generation's content (code, code_hash, detector_id, org_id,
--     created_by, created_at) and none deletes a generation: the
--     storage trigger (00059) refuses the former whoever writes it,
--     and this file never even tries -- a changed script is a NEW
--     draft row. Pinned by db.TestJSDetectorGenerationsSurfaceIsImmutable.

-- --- js_detectors: the registry rows ------------------------------------

-- name: CreateJSDetector :exec
-- tenancy: org predicate -- the row is born under its OWNING org (org_id
-- is in the INSERT column list; the (tier, owner_id) pair is the
-- authoring lane's resolved scope, the key's uniqueness is the partial
-- unique index)
INSERT INTO js_detectors (id, org_id, tier, owner_id, slug, name, description,
                          config_schema, created_by, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetJSDetector :one
-- tenancy: org predicate -- the authoring/reader read of one LIVE row
SELECT * FROM js_detectors
WHERE org_id = ? AND id = ? AND deleted_at IS NULL;

-- name: GetJSDetectorByKey :one
-- tenancy: org predicate -- THE RESOLVER's probe: the result's chain
-- (project -> org, space, project) plus the name's tier pick the plane;
-- (org, tier, owner, slug) -> the live row, whose id is the detector_id
-- threaded through facts, parks and the breaker key
SELECT * FROM js_detectors
WHERE org_id = ? AND tier = ? AND owner_id = ? AND slug = ? AND deleted_at IS NULL;

-- name: GetJSDetectorBySuffix :one
-- tenancy: org predicate -- the ULID display law's reader probe:
-- DET-XXXXXXX resolves to the live row whose id ends in those 7 chars
-- (00053's expression, verbatim so the suffix index answers; the
-- generated param reads iD -- sqlc names it after the column, it IS
-- the 7-char suffix)
SELECT * FROM js_detectors
WHERE org_id = ? AND UPPER(SUBSTR(id, LENGTH(id) - 6, 7)) = ? AND deleted_at IS NULL;

-- name: ListJSDetectors :many
-- tenancy: org predicate -- the authoring listing, every tier the org owns
SELECT * FROM js_detectors
WHERE org_id = ? AND deleted_at IS NULL
ORDER BY tier, owner_id, slug;

-- name: ListJSDetectorsByOwner :many
-- tenancy: org predicate -- one owner plane's listing (a space's
-- detectors, a project's, the org's own)
SELECT * FROM js_detectors
WHERE org_id = ? AND tier = ? AND owner_id = ? AND deleted_at IS NULL
ORDER BY slug;

-- name: UpdateJSDetectorMeta :execrows
-- tenancy: org predicate -- the meta form's save (name, description,
-- config schema); the slug and the tier/owner are NOT editable (the
-- key is the identity) and a soft-deleted row never edits (execrows 0)
UPDATE js_detectors
SET name = ?, description = ?, config_schema = ?, updated_at = ?
WHERE org_id = ? AND id = ? AND deleted_at IS NULL;

-- name: SoftDeleteJSDetector :execrows
-- tenancy: org predicate -- THE SOFT DELETE: the stamp frees the key
-- (the partial unique index); the generations stay whole (the audit
-- trail). Compare-and-set on deleted_at: a second delete is a no-op
UPDATE js_detectors
SET deleted_at = ?, updated_at = ?
WHERE org_id = ? AND id = ? AND deleted_at IS NULL;

-- --- js_detector_generations: the immutable trail ------------------------

-- name: CreateJSDetectorGeneration :exec
-- tenancy: org predicate -- a DRAFT is born (state's DEFAULT): the only
-- write of a generation's content, and it is an INSERT
INSERT INTO js_detector_generations (id, org_id, detector_id, code, code_hash,
                                     created_by, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetJSDetectorGeneration :one
-- tenancy: org predicate -- one generation row by id (the editor's read)
SELECT * FROM js_detector_generations
WHERE org_id = ? AND id = ?;

-- name: GetActiveJSDetectorGeneration :one
-- tenancy: org predicate -- THE RESOLVER's generation read: codeGen
-- comes from the ACTIVE row (never the draft); the partial unique
-- index guarantees at most one
SELECT * FROM js_detector_generations
WHERE org_id = ? AND detector_id = ? AND state = 'active';

-- name: ListJSDetectorGenerations :many
-- tenancy: org predicate -- the trail, oldest first
SELECT * FROM js_detector_generations
WHERE org_id = ? AND detector_id = ?
ORDER BY created_at, id;

-- name: ActivateJSDetectorGeneration :execrows
-- tenancy: org predicate -- THE ACTIVATION: draft -> active, a
-- compare-and-set on the draft state (execrows 0 = never a draft, or
-- already moved on). Carries the activation's authorship re-check
-- record. Names ONLY lifecycle columns (the immutability law).
UPDATE js_detector_generations
SET state = 'active', activated_at = ?, activated_by = ?, acl_recheck_json = ?
WHERE org_id = ? AND id = ? AND state = 'draft';

-- name: RetireActiveJSDetectorGeneration :execrows
-- tenancy: org predicate -- the activation flow's first step (in the
-- SAME transaction as ActivateJSDetectorGeneration: retire whatever is
-- active, then activate the draft -- never two actives), and the
-- soft-delete flow's companion (the deleted detector's active
-- generation retires with it). Compare-and-set on the active state.
-- Names ONLY lifecycle columns.
UPDATE js_detector_generations
SET state = 'retired', retired_at = ?, retired_by = ?
WHERE org_id = ? AND detector_id = ? AND state = 'active';

-- name: AbandonJSDetectorDraft :execrows
-- tenancy: org predicate -- the abandon path: draft -> retired with no
-- activation stamp (the CHECK's retired-from-draft arm). Compare-and-
-- set on the draft state. Names ONLY lifecycle columns.
UPDATE js_detector_generations
SET state = 'retired', retired_at = ?, retired_by = ?
WHERE org_id = ? AND id = ? AND state = 'draft';
