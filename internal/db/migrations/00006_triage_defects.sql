-- +goose Up
-- Triage/defects change (openspec add-triage-defects): the matching
-- engine's storage — per-result defect occurrences, the triage queue's
-- suggestion rows, and the outbox-consumer cursor.
--
-- ALPHA FRESH-SCHEMA POLICY (owner ruling, add-orgs-tenancy): final shape
-- from day one — the later transformation ladders are folded in and their
-- files deleted:
--   add-triage-signature-ux — triage_suggestions confidence + signature
--                             (the defects columns live in 00002)
--   add-resolution-policies — the suggestion table REBUILD (kind='verify',
--                             nullable case/result refs, anchor_at) is
--                             simply the CREATE shape here; the old
--                             rebuild dance dies with the fresh-schema
--                             policy.
-- The base defects/triage/mutes tables are 00002; org_id stamped.

-- One row per failed/broken result attached to a defect (attach-on-ingest
-- or at suggestion confirm). (defect_id, result_id) makes attachment
-- idempotent — the consumer may reprocess events after a restart.
CREATE TABLE defect_occurrences (
    defect_id  VARCHAR(30) NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    case_id    TEXT NOT NULL,
    testrun_id VARCHAR(30) NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (defect_id, result_id)
);
CREATE INDEX ix_occurrences_case ON defect_occurrences(case_id);
-- Verdict probes (internal/ingest/verdict.go): knownFailLinkExists hits
-- this by result_id on EVERY batch commit — without the index the EXISTS
-- probe scans per failing result.
CREATE INDEX ix_occurrences_result ON defect_occurrences(result_id);

-- Triage queue entries. kind=fingerprint: a recurring failure signature
-- awaiting human confirm (aggregated per fingerprint while open).
-- kind=scope: a scope-based defect link suggestion for a specific case
-- (never auto-attached — spec 12 matching order step 2, suggest only).
-- kind=verify: a fixed defect whose withinDays bound passed WITHOUT N
-- consecutive evidence runs — it stays fixed-unverified and surfaces for a
-- human decision (never silently flips). Verify rows carry no case/result;
-- anchor_at pins the fixed_at they were minted for: a dismissed row never
-- re-mints while the defect stays fixed on that anchor; a re-fix (new
-- anchor) may surface again.
CREATE TABLE triage_suggestions (
    id             TEXT PRIMARY KEY,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    project_id     TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('fingerprint', 'scope', 'verify')),
    fingerprint    TEXT NOT NULL DEFAULT '',
    defect_id      VARCHAR(30) REFERENCES defects(id) ON DELETE CASCADE,
    case_id        TEXT REFERENCES test_cases(id) ON DELETE CASCADE,
    result_id      VARCHAR(30) REFERENCES test_results(id) ON DELETE CASCADE,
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
    last_result_id VARCHAR(30) NOT NULL DEFAULT '', -- idempotent occurrence counting
    confidence     TEXT NOT NULL DEFAULT '',        -- match-confidence tier
    signature      TEXT NOT NULL DEFAULT '',        -- normalized signature JSON
    anchor_at      BIGINT NOT NULL DEFAULT 0       -- verify rows: the fixed_at anchor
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
-- One OPEN verify surfacing per defect.
CREATE UNIQUE INDEX uq_suggestions_open_verify
    ON triage_suggestions(project_id, defect_id)
    WHERE kind = 'verify' AND state = 'open';
CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind);

-- Outbox-consumer cursor (single row): the last event_outbox id the
-- triage matcher processed. At-least-once semantics — attachment and
-- suggestion upserts are idempotent, so a replay after a crash is safe.
CREATE TABLE triage_consumer (
    id            INTEGER PRIMARY KEY CHECK (id = 1),
    org_id        VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                  REFERENCES orgs(id),
    last_event_id TEXT NOT NULL DEFAULT '',
    updated_at    BIGINT NOT NULL
);
INSERT INTO triage_consumer (id, last_event_id, updated_at) VALUES (1, '', 0);

-- +goose Down
DROP TABLE triage_consumer;
DROP TABLE triage_suggestions;
DROP TABLE defect_occurrences;
