## ADDED Requirements

### Requirement: Per-run history collapse

The History tab SHALL show at most one entry per testrun (the latest
attempt of the case in that run), with the retry count as a marker
and the current run's entry identified; per-attempt detail remains in
the Retries tab. The collapsed set is the default view, and each
run's earlier attempts SHALL be expandable in place (the attempt-count
marker toggles them).

#### Scenario: A retried case across two runs

- **WHEN** a case has 8 attempts in the current run and 3 in the
  prior run
- **THEN** the History tab lists 2 entries (one per run), each
  carrying its attempt count, and the tab badge reads the same count
  as the list

#### Scenario: The retries are sometimes of interest

- **WHEN** the viewer clicks a run entry's attempt-count marker
- **THEN** that run's earlier attempts expand inline under the entry
  (collapsed again by re-clicking the marker)

### Requirement: Per-variant matrix collapse with base highlight

The Matrix tab SHALL show one row per parameter combination (the
latest attempt), never a duplicate of the base combination, and the
base/current combination's row SHALL be visually highlighted as the
current version. The tab badge SHALL count the rendered rows.

#### Scenario: A two-value parameter with retries

- **WHEN** a case runs with fixation_light On and Off and the On
  combination has retries
- **THEN** the matrix shows exactly 2 rows, On highlighted as the
  current version (a visible marker + row emphasis, never color
  alone)

### Requirement: The columns menu anchored in view

The matrix columns picker SHALL anchor to its trigger and clamp
within the content area, never rendering under the navigation sidebar
or off-screen.

#### Scenario: Opening the columns menu near the left edge

- **WHEN** the viewer opens the columns menu at the table's left edge
- **THEN** the picker renders fully visible, anchored below its
  trigger, clear of the sidebar
