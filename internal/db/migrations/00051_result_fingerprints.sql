-- +goose Up
-- Result fingerprint FACTS (openspec add-fingerprint-types, the owner's
-- model verbatim: "Maybe we should make it even more flexible, with
-- fingerprint and type (or category or so) field (both together are
-- unique) ... All of them are stored per failing test"): every FAILING
-- result carries N typed hash rows (result_id, fp_type, hash), seeded at
-- INGEST in the result's own transaction — one row per registered type,
-- the builtin four (top, bottom, case_top, case_bottom) always, plugin
-- types when the async consumer's plugin hook answers (never in the
-- ingest tx). The result's raw signature stays the source of truth;
-- these rows are the point-lookup form.
--
-- THE FLIP LAW, retired here: all types are ALWAYS stored, so the
-- project's matching-type setting selects among stored facts — a flip
-- changes matching only, never storage, and no backfill pass is owed.
--
-- The millions bar: rows exist for failed/broken results ONLY, N per
-- failure bounded by the registered types (four builtins + the
-- project's gated plugin types); passing rows never touch this table.
-- Retention rides the results: ON DELETE CASCADE reclaims the facts
-- with their result (the GC ladder — quota deletes, replace deletes,
-- the purge pass), so no facts-specific GC exists or is wanted.
CREATE TABLE result_fingerprints (
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    fp_type    TEXT NOT NULL,
    hash       TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (result_id, fp_type)
);
-- The reverse read: which results of a project carry a typed hash (the
-- alternate-anchor query, the claims-for-every-type seeding, the
-- related-by-raise-chain surface) — one indexed equality per
-- (project, fp_type, hash).
CREATE INDEX ix_result_fp ON result_fingerprints(project_id, fp_type, hash);

-- +goose Down
DROP TABLE result_fingerprints;
