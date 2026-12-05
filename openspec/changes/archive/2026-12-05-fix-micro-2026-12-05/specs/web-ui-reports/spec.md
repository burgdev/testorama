## ADDED Requirements

### Requirement: The run-summary sheet's trend carries no legend at the compact tier

The run overview's Trend chart SHALL render no legend at the compact
tier (640px and below, `lib/viewport`): inside the sheet's trend body
the five verdict words wrap and the second row paints over the plot's
top y-axis label (390, both themes). Above the compact tier the legend
SHALL render as before. The x-axis labels SHALL be unchanged at every
tier. The chart SHALL be re-mounted when the viewport tier changes, so
a legend already drawn cannot outlive the option that dropped it.

#### Scenario: At 390

- **WHEN** the run-summary sheet opens at 390 in either theme
- **THEN** no legend renders above the plot and the top y-axis label
  is unobstructed

#### Scenario: At 820 and 1440

- **WHEN** the overview renders at 820 (the sheet) and at 1440 (the
  pane), in either theme
- **THEN** the five-word legend renders on one row as before this
  change, and the x-axis label reads as before

#### Scenario: A window narrowed across 640 with the sheet open

- **WHEN** the viewport moves from the narrow tier to the compact tier
  while the sheet is open
- **THEN** the trend re-mounts without its legend
