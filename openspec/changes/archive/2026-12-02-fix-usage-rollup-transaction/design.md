# Design: One transaction per usage bucket; a seam reads between the rows

Source: the owner's ruling 4 of 2026-12-02 (`openspec/FOLLOWUPS.md`,
`## THE OWNER'S RULINGS OF 2026-12-02 (09:10)`, carried verbatim in
`proposal.md`), answering the question `fix-usage-view-instance-plane`
carried BLOCKED (its design 10, item 3). Every line reference is at
the head of the worktree (`96080b22`; no code drift to `b95b2657` in the
files this design cites, read while folding) and is re-read by task 1.
ROUND 1 of the opus spec review of record (FIX-FIRST: two items, one
recommended and one minor, all four folded here) is folded here.

## 1. Context: what exists, verified in the tree

### 1.1 The writer

`WriteUsageSnapshots(ctx, d, now, per, global)` (`internal/ops/usage.go:197`
to `:274`): `bucketDay(now)` (`:186` to `:188`), then the context
counts and the probes, EVERY one on the Read pool: `listProjects`
(`gc.go:274`, `d.Read`), the `test_results` and `attachments` counts
(`:204` to `:229`, `d.Read.QueryContext`, a failed probe reads as
zero), `DBBytes` (`:43`, PRAGMA page_count on `d.Read`), `ProjectDBBytes`
(`:80`, `d.Read`), `PinnedUsageAll` (`:135`, `d.Read`); a probe error
at `:236`, `:240` or `:244` fails the write. Then the `upsert` closure
(`:246` to `:265`): one `d.Write.ExecContext` per row, the portable
`INSERT ... ON CONFLICT (bucket_day, project_id) DO UPDATE` with
`created_at = now`; the project rows at `:267` to `:270`; the
org-total row (`project_id` sentinel `""`) LAST at `:272`. Each
statement autocommits: a read between `:270` and `:272` finds the
day's project rows and no org row; on a rewrite day it finds new
project rows under the old org row.

The `usage_snapshots` table (migration 00030, `org_id` NOT NULL since
the tenancy migration): the unique `(bucket_day, project_id)` the
upsert rides; no foreign key from `project_id` to `projects` (the
sentinel `""` lives in the same column).

### 1.2 The four callers and their lanes

| caller | site | its law |
|---|---|---|
| `RecomputeUsageRollup` | `usage.go:432` to `:445` (the write at `:441`, then `LatestUsageRollup`) | the shared verb; returns the fresh rollup |
| the analytics-rollup job | `analytics.go:251` | best effort: a failure logs, `usage_as_of=0`, never fails the pass |
| the usage-refresh job | `usage_refresh.go:137` (through `recompute`, default `RecomputeUsageRollup`) | one audit row + event per recompute |
| the manual refresh verb | `internal/server/routes_storage.go:190` | audited; a failure leaves the rendered figures in place |
| the quota job | `quota.go:444` (direct) | NEVER on a dry run; best effort: a failure logs, `SnapshotWritten` stays false |

Each job runs behind the registry's DB lease (one executor per job per
database), so two PASSES of one job never overlap; the three jobs are
three leases and CAN overlap: the ledger's "parallel passes (quota,
analytics, refresh) overwrite each other row by row".

### 1.3 The pools

`internal/db/db.go:5` to `:17` (the package comment) and `:155` to
`:190`: SQLite's Write pool is ONE connection (`SetMaxOpenConns(1)`,
`:190`, not `:189`) that begins transactions IMMEDIATELY
(`&_txlock=immediate`, `:186`) under a 30 s busy timeout (`:162`) and
WAL (`:161`); the Read pool is a separate connection set.
Consequences: (a) two writers in
one process serialize at `BeginTx` on the Write pool's connection;
(b) a read on the Read pool during an open write transaction sees the
last committed state (WAL's snapshot), whole; (c) the probes, which
run on the Read pool, do not hold the write lock. Postgres: two
ordinary pgx pools; two concurrent transactions upserting the same
rows block on the first's row locks until it commits, then overwrite.

### 1.4 The tests that exist

`usage_rollup_test.go`: `TestLatestUsageRollupReadsBucket` (`:53`, two
writes on two days through `WriteUsageSnapshots`, the projects
created first), `TestUsageHistoryAll` (`:127`),
`TestRecomputeUsageRollup` (`:180`), `TestAnalyticsRollupCarriesUsageSnapshot`
(`:219`), `TestUsageSpecimenBudgets` (`:255`, env-gated). The package
has a driver-wrapping precedent for a seam: `internal/query/querycount_test.go`
(`countingDriver` over `driver.Driver`, `dsnConnector`).

## 2. THE RULINGS

### R-H1 The transaction wraps the upserts, nothing else

```go
tx, err := d.Write.BeginTx(ctx, nil)   // SQLite: BEGIN IMMEDIATE, the one Write connection
if err != nil { return err }
defer tx.Rollback()                    // a no-op after Commit
upsert := func(projectID string, ...) error {
    _, err := tx.ExecContext(ctx, d.Rebind(`INSERT ... ON CONFLICT ... DO UPDATE ...`), ...)
    ...
}
for _, p := range projects {
    if err := upsert(p, ...); err != nil { return err }
    usageRowWritten(p)                 // THE SEAM (R-H3): after the row, inside the write
}
if err := upsert("", global, dbBytes, totalResults, totalAtts, pinned[""]); err != nil {
    return err
}
usageRowWritten("")
return tx.Commit()
```

THE SCOPE: the reads and the probes of 1.1 stay on the Read pool
BEFORE `BeginTx`, so the write lock is held for the N + 1 upserts
alone (milliseconds at the owner shape; the probes dominate the
maintenance budget and are untouched). The org-total row stays the
LAST statement inside the transaction (the comment's law kept: it is
the row a reader needs; now it lands with the rest). The statement is
the same portable upsert; `d.Rebind` as before; the `created_at` stamp
is `now` for every row as before. An error at any upsert returns
through the deferred Rollback: the day's PREVIOUS set stands whole
(today a failed pass leaves the rows it wrote over the old ones).
`tx.Commit()`'s error is the function's error, as the last upsert's
was. Postgres needs nothing: `BeginTx(ctx, nil)` is a default
transaction on an ordinary pool.

THE CALLER PRECONDITION (the review of record's reading, re-read at the
head): NO caller holds a write transaction when it calls the writer.
`analytics.go:251` runs after the commit at `:234`; `quota.go:444` holds
none; `usage_refresh.go:137` holds none. THIS MATTERS: the Write pool
has one connection (`db.go:190`), so a nested `BeginTx` would deadlock
(the inner call would wait for the connection the outer transaction
holds). A caller that ever opens a transaction around this writer
breaks the change; the code review reads it (task 5). The probes all
run on the read pool (`usage.go:49` to `:216`), before the
transaction.

### R-H2 The contract: atomic, still allowed to lag

The storage spec's requirement is MODIFIED to say: a bucket's rows,
every project row and the org-total row, are written in ONE
transaction; a read never finds a day with project rows and no org
row, and never a half-overwritten day (a read during a write sees the
day as it stood before the write, whole, or after it, whole); two
passes racing leave the last writer's bucket WHOLE (never a row-by-row
mix); the precomputed figures MAY LAG the ledger, as before (the next
scheduled pass or a manual refresh catches up), and a project created
between a pass's `listProjects` and its write gets its row on the next
pass. The lag law, the best-effort logs of the two jobs, the quota
job's dry-run law and the manual verb's audited failure are unchanged.

### R-H3 The seam: a package-level hook on the writer

THE SEAM is a no-op hook var in `usage.go`, called after each row's
upsert INSIDE the write, with the row's project id (`""` for the org
row):

```go
// usageRowWritten fires after one usage_snapshots row landed inside
// WriteUsageSnapshots's write ("" = the org-total row). A no-op in
// production; the pins replace it to read between the rows (R-H4).
var usageRowWritten = func(projectID string) {}
```

THE BRIEF'S WORDS are "a driver seam on the writer". A wrapping driver
(the `querycount_test.go` precedent) was considered and set aside: it
sees statements, not the transaction's begin and commit, and the
interleaving the racing pin needs is between a statement and the next
one (the Write pool's one connection hands the connection out per
statement today, and per transaction after the change), which the hook
places exactly, in one line of production code with no driver
plumbing; the repo's own precedents are the `migrateDB` var
(`internal/commands/full/serve.go:325`), the `pluginCloseWait` var
and the teardown-rows pin's replaced `p.book` field
(`server_close_internal_test.go`). The reviewer may rule the driver
seam instead; the pins' shape is the same either way.

### R-H4 The pins, red first, and their mutants

THE READ-BETWEEN PIN, `TestWriteUsageSnapshotsLandsABucketWhole`
(`usage_tx_test.go`, package `ops`, SQLite): two subtests over one
temp database with the projects `pa`, `pb` created (`TestLatestUsageRollupReadsBucket`'s
shape). The hook is replaced by a closure that reads the day's rows on
`d.Read` (`SELECT project_id, blob_bytes FROM usage_snapshots WHERE
bucket_day = ?`, into a map) and records each reading with the row it
followed; the write is `WriteUsageSnapshots(ctx, d, day, {pa: 100, pb:
50}, 150)`.

- A FRESH day (no row yet): at EVERY hook the reading must be EMPTY
  (nothing of this write is visible before the commit). On today's
  tree the reading after `pa` is `{pa: 100}` and the reading after
  `pb` is `{pa: 100, pb: 50}`: a day with project rows and no org
  row, the ledger's exact red. RED today, GREEN after.
- A REWRITE day (the day already holds `{pa: 7, pb: 0, "": 7}` from an
  earlier write of `{pa: 7}`, 7): at EVERY hook the reading must be
  exactly the OLD set (`{pa: 7, pb: 0, "": 7}`), never the new project
  rows under the old org row. On today's tree the reading after `pa`
  is `{pa: 100, pb: 0, "": 7}`: new under old. RED today, GREEN after.
- After the write returns, the reading is the NEW set, `{pa: 100, pb:
  50, "": 150}`, in both subtests.

THE RACING PIN, `TestWriteUsageSnapshotsRacingWritersLeaveTheLastWhole`
(SERIAL): the pin creates BOTH projects `pa` and `pb` (the writer
writes a row for EVERY project `listProjects()` returns, `usage.go:267`
to `:270`; the comment at `usage_rollup_test.go:65` to `:67` says "a
per-map entry for a project with no row writes nothing", and the other
side of that law is that a PROJECT with no map entry gets a row of
zeros: so `pb` must exist for B's `pb: 50` to land, and A writes a
`pb` row of its own). Writer A `{pa: 100}`, global 100; writer B
`{pa: 300, pb: 50}`, global 350; a fresh day.

- THE PARK: A and B call the SAME hook closure (B's write calls it at
  `pa`, `pb` and `""`), so the park is keyed on nothing: the closure
  parks on its FIRST call only (a once-flag) and every later call
  passes through. A's first row is that first call because of the next
  point.
- THE START ORDER: the test starts B only after A signals that it
  parked (a channel the first call closes before it waits). A B started
  alongside A could finish before A's first row, and the pin would pass
  on today's tree without testing anything.
- THE WAIT: parked, A waits until B is done OR a 2 s bound passes (a
  wait on a channel with a timeout, never a sleep). Then A resumes.
- THE SETS: A's FULL set is `{pa: 100, pb: 0, "": 100}` (its `pb` row
  of zeros, then the org row); B's is `{pa: 300, pb: 50, "": 350}`.
  The assertion after both returned: the day's rows are EXACTLY A's set
  or EXACTLY B's set.
- TODAY'S RED: B runs to completion while A parks (its statements take
  the Write connection between A's); A resumes and writes `pb = 0`,
  then its org row: `{pa: 300, pb: 0, "": 100}`, B's `pa` under A's
  org total with A's zero for `pb` (a mix of both passes; a project's
  bytes above the org total: impossible in a consistent state). RED.
- AFTER THE CHANGE: B's `BeginTx` waits for the Write connection A's
  transaction holds; B is not done inside the bound; A commits its
  whole set; B then writes its whole set over it: `{pa: 300, pb: 50,
  "": 350}`. GREEN.

(The sets, the red reading and the two mechanics are the review of
record's, items 1 and 2: the first draft had A's set as `{pa: 100,
"": 100}`, today's red as `{pa: 300, pb: 50, "": 100}`, and left the
park and the start order open.)

THE MUTANTS, each caught by the pin that can see it:

- M1, the transaction removed (each upsert on `d.Write` again: today's
  tree): the read-between pin red at both subtests' first reading; the
  racing pin red.
- M2, the org row written OUTSIDE the transaction after `Commit`: the
  read-between pin red at the org row's reading on BOTH days, because
  THE HOOK FIRES AFTER THE ORG ROW (the first draft's reading, "project
  rows visible before the org row lands", named a window the hook
  cannot see: review of record, item 4): on the fresh day the reading
  at that hook is the new set, `{pa: 100, pb: 50, "": 150}`, where
  EMPTY is required; on the rewrite day it is the same new set, where
  the OLD set `{pa: 7, pb: 0, "": 7}` is required.
- M3, `Commit` moved before the last project row: the read-between pin
  red at the last project row's reading (the earlier rows visible).
- M4, the hook not called for the org row (the seam narrowed): the
  read-between pin fails its own precondition (it asserts the readings
  it expects: one per project row AND one for the org row), so the
  narrowing cannot pass silently.

THE EXISTING TESTS stay green unchanged: the two writes of
`TestLatestUsageRollupReadsBucket`, the recompute verb, the analytics
carrier, the history scan; the quota suite (`quota_test.go`), the
Postgres quota IT under its env gate (`quota_postgres_test.go`), the
usage-refresh suite, and `TestOrgsUsageViewOrgBound` in the server
package (the test the instance-plane change pinned on a forced state;
it keeps its meaning and gains nothing to prove here).

### R-H5 SQLite and Postgres

The transaction is `database/sql`'s: `BeginTx`, `ExecContext` through
the `*sql.Tx`, `Commit`; the statement is the portable upsert both
dialects already run. SQLite: the one Write connection serializes two
writers at `BeginTx` (BEGIN IMMEDIATE waits for the connection, under
the pool's own wait, not the busy timeout: same process, same pool),
and a Read-pool read during the transaction sees the committed
snapshot. Postgres: two concurrent transactions block on the first
one's row locks at the first conflicting upsert and proceed after its
commit; a read sees the committed state (READ COMMITTED's statement
snapshot). THE POSTGRES DEADLOCK GUARD, stated as an invariant (the
review of record's recommendation): every writer upserts in the SAME
order, the projects by id (`listProjects` uses `ORDER BY id`,
`gc.go:275`) and then the org-total row, so two transactions cannot
deadlock (the second blocks on the first's row locks at its first
conflicting upsert and proceeds after the commit, never the other way
round). The order is the writer's own, no setting; the code review
reads it (task 5). THE ONLY WRITER of the table: the one INSERT into
`usage_snapshots` is the upsert's (`usage.go:250` to `:261`) and there
is no DELETE anywhere, so no other statement takes the rows' locks in
another order. No Postgres pin is added: the two pins are SQLite unit
tests, the Postgres quota IT keeps running under its gate, and the
SQL is unchanged. The reviewer may rule a Postgres shape of the
racing pin if the IT harness makes it cheap (testcontainers, gated).

### R-H6 The four callers change nothing

`RecomputeUsageRollup`, the analytics pass, the refresh job and the
quota job call the same function with the same arguments; their
best-effort handling, their logs and the dry-run law are untouched.
The ONE behavioural difference they see: a write that fails mid-way
leaves the day's previous set whole (R-H1), so the view never reads a
half-overwritten day after a failed pass either.

## 3. The zones (one owner per file while this change is in flight)

- Zone U, the writer: `internal/ops/usage.go` (`WriteUsageSnapshots`:
  the transaction, the hook, the doc comment).
- Zone P, the pins: `internal/ops/usage_tx_test.go` (new; or
  `usage_rollup_test.go`, the lane's choice).

One package, two files; the spec lane read no other package's claim
on `usage.go`. THE ORDER: the pins first, red (task 2), then the
transaction (task 3), then green.

## 4. What stays out, and why

- A WAIT or a retry in the callers: the lease and the one Write
  connection already serialize; a busy timeout on `BeginTx` from a
  SECOND PROCESS (a cron `job run` beside a worker) is the existing
  30 s budget and the callers' best-effort logs read it as today.
- The live-fallback path and the instance-plane read
  (`fix-usage-view-instance-plane`, landed at `14241fb0`): their
  reading stands; this change closes the question that change carried.
- The maintenance budget's measurement (`TestUsageSpecimenBudgets`):
  the probes dominate the pass; the transaction adds two round trips
  to the one connection; the env-gated instrument reads it when next
  run, and the budget is not re-measured here.
- A Postgres pin (R-H5 leaves it to the reviewer).

## 5. Risks and trade-offs

- The write lock is held for the N + 1 upserts instead of per
  statement: on SQLite the ONE Write connection already serialized
  them, so no other writer of the process is delayed beyond the same
  statements; a second PROCESS's writer waits at its own `BEGIN
  IMMEDIATE` for the commit instead of between statements (under the
  30 s busy timeout, as before for a long statement).
- A failed upsert now rolls the whole bucket back where today it left
  a partial one: strictly better for the reader (the previous set, a
  consistent state with its own as-of stamp).
- The hook is one call per row in production: a no-op function value
  call, nanoseconds, on a path measured in milliseconds per probe.
- The racing pin's 2 s bound on the fixed tree (B never finishes
  before A commits): the pin costs about 2 s; it does not
  `t.Parallel` with nothing else in the package needing the seam (the
  var is swapped under the test's own cleanup; a parallel test in the
  package that wrote snapshots during the pin would see the swapped
  hook, so the pin is SERIAL and says why).

## 6. Questions: the ruled ones and the owner's

RULED by this spec (the reviewer rules on each):

- R-H1's scope: the upserts alone inside the transaction.
- R-H3: the hook over the brief's "driver seam", with the reason.
- R-H4: the pins' shapes and the four mutants.
- R-H5: no Postgres pin.

THE OWNER'S: none BLOCKED. Ruling 4 ("Yes") worded everything this
change builds; the instance-plane change's design 10 item 3 closes
with this landing.
