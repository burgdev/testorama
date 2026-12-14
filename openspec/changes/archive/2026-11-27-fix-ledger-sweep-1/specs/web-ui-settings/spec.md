# web-ui-settings Specification (delta)

## ADDED Requirements

### Requirement: The suggestions rows keep a gap between their columns

Each suggestions row in the detection policy's chain SHALL keep a gap between its confidence text and its actions at every width, so that the longest type id never touches a button.

#### Scenario: The longest type id at 1440

- **WHEN** a suggestion row carries the type `plugin:long-named-plugin-for-triage` at 1440
- **THEN** its confidence text and its Move up button are separated by a visible gap in both themes
