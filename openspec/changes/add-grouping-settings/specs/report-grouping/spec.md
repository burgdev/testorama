## ADDED Requirements

### Requirement: Grouping tabs come from settings

The grouping tabs offered by the report and run-detail tree surfaces are
the project's `grouping_options` setting, in order — never a hard-coded
set. Absent the setting, exactly one tab exists: Suites.

#### Scenario: Settings-driven tab list

- **WHEN** a project sets `grouping_options` to `["behaviors","suites"]`
- **THEN** the report tree and run-detail tree offer exactly Behaviors
  and Suites tabs, in that order, and no other grouping tabs render

#### Scenario: Default is Suites only

- **WHEN** the setting is absent or empty
- **THEN** exactly one grouping tab renders: Suites

#### Scenario: Invalid values refused honestly

- **WHEN** the setting names an unknown grouper or contains duplicates
- **THEN** the settings write is refused with the accepted-grouper list

### Requirement: Unknown levels never render

Tree building drops parent levels whose label is unknown or absent —
matching the vendored Allure report's tree builder — instead of
synthesizing "unknown" nodes.

#### Scenario: Missing intermediate label

- **WHEN** a result carries labels for a deeper level but not an
  intermediate one of the active grouping (e.g. Behaviors with a story
  but no feature)
- **THEN** no node named "unknown" (any casing) is produced and the
  result attaches to its nearest known ancestor

#### Scenario: Pinned across groupers

- **WHEN** the conformance fixture with missing intermediate labels runs
- **THEN** zero unknown-named nodes exist in every grouping kind
