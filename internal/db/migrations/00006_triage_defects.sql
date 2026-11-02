-- +goose Up
-- Triage/defects change (openspec add-triage-defects): fingerprint columns
-- on defects, per-result defect occurrences, the triage queue's suggestion
-- rows, defect-driven mute bookkeeping, and the outbox-consumer cursor.
--
-- The base defects/triage/mutes tables are 00002 (spec 12 schema via 09);
-- this migration only ADDS the columns/tables the matching engine needs.
--
-- Mute lift semantics: lifting a mute DELETES the row (the query layer's
-- `muted` case-view expression reads mutes by case_id + until only — zero
-- coupling with this package; lift history lives in the triage action log
-- and audit rows).

ALTER TABLE defects ADD COLUMN fingerprint TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN message TEXT NOT NULL DEFAULT '';
ALTER TABLE defects ADD COLUMN fixed_at BIGINT;
ALTER TABLE defects ADD COLUMN verified_at BIGINT;
ALTER TABLE defects ADD COLUMN occurrences BIGINT NOT NULL DEFAULT 0;
ALTER TABLE defects ADD COLUMN last_occurrence_at BIGINT;
CREATE INDEX ix_defects_fingerprint ON defects(project_id, fingerprint);

-- One row per failed/broken result attached to a defect (attach-on-ingest
-- or at suggestion confirm). (defect_id, result_id) makes attachment
-- idempotent — the consumer may reprocess events after a restart.
CREATE TABLE defect_occurrences (
    defect_id  TEXT NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    result_id  TEXT NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    project_id TEXT NOT NULL,
    case_id    TEXT NOT NULL,
    testrun_id  TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (defect_id, result_id)
);
CREATE INDEX ix_occurrences_case ON defect_occurrences(case_id);

-- Triage queue entries. kind=fingerprint: a recurring failure signature
-- awaiting human confirm (aggregated per fingerprint while open).
-- kind=scope: a scope-based defect link suggestion for a specific case
-- (never auto-attached — spec 12 matching order step 2, suggest only).
CREATE TABLE triage_suggestions (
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
    updated_at     BIGINT NOT NULL
);
-- One open fingerprint suggestion per (project, fingerprint): recurring
-- failures aggregate into the same queue entry instead of flooding it.
CREATE UNIQUE INDEX uq_suggestions_open_fp
    ON triage_suggestions(project_id, fingerprint)
    WHERE kind = 'fingerprint' AND state = 'open';
-- One open scope suggestion per (project, defect, case).
CREATE UNIQUE INDEX uq_suggestions_open_scope
    ON triage_suggestions(project_id, defect_id, case_id)
    WHERE kind = 'scope' AND state = 'open';
CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind);
-- Idempotent occurrence counting under double-consume: a replayed event
-- carries the SAME result id, so the upsert's conditional UPDATE skips it;
-- distinct results (new uploads) still increment.
ALTER TABLE triage_suggestions ADD COLUMN last_result_id TEXT NOT NULL DEFAULT '';

-- Defect-driven mutes: which defect a mute belongs to (lift on fixed),
-- and who created it. Lifting deletes the row (see header comment).
ALTER TABLE mutes ADD COLUMN defect_id TEXT NOT NULL DEFAULT '';
ALTER TABLE mutes ADD COLUMN created_by TEXT NOT NULL DEFAULT '';
CREATE INDEX ix_mutes_case ON mutes(project_id, case_id);
CREATE INDEX ix_mutes_defect ON mutes(defect_id);
-- One defect-driven mute per (case, defect): the insert uses
-- ON CONFLICT DO NOTHING, so even a dual-consumer race replaying the same
-- event cannot mint duplicates. Manual mutes (defect_id = '') sit outside
-- the index — several manual mutes on one case stay legal.
CREATE UNIQUE INDEX uq_mutes_case_defect ON mutes(case_id, defect_id) WHERE defect_id <> '';

-- Rebuild the 00002 triage action log: its defect_id/result_id columns are
-- NOT NULL DEFAULT '' WITH foreign keys — writing the empty sentinel
-- violates the FK, so no action row could ever be written without both
-- refs. The rebuild makes them NULLable (NULL passes the FK; '' never
-- occurs) — same columns, same semantics for non-empty refs.
CREATE TABLE triage_actions (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    defect_id  TEXT REFERENCES defects(id) ON DELETE CASCADE,
    result_id  TEXT REFERENCES test_results(id) ON DELETE CASCADE,
    actor      TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);
INSERT INTO triage_actions (id, project_id, defect_id, result_id, actor, note, created_at)
SELECT id, project_id, NULLIF(defect_id, ''), NULLIF(result_id, ''), actor, note, created_at FROM triage;
DROP TABLE triage;
ALTER TABLE triage_actions RENAME TO triage;

-- Outbox-consumer cursor (single row): the last event_outbox id the
-- triage matcher processed. At-least-once semantics — attachment and
-- suggestion upserts are idempotent, so a replay after a crash is safe.
CREATE TABLE triage_consumer (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    last_event_id TEXT NOT NULL DEFAULT '',
    updated_at    BIGINT NOT NULL
);
INSERT INTO triage_consumer (id, last_event_id, updated_at) VALUES (1, '', 0);

-- +goose Down
ALTER TABLE triage RENAME TO triage_actions;
CREATE TABLE triage (
    id         TEXT PRIMARY KEY,
    project_id TEXT NOT NULL,
    defect_id  TEXT NOT NULL DEFAULT '' REFERENCES defects(id) ON DELETE CASCADE,
    result_id  TEXT NOT NULL DEFAULT '' REFERENCES test_results(id) ON DELETE CASCADE,
    actor      TEXT NOT NULL DEFAULT '',
    note       TEXT NOT NULL DEFAULT '',
    created_at BIGINT NOT NULL
);
INSERT INTO triage SELECT id, project_id, COALESCE(defect_id, ''), COALESCE(result_id, ''), actor, note, created_at FROM triage_actions;
DROP TABLE triage_actions;
DROP INDEX uq_mutes_case_defect;
DROP INDEX ix_mutes_defect;
DROP INDEX ix_mutes_case;
ALTER TABLE mutes DROP COLUMN created_by;
ALTER TABLE mutes DROP COLUMN defect_id;
DROP INDEX ix_suggestions_state;
DROP INDEX uq_suggestions_open_scope;
DROP INDEX uq_suggestions_open_fp;
DROP TABLE triage_suggestions;
DROP TABLE defect_occurrences;
DROP INDEX ix_defects_fingerprint;
ALTER TABLE defects DROP COLUMN last_occurrence_at;
ALTER TABLE defects DROP COLUMN occurrences;
ALTER TABLE defects DROP COLUMN verified_at;
ALTER TABLE defects DROP COLUMN fixed_at;
ALTER TABLE defects DROP COLUMN message;
ALTER TABLE defects DROP COLUMN fingerprint;
DROP TABLE triage_consumer;
