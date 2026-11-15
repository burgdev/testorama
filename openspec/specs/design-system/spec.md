# design-system Specification

## Purpose
TBD - created by archiving change fix-b2-tokens. Update Purpose after archive.
## Requirements
### Requirement: Status text meets AA on its fill

The system SHALL render every status fill/text pair at a contrast ratio
of at least 4.5:1 in both themes.

#### Scenario: The passed count on Allure green

- **WHEN** a passed capsule renders its count on the Allure-parity green
- **THEN** the text pair measures at least 4.5:1 (dark ink, not white)

### Requirement: Charts read the declared ramp

The system SHALL paint non-status chart series from the declared
categorical ramp, never a library default palette.

#### Scenario: A multi-series metric line chart

- **WHEN** a metric line chart renders three non-status series
- **THEN** each series takes its color from the declared categorical
  ramp in declaration order

