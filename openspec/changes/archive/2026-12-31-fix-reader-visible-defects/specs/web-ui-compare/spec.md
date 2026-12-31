## ADDED Requirements

### Requirement: The base menu of a defect compare lists every base it has read

In defect mode the base menu SHALL list every matching run the view has read for the open defect:
the rows of the walk's loaded pages and the rows that earlier walks of the same defect read, each
once, newest first, each under its own test name. The current base SHALL be marked wherever it is
one of them. Until the walk of the new base has answered, the menu SHALL list no row from an earlier
walk, and the trigger keeps the rule of "Defect mode in the shell". What was read for one defect or
project SHALL NOT be listed under another.

#### Scenario: A base picked from a later page

- **WHEN** the reader loads the walk's second page, sets a row of it as base, and the new walk
  answers with its first page alone
- **THEN** the menu lists that run under its test name, marked, in its place by date, beside the
  loaded rows and with no run twice; the menu of loaded rows alone reds the cell

#### Scenario: The new walk is still out

- **WHEN** the reader sets a new base and the new walk has not answered
- **THEN** the menu lists no run of the former walk

#### Scenario: Another defect

- **WHEN** the compare moves to another defect without leaving the page
- **THEN** the menu lists no run read for the former defect; the memory kept across defects reds
  the test
