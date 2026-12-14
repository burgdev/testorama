# ui-shell Specification

## ADDED Requirements

### Requirement: Grouping picks any dimension with autocomplete

The test runs (and dashboards) grouping picker SHALL offer the
property, label, and environment dimensions with typed autocomplete
search, following the unified filter picker's patterns.

#### Scenario: Grouping by an environment property

- **WHEN** the owner types an environment property name in the grouping
  picker
- **THEN** the runs group by that property's values

### Requirement: Grouped views align and reconcile

The grouped list SHALL render the group summary on the same columns as
its rows, with sums that reconcile with the rows shown and a rate that
matches those sums; row badges SHALL not shift the data columns.

#### Scenario: The group summary

- **WHEN** a group of four runs renders
- **THEN** its counts equal the rows' sums and its columns align with
  the rows' columns

### Requirement: Latest-per-group drives the statistics

When latest-per-group is selected, the system SHALL make the group and
global statistics reflect the selected runs, including when the last
run was.

#### Scenario: The global header under latest-per-group

- **WHEN** latest-per-group is active
- **THEN** the global count and the last-run recency describe the
  selected latest runs only

### Requirement: Cards and tables

The test runs list SHALL offer card and table views, persisted per
user; the dashboards SHALL support the same grouping dimension.

#### Scenario: Switching to cards

- **WHEN** the owner picks the card view on the test runs list
- **THEN** the runs render as summary tiles and the choice persists

### Requirement: Scrolling tables show the edge that holds more

The scrolling list tables SHALL render a visible right-edge fade
while more columns wait past it, and no fade at rest; the fade SHALL
be visible over plain rows, not only over colored content (the
Block-0 round-2 must B0R2-02: the mask keyed the right edge but
revealed the pane's own background color under the rows).

#### Scenario: A narrow table at scroll-0

- **WHEN** a scrolling table overflows at scroll-left 0
- **THEN** a right-edge fade renders over the scrolled content and
  no fade renders when nothing waits past an edge

### Requirement: The filter bar holds one height at rest

An empty filter bar SHALL render exactly one control-height row,
reserving no chip band (the Block-0 round-2 must B0R2-03: the ~40px
empty band above the input on every filterable route).

#### Scenario: The compact filter bar with no conditions

- **WHEN** the block-layout filter bar renders with no filter tokens
- **THEN** the bar occupies a single 32px row and grows only with
  chips
