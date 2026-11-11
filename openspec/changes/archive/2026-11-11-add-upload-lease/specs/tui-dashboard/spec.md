## ADDED Requirements

### Requirement: Uploading state word

The TUI SHALL render the uploading state word for a warm-leased live
run everywhere it renders a run's lifecycle word (runs table life
column, run detail chips): `uploading` (the live accent), not `live`.

#### Scenario: The TUI word for a leased run

- **WHEN** a live run carries a warm upload lease
- **THEN** the runs table life column and the detail chips read
  uploading with the pulsing dot grammar
