## ADDED Requirements

### Requirement: The write pool's one connection is never awaited twice

The SQLite write pool SHALL keep exactly one open connection (the
single serialized writer). Code that holds that connection in an open
transaction SHALL NOT issue any other statement on the write pool
before that transaction has committed or rolled back: a second
connection cannot be granted while the transaction holds the only one,
and a statement waiting for it blocks the request until its context
ends. An audit row that a transaction's work would write SHALL be
collected inside the transaction and written after its commit, on the
same call's context — never through the read pool (which cannot write
under the lock the transaction holds from its BEGIN) and never by
widening the pool.

#### Scenario: A save that releases a claim completes

- **WHEN** a pattern save splits an occurrence off a defect, the split-off shape's registry claim on that defect is deleted inside the save's transaction, and the transaction commits
- **THEN** the save answers its result, and its audit row for the released claim is written after the commit

#### Scenario: Nothing waits behind an open transaction

- **WHEN** the server holds the SQLite write pool's connection in an open transaction
- **THEN** no statement is issued on the write pool by that call until the transaction has committed or rolled back
