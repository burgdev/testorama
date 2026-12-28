## ADDED Requirements

### Requirement: The report tree mounts a window of rows

The report's tests tree SHALL mount only the rows near the scrollport,
whatever the size of the run, with spacers that keep the scrollbar true to
every open row. The flat list on the same tab SHALL do the same. Both SHALL
use the house windowing helper that the test cases list and the runs list
already use.

The windowed tree SHALL look and read as the whole tree did: the same rows,
order, indents, leaf numbers, chevrons, markers and "showing N of M: load
more" rows, at the same heights. Each mounted row SHALL carry its level, its
position among its siblings and the number of its siblings to assistive
technology, counted over the loaded level and never over the mounted rows.
The browser's own find reaches the mounted rows only, as on the test cases
list: a ruled difference from the vendored report, whose cost on a large run is
every row in the page. The report's filter field finds the others.

The keyboard SHALL walk the rows of the tree, not the rows of the window:
Up and Down move to the next open row and bring it into view, and Down on the
last row and Up on the first one wrap as they do today. The row that holds
the focus SHALL stay mounted while it is out of view. A selection made
outside the tree (the pager, a link, Back) changes no scroll position beyond
what it changes today.

#### Scenario: The 10,000 result run

- **WHEN** the report of a run with 10,000 results (the scale family) or of the
  600 result run (the journey gate) arrives with its tree opened to the first
  failure
- **THEN** fewer than 100 tree rows are mounted, and the tree's own height, its
  spacers with it, equals the sum of all open rows; rendering every open row again reds the cell

#### Scenario: The window follows the scroll

- **WHEN** the reader scrolls the tree to its middle and to its end
- **THEN** the mounted rows cover the scrollport with no gap at either place

#### Scenario: What stands above the tree changes its height

- **WHEN** at 390 the list of failed tests above the tree arrives, is opened by
  "Show all", or leaves for a filter, and the reader then scrolls
- **THEN** the mounted rows cover the scrollport; a window that keeps the tree's
  old place in the scroller reds the cell

#### Scenario: The keyboard passes the window's edge

- **WHEN** the focus is on the last mounted row and the reader presses Down
  thirty times
- **THEN** the focus stands thirty rows further in the tree's own order and
  the row is in view; walking the mounted rows only wraps to the top and reds
  the cell

#### Scenario: The focused row scrolls out of view

- **WHEN** a row holds the focus and the wheel scrolls it out of the window
- **THEN** the focus stays on that row, and Down moves to its neighbour

#### Scenario: A screen reader's position

- **WHEN** a leaf in the middle of a level of 200 loaded leaves is mounted
- **THEN** its position and set size read against the 200; counting the
  mounted rows reds the cell

#### Scenario: A live wave under a scrolled tree

- **WHEN** a live run adds results while the reader is scrolled down
- **THEN** the row at the top of the scrollport stays the same row at the same
  place, and fewer than 100 rows are mounted

### Requirement: A search never mounts the tree behind it

The tree that a search or another filter hides SHALL keep a bounded number of
rows mounted, and closing the filter SHALL show the tree at the place it had.

#### Scenario: A filter is typed and cleared on a large run

- **WHEN** the reader commits a filter on the 600 result run (the journey gate)
  or the 10,000 result run (the scale family) and clears it
- **THEN** at no moment are 100 or more tree rows mounted, and the tree
  returns at its former scroll position; the helper's old answer for a hidden
  list (mount everything) reds the cell

### Requirement: The report's first load carries only what the arrival shows

The report SHALL load the chart engine, the markdown renderer and the
Defects tab's views when something on the page needs them, not with the
route. A test's attachment that is not a chart SHALL load no chart code, and a
test without a description in markdown SHALL load no markdown renderer. The
same holds for the test case page and its metric history.

A part that loads late SHALL hold its place: the box it will fill has its
height, or its shape-matched skeleton, before the code arrives, so the late
part moves nothing. A part whose code cannot be fetched SHALL show the
section's own error with Retry, as a failed read does.

A Markdown document's held box keeps its source text's shape; its landing may
move what stands under it by the difference between the source's and the drawn
document's height, once — the frame's 150 px first stand is gone. A box the
host sizes, like the chart's, moves nothing.

#### Scenario: A test without a chart

- **WHEN** a report opens on a test that has no chart and no markdown
- **THEN** no chart engine and no markdown renderer is among the files the
  page asked for; a static import of either reds the cell

#### Scenario: A chart attachment is opened

- **WHEN** the reader opens an attachment that is a chart
- **THEN** the chart engine is asked for once, the chart draws as before, and
  the rows under it do not move when it does

#### Scenario: The code cannot be fetched

- **WHEN** the request for a late part fails
- **THEN** its section says so and offers Retry, and the rest of the report
  stays usable

### Requirement: The search index is fetched when something reads it

The report SHALL ask for the run's search index only when the reader opens
the tag menu or a filter on a label is active, and at most once for a run
until its results change. Until the index has arrived the tag menu SHALL say
that it is loading, never that the run has no tags, and a label filter SHALL
show the rows the server returned for it, never an empty list. When the index
cannot be fetched the menu SHALL say so and offer Retry.

A report's arrival SHALL still meet a report mount that refuses the session:
after its first paint the page SHALL make one small read of the mount, whatever
the address holds, and one more when the reader switches to another run, and a refusal there SHALL be handled as every refusal of the
mount is ("A refused session shows the state, never a second redirect"). Any
other failure of this read SHALL show nothing. The refused state's Retry SHALL
repeat it.

#### Scenario: An arrival without a filter

- **WHEN** a report opens without a filter in the address
- **THEN** no request for the search index is made, and one small read of the
  report mount is, after the first paint; the fetch on arrival reds the cell

#### Scenario: The tag menu opens

- **WHEN** the reader opens the tag menu
- **THEN** one request for the search index is made, the menu shows that it is
  loading and then the tags; a second opening makes no request

#### Scenario: A label filter is committed

- **WHEN** the reader commits a filter that names a label, the tag menu never
  having been opened
- **THEN** the index is asked for once, the rows the server returned for the
  filter are shown while it is on its way, and they match the filter once it
  has arrived

#### Scenario: The report mount refuses a live session

- **WHEN** the session is live, the report mount answers 401, and the reader
  arrived through the single sign-on return, on an address without a filter
- **THEN** the refused-session state replaces the page with the refusal's
  correlation id, though nothing asked for the index, and Retry against the
  same mount shows it again; without the small read the report stays and the
  cell reds

## MODIFIED Requirements

### Requirement: The report tree's styles stay live

Every style rule the report tree ships SHALL render: an SFC's style
block ends at its first closing tag (a literal end tag inside a CSS
comment still closes it), so no rule SHALL sit past the block. The
reveal animation of the rows an expanded branch brings (opacity + 2px rise,
instant under prefers-reduced-motion), the load-more row and its link-styled
button, the reduced-motion chevron, and the leaf markers (flaky in the amber
unstable family) SHALL live inside the scoped block of the component that
renders them — verified by a source-scan spec plus DOM presence
of the consuming elements.

The reveal SHALL play only for rows that the reader's own expand brings, and
only once. A row that the scroll, a filter or a live update mounts SHALL
appear without motion.

#### Scenario: The revived styles stay inside the block

- **WHEN** the tree's row SFC is parsed
- **THEN** exactly one style block exists and nothing but whitespace
  follows its close
- **AND** the reveal's rule, the load-more rules, both
  reduced-motion rules, and the leaf-marker rules are inside the block of the
  component that renders their elements

#### Scenario: The features render

- **WHEN** an expanded branch with a capped level and a flaky leaf is
  rendered
- **THEN** the branch's child rows, the load-more row with its
  "showing N of M: load more" button, and the flaky leaf marker all
  exist in the DOM

#### Scenario: A row mounted by the scroll does not animate

- **WHEN** the reader expands a branch and then scrolls new rows into the
  window
- **THEN** the branch's rows revealed once, and no row the scroll mounted
  runs an animation

### Requirement: The report surfaces show shape-matched loading skeletons

Every report fetch that can blank-pause SHALL render a shape-matched
skeleton (quiet rows on the pane surface, opacity shimmer, static
under reduced motion, never a spinner-only pause): the Defects tab's
defects feed and occurrence walk, the tests tree's and flat list's
first load, the Meta tab while the run detail is in flight, the
Attachments tab while the globals envelope is in flight, and the test
detail's document fetch. A skeleton shows only while its surface is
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
