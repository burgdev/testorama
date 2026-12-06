# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: Grouped views align and reconcile

The grouped list SHALL render the group summary on the same columns as its rows, with the group's WHOLE sums (every run the group holds, the number a complete walk of its rows reaches) and a rate that matches those sums; a group shown in pages SHALL name its whole count and how many rows it still holds. Under latest-per-group the sums SHALL be the selected runs'. Row badges SHALL not shift the data columns.

#### Scenario: The group summary

- **WHEN** a group of four runs renders
- **THEN** its counts equal the rows' sums and its columns align with the rows' columns

#### Scenario: A paged group keeps the whole truth

- **WHEN** a group of 42 runs is expanded to its first 10 rows
- **THEN** its header reads the sums of all 42 and its control reads "Show 32 more"

## ADDED Requirements

### Requirement: The Test runs list nests its groups by level

Under a grouping of two or three levels the Test runs list SHALL render one collapsible header per level (each deeper level indented one `--tor-space-4` step) with the reconciled counts and rate of the runs beneath it, and SHALL fetch a leaf group's rows with the composed filter of every ancestor level's predicate AND the active filter. Latest per group SHALL apply at the leaf level. The list's grouping control SHALL sit in its `TorFilterBar` quick slot, not in the page header's action row.

#### Scenario: A leaf under two levels

- **WHEN** the list groups by `verdict,env.os` and the viewer opens `failed › linux`
- **THEN** the rows fetched carry `verdict==failed` AND `env.os==linux` AND the active filter, and the header counts equal the rows' sums

#### Scenario: The control sits with the filters

- **WHEN** the Test runs list renders at 1440
- **THEN** the Group by control renders in the filter bar's quick row and the page header's action row carries no grouping control

### Requirement: An expanded group renders in pages and prefetches

An expanded group SHALL render its first 10 rows followed by a `TorLoadMore` reading "Show n more" (n the group's run count minus the rows shown; a press reveals loaded rows first and fetches on when they run out). A collapsed group header SHALL start its row fetch on pointer enter after a 120 ms dwell and at once on focus, with one prefetch in flight at a time, the answer kept in the list's group-row cache.

#### Scenario: A 42-run group

- **WHEN** the viewer expands a group of 42 runs
- **THEN** 10 rows render and the control reads "Show 32 more"

#### Scenario: Hover starts the fetch once

- **WHEN** the pointer rests 120 ms on a collapsed group's header
- **THEN** that group's row request starts before any click, and a pointer sweeping across five headers starts at most one request

### Requirement: The grouped list tells whole truths

The Test runs list SHALL request whole groups: it SHALL send `top` only when the URL carries it, so a group header's count and the page's count line SHALL equal the runs a viewer sees on expanding it. A group header's total pills SHALL render on one line at 1024 and up, the RUN TOTALS column sizing to the header's pills; below 1024 the two-line row form SHALL carry them on their own line. The groups note SHALL count the groups returned against the page's group total.

#### Scenario: The header matches the rows

- **WHEN** the list groups the 42 visible runs of a project by verdict at the default URL
- **THEN** the count line reads "42 test runs in 1 group", the group header reads 42, and a complete walk of the group shows 42 rows (10, then "Show 32 more")

#### Scenario: An explicit top keeps its meaning

- **WHEN** the URL carries `?top=10`
- **THEN** each group's counters cover its newest 10 runs, the server's documented meaning

#### Scenario: The totals stay on one line

- **WHEN** a group header with five non-zero totals renders at 1024
- **THEN** its pills occupy one line inside the RUN TOTALS column
