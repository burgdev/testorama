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

R-V1. THE PRAGMA LEAVES THE READ POOL. `openSQLite` builds two DSNs: the write pool's keeps `_pragma=auto_vacuum(INCREMENTAL)` (the driver runs it before `journal_mode(WAL)`, so a fresh file is created INCREMENTAL as today); the read pool's drops it, so opening a read connection never takes the write lock. The setting lives in the file header: removing it from the read DSN changes no existing database (an INCREMENTAL file stays INCREMENTAL; a plain VACUUM keeps it). `Migrate`'s one-time conversion stays unchanged as the safety net for files still NONE (pre-change files, or a fresh file first touched by a read connection). A pragma in Migrate before the migrations is rejected: whether the setting is still changeable once `journal_mode(WAL)` has written page 1 is version-dependent (fixed on 3.37 and on the embedded 3.54.1 through the driver, code review round 1 oracle 4; changeable on the empty file with the 3.50.6 CLI), and the write DSN needs no such dependence — the driver runs its pragma before any page is written.

R-V2. THE PINS. (a) `TestReadConnectionOpenedUnderWriterAnswersAtOnce`: a file migrated and closed; reopened WITHOUT Migrate (both pools empty; `openSQLite` does not ping); a write transaction begun on the write pool (`_txlock=immediate` takes the lock at BEGIN); under it, a read-pool query (its connection opens now) answers within a second with no error. A watchdog fails the test at 2 s; the transaction rolls back in cleanup so the stalled open drains. No product seam. The mutant that puts the pragma back in the read DSN reds it. (b) the fresh-file scenario: `PRAGMA auto_vacuum` is 2 after the write pool's first table, before any Migrate. The mutant that drops the pragma from the write DSN reds it, and Migrate's conversion would hide that mutant, so the pin runs before Migrate.

R-V3. THE OTHER PRAGMAS stay in both DSNs: `busy_timeout`, `foreign_keys`, `synchronous`, `cache_size`, `mmap_size` and `journal_size_limit` are connection-local settings that touch no page; `journal_mode(WAL)` is persistent but on a file already in WAL it is a no-op that takes no lock (the finding's scratch 1 shows all seven green under a held write lock); it writes page 1 only when it creates a fresh file, when no writer can hold that file.

Comments (VERBATIM-TRIVIAL, for the implementer). The DSN comment at `openSQLite` ("on a database created before this change the connection-level pragma is inert until Migrate's one-time VACUUM…") and Migrate's conversion comment ("Fresh databases carry the flag from creation (openSQLite's DSN)") are both rewritten to say "the write pool's DSN". The new comment states WHY the read DSN omits the pragma: it takes the write lock at open (cite this change).

## 3. Out of scope

The Postgres engine (its own plumbing), the template helper (landed).

## 4. The read-DSN mirrors (the master's line, 2026-12-03)

Six test helpers mirror the read pool's DSN "so drift is visible", each
in its package's `lint_resources_z*_internal_test.go`: `z7ReadDSN` in
`internal/auth`, `internal/ingest`, `internal/config` and `internal/ops`,
`z5ReadDSN` in `internal/triage`, `z1ReadDSN` in `internal/server`. Each
drops the auto-vacuum pragma with the read DSN, in task 1's zone.
`internal/ingest`'s `z7WriteDSN` (`z7ReadDSN` plus `_txlock=immediate`)
mirrors the WRITE pool's DSN: it keeps the pragma and no longer derives
from the read mirror alone. The `warmReadPool` workarounds are not this
change's: the one landed in `internal/server`'s `it_plugin_*_test.go`
(the seed-trigger oracles' harness control) stays; the db-template
routing lane's copy (`internal/triage/consumer_test.go`) is that lane's.

