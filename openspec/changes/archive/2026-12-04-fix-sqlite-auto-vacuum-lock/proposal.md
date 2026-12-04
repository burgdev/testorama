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

- The pragma leaves the read pool's DSN; the write pool keeps it (fresh files are created INCREMENTAL, as today); the setting persists in the file.
- The write pool's DSN keeps every pragma as is; the read pool's DSN drops
  only the auto-vacuum one (the other seven take no lock at open).
- Two pins: a read connection first opened during an open write
  transaction answers within a second (red on today's tree, green
  after), and a fresh file is created incremental before any
  migration runs (its mutant: the pragma gone from the write DSN).

## Impact

`internal/db/db.go` (the two DSNs, the comments at the DSN and at Migrate's conversion), `internal/query/querycount_test.go`'s `sqliteTestReadDSN` and the six read-DSN mirrors of design 4 (each dropped in lockstep), the pins. Behaviour: a connection opened under a writer no longer stalls; `auto_vacuum` stays as the file's setting.
