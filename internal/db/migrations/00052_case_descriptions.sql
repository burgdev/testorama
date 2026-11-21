-- +goose Up
-- Case descriptions, tagged revisions, label promotion (openspec
-- add-case-descriptions-versions): the storage seam.
--
-- THE DESCRIPTION: test_cases carries the case-level markdown
-- description synced from the case's LAST result (newest by RESULT
-- time, never ingest order) while UNEDITED. The sync is change-only by
-- construction: description_hash is the sha256 of the stored value, so
-- an unchanged description costs ZERO writes on the hot ingest path
-- (the millions bar — re-ingests and description-less batches write
-- nothing). description_pinned is the manual-edit pin (a human edit
-- sets it; later results stop overwriting; "reset to latest" clears
-- it). description_source_at is the result time the stored value was
-- synced from — the late-old-run guard: a result older than (or equal
-- to) the stored source never overwrites, whatever its ingest order.
--
-- THE LABELS: labels_json is the case-level promoted label set (the
-- label_kinds.use_case flag curates which kinds promote; the sync
-- writes only when the promoted set changes — labels_hash guards it
-- exactly like description_hash). Stored as a JSON array of
-- {name,value} pairs (kind asc, value asc — deterministic), the same
-- aggregate-style projection case_aggregates.durations_json uses.
--
-- THE REVISIONS: one row per MANUAL edit (kind description|labels|pin
-- — synced changes append no revision; that ruling is BLOCKED on the
-- owner, and the hook stays clean for it). number is the per-case
-- increment (plain auto-increment by default); tag captures the
-- version label's current value when the cases.version_label setting
-- is configured (label:<kind> | property:<key> — qualified, because
-- versions usually live in run properties). The tag NEVER replaces
-- the increment. Activity reads the ONE changelog timeline: every
-- revision writes its audit_log row (target case:<id>) carrying the
-- revision id/number/tag, so the existing changelog read renders the
-- timeline without a second endpoint.

ALTER TABLE test_cases ADD COLUMN description TEXT NOT NULL DEFAULT '';
ALTER TABLE test_cases ADD COLUMN description_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE test_cases ADD COLUMN description_pinned INTEGER NOT NULL DEFAULT 0;
ALTER TABLE test_cases ADD COLUMN description_source_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE test_cases ADD COLUMN labels_json TEXT NOT NULL DEFAULT '';
ALTER TABLE test_cases ADD COLUMN description_labels_hash TEXT NOT NULL DEFAULT '';

-- Label-kind registry: the use_case flag promotes a kind's values from
-- the case's latest result to case-level labels (label chips). NO
-- parallel settings list — the registry IS the curation surface (the
-- five stable Allure kinds default on in the code-level registry;
-- stored rows override). Default 0: drafts discovered at ingest never
-- promote on their own. Materialized 'default'-status rows of the five
-- stable kinds inherit the code default so a pre-existing operator
-- edit does not silently turn promotion off.
ALTER TABLE label_kinds ADD COLUMN use_case INTEGER NOT NULL DEFAULT 0;
UPDATE label_kinds SET use_case = 1
 WHERE kind IN ('severity', 'epic', 'feature', 'story', 'owner') AND status = 'default';

CREATE TABLE case_revisions (
    id         TEXT PRIMARY KEY, -- crev_ + 32 hex (the entity-prefix law)
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    case_id    TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    number     INTEGER NOT NULL, -- per-case increment, 1-based
    kind       TEXT NOT NULL CHECK (kind IN ('description', 'labels', 'pin')),
    tag        TEXT NOT NULL DEFAULT '', -- version label value at edit time ('' = untagged)
    author     TEXT NOT NULL DEFAULT '',
    value      TEXT NOT NULL DEFAULT '', -- the new value (bounded by the writer)
    created_at BIGINT NOT NULL,
    UNIQUE (case_id, number)
);
CREATE INDEX ix_case_revisions_case ON case_revisions(case_id, number);

-- Per-result effective descriptions, SPARSE: a row exists only for a
-- result that actually carried one (the common report has none — the
-- hot plane test_results stays untouched). result_rid is the integer
-- join key (storage v2); ON DELETE CASCADE keeps retention sweeps
-- honest. The case-level "reset to latest" and the case view's
-- per-result description read from here; the ingest sync itself works
-- from the in-memory batch (zero extra reads on the hot path).
CREATE TABLE result_descriptions (
    result_rid  BIGINT NOT NULL REFERENCES test_results(rid) ON DELETE CASCADE,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    testrun_id  VARCHAR(30) NOT NULL,
    case_id     TEXT NOT NULL,
    description TEXT NOT NULL,
    created_at  BIGINT NOT NULL,
    PRIMARY KEY (result_rid)
);
CREATE INDEX ix_result_desc_case ON result_descriptions(case_id);

-- +goose Down
DROP TABLE result_descriptions;
DROP TABLE case_revisions;
ALTER TABLE label_kinds DROP COLUMN use_case;
ALTER TABLE test_cases DROP COLUMN description_labels_hash;
ALTER TABLE test_cases DROP COLUMN labels_json;
ALTER TABLE test_cases DROP COLUMN description_source_at;
ALTER TABLE test_cases DROP COLUMN description_pinned;
ALTER TABLE test_cases DROP COLUMN description_hash;
ALTER TABLE test_cases DROP COLUMN description;
