# web-ui-reports delta

## MODIFIED Requirements

### Requirement: Detail tabs honesty and meta tabs
The test detail SHALL lead with the test's results and SHALL hold everything
that describes the test in one tab of its own. The tab set SHALL be, in this
order: Results (the default), Metadata, Defects, History, Matrix, Retries,
Metrics, Attachments, each with an icon (allureIcons, the Lucide fallback where
upstream lacks the concept) and its name in sentence case. A tab without
content SHALL be dimmed, native-disabled and aria-disabled, with per-tab
emptiness: Defects 0, History 0, Matrix 0 entries once its load lands, Retries
0, Metrics no data, Attachments 0. Results and Metadata SHALL never be
disabled: a result always has a verdict and always has its IDs. A tab that
empties while active SHALL fall back to Results.

The open tab SHALL ride the query as `?tab=<key>`, written by a replace; the
default SHALL be absent from the URL, and a key the detail does not know (the
retired `summary` included) SHALL read as the default. Selecting another test
from inside the report SHALL start it on Results: the tab of the test left
behind SHALL NOT follow. A URL that names both a test and a tab SHALL open that
test on that tab.

#### Scenario: Empty tabs dim and never take focus

- **WHEN** a result carries no retries, metrics, or attachments
- **THEN** those tabs render disabled + aria-disabled and receive no
  keyboard focus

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
- **THEN** the other test opens on Results and the URL carries no `tab`;
  browser Back to the first test's entry shows its History tab again

#### Scenario: A shared tab link

- **WHEN** a URL carrying a test and `?tab=metadata` is opened in a new tab
- **THEN** the test opens on Metadata

### Requirement: Detail meta anatomy (supersedes v2's meta tabs)
The Results tab SHALL show, in this order: the error block (when the result
carries an error), the stages Set up, Test body and Tear down, and the
Parameters section. It SHALL show no tags, labels, links, description,
environment or full name, and nothing that is not this result's outcome SHALL
stand between the header and the first stage. The run-over-run strip ("Last N
runs") SHALL stand at the top of the History tab, no longer above the header;
the header's row of previous statuses stays.

The header SHALL keep the test's name, its status, the previous statuses, the
severity, the flaky mark and the duration, and SHALL no longer carry the full
name row. Parameters SHALL be a collapsible section, open by default, with
show-more over 8 rows, rendered only when non-empty.

#### Scenario: Results hold no metadata
- **WHEN** a failed result with tags, labels, links, a description, parameters
  and steps renders on Results
- **THEN** the error block comes first, then the stages, then Parameters, and
  no tag, label, link, description, environment or full name is on the tab

#### Scenario: The strip moved into History
- **WHEN** a result with prior runs is opened
- **THEN** no "Last N runs" strip stands above the header, and the History tab
  shows the strip above its list

#### Scenario: Parameters fold
- **WHEN** a result carries more than 8 parameters
- **THEN** the section is open after the stages, with 8 rows and a show-more
  control; a result without parameters renders no section

### Requirement: Error body renders inside the test body
A result's error SHALL render inside the Test body section as its final numbered row.
- **WHEN** a failed/broken result's detail renders and the result
  carries an error (message or trace)
- **THEN** the error renders INSIDE the Test body section as the FINAL
  numbered step row — after any steps — counted in the section counter
  (matching awesome's `__test-error__` body item), with the message's
  first line as the row title and the traceback standing open beneath
- **AND** the body section and the error item are OPEN by default; the
  step rows beside it follow the step default (a passed step starts
  closed, the path to a failure starts open), exactly as the vendored
  awesome report renders the same data

#### Scenario: Failed test with steps

- **WHEN** a failed result has steps (incl. attachment steps)
- **THEN** the Test body counter counts the section's own rows (its
  first-level steps, its attachments and the error, never a nested row)
  and the error row carries the last index

#### Scenario: Stepless failure

- **WHEN** a failed result has no steps
- **THEN** the error row is the only body item, numbered 1, and the
  counter reads 1

### Requirement: Stage headers toggle their section, and the subtree tri-state rides its own control

The composed test detail's stage headers (Set up, Test body, Tear down) SHALL
be boolean toggles: one activation closes the section and one opens it,
for every stage and every stage shape (leaf-only, expandable roots only,
nested). A header SHALL NOT drive its stage's subtree tri-state. A stage
with at least one expandable node (a root row or a branch) SHALL render
beside its header exactly one separate ghost icon button that cycles the
stage's subtree (all, the first level and none, on through the cycle; the stage counts as
closed while none of its roots is open; on
a stage whose expandable nodes are all roots, all and none) and SHALL
never close the section (activated on a closed section, it opens it and applies its act, so the act is seen); a leaf-only stage, one with none, SHALL
render none. With the shared fixtures hidden, the guard SHALL read the
visible rows: a stage whose every expandable node is hidden SHALL render
none, and the ghost's act SHALL still reach every node. Opening
or closing a section SHALL write nothing to the per-result step store: the
store (each step's open state and the tri-state's memory) SHALL survive a
close and reopen and a switch to another result and back, and SHALL NOT be
written to local storage. The ghost SHALL be a sibling of the header,
never inside it; a native button with an accessible name that states its
act and the stage; its glyph SHALL name the act it performs next; its hit
area SHALL meet the 24 px floor on fine pointers and the 44 px floor on coarse ones. The stage defaults SHALL
stay as ruled (Set up and Tear down collapsed, the Test body open, the
first failure opening its stage), and a selection change SHALL still reset
the three section flags.

#### Scenario: A leaf-only Set up closes and reopens

- **WHEN** a result's Set up holds two leaf steps (no step with content)
  and the reader activates the Set up header three times
- **THEN** the section is closed at the start, open with its two leaf
  rows after the first activation, closed with no body after the second,
  and open again after the third

#### Scenario: Tear down is symmetric

- **WHEN** the reader activates a leaf-only Tear down header three times
- **THEN** the section alternates open, closed, open, exactly as Set up

#### Scenario: A leaf-only Test body closes and reopens

- **WHEN** the Test body's only step carries parameters and nothing else
  (a leaf: its parameters read inline on its row), and the reader
  activates the Test body header twice
- **THEN** the section, open at the start, is closed after the first
  activation and open again after the second

#### Scenario: A nested stage closes on the first activation

- **WHEN** a stage open at the start holds a root with an expandable
  child and the reader activates its header once, then once more
- **THEN** the section is closed after the first activation (the body is
  gone) and open again after the second; no shape needs a third or
  fourth activation to close

#### Scenario: The ghost renders only for a stage with an expandable node

- **WHEN** one stage has no expandable node, another's are all roots,
  and a third holds a root with an expandable child
- **THEN** the leaf-only stage renders no subtree control, the other two
  render exactly one each, beside their headers, while the section is
  open and while it is closed; on the stage of roots only, all
  passed and untouched, the ghost's first activation opens every root
  row and its second closes them

#### Scenario: The ghost on a closed section shows its act

- **WHEN** a nested stage's section is closed and the reader activates its ghost
- **THEN** the section opens with the ghost's named act applied, and a further
  activation cycles the subtree with the section still open

#### Scenario: The ghost cycles the subtree without closing the section

- **WHEN** the section of a nested stage is open, a failed step's path
  open by default, and the reader activates the ghost twice
- **THEN** the whole subtree is open after the first activation and the
  first level only after the second, while the header's expanded state
  stays true; on a stage whose steps all passed (every root closed) the
  first activation opens the first level and the second the whole
  subtree; further activations continue the cycle with the section
  still open

#### Scenario: The close keeps the reader's place

- **WHEN** the reader opens a nested row by its own caret, closes the
  stage by its header and opens it again
- **THEN** the nested row is open again: the close wrote nothing to the
  store

#### Scenario: The store survives a result switch

- **WHEN** the reader toggles steps and the ghost on one result, selects
  another result and returns
- **THEN** the stage's section is back at its default, its steps are at
  the reader's place once opened, the ghost's cycle continues where it
  stood, and nothing was written to local storage

#### Scenario: The ghost is a sibling of the header

- **WHEN** a nested stage renders
- **THEN** the ghost is a child of the header row, never of the header
  button, and the header button holds no interactive descendant

#### Scenario: An untouched stage opens on the store's default

- **WHEN** a result's Test body fails first and its Tear down holds a
  nested step that fails too (the Tear down starts collapsed), and the
  reader opens Tear down by its header
- **THEN** the failed nested path is open and its passed siblings are
  closed, the state a stage opened by the first-failure rule shows

#### Scenario: The ghost's glyph names the next act

- **WHEN** the ghost's next act is to open the whole subtree, or to
  close it, or to show the first level only
- **THEN** its glyph is the double chevron down, the double chevron up,
  or the single chevron in the act's direction (down when it opens the
  roots, up when it closes the nested rows) respectively, and it changes
  after each activation (on a stage whose expandable nodes are all roots, the single chevron down opens them and the single chevron up closes them); its name reads the act and the stage ("Collapse
  all steps in Test body")

#### Scenario: The stage defaults are unchanged

- **WHEN** a result opens with no failure in its setup or teardown, or
  with its first failed or broken step in Set up
- **THEN** Set up and Tear down start collapsed and the Test body open
  in the first case, and Set up starts expanded in the second, as
  before this change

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
- Identity SHALL show the full name with its copy control, the suite path, and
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
- **WHEN** Metadata is open, Defects is disabled, and the reader presses Right
  with the focus in the strip
- **THEN** History opens and holds the focus, and the selected test is the same

#### Scenario: One tab stop
- **WHEN** the reader tabs forward from the open tab
- **THEN** the focus leaves the strip for the panel

#### Scenario: Two details on one page
- **WHEN** the compare page shows two details side by side and the reader
  presses End in the right one's strip
- **THEN** only the right detail changes its tab, and no id on the page is
  used twice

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

### Requirement: Steps start closed unless they lead to a failure
A step row SHALL start open when the step failed or broke, or when a step below
it did; every other step SHALL start closed, at every level. One default SHALL
serve the row, its first activation and the stage's subtree control: the first
activation of a row SHALL always change what is shown.

A step SHALL be expandable when it holds a child step, an attachment or an
error of its own; its body SHALL show them in the document's order, its
parameters above them. A step with parameters alone SHALL be a leaf with its
parameters inline. A step's own error SHALL be readable at the step, whether
or not it has children. A step row SHALL show, beside its step count,
attachment count and duration, how many of the steps below it did not pass, by
status, each with its status glyph and never by colour alone.

A section's counter SHALL count its own rows, and its rows, attachments
included, SHALL be numbered from 1.

#### Scenario: The first activation acts
- **WHEN** the reader activates an untouched passed root step that has a child
- **THEN** the step opens, and the next activation closes it

#### Scenario: The path to a failure is open
- **WHEN** a passed step, then a failed step whose second child holds the
  failing step, render untouched
- **THEN** the failing step is visible without an activation, and the passed
  step and the passed siblings on the way are closed

#### Scenario: A step with only an attachment
- **WHEN** a passed step carries one screenshot and no child step
- **THEN** its row is closed and expandable, and opening it shows the
  attachment's row

#### Scenario: A leaf fixture's error
- **WHEN** a Set up fixture without steps failed with a message
- **THEN** its message is readable at its row without leaving the stage

#### Scenario: The counter counts rows
- **WHEN** a Test body holds 5 first-level steps, 9 nested ones, 2 attachments
  of the result and an error
- **THEN** its counter reads 8 and the error is row 8

### Requirement: A step has a link
A step SHALL be addressable: the query `?step=<stepId>` beside the selected
test. Opening such a URL SHALL show Results, open the step's stage and every
step above it, scroll the row into view and mark it. An id the result does not
carry SHALL be ignored and removed by a replace, with no error. A step row
SHALL offer "Copy link to this step" on hover and on keyboard focus, on fine
pointers. The link SHALL be offered and read in the report and on the external
page, not in a comparison. Selecting another test or another tab SHALL remove
it from the URL. Opening by a link SHALL write nothing to the reader's
remembered step state except the rows it opened.

#### Scenario: A link to a nested step
- **WHEN** a URL naming a passed step two levels inside Tear down is opened
- **THEN** Results shows, Tear down and both parents are open, and the row is
  inside the viewport and marked

#### Scenario: A stale step id
- **WHEN** the id names no step of the result
- **THEN** the detail opens as it would without it, and the URL loses `step`

#### Scenario: The link does not follow
- **WHEN** the reader arrives by a step link and selects another test
- **THEN** the URL carries no `step`

### Requirement: Attachments stay where they were taken
An attachment that belongs to a step SHALL be shown in that step and nowhere
else on Results. The result's own attachments SHALL be rows of the Test body
after its last step and before the error. An attachment the document repeats
at the end of the body although a step already carries it, by the same id and
the same name, SHALL be shown once, at the step.

The Attachments tab SHALL list every attachment of the result once per place,
in run order: Set up, Test body in step order, the result's own, Tear down.
When the list has more than one origin it SHALL be headed by origin. Two
attachments with the same bytes and different names SHALL both be listed.

Opening an attachment fullscreen SHALL NOT change the tab beneath, and closing
it by Escape, by its close control or by browser Back SHALL return the reader
to the same tab, the same open rows and the same place. A URL with an
attachment's fullscreen rung, opened cold, SHALL open the attachment over the
Attachments tab with its row in view.

#### Scenario: One screenshot, one row
- **WHEN** a nested step carries a screenshot and the document repeats it at
  the end of the body
- **THEN** Results shows it once, in its step

#### Scenario: Fullscreen from a step keeps the place
- **WHEN** the reader opens a step's image fullscreen from Results and closes
  it by Escape, then again by the close control, then again by browser Back
- **THEN** each time Results is still the open tab, the step is open and its
  row is where it was, and the URL never carried `tab=attachments`

#### Scenario: A shared fullscreen link
- **WHEN** a URL with an attachment's fullscreen rung is opened cold and the
  fullscreen is closed
- **THEN** the reader is on Attachments with that attachment's row in view

#### Scenario: The tab's order
- **WHEN** a result has an attachment in Set up, two in steps, one of its own
  and one in Tear down
- **THEN** the tab lists them in that order under the headings Set up, Test
  body, Test result and Tear down

### Requirement: Attachment previews cost nothing until opened and recover
No attachment's bytes SHALL be requested before its row is opened, in a step
or on the Attachments tab. An image comparison
(`application/vnd.allure.image.diff`) SHALL open as a two-way comparison built
from the package's own component, with the raw file still downloadable; a
comparison that cannot be read as one SHALL say so and offer the download.

A failed read SHALL show the server's message with Retry; Retry, and closing
and reopening the row, SHALL each ask again. The placeholder for bytes that no
longer exist SHALL offer no Retry. The words of both stay those of the
requirement "Missing attachments follow the registry".

#### Scenario: Nothing is fetched on arrival
- **WHEN** a result with an image inside an open failed step is opened
- **THEN** no attachment request is made until the image's row is opened

#### Scenario: An image comparison
- **WHEN** an `application/vnd.allure.image.diff` attachment is opened
- **THEN** the expected and the actual image are shown with the difference,
  switchable by keyboard; a malformed one says it cannot be shown and
  downloads

#### Scenario: The storage comes back
- **WHEN** an attachment's read answered 503 and the reader activates Retry
  after the storage recovered
- **THEN** the attachment shows

#### Scenario: Bytes that are gone
- **WHEN** the read answers the 404 placeholder
- **THEN** the message stands with no Retry

### Requirement: An attachment opens on its own page
Every attachment that is present SHALL offer "Open in a new tab": the bare page
`/testruns/{run}/attachments/{hash}`, which SHALL show an image, a video or
text and SHALL offer every other kind as a download. An HTML document SHALL
keep the page's standing treatment: the sandboxed frame with every script
blocked, whatever the chip's setting allows. A failed read SHALL show the
shared error state with Retry; absent bytes SHALL say so.

#### Scenario: A screenshot in its own tab
- **WHEN** the reader activates "Open in a new tab" on an image
- **THEN** a new tab shows the image, and the report is as it was

#### Scenario: A log in its own tab
- **WHEN** the page opens a text attachment
- **THEN** the text is readable on the page and downloadable

#### Scenario: Uploaded HTML
- **WHEN** the page opens an HTML attachment that carries a script
- **THEN** it renders in the sandboxed frame and the script does not run
