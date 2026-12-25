# web-ui-shell Specification (delta)

## MODIFIED Requirements

### Requirement: The projects overview shows only project cards (owner round 2026-11-09)
The projects overview (cards view) SHALL render ONLY project cards; the
recent-runs rail SHALL NOT render on any install size. Each card SHALL
carry the project NAME as its hero element (the largest text on the
card), a pass-rate TREND CURVE derived from the project's recent runs
list (the per-project `/testruns` probe, newest first, capped at the
trend length; a lone dot when exactly one run plots; nothing before the
first run), and a CIRCLE: an SVG ring whose arc length is the latest
run's pass rate, whose hue is the latest run's verdict (status hues,
never intent), with the pass-rate number centered; the ring's aria-label
names the verdict so color is never the only signal. A project with no
runs renders the empty ring and the honest "no runs yet" state. The
list view (the projects table) keeps its columns, their order and their
data (a virtual project's number of runs, which the listing does not carry,
reads the empty mark); the pass rate's column is headed "Latest pass rate". The words
around every rate follow "A pass rate names the run it comes from".

#### Scenario: No recent-run cards anywhere

- **WHEN** the overview renders with two or more projects that have
  runs
- **THEN** no recent-runs section or recent-run card renders

#### Scenario: The card anatomy (name hero, curve, circle)

- **WHEN** a project with runs renders as a card
- **THEN** the name is the hero text, the ring shows the latest pass
  rate with the verdict hue class, and the curve plots one point per
  run with a pass rate, oldest to newest

#### Scenario: The trend derives from the runs list

- **WHEN** the overview loads
- **THEN** each project is probed once at `/testruns` with
  `limit=12&order=created:desc`, and the plotted points are that list's
  pass rates reversed (oldest → newest); runs with zero results never
  plot

## ADDED Requirements

### Requirement: A pass rate names the run it comes from
A pass rate written as a sentence on the projects overview or a space's page SHALL
say that it is the latest run's and how many tests that run holds, in one form
built by one helper: "Latest run 100% (4 tests)", one test reading
"(1 test)". Three places name the latest run in their own way and carry no
number of tests: the ring (its accessible name, and the sentence below it), the
table's cell (its column's head) and the curve's link (its accessible name). The
project card's foot SHALL read that sentence, then the project's number of
runs, then its last activity; it breaks between facts and is never cut. The
phone row SHALL carry the sentence as its figure. A space's member row SHALL
carry the sentence among its facts; the space's own line SHALL sum its members'
latest runs and say so: "Latest runs 100% (10 tests)"; while a member's latest
run is unread or its read failed, that line SHALL state no rate. A latest run without
results SHALL read "Latest run has no results", never a rate.

Both pages SHALL say that a project has no runs only when it has none: a real
project's own count of runs is zero, or the read of a virtual project's runs has
answered with none. The project listing carries no count for a virtual project
(the wire reads 0): the page SHALL print no number of runs for it and SHALL
never take that 0 for "no runs". While a project's latest run is unread, or its
read failed, the page SHALL show the number of runs it knows and make no
statement about the latest one: no rate, no verdict word, no "no runs", and the
ring's accessible name says the latest run is not loaded. A real project that
counts runs and whose read answers with none (its runs are hidden) SHALL read
the same way, the ring's accessible name saying "no visible run". A space's
roll-up by verdict SHALL count such projects in no row. Where the curve would
stand, a project without runs reads "no runs yet", one whose runs were read and
hold no results reads "no results yet", and one whose latest run is unread reads
nothing.

#### Scenario: The card of a project whose newest run is small
- **WHEN** a project has 18 runs, most of them failed, and its newest run
  passed 4 of 4 tests
- **THEN** the card's foot reads "Latest run 100% (4 tests)" and "18 runs", the
  ring keeps its 100; a foot reading "100% pass" reds the cell

#### Scenario: The phone row and the space's page
- **WHEN** the same project renders at 390 and in its space
- **THEN** both rows read "Latest run 100% (4 tests)", nothing scrolls
  sideways at 390, and the space's line reads "Latest runs", the rate and the
  summed tests; dropping the label on either page reds its cell

#### Scenario: The latest run is not read yet
- **WHEN** the project list has answered, a project counts 19 runs, and the
  read of its newest run is held back or fails
- **THEN** its card and its space row show "19 runs" (the space's page "19 test
  runs"), no text on either page says "no runs" or "unknown" for it, and the
  roll-up's "no runs" reads 0; deriving "no runs" from the missing answer reds
  the cell

#### Scenario: A project without runs
- **WHEN** a real project's count of runs is zero, or a virtual project's runs
  were read and there are none
- **THEN** its card and its space row read "no runs yet", with no rate and no
  verdict word

#### Scenario: A virtual project with runs
- **WHEN** a virtual project, whose listing row reads 0 test runs, answers a
  newest run that passed 9 of 10 tests
- **THEN** its card, its phone row and its space row read "Latest run 90% (10
  tests)", the ring reads 90, and neither "no runs" nor "0 runs" stands on the
  page; taking the listing's 0 for "no runs" reds the cell

### Requirement: A live test run's card states its verdict
The test run card SHALL show the verdict the server answers for the run, live
or finished, exactly as the table's row does: a live run with a failing result
reads "failed" beside its "live" mark. A run for which the server answers no
verdict SHALL read "unknown" in both views.

#### Scenario: A failing live run in both views
- **WHEN** a live run holds a failed result and Test runs is shown as cards,
  then as the table
- **THEN** both read "failed" and both carry the live mark; replacing a live
  run's verdict with "unknown" reds the cell
