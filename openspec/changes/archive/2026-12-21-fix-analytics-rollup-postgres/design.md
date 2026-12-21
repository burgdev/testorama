# Design: fix-analytics-rollup-postgres

A4: behaviour, acceptance and mutants; code by symbol, not line number;
the owner's words are spec content (proposal, verbatim). Evidence for
every fact cited below lives under `/home/tobias/.tmp-ci/analytics-pg-logs/`
(the spec lane's logs; the file list is in the handoff).

## 1. The reading, reproduced and ruled

`RollupProjectDay` (`internal/db/analytics.go`) builds one INSERT..SELECT
per (project, day, promoted key) slice. `promotedValue` is SQL TEXT, not a
bind argument: `''` when no promoted key is set, else
`SUBSTR(COALESCE(pv.value, ''), 1, 256)` (the 256-char bucket-key cap,
`AnalyticsPromotedValueMax`). The statement interpolates `promotedValue`
twice — into the SELECT list and into the GROUP BY — so the no-key shape
ends `GROUP BY COALESCE(t.milestone_id, ''), ''`.

**Reproduced** (logs `12-pg-repro-v.log`, `13-sqlite-green.log`):

- Postgres 17 (`postgres:17-alpine`, the tree's `startPG` shape): the
  no-key day rollup answers `rollup: slice insert: ERROR: non-integer
  constant in GROUP BY (SQLSTATE 42601)` — the owner's exact report.
- Postgres, with a key: green (the value expression is lawful).
- SQLite: green on both paths (the suite's rollup tests, focused run).

**Why** (probes on a scratch Postgres 17 and the modernc SQLite driver,
logs `14-sqlite-groupby-param.log` + the psql transcript in this lane's
records): Postgres's grammar reads a GROUP BY term as an expression; a
BARE non-integer constant there is SQLSTATE 42601, while a bare INTEGER
constant is silently an output-column ordinal (`GROUP BY a, 1` means
column 1) — the law's second face. SQLite accepts any expression as a
grouping term, constants included, and a constant never splits groups
(grouping-inert). Hence the divergence: same statement, one dialect
errors, the other computes.

**The two questions the brief names, answered:**

- The SELECT's bare `''` IS lawful on Postgres: a constant in the select
  list is an expression there and needs no GROUP BY mention (probe:
  `SELECT a, '' AS c, count(*) … GROUP BY a` is green).
- A bind parameter in GROUP BY WOULD be lawful on both (probe: Postgres
  PREPAREs `GROUP BY a, $1` untyped and green; executed typed it groups;
  SQLite's `GROUP BY a, ?` is green through the modernc driver). The
  parameter shape is still REJECTED as the fix: it binds a value that is
  grouping-inert on every dialect, couples the grouping to a runtime
  argument, and churns the bind order the function documents. The
  portable shape is the owner's rule, the ruling of this change:
  **the GROUP BY names `promotedValue` only when `promotedKey != ""`.**

## 2. The scope (A16: one surface, one law)

The general law: the GROUP BY names an expression, never a bare constant.
Grepped across the tree's SQL (Go statements, the sqlc queries, the
migrations; non-test and test alike): every GROUP BY names columns or
column expressions — `GROUP BY p.space_id`, `GROUP BY org_id, hash`,
`GROUP BY UPPER(SUBSTR(id, …))`, the dynamic `GROUP BY %s` sites of the
query service (fed from the field registries' column expressions), and
the test files' `GROUP BY key`/`GROUP BY message` (their `?` binds live
in WHERE). The one `?` near a GROUP BY is `dashboards`'s
`GROUP BY lv.value ORDER BY 2 DESC, 1 LIMIT ?` — a LIMIT bind, not a
grouping term. The ONLY bare-constant grouping term in the tree is the
defect. One member, one surface, one law: this change absorbs nothing
else and returns nothing.

## 3. The shape of the fix

In `RollupProjectDay`: the grouping term becomes conditional — the GROUP
BY text carries `, ` + `promotedValue` only under `promotedKey != ""`.
The select list is untouched (the `''` literal is lawful on both; the
with-key expression is already lawful). The bind arguments are untouched:
`promotedValue` holds no placeholder in either path, so the args-order
comment in the function stays true (day, project, org, key, stamps, the
join's key, the WHERE literals). The law lands next to the existing
portability comment on the SUBSTR cap: the GROUP BY names an expression,
never a bare constant.

## 4. The acceptance: pins and their named mutants

The pins (test mechanics are the implementer's, A4; every pin names its
mutants — the reviewer verifies by mutation, A9):

**P1 — the unit pin, both dialects** (a Postgres parity leg in
`internal/db`'s analytics tests, the tree's `startPG` pattern,
`postgres:17-alpine`):

- The no-promoted-key day slice rolls green on SQLite AND on Postgres,
  and the Postgres rows are IDENTICAL to SQLite's for the same world
  (same seeding on both dialects; buckets, counters, the ''-value
  bucket).
- The with-key slice rolls green on both, the value dimension intact.
- The leg never skips on the dialect: the only sanctioned skip is the
  tree's `docker/Postgres unavailable` vocabulary, which the CI guard
  (`pg-skip-guard.sh`, PG_SKIP_GUARD=1) turns RED — a dialect dodge via
  `t.Skip` is forbidden outright.

Mutants: **M1** the literal restored (the GROUP BY carries `promotedValue`
unconditionally) — the Postgres no-key leg REDS with SQLSTATE 42601 while
every SQLite leg stays green: SQLite accepts a constant as a grouping
term, so only the Postgres leg can see it; the pin is dialect-honest
because that leg runs for real on Docker in CI and the guard makes even
its docker-outage skip red. **M2** the bind order drifts (the grouping
term becomes a placeholder, or `promotedArgs` moves) — the with-key leg
reds on BOTH dialects (bind count/order mismatch). **M3** the conditional
inverted (the term joins only when NO key is set) — the with-key pins red
on both (the value dimension collapses the buckets).

**P2 — the e2e cell** (`scripts/ci/e2e-pg-s3.sh`, the job
`e2e (Postgres C + Garage, keys auth, tus)` of `ci.yaml`): after the S8
reads, run the one-shot rollup — `$BIN admin job run analytics-rollup`
(the script already exports TESTORAMA_DB; the registry's one-shot pass
covers `analytics-rollup`) — then (a) assert the job's output carries no
`day slice failed` line, and (b) read back the counts of EVERY UTC day
the job's uploads touched from the Postgres container the script owns
(the container holds only the job's world, so a whole-table read is
that world; a midnight straddle cannot flake it) and assert they equal
the ingested world: the '' milestone bucket, no promoted key set.

What the job needs (the brief's question): a testrun ingested (the
script's three uploads) and the rollup COMMAND — the one-shot CLI. The
server's `RunOnStart` pass runs before any upload exists, and the hourly
tick never fires inside the job's window; the CLI is the deterministic
trigger. The read-back is load-bearing because `rollupTrailing`
(`internal/ops/analytics.go`) SWALLOWS a per-project rollup failure into
an error log line and returns nil: on the defect tree the job exits
green with empty `analytics_daily`.

Mutants: **M1** again (the literal restored) — the cell reds on the
`day slice failed` line (the owner's symptom) and on the empty
read-back. **M4** the read-back (b) dropped, leaving only the job's exit
code — the cell passes on the defect tree (the swallowing is why); the
log-line assertion (a) plus the read-back (b) are the cell's two halves.

## 5. The zone, the reviews, the gates

Zone (one owner each): `internal/db/analytics.go`
(`RollupProjectDay`), the `internal/db` analytics tests (the new
Postgres parity leg + the suite's SQLite legs), `scripts/ci/e2e-pg-s3.sh`
(the new step; `ci.yaml` itself is untouched — its job already runs the
script). The spec delta: `openspec/specs/analytics` — scenarios only,
pure additions, zero lost words (the assembler's `--check --root`).

Reviews: the spec review (opus, round 1) before implementation; the code
review after (the GLM tier — a one-line SQL fix with pins, a routine
change; by mutation, A9: M1 red on Postgres only, M2/M3 both dialects,
M4 the e2e cell). No UI review (A18: THE SCREEN DECIDES — no surface
reads analytics_daily: `AnalyticsDaily`, the only read, has no route,
no CLI, no web caller today; the change moves no pixel; the empty diff
under `web/src` is the corroboration).

What this spec is silent on (the implementer's call, recorded for
review): the exact assertions' phrasing in the parity leg (row-by-row
compare vs. the aggregate read), the e2e step's exact psql shape
(docker exec into the script's own container), and whether the parity
leg also re-pins the with-key precedence tiers (it need not: the
SQLite suite already does; the leg pins the DIALECT). One discovered
wrinkle for the implementer: the suite's `anProject` seeding helper
omits `Rebind`, so its raw `?` breaks pgx — the parity leg seeds
through `Rebind` (or the helper gains it; the helper is inside this
change's zone either way).

Gates: `openspec validate fix-analytics-rollup-postgres --strict`; the
rooted assembler `build-deltas.py --check --root` (0 lost words); the
vocabulary gate over the change's files; `./devtool typos`; the focused
cells `./devtool test '<Focus>' './internal/db'` (SQLite + Postgres
legs) and one local e2e run (`E2E_BIN=… bash scripts/ci/e2e-pg-s3.sh`);
`dev lint` once, at the end.
