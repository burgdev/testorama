## ADDED Requirements

### Requirement: A measured view's first load has a script budget

A view of the table SHALL ask for no more script on a first visit than its budget. The
number counts the compressed bytes of every script file the page asks for
until its rows are shown and the network is quiet, on a signed-in visit with
an empty cache.

| View | Budget, KB compressed |
|---|---|
| Projects overview, Storage | 345 |
| Test runs | 405 |
| Test case | 390 |
| Settings | 430 |
| Test cases | 450 |
| Report with a test open | 550 |
| Defects | 566 |

A view outside the table (the dashboards, a board, the milestones, the report on
its overview) has no budget yet; the first change that measures one adds its row.

A change that needs more SHALL say so as a ruling with its measured number;
a budget is never raised to make a red cell pass. A change that brings a view
well under its budget lowers the budget to the new number plus 5 percent.

No view SHALL make more than two data requests before its first paint. They are
counted with every data answer and every script the document does not name
held, so no request is counted, or missed, for when the paint came.

#### Scenario: Each view is visited

- **WHEN** the journey gate opens each view of the table with an empty cache
- **THEN** each stays within its budget; the static chart import restored on
  the report reds that row with both numbers

#### Scenario: Requests before the first paint

- **WHEN** a view is opened with an empty cache
- **THEN** at most the projects list and the identity are asked for before
  the first paint

### Requirement: A view's own files are asked for with the document

The page SHALL ask for the script and style files of the view its address
names while it loads the shell, not after the shell has run. The list of files
SHALL be made by the build from the build's own graph, never by hand. An
address the list does not know SHALL load as it does today, and a file already
asked for SHALL not be asked for twice. The first paint on the desktop and
phone profiles SHALL come no later for it: the median of five rounds stands
within the five rounds of the same build without the early request.

#### Scenario: A deep link to a report

- **WHEN** a reader opens a report's address with an empty cache
- **THEN** the report's own script is asked for before the shell's script has
  run; removing the early request reds the cell

#### Scenario: An unknown address

- **WHEN** the address names no known view
- **THEN** no early request is made and the page behaves as before

#### Scenario: The list follows the build

- **WHEN** a build renames or splits a view's files
- **THEN** every file the early request names exists in that build, and every
  static dependency of the view is named

### Requirement: An input is answered within 200 milliseconds

The page SHALL paint its answer to a click, a tap or a key within 200 ms on the
desktop profile (1440 by 900, the processor slowed four times), on the largest
seeded run as on a small one: opening a test from the tree, the next
test, folding and opening a group, typing in the filter, committing and
clearing it, sorting a list, opening a menu. The median of three measured
inputs counts. An input that is over the budget when this requirement lands
SHALL be named with its measured number, SHALL not get worse by more than 10
percent, and SHALL leave the list when it is cured.

#### Scenario: A test is opened on the 10,000 result run

- **WHEN** the scale family clicks a leaf of the tree, the reference at its record
- **THEN** the answer is painted within 200 ms; the unwindowed tree reds the
  cell

#### Scenario: A filter is committed and cleared on the same run

- **WHEN** the scale family commits a filter and clears it
- **THEN** both answers are painted within 200 ms

### Requirement: A long list scrolls without dropping frames

A scroll of two seconds at 128 px a frame SHALL drop fewer than five frames,
measured at the processor's own speed.
This holds for the report tree, the report's flat list and the test cases
list. A list that is over the budget when this requirement lands SHALL be
named in the family with its measured number, SHALL not get worse by more than
10 percent, and SHALL leave the list when it is cured.

#### Scenario: The report tree on the largest run

- **WHEN** the scale family scrolls the tree of the 10,000 result run
- **THEN** fewer than five frames are dropped

#### Scenario: A named list gets worse

- **WHEN** a list named over budget drops more frames than its recorded number plus
  10 percent
- **THEN** the family fails with both numbers

### Requirement: The largest paint has a budget by profile

A view SHALL show its largest content within 2.5 seconds on the desktop
profile, and on the phone profile (390 by 844, the processor slowed four
times, a 4G line of 165 ms and 8 Mbit/s). A view that is over the budget when
this requirement lands SHALL be named with its measured number, SHALL not get
worse by more than 10 percent, and SHALL leave the list when it is cured. On a slow 4G line (562 ms,
1.4 Mbit/s, the processor slowed six times) the numbers are measured and
recorded, and the budget is a goal, not a gate.

#### Scenario: A view on the desktop profile

- **WHEN** the scale family opens each measured view with an empty cache
- **THEN** the median largest paint of three visits is within 2.5 s

#### Scenario: A named view on the phone profile

- **WHEN** a view named over budget paints later than its recorded number plus
  10 percent
- **THEN** the family fails with both numbers

### Requirement: A phone's page head holds its height while it loads

Below the wide tier the head of the report and of the test case page SHALL
have its final height before its facts arrive, so the tabs and the content
under it do not move when they do. The sum of unexpected layout shifts of a
first visit SHALL stay under 0.1 on every measured view.

#### Scenario: A report opens on a phone

- **WHEN** a report opens at 390 px and the run's facts arrive after the tabs
- **THEN** the tabs do not move and the layout shift stays under 0.1; the
  empty head restored reds the cell

#### Scenario: A test case opens on a phone

- **WHEN** a test case opens at 390 px
- **THEN** the head's facts and the cards arrive without moving the tabs

### Requirement: A windowed list never mounts its whole set

The house windowing helper SHALL mount a bounded number of rows in every state
a reader can reach: before it knows its scroller, while its container is
hidden, and after a list replaced its rows. Spacers SHALL stand for the rest.
Only a list whose rows all fit SHALL be mounted whole.

#### Scenario: The first render of a long list

- **WHEN** a list of 2,700 rows renders before its scroller is known
- **THEN** fewer than 100 rows are mounted; the old answer (mount everything)
  reds the cell

#### Scenario: A hidden list

- **WHEN** a long list is hidden and shown again
- **THEN** fewer than 100 rows are mounted at every moment, and the window
  stands at the former place

## MODIFIED Requirements

### Requirement: Motion system

All transitions and animations SHALL use the motion tokens of DESIGN.md
§6.1 and animate only transform and opacity (plus color properties for
feedback). Route changes, initial list renders, polling refreshes, KPI
values, theme switches, focus rings and splitter drags SHALL NOT
animate. Under `prefers-reduced-motion: reduce`, movement and scale go
to zero, fades shorten to 80ms, and ambient animations stop, with a
static equivalent. An ambient animation SHALL cost the page no repaint:
the live dot's ring grows and fades by transform and opacity alone.

#### Scenario: Reduced motion opens a card

- **WHEN** reduced motion is on and a user opens an entity card
- **THEN** the card appears with an 80ms opacity fade and no scale or translate

#### Scenario: A background refresh

- **WHEN** a polling refresh adds rows to the testruns table
- **THEN** the rows appear without motion and only the changed count flashes once

#### Scenario: Frame budget

- **WHEN** the journey perf probe opens a card, sorts the runs table and expands a defect row at 4x CPU throttle
- **THEN** no frame in the animation windows exceeds 16.7ms due to style, layout or paint

#### Scenario: The live dot pulses

- **WHEN** a live dot is on the page
- **THEN** its animation names no property but transform and opacity; the
  animated shadow restored reds the source scan
