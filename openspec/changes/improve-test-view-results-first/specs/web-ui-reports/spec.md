# web-ui-reports delta

## MODIFIED Requirements

### Requirement: Detail tabs honesty and meta tabs
The test detail SHALL lead with the test's results and SHALL hold everything
that describes the test in one tab of its own. The tab set SHALL be, in this
order: Results (the default), Metadata, Defects, History, Matrix, Retries,
Metrics, Attachments, each with an icon (allureIcons, the Lucide fallback where
upstream lacks the concept) and its name in sentence case. A tab without
content SHALL be dimmed, native-disabled and aria-disabled, with per-tab
emptiness: History 0, Matrix 0 entries once its load lands, Retries 0, Metrics
no data, Attachments 0. Results, Metadata and Defects SHALL never be disabled: a
result always has a verdict and its IDs, and a test without a defect says so in
the Defects tab. A tab that empties while active SHALL fall back to Results.

The open tab SHALL ride the query as `?tab=<key>`, written by a replace; the
default SHALL be absent from the URL, and a key the detail does not know (the
retired `summary` included) SHALL read as the default. Selecting another test
from inside the report SHALL start it on Results: the tab of the test left
behind SHALL NOT follow. A URL that names both a test and a tab SHALL open that
test on that tab. On a page that shows two details side by side the open tab
SHALL be each detail's own state, neither read from the URL nor written to it:
the `tab` such a page carries belongs to its way back to the report.

#### Scenario: Empty tabs dim and never take focus

- **WHEN** a result carries no retries, metrics, or attachments
- **THEN** those tabs render disabled + aria-disabled and receive no
  keyboard focus

#### Scenario: A link to Defects holds while its count loads

- **WHEN** a URL carrying a test and `?tab=defects` is opened and the test has no
  defect
- **THEN** the detail opens on Defects and stays there, with its empty state

#### Scenario: Default tab

- **WHEN** a result is selected
- **THEN** the detail opens on Results with the error block first, and the URL
  carries no `tab`

#### Scenario: Metadata is second and never empty

- **WHEN** a result carries no tag, label, link, description or environment
- **THEN** the second tab reads Metadata, is enabled, and shows the result's
  IDs

#### Scenario: The tab stays with its test

- **WHEN** the reader is on one test's History tab and selects another test
  from the tree, by the pager or by the arrow keys
- **THEN** the other test opens on Results and the URL carries no `tab`; after
  a pick from the tree (an entry of its own) browser Back shows the first
  test on its History tab again

#### Scenario: A shared tab link

- **WHEN** a URL carrying a test and `?tab=metadata` is opened in a new tab
- **THEN** the test opens on Metadata

### Requirement: Detail meta anatomy (supersedes v2's meta tabs)
The Results tab SHALL show, in this order: the error block (when the result
carries an error), the stages Set up, Test body and Tear down, and the
Parameters section. It SHALL show no tags, labels, links, description or
environment, and nothing that is not this result's outcome SHALL
stand between the header and the first stage. The run-over-run strip ("Last N
runs") SHALL stand at the top of the History tab, no longer above the header;
the header's row of previous statuses stays.

The header SHALL keep the full name row with its copy control, the test's name,
its status, the previous statuses, the severity, the flaky mark and the
duration. Parameters SHALL be a collapsible section, open by default, with
show-more over 8 rows, rendered only when non-empty.

#### Scenario: Results hold no metadata
- **WHEN** a failed result with tags, labels, links, a description, parameters
  and steps renders on Results
- **THEN** the error block comes first, then the stages, then Parameters, and
  no tag, label, link, description or environment is on the tab

#### Scenario: The strip moved into History
- **WHEN** a result with prior runs is opened
- **THEN** no "Last N runs" strip stands above the header, and the History tab
  shows the strip above its list

#### Scenario: Parameters fold
- **WHEN** a result carries more than 8 parameters
- **THEN** the section is open after the stages, with 8 rows and a show-more
  control; a result without parameters renders no section

### Requirement: Selection hash writes preserve the URL query
Every navigation that writes or clears the report's selection hash SHALL
preserve the current URL query, except the keys that belong to the test shown:
the open tab, the fullscreen rung and any key a requirement gives to the test
alone. Selecting, stepping to and dismissing a test SHALL drop those. The write
paths cover select, step, dismiss, the detail's history-dot deep link, and the
history-tab run links; the last two open the same test in another run and SHALL
keep the open tab. A
`?nav=0` bare embed SHALL stay bare across selecting and dismissing a
test, and a `?show=hidden` deep link SHALL keep its flag for the
session (subsequent list refetches and fetch-by-id resolutions keep
querying with it).

#### Scenario: Bare embed stays bare

- **WHEN** the report is opened as `/report?nav=0` and a test is
  selected, then dismissed with the `(< back)` button
- **THEN** the URL keeps `?nav=0` throughout and the app shell never
  renders

#### Scenario: The maintainer deep link keeps its flag

- **WHEN** the report is opened as `/report?show=hidden#<rid>` and the
  selection changes
- **THEN** `?show=hidden` remains in the URL and later result fetches
  still carry it

#### Scenario: A history link keeps the tab

- **WHEN** the reader is on History and follows a row to the same test in
  another run
- **THEN** that run's report opens the test on History

## ADDED Requirements

### Requirement: The Metadata tab holds what describes the test
The Metadata tab SHALL hold, whole and in this order, each part rendered only
when it has content: Tags; Description; Labels; Links; Identity; Environment.
No part SHALL be cut behind a show-more control, because nothing stands below
that the reader came for.

- Labels SHALL be ordered severity, owner, layer, then epic, feature, story,
  then the suite levels, then the other names alphabetically. The label kinds
  an operator hides SHALL stay hidden; tags SHALL appear under Tags alone. The
  severity SHALL also stay in the header.
- The description SHALL be the result's own when the document carries one;
  otherwise the test case's, read when the tab is first shown and marked "From
  the test case". A test case without a description SHALL render no part and
  no error; a failed read SHALL say so in the part, with Retry.
- Links SHALL carry the glyph of their type (issue, test case, other).
- Identity SHALL show the full name with its copy control (the header keeps its
  own), the suite path, and
  the result, test case and test run IDs under the ID display law.

The tag and label popups (filter, copy) SHALL work here as they did before.
Every value SHALL wrap inside the pane at every width.

#### Scenario: Everything is found again
- **WHEN** a result with 5 tags, 14 visible labels, 3 links and a description
  is opened on Metadata
- **THEN** every tag, label and link and the whole description are on the tab
  with no further activation, severity, owner and layer first among the labels

#### Scenario: The test case's description stands in
- **WHEN** the result's document carries no description and its test case has
  one
- **THEN** nothing is requested while the reader is on Results; on the first
  visit of Metadata the description renders with "From the test case"

#### Scenario: The description's read fails
- **WHEN** the read of the test case's description answers 503
- **THEN** the part names the failure with Retry, and the rest of the tab
  stands; a 404 renders no part at all

#### Scenario: A long full name on a phone
- **WHEN** a result with a full name of 120 characters without a space is
  opened on Metadata at 390
- **THEN** the name wraps inside the pane, its copy control is reachable, and
  the page does not scroll sideways

#### Scenario: A description's fullscreen link
- **WHEN** a URL carrying the description's fullscreen rung is opened
- **THEN** the description opens fullscreen, and closing it leaves the reader
  on Metadata

### Requirement: The detail tab strip follows the tab keyboard pattern
The detail's tab strip SHALL be the shared pane strip, one tab stop in all:
Left and Right move to the previous and next enabled tab and open it, wrapping
at the ends; Home and End go to the first and last enabled tab; a disabled tab
SHALL be skipped. Each tab SHALL name the panel it controls and each panel its
tab, with ids unique on a page that mounts two details. While the focus is in
the strip the arrows SHALL NOT step to another test. A strip wider than the
pane SHALL scroll inside itself, show that there is more, and keep the open tab
in view; below 1024 it SHALL NOT widen the page.

#### Scenario: Arrow keys skip a disabled tab
- **WHEN** History is open, Matrix is disabled, Retries is not, and the reader
  presses Right with the focus in the strip
- **THEN** Retries opens and holds the focus, and the selected test is the same

#### Scenario: One tab stop
- **WHEN** the reader tabs forward from the open tab
- **THEN** the focus leaves the strip for the panel

#### Scenario: Two details on one page
- **WHEN** the compare page shows two details side by side and the reader
  presses End in the right one's strip
- **THEN** only the right detail changes its tab, the URL's `tab` stays as it
  came, and no id on the page is used twice

#### Scenario: A linked tab on a phone
- **WHEN** a URL naming the Attachments tab opens at 390
- **THEN** the Attachments tab is inside the visible part of the strip and the
  page does not scroll sideways

### Requirement: The test case page puts results before metadata
The test case page SHALL follow the detail's law: its first tab, Test runs,
SHALL lead with the case's results, and its description and promoted labels
SHALL stand in a tab named Metadata, second in the strip, addressed as
`?tab=metadata`. Everything the description card does (edit, pin, reset to
latest) SHALL work there. The other tabs SHALL keep their order.

#### Scenario: The landing tab shows results first
- **WHEN** a test case with a description and runs is opened
- **THEN** Test runs is open, no description or label stands above the runs,
  and Metadata is the second tab

#### Scenario: The description is edited in its new place
- **WHEN** a reader with the permission edits the description on Metadata
- **THEN** the edit is saved and pinned as before, and the reader stays on
  Metadata
