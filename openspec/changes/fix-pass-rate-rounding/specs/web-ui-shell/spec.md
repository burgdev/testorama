# web-ui-shell Specification (delta)

## MODIFIED Requirements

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

#### Scenario: A run with a few failures in a thousand
- **WHEN** a project's newest run passed 996 of its 1000 tests and the project
  renders as a card, as a phone row, in the projects table and in its space
- **THEN** the ring reads 99 and its accessible name "99% pass", the curve's link
  ends "latest 99%", the table's cell reads "99%", and the card's foot, the phone
  row and the space's row read "Latest run 99% (1,000 tests)"; a rate rounded to
  the nearest reds the cells

## ADDED Requirements

### Requirement: A printed pass rate never reads greener than the truth
Every pass rate the web UI prints SHALL be rounded down, never to the nearest, so
that it reads 100 only when every test passed. A whole-number pass rate SHALL be
the largest whole number not above passed over total: 996 of 1000 reads "99%".
It reads "0%" when fewer than one test in a hundred passed, none included: "0%"
SHALL NOT be read as a promise that no test passed. The rule holds for the ring's
number, its arc and its accessible name, the curve's points and its link's name,
the sentence on the projects overview and a space's page, the projects table, the
test runs lists' rows and group headers, the cases overview's accessible
sentence and the case page's requirements tab (the share of a requirement's cases
that pass), through shared helpers in `lib/format`; no surface rounds for itself.
A dashboard's "pass rate" tile and its widgets' "Pass rate" column keep one
decimal and SHALL round that decimal down: 1999 of 2000 reads "99.9%", never
"100.0%". The report's donut keeps its own rule, two decimals rounded down
("99.6%"). A rate with no tests to rate reads the empty mark or says there are no
results, as each surface rules it. Shares that are not a pass rate are outside
this requirement.

#### Scenario: Only a fully passed run reads 100
- **WHEN** the rate is printed for 1000 of 1000, 996 of 1000 and 1999 of 2000
  passed tests
- **THEN** the whole-number surfaces read "100%", "99%" and "99%"; rounding to
  the nearest reds the cells

#### Scenario: A low rate
- **WHEN** the rate is printed for 0 of 1000, 4 of 1000 and 29 of 100 passed
  tests
- **THEN** it reads "0%", "0%" and "29%"; dividing and rounding down before the
  multiplication reds the last

#### Scenario: A server's ratio
- **WHEN** a group of test runs is served with a success ratio of 0.996, 0.29 or
  1
- **THEN** its row reads "99%", "29%" or "100%"

#### Scenario: A requirement's cases on the case page
- **WHEN** 199 of a requirement's 200 cases pass and one of them opens its
  requirements tab
- **THEN** the row reads "99% passing under this requirement"; rounding to the
  nearest reds the cell

#### Scenario: The dashboards' one decimal
- **WHEN** a "pass rate" tile and a widget's table hold a run that passed 1999 of
  2000 tests
- **THEN** both read "99.9%"; a run that passed every test reads "100.0%"; the
  raw ratio printed to one decimal reds the cells
