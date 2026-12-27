## ADDED Requirements

### Requirement: The phone lists share one row for Sort and Group by

Below 1024 the filter bar of Test runs, Test cases and Defects SHALL hold Sort,
Group by and the list's quick filters in ONE row, in that order, by position and
by keyboard. Test cases has no Sort, so Group by leads. The row SHALL be one
line, as the registry's quick row is and where `TorFilterBar`'s rows otherwise
wrap: wider than the page it SHALL scroll sideways, its edge SHALL fade only
while more lies on that side, and on a fine pointer a vertical wheel over it SHALL
scroll it sideways and pass on to the page at its end. No list SHALL give Sort or Group by a row of its
own, and none SHALL fold them behind a button. On Test runs Sort SHALL stand in
the row whenever no grouping is set, also while the list loads, when it is empty
and when its filter is refused; under a grouping it SHALL NOT render. On Test
cases Clear SHALL stay in view at the row's end. On Test cases an active quick
filter SHALL stand clear of the row's fade, and so SHALL a control the keyboard
reaches. A press SHALL NOT scroll the pressed filter away for another active
one. With no filter on the row SHALL open at its start. On arrival with
several quick filters on, the row SHALL show them all whole where they fit
between its fades; where they do not, it SHALL show whole the pressed pills,
or with no pill on the first pressed saved chip. From 1024 up the rows SHALL stay
as they were. The report SHALL keep its own rows for Group by and Sort.

#### Scenario: The first row on a phone
- **WHEN** the three lists render at 390 and at 360 on a touch screen with the
  seeded project and no filter
- **THEN** the first test run starts at most 250 px from the top of the screen, the
  first test case at most 260 and the first defect at most 270; with Sort or Group by on a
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
minimum width, and a run without chips SHALL show no gap for them. A control in
the row's `actions` part (Unassigned runs) MAY take one line more. The rows inside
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
the run. While a picker is open, a tap outside it
on a row, its control apart, SHALL close the picker and do nothing else:
neither that row nor its reference opens a run. Enter or Space on the focused row SHALL open the run; a key pressed on the
control or in its picker SHALL NOT. The control SHALL NOT be part of the row's name. From 1024 up the table
SHALL stay.

#### Scenario: Assigning on a phone
- **WHEN** the reader opens Unassigned runs at 390, taps a row's milestone control
  and picks a milestone
- **THEN** the control was on the screen without scrolling sideways, the address
  did not change, the row leaves the list and the tab's count is one lower

#### Scenario: Opening a run
- **WHEN** the reader taps a row beside its control
- **THEN** that run's report opens

#### Scenario: The keyboard
- **WHEN** the reader focuses a row's milestone control at 390 and presses Enter
- **THEN** the picker opens and the address does not change; with the row's key
  handler reading its control's keys the run's report opens instead
