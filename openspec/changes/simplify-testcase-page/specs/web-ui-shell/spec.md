# web-ui-shell, the delta of simplify-testcase-page

## MODIFIED Requirements

### Requirement: The last-runs strip counts the true history

The strip's count line SHALL name the true collapsed run total: the
"N of M runs" form whenever the pane or limit clips a deeper history,
and the "N runs so far" form ONLY when the entire history is thinner
than the strip's limit. The "Last N runs" heading keeps its fitted-N
meaning.

Where the strip heads a section whose own heading carries the run count (the test
case page), the line SHALL read "oldest to newest" alone: the count is said once.

#### Scenario: A deep history under a small pane

- **WHEN** the history holds 12 runs and the pane fits 4 cells
- **THEN** the count line reads "4 of 12 runs" — never "4 runs so far"

#### Scenario: A young history

- **WHEN** the whole history holds fewer runs than the limit
- **THEN** the count line keeps the "N runs so far" form

#### Scenario: The strip under a counted heading

- **WHEN** the strip heads the test case page's "Runs 14" at 390
- **THEN** it reads "Last 4 runs" and "oldest to newest", and no "4 of 14 runs"

### Requirement: The last-runs labels disambiguate at compact

The strip's cell labels SHALL read the day alone on the first cell of each
day and the time alone on the cells that follow it on the same day. A day or
time label SHALL NOT be cut by its 76px cell. The full date and time SHALL
stand in the cell's hover title and accessible name. No
two labels under one day SHALL read identical: two runs inside one minute
disambiguate by the run-identity tail. A time that recurs on another day stays
the time: the day cell before it tells the two apart.

#### Scenario: Several runs share a day inside a multi-day window

- **WHEN** consecutive cells run on the same day
- **THEN** the day-change cell reads the day ("Nov 9") and the same-day
  cells the time ("21:37"), so a 76px cell never truncates the minutes
  away into identical labels

#### Scenario: Every run on its own day

- **WHEN** ten visible runs fall on ten days
- **THEN** each label is its day, whole ("Dec 17"), and each accessible name
  starts with it and says the time

#### Scenario: The same time on two days

- **WHEN** a case runs at 02:00 and at 14:00 on each of two days
- **THEN** the labels read the day, "14:00", the next day, "14:00", each whole

#### Scenario: Two runs inside one minute

- **WHEN** two visible cells share the same formatted label
- **THEN** the later cell prefixes its run identity (e.g. "#N ·"),
  keeping every visible label distinct
