## ADDED Requirements

### Requirement: The phone lists share one row for Sort and Group by

Below 1024 the filter bar of Test runs, Test cases and Defects SHALL hold Sort,
Group by and the list's quick filters in ONE row, in that order, by position and
by keyboard. Test cases has no Sort, so Group by leads. The row SHALL be one
line: wider than the page it SHALL scroll sideways, and its edge SHALL fade only
while more lies on that side. No list SHALL give Sort or Group by a row of its
own, and none SHALL fold them behind a button. On Test runs Sort SHALL stand in
the row whenever no grouping is set, also while the list loads, when it is empty
and when its filter is refused; under a grouping it SHALL NOT render. On Test
cases Clear SHALL stay in view at the row's end. From 1024 up the rows SHALL stay
as they were. The report SHALL keep its own rows for Group by and Sort.

#### Scenario: The first row on a phone
- **WHEN** the three lists render at 390 and at 360 on a touch screen with the
  seeded project and no filter
- **THEN** the first test run starts at 250 px or above, the first test case at
  260 or above and the first defect at 270 or above; with Sort or Group by on a
  row of its own the list's first row starts lower and reds the cell

#### Scenario: One order on three lists
- **WHEN** the reader tabs through the row on Test runs, Test cases and Defects
- **THEN** focus walks Sort where there is one, then Group by, then the quick
  filters, and each stands right of the one before it

#### Scenario: A row wider than the page
- **WHEN** Test runs renders at 360 with two saved quick filters and three
  grouping levels
- **THEN** the row is one line, its last part is reached by scrolling it, the page
  does not scroll sideways, and a menu opened from the row is whole on the page

#### Scenario: Sort under a refused filter
- **WHEN** Test runs opens at 390 with a filter the server cannot read, and with
  one that matches nothing
- **THEN** Sort and Group by stand in the row; with Sort drawn by the list's body
  it is missing in both

### Requirement: A run row on a phone is at most three lines

Below 1024 a test run's row SHALL read its verdict, reference, start and duration
on the first line, and its title, triage chips, totals and rate after them. Chips
SHALL stand beside the title while they fit; the totals and the rate SHALL wrap
together, to the trailing edge. A row SHALL NOT take more than three lines at 390
and at 360 with one triage chip and five totals in the thousands. The title SHALL keep its
minimum width, and a run without chips SHALL show no gap for them. The rows inside
a group SHALL read the same.

#### Scenario: A large run
- **WHEN** a run with 4,000 results in four statuses and "untriaged 548" renders
  at 390
- **THEN** the title and the chip share the second line, the totals and the rate
  the third, and there is no fourth; with chips and totals in one block the row
  takes four lines

#### Scenario: A small run
- **WHEN** a passed run with one kind of total renders at 390
- **THEN** its row is two lines

### Requirement: Unassigned runs are run rows on a phone

Below 1024 the Unassigned runs of the Milestones page SHALL render as the Test runs
list's rows, each with its milestone control inside the page, and nothing SHALL
scroll sideways. On a touch screen the control SHALL take a tap in an area of at
least 44 by 44 px that lies inside its own row. A tap on the control SHALL open the
milestone picker and SHALL NOT open the run; a tap elsewhere on the row SHALL open
the run. The control SHALL NOT be part of the row's name. From 1024 up the table
SHALL stay.

#### Scenario: Assigning on a phone
- **WHEN** the reader opens Unassigned runs at 390, taps a row's milestone control
  and picks a milestone
- **THEN** the control was on the screen without scrolling sideways, the address
  did not change, the row leaves the list and the tab's count is one lower

#### Scenario: Opening a run
- **WHEN** the reader taps a row beside its control
- **THEN** that run's report opens

### Requirement: Load more in Unassigned runs brings the next runs

Load more SHALL ask for the runs after the last page by the cursor the server
returned, and SHALL append only runs that are not in the list. It SHALL leave when
no run is left. A page that fails SHALL keep the rows on screen, say that the next
runs did not load, and offer Load more again.

#### Scenario: Sixty unassigned runs
- **WHEN** a project has 60 unassigned runs and the reader presses Load more
- **THEN** 60 different runs are listed and the button is gone; with the first page
  asked again the list holds runs twice

#### Scenario: A run assigned before Load more
- **WHEN** the reader assigns one of the first 50 runs and then presses Load more
- **THEN** the other 59 are listed, none left out

#### Scenario: The next page fails
- **WHEN** the second request answers 500
- **THEN** the first 50 runs stay, a line says the next ones did not load, and Load
  more is offered
