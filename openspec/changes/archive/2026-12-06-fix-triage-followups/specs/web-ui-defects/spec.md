## ADDED Requirements

### Requirement: A pattern row's unique violation answers the dedup 409 on every engine

A pattern-row write's unique violation of the active-pair index SHALL
be recognised on every supported engine and SHALL answer the dedup
409 naming the holder when the re-probe finds one (a custom pattern's
create or edit, the deprecated per-defect verb's save, a plugin rule's
accept). The violation SHALL undo only its own statement: the save's
transaction stays usable, and the re-probe that names the holder never
runs inside an aborted transaction. A merge whose broaden loses the
pair SHALL skip the broaden with reason `pattern-conflict` on every
engine and SHALL hold the merge.

#### Scenario: A racing create on Postgres

- **WHEN** two transactions create the same active pair and the
  loser's insert meets the winner's committed row
- **THEN** the loser answers 409 naming the winner, never a 500

#### Scenario: The merge's broaden loses the pair

- **WHEN** the merged pair collides with an active pattern committed
  while the merge runs
- **THEN** the merge succeeds with reason `pattern-conflict` and its
  source is voided, on every engine

### Requirement: A pattern verb's write transaction is bounded

Every pattern verb's write transaction SHALL run under one budget from
its begin to its commit (the deprecated per-defect save and clear, a
custom pattern's create, edit and delete, a plugin rule's accept and
revoke, a merge). Past the budget the transaction SHALL roll back,
nothing SHALL change, and the verb SHALL answer 503
`pattern-save-timeout` with a retry guidance. The audit rows written
after the commit SHALL ride the caller's context. A cancel of the
caller's own context SHALL keep the answer it has today.

#### Scenario: The save waits past the budget

- **WHEN** a pattern save waits for the database longer than the
  budget and the caller's context is live
- **THEN** the transaction is rolled back, the pattern and the defect
  are unchanged, and the answer is 503 `pattern-save-timeout`
