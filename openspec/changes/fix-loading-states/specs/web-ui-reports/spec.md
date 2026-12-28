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

Below the wide tier the tests pane's body waits for the run's own read before it shows
(openspec improve-web-performance, R10): the attention card a failed run stands above the
tree has a height no earlier read can know, and a skeleton that stood would move when the
card lands. The tree's and the flat list's skeletons show from the run's answer; the blank
window is the run's read alone. The attention card's list holds its room from the run's
answer, as many rows as the counters say, until it lands.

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
