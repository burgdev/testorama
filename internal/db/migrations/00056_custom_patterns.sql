-- +goose Up
-- Custom patterns + typed occurrence links (openspec add-custom-patterns,
-- the owner's model 2026-11-23: "I think there should be a custom pattern
-- defect model. If i change a signatures pattern it is added there with
-- ref to signature (optional). User can decide for auto merge, then the
-- signature ref is needed. If any custom patter matches on incoming thes
-- this is used and has higher prio than the signature(s) ref.").
--
-- Two stores land here:
--
-- 1. custom_patterns — the tier-0 routing rules. One pattern = one row
--    (the OR rule: message OR trace — the defects.override_* column pair
--    could never express "either side"). A pattern is a FIRST-CLASS
--    ROUTING RULE that always points at a defect (target_defect_id), never
--    an identity itself; a standalone custom (NULL target) carries its
--    pattern-born defect's key in the defects fingerprint columns (fingerprint
--    = the pattern hash, fp_type message|trace) and the matcher resolves
--    it by that hash. The unused regex side stores '' (never NULL — NULLs
--    are distinct in both dialects' unique indexes, which would gut the
--    409 dedup); the unique ACTIVE (project, message_re, trace_re) makes
--    a duplicate create a 409 that points at the existing pattern.
--
-- 2. defect_occurrences.link_kind — match | manual | custom. Automatic
--    matching keeps choosing ONE match link per result (the partial
--    unique index below enforces it); a human may attach a second defect
--    by hand (manual — evidence, survives re-triage); a supplement-mode
--    custom writes its own custom-kind link beside the computed match.
--    The migration names the existing row that matches the frozen first-
--    match stamp (test_results.defect_id) the match — failing that, the
--    earliest created_at — and every other pre-existing row manual.

-- The tier-0 store.
CREATE TABLE custom_patterns (
    id          VARCHAR(30) PRIMARY KEY, -- cpt_ + ULID body (model.PrefixPattern)
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    -- the regex pair: either side may be empty (wildcard), never both
    -- (the table CHECK). Matching runs against the halfway forms
    -- (preNormalize) exactly like the retired defect override pair did.
    message_re  TEXT NOT NULL DEFAULT '',
    trace_re    TEXT NOT NULL DEFAULT '',
    -- the optional signature ref (the owner: "added there with ref to
    -- signature (optional)"). NULL = standalone: the pattern-born defect
    -- answers by its pattern-hash fingerprint instead.
    target_defect_id VARCHAR(30) REFERENCES defects(id) ON DELETE SET NULL,
    -- tier-0 order: priority (higher first), then created_at (earlier
    -- first) — the winning custom routes the failure.
    priority    INTEGER NOT NULL DEFAULT 0,
    -- replace = today's override semantics (the computed match is
    -- suppressed); supplement = BOTH (the computed match stays on the
    -- computed defect, a custom-kind link lands on the target). Only
    -- meaningful WITH a ref.
    mode        TEXT NOT NULL DEFAULT 'replace'
                CHECK (mode IN ('replace', 'supplement')),
    -- the 2x2: with a ref, auto_merge on = attach directly, off =
    -- suggestions on the target (the confirm gate). Standalone customs
    -- always attach directly (the pattern-born defect IS the signature);
    -- the API rejects an explicit autoMerge without a ref (400).
    auto_merge  INTEGER NOT NULL DEFAULT 1,
    -- observability (fix 11): how many results this pattern routed
    -- (bumped on a freshly written link/attach, idempotent under replay)
    -- and when it last did.
    match_count     BIGINT NOT NULL DEFAULT 0,
    last_matched_at BIGINT,
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    active      INTEGER NOT NULL DEFAULT 1,
    CHECK (message_re <> '' OR trace_re <> '')
);
-- the dedup law (fix 8): one ACTIVE pattern per (project, pair) on the
-- ''-filled columns; a duplicate create is a 409 naming the existing row.
CREATE UNIQUE INDEX uq_custom_patterns_pair
    ON custom_patterns(project_id, message_re, trace_re) WHERE active = 1;
CREATE INDEX ix_custom_patterns_project
    ON custom_patterns(project_id, active, priority);
-- the ULID display law (00053): suffix search serves CPT-XXXXXXX lookups.
CREATE INDEX ix_custom_patterns_suffix
    ON custom_patterns(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));

-- The typed occurrence links (fixes 3-4: the multi-defect write rule).
ALTER TABLE defect_occurrences ADD COLUMN link_kind TEXT NOT NULL DEFAULT 'manual'
    CHECK (link_kind IN ('match', 'manual', 'custom'));

-- The existing-rows rule (fix 4): the row whose defect equals the frozen
-- first-match stamp becomes the match...
UPDATE defect_occurrences SET link_kind = 'match'
 WHERE defect_id = (SELECT r.defect_id FROM test_results r
                     WHERE r.id = defect_occurrences.result_id AND r.defect_id <> '');
-- ...failing that, the earliest created_at row per result (deterministic
-- tie-break on defect_id); every other pre-existing row stays manual.
UPDATE defect_occurrences SET link_kind = 'match'
 WHERE NOT EXISTS (SELECT 1 FROM defect_occurrences m
                    WHERE m.result_id = defect_occurrences.result_id AND m.link_kind = 'match')
   AND NOT EXISTS (SELECT 1 FROM defect_occurrences e
                    WHERE e.result_id = defect_occurrences.result_id
                      AND (e.created_at < defect_occurrences.created_at
                           OR (e.created_at = defect_occurrences.created_at
                               AND e.defect_id < defect_occurrences.defect_id)));

-- At most ONE match link per result, enforced (automatic matching keeps
-- choosing one; manual/custom links coexist freely).
CREATE UNIQUE INDEX uq_occurrences_match
    ON defect_occurrences(result_id) WHERE link_kind = 'match';
-- Occurrence recounts read match rows only (manual/custom links are
-- evidence, not occurrences): the per-defect match-count probe.
CREATE INDEX ix_occurrences_defect_match
    ON defect_occurrences(defect_id) WHERE link_kind = 'match';

-- +goose Down
DROP INDEX IF EXISTS ix_occurrences_defect_match;
DROP INDEX IF EXISTS uq_occurrences_match;
-- SQLite cannot DROP COLUMN before 3.35 portable across our floor, and
-- the kind column is query-shape load-bearing for every binary at this
-- version: the honest Down is the table rebuild, which the base files'
-- DownTo(0) chain already covers (dropping defect_occurrences whole).
ALTER TABLE defect_occurrences DROP COLUMN link_kind;
DROP INDEX IF EXISTS ix_custom_patterns_suffix;
DROP INDEX IF EXISTS ix_custom_patterns_project;
DROP INDEX IF EXISTS uq_custom_patterns_pair;
DROP TABLE custom_patterns;
