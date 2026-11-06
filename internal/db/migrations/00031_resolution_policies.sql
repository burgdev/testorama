-- +goose Up
-- Resolution policies (openspec add-resolution-policies): evidence-based
-- defect verification as a layered rule — global > space (future) >
-- project > per-defect override.
--
-- Storage:
--   * global plane  — settings row "triage.resolution" (JSON policy)
--   * project plane — project_settings key "resolution_policy" (JSON)
--   * per-defect    — defects.verify_override (JSON, '' = none)
--
-- verify_exempt (0/1): a HUMAN re-open pinned this defect — automation
-- never auto-verifies it this lifetime (the standing law; cleared when a
-- human verifies or voids it).
ALTER TABLE defects ADD COLUMN verify_override TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN verify_exempt INTEGER NOT NULL DEFAULT 0;

-- The triage queue gains kind='verify': a fixed defect whose withinDays
-- bound passed WITHOUT N consecutive evidence runs — it stays
-- fixed-unverified and surfaces for a human decision (never silently
-- flips). Verify rows carry no case/result (NULLable now — the ''-
-- sentinel would violate the FK, the 00006 lesson), and anchor_at pins
-- the fixed_at they were minted for: a dismissed row never re-mints
-- while the defect stays fixed on that anchor; a re-fix (new anchor)
-- may surface again.
CREATE TABLE triage_suggestions_rebuild (
    id             TEXT PRIMARY KEY,
    project_id     TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('fingerprint', 'scope', 'verify')),
    fingerprint    TEXT NOT NULL DEFAULT '',
    defect_id      TEXT REFERENCES defects(id) ON DELETE CASCADE,
    case_id        TEXT REFERENCES test_cases(id) ON DELETE CASCADE,
    result_id      TEXT REFERENCES test_results(id) ON DELETE CASCADE,
    category       TEXT NOT NULL DEFAULT 'product'
                   CHECK (category IN ('product', 'test', 'env', 'known')),
    state          TEXT NOT NULL DEFAULT 'open'
                   CHECK (state IN ('open', 'confirmed', 'dismissed')),
    sample_status  TEXT NOT NULL DEFAULT '',
    sample_message TEXT NOT NULL DEFAULT '',
    sample_trace   TEXT NOT NULL DEFAULT '',
    occurrences    BIGINT NOT NULL DEFAULT 1,
    first_seen_at  BIGINT NOT NULL,
    last_seen_at   BIGINT NOT NULL,
    resolved_at    BIGINT,
    resolved_by    TEXT NOT NULL DEFAULT '',
    updated_at     BIGINT NOT NULL,
    last_result_id TEXT NOT NULL DEFAULT '',
    confidence     TEXT NOT NULL DEFAULT '',
    signature      TEXT NOT NULL DEFAULT '',
    anchor_at      BIGINT NOT NULL DEFAULT 0
);
INSERT INTO triage_suggestions_rebuild (
    id, project_id, kind, fingerprint, defect_id, case_id, result_id,
    category, state, sample_status, sample_message, sample_trace,
    occurrences, first_seen_at, last_seen_at, resolved_at, resolved_by,
    updated_at, last_result_id, confidence, signature, anchor_at)
SELECT id, project_id, kind, fingerprint, defect_id, case_id, result_id,
       category, state, sample_status, sample_message, sample_trace,
       occurrences, first_seen_at, last_seen_at, resolved_at, resolved_by,
       updated_at, last_result_id, confidence, signature, 0
FROM triage_suggestions;
DROP TABLE triage_suggestions;
ALTER TABLE triage_suggestions_rebuild RENAME TO triage_suggestions;

CREATE UNIQUE INDEX uq_suggestions_open_fp
    ON triage_suggestions(project_id, fingerprint)
    WHERE kind = 'fingerprint' AND state = 'open';
CREATE UNIQUE INDEX uq_suggestions_open_scope
    ON triage_suggestions(project_id, defect_id, case_id)
    WHERE kind = 'scope' AND state = 'open';
-- One OPEN verify surfacing per defect.
CREATE UNIQUE INDEX uq_suggestions_open_verify
    ON triage_suggestions(project_id, defect_id)
    WHERE kind = 'verify' AND state = 'open';
CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind);

-- +goose Down
DROP INDEX ix_suggestions_state;
DROP INDEX uq_suggestions_open_verify;
DROP INDEX uq_suggestions_open_scope;
DROP INDEX uq_suggestions_open_fp;
CREATE TABLE triage_suggestions_v31 (
    id             TEXT PRIMARY KEY,
    project_id     TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('fingerprint', 'scope')),
    fingerprint    TEXT NOT NULL DEFAULT '',
    defect_id      TEXT REFERENCES defects(id) ON DELETE CASCADE,
    case_id        TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    result_id      TEXT NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    category       TEXT NOT NULL DEFAULT 'product'
                   CHECK (category IN ('product', 'test', 'env', 'known')),
    state          TEXT NOT NULL DEFAULT 'open'
                   CHECK (state IN ('open', 'confirmed', 'dismissed')),
    sample_status  TEXT NOT NULL DEFAULT '',
    sample_message TEXT NOT NULL DEFAULT '',
    sample_trace   TEXT NOT NULL DEFAULT '',
    occurrences    BIGINT NOT NULL DEFAULT 1,
    first_seen_at  BIGINT NOT NULL,
    last_seen_at   BIGINT NOT NULL,
    resolved_at    BIGINT,
    resolved_by    TEXT NOT NULL DEFAULT '',
    updated_at     BIGINT NOT NULL,
    last_result_id TEXT NOT NULL DEFAULT '',
    confidence     TEXT NOT NULL DEFAULT '',
    signature      TEXT NOT NULL DEFAULT ''
);
INSERT INTO triage_suggestions_v31 (
    id, project_id, kind, fingerprint, defect_id, case_id, result_id,
    category, state, sample_status, sample_message, sample_trace,
    occurrences, first_seen_at, last_seen_at, resolved_at, resolved_by,
    updated_at, last_result_id, confidence, signature)
SELECT id, project_id, kind, fingerprint, defect_id, case_id, result_id,
       category, state, sample_status, sample_message, sample_trace,
       occurrences, first_seen_at, last_seen_at, resolved_at, resolved_by,
       updated_at, last_result_id, confidence, signature
FROM triage_suggestions
WHERE kind <> 'verify';
DROP TABLE triage_suggestions;
ALTER TABLE triage_suggestions_v31 RENAME TO triage_suggestions;
CREATE UNIQUE INDEX uq_suggestions_open_fp
    ON triage_suggestions(project_id, fingerprint)
    WHERE kind = 'fingerprint' AND state = 'open';
CREATE UNIQUE INDEX uq_suggestions_open_scope
    ON triage_suggestions(project_id, defect_id, case_id)
    WHERE kind = 'scope' AND state = 'open';
CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind);
ALTER TABLE defects DROP COLUMN verify_exempt;
ALTER TABLE defects DROP COLUMN verify_override;
