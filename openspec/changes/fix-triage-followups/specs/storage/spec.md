## ADDED Requirements

### Requirement: A pattern save locks its defect rows before its pattern row

A pattern save's transaction SHALL hold the row lock of every
`defects` row it writes that a live attach can also lock before it
writes an existing `custom_patterns` row: the deprecated per-defect
verb's save and clear, a custom pattern's edit or delete, a plugin
rule's accept and revoke, and a merge's broaden alike. The lock SHALL
be taken with a portable statement on every supported engine and SHALL
write no value and emit no event. The live attach's order (the defect
row, then the pattern row) is the family's one order.

#### Scenario: A narrowing save and a live attach do not deadlock

- **WHEN** on Postgres a live attach holds the defect row of a shape a
  narrowing save is splitting off, and the save starts
- **THEN** the save waits for the defect row before locking its pattern
  row, the live attach's pattern bump succeeds, both transactions
  commit, and neither is aborted as a deadlock

#### Scenario: The pattern row is never locked first

- **WHEN** a pattern save waits for a defect row another transaction
  holds
- **THEN** a third transaction can still lock that save's pattern row:
  the save has not written it
