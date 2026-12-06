## ADDED Requirements

### Requirement: An audit write is bounded

The audit writer SHALL bound each row write with its own budget on the
caller's context, keeping the context's values. A row the write pool
cannot serve within the budget SHALL be given up: the failure SHALL be
logged with the action named and the action SHALL be counted, as every
failed audit write is, and the audited operation SHALL be neither
failed nor pinned by the wait. The writer stays best-effort.

#### Scenario: A starved write pool

- **WHEN** every connection of the write pool is held elsewhere and an
  audited operation asks for its row
- **THEN** the audit write returns within the budget, the operation's
  answer is not delayed past it, and the log names the lost row's
  action
