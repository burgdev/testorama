## ADDED Requirements

### Requirement: A connection opened under a writer does not stall

Opening a SQLite connection SHALL NOT take the database's write lock:
no pragma executed at connection open SHALL require it; a setting that
does (auto-vacuum) SHALL be applied once by the migration step on its
own connection, where the lock is already held. A read connection first
opened while a write transaction is open SHALL answer its query without
waiting for the busy timeout.

#### Scenario: A reader opens under a writer
- **WHEN** a write transaction is open and a new read-pool connection
  runs its first query
- **THEN** the query answers within a second and no `SQLITE_BUSY` is
  raised

#### Scenario: A database migrated before this change
- **WHEN** the migration step runs on a database created with the
  per-connection setting
- **THEN** the step applies the auto-vacuum setting once and later
  connections inherit it from the file
