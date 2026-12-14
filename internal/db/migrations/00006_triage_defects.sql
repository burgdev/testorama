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
-- awaiting human confirm (aggregated per fingerprint while LIVE: open or
-- dismissed, openspec fix-suggestion-lifecycle: a dismissed row BUMPS
-- silently on a new failure instead of re-minting, so the queue keeps one
-- row per shape under human control).
-- kind=scope: a scope-based defect link suggestion for a specific case
-- (never auto-attached — spec 12 matching order step 2, suggest only).
-- kind=verify: a fixed defect whose withinDays bound passed WITHOUT N
-- consecutive evidence runs — it stays fixed-unverified and surfaces for a
-- human decision (never silently flips). Verify rows carry no case/result;
-- anchor_at pins the fixed_at they were minted for: a dismissed row never
-- re-mints while the defect stays fixed on that anchor; a re-fix (new
-- anchor) may surface again.
-- kind=category (openspec add-categories-import): an imported Allure
-- category — the NAME as title, the regexes as the persisted DRAFT pair;
-- the confirm is the create branch (the defect is BORN match_source
-- override with the draft). Idempotence rides its OWN index (below):
-- the config identity (project, name, pattern pair) over ALL states —
-- re-imports and confirmed rows never re-mint.
-- The lifecycle columns (fix-suggestion-lifecycle): state 'absorbed' is
-- the TOMBSTONE (a recompute fold or absorb ends a row, it is never
-- deleted: its id, deep links and triage.suggestion_id activity rows keep
-- pointing at a real row, absorbed_into redirects to the survivor);
-- resolution names HOW a terminal row ended; title/draft_* are the
-- editable pre-confirm surface (the PATCH verb); pinned sorts the queue
-- first; dismissed_until/dismissed_seen carry the sticky dismiss (a NULL
-- until is indefinite: only a human reopen, or a failure arriving past a
-- set until date, flips the row back to open); dismissed_run_id is the
-- this-run hide (the row stays open, hidden from exactly that run's
-- scoped feed); split_from_defect is the lineage pointer a pattern
-- NARROWING mint carries (continuity for the legitimate re-entry without
-- rewriting history).
CREATE TABLE triage_suggestions (
    id             VARCHAR(30) PRIMARY KEY, -- sug_ + 26-char ULID body (model.PrefixSuggestion)
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    project_id     TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    kind           TEXT NOT NULL CHECK (kind IN ('fingerprint', 'scope', 'verify', 'category')),
    fingerprint    TEXT NOT NULL DEFAULT '',
    defect_id      VARCHAR(30) REFERENCES defects(id) ON DELETE CASCADE,
    case_id        TEXT REFERENCES test_cases(id) ON DELETE CASCADE,
    result_id      VARCHAR(30) REFERENCES test_results(id) ON DELETE CASCADE,
    category       TEXT NOT NULL DEFAULT 'product'
                   CHECK (category IN ('product', 'test', 'env', 'known')),
    state          TEXT NOT NULL DEFAULT 'open'
                   CHECK (state IN ('open', 'dismissed', 'confirmed', 'absorbed')),
    resolution     TEXT NOT NULL DEFAULT ''
                   CHECK (resolution IN ('', 'confirm', 'confirm-into', 'merge-candidate',
                                         'pattern-absorb', 'recompute-absorb', 'recompute-fold',
                                         'retriage', 'dismiss')),
    absorbed_into  VARCHAR(30),              -- tombstone redirect: the surviving sug_ id (recompute folds)
    title          TEXT NOT NULL DEFAULT '', -- '' = derived from the sample message head, never a bare hash
    draft_message_re TEXT NOT NULL DEFAULT '',
    draft_trace_re   TEXT NOT NULL DEFAULT '',
    draft_by       TEXT NOT NULL DEFAULT '',
    draft_at       BIGINT,
    note           TEXT NOT NULL DEFAULT '',
    pinned         INTEGER NOT NULL DEFAULT 0, -- 0/1; pinned rows sort first in the queue
    dismissed_until BIGINT,                   -- NULL + dismissed = until a human reopens it
    dismissed_seen  BIGINT NOT NULL DEFAULT 0, -- occurrences counted while dismissed (the silent bump)
    dismissed_run_id VARCHAR(30) NOT NULL DEFAULT '', -- the this-run hide: hidden from exactly this run's feed
    split_from_defect VARCHAR(30) REFERENCES defects(id) ON DELETE SET NULL, -- a narrowing mint's lineage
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
    fp_type        TEXT NOT NULL DEFAULT 'top',     -- the fingerprint TYPE the stored hash speaks (add-fingerprint-types)
    anchor_at      BIGINT NOT NULL DEFAULT 0       -- verify rows: the fixed_at anchor
);
-- ONE LIVE ROW per (project, fingerprint TYPE, hash) (fix-suggestion-
-- lifecycle + add-fingerprint-types): dismissed rows STAY in the index,
-- so a new failure of the shape bumps the dismissed row (occurrences++,
-- dismissed_seen++, last_seen) instead of minting a fresh one: the sticky
-- dismiss. Confirmed/absorbed rows are terminal and leave the index; a
-- shape whose row went terminal can only re-enter through the alias tier
-- or as a legitimately new triage question (a narrowed pattern's mint
-- carries split_from_defect). The type rides the key (the typed world):
-- the same shape under another type is ANOTHER triage question, never a
-- bump of the row a human dismissed under the old type.
CREATE UNIQUE INDEX uq_suggestions_live_fp
    ON triage_suggestions(project_id, fp_type, fingerprint)
    WHERE kind = 'fingerprint' AND state IN ('open', 'dismissed');
-- One open scope suggestion per (project, defect, case).
CREATE UNIQUE INDEX uq_suggestions_open_scope
    ON triage_suggestions(project_id, defect_id, case_id)
    WHERE kind = 'scope' AND state = 'open';
-- One OPEN verify surfacing per defect.
CREATE UNIQUE INDEX uq_suggestions_open_verify
    ON triage_suggestions(project_id, defect_id)
    WHERE kind = 'verify' AND state = 'open';
-- ONE ROW per imported category across ALL states (openspec
-- add-categories-import): the config identity — project + category name
-- + the pattern pair — is idempotent forever. Unlike the fingerprint
-- index (terminal rows leave; a shape may legitimately re-enter), a
-- confirmed category is DONE: the pattern lives on the born defect and
-- re-importing the same file must stay silent. A config EDIT (new name
-- or pattern) is a different key and mints its own row.
CREATE UNIQUE INDEX uq_suggestions_category
    ON triage_suggestions(project_id, title, draft_message_re, draft_trace_re)
    WHERE kind = 'category';
CREATE INDEX ix_suggestions_state ON triage_suggestions(project_id, state, kind);
-- The pinned-first queue order (fix-suggestion-lifecycle): pinned DESC
-- beside last_seen so the PATCH verb's pin surfaces rows a human marked
-- important without a second read.
CREATE INDEX ix_suggestions_queue ON triage_suggestions(project_id, pinned DESC, last_seen_at DESC);

-- Fingerprint registry (fix-suggestion-lifecycle, the owner's model: "a
-- fingerprint DB, always the same base on our algorithms, then a defect
-- can have many fingerprints (initially one, but I can merge, then the
-- other defect is deleted, and the other has two ..) This way I could
-- also split again later"; TYPED by add-fingerprint-types: "fingerprint
-- and type (or category or so) field (both together are unique)"): a
-- human-or-machine assertion that a SHAPE (a fingerprint of one TYPE)
-- belongs to a defect, written by confirm-into, the message-tier merge,
-- defect merges and — the flip law's core (X7) — EVERY member gain
-- (attach): each claim row covers ONE stored type's hash of the shape,
-- so a project whose matching type flips finds the claims already
-- written. Matching tier 1b reads it AFTER overrides (an explicit regex
-- still wins) and BEFORE the defect's own computed fingerprint (an alias
-- is the newer human statement). One owner per (project, fp_type,
-- fingerprint): the latest assertion wins (ON CONFLICT DO UPDATE),
-- audited; the Signature tab lists a defect's claims with a remove verb
-- (the split). seed_result_id is the recompute anchor: the typed seeding
-- pass re-derives every stored type's hash from this result, so claims
-- never orphan on a knob flip.
CREATE TABLE defect_fingerprint_aliases (
    project_id     TEXT NOT NULL,
    fp_type        TEXT NOT NULL DEFAULT 'top',
    fingerprint    TEXT NOT NULL,
    defect_id      VARCHAR(30) NOT NULL REFERENCES defects(id) ON DELETE CASCADE,
    org_id         VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                   REFERENCES orgs(id),
    source         TEXT NOT NULL CHECK (source IN ('confirm-into', 'merge-candidate', 'defect-merge', 'attach')),
    created_by     TEXT NOT NULL DEFAULT '',
    created_at     BIGINT NOT NULL,
    seed_result_id VARCHAR(30),
    PRIMARY KEY (project_id, fp_type, fingerprint)
);
CREATE INDEX ix_fp_alias_defect ON defect_fingerprint_aliases(defect_id);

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
DROP TABLE defect_fingerprint_aliases;
DROP TABLE triage_consumer;
DROP TABLE triage_suggestions;
DROP TABLE defect_occurrences;
