# ui-shell — the space selector

## ADDED Requirements

### Requirement: The space selector
The app rail SHALL show a space selector ABOVE the Dashboards group,
exactly when the visibility-scoped projects listing spans more than one
space (a real space or the reserved `general` segment each count as
one). With one space there SHALL be no selector (the space still rides
every URL). The selector SHALL mark the current space (the route's own
segment, the current project's space for slug-healed URLs) and
switching SHALL navigate to the new space's landing page (member
projects + aggregate health). The collapsed (mini) rail keeps the
selector reachable as an icon button opening the same options.

#### Scenario: More than one space
- **WHEN** the projects listing spans spaces `Platform` and `Payments`
- **THEN** the rail shows the selector above Dashboards with the
  current space selected, and choosing `Payments` opens the Payments
  space landing

#### Scenario: One space
- **WHEN** every visible project lives in one space (or all are
  ungrouped)
- **THEN** no selector renders and project URLs still carry the space
  segment
