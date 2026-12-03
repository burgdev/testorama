# Proposal: fix-sqlite-auto-vacuum-lock

## Why

`openSQLite` (`internal/db/db.go`) applies `PRAGMA auto_vacuum =
INCREMENTAL` in the DSN of EVERY connection it opens. That pragma takes
the database's write lock: a read-pool connection opened lazily while a
write transaction is open waits out the 30 s busy timeout and fails
`SQLITE_BUSY`. Fresh migrations never showed it (Migrate opens the pool
first); the db-template routing found it (`TestDetectorCapThreeSurfaces`
red on a copied database), proven pragma by pragma
(`$HOME/.tmp-ci/dbt-t-logs/finding-auto-vacuum-lock.md`). It bites
production: any read connection first opened during a write transaction
stalls 30 s and errors.

## What changes

- The pragma is applied ONCE, by the migration step, on the schema
  connection (where the write lock is already held), never in the
  per-connection DSN; the setting persists in the database file.
- The DSN keeps every other pragma as is.
- A pin: a read connection first opened during an open write transaction
  answers within a second (red on today's tree, green after).

## Impact

`internal/db/db.go`, `internal/db/migrate*.go` (the migration step's
pragma list), the pin. Behaviour: a connection opened under a writer no
longer stalls; `auto_vacuum` stays as the file's setting.
