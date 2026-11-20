# ui-nav Specification

## Purpose
TBD - created by archiving change add-ui-nav. Update Purpose after archive.
## Requirements

### Requirement: TestOps-informed navigation and project flow
The web UI SHALL use user-facing vocabulary Test cases / Test runs / Defects with
TestOps nav ordering, provide a project-selection landing and prominent top-bar
selector, replace the filter affordance with a chip-pair builder popover, and
deepen the defects overview with provenance and per-test run health bars.

#### Scenario: First open with several projects
- **WHEN** a user opens the UI with no project in the URL and multiple projects
  exist
- **THEN** a project-selection landing lists them (recent activity + counts) and
  choosing one routes to Test cases

#### Scenario: Chip filter builder
- **WHEN** a user clicks + in the filter bar and picks field Status, then values
- **THEN** the condition renders as a field chip + value chip pair, the popover
  offers search + checkbox values + a No-value toggle, and the underlying RSQL
  round-trips through saved filters and URL state as before
