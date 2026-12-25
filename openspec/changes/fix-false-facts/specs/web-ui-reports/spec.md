# web-ui-reports Specification (delta)

## ADDED Requirements

### Requirement: The report's two panes state one run
The report's overview pane SHALL take the run's facts (the name, the verdict,
the start time, the duration, the totals, the environment and the executor)
from the same read of the test run as the left pane's head, so the two panes
never differ: not after a switch to another run, and not while a live run
moves. On a switch the overview SHALL never show the previous run's facts under
the new run's address; until the new run is read it shows its loading state.
The trend SHALL be read again for the new run.

The report SHALL state one time for a run, named for what it is: "started" and
the run's start in both panes. A run without a start (no result carried a time)
SHALL read "created" and the time the server registered it in both panes, never
"started" and never "uploaded". Where that time differs from the start, the
overview's time SHALL carry it in its title ("created …"); it is not printed as
a second time.

#### Scenario: Start and upload differ
- **WHEN** a run started on Oct 21 is uploaded on Dec 3 and its report opens
- **THEN** both panes read "started" with the Oct 21 time and no visible text
  names Dec 3; printing the upload time in the overview reds the cell

#### Scenario: A run without a start
- **WHEN** the report of a run with no results opens
- **THEN** both panes read "created" with the same time and neither says
  "started" or "uploaded"

#### Scenario: The switch to another run
- **WHEN** the overview of a failed run is open and the reader opens a passed
  run through a bar of the trend or through the run switcher
- **THEN** the overview's name, verdict, start time and totals are the passed
  run's, as in the left head; reading the run only when the overview mounts
  reds the cell

#### Scenario: A live run moves
- **WHEN** the report of a live run without results is open on its overview and
  a failed result arrives
- **THEN** both panes change to "failed" without a reload, and the overview's
  totals count the result

### Requirement: The report's pager counts tests, never attempts
The report's pager SHALL walk and count the tests the left pane lists, one per
test case, each at the place of its last attempt in the active order. An
earlier attempt SHALL have no place of its own: while one is open the pager
reads its test's position, and Previous and Next step from there. The total
SHALL be the number of tests under the active filter. When the page holds only
a part of the run, the total without a filter SHALL be the run's own count of
tests. With a filter the total SHALL be the exact number when every result the
filter selects is loaded, and else the number loaded so far followed by "+"
("4 / 312+"), which says at least that many.

#### Scenario: A run with a retry
- **WHEN** a run of 10 tests holds 11 attempts, its tests stand in one
  ungrouped list, and the reader opens the rows one after the other
- **THEN** the pager reads "1 / 10" to "10 / 10", each position equal to the
  number printed on the row; walking the attempts reds the cell ("5 / 11" on
  row 4)

#### Scenario: An earlier attempt is open
- **WHEN** the reader opens the earlier attempt of the test on row 3 from its
  Retries tab
- **THEN** the pager reads "3 / 10" and Next opens the test on row 4

#### Scenario: More results than the page loads
- **WHEN** a run holds 4,000 tests and the page has loaded 500 results
- **THEN** without a filter the total reads 4,000, and under a filter whose
  results are not all loaded it ends in "+"; printing the loaded number as the
  total reds the cell
