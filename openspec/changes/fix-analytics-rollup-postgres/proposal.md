# Fix the analytics day rollup on Postgres (SQLSTATE 42601)

Status: Proposed (the owner's P1 report of Dec 21, from the alpha.4 test —
carried verbatim below; it IS spec content).

## Why

The owner's report, Dec 21, verbatim:

> ### P1: analytics rollup fails on Postgres (from the alpha.4 test)
> `analytics rollup: day slice failed … ERROR: non-integer constant in GROUP BY (SQLSTATE 42601)`. In `internal/db/analytics.go` (around line 336), `promotedValue` is `''` when no promoted key is set, which gives `GROUP BY COALESCE(t.milestone_id, ''), ''`. Only add `promotedValue` to the `GROUP BY` when `promotedKey != ""`. Add the rollup job to the Postgres + S3 end-to-end test.

Reproduced on Postgres 17 (the tree's `startPG` shape, `postgres:17-alpine`
on Docker): the day rollup with NO promoted key answers exactly the
owner's error — `rollup: slice insert: ERROR: non-integer constant in
GROUP BY (SQLSTATE 42601)` — while the with-key path and every SQLite leg
are green. Postgres refuses a bare non-integer constant as a GROUP BY
term; SQLite accepts one (grouping-inert). The rollup job swallows the
per-project failure into a log line (`analytics rollup: day slice failed,
skipping project`) and leaves `analytics_daily` empty: the job looks
green, the dashboards are silently wrong. The e2e job
(`e2e (Postgres C + Garage, keys auth, tus)`) uploads runs but never runs
the rollup, so CI never saw it.

## What changes

1. **The fix** (`internal/db/analytics.go`, `RollupProjectDay`): the
   GROUP BY names `promotedValue` only when `promotedKey != ""` (the
   owner's rule, verbatim above). The select list keeps the `''`
   literal — lawful on both dialects as an expression. No bind-argument
   changes: the grouping term is SQL text, not a placeholder.
2. **The pins** (a new Postgres parity leg in `internal/db`'s test, the
   tree's `startPG` pattern): the no-promoted-key day slice green on BOTH
   dialects; the with-key slice green on both; the Postgres rows identical
   to SQLite's for the same world. Each pin names its mutants (design 4).
3. **The e2e cell** (`scripts/ci/e2e-pg-s3.sh`): after the uploads,
   run the one-shot rollup (`admin job run analytics-rollup`) and read
   the day's counts back from the Postgres the script owns (design 4:
   the job needs a testrun ingested and the rollup command — the hourly
   tick never fires inside the job's window).

Zone: `internal/db/analytics.go`, the internal/db analytics tests, and
`scripts/ci/e2e-pg-s3.sh` (design 5). No `web/src` file: no UI review owed
(A18 — the screen decides: `AnalyticsDaily`, the only analytics_daily
read, has no route, no CLI, no web caller, so no pixel moves; the empty
diff under `web/src` is the corroboration). The class law
("the GROUP BY names an expression, never a bare constant") has exactly
one member in the tree (design 2): nothing else absorbed, nothing
returned.
