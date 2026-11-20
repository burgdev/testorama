# ui-shell Specification

## Purpose
TBD - created by archiving change add-ui-shell. Update Purpose after archive.
## Requirements

### Requirement: Live test run view
The UI SHALL show a test run's live progress (counters, arriving results, known-failure
badges) over SSE with automatic polling fallback, pausable by the user.

#### Scenario: Watching a live run
- **WHEN** results stream into a live test run while a user watches
- **THEN** the grid updates in real time without manual refresh, and survives reconnects



### Requirement: Filterable test run list
The test run list SHALL support RSQL chip filtering (suggestions from /query/suggest),
group-by with top-N, sortable configured columns, saved/favorite filters, and URL-state
deep links.

#### Scenario: Shareable filtered view
- **WHEN** a user filters, groups, and copies the URL
- **THEN** opening that URL restores the same view



### Requirement: One shell, one trail

The app shell's top-bar breadcrumb SHALL render on every app route.
The split views (report, compare, defects) carry no second in-pane
breadcrumb while the shell is present; their panes start below the
top bar. Run-scoped trail tails live IN the top bar: the report route
ends its trail in the run switcher (a control, the grammar of the
project and dashboard selects beside it), the compare route in a link
into the current run's report plus the Compare leaf. Bare mounts
(`?nav=0`, no shell) keep their in-pane trail — there it is the
surface's only navigation context — and a run switch from either
surface carries the route query along explicitly (a bare mount never
loses `nav=0`, a maintainer view never loses `show=hidden`).

The run titles for these tails come from an id-keyed `runContext`
store the report and compare views write on fetch and the shell reads:
a stale detail can never render under another run's URL, and a failed
fetch honestly leaves the raw id.

#### Scenario: The report under the shell

- **WHEN** a user opens a test run's report route (no `?nav=0`)
- **THEN** the top bar reads Projects / [project select] / Test runs /
  [run switcher carrying the run's loaded title], and the report's left
  pane starts below it with no second breadcrumb

#### Scenario: The bare report mount

- **WHEN** the same report route carries `?nav=0` (no app shell)
- **THEN** the pane's own trail renders (Projects / project / run
  switcher) — the surface's only navigation context — and switching
  runs from it keeps the bare query

#### Scenario: An unknown run under the shell

- **WHEN** the run detail fetch fails on the report route
- **THEN** nothing is written to `runContext` and the shell's switcher
  trigger shows the raw run id, never another run's title



### Requirement: One h1 per page

Every page SHALL carry exactly one `<h1>`. In split views the LEFT
pane's title is the page's h1 (the report's run title, the registry's
"Defects"); RIGHT pane titles are h2 (the run overview title, the
selected test's heading). The compare page names itself with an h1
("Compare") leading its selector row. A resource-state page (below)
carries its state title as the h1; the router-level 404 adopts the
same grammar.

#### Scenario: The report's two panes

- **WHEN** a user opens a test run's report with the overview selected
- **THEN** the page carries exactly one h1 (the run's title in the left
  pane) and the overview pane's title is an h2

#### Scenario: The external result page

- **WHEN** a bare external result mount hosts the composed detail as
  the page's primary content
- **THEN** its heading renders as the page's h1 (the `headingTag`
  override); every split-pane mount keeps the h2 default



### Requirement: Tab strips scroll with an overflow affordance

Horizontally scrolling tab strips with hidden scrollbars SHALL share one overflow-affordance composable (the report's
summary tabs, the defect detail's tabs) MUST share ONE composable
(`useScrollFades`) keying a `data-scroll` state (`none` / `start` /
`middle` / `end`) from the strip's live overflow position (scroll
events plus a ResizeObserver on the strip and its children), with CSS
gradient masks fading the edge(s) that hold more content. Smooth
scrolling applies only when the user's motion preference allows it.

#### Scenario: More tabs than fit

- **WHEN** the report's summary tab strip overflows at the viewport
  width
- **THEN** the overflowing edge fades (data-scroll lights it) and a
  scroll gesture reveals the hidden tabs, instead of a clipped label
  with no sign more exist



### Requirement: The project select exists only in project scope

The top-bar project select SHALL render only on routes with a project
in scope. Global pages (Settings, Storage, the spaces overview, the
projects overview, the catch-all) render no placeholder select — their
trail reads Projects / [section leaf] — removing the disabled-looking
"Select project" placeholder at its root. Milestones joins the rail's
project group (Dashboards / Test runs / Test cases / Defects /
Milestones) so the page is reachable from the nav, not only from
Settings' configuration.

#### Scenario: A global page's trail

- **WHEN** a user opens Settings or Storage
- **THEN** the trail reads Projects / Settings (or Storage) with no
  project select and no "Select project" placeholder

#### Scenario: Milestones in the rail

- **WHEN** a user is inside a project
- **THEN** the rail lists Milestones beside its project-scoped
  siblings, and switching projects from it keeps the milestones scope



### Requirement: One shared not-found / error state for resources

Every surface whose resource failed to load SHALL render the one shared
component (a test run, a test case, a defect, a project are all in scope): the ONE shared `ResourceState`
component instead of a per-surface variant: the EmptyState grammar
(watermark, title, hint) with the page's h1 and a back link to the
section list. The mode derives from the captured error's status
(`errorStatus` in errorText.ts): a 404 renders "[Kind] not found"
with an honest hint and NO retry (retrying a missing resource is
pointless); any other failure renders "[Kind] did not load" with the
message and guidance copy plus BOTH the retry and the back link. A
declarative mount with no captured error (the router-level 404) renders
the not-found posture with its explicit title and hint. List-level
failures that are not missing resources keep their list error state
with retry (a failed runs list is an outage, not a missing run).

#### Scenario: An unknown test run

- **WHEN** a user opens the report of an id no run matches
- **THEN** the page renders the resource state with the h1 "Test run
  not found", an honest hint, a back link to Test runs, and no Retry
  button

#### Scenario: A failed load that is not a miss

- **WHEN** the run fetch fails at the network level
- **THEN** the page renders "Test run did not load" with the message
  and guidance, a Retry, and the back link



### Requirement: Deterministic back affordances

Every in-page back affordance on a test-detail surface SHALL navigate to a
deterministic destination derived from the resource in view — never
`router.back()`/history, which depends on how the page was entered and does
nothing when a shareable URL is opened directly (a pasted link, a new tab, a
bookmark). The sibling surfaces set the grammar: ResourceState's back link
goes to the section list, the defect compare's back goes to the defect, the
report's `(< back)` goes one level down — an open test selection closes, an
open tab-local selection (a defect on the Defects tab, an attachment on the
Attachments tab) closes, and otherwise it navigates to the project's runs
list, session flags riding along. The report's back button SHALL never
render disabled.

#### Scenario: The direct-compare page opened by a shared link

- **WHEN** a user opens `/projects/{p}/compare?left&right&run` directly (no
  in-app history behind the entry) and clicks `< Back`
- **THEN** the app navigates to the pair's run report (the `?run=` run),
  never a no-op

#### Scenario: No run context resolvable

- **WHEN** the compare page renders a guidance or error state with no run
  resolvable from the URL or the loaded pair and the user clicks `< Back`
- **THEN** the app navigates to the project's runs list

#### Scenario: The session flags survive the compare round trip

- **WHEN** any test-detail-opening link navigates (the report's last-runs
  strip cells, the case detail's history rows, the detail pane's vs links,
  the compare page's back)
- **THEN** `?nav=0` and `?show=hidden` ride along on the target URL, and
  the compare's own pair params (`left/right/leftRun/rightRun/run/case`)
  never leak onto the report URL

#### Scenario: The report's back at the entry posture

- **WHEN** the report is open with no test selected, no tab-local
  selection, and the viewer clicks `(< back)`
- **THEN** the app navigates to the project's runs list (the section-list
  grammar), keeping `?show=hidden`; the button was never disabled

#### Scenario: The report's back closes the tab-local selection first

- **WHEN** a defect is selected on the Defects tab (no test open) and the
  viewer clicks `(< back)`
- **THEN** the defect's test list closes back to the tab's overview state
  (no route change)



### Requirement: Live uploads merge into the loaded tree

An SSE wake SHALL merge into the loaded test tree: existing nodes
update in place (keyed rows patch, never remount), the expanded and
collapsed set survives every refresh (store-owned, scoped to the run
and grouping, restoring on switch-back), new nodes inherit their
group's state, and removals prune only on complete levels (a truncated
fetch's absent tail is pagination, not removal). Boot and filter or
grouper changes reset the tree (no stale rows from a filtered view);
only live waves merge.

#### Scenario: A collapse survives an upload wave

- **WHEN** a live upload streams batches while a group is collapsed
- **THEN** the group stays collapsed, its counts tick in place, mounted
  row components are not recreated, and scroll position is preserved

#### Scenario: A filter move resets honestly

- **WHEN** the user changes a filter whose result set is truncated
- **THEN** the tree shows exactly the fetched rows (no filtered-out
  stragglers) while the expansion state survives for the refill



### Requirement: The space selector
The app rail SHALL show a space selector ABOVE the Dashboards group,
exactly when the visibility-scoped projects listing spans more than one
space (a real space or the reserved `general` segment each count as
one). With one space there SHALL be no selector (the space still rides
every URL). The selector SHALL mark the current space (the route's own
segment, the current project's space for slug-healed URLs) and
switching SHALL navigate to the new space's landing page (member
projects + aggregate health). The collapsed (mini) rail keeps the
selector reachable as an icon button opening the same options.

#### Scenario: More than one space
- **WHEN** the projects listing spans spaces `Platform` and `Payments`
- **THEN** the rail shows the selector above Dashboards with the
  current space selected, and choosing `Payments` opens the Payments
  space landing

#### Scenario: One space
- **WHEN** every visible project lives in one space (or all are
  ungrouped)
- **THEN** no selector renders and project URLs still carry the space
  segment



### Requirement: Deep-linked test detail at every tier

The system SHALL open a single test's detail (the mobile sheet on compact
tiers, the panel on wide) when a URL selects that test, on every viewport
tier.

#### Scenario: Mobile deep link opens the test

- **WHEN** a 390px viewport loads a report URL selecting one test
- **THEN** that test's detail is visible (the sheet), with its History and
  Retries tabs reachable



### Requirement: The last-runs strip fits and identifies

The system SHALL keep the last-runs strip within its pane, always show the
current run, and label every cell with run-identifying text.

#### Scenario: Newest run visible on overflow

- **WHEN** the pane cannot fit all strip cells
- **THEN** the current run's cell remains visible and no horizontal
  overflow escapes the pane



### Requirement: Space URLs resolve by id or slug

The system SHALL render a space's member projects for both the id form
and the slug form of the space URL segment, per the opaque-segment law.

#### Scenario: The slug form after a reload

- **WHEN** a space URL carries the slug segment (the server's canonical
  form, e.g. after a 301 or F5)
- **THEN** the space landing shows the space's member projects



### Requirement: Actions render with the button system

The system SHALL render every user-facing action control through the
app's button classes with defined styles (tokens, states, focus), not
browser defaults.

#### Scenario: The Milestones tab's main actions

- **WHEN** the Milestones tab renders its Re-derive and New milestone
  actions and its archived toggle
- **THEN** each carries the app's button or toggle styling with visible
  focus states in both themes



### Requirement: Compare values readable at compact

The system SHALL keep base and current property values fully readable on
compact viewports, stacked as labelled full-width rows when the side-by-
side chips would truncate.

#### Scenario: A long property value at 390

- **WHEN** a compare properties diff renders a value longer than the
  chip width at 390
- **THEN** the base and current values render as full-width labelled
  rows with no mid-value truncation



### Requirement: The empty testruns state shows the ready-to-run upload command
The no-filter empty state of a project's testruns page (a project with zero testruns) SHALL render
the exact first-upload CLI command for THIS project in a copyable code block: the
`testorama` binary name, the `--api-url` flag carrying the server URL the web client itself
uses, the `--project` flag carrying the project's URL segment from the current route, a
`--testrun-ref` value, and a `--results-dir` value — mirroring the command shape the quick
start and the CLI reference teach.

#### Scenario: A project with no testruns

- **WHEN** the visitor opens a project's testruns page and the project
  has zero testruns and no filter is active
- **THEN** the empty state shows the upload command containing the
  project's URL segment, next to a copy affordance, plus a link to the
  CLI how-to documentation

#### Scenario: A filter that matches nothing

- **WHEN** a filter is active and matches no testruns
- **THEN** the empty state keeps its filter-clearing shape and SHALL
  NOT show the upload command (the project may hold runs)

#### Scenario: Copying the command

- **WHEN** the visitor activates the copy affordance
- **THEN** the exact rendered command text is written to the clipboard
  and the affordance confirms the copy

#### Scenario: A server with a login

- **WHEN** the server's auth mode is not none
- **THEN** the empty state adds one line naming the login step
  (`testorama login`, or CI's `TESTORAMA_API_KEY`), because the bare
  command would be rejected there
- **AND WHEN** the server runs auth=none
- **THEN** no login note is shown

### Requirement: Spaces loads commit monotonically

The spaces management section's load flow SHALL guard its state commit
with a monotonic sequence: only the latest in-flight load may write
list state, loading flags, or error state.

#### Scenario: A stale load resolves after a newer one

- **WHEN** an older load's feed resolves after a mutation-triggered
  load has already committed fresher state
- **THEN** the stale response is dropped — its spaces never appear and
  it cannot clear or set loading/error state owned by the newer load



### Requirement: A failed members fetch surfaces honestly

WHEN a space's detail fetch fails, the section SHALL show a per-row
"Members did not load." line and SHALL NOT render the no-members copy
under a nonzero project count; the rest of the table SHALL still load.

#### Scenario: One space's detail read fails

- **WHEN** the list feed succeeds but one space's detail request fails
- **THEN** that row keeps its project count and says the members did
  not load, while every other row renders its members normally



### Requirement: The last-runs strip counts the true history

The strip's count line SHALL name the true collapsed run total: the
"N of M runs" form whenever the pane or limit clips a deeper history,
and the "N runs so far" form ONLY when the entire history is thinner
than the strip's limit. The "Last N runs" heading keeps its fitted-N
meaning.

#### Scenario: A deep history under a small pane

- **WHEN** the history holds 12 runs and the pane fits 4 cells
- **THEN** the count line reads "4 of 12 runs" — never "4 runs so far"

#### Scenario: A young history

- **WHEN** the whole history holds fewer runs than the limit
- **THEN** the count line keeps the "N runs so far" form



### Requirement: The last-runs labels disambiguate at compact

The strip's cell labels SHALL drop the day on same-day neighbours (the
day rides only the day-change cell or a window's unshared edge), and no
two visible labels SHALL read identical — two runs inside one minute
disambiguate by the run-identity tail.

#### Scenario: Several runs share a day inside a multi-day window

- **WHEN** consecutive cells run on the same day
- **THEN** only the day-change cell carries the day; the same-day
  cells keep the short time-only form, so a 76px cell never truncates
  the minutes away into identical labels

#### Scenario: Two runs inside one minute

- **WHEN** two visible cells share the same formatted label
- **THEN** the later cell prefixes its run identity (e.g. "#N ·"),
  keeping every visible label distinct



### Requirement: The button law reaches every vocabulary user

The system SHALL render every button-vocabulary class user through the
tor-btn carrier floor, and the embedded report SHALL meet the status
ink law in both themes.

#### Scenario: The unassigned lane's Load more

- **WHEN** the unassigned runs lane renders its Load more action
- **THEN** the button carries the app's button styling, not browser
  defaults



### Requirement: The run totals render one line

The run overview SHALL render the run's totals as a single row of
status chips (SVG status glyphs, optically centered, with counts),
labeled "Run totals", without a second per-group visual line.

#### Scenario: The overview's totals at a glance

- **WHEN** the run overview renders its totals section
- **THEN** one chip row shows every outcome with its count and a
  centered icon, under the "Run totals" label



### Requirement: The spaces management table shows membership

The settings Spaces section SHALL show every space with its member
projects listed inline by name, and SHALL offer assign, move, and
unassign controls in place.

#### Scenario: The owner asks which projects are in which spaces

- **WHEN** the owner opens settings > Spaces
- **THEN** every space row lists its member project names, and each
  member carries unassign and move controls

#### Scenario: The owner assigns or removes a project

- **WHEN** the owner assigns, ungroups, or moves a project on the
  management surface
- **THEN** the member list updates in place, with no manual page
  refresh (the owner, 2026-11-15: "when I add a new or remove it again
  the list is not directly updated, I need to refresh the page")

#### Scenario: The owner types into the assign picker

- **WHEN** a large number of projects exists and the owner types into
  the assign picker
- **THEN** the options filter by name as typed and the selection is
  keyboard navigable (the owner, 2026-11-15: "project adding might be
  difficult if we have a large number of projects, maybe add a
  autocomplete select")



### Requirement: Grouping picks any dimension with autocomplete

The test runs (and dashboards) grouping picker SHALL offer the
property, label, and environment dimensions with typed autocomplete
search, following the unified filter picker's patterns.

#### Scenario: Grouping by an environment property

- **WHEN** the owner types an environment property name in the grouping
  picker
- **THEN** the runs group by that property's values



### Requirement: Grouped views align and reconcile

The grouped list SHALL render the group summary on the same columns as
its rows, with sums that reconcile with the rows shown and a rate that
matches those sums; row badges SHALL not shift the data columns.

#### Scenario: The group summary

- **WHEN** a group of four runs renders
- **THEN** its counts equal the rows' sums and its columns align with
  the rows' columns



### Requirement: Latest-per-group drives the statistics

When latest-per-group is selected, the system SHALL make the group and
global statistics reflect the selected runs, including when the last
run was.

#### Scenario: The global header under latest-per-group

- **WHEN** latest-per-group is active
- **THEN** the global count and the last-run recency describe the
  selected latest runs only



### Requirement: Cards and tables

The test runs list SHALL offer card and table views, persisted per
user; the dashboards SHALL support the same grouping dimension.

#### Scenario: Switching to cards

- **WHEN** the owner picks the card view on the test runs list
- **THEN** the runs render as summary tiles and the choice persists



### Requirement: Scrolling tables show the edge that holds more

The scrolling list tables SHALL render a visible right-edge fade
while more columns wait past it, and no fade at rest; the fade SHALL
be visible over plain rows, not only over colored content (the
Block-0 round-2 must B0R2-02: the mask keyed the right edge but
revealed the pane's own background color under the rows).

#### Scenario: A narrow table at scroll-0

- **WHEN** a scrolling table overflows at scroll-left 0
- **THEN** a right-edge fade renders over the scrolled content and
  no fade renders when nothing waits past an edge



### Requirement: The filter bar holds one height at rest

An empty filter bar SHALL render exactly one control-height row,
reserving no chip band (the Block-0 round-2 must B0R2-03: the ~40px
empty band above the input on every filterable route).

#### Scenario: The compact filter bar with no conditions

- **WHEN** the block-layout filter bar renders with no filter tokens
- **THEN** the bar occupies a single 32px row and grows only with
  chips



### Requirement: The rail centers and holds one grid

The navigation rail SHALL center its icon column on the rail's true
centerline, render every glyph on one size-and-stroke grid with one
gap token, and keep each icon's size and position identical between
the collapsed and expanded states — including through the width
transition itself.

#### Scenario: The collapsed rail

- **WHEN** the rail is collapsed
- **THEN** the logo mark, the space mark, every row icon and the
  build-info button center on ONE vertical line (the slot column
  [16..40] of the 56px rail), measured in the live DOM

#### Scenario: The width transition

- **WHEN** the rail collapses or expands
- **THEN** no glyph changes size or horizontal position at any frame
  (the row geometry does not flip between anchor modes mid-animation)



### Requirement: Spaces show a letter or an operator icon

A space without an operator icon SHALL render its first letter in the
icon box; an uploaded icon (svg or png, cropped, downscaled, stored as a
database blob) renders in its place.

#### Scenario: The space without an icon

- **WHEN** a space has no uploaded icon
- **THEN** its selector entry shows the space's first letter



### Requirement: The bottom bar holds five full labels

At compact widths the bottom bar SHALL show five items with Milestones
in More and no truncated label.

#### Scenario: The 390 bottom bar

- **WHEN** the viewport is 390 wide
- **THEN** five items render with full labels



### Requirement: The Meta panel follows the Allure metadata anatomy

The run's metadata surface SHALL render through the shared
MetadataSection component (the per-result Labels/Parameters anatomy):
quiet section header with Counter island, the two-column
`name → values` grid, values as quiet chips with copy affordance,
show-more over 8 rows. The tab, the section titles, and every label
read **Meta** (Allure calls the surface Metadata; the owner's word is
Meta). The sections read **Environments** (env.*/environment.* keys,
prefix-stripped), **Executor** (executor.*/build.*), and **Other**
(the remaining properties), and the tab carries the run's rendered
report links. The empty state SHALL name what lands here for a live
run.

#### Scenario: The metadata grid at a glance

- **WHEN** the Meta tab renders for a run carrying 14 properties
- **THEN** the sections show their counters, env.* rows prefix-stripped
  under Environments, executor/build rows under Executor, values render
  as chips whose full text rides the title attribute



### Requirement: Every vendored glyph renders whole

An icon rendered through the vendored SvgIcon SHALL draw with its
native viewBox at every pixel size the shell renders. Icons the
vendored set ships without a viewBox SHALL carry a patch whose grid
matches the icon's true path grid.

#### Scenario: An unpatched icon

- **WHEN** TorIcon renders a concept with no patch entry
- **THEN** the island props omit the viewBox key entirely (never
  `undefined`, which would overwrite the vendored default and clip
  the path to raw coordinate units)

#### Scenario: A patched icon

- **WHEN** TorIcon renders a patched concept
- **THEN** the patch grid matches the icon's path grid in the
  vendored bundle (16-grid icons patched to 16, 24-grid to 24)



### Requirement: The space letter is a designed mark

A space without an operator icon SHALL render its first letter as a
monogram tile — the shell's identity grammar (intent-primary fill,
control radius, 600 weight, optically centered ink), a distinct
visual unit beside icon glyphs, not a bare character sharing the
label's ink.

#### Scenario: The letter mark

- **WHEN** a space has no uploaded icon
- **THEN** its letter renders inside a filled, rounded tile whose ink
  center lands within 1px of the tile's geometric center, in the
  selector trigger, every dropdown row, the mini rail and the
  settings preview

#### Scenario: The mini rail's switcher affordance

- **WHEN** the rail is collapsed and more than one space exists
- **THEN** the corner chevron renders on a positioned wrapper (it
  must not participate in the mark's flex centering) with a lift-off
  ring, and the mark stays on the rail's centerline




### Requirement: The report's meta-tab law (fresh runs open on Meta)
The run-summary tab strip SHALL open on **Meta** when the loaded run
has zero results (the upload-start state: properties have landed, no
results yet), regardless of the session-persisted tab pick; the
auto-pick SHALL NOT persist to the session store. When the first
results arrive on such a run, the panel SHALL return once to Summary
unless the user has interacted with the strip since the auto-pick. A
user's explicit tab choice (click or arrow key) SHALL always win over
both, and SHALL persist session-scoped per project as before. Runs
with results keep the existing law unchanged (session pick, Summary
default).

#### Scenario: A fresh upload opens on Meta

- **WHEN** a viewer opens the report of a live run whose counters
  total zero and whose properties carry `executor.name` and
  `env.browser`
- **THEN** the Meta tab is selected, its panel lists the properties
  (env.* keys prefix-stripped first), and the session tab store is
  unchanged by the auto-pick

#### Scenario: Results land, the default returns

- **WHEN** the panel sits on the auto-picked Meta tab and the run's
  counters grow past zero through the live refresh
- **THEN** the panel switches to Summary exactly once; a viewer who
  clicked any tab in between keeps that tab

#### Scenario: The user's pick is sovereign

- **WHEN** the viewer clicks any tab on a resultless run
- **THEN** that tab shows and persists (session-scoped, per project);
  the auto-pick does not fire again for that visit


### Requirement: The report tree loads without shifting
The tests tree SHALL render once loaded (no visible reflow), with an
open-to-level control beside the hierarchy picker that expands to the
chosen level and marks contained levels active.

#### Scenario: Open to Suites

- **WHEN** the reader clicks the Suites level button
- **THEN** the tree expands to that level and the contained level
  buttons (e.g. Parent, Suite) show active


### Requirement: Tab and collapse state persist in the report
Tab switches SHALL preserve the tree and Meta panes' state (no
rerender, collapse memory) while the report stays open.

#### Scenario: Meta and back

- **WHEN** the reader switches to Meta, collapses sections, returns to
  Tests
- **THEN** the tree renders identically to before the switch


### Requirement: The test view carries the defect surface
The test view SHALL show the same defect master-detail as the defects
view (suggestions clickable with their tests, inline confirm and issue
actions), list the selected test's run history on the left, and mark
defect status (muted/confirmed/suggestion) as an icon in tree rows
with quick-filter access.

#### Scenario: A suggestion confirmed in place

- **WHEN** the reader opens a test's Defects tab and confirms a
  suggestion
- **THEN** the defect updates in place without leaving the test, the
  status icon updates, and no full reload occurs


### Requirement: Filter tokens and quick filters agree
Quick-filter selections SHALL insert real filter tokens; value pickers
SHALL prefill current values; tokens SHALL be inline-editable;
overflow pills SHALL only appear when space genuinely lacks; OR groups
SHALL match the union of their terms.

#### Scenario: The OR group

- **WHEN** the filter is name ~ a or name ~ b
- **THEN** results match either term


### Requirement: The defect surfaces in the corrected shape
The test detail's Defects tab SHALL be compact (collapsed defect and
suggestion lists, no run history); the test's history rows SHALL carry
the defect badge (the DFC short id, the reusable tooltip); and the
run's Defects tab SHALL mirror the main defects view (the flat
filterable list, the full detail with the run-scoped tests list).

#### Scenario: The history badge

- **WHEN** a history row's testrun result carried a defect
- **THEN** the row shows the bug icon + DFC-2S4RW67 badge and the
  tooltip carries the full state

#### Scenario: The run tab list

- **WHEN** the reader opens a testrun's Defects tab
- **THEN** the flat list shows the run's defects and suggestions with
  the main view's filters, and the detail pane lists the tests in this
  testrun


### Requirement: The filter groups and reorders blocks
The filter SHALL express bracket grouping (an OR inside an AND) with
drag-and-drop and keyboard block reordering, composed through every
filter consumer recursively, with the RSQL grammar as the oracle.

#### Scenario: A bracketed filter

- **WHEN** the reader groups (name~=login,status==failed) and adds
  duration=gt=1000
- **THEN** the wire carries the bracket intact and the client
  evaluation matches the grammar's semantics


### Requirement: The report and defects surfaces serve mobile
The report view and the defects view SHALL serve the mobile reader:
tests win the viewport (headers collapse on scroll, the second header
row and the navbar step aside), quick filters touch-scroll with
icon-only collapse, rows densify (status letters, end-truncated
names), the tree indents tighter with aligned guides and status icons,
and the screenshot fullscreen opens on touch.

#### Scenario: The tests list on a phone

- **WHEN** the reader scrolls the tests list at 390px
- **THEN** the header info collapses, the quick filters scroll under
  the thumb, and each row stays small in height with a T/P/B/F/S
  status letter and an end-truncated name
