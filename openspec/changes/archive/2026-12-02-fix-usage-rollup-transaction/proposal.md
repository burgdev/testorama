# Write a usage bucket in one transaction: every project row and the org total land together, and the last writer wins whole

## Why

THE OWNER'S WORDS, verbatim (`openspec/FOLLOWUPS.md`, the ledger entry
`## THE OWNER'S RULINGS OF 2026-12-02 (09:10), verbatim, and what each
opens`; asked for five rulings, the owner answered "1. Done 2. Spec and
apply 3. We are in alpha without customer, just add breaking api changes
4. Yes 5. Do all this"). Ruling 4, "Yes", is this change's WHY; the
ledger's reading of it, verbatim:

> 4. THE ROLLUP IN ONE TRANSACTION: "Yes": a change writing a bucket's
> rows and its org total in ONE transaction (a read never finds a day
> with no org row; parallel passes no longer overwrite row by row),
> the rollup's contract amended in the storage spec (the archived
> law's "may lag" kept; the write made atomic).

THE QUESTION IT ANSWERS, verbatim (`openspec/changes/fix-usage-view-
instance-plane/design.md`, section 10, item 3, BLOCKED there on the
owner; the master's wording as put to the owner):

> today the usage rollup is written one row at a time, each row
> committed on its own with no enclosing transaction, the org-total
> row last (`internal/ops/usage.go:272`), and parallel passes (quota,
> analytics, refresh) overwrite each other row by row, last write wins
> (`:254` to `:260`); should a bucket be written in ONE transaction,
> every project row and the org-total row together, so a read never
> finds a day with no org row?

THE WRITER'S SHAPE, verbatim from the ledger entry the question came
from (`### The verbose shard read (2026-11-30)`, the paragraph `TWO
REAL REDS`, the opus review's reading):

> THE WRITER'S SHAPE, from the spec's opus review (2026-11-30): the
> rollup is written one row at a time, each committed on its own with
> no enclosing transaction, the org-total row last (`internal/ops/
> usage.go:272`), and parallel passes (quota, analytics, refresh)
> overwrite each other row by row, last write wins (`:254` to `:260`):
> a read between the first project row and the org row finds the day
> with no org row, `blob_bytes` 0, a short-lived form of the same red.

THE CONSEQUENCE the ledger named: `TestOrgsUsageViewOrgBound`
(`it_orgs_tenancy_test.go:917`, "operator blob_bytes = 0, want the
ledger union 5009") read a rollup state that did not exist; the
instance-plane change pinned its test on a forced rollup state and
carried this question BLOCKED. The owner's "Yes" answers it.

THE READING OF THE TREE (this spec lane, at the head of the worktree,
`96080b22`):

- `WriteUsageSnapshots` (`internal/ops/usage.go:197` to `:274`) reads
  the context counts and the probes through the READ pool
  (`listProjects`, `gc.go:274`; `DBBytes`, `ProjectDBBytes`,
  `PinnedUsageAll`, `usage.go:43`, `:80`, `:135`: every query on
  `d.Read`), then upserts one row per project through the `upsert`
  closure (`:246` to `:265`, `d.Write.ExecContext`: each statement
  committed on its own), the project rows at `:267` to `:270` and the
  org-total row (`project_id` sentinel `""`) LAST at `:272`. No
  `BeginTx` anywhere in the function.
- FOUR callers reach the write, all through this one function:
  `RecomputeUsageRollup` (`usage.go:432` to `:445`, the call at
  `:441`), itself called by the analytics-rollup job's pass
  (`analytics.go:251`, best effort), the usage-refresh job's Tick
  (`usage_refresh.go:137`) and the manual refresh verb
  (`internal/server/routes_storage.go:190`); and the quota job, which
  writes directly (`quota.go:444`, best effort, never on a dry run).
  The lease keeps two PASSES of one job from overlapping, but the
  quota pass, the analytics pass and the refresh pass are three jobs
  with three leases: they can overlap, and today they interleave row
  by row.
- The Write pool is ONE connection that begins transactions
  IMMEDIATELY (`internal/db/db.go:5` to `:17`, the package comment;
  `:186` `&_txlock=immediate`; `:189` `SetMaxOpenConns(1)`), with WAL
  and a 30 s busy timeout (`:161` to `:162`); the Read pool is a
  separate connection set. So a read between two of today's
  auto-committed upserts sees the first row and not the last; and
  inside ONE transaction a read from the Read pool sees the day as it
  was before the transaction, whole, until the commit lands every row.
- The rollup's contract in the storage spec
  (`openspec/specs/storage/spec.md:434` to `:506`, "Usage snapshots
  and the storage analytics read"): the view reads the latest bucket,
  "the ledger changes appear only after the next scheduled pass or a
  manual refresh" (the "may lag" law the owner keeps), maintained by
  the quota job's write, the analytics job's per-pass write and the
  manual refresh verb. Nothing in it says how a bucket is written.

## What changes

1. THE TRANSACTION (zone `internal/ops`): `WriteUsageSnapshots` writes
   a bucket's rows, every project row and the org-total row, in ONE
   transaction on the Write pool (`BeginTx`, the upserts through the
   transaction, `Commit`; the reads and probes stay on the Read pool
   before it, so the write lock is held for the upserts alone). A
   read never finds a day with project rows and no org row; a day on
   which a write is in flight reads as it did before the write, whole,
   until the commit lands the new set whole. Two passes racing
   serialize on the Write pool's one connection (SQLite) or on the
   rows' locks (Postgres): the last writer's bucket stands WHOLE,
   never a row-by-row mix. All four callers get it through the one
   function; none changes.
2. THE CONTRACT, amended in the storage spec (MODIFIED "Usage
   snapshots and the storage analytics read"): a bucket is written
   atomically; the precomputed figures may lag the ledger, as before.
3. THE SEAM AND THE PINS, red first: a package-level no-op hook on the
   writer (`usageRowWritten`, called after each row's upsert inside
   the write) lets a test READ between the rows: a read between the
   first project row and the org row finds no partial day (red on
   today's tree, green after); two writers racing through the seam
   (one parked after its first row until the other has run) leave the
   last writer's bucket whole (red today: the parker resumes and its
   remaining rows land over the other's, a row-by-row mix; green
   after).

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `storage`: MODIFIED, "Usage snapshots and the storage analytics
  read" (the write made atomic; "may lag" kept).

## Impact

- `internal/ops/usage.go` (`WriteUsageSnapshots`: the transaction and
  the hook; its doc comment), `internal/ops/usage_rollup_test.go` or a
  new `usage_tx_test.go` (the two pins, red first). No other product
  file: the four callers are unchanged, the quota job's dry-run law
  and the two best-effort logs stay as they are.
- No schema, no wire, no web change, no migration: the same upsert
  statement, the same rows, the same `created_at` stamp per write.
- The maintenance budget (<2 s per pass at the owner shape) is kept:
  the probes dominate the pass and stay outside the transaction; the
  upserts (N projects + 1) were already serialized on the one Write
  connection, and a transaction adds a BEGIN IMMEDIATE and a COMMIT.
- A pass that fails mid-write now leaves the day's PREVIOUS set whole
  instead of a half-overwritten one: the callers' best-effort logs
  (`quota: usage snapshot write failed`, `analytics rollup: usage
  snapshot write failed`) read the same, the view reads the old
  bucket's figures with its old as-of stamp until the next pass.
- Docs: none names the write's shape (`docs-site/docs/self-hosting/
  database-storage.md` carries the lag policy; task 4 reads first).
- The ledger's BLOCKED question (fix-usage-view-instance-plane design
  10 item 3) closes with this landing.
