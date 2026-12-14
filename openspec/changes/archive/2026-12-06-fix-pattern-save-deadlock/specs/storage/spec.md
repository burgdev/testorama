## ADDED Requirements

### Requirement: The write pool's one connection is never awaited twice

The SQLite write pool SHALL keep exactly one open connection (the
single serialized writer). A call that holds that connection in an open
transaction SHALL NOT issue a statement on the write pool outside that
transaction (directly, or through a writer bound to the pool such as the
audit writer) before the transaction has committed or rolled back: such
a statement waits for a second connection that cannot be granted while
the transaction holds the only one. An audit row such a call writes
SHALL go either through the transaction itself or, collected inside
it, after its commit on the same call's context — never through the
read pool (which cannot write under the lock the transaction holds from
its BEGIN) and never by widening the pool. A pattern save's
claim-release rows take the second road.

#### Scenario: A save that releases a claim completes

- **WHEN** a pattern save splits an occurrence off a defect, the split-off shape's registry claim on that defect is deleted inside the save's transaction, and the transaction commits
- **THEN** the save answers its result, and its audit row for the released claim is written after the commit

#### Scenario: Nothing waits behind a pattern save's transaction

- **WHEN** a pattern save holds the SQLite write pool's connection in an open transaction
- **THEN** no statement is issued on the write pool outside that transaction until it has committed or rolled back
