-- 00058_async_detector_substrate, Postgres twin (openspec
-- add-async-detector-substrate): the re-key, the parks table, and the
-- match_source CHECK relaxation — see the .sqlite.sql twin for the full
-- reasoning (the VERSION ruling: old generations retained, never
-- replace-danced; the legacy backfill IS the column DEFAULT). The
-- Postgres shape: guarded ADD COLUMNs (this file also runs on fresh
-- installs where 00051 already created the table), the PK constraint
-- swap, the index rebuilds — all in goose's default transaction (a
-- crash mid-flight rolls back whole; the re-run converges).
--
-- The CHECK constraint name is PINNED: defects_match_source_check (the
-- name Postgres itself gave 00002's inline CHECK; DROP IF EXISTS +
-- ADD under the same name keeps hand-healed and fresh databases
-- convergent).

-- +goose Up

-- --- A. result_fingerprints: the versioned re-key ----------------------
ALTER TABLE result_fingerprints ADD COLUMN IF NOT EXISTS detector_id TEXT NOT NULL DEFAULT '';
ALTER TABLE result_fingerprints ADD COLUMN IF NOT EXISTS fp_gen TEXT NOT NULL DEFAULT '';
ALTER TABLE result_fingerprints DROP CONSTRAINT IF EXISTS result_fingerprints_pkey;
ALTER TABLE result_fingerprints
    ADD PRIMARY KEY (result_id, fp_type, detector_id, fp_gen);
DROP INDEX IF EXISTS ix_result_fp;
CREATE INDEX ix_result_fp
    ON result_fingerprints(project_id, fp_type, detector_id, fp_gen, hash);

-- --- B. result_fp_parks: the async park window's state ------------------
CREATE TABLE IF NOT EXISTS result_fp_parks (
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    fp_type    TEXT NOT NULL,              -- the wanted async primary (plugin:/js:)
    detector_id TEXT NOT NULL DEFAULT '',  -- the producer waited on ('' when none resolved)
    fp_gen     TEXT NOT NULL DEFAULT '',   -- the generation the park wants ('' = current)
    cause      TEXT NOT NULL,              -- producer_down | timeout | no_fact_yet
    attempts   INTEGER NOT NULL DEFAULT 0, -- completed re-enqueues that did not resolve
    parked_at  BIGINT NOT NULL,            -- the FIRST park (never refreshed — insert-only)
    next_attempt_at BIGINT NOT NULL,       -- the sweep's due time (Δ = max(park/4, 5min))
    resolved_at BIGINT,                    -- NULL = parked (the compare-and-set guard)
    outcome    TEXT NOT NULL DEFAULT '',   -- '' | attached | fallback | negative | expired
    PRIMARY KEY (result_id, fp_type)
);
DROP INDEX IF EXISTS ix_result_fp_parks_sweep;
CREATE INDEX ix_result_fp_parks_sweep ON result_fp_parks(resolved_at, next_attempt_at);

-- --- C. defects: the fallback match_source + the widened message index --
ALTER TABLE defects DROP CONSTRAINT IF EXISTS defects_match_source_check;
ALTER TABLE defects
    ADD CONSTRAINT defects_match_source_check
    CHECK (match_source IN ('computed', 'override', 'fallback'));
DROP INDEX IF EXISTS ix_defects_message_key;
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source IN ('computed', 'fallback');

-- +goose Down
-- Versioned rows cannot survive the old PK — deleted first; the parks
-- table drops whole; fallback-born defects degrade to 'computed' (they
-- are computed-shaped by every read-side rule) so the pinned CHECK
-- narrows back, and the message-key index narrows with it.
DELETE FROM result_fingerprints WHERE detector_id <> '' OR fp_gen <> '';
ALTER TABLE result_fingerprints DROP CONSTRAINT IF EXISTS result_fingerprints_pkey;
ALTER TABLE result_fingerprints
    ADD PRIMARY KEY (result_id, fp_type);
DROP INDEX IF EXISTS ix_result_fp;
CREATE INDEX ix_result_fp ON result_fingerprints(project_id, fp_type, hash);

DROP TABLE IF EXISTS result_fp_parks;

UPDATE defects SET match_source = 'computed' WHERE match_source = 'fallback';
ALTER TABLE defects DROP CONSTRAINT IF EXISTS defects_match_source_check;
ALTER TABLE defects
    ADD CONSTRAINT defects_match_source_check
    CHECK (match_source IN ('computed', 'override'));
DROP INDEX IF EXISTS ix_defects_message_key;
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source = 'computed';
