-- +goose Up
-- Case layer (openspec add-case-layer, specs 01/03/04): per-case aggregates
-- maintained incrementally at result-ingest and launch-finish commit points,
-- status-change history feeding case.status_changed events, per-project flaky
-- window config, and the report-only reconcile run log (drift guard).
--
-- Portability rules (architecture §3.1): TEXT ids, BIGINT unix-ms, INTEGER
-- 0/1 booleans, TEXT JSON; DOUBLE PRECISION for the derived flaky ratio and
-- the reconcile tolerances — float64 on BOTH dialects (PG float8; SQLite
-- maps DOUBLE PRECISION to REAL, i.e. float64), so stored values round-trip
-- Go float64 bit-for-bit and the reconcile default epsilon (1e-9) stays
-- meaningful on either. REAL (PG float4) is banned here: it widened 2/6 to
-- 0.6666666865348816 (Δ≈2e-8 vs the float64 recompute), phantom-drifting
-- every non-dyadic ratio at the default epsilon.

CREATE TABLE case_aggregates (
    case_id        TEXT PRIMARY KEY REFERENCES test_cases(id) ON DELETE CASCADE,
    project_id     TEXT NOT NULL,
    -- Status of the case's most recently ingested latest result ('' never
    -- occurs for maintained rows; a missing row means "not maintained yet",
    -- which queries COALESCE over).
    current_status TEXT NOT NULL DEFAULT '',
    last_seen      BIGINT NOT NULL DEFAULT 0,  -- max result created_at (unix ms)
    last_launch_id TEXT NOT NULL DEFAULT '',
    runs           BIGINT NOT NULL DEFAULT 0,  -- launches with >=1 remaining result
    -- All-time launches whose retries disagreed in status (the boolean
    -- cases ?flaky semantics; flaky_hint is NOT part of this counter).
    flaky_ever     BIGINT NOT NULL DEFAULT 0,
    -- Trailing window (spec 01: "launches with the flaky flag / launches
    -- with >= 1 result", default 30 launches or 90 d per project config).
    -- Window members: rank <= window_launches OR within window_days of the
    -- case's last_seen (data-anchored, so recomputes are now-independent
    -- and rebuild-stable). flaky flag per launch = retries disagree OR
    -- latest result carries a parser flaky hint (same rule as launch
    -- counters in ingest recount).
    window_launches       BIGINT NOT NULL DEFAULT 0,
    window_flaky_launches BIGINT NOT NULL DEFAULT 0,
    flaky_pct             DOUBLE PRECISION NOT NULL DEFAULT 0,
    -- Duration percentile inputs: run-length-encoded multiset of the
    -- per-launch latest-result durations, sorted by duration —
    -- [[duration,count],...] (exact, not histogram; see internal/case).
    durations_json TEXT NOT NULL DEFAULT '[]',
    duration_p50   BIGINT NOT NULL DEFAULT 0, -- nearest-rank over the multiset
    duration_p95   BIGINT NOT NULL DEFAULT 0,
    updated_at     BIGINT NOT NULL DEFAULT 0,
    updated_reason TEXT NOT NULL DEFAULT ''   -- ingest | finish
);
CREATE INDEX ix_case_aggregates_project ON case_aggregates(project_id);

-- One row per emitted case.status_changed event (kinds per spec 01
-- canonical order: regression|new_failure|recovered|flaky).
CREATE TABLE case_status_history (
    id          TEXT PRIMARY KEY,
    case_id     TEXT NOT NULL REFERENCES test_cases(id) ON DELETE CASCADE,
    project_id  TEXT NOT NULL,
    launch_id   TEXT NOT NULL,
    result_id   TEXT NOT NULL DEFAULT '', -- the case's new latest result
    kind        TEXT NOT NULL
                CHECK (kind IN ('regression', 'new_failure', 'recovered', 'flaky')),
    from_status TEXT NOT NULL DEFAULT '',
    to_status   TEXT NOT NULL DEFAULT '',
    created_at  BIGINT NOT NULL
);
CREATE INDEX ix_case_status_history_case ON case_status_history(case_id, created_at, id);
-- The flaky kind is once per case+launch; regression/recovered may repeat
-- within one launch when cross-batch retries flip the case status back.
CREATE UNIQUE INDEX uq_case_status_flaky_per_launch
    ON case_status_history(case_id, launch_id) WHERE kind = 'flaky';

-- Per-project trailing-window overrides (absent row = suite defaults 30/90).
-- Values are >= 0; 0 disables that dimension (enforced here AND at the
-- read: windowFor rejects smuggled-in negatives with a clear error instead
-- of silently switching the project to suite defaults).
CREATE TABLE case_window_config (
    project_id      TEXT PRIMARY KEY REFERENCES projects(id) ON DELETE CASCADE,
    window_launches INTEGER NOT NULL CHECK (window_launches >= 0),
    window_days     INTEGER NOT NULL CHECK (window_days >= 0)
);

-- Reconcile run log (spec 03 drift guard): report-only, never rewrites
-- aggregates; status='drift' rows are the warning metric surface until the
-- obs package ships its own change.
CREATE TABLE case_reconcile_runs (
    id                  TEXT PRIMARY KEY,
    started_at          BIGINT NOT NULL,
    finished_at         BIGINT NOT NULL,
    cases_checked       BIGINT NOT NULL,
    cases_drifted       BIGINT NOT NULL,
    max_flaky_pct_delta DOUBLE PRECISION NOT NULL DEFAULT 0,
    epsilon             DOUBLE PRECISION NOT NULL,
    status              TEXT NOT NULL CHECK (status IN ('clean', 'drift')),
    details_json        TEXT NOT NULL DEFAULT '[]' -- bounded first drift entries
);

-- +goose Down
DROP TABLE case_reconcile_runs;
DROP TABLE case_window_config;
DROP TABLE case_status_history;
DROP TABLE case_aggregates;
