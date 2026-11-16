# ui-shell Specification

## ADDED Requirements

### Requirement: The run totals render one line

The run overview SHALL render the run's totals as a single row of
status chips (SVG status glyphs, optically centered, with counts),
labeled "Run totals", without a second per-group visual line.

#### Scenario: The overview's totals at a glance

- **WHEN** the run overview renders its totals section
- **THEN** one chip row shows every outcome with its count and a
  centered icon, under the "Run totals" label
