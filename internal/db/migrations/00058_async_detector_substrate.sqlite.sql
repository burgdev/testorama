-- +goose NO TRANSACTION
-- +goose Up
-- 00058_async_detector_substrate (openspec add-async-detector-substrate)
-- — the SQLite twin. Three schema concerns, one slice, one ordering
-- point (00051 is closed history, never edited):
--
--   A. result_fingerprints re-key: detector_id + fp_gen (TEXT NOT
--      NULL DEFAULT '' — '' is gen-0/builtin; the LEGACY BACKFILL is
--      the DEFAULT itself, no data rewrite), the PK rebuilds to
--      (result_id, fp_type, detector_id, fp_gen) — the VERSION ruling:
--      old generations are RETAINED until the owning project's
--      recompute marker completes (reaped by the hourly marker-GC
--      family; until then nothing reaps — retention is the safe
--      default), never DELETE+INSERT replaced (a half-migrated
--      project would probe a MIX of old and new rows — the silent
--      over-split the flip law exists to prevent) — and the reverse
--      index rebuilds as (project_id, fp_type, detector_id, fp_gen,
--      hash) so a producer-name (slug) reuse can never match old
--      facts BY KEY (the host-side domain tag makes the HASHES
--      producer-namespaced too — belt to the suspenders).
--
--   B. result_fp_parks: the async park window's state (one row per
--      (result, wanted async primary); insert-only on conflict, so
--      parked_at stays the FIRST sighting; resolved_at is the CAS
--      guard the missing-facts sweep resolves under).
--
--   C. defects.match_source CHECK relaxes to ('computed','override',
--      'fallback'): a defect minted by the declared-builtin-fallback
--      tier is BORN 'fallback' (read-side: fallback-born defects are
--      computed-shaped for every identity rule; only 'override'
--      abandons the computed shape). The rebuild copies 00057's shape
--      (the CURRENT defects table — 00055's is two migrations stale)
--      changing only the CHECK line; ix_defects_message_key rebuilds
--      with the widened predicate (the partial index must serve the
--      widened IN ('computed','fallback') identity predicate).
--
-- The dance is 00055/00057's recipe (PRAGMA foreign_keys OFF outside,
-- BEGIN IMMEDIATE inside) with ONE transaction PER TABLE-REBUILD
-- concern: SQLite DDL is transactional, so a crash at ANY statement
-- rolls that block back whole and goose re-runs the file from its top
-- (the crash-resume story is the tx's own atomicity — the 00057 law;
-- the blocks are ordered so a re-run converges: parks CREATE is
-- IF-NOT-EXISTS-tolerant via its own DROP guard, and the two rebuilds
-- are self-contained copy dances).
--
-- NO TRANSACTION remains load-bearing: goose would otherwise wrap
-- this file in ITS transaction, and PRAGMA foreign_keys is a NO-OP
-- inside one — the rebuilds' DROPs would cascade-delete child rows
-- (defect_occurrences, defect_links, ...).

PRAGMA foreign_keys = OFF;

-- --- A. result_fingerprints: the versioned re-key ----------------------
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS result_fingerprints_new;
CREATE TABLE result_fingerprints_new (
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    fp_type    TEXT NOT NULL,
    -- the identity columns (add-async-detector-substrate): every fact
    -- row names its PRODUCER ('' = the builtin formulas, gen-0) and the
    -- GENERATION it speaks ('' until a bump exists). Probes spell the
    -- FULL identity; a slug reuse or a generation bump never matches
    -- another identity's rows.
    detector_id TEXT NOT NULL DEFAULT '',
    fp_gen     TEXT NOT NULL DEFAULT '',
    hash       TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (result_id, fp_type, detector_id, fp_gen)
);
-- The legacy backfill rides the column DEFAULTs ('', ''): existing
-- rows read gen-0/builtin, byte-for-byte, no UPDATE pass (stored facts
-- are never rewritten — the freeze law).
INSERT INTO result_fingerprints_new
    (result_id, org_id, project_id, fp_type, hash, created_at)
SELECT result_id, org_id, project_id, fp_type, hash, created_at
FROM result_fingerprints;
DROP TABLE result_fingerprints;
ALTER TABLE result_fingerprints_new RENAME TO result_fingerprints;
-- The reverse read, re-keyed: which results of a project carry a typed
-- hash under a FULL identity (project, fp_type, detector_id, fp_gen,
-- hash) — one indexed equality per producer-namespaced shape probe.
CREATE INDEX ix_result_fp ON result_fingerprints(project_id, fp_type, detector_id, fp_gen, hash);
COMMIT;

-- --- B. result_fp_parks: the async park window's state ------------------
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS result_fp_parks;
CREATE TABLE result_fp_parks (
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    fp_type    TEXT NOT NULL,              -- the wanted async primary (plugin:/js:)
    detector_id TEXT NOT NULL DEFAULT '',  -- the producer waited on ('' when none resolved)
    fp_gen     TEXT NOT NULL DEFAULT '',   -- the generation the park wants ('' = current)
    cause      TEXT NOT NULL,              -- producer_down | timeout | no_fact_yet
    attempts   INTEGER NOT NULL DEFAULT 0, -- completed re-enqueues that did not resolve (survives restarts)
    parked_at  BIGINT NOT NULL,            -- the FIRST park (never refreshed — insert-only)
    next_attempt_at BIGINT NOT NULL,       -- the sweep's due time (Δ = max(park/4, 5min))
    resolved_at BIGINT,                    -- NULL = parked (the compare-and-set guard)
    outcome    TEXT NOT NULL DEFAULT '',   -- '' | attached | fallback | negative | expired
    PRIMARY KEY (result_id, fp_type)
);
-- The sweep's scan: resolved_at IS NULL AND next_attempt_at <= now,
-- ordered by next_attempt_at, chunked (LIMIT 500) — the index carries
-- it. Retention rides results (ON DELETE CASCADE — the GC ladder; no
-- parks-specific GC beyond the 24h reap).
CREATE INDEX ix_result_fp_parks_sweep ON result_fp_parks(resolved_at, next_attempt_at);
COMMIT;

-- --- C. defects: the fallback match_source + the widened message index --
-- ONE atomic block (the 00057 law): the CHECK relaxation rebuild and
-- the index swap commit together or not at all.
BEGIN IMMEDIATE;
DROP TABLE IF EXISTS defects_new;
CREATE TABLE defects_new (
    id          VARCHAR(30) PRIMARY KEY, -- dfc_ + ULID body
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id),
    title       TEXT NOT NULL DEFAULT '',
    state       TEXT NOT NULL DEFAULT 'new'
                CHECK (state IN ('new', 'known', 'fixed', 'verified', 'invalid')),
    category    TEXT NOT NULL DEFAULT 'product'
                CHECK (category IN ('product', 'test', 'env', 'known')),
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    -- matching engine (add-triage-defects); fp_type (add-fingerprint-types)
    -- names which fingerprint TYPE the stored hash speaks: the defect's
    -- own key is (fp_type, fingerprint) — tier 2 matches on the pair.
    fingerprint TEXT NOT NULL DEFAULT '',
    fp_type     TEXT NOT NULL DEFAULT 'top',
    message     TEXT NOT NULL DEFAULT '',
    fixed_at    BIGINT,
    verified_at BIGINT,
    occurrences BIGINT NOT NULL DEFAULT 0,
    last_occurrence_at BIGINT,
    -- signature transparency (add-triage-signature-ux); the editable
    -- pattern surface is custom_patterns (add-custom-patterns):
    -- match_source stays the no-resurrection gate ('override' marks a
    -- defect whose own computed shape a replace custom abandoned) and
    -- gains 'fallback' (add-async-detector-substrate): a defect minted
    -- by the declared-builtin-fallback tier — deterministic causes and
    -- park-expiry resolutions — is BORN 'fallback'; it is computed-
    -- shaped for every identity rule (recurrences, message-tier
    -- candidacy, generated patterns, suggest-role claims; only
    -- 'override' abandons the computed shape), and attaching to an
    -- existing defect never rewrites its source.
    signature   TEXT NOT NULL DEFAULT '', -- normalized signature JSON
    message_key TEXT NOT NULL DEFAULT '', -- status + message lines (no case key)
    match_source TEXT NOT NULL DEFAULT 'computed'
                CHECK (match_source IN ('computed', 'override', 'fallback')),
    -- resolution policies (add-resolution-policies)
    verify_override TEXT NOT NULL DEFAULT '',
    verify_exempt  INTEGER NOT NULL DEFAULT 0,
    -- milestone stamps (add-analytics-foundations)
    introduced_milestone_id VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    fixed_milestone_id      VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    -- root-cause key (00036)
    root_cause_key TEXT NOT NULL DEFAULT ''
);
INSERT INTO defects_new
    (id, org_id, project_id, title, state, category, created_by,
     created_at, updated_at, fingerprint, fp_type, message, fixed_at, verified_at,
     occurrences, last_occurrence_at, signature, message_key,
     match_source, verify_override, verify_exempt,
     introduced_milestone_id, fixed_milestone_id, root_cause_key)
SELECT
    id, org_id, project_id, title, state, category, created_by,
    created_at, updated_at, fingerprint, fp_type, message, fixed_at, verified_at,
    occurrences, last_occurrence_at, signature, message_key,
    match_source, verify_override, verify_exempt,
    introduced_milestone_id, fixed_milestone_id, root_cause_key
FROM defects;
DROP TABLE defects;
ALTER TABLE defects_new RENAME TO defects;
CREATE INDEX ix_defects_fingerprint ON defects(project_id, fingerprint);
CREATE INDEX ix_defects_fp_typed ON defects(project_id, fp_type, fingerprint);
-- The message-key partial index, WIDENED: the identity predicate is
-- match_source IN ('computed','fallback') now (a fallback-born defect
-- is formula-computed — it receives recurrences and serves as a
-- message-tier candidate), so the index predicate must serve the IN.
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source IN ('computed', 'fallback');
CREATE INDEX ix_defects_introduced ON defects(project_id, introduced_milestone_id)
    WHERE introduced_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_fixed_ms ON defects(project_id, fixed_milestone_id)
    WHERE fixed_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_root_cause ON defects(project_id, root_cause_key);
CREATE INDEX ix_defects_project_updated
    ON defects(project_id, updated_at DESC, id);
CREATE INDEX ix_defects_suffix ON defects(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
COMMIT;

PRAGMA foreign_keys = ON;

-- +goose Down
-- The down path (tested on both dialects — the house rule): versioned
-- rows cannot survive the old PK (detector_id/fp_gen would collide on
-- (result_id, fp_type)), so they are DELETED first; the parks table
-- drops whole; fallback-born defects degrade to 'computed' (the honest
-- narrowing — they are computed-shaped by every read-side rule) so the
-- old CHECK holds, and the message-key index narrows back to its old
-- predicate.

PRAGMA foreign_keys = OFF;

BEGIN IMMEDIATE;
DELETE FROM result_fingerprints WHERE detector_id <> '' OR fp_gen <> '';
DROP TABLE IF EXISTS result_fingerprints_new;
CREATE TABLE result_fingerprints_new (
    result_id  VARCHAR(30) NOT NULL REFERENCES test_results(id) ON DELETE CASCADE,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    project_id TEXT NOT NULL,
    fp_type    TEXT NOT NULL,
    hash       TEXT NOT NULL,
    created_at BIGINT NOT NULL,
    PRIMARY KEY (result_id, fp_type)
);
INSERT INTO result_fingerprints_new
    (result_id, org_id, project_id, fp_type, hash, created_at)
SELECT result_id, org_id, project_id, fp_type, hash, created_at
FROM result_fingerprints;
DROP TABLE result_fingerprints;
ALTER TABLE result_fingerprints_new RENAME TO result_fingerprints;
CREATE INDEX ix_result_fp ON result_fingerprints(project_id, fp_type, hash);
COMMIT;

BEGIN IMMEDIATE;
DROP TABLE IF EXISTS result_fp_parks;
COMMIT;

BEGIN IMMEDIATE;
DROP TABLE IF EXISTS defects_new;
CREATE TABLE defects_new (
    id          VARCHAR(30) PRIMARY KEY,
    org_id      VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                REFERENCES orgs(id),
    project_id  TEXT NOT NULL REFERENCES projects(id),
    title       TEXT NOT NULL DEFAULT '',
    state       TEXT NOT NULL DEFAULT 'new'
                CHECK (state IN ('new', 'known', 'fixed', 'verified', 'invalid')),
    category    TEXT NOT NULL DEFAULT 'product'
                CHECK (category IN ('product', 'test', 'env', 'known')),
    created_by  TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL,
    updated_at  BIGINT NOT NULL,
    fingerprint TEXT NOT NULL DEFAULT '',
    fp_type     TEXT NOT NULL DEFAULT 'top',
    message     TEXT NOT NULL DEFAULT '',
    fixed_at    BIGINT,
    verified_at BIGINT,
    occurrences BIGINT NOT NULL DEFAULT 0,
    last_occurrence_at BIGINT,
    signature   TEXT NOT NULL DEFAULT '',
    message_key TEXT NOT NULL DEFAULT '',
    match_source TEXT NOT NULL DEFAULT 'computed'
                CHECK (match_source IN ('computed', 'override')),
    verify_override TEXT NOT NULL DEFAULT '',
    verify_exempt  INTEGER NOT NULL DEFAULT 0,
    introduced_milestone_id VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    fixed_milestone_id      VARCHAR(30) REFERENCES milestones(id) ON DELETE SET NULL,
    root_cause_key TEXT NOT NULL DEFAULT ''
);
INSERT INTO defects_new
    (id, org_id, project_id, title, state, category, created_by,
     created_at, updated_at, fingerprint, fp_type, message, fixed_at, verified_at,
     occurrences, last_occurrence_at, signature, message_key,
     match_source, verify_override, verify_exempt,
     introduced_milestone_id, fixed_milestone_id, root_cause_key)
SELECT
    id, org_id, project_id, title, state, category, created_by,
    created_at, updated_at, fingerprint, fp_type, message, fixed_at, verified_at,
    occurrences, last_occurrence_at, signature, message_key,
    CASE WHEN match_source = 'fallback' THEN 'computed' ELSE match_source END,
    verify_override, verify_exempt,
    introduced_milestone_id, fixed_milestone_id, root_cause_key
FROM defects;
DROP TABLE defects;
ALTER TABLE defects_new RENAME TO defects;
CREATE INDEX ix_defects_fingerprint ON defects(project_id, fingerprint);
CREATE INDEX ix_defects_fp_typed ON defects(project_id, fp_type, fingerprint);
CREATE INDEX ix_defects_message_key ON defects(project_id, message_key)
    WHERE message_key <> '' AND match_source = 'computed';
CREATE INDEX ix_defects_introduced ON defects(project_id, introduced_milestone_id)
    WHERE introduced_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_fixed_ms ON defects(project_id, fixed_milestone_id)
    WHERE fixed_milestone_id IS NOT NULL;
CREATE INDEX ix_defects_root_cause ON defects(project_id, root_cause_key);
CREATE INDEX ix_defects_project_updated
    ON defects(project_id, updated_at DESC, id);
CREATE INDEX ix_defects_suffix ON defects(UPPER(SUBSTR(id, LENGTH(id) - 6, 7)));
COMMIT;

PRAGMA foreign_keys = ON;
