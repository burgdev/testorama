-- Plugin rule queries (openspec add-plugin-supplied-rules, Zone D: the
-- table). The js_detectors.sql shape: `?` placeholders, portable SQL
-- (SQLite + Postgres); callers wrap the pool in dbqueries.Rebind so
-- Postgres sees $n.
--
-- ASCII ONLY in this file's comments (sqlc v1.30.0 pins its rewrites
-- by BYTE offset over a RUNE-counted parse: one multi-byte character
-- in a comment shifts every `SELECT *` expansion after it and the
-- output is corrupted SQL -- the house em dash is spelled `--` here
-- on purpose). Nor an EMPTY-STRING LITERAL (two single quotes) in a
-- comment line: v1.30.0 rewrites it into a typographic quote in the
-- emitted Go (probed on this file's first generation); comments say
-- "empty" instead.
--
-- THE SURFACE IS THE LAW (design R-R1, R-R3, R-R6, R-R10, section 4.2):
--
--   * plugin_rule_optins -- the project admin's switch (R-R6): the
--     first write, the read, the listing, the upsert. NO ROW means OFF.
--
--   * custom_patterns -- a plugin's proposal is BORN inactive (R-R1):
--     lifecycle 'proposed', active 0, and standalone by construction
--     (R-R3: target NULL, supplement, flag 0 -- literals, never a
--     parameter, so the wire's refused fields cannot reach a row
--     through this file either). Every lifecycle write is a
--     compare-and-set (execrows: 1 = moved, 0 = the state had moved
--     on) that names its from-state in the WHERE and spells the fenced
--     columns literally. The merge and the re-merge run only after
--     the pair probe and the void probe passed (R-R8's gates -- the
--     caller's, the same transaction). Pinned by db.TestPluginRulesSurface
--     together with the migration's cross-column CHECK (the ENGINE leg).

-- --- plugin_rule_optins: the switch --------------------------------------

-- name: CreatePluginRuleOptin :exec
-- tenancy: project predicate -- the switch's first write (no row, then
-- this); the PK (project_id, plugin_id) refuses a second first write
INSERT INTO plugin_rule_optins (project_id, org_id, plugin_id, auto_merge, set_by, set_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetPluginRuleOptin :one
-- tenancy: project predicate -- the section's read of one plugin's
-- switch; no row = OFF (the caller reads sql.ErrNoRows as off)
SELECT * FROM plugin_rule_optins
WHERE project_id = ? AND plugin_id = ?;

-- name: LockPluginRuleOptin :execrows
-- tenancy: project predicate -- THE BOOKING'S SERIALIZATION POINT (R-R6,
-- R-R8; the code review of record, item 3): a portable no-op UPDATE of
-- the project's opt-in row, the booking's FIRST statement. On Postgres
-- it takes the row lock the flip's upsert (SetPluginRuleOptin) then
-- waits on, so a flip never commits beside a booking in flight: an OFF
-- sees every row the booking merged under ON and revokes it. SQLite's
-- single writer serializes the two anyway. 0 rows = no opt-in row (OFF
-- by absence): nothing to lock, nothing to merge.
UPDATE plugin_rule_optins SET auto_merge = auto_merge
WHERE project_id = ? AND plugin_id = ?;

-- name: ListPluginRuleOptins :many
-- tenancy: project predicate -- the section's switch block, per plugin
SELECT * FROM plugin_rule_optins
WHERE project_id = ?
ORDER BY plugin_id;

-- name: SetPluginRuleOptin :execrows
-- tenancy: project predicate -- THE FLIP (either way): the upsert
-- writes the row and stamps who flipped it and when; the ON answer and
-- the audit row are the caller's (R-R6)
INSERT INTO plugin_rule_optins (project_id, org_id, plugin_id, auto_merge, set_by, set_at)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT (project_id, plugin_id) DO UPDATE SET
    org_id = excluded.org_id,
    auto_merge = excluded.auto_merge,
    set_by = excluded.set_by,
    set_at = excluded.set_at;

-- --- custom_patterns: the proposal and its reads -------------------------

-- name: InsertPluginRuleProposal :exec
-- tenancy: project predicate -- THE PROPOSAL is born INACTIVE and
-- STANDALONE (R-R1, R-R3): lifecycle 'proposed' and active 0 by the
-- literal, target NULL / supplement / flag 0 by the literal (never a
-- parameter), priority 0 (R-R9: no priority on the wire). The author
-- is the plugin (created_by = proposed_by, the caller passes both).
INSERT INTO custom_patterns (id, org_id, project_id, message_re, trace_re,
                             target_defect_id, priority, mode, auto_merge,
                             created_by, created_at, updated_at, active,
                             proposed_by, rule_key, content_hash, lifecycle,
                             accepted_by, revoked_by, revoked_kind)
VALUES (?, ?, ?, ?, ?, NULL, 0, 'supplement', 0, ?, ?, ?, 0, ?, ?, ?, 'proposed', '', '', '');

-- name: GetPluginRuleByIdentity :one
-- tenancy: project predicate -- THE IDENTITY PROBE (R-R1, R-R8): the
-- partial unique index answers it; absent = a new proposal, present =
-- its lifecycle decides (merge, re-merge or the tombstone no-op)
SELECT * FROM custom_patterns
WHERE project_id = ? AND proposed_by = ? AND rule_key = ? AND content_hash = ?;

-- name: ListPluginRuleSiblings :many
-- tenancy: project predicate -- the key's OTHER live contents (R-R8
-- gate c, R-R10: the supersede's read), oldest first; the supersede
-- statement below is its write
SELECT * FROM custom_patterns
WHERE project_id = ? AND proposed_by = ? AND rule_key = ? AND content_hash <> ?
  AND lifecycle IN ('proposed', 'auto_merged')
ORDER BY created_at, id;

-- name: CountPluginRuleLiveRows :one
-- tenancy: project predicate -- THE CAP (R-R8): live-or-waiting rows
-- per plugin per project (proposed, auto_merged, accepted); a rule
-- beyond the cap is counted by the caller and never written
SELECT COUNT(*) FROM custom_patterns
WHERE project_id = ? AND proposed_by = ? AND lifecycle IN ('proposed', 'auto_merged', 'accepted');

-- --- the lifecycle transitions: compare-and-sets ---------------------------

-- name: MergePluginRule :execrows
-- tenancy: project predicate -- proposed -> auto_merged (R-R4, R-R6):
-- the fenced cell by the literal (target NULL, supplement, flag 0),
-- active 1, the opt-in's admin as accepted_by. Compare-and-set on the
-- proposed state. Run only after the pair probe and the void probe
-- passed (R-R8's gates, the caller's).
UPDATE custom_patterns
SET lifecycle = 'auto_merged', active = 1,
    target_defect_id = NULL, mode = 'supplement', auto_merge = 0,
    accepted_by = ?, accepted_at = ?
WHERE project_id = ? AND id = ? AND lifecycle = 'proposed';

-- name: RemergeRevokedPluginRule :execrows
-- tenancy: project predicate -- revoked BY THE SWITCH -> auto_merged
-- (R-R6's re-proposal: an optin_off row the plugin still proposes is
-- merged again when the switch is ON). The same literals, the
-- revoked_* stamps cleared. A superseded or human-revoked row is a
-- tombstone and never matches (revoked_kind names the from-state).
UPDATE custom_patterns
SET lifecycle = 'auto_merged', active = 1,
    target_defect_id = NULL, mode = 'supplement', auto_merge = 0,
    accepted_by = ?, accepted_at = ?,
    revoked_by = '', revoked_at = NULL, revoked_kind = ''
WHERE project_id = ? AND id = ? AND lifecycle = 'revoked' AND revoked_kind = 'optin_off';

-- name: AcceptPluginRule :execrows
-- tenancy: project predicate -- proposed or auto_merged -> accepted
-- (R-R10: ACCEPT IS AUTHORSHIP): the human becomes created_by AND
-- accepted_by. The verbs' accept, the edit's adoption and the
-- hand-written path's adoption (R-R10). NOTE (REVIEW ROUND 2, A8): the
-- cross-column CHECK constrains an accept whose body gives a target or
-- 'replace' -- this statement leaves auto_merged FIRST, so the body's
-- target/mode write lands after it (or in the caller's same
-- statement) and the engine accepts the write.
UPDATE custom_patterns
SET lifecycle = 'accepted', active = 1,
    created_by = ?, accepted_by = ?, accepted_at = ?
WHERE project_id = ? AND id = ? AND lifecycle IN ('proposed', 'auto_merged');

-- name: AcceptPluginRuleShaped :execrows
-- tenancy: project predicate -- the verbs' accept and the edit's
-- adoption (R-R10: ACCEPT IS AUTHORSHIP): proposed or auto_merged ->
-- accepted WITH the body's final shape in ONE statement (the code
-- review of record, item 2: the final pair is written no later than the
-- activation; REVIEW ROUND 2, A8 allows one statement). The human
-- becomes created_by AND accepted_by; active, the pair, the target, the
-- priority, the mode and the flag are the caller's resolved final shape
-- (the create path's law, run once for both paths). The cross-column
-- CHECK passes on the RESULT row: it is accepted, no longer
-- auto_merged. active is the body's (item 1: an adoption honours a
-- false). Compare-and-set on the from-states. The re-point's adoption
-- keeps the bare AcceptPluginRule (the CAS alone; the re-point's own
-- UPDATE fills the target after it, REVIEW ROUND 1, FIX 4).
UPDATE custom_patterns
SET lifecycle = 'accepted', active = ?, created_by = ?, accepted_by = ?, accepted_at = ?,
    message_re = ?, trace_re = ?, target_defect_id = ?, priority = ?, mode = ?, auto_merge = ?, updated_at = ?
WHERE project_id = ? AND id = ? AND lifecycle IN ('proposed', 'auto_merged');

-- name: RevokePluginRule :execrows
-- tenancy: project predicate -- a HUMAN's revoke (R-R10): any
-- plugin-origin live-or-waiting lifecycle -> revoked, inactive, the
-- kind by the parameter ('human'). Compare-and-set on the lifecycles:
-- an authored row and a second revoke read 0. The release of the
-- row's open suggestions is the caller's, the same transaction.
UPDATE custom_patterns
SET lifecycle = 'revoked', active = 0,
    revoked_by = ?, revoked_at = ?, revoked_kind = ?
WHERE project_id = ? AND id = ? AND lifecycle IN ('proposed', 'accepted', 'auto_merged');

-- name: RevokeMergedPluginRulesByPlugin :execrows
-- tenancy: project predicate -- THE SWITCH OFF (R-R6): every
-- auto_merged row of the plugin in the project -> revoked,
-- optin_off, inactive, in ONE statement; accepted rows are NOT touched
-- (a human ratified each), proposed rows stay proposed (inert). The
-- release of their suggestions follows in the same transaction.
UPDATE custom_patterns
SET lifecycle = 'revoked', active = 0,
    revoked_by = ?, revoked_at = ?, revoked_kind = 'optin_off'
WHERE project_id = ? AND proposed_by = ? AND lifecycle = 'auto_merged';

-- name: SupersedePluginRuleSiblings :execrows
-- tenancy: project predicate -- ONE LIVE CONTENT PER KEY (R-R8 gate c,
-- R-R10; REVIEW ROUND 1, FIX 6): the key's other proposed or
-- auto_merged contents -> revoked, superseded, inactive. Run after
-- EVERY merge, re-merge and accept; the released suggestions of the
-- superseded rows are the caller's, the same transaction.
UPDATE custom_patterns
SET lifecycle = 'revoked', active = 0,
    revoked_by = ?, revoked_at = ?, revoked_kind = 'superseded'
WHERE project_id = ? AND proposed_by = ? AND rule_key = ? AND content_hash <> ?
  AND lifecycle IN ('proposed', 'auto_merged');

-- name: ReleasePluginRuleSuggestions :execrows
-- tenancy: project predicate -- THE RELEASE (R-R6's law; REVIEW ROUND
-- 1, FIX 3; REVIEW ROUND 2, item 1: a RELEASE, never a dismiss): every
-- OPEN fingerprint suggestion of the project that the customs pass
-- minted (proposed_by = 'custom') for one of the given defects STAYS
-- open and loses its candidate -- defect_id NULL, proposed_by and
-- confidence empty -- the shape of a candidate-less miss-tier mint. The
-- next failure of the shape answers the row as it answers a native
-- miss (a computed attach resolves it, a candidate refills it, a
-- candidate-less miss bumps it). A dismissed row is never matched
-- (state = 'open'): the sticky dismiss would silence every shape the
-- rule saw, for good. Called by the switch's OFF, the human revoke and
-- the supersede. An empty defect list matches nothing (IN (NULL)).
-- The slice element is a *string because the column is nullable and
-- the pilot config emits pointers for null types.
UPDATE triage_suggestions
SET defect_id = NULL, proposed_by = '', confidence = ''
WHERE project_id = ? AND kind = 'fingerprint' AND state = 'open'
  AND proposed_by = 'custom'
  AND defect_id IN (sqlc.slice('defect_ids'));
