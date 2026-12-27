## ADDED Requirements

### Requirement: The held report opens whole and names its reference once

Below 1024 the tests pane SHALL show nothing while the run's read is held, and
the first frame that shows it SHALL show the tree open to the first failure,
whole; the report head's fact line SHALL carry the run's external reference
only when the run has a title that differs from it.

#### Scenario: the run's read held at 390

- **WHEN** the report opens at 390 and the run's read is held
- **THEN** nothing in the tests pane is visible
- **AND** when the read answers, the first frame that shows the pane shows the
  whole opened tree, with no shorter paint before it

#### Scenario: the reference differs from the title

- **WHEN** a run has a title that differs from its external reference
- **THEN** the fact line's first fact after the chips is the reference,
  with its full text in its title

#### Scenario: the reference is the title

- **WHEN** a run's external reference equals its title, or the run has no title
- **THEN** the fact line carries no reference fact
