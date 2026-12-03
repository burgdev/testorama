# Design: fix-sqlite-auto-vacuum-lock

## 1. The reading (2026-12-03)

- `openSQLite` builds the DSN with `auto_vacuum=INCREMENTAL` (and the
  other pragmas) through the sqlite driver's `_pragma` parameters:
  applied at EVERY connection open.
- The migration step (`Migrate`) holds the write lock while it runs.
- A pin in the triage lane's logs: the read pool's first read during a
  write transaction fails after the busy timeout; with the pragma out of
  the DSN the same sequence answers at once.

## 2. Rulings

R-V1. THE PRAGMA MOVES TO THE MIGRATION. `Migrate` (SQLite) executes
`PRAGMA auto_vacuum = INCREMENTAL` on its own connection before the
migrations apply, once; the setting lives in the file (a database
created before this change keeps its setting: the migration step sets
it on the next run, where changing it is allowed only outside a
transaction: the step runs before any migration, in its own
transaction-free statement). The DSN no longer carries it.

R-V2. THE PIN. `TestReadConnectionOpenedUnderWriterAnswersAtOnce`: a
write transaction held open on the write pool; a fresh read-pool
connection opened and queried: RED today (busy timeout, 30 s), GREEN
after (under a second). The test sets a short busy timeout so the red
is quick.

R-V3. THE OTHER PRAGMAS stay in the DSN untouched (`foreign_keys`,
`journal_mode`, `busy_timeout`, the synchronous setting): none takes
the write lock at open; each named in the design with the reason.

## 3. Out of scope

The Postgres engine (its own plumbing), the template helper (landed).
