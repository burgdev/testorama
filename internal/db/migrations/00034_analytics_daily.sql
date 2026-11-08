-- +goose Up
-- Analytics daily rollup (openspec add-analytics-foundations, section 2):
-- project x UTC day x milestone x [promoted property] x counters — the
-- pre-aggregated trend surface (dashboards read this table, never a live
-- scan over testruns).
--
-- DESIGN LAW: every row is a PURE FUNCTION of the live testruns at
-- compute time. db.RollupProjectDay replaces the whole
-- (project, day, promoted_key) slice inside ONE transaction
-- (DELETE + INSERT..SELECT), so re-runs never double and late-arriving
-- results re-rollup correctly (recompute the day). A retention-purged
-- run leaves the rollup HONESTLY: its row is gone, the next recompute
-- of its day drops its contributions. milestone_cases — NOT this table —
-- is the retention-surviving memory ("what was in 1.2.3").
--
-- bucket_day is the run's created_at UTC day (YYYY-MM-DD, sorts
-- lexically — the ingest-time day, so a run counts once even when its
-- finish crosses midnight). milestone_id '' = the NULL bucket: unassigned
-- runs aggregate there (OPINION.md Part 2; PK columns cannot be NULL on
-- Postgres — the usage_snapshots sentinel law). promoted_key +
-- promoted_value carry the OPTIONAL promoted property from the typed
-- registry (property_keys, project setting analytics.promoted_key);
-- '' / '' = no promoted dimension. Keeping the KEY in the row makes a
-- key change self-describing: the old dimension's rows stay
-- interpretable, the new key starts a fresh slice, and the reader
-- follows the CURRENT key.
--
-- Counters: cnt_passed..cnt_unknown/cnt_total/cnt_flaky/cnt_known_fails/
-- cnt_new_fails are SUMs of the testruns counter columns (result-grain
-- statuses + fail knowledge, the frozen snapshots at finish);
-- cnt_runs counts runs, cnt_runs_failed counts failed/broken run
-- VERDICTS; duration_ms sums the runs' execution windows
-- (ended_at-started_at — measured test time, not ingest-to-finish wall
-- clock; unfinished runs contribute 0). cnt_gate_runs / cnt_gate_passed
-- are the gates counter ("gates passed / runs", OPINION.md Part 2): runs
-- evaluated against a gate policy and the passed share — gate_outcome=''
-- (no policy) never counts, so the pair is the honest denominator.
--
-- hidden runs are EXCLUDED (the add-deletion-hiding seam holds across
-- surfaces: a hidden run is invisible everywhere).

CREATE TABLE analytics_daily (
    bucket_day      TEXT NOT NULL,     -- UTC day YYYY-MM-DD of run created_at
    project_id      TEXT NOT NULL,
    org_id          VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
                    REFERENCES orgs(id),
    milestone_id    VARCHAR(30) NOT NULL DEFAULT '', -- '' = unassigned bucket
    promoted_key    TEXT NOT NULL DEFAULT '',        -- '' = no promoted dimension
    promoted_value  TEXT NOT NULL DEFAULT '',
    cnt_runs        BIGINT NOT NULL DEFAULT 0,
    cnt_runs_failed BIGINT NOT NULL DEFAULT 0,       -- run verdicts failed|broken
    cnt_passed      BIGINT NOT NULL DEFAULT 0,
    cnt_failed      BIGINT NOT NULL DEFAULT 0,
    cnt_broken      BIGINT NOT NULL DEFAULT 0,
    cnt_skipped     BIGINT NOT NULL DEFAULT 0,
    cnt_unknown     BIGINT NOT NULL DEFAULT 0,
    cnt_total       BIGINT NOT NULL DEFAULT 0,
    cnt_flaky       BIGINT NOT NULL DEFAULT 0,
    cnt_known_fails BIGINT NOT NULL DEFAULT 0,
    cnt_new_fails   BIGINT NOT NULL DEFAULT 0,
    duration_ms     BIGINT NOT NULL DEFAULT 0,       -- sum of execution windows
    cnt_gate_runs   BIGINT NOT NULL DEFAULT 0,       -- runs with a gate evaluation
    cnt_gate_passed BIGINT NOT NULL DEFAULT 0,       -- gate_outcome = 'passed'
    created_at      BIGINT NOT NULL,                 -- unix ms, first compute
    updated_at      BIGINT NOT NULL,                 -- unix ms, last recompute
    PRIMARY KEY (bucket_day, project_id, milestone_id, promoted_key, promoted_value)
);
CREATE INDEX ix_analytics_daily_series
    ON analytics_daily(project_id, bucket_day, milestone_id);

-- Rollup watermark state (the analytics-rollup job's keyset cursors over
-- finished runs and result writes): kept in its own table because
-- project_settings is project-scoped and the jobs registry tracks
-- wall-clock runs, not cursors — a skipped job run must never rewind the
-- walk. One row per cursor name; value_num/value_text hold the keyset
-- pair (e.g. finished_at + run id).
CREATE TABLE analytics_state (
    name       TEXT PRIMARY KEY,
    org_id     VARCHAR(30) NOT NULL DEFAULT 'org_00000000000000000000000001'
               REFERENCES orgs(id),
    value_num  BIGINT NOT NULL DEFAULT 0,
    value_text TEXT NOT NULL DEFAULT '',
    updated_at BIGINT NOT NULL
);

-- +goose Down
DROP TABLE analytics_state;
DROP TABLE analytics_daily;
