## ADDED Requirements

### Requirement: A connection opened under a writer does not stall

A SQLite read-pool connection SHALL NOT take the database's write lock when it opens: no pragma in the read pool's DSN SHALL require it. The auto-vacuum setting SHALL be applied by the write pool's single connection (so a fresh file is created INCREMENTAL) and SHALL persist in the file header. A read connection first opened while a write transaction is open SHALL answer its query without waiting for the busy timeout.

#### Scenario: A reader opens under a writer
- **WHEN** a write transaction is open and a new read-pool connection
  runs its first query
- **THEN** the query answers within a second and no `SQLITE_BUSY` is
  raised

#### Scenario: A fresh file is created incremental
- **WHEN** a new SQLite file's first connection is the write pool's and its first table is created through it, with no Migrate conversion run
- **THEN** `PRAGMA auto_vacuum` reads 2

#### Scenario: An existing database keeps its setting
- **WHEN** a file whose header reads INCREMENTAL is opened by this build and served
- **THEN** `PRAGMA auto_vacuum` still reads 2, and a file still NONE converts once through Migrate as before
