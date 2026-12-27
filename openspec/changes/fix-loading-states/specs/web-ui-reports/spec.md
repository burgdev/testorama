## ADDED Requirements

### Requirement: The run overview's cards wait each for their own read

The run overview SHALL draw its title, its verdict, its times and its totals as soon as the
run is known. The trend SHALL hold back its own card alone, which shows a skeleton of its
height. After a switch to another run no trend of the former run SHALL stand.

#### Scenario: The trend is slow
- **WHEN** a report opens, the run has answered and the trend's read is held back
- **THEN** the verdict and the totals stand and the trend's card waits; gating the whole
  overview on the trend reds the cell

### Requirement: The failed tests hold their place on a phone

Below 1024, from the run's answer until the failed tests arrive, their section SHALL have
the height of its rows to come: one two-line placeholder row for each failed or broken test
the run counts, three at most, and the place of "Show all" where the run counts more.

#### Scenario: The failed tests arrive
- **WHEN** a run with 7 failed tests, each with an error line, opens at 390 and the read of the failed tests is held
  back
- **THEN** three placeholder rows stand, and the tree under them does not move by more than
  2 px when the tests land; the one-line note reds the cell

## MODIFIED Requirements

### Requirement: Tree initial expansion
The tree SHALL open level 1 on load, and when the run has a failed or
broken result it SHALL auto-open down to the first failure, whichever of
the run's reads answers first: the tree SHALL decide from the counts its own
levels carry, never from the run's detail.
User-opened branches SHALL survive filter changes.

#### Scenario: First failure
- **WHEN** a run with failures opens
- **THEN** the tree shows the failing path expanded down to the first
  failed/broken leaf, with nothing selected

#### Scenario: The run's detail answers last
- **WHEN** a run with failures opens and its detail answers after the tree's first level
- **THEN** the tree stands open down to the first failed or broken leaf at its first
  paint; deciding from the run's detail reds the cell (level 1 alone, for good)

#### Scenario: A run without failures
- **WHEN** a run without a failed or broken result opens
- **THEN** level 1 is open and nothing below it

### Requirement: The report surfaces show shape-matched loading skeletons

Every report fetch that can blank-pause SHALL render a shape-matched
skeleton (quiet rows on the pane surface, opacity shimmer, static
under reduced motion, never a spinner-only pause): the Defects tab's
defects feed and occurrence walk, the tests tree's and flat list's
first load, the Meta tab while the run detail is in flight, the
Attachments tab while the globals envelope is in flight, the test
detail's document fetch, from the moment the address names a test, the run
overview while the run is unread, and a defect while its detail is unread. A
skeleton shows only while its surface is
empty (a refresh or live settle never blanks loaded rows).

#### Scenario: The defects feed skeleton

- **WHEN** the Defects tab opens and the defects feed has not landed
- **THEN** the picker and the test list area render skeleton rows,
  and the feed's landing replaces them with the picker's options

#### Scenario: The occurrence walk skeleton

- **WHEN** a defect is picked and its occurrence walk is in flight
- **THEN** the test list area renders test-row-shaped skeletons until
  the walk lands

#### Scenario: The document fetch skeleton

- **WHEN** a test is opened and its document is in flight
- **THEN** the right pane renders a detail-shaped skeleton (heading,
  status chips, section blocks) until the document lands

#### Scenario: A test named by the address

- **WHEN** a report opens on an address that names a test, and the results have not
  answered
- **THEN** the detail's skeleton stands from the first frame until the document lands, and
  the words "resolving result…" never do

#### Scenario: A defect opens on a slow line

- **WHEN** a defect opens at 390 and its detail is held back
- **THEN** a detail-shaped skeleton stands under the bar and the pager shows no "0 defects"
