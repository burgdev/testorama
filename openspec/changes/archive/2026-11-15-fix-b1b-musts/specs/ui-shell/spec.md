# ui-shell Specification

## ADDED Requirements

### Requirement: Actions render with the button system

The system SHALL render every user-facing action control through the
app's button classes with defined styles (tokens, states, focus), not
browser defaults.

#### Scenario: The Milestones tab's main actions

- **WHEN** the Milestones tab renders its Re-derive and New milestone
  actions and its archived toggle
- **THEN** each carries the app's button or toggle styling with visible
  focus states in both themes

### Requirement: Compare values readable at compact

The system SHALL keep base and current property values fully readable on
compact viewports, stacked as labelled full-width rows when the side-by-
side chips would truncate.

#### Scenario: A long property value at 390

- **WHEN** a compare properties diff renders a value longer than the
  chip width at 390
- **THEN** the base and current values render as full-width labelled
  rows with no mid-value truncation
