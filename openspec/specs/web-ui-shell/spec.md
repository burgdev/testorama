# web-ui-shell Specification

## Purpose

The web application shell and shared front-end platform: navigation spine, app chrome, the test-runs list surface, spaces UI, and the button, token and glyph laws every surface inherits.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `ui-shell` — 43 requirements — the app shell, the test-runs list surface, spaces UI, shared component laws — secondary: report-surface laws live in web-ui-reports
- `ui-refactor` — 18 requirements — navigation spine, chrome, report dialogs, projects landing — secondary: report surfaces live in web-ui-reports
- `design-system` — 5 requirements — status, chart and button contrast and vocabulary laws
- `ui-complete` — 2 requirements — operational UI surfaces and the uploading state
- `web-brand` — 2 requirements — the brand token set v2 and the diff mark token
- `ui-nav` — 1 requirement — TestOps-informed navigation and project flow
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
deep links. The filter SHALL render inside the page's `TorFilterBar` as its one
`TorFilter` (the first row under the page header), bound to `?filter=` and `?saved=` as
before; the app top bar SHALL render no filter, and the route meta key `filterable`
SHALL be retired (openspec add-ui-page-anatomy, R-U2).

#### Scenario: Shareable filtered view

- **WHEN** a user filters, groups, and copies the URL
- **THEN** opening that URL restores the same view

#### Scenario: The filter's home

- **WHEN** Test runs renders at any width after the change
- **THEN** the filter sits in the page's `TorFilterBar` under the
  header, the top bar carries no filter on any route, and a deep link
  with `?filter=` restores the same chips in the page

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
a stale detail can never render under another run's URL, and until a run
is read, and after a failed fetch, the tail shows the run's short id,
`RUN-` and its last 7 characters, never the raw id.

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
  trigger shows the run's short id, with the full id in a title attribute,
  never another run's title; the raw id reds the cell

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
summary tabs, the defect detail's tabs from 1024 up) MUST share ONE composable
(`useScrollFades`) keying a `data-scroll` state (`none` / `start` /
`middle` / `end`) from the strip's live overflow position (scroll
events plus a ResizeObserver on the strip and its children), with CSS
gradient masks fading the edge(s) that hold more content. Smooth
scrolling applies only when the user's motion preference allows it.
Below 1024 the defect detail's tab strip SHALL NOT scroll: the tabs
beyond the measured strip width SHALL collapse into a More menu (a
popover listing each hidden tab with its label and count, its trigger
reading the active tab's label while the active tab is among them),
the tabs law the dashboards' strip already keeps (openspec
unify-defects-runs-anatomy, Q4, PENDING THE OWNER'S WORD).

#### Scenario: More tabs than fit

- **WHEN** the report's summary tab strip overflows at the viewport
  width
- **THEN** the overflowing edge fades (data-scroll lights it) and a
  scroll gesture reveals the hidden tabs, instead of a clipped label
  with no sign more exist

#### Scenario: The defect's tabs on a phone

- **WHEN** the defect detail renders in the sheet at 390

- **THEN** the tabs that fit render in the strip with no sideways
  scroll, the rest are items of the More menu, and picking one from the
  menu activates it with the trigger reading its label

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
with retry (a failed runs list is an outage, not a missing run), save
for a filter the server cannot read: asking again returns the same
refusal, so that state offers Edit filter and Clear filter in Retry's
place (openspec simplify-filter-field, "A list whose filter cannot be
read offers Edit and Clear").

THE COPY OF THE PROJECTS LIST'S FAILURE IS BY FAILURE KIND, composed through
the one error-copy helper (`errorText.ts`) — the two projects-list states
are the ones that wore a literal key hint; every other list-level failure
keeps the copy it shows today and owes the kind in its own change: a
network failure (status 0) and a 401 or 403
keep the reachability hint ("Check the server is reachable and your API
key is valid (Settings)."); a 5xx reads "server error" in the title, shows
the correlation id the server sent — read from the message's "correlation
id <id>" sentence, shown whole as sent — and never wears the API key hint:
with an id the hint is to quote it; without one the server's own guidance,
or, when it sent none, a retry-and-report sentence; a failure with no
status keeps its message and wears no hint; any other 4xx keeps its own
message and its own guidance. No view hands the state a literal API key
hint. The projects list (`DashboardView`, `SpaceView`) SHALL derive its
error state from the kind; the store keeps the thrown value, never a
flattened message.

THE KIND IS EVERY `TorErrorState` HOST'S (fix-error-copy-by-kind-everywhere:
the debt the paragraph above names, paid). The eleven other `TorErrorState`
hosts — `TestRunsView`, `CasesView`, `DefectsView`, `MilestonesView`,
`StorageView`, `CustomPatternsSection`'s two states, `ResultDefectLinks`,
`DetectorsSection`, `DetectionPolicyForm`, `UnassignedRunsLane`,
`MetricHistoryPanel` — SHALL derive their copy from the kind through the
same helper by the one shape the design-system spec states (the thrown
value kept, the copy derived, the operation named once as the `what`:
"<Thing> unavailable"), so on a 5xx each reads "server error (<status>)"
with the correlation id whole as sent and never names the API key, a
network failure and a 401 or 403 keep the reachability hint, and a 4xx
keeps its own message and guidance, save for the `filter` kind (a 400
whose code is `bad-filter` or `unknown-field`), whose title is "This
filter cannot be read" and whose guidance is the server's reason
(openspec simplify-filter-field). What yields to the table: a literal
guidance that named no next step a reader can take (the milestones
list's and the unassigned lane's developer notes), a title's claim about
the server's mounting that the server no longer answers (a 404 on the
milestones list reads the client kind), a local fallback hint (the
storage view's "retry is safe") and the literal guidance that carried the
operation while the title carried the server's message (the custom
patterns list, the plugin switches, the result's defect links). What
stands: a surface's own credential sentence that is truer than the
reachability hint — the storage view's admin-plane pair on a 401 and a
403, verbatim. A host whose failed refresh keeps rows on screen SHALL
feed its inline stale note the server's message alone, as before (the
note is the one-line strip's own contract, not this rung).

#### Scenario: An unknown test run

- **WHEN** a user opens the report of an id no run matches
- **THEN** the page renders the resource state with the h1 "Test run
  not found", an honest hint, a back link to Test runs, and no Retry
  button

#### Scenario: A failed load that is not a miss

- **WHEN** the run fetch fails at the network level
- **THEN** the page renders "Test run did not load" with the message
  and guidance, a Retry, and the back link

#### Scenario: A 500 on the projects list
- **WHEN** the project list answers 500 with the message "internal
  error; quote correlation id 4895250ed57b when reporting this"
- **THEN** the error state reads "Projects unavailable: server error
  (500)", shows `4895250ed57b` whole between the title and the hint, the
  hint reads "Quote the correlation id when reporting this.", and no API
  key hint renders; under a 403 and under a network failure the key hint
  stays; with the kind test inverted or the hint restored on 5xx, the pin
  fails

#### Scenario: A 500 on any other error state
- **WHEN** any of the eleven hosts' own read answers 500 with the message
  "internal error; quote correlation id 4895250ed57b when reporting this"
- **THEN** the error state reads "<its what>: server error (500)", shows
  `4895250ed57b` whole between the title and the hint with the same
  `title`, the hint reads "Quote the correlation id when reporting this.",
  no API key hint renders and the opaque sentence is nowhere; under a
  network failure and a 401 the reachability hint stays (the storage
  view's 401 and 403 excepted: its scenario below) and under a 404 the
  server's own message and guidance render; with the kind test inverted
  at any host, the hint restored on a 5xx, or a host still flattening
  its message to a string (no id line under a 500), the pin fails

#### Scenario: A 404 on the milestones list
- **WHEN** the milestones list answers 404 with the server's own message
- **THEN** the list tab reads "Milestones unavailable: <the server's
  message>" with the server's guidance and no claim about the server's
  mounting; the tabs and the Unassigned lane stay live as before; with
  the old claim back the pin fails

#### Scenario: The storage view keeps its admin-plane sentence
- **WHEN** the usage read answers 401 or 403
- **THEN** the state reads "Storage analytics are on the admin plane"
  with "use an admin key, or ask for a key with the usage:read grant",
  verbatim; under a 500 the same page follows the table ("Storage
  analytics unavailable: server error (500)", the id line, the quote
  hint, no "retry is safe"); with the generic hint replacing the
  admin-plane pair the pin fails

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
- **THEN** the picked row's detail closes back to the tab's list, the
  pick's hash segment replaced away (no page navigation, no history
  entry)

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

Where the strip heads a section whose own heading carries the run count (the test
case page), the line SHALL read "oldest to newest" alone: the count is said once.

#### Scenario: A deep history under a small pane

- **WHEN** the history holds 12 runs and the pane fits 4 cells
- **THEN** the count line reads "4 of 12 runs" — never "4 runs so far"

#### Scenario: A young history

- **WHEN** the whole history holds fewer runs than the limit
- **THEN** the count line keeps the "N runs so far" form

#### Scenario: The strip under a counted heading

- **WHEN** the strip heads the test case page's "Runs 14" at 390
- **THEN** it reads "Last 4 runs" and "oldest to newest", and no "4 of 14 runs"

### Requirement: The last-runs labels disambiguate at compact

The strip's cell labels SHALL read the day alone on the first cell of each
day and the time alone on the cells that follow it on the same day. A day or
time label SHALL NOT be cut by its 76px cell. The full date and time SHALL
stand in the cell's hover title and accessible name. No
two labels under one day SHALL read identical: two runs inside one minute
disambiguate by the run-identity tail. A time that recurs on another day stays
the time: the day cell before it tells the two apart.

#### Scenario: Several runs share a day inside a multi-day window

- **WHEN** consecutive cells run on the same day
- **THEN** the day-change cell reads the day ("Nov 9") and the same-day
  cells the time ("21:37"), so a 76px cell never truncates the minutes
  away into identical labels

#### Scenario: Every run on its own day

- **WHEN** ten visible runs fall on ten days
- **THEN** each label is its day, whole ("Dec 17"), and each accessible name
  starts with it and says the time

#### Scenario: The same time on two days

- **WHEN** a case runs at 02:00 and at 14:00 on each of two days
- **THEN** the labels read the day, "14:00", the next day, "14:00", each whole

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

The grouped list SHALL render the group summary on the same columns as its rows, with the group's WHOLE sums (every run the group holds, the number a complete walk of its rows reaches) and a rate that matches those sums; a group shown in pages SHALL name its whole count and how many rows it still holds. Under latest-per-group the sums SHALL be the selected runs'. Row badges SHALL not shift the data columns.

#### Scenario: The group summary

- **WHEN** a group of four runs renders
- **THEN** its counts equal the rows' sums and its columns align with the rows' columns

#### Scenario: A paged group keeps the whole truth

- **WHEN** a group of 42 runs is expanded to its first 10 rows
- **THEN** its header reads the sums of all 42 and its control reads "Show 32 more"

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
user; the dashboards SHALL support the same grouping dimension. The
choice SHALL apply from 1024 up; below 1024 the list's body renders as
`TorListRow` two-line rows whatever the choice (openspec
add-ui-page-anatomy, R-U6).

#### Scenario: Switching to cards

- **WHEN** the owner picks the card view on the test runs list
- **THEN** the runs render as summary tiles and the choice persists

#### Scenario: The choice below 1024

- **WHEN** the owner picked Cards and the viewport is 820 or 390
- **THEN** the runs render as `TorListRow` rows, and the Cards view
  returns at 1024

### Requirement: Scrolling tables show the edge that holds more

The scrolling list tables SHALL render a visible right-edge fade
while more columns wait past it, and no fade at rest; the fade SHALL
be visible over plain rows, not only over colored content (the
Block-0 round-2 must B0R2-02: the mask keyed the right edge but
revealed the pane's own background color under the rows). The law
SHALL hold from 1024 up, where a List table may still overflow; below
1024 no List table SHALL scroll sideways (the body renders as
`TorListRow` rows and a pinned identity column never renders), and
`useStickyColumns` and the edge fade SHALL be removed if no table
keeps them (openspec add-ui-page-anatomy, R-U6).

#### Scenario: A narrow table at scroll-0

- **WHEN** a scrolling table overflows at scroll-left 0
- **THEN** a right-edge fade renders over the scrolled content and
  no fade renders when nothing waits past an edge

#### Scenario: No sideways table on a phone

- **WHEN** Test runs or Milestones renders at 390 or 820 after the
  change
- **THEN** the body's container reports `scrollWidth` equal to its
  `clientWidth`, no column is clipped, and no edge fade renders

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

### Requirement: Navigation spine
The primary navigation MUST be `Projects · Dashboards · Test runs · Test
cases · Defects · Settings`. The first item is named **Projects** (the
promoted projects overview, formerly labeled "Dashboard"); Dashboards
sits second. A standalone Reports entry MUST NOT exist; the report
viewer MUST open from test-run surfaces.

#### Scenario: Reports is not a destination

- **WHEN** any navigation renders
- **THEN** no Reports entry appears and the viewer is reachable from
  test runs only

#### Scenario: Projects leads, Dashboards second

- **WHEN** the sidenav renders
- **THEN** the first item is labeled Projects (route /projects), the
  second is Dashboards, and the projects landing offers a cards/list
  presentation toggle

### Requirement: Standalone report URL renders the same viewer

The standalone `/testruns/{id}/report/` URL MUST render the same
wrapped viewer as the dialog and pane — UNLESS the testrun carries an
uploaded pre-generated report (report-snapshot artifact), in which case
that report MUST be served as-is at the URL.

#### Scenario: Same render standalone

- **WHEN** a testrun without an uploaded report is opened at its
  `/report/` URL
- **THEN** the page is the SPA shell mounting the wrapped viewer on
  the run's synthesized datasets — identical rendering to the dialog

#### Scenario: Uploaded custom report takes over

- **WHEN** a testrun has a report-snapshot artifact (remote import with
  `--include-report`)
- **THEN** `/report/` serves the uploaded static report, not the
  synthesized viewer

### Requirement: Report dialog

Opening a report from a test run MUST open the embedded viewer in an
in-page dialog with a fullscreen toggle and an external-link button
(target=_blank to the canonical report URL), without navigating away
from the runs context.

#### Scenario: Open in place

- **WHEN** a user opens a run's report and then closes the dialog
- **THEN** the runs context (filters, selection, scroll) is unchanged

### Requirement: Hybrid report surfaces

The report dialog MUST be the wrapped web-awesome viewer and MUST open
in split view (docked beside the runs context) with a fullscreen
toggle. The test-detail pane MUST be a custom view composed from
`@allurereport/web-components` (no full-report boot per selection),
rendering status header, properties, error, steps, and attachments via
the package's components. The standalone `/report/` URL MUST carry the
brand tokens in its served shell (no indigo without the SPA).

#### Scenario: Pane is instant

- **WHEN** a result row is selected
- **THEN** the detail renders from one API fetch — no report boot

#### Scenario: External viewer follows our colors

- **WHEN** `/testruns/{id}/report/` is opened outside the SPA
- **THEN** accents use the brand teal via the served shell's token block

### Requirement: Viewer brand theming

The embedded viewer mount MUST receive Testorama brand tokens (accent,
elevation, fonts) via the existing nonce'd shell; failure-status colors
stay Allure-true.

#### Scenario: No indigo accents

- **WHEN** the viewer renders
- **THEN** selection/active accents use the brand teal, not Allure
  indigo

### Requirement: Per-pane scrolling

The run-detail page MUST NOT produce a document-level scrollbar; each
pane scrolls independently. A regression test MUST pin this.

#### Scenario: Long run detail

- **WHEN** a run's results exceed the viewport
- **THEN** document.documentElement scrollHeight equals viewport height

### Requirement: Results tree grouping

The results API MUST expose grouped tree nodes for a run (`group_by`
suite/behaviors/package/file/any-label) with per-node counts and verdict
mix, children loaded lazily. The runs-detail results pane MUST offer a
collapsible tree view driven by it, with flat mode as a toggle.

#### Scenario: Large run navigates by suite

- **WHEN** a 5k-result run is grouped by suite
- **THEN** only node summaries load initially and expanding a node
  fetches its children

#### Scenario: Attachment opens inline

- **WHEN** an attachment is opened from the pane's Attachments tab
- **THEN** it renders through the served attachment mount with the
  correct content type

### Requirement: Extensible detail surfaces

The pane's attachment rendering MUST dispatch through a registry:
attachments carrying metric refs (per the snapshot metrics block) MUST
render an inline chart with a raw-data toggle; unknown types fall
through to the default renderer. The History tab MUST offer
label/env/param dimension filters (shared vocabulary with the filter
builder and metrics) driving server-side result filtering.

#### Scenario: Metric attachment renders as a chart

- **WHEN** a `text/csv` attachment carries metric refs on its result
- **THEN** the Attachments tab renders it as an inline chart with a
  raw-data toggle, not raw text

#### Scenario: History filtered by platform

- **WHEN** the History tab filters `platform=android`
- **THEN** only results with that label are listed, filtered
  server-side

### Requirement: Report styles namespace

The report mount MUST expose styles as route segments:
`/report/testorama/` (composed view, the default) and
`/report/awesome/` (the vendored app). The base path MUST serve an
uploaded artifact when present, else the testorama style. The SPA's
selection semantics live on the project-scoped report route
(`add-report-redesign`): no hash -> full report with nothing selected;
`#rid` -> full report with that test selected; the old
`?layout=single#rid` detail-only mount is superseded by the
chrome-free external page (SPA visits at the legacy style paths
redirect there). The testorama style MUST render all three stage
groups (setup, run steps, teardown) with attachments, and tabs for
History (dimension-filtered), Retries, Metrics, and Attachments.

#### Scenario: Style routing

- **WHEN** `/report/testorama/` and `/report/awesome/` are opened
- **THEN** each renders its style; future styles may join the namespace
  without touching the others

#### Scenario: Hash parity

- **WHEN** the same `#rid` opens in both styles
- **THEN** both show the full report with that test selected

#### Scenario: Setup and teardown render

- **WHEN** a result has beforeStages or afterStages
- **THEN** the testorama style renders them as first-class sections
  alongside run steps

#### Scenario: History filtered by a status set

- **WHEN** the History tab selects multiple status chips (e.g. failed
  and broken)
- **THEN** the server-side filter ORs the statuses — attempts matching
  either status are listed, never zero rows

#### Scenario: Truncated tree levels surface their cap

- **WHEN** a tree level exceeds the children cap (200 default, 1000
  max)
- **THEN** both tree surfaces show a showing-N-of-M indicator with a
  load-more affordance — never a silent truncation

### Requirement: New-project action on the projects landing

The projects landing SHALL offer a New project action, visible only to
principals that may create projects (the global-admin flag, the admin
key, auth=none's everyone-admin, an unrestricted key, or a key carrying
`projects:write` — a project-scoped wildcard principal does NOT see it).
The action opens a dialog with a required name and an optional
description; submitting creates the project through
`POST /api/v1/projects` and navigates into the (empty) project. The
dialog SHALL show the id the server will derive from the name, keep
focus management honest (focus starts in the name field, Esc closes, a
create in flight owns the dialog), and surface failures inline with
what-happened + what-to-do-next copy (a `409` names the taken name;
submitting without a name never reaches the API).

#### Scenario: Create and navigate

- **WHEN** an entitled principal submits the dialog with a name
- **THEN** the project is created through the API, the landing's project
  list refreshes, and the app navigates to the new project's Test runs
  section

#### Scenario: Hidden without the right

- **WHEN** a viewer key or a project-scoped wildcard principal renders
  the landing
- **THEN** no New project action appears (a dead button is never shown)

#### Scenario: Collision is inline and honest

- **WHEN** the create answers `409 project-name-taken`
- **THEN** the dialog stays open with an inline error naming the
  collision, and no navigation happens

### Requirement: Projects landing view toggle
The projects landing SHALL offer a persistent Card/List view toggle defaulting to cards. <!-- synthesized in sync-openspec-specs: normative lead + scenario — the archived body carries neither keyword nor scenario header -->
- **WHEN** the projects landing renders with at least one project
- **THEN** a segmented toggle offers Card view (default) and List view
- **AND** the choice persists per user in localStorage
  (`tor-projects-view`), defaulting to cards on first visit
- **AND** both views open a project into its Test runs section

#### Scenario: View toggle persists per user
- **WHEN** the projects landing renders with at least one project
- **THEN** a segmented toggle offers Card view (default) and List view, the choice persists per user in localStorage (tor-projects-view), and both views open a project into its Test runs section

### Requirement: Parameterized run chrome
A testrun report route SHALL keep the app shell on by default and render bare only under `?nav=0`. <!-- synthesized in sync-openspec-specs: normative lead — the archived body carries no SHALL/MUST -->
- **WHEN** a testrun report route renders
- **THEN** the app shell (sidenav + topbar) stays ON by default and the
  report route carries NO `meta.bare`
- **WHEN** the same route is opened with `?nav=0`
- **THEN** the report renders bare (the `?embed=1` derived-bare
  pattern, per-URL): no sidenav/topbar; the report header keeps its back
  verb, and its Overview verb where web-ui-reports' "Two-panel layout with
  left-only header" renders it
- **AND** the report view's own ThemeToggle renders ONLY when the shell
  is absent — with the shell present the topbar's toggle is the one
  control, never a duplicate

#### Scenario: Shell on (default)

- **WHEN** `/projects/{p}/testruns/{id}/report` opens
- **THEN** the shell renders around the report, the back verb is present,
  and no second theme toggle appears in the report header

#### Scenario: Shell off (?nav=0)

- **WHEN** the report URL carries `?nav=0`
- **THEN** the report owns its whole viewport, the back verb is present,
  and the report header carries its own theme toggle

#### Scenario: Legacy bare routes unchanged

- **WHEN** the dev compare harness, external view, login, or bare
  attachment routes open
- **THEN** their `meta.bare` behavior is exactly as before (embed shell
  served, no sidenav/topbar)

### Requirement: One split separator everywhere
Every resizable split view (the report's list|detail split, the compare page's list|pair split) MUST use
ONE shared separator treatment (a single component consuming `--tor-split-*` tokens from
brand.css): the compare hover behavior the user picked ("move obvious" — the accent line on
hover/drag/focus), a resting line thinner than the compare page's old 6px block, and a small
centered drag handle (grip dots) revealed on hover, drag, and keyboard focus. The WAI-ARIA
focusable-separator pattern is preserved: aria-orientation, aria-valuemin/max/now in the
view's own units, arrow-key resizing, Home/End bounds, double-click AND Enter reset; pointer
drags persist on release, never per move. Width bounds: the minimum pane width is LOWER for
both panes (240px list / 280px content) and the list/left pane is capped at 560px (the
500–600px band).

#### Scenario: Same separator, both splits

- **WHEN** a user hovers the report's list|detail separator and the
  compare page's list|pair separator
- **THEN** both show the identical accent line + grip handle treatment
  (one component, one token set — no per-view separator CSS)

#### Scenario: Keyboard resize and reset

- **WHEN** the separator has keyboard focus and the user presses
  ArrowLeft/ArrowRight, Home/End, or Enter
- **THEN** the split steps in the view's units, hits its bounds, or
  resets to its default — with aria-valuenow tracking every change

### Requirement: The overview is the report's default pane
Opening the report route with no `#<result-hash>` selection MUST
render the run's OVERVIEW dashboard in the details pane (the same
composed RunOverviewView the run-detail route rendered — composed,
never duplicated; embedded mode drops its Show report button),
matching the vendored AWESOME report, which opens on its overview.
The header navigation is `(< back)` (one level down per press: it closes
the selected test, then a pick, then leads to the test runs list; never
disabled) plus an `(Overview)` verb where web-ui-reports' "Two-panel
layout with left-only header" renders it. The bare
run-detail route (`/projects/{p}/testruns/{run}` without `/report`)
is RETIRED: it redirects to the report route preserving query and
hash, and no in-app surface links to it anymore.

#### Scenario: Report opens on the overview

- **WHEN** a user opens `…/testruns/{run}/report` with no hash
- **THEN** the right pane is the overview dashboard (summary donut,
  trend, environment, executor) — no "Select a test" empty state

#### Scenario: Back from a test

- **WHEN** a test is selected from the tree at 1440 and the user clicks
  `(< back)`, which reads "Overview"
- **THEN** the selection closes (the hash empties) and the overview
  pane returns; scroll, filters, and tree expansion survive

#### Scenario: Legacy run URL

- **WHEN** a user opens `/projects/{p}/testruns/{run}` (old bookmark,
  link, or history entry), with any query and hash
- **THEN** the route redirects to `…/testruns/{run}/report` with the
  query and hash intact

### Requirement: Background loading is cheap-check first and never rebuilds unchanged data
FINISHED runs (lifecycle ≠ live) MUST NOT heavy-refetch on transport
ticks: the live store's polling-fallback/resume advisories trigger a
CHEAP summary-projection compare first (one light testrun-detail
fetch; status/counters/resultSeq/finish/hidden fields — the dedicated
server-side meta endpoint is the noted follow-up), and only a changed
projection escalates to the heavy refetch (results list + tree). The
finished-run background check cadence is 30–60s plus an immediate
check on tab re-focus (visibilitychange). LIVE runs are unchanged:
SSE arrivals still refresh on events. NO-FLICKER: when fetched data
is unchanged, the view keeps the previous reactive identities (no
results-array or run-object replacement), so the list is not rebuilt
and scroll, selection, and expanded state survive every refresh.

#### Scenario: Polling tick on a finished run

- **WHEN** the 3s polling fallback ticks while the run's summary is
  unchanged
- **THEN** at most the light summary check ran — no results/tree
  refetch, no list rebuild, no watcher re-fan-out

#### Scenario: The run actually changed

- **WHEN** a background check sees a changed summary projection
- **THEN** the heavy true-up runs (results, tree, header counters) and
  the pane reflects the new state

#### Scenario: Live settle with identical data

- **WHEN** a live run's debounced SSE settle refetches and the
  payloads are byte-identical
- **THEN** the previous state identities are kept — the derived
  watchers do not re-fire and the visible rows are not rebuilt

### Requirement: The nav rail's expanded layout (owner round 2026-11-09)

The navigation rail SHALL stand its brand row and every nav row on one grid in
both states: each icon slot's inline-start edge `--tor-nav-slot-inset` (16 px)
from the rail's border, so opening or closing the rail moves no glyph. Every nav
row (main items, tail items) SHALL read icon first, then the label, then the
badge chip beside the label: the label left-aligned and cut with an ellipsis on
its right, never wrapped. Two later owner words supersede the grammar this
requirement first recorded: "Testorama should be left aligned in normal mode"
(2026-11-16, openspec fix-nav-selectors) for the brand row, and "Why is normal
left navbar text right oriented? Should be left." (2026-11-10, openspec
fix-owner-round-nav-html) for the rows. Icons SHALL render at the ladder's `l`
rung (20 px, `--tor-icon-l`) in both states and labels at the 16 px type token
(`--tor-text-md`). The mini rail (56 px) shows its icons alone on the same grid,
with dot badges and no chip.

#### Scenario: One grid in both states

- **WHEN** the rail renders expanded and then mini
- **THEN** each icon's inline-start edge stands 16 px from the rail's border in
  both, and each expanded nav row reads `[icon][label][badge chip]` with the
  label left-aligned

#### Scenario: Icon and text sizes in normal mode

- **WHEN** the rail renders expanded
- **THEN** nav icons render at 20 px and labels at `--tor-text-md` (16 px); in
  mini the icons stay 20 px and no label shows

### Requirement: The build-stamp popover overlays, never pushes (owner round 2026-11-09)
The rail's build-info popover (mini mode) SHALL size to its content
(`width: max-content`, capped at `min(280px, calc(100vw - 80px))`) so it
never collapses to a one-character-per-line vertical column (the bug:
`left: calc(100% + 10px)` places the box beyond its containing block,
making shrink-to-fit resolve to min-content, which `overflow-wrap:
anywhere` reduces to one character). The popover SHALL render
absolutely positioned out of flow: opening or closing it MUST NOT
insert, remove, reorder, or move any node in the rail's tail (the
Storage, Settings, and info rows stay byte-identical). The build-stamp
concept SHALL use the `(i)` info icon, never a question mark.

#### Scenario: The tooltip is never vertical

- **WHEN** the popover opens in the mini rail
- **THEN** it renders one horizontal mono line (measured 279px wide on
  a 1440px viewport, capped at 280px), wrapping only at the cap

#### Scenario: The three bottom icons do not move

- **WHEN** the popover opens or closes (hover preview, pin, tap-away,
  Escape)
- **THEN** every tail row's and the info button's position is unchanged
  (measured before/after: identical bounding boxes)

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

### Requirement: Status text meets AA on its fill

The system SHALL render every status fill/text pair at a contrast ratio
of at least 4.5:1 in both themes.

#### Scenario: The passed count on Allure green

- **WHEN** a passed capsule renders its count on the Allure-parity green
- **THEN** the text pair measures at least 4.5:1 (dark ink, not white)

### Requirement: Charts read the declared ramp

The system SHALL paint non-status chart series from the declared
categorical ramp, never a library default palette.

#### Scenario: A multi-series metric line chart

- **WHEN** a metric line chart renders three non-status series
- **THEN** each series takes its color from the declared categorical
  ramp in declaration order

### Requirement: The status contrast gate fails closed

The contrast gate SHALL resolve every measured color through a parser
that handles the hex (3/4/6/8-digit) and rgb()/rgba() shapes, composite
alpha values over their base before measuring, and treat every other
color shape (color-mix(), oklch(), named colors) as UNMEASURABLE —
pinned in an explicit allowlist with count assertions, never silently
counted as passing.

#### Scenario: A token drifts to a non-hex shape

- **WHEN** a status fill or ink binding resolves to a shape the parser
  cannot measure (e.g. oklch() or color-mix())
- **THEN** the gate fails loudly on its measured-count assertion — the
  value is reported as skipped, never measured as NaN, and the pair
  never counts as passing

#### Scenario: An alpha fill is measured

- **WHEN** a measured fill carries alpha (an 8-digit hex)
- **THEN** the gate composites it over the canvas color before
  measuring, so the alpha is never silently dropped

#### Scenario: Every pair is measured or consciously skipped

- **WHEN** the gate runs
- **THEN** the measured-pair count equals the full status × theme
  matrix and the skipped list equals the pinned allowlist — a change in
  either number fails the gate

### Requirement: Status capsule rules pair fill and ink in one rule
Every CSS rule that paints a `--color-status-<s>-bg` fill — in the package css or the app's seam files — SHALL carry
the SAME status's `-on-bg` ink in the SAME declaration block, directly or through the rule's
own -fg custom property.

#### Scenario: A fill rule with no color declaration

- **WHEN** a rule paints a status fill but declares no text color
- **THEN** the gate flags it (the numeral would inherit whatever the
  parent sets)

#### Scenario: A fill and its ink split across two selectors

- **WHEN** the fill lives on one selector and the ink on another
- **THEN** the gate flags the fill rule — the pairing must be visible
  in one block

#### Scenario: A hard-coded white ink inside the rule

- **WHEN** a rule pairs a status fill with a hard-coded white color
- **THEN** the gate flags it (same-rule pairing fails by construction;
  the retired regex branch is no longer needed to catch it)

### Requirement: The button vocabulary law walks every file

The button-vocabulary law (primary/ghost/small) SHALL be enforced by a
file-walking gate over every Vue component: each `<button>` whose class
list uses the vocabulary either carries the tor-btn carrier or is
styled by a rule for that vocabulary class in the component's own
style sheet.

#### Scenario: A new surface writes an unstyled vocabulary button

- **WHEN** any component renders a `<button class="… primary|ghost|small …">`
  without tor-btn and without its own scoped rule for that class
- **THEN** the gate fails naming the file and the class list (this is
  the UnassignedRunsLane and PropertyTypeRegistry fault class)

### Requirement: Operational UI surfaces
The web UI SHALL theme all controls (no native select popovers), open a
single-test report view from result rows (right pane/dialog, synthesized
per-result dataset, no viewer fork), list result attachments, perform triage
actions, and show case history — closing the read-only gaps of the shell.

#### Scenario: Test click opens its report
- **WHEN** a user clicks a result row in test run detail
- **THEN** a right pane (dialog on narrow screens) renders the embedded
  report for exactly that test — steps, attachments, retry chain — without
  the suite-selection view, and the URL deep-links back to it

#### Scenario: Themed grouping popover
- **WHEN** the grouping dropdown opens in dark theme
- **THEN** the popover follows the app theme (no OS-default white panel)

### Requirement: Uploading state in the runs list

The runs grid (table + card) SHALL render the live grammar for leased runs:
the pulsing dot + `uploading`, replacing both the bare `live` word and
the `ended?` guess on those rows; the `ended?` inconsistency flag
remains only for live rows with NO warm lease and a stale recorded end
time, and the run's duration keeps ticking while uploading.

#### Scenario: A leased run in the grid

- **WHEN** a live run carries a warm upload lease
- **THEN** its grid row renders the pulsing dot + uploading instead of
  the bare live word, and the ended? flag stays suppressed

### Requirement: Brand token set v2 and component redesign

The web UI SHALL adopt the v2 brand tokens (teal ramp, elevation/border/radius/
shadow/motion scales, both themes) and the component direction from the design
direction document, honoring the keep-list. Status presentation (owner round
2026-11-11, fix-status-styles): badges and count clusters wear the AWESOME
filled-capsule grammar — saturated status fill, white numerals/labels, worst
status first — in BOTH themes; the quiet dot+label stays the table-density
presentation.

#### Scenario: Broken is reddish, failed stays red

- **WHEN** a broken and a failed result sit side by side in any view
- **THEN** both read as reddish-family but are distinguishable by lightness AND
  carry their label — never hue alone

#### Scenario: Counts are white-on-fill everywhere they render

- **WHEN** a status count renders in the report tree, the run summary strip,
  the runs list, or a dashboard surface
- **THEN** it is an opaque capsule in the status fill with white numerals
  (total stays neutral), in light AND dark mode
- **AND** the white-on-fill pair measures at least 4.5:1 on the composite
  (the nearest AA-passing step of Allure's own ramp when a raw awesome fill
  misses)

#### Scenario: Count clusters read worst-first

- **WHEN** several statuses share a cluster (tree bar, counter runs, summary)
- **THEN** the order is failed, broken, passed, skipped, unknown — failures
  never buried behind green

#### Scenario: The active tree row carries its status accent

- **WHEN** a tree row (leaf or group) is selected
- **THEN** it reads as a subtle lighter fill plus a thin accent line on the
  left edge colored by the row's own status (worst status for groups), with
  the row text unchanged

#### Scenario: Color is never the only signal

- **WHEN** any status surface renders (capsule, disc icon, verdict pill)
- **THEN** a label, glyph, or count rides along — fill plus white text is
  redundancy, never hue alone

### Requirement: Diff mark token (--tor-diff-*)
"Changed" on a compare surface is a DATA MARK, not a status: the changed chips, one-sided/status-changed row tints, +/− gutter glyphs, renamed-step tokens and the "content changed" strip count SHALL read
one dedicated golden-amber token set — `--tor-diff-text`, `--tor-diff-bg-subtle`, `--tor-
diff-border` — defined in `brand.css` for both themes (light `#8a5a06`, dark `#facc15`, with
oklab mixes), documented in DESIGN.md first (the token is a design decision before it is
code).

Rationale: the marks used to borrow `--color-status-broken-*`
(salmon after the v2 override) — a "3 changed" chip beside real
broken tests read as broken. The diff amber sits one step yellower
than the unstable/flaky amber (`--tor-status-unstable-*`) so a
changed chip never reads as a flaky verdict either.

#### Scenario: changed is not broken

- **WHEN** a compare list holds real broken tests and a changed-count
  chip beside them
- **THEN** the chip reads the diff amber and the broken statuses keep
  the status hues — the two are distinguishable at a glance (and the
  chip carries its text label, never hue alone)

#### Scenario: both themes carry the token

- **WHEN** the theme switches light ↔ dark
- **THEN** every diff mark follows `--tor-diff-*` per theme; no
  compare surface hard-codes a diff hue

### Requirement: TestOps-informed navigation and project flow
The web UI SHALL use user-facing vocabulary Test cases / Test runs / Defects with
TestOps nav ordering, provide a project-selection landing and prominent top-bar
selector, replace the filter affordance with a chip-pair builder popover, and
deepen the defects overview with provenance and per-test run health bars.

#### Scenario: First open with several projects
- **WHEN** a user opens the UI with no project in the URL and multiple projects
  exist
- **THEN** a project-selection landing lists them (recent activity + counts) and
  choosing one routes to Test cases

#### Scenario: Chip filter builder
- **WHEN** a user clicks + in the filter bar and picks field Status, then values
- **THEN** the condition renders as a field chip + value chip pair, the popover
  offers search + checkbox values + a No-value toggle, and the underlying RSQL
  round-trips through saved filters and URL state as before

### Requirement: Component tiers

The web UI SHALL organize components in tiers (tokens, `.tor-*` CSS
laws, `components/ui/` primitives, domain composites, views). A
primitive under `components/ui/` SHALL NOT import from `@/api`,
`@/stores`, `@/views`, `@/router` or a domain component directory. From
`vue-router` it MAY import only `RouterLink` and the `RouteLocationRaw`
type, and it uses `TorIcon` for glyphs. The layer stack SHALL be bound
to the router from outside `ui/` (`installLayers(router)`, called in
`main.ts`).

#### Scenario: A primitive imports a store

- **WHEN** a file under `web/src/components/ui/` imports from `@/stores`
- **THEN** `designSystemLaw.spec.ts` fails, naming the file and the law

#### Scenario: A primitive imports the router instance

- **WHEN** a file under `web/src/components/ui/` imports `@/router` or `useRouter` from `vue-router`
- **THEN** the law gate fails (L5)

### Requirement: One entity id rendering

Every entity id shown to readers SHALL render through `TorEntityId`
(DOM) or `shortId()` from `lib/entityId.ts` (text), as the display
prefix plus the last 7 characters of the id body, uppercase and
monospace. At rest the prefix reads `--color-text-muted` and the tail
`--color-text-primary`; on a fill that reaches the id the prefix reads
`--color-text-secondary` (the muted-on-fill law; design-system, "An
entity id's prefix steps on every fill that reaches it"). The
interactive chip's TAIL SHALL keep `--color-text-primary` on the chip's
own two fills, under the pointer and pressed: the link-coloured tail
is the hover affordance of every id that paints no fill of its own (the
text and link modes), where it sits on a plain surface
(fix-contrast-sites-3). The interactive chip's box SHALL be the chip
grammar's own, `padding: 0 5px`: the interactive mode's reset is
outranked by the chip's rest rule (the same change). The full id
is carried in `title`. The id is never truncated, and no other file
SHALL format an id.
AN INTERACTIVE ID KEEPS THE ID GRAMMAR's FACE (openspec
fix-narrow-tier-overflow: on the tip every button-mode id rendered in
its host's family, size and line-height). The interactive reset SHALL
declare no `font` shorthand: the family comes from the `.tor-mono`
class, the size and the line-height from the root rule, and the reset
SHALL leave the weight to the host (`font-weight: inherit`), so a copy
or card id reads the same mono face and `--tor-text-min` size as the
plain id beside it (the link mode reads them already). The text mode's
hit insets are cut for a 12 px line: with the grammar's line-height
they reach 24 by 24 on a fine pointer and 44 tall under a coarse one,
as written.

#### Scenario: A run id in a defect run row

- **WHEN** a run row renders `run_01M6VZA2NM02VB4BP69STV7QT7`
- **THEN** it shows `RUN-STV7QT7` with the full id in `title`

#### Scenario: A front cut is introduced

- **WHEN** a component renders `resultId.slice(0, 8)`
- **THEN** the law gate fails (L2)

#### Scenario: A foreign id

- **WHEN** `TorEntityId kind="defect"` receives an id without the `dfc_` prefix
- **THEN** it renders the raw string as plain text, with no chip, card or copy styling

#### Scenario: An id on a filled row

- **WHEN** an id renders on a row whose fill reaches it (the Defects
  picker's cursor row, a match row, the Defects tab's hovered,
  focused or selected row, a detection policy row under the pointer, an
  interactive chip under the pointer), in either theme
- **THEN** the prefix reads `--color-text-secondary` at least 4.5:1 on
  the painted fill while the tail stays primary, and on a row no fill
  reaches the prefix reads `--color-text-muted` as before; with the
  fill's step-up dropped the prefix reads the muted tier on that fill
  again and the contrast gate's site fails (design-system, "A step-up
  dropped reds the gate and the page")

#### Scenario: An interactive chip under the pointer, then pressed

- **WHEN** an interactive chip (`variant="chip"` with an action) is under
  the pointer, then pressed, on any surface, in either theme
- **THEN** its tail reads `--color-text-primary` on the chip's own fill
  over the chip's ground (about 12.31:1 light and 8.71:1 dark under the
  pointer, 11.56:1 and 7.55:1 pressed, where the link-coloured tail read
  4.56:1 and 4.81:1, then 4.29:1 and 4.15:1), its prefix the secondary
  tier (design-system, "The primitive's own chip under the pointer"),
  and its computed padding is `0px 5px`, the plain chip's; with the
  tail's rule dropped the contrast gate's two sites fail and the
  journey's History cell reads the link colour again (under AA pressed);
  with the padding declaration dropped the primitive's spec fails and
  the chip computes a zero padding, ten pixels narrower than its grammar

#### Scenario: An interactive id reads the id grammar's face

- **WHEN** the History list's defect chip, the styleguide's copy chip and its text-mode copy button, or the Detectors registry's copy chip render, in either theme
- **THEN** each computes the `--tor-font-mono` family at `--tor-text-min` (12 px) with the root's unit line-height, the same as the plain id beside it; on the tip the History chip read the host's 13 px sans face, the styleguide's copy chip 15 px, the registry's chip the row's 14 px (121 and 120 px wide in a 128 px column: 7 and 8 px spare; the grammar's face gives 107 px: 21 px spare)

### Requirement: Entity id actions

`TorEntityId` SHALL support exactly one activation per element: none,
link, copy, or card. In card mode, hover on a fine pointer SHALL show a
non-modal preview after 300ms. Click, tap, Enter, Space or ArrowDown
SHALL open the card as a dialog with focus inside. Esc SHALL close it
and return focus to the id. The hover preview SHALL start only for a
pointer event whose `pointerType` is `mouse`. Opening a popover SHALL
close its open siblings (same parent layer), while a popover opened
from inside an open layer nests above it. The interactive hit area
SHALL be at least 24px on fine pointers and at least 44px on coarse
pointers, without changing the visual size.

#### Scenario: Touch opens the card

- **WHEN** a user taps a defect id chip on a touch device
- **THEN** the defect card opens with its title, state, a copy button
  and an "Open in Defects" link, and tapping outside closes it

#### Scenario: Keyboard

- **WHEN** a keyboard user focuses a card id and presses Enter, then Esc
- **THEN** the card opens with focus inside, then closes with focus back on the id

#### Scenario: Sweeping a list of card ids

- **WHEN** a card is pinned on one run id and the user opens the card of the next run id in the same list
- **THEN** the first card closes and the second opens

#### Scenario: Touch on a hybrid laptop

- **WHEN** a user on a touchscreen laptop taps a card id
- **THEN** no hover preview starts and the tap pins the card

### Requirement: Per-entity cards behind one frame

Entity cards SHALL be per-kind components (defect, run, case,
suggestion, link). They are rendered inside one shared frame that owns
the header, copy, loading, failure and "Open" footer, and they are
loaded lazily from an injected registry. A failed fetch SHALL show
"`<Noun>` unavailable (pruned or hidden)" with the short id and no
Open link.

#### Scenario: Hover sweep

- **WHEN** a user hovers ten run ids in a list and returns to the first
- **THEN** the first card renders from cache without a second fetch

### Requirement: One copy behavior

Copy-to-clipboard SHALL go through `lib/clipboard.ts`, which falls
back when `navigator.clipboard` is unavailable (insecure context).
Success and failure SHALL be announced in a polite live region,
without a layout shift and without a toast.

#### Scenario: Plain-http deployment

- **WHEN** Testorama is served over http on a LAN and the user copies a token
- **THEN** the text is copied through the fallback and "Copied" is announced

#### Scenario: Copy inside a dialog over plain http

- **WHEN** the mint-token dialog is open over http and the user copies the new token
- **THEN** the fallback's temporary textarea mounts inside the dialog's layer (not in the inert background), the copy succeeds, focus returns to the copy button, and "Copied" is announced

### Requirement: The style guide

`web/STYLEGUIDE.md` SHALL document every `ui/` primitive. A `/styleguide`
route SHALL render every primitive in every state from fixtures (no
API), with theme, report-parity-scale and 390px toggles. The law gate
SHALL fail when a primitive lacks either entry.

#### Scenario: New primitive without docs

- **WHEN** `ui/TorFoo.vue` is added without a STYLEGUIDE.md section
- **THEN** the law gate fails (L9)

### Requirement: Design-system law gate with ratchet

`web/tests/designSystemLaw.spec.ts` SHALL enforce the laws in
DESIGN.md §4.3 (L1 to L20, and L21 to L25 as they landed: the audit's
second cluster and the icon laws). Each law has an allowlist of known
violators, kept per owning slice in `web/tests/designLaw/known/<slice>.json`:
one file per slice, the phase-E zones and the foundation slices
alike (`known/S3.json`, `known/S-N.json`, `known/S-L.json`), each
listed in its own slice's zone block in `zones.md`; there is no
shared foundation file.
The test SHALL fail when an unlisted file violates a law, and also when
a listed file no longer violates (the list only shrinks). A legitimate
match SHALL carry an inline `design-law-ok L<n>: <reason>` waiver, and
each zone's `known/<slice>.json` SHALL carry that zone's exact
per-law waiver counts (a `"waivers"` key), which the gate sums per law
and checks exactly; the gate SHALL fail on any difference, and
the spec file itself SHALL hold no waiver totals. Every law SHALL have a
fixture test that proves it flags a violation and passes a look-alike.
At closeout every list SHALL be empty.
The anatomy laws L26 to L36 (openspec add-ui-page-anatomy) SHALL be
scoped instead of listed: `laws.ts` exports them as `ANATOMY_LAW_IDS`
beside `LAW_IDS`, the ratchet run above iterates `LAW_IDS` only, and
SEED writes nothing for them; a separate block scans them over the
views in `web/tests/designLaw/migratedViews.ts` (`MIGRATED_VIEWS`, a
list that only grows, checked against the base (`@{u}` when set,
else the constant), plus
`ANATOMY_EXEMPT`, the deliberate non-pages with their reasons, plus
`KEPT_FILES`, the parity internals no law reads) and each migrated
view's zone components as `zones.md` names them, minus the kept files,
asserting zero violations and zero waivers; no `known/<slice>.json`
SHALL carry an entry for them; the closeout block SHALL assert that
`MIGRATED_VIEWS` plus the exempt paths equal the set of page views
(every `web/src/views/*.vue` file and every routed component outside
`views/`, derived from `routes.ts`), printing the missing views as
open tasks until then.

#### Scenario: A migrated file stays listed

- **WHEN** a zone lane removes the last raw clipboard call from a file still on the L3 allowlist
- **THEN** the gate fails until the entry is removed

#### Scenario: A look-alike is not a front cut

- **WHEN** a file contains `valid.slice(0, 3)` or `grid.slice(0, 2)`
- **THEN** L2 does not flag it, while `resultId.slice(0, 8)`, `row.caseId?.slice(0, 10)`, `caseId.value.slice(0, 10)`, `(suggestion.defectId || '').slice(0, 10)` and `s.defectId!.slice(0, 10)` are flagged

#### Scenario: An unannounced waiver

- **WHEN** a lane adds a `design-law-ok L2:` comment without changing the L2 waiver count
- **THEN** the gate fails, naming the law and the expected count

#### Scenario: An anatomy law has no list to land on

- **WHEN** a migrated view violates L28 and a lane tries to list it
  under a slice's `known` file
- **THEN** the closeout block fails on the L28 entry (no slice may
  carry one), the zero-waiver assertion fails on any `design-law-ok
  L28` comment, and the anatomy block fails naming the view

#### Scenario: The ratchet run does not iterate them

- **WHEN** the gate runs with every view still unmigrated and SEED
  mode is on
- **THEN** the L1 to L25 ratchet run and its known lists are
  unchanged, and no `known/<slice>.json` gains an L26 to L36 entry

#### Scenario: The scoped list is asserted at closeout

- **WHEN** every lane has landed and a routed view is missing from
  both `MIGRATED_VIEWS` and `ANATOMY_EXEMPT`
- **THEN** the gate fails printing that view; with the list complete
  it passes

### Requirement: Visual language

App chrome SHALL follow DESIGN.md §5: panes are flat (border, no
shadow) and shadows mark floating layers only; spring marks live state
only; font weights are 400/500/600 with 600 for headings and titles;
tracking comes from tokens; one focus ring (the global outline,
1px wide at a 2px offset, rows and tabs inset 1px — candidate D,
DESIGN.md §5.1.7); dense rows without
zebra stripes. Status hues, the `.tor-type-v1` scale and the embedded
viewer SHALL NOT change.

#### Scenario: A pane in dark mode

- **WHEN** a pane renders in dark mode
- **THEN** it has a 1px border and the top edge highlight and no drop shadow, while an open popover above it has the overlay shadow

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

### Requirement: Open, back and close

Opening SHALL be one of three verbs: navigate (route change, push),
select (URL selection; push when leaving the overview, replace when
stepping), or layer (the layer stack). Nothing selected in a
master-detail surface SHALL be the overview state, at its own URL. One
layer stack SHALL own Esc, Back, focus return and background
containment (`inert`). Esc and Back close the top layer only. The stack's capture-phase Esc listener SHALL call `preventDefault()` when it consumes an Esc, so bubbling handlers that respect `defaultPrevented` (the board's `exitBare`) do not act on the same key.

The Back guard SHALL detect a history traversal by the
`history.state.position` delta inside `beforeEach`, and SHALL return
its verdict synchronously (no `await` before a `false`). A Back
traversal with a non-URL-backed layer on top SHALL close that one
layer and cancel the navigation. A Forward traversal SHALL NOT be
intercepted while the stack is clean: non-URL layers close and the
navigation proceeds; a dirty top layer SHALL block a Forward traversal
with the same inline "Discard changes?" ask as a push, and a cancelled
traversal SHALL NOT be auto-replayed (on "Discard" the layer closes
and the app replays it: the replay waits for `isSettling() === false`,
then calls `router.go(delta)` with the cancelled traversal's original
delta, never a `push`). A guard registered before the layer guard
SHALL NOT await beyond a microtask, and a surface with a dirty state
SHALL register it on its layer's dirty contract instead of keeping
an `onBeforeRouteLeave` guard. The `afterEach` hook SHALL update the stable
position and close transient layers **only for confirmed navigations**
(`failure === undefined`); a cancelled navigation runs it with the
failure set and changes nothing. A second Back that
arrives before the first revert has settled SHALL close one more layer
(vue-router's relative reverts are safe because traversals process in
arrival order, not because the reverts are absolute). When the app
boots on a URL that carries a URL-backed layer or a
selection, it SHALL first replace the entry with the base URL and then
push the deep link, so that Back reaches the overview state; an alias
URL (`?nav=0`) is never rewritten — the base entry is bookkeeping
beneath it, and the address bar keeps the alias. Back SHALL
NOT leave the page while a layer is open, unless the page is the tab's
first in-app entry and the top layer is not URL-backed (a stated
limit). In that case a dirty layer SHALL arm the browser's
`beforeunload` prompt.

#### Scenario: Back on a phone with a traceback fullscreen

- **WHEN** a user on a phone opens a result, opens its traceback fullscreen, then presses hardware Back twice
- **THEN** the first Back closes the fullscreen and the second returns to the report overview, without leaving the report

#### Scenario: Nested Esc

- **WHEN** an entity card is open inside a compact detail sheet inside zen
- **THEN** three Esc presses close the card, then the sheet (to the overview), then exit zen, in that order

#### Scenario: Shared fullscreen link

- **WHEN** a user copies the URL while a traceback is fullscreen and a colleague opens it in a new tab
- **THEN** the report opens with that result selected and its traceback fullscreen, the first Back closes the fullscreen to the report, and only a later Back leaves the app

#### Scenario: Double Back

- **WHEN** three non-URL layers are open and the user presses Back twice within 30ms
- **THEN** exactly the top two layers close, the URL and the history length are unchanged, and the surface is not remounted

#### Scenario: Forward with a card open

- **WHEN** a card is open and the user presses Forward to a page they came back from
- **THEN** the card closes and the forward navigation happens

#### Scenario: Forward with unsaved input

- **WHEN** a dialog with unsaved input is the top layer and the user presses Forward
- **THEN** the inline "Discard changes?" ask appears, nothing closes and nothing navigates until they answer; on "Discard" the dialog closes and the app replays the traversal, on "Keep editing" nothing moves

#### Scenario: Dialog on the first entry

- **WHEN** a user lands on the defects page from a bookmark, opens the issue composer, types, and presses Back
- **THEN** the browser's leave prompt appears, because the in-app guard cannot intercept the first entry

### Requirement: Modal containment

Modal layers SHALL be contained by `inert` alone. Naive's focus trap
and auto-focus SHALL be off in every wrapper. While a modal layer is
open, every child of `body` except the top modal layer's container,
the non-modal layer containers above it, the toast outlet and the live
region SHALL be inert, including the containers of lower modal
layers. A popover opened from inside a modal layer SHALL render inside
that layer's container. Toasts and the live region SHALL stay outside
the inert set.

THE LANDING ON OPEN IS TWO STEPS. A modal push SHALL move focus onto
the layer's container in the push itself, before the owner's content
exists in it (the push makes `#app` inert, and a focus left on an
inert element would fall to the body, outside every layer); an owner
whose keys ride an element below the container SHALL land its own focus
on its first tick after its content mounts, as TorDialog and
TorFullscreen do on their panels, TorSheet on its frame and the popover
engine on its panel. A layer whose focus stays on its container is a
finding of its owner, never of the stack.

#### Scenario: A picker inside a dialog

- **WHEN** a user opens a select popover inside a TorDialog
- **THEN** the popover renders inside the dialog's layer container, its options are focusable and clickable, and Esc closes only the popover

#### Scenario: Nested dialogs

- **WHEN** a dialog opens a second dialog
- **THEN** the first dialog is inert while the second is open, and it becomes interactive again with focus back on its opener when the second closes

#### Scenario: A toast while a dialog is open

- **WHEN** an action inside an open dialog fires a "Saved" toast
- **THEN** the toast is visible and announced, and Tab stays inside the dialog

#### Scenario: The stack lands the container, the owner its own

- **WHEN** a modal layer is pushed with focus on open and its content
  mounts a tick later
- **THEN** focus rests on the layer's container from the push (never on
  an inert element of `#app` and never on the body), an owner's landing
  on its own tick moves it inside, and on the pop focus returns to the
  opener from wherever inside the layer it rested

#### Scenario: A sheet's keys answer from its own landing

- **WHEN** a sheet whose frame carries key handlers opens by a pointer
  press and by the keyboard, and a payload focuses one of its own
  fields on its mount
- **THEN** focus rests on the frame one tick after the push, never on
  the layer's container, the keys answer from the open with no tap
  into the body and the document's scroll is unmoved (before this
  change the focus rested on the container one level above the frame
  and the arrows were dead until a tap into the body: measured on the
  report's Defects sheet and the registry's sheet), and the payload's
  own landing stands

### Requirement: The presentation ladder

Surfaces SHALL use the lowest fitting rung: peek (popover), inline
expand, pane/sheet, dialog (acting only), fullscreen (one artifact),
zen (a whole surface without app chrome). The fullscreen rung MAY be
drawn as a window over the page where the page has room for it (web-ui-reports,
"An attachment opens in a dialog where the window has room"): it stays the
fullscreen rung, URL state and for reading, and the two rules on dialogs below
are the act dialog's alone. Each rung follows the contract table in
DESIGN.md §7.5. Dialogs SHALL NOT be URL state, and SHALL NOT show
read-only content (short page help excepted). Local, visible
consequences SHALL be confirmed inline, and `window.confirm`, `alert`
and `prompt` are banned.

#### Scenario: Unsaved dialog

- **WHEN** a user presses Back in a dialog with unsaved input
- **THEN** an inline "Discard changes?" ask appears inside the dialog and nothing closes until they answer

#### Scenario: An artifact in a window

- **WHEN** a user opens an attachment at 1440 and copies the URL
- **THEN** the artifact lies in a window over the report, and the URL reopens it

### Requirement: Zen mode

Zen SHALL be `?zen=1` on the same route. It hides the app chrome
(side nav, top bar, bottom bar, toasts queued), keeps the surface's
filters and tabs reachable, and is entered by the toolbar button or
`f`. It is exited by the exit pill, Esc (with no layer open), `f` or
Back. Entering and exiting SHALL NOT remount the surface. Zen SHALL be
a class on the full shell and SHALL NEVER be an input to App.vue's
embed branch. `?nav=0` SHALL remain the embed contract on the report.
On a dashboard board, and as `?nav=0&full=1` on a defect, it SHALL be
read in place as an alias of zen (no redirect). `?embed=1` SHALL remain
the bare mode on every route. Every query writer SHALL keep the session
flags (`zen`, `tv`, `fs`, `embed`, `nav`, `navcol`, `show`).

#### Scenario: Zen keeps state

- **WHEN** a user with a filtered defects list, a selected defect and a scrolled list enters and then exits zen
- **THEN** the filter, the selection, the tab and the scroll position are unchanged

#### Scenario: No remount

- **WHEN** the journey toggles zen through the exit pill, `f`, Esc and Back, and re-enters with a pushed `?zen=1` — on the styleguide harness in S-N, on the real board (`?nav=0`) and real defect (`?nav=0&full=1`) surfaces S-N's own commit moves out of the embed branch, and again on each zen surface (defects, report, compare, board) in its zone lane's journey
- **THEN** the surface root and `<main>` still carry the identity marks set before the toggles (a remount would build fresh nodes), and where a `data-tor-mount` counter exists — the harness, the zone lanes' real roots — it is unchanged

#### Scenario: An old fullscreen board link

- **WHEN** a wall screen opens a board URL with `?nav=0&tv=1`
- **THEN** the board renders in zen at the TV scale, inside the full shell, with the exit pill available

#### Scenario: Flags survive selection and filters

- **WHEN** a user in zen opens a fullscreen, closes it, and then steps every query writer the surface offers — the harness's section and toggles on the styleguide, the selection with `j`, a filter and a tab on the real surfaces
- **THEN** `zen=1` is still in the URL after each step

### Requirement: Live updates never move content under the user

Live events SHALL be handled as in DESIGN.md §8.5. Visible items
update in place without a toast. New list items go behind a "N new ·
Show" pill unless the user is at the top of a time-sorted list and
not hovering it. The open entity never overwrites unsaved edits.
Off-screen events toast at most once per 5 seconds, coalesced.

#### Scenario: A run arrives while scrolling

- **WHEN** a new testrun arrives while the user is scrolled down the runs list
- **THEN** no row moves, and a "1 new testrun · Show" pill appears at the list top

### Requirement: Visual and accessibility gates

The `web/tests/visual/` suite SHALL compare `/styleguide` sections and
the six key views against baselines (both themes, desktop and 390px).
Baselines refresh only through a deliberate `just visual update` that
is reviewed. axe-core SHALL report zero serious or critical
violations on the same set.

#### Scenario: An unreviewed visual change

- **WHEN** a lane changes a token and the defects view renders differently
- **THEN** `just visual` fails with a diff image until the lane refreshes the baseline and the review approves it

### Requirement: The Test runs list nests its groups by level

Under a grouping of two or three levels the Test runs list SHALL render one collapsible header per level (each deeper level indented one `--tor-space-4` step) with the reconciled counts and rate of the runs beneath it, and SHALL fetch a leaf group's rows with the composed filter of every ancestor level's predicate AND the active filter. Latest per group SHALL apply at the leaf level. The list's grouping control SHALL sit in its `TorFilterBar` quick slot, not in the page header's action row. The grouped list (`TestRunGroupedList`) SHALL be the one grouped surface of Test runs: the flat table (`TestRunTable`) SHALL declare no group row and take no `groups` or `groupKeys` prop, and `TestRunsView` SHALL pass none (openspec fix-tables-rest, item 4).

#### Scenario: A leaf under two levels

- **WHEN** the list groups by `verdict,env.os` and the viewer opens `failed › linux`
- **THEN** the rows fetched carry `verdict==failed` AND `env.os==linux` AND the active filter, and the header counts equal the rows' sums

#### Scenario: The control sits with the filters

- **WHEN** the Test runs list renders at 1440
- **THEN** the Group by control renders in the filter bar's quick row and the page header's action row carries no grouping control

#### Scenario: The flat table takes no groups

- **WHEN** `TestRunTable`'s declared props and imports, and `TestRunsView`'s bindings to it, are read
- **THEN** the table declares no `groups` or `groupKeys` prop and imports no `TestRunGroup`, and the view passes neither

### Requirement: An expanded group renders in pages and prefetches

An expanded group SHALL render its first 10 rows followed by a `TorLoadMore` reading "Show n more" (n the group's run count minus the rows shown; a press reveals loaded rows first and fetches on when they run out). A collapsed group header SHALL start its row fetch on pointer enter after a 120 ms dwell and at once on focus, with one prefetch in flight at a time, the answer kept in the list's group-row cache.

#### Scenario: A 42-run group

- **WHEN** the viewer expands a group of 42 runs
- **THEN** 10 rows render and the control reads "Show 32 more"

#### Scenario: Hover starts the fetch once

- **WHEN** the pointer rests 120 ms on a collapsed group's header
- **THEN** that group's row request starts before any click, and a pointer sweeping across five headers starts at most one request

### Requirement: The grouped list tells whole truths

The Test runs list SHALL request whole groups: it SHALL send `top` only when the URL carries it, so a group header's count and the page's count line SHALL equal the runs a viewer sees on expanding it. A group header's total pills SHALL render on one line at 1024 and up, the RUN TOTALS column sizing to the header's pills; below 1024 the two-line row form SHALL carry them on their own line. The groups note SHALL count the groups returned against the page's group total.

#### Scenario: The header matches the rows

- **WHEN** the list groups the 42 visible runs of a project by verdict at the default URL
- **THEN** the count line reads "42 test runs in 1 group", the group header reads 42, and a complete walk of the group shows 42 rows (10, then "Show 32 more")

#### Scenario: An explicit top keeps its meaning

- **WHEN** the URL carries `?top=10`
- **THEN** each group's counters cover its newest 10 runs, the server's documented meaning

#### Scenario: The totals stay on one line

- **WHEN** a group header with five non-zero totals renders at 1024
- **THEN** its pills occupy one line inside the RUN TOTALS column

### Requirement: An unknown grouping key never errors the Test runs list, and its header controls meet the touch floor

The Test runs list SHALL render its ungrouped body when `?group_by=`
names a key the server does not know (a `data: null` groups answer) and
SHALL drop the key from the URL; `TorErrorState` SHALL NOT render for
it. The list's header controls (the live pill, the manual refresh, the
Group by trigger) SHALL meet the 44px hit area on a coarse pointer at
the control height.

#### Scenario: A bad deep link

- **WHEN** Test runs opens at `?group_by=branch` at 390 or 1440

- **THEN** the ungrouped list renders with no error state and the URL
  carries no `group_by`

#### Scenario: The header controls on a phone

- **WHEN** Test runs renders at 390 with a coarse pointer

- **THEN** the live pill, the refresh verb and the Group by trigger
  each measure an effective hit of at least 44px in both directions

### Requirement: The nav badge's defect lanes clear AA on every nav surface

RULED by the owner's word of 2026-12-07 ("yes", ledgered; the owner's steer, verbatim: "The title Defects in the left navbar is cutoff (with ...) when I have 99+ suggestions and defects. Can we better add the badges? Maybe dont add the icon, just two numbers with different colors?"): the Defects item's badge SHALL be ONE stadium holding two numbers, the
OPEN count first and the SUGGESTED count second, each in its lane's
tinted pair (the defect view's own lane colours, the owner's 2026-11-22
ruling), with NO glyph, a thin divider between them (a gap of the
badge's own ground, wide enough that a whole device pixel of ground
renders at 1x — 2px, since one css pixel straddles two device pixels
when the row's fractional widths land the gap off-grid) and the counts
capped at 99+ as today. The two numbers SHALL be separated by one
whitespace text node in the badge's DOM (fix round 2: without it the
row's visible text glues the digits — "Defects 312" at 3 and 12 — and
the name rule below survives only where the cap's plus signs split the
tokens). The
order and the divider are the non-colour cue ("status never colour
alone"); the nav link's accessible name SHALL carry the full meaning
(the open and suggested counts in words) AND the badge's shown forms as
part of the name — the label, then the shown (capped) numbers exactly
as the chip renders them, then the words, so the row's visible text is
part of its accessible name (WCAG 2.5.3, axe's
`label-content-name-mismatch` reads the row's visible text — label and
digits — and requires it inside the name, contiguously; the row renders
one plain space between the label and the badge cluster and one between
the numbers so the visible text tokenizes separately) — and the badge SHALL carry a
`title`. The link's own `title` (its hover tooltip) SHALL carry the
WORDS ONLY form (the label and the counts in words, never the shown
forms: a mouse user already sees the numbers on screen; fix round 2) —
and so shall the bottom bar's tab links, which carry the same name. A lane alone is one number in the same stadium. The label SHALL
never be truncated for the badge: at 99+ and 99+ the item's label
renders whole at the expanded rail's width, in both themes, and so does
"Test runs" with its badge (the side-nav cell forces the new-runs count
to the cap too, so that leg measures a real capped badge). Each number SHALL measure at least 4.5:1
(text on its composited fill) on every nav surface it sits on (the
rail's rest, the row's hover, the active band and its hover, the bottom
bar's More sheet) in both themes: `.nav-badge-num.defect-open` and
`.nav-badge-num.defect-suggested` in `NavBadge.vue`; the shared status
text tokens SHALL NOT be stepped. The badge SHALL paint its own opaque
ground (the canvas token) so the row's band and hover no longer show
through it. The contrast gate (`web/tests/statusContrast.spec.ts`) SHALL
read the badge's rule for that ground and measure both lanes' text over
the tint-on-canvas pair, in both themes, at or above 4.5, and SHALL hold
no pinned value under that floor.

#### Scenario: The light active band clears AA

- **WHEN** the Defects page renders at 1440 in the light theme with the
  Defects nav row active
- **THEN** both numbers measure at least 4.5:1, and an axe scan scoped
  to the side nav reports no `color-contrast` violation

#### Scenario: The gate holds the floor, not a pinned value

- **WHEN** the contrast gate runs after this change
- **THEN** the two lanes' text measures at least 4.5:1 over its ground in
  both themes and no pinned value under 4.5 remains; restoring today's
  chip (its ground gone) reds the gate

#### Scenario: The look is the lane's

- **WHEN** the badge renders on the rail
- **THEN** it is one stadium, each number in its lane's tint, no glyph,
  and the defect view's own chips are unchanged

#### Scenario: One badge, two numbers, no glyph (the owner's steer, 2026-12-07)

- **WHEN** the project holds 150 open defects and 1211 suggestions and
  the expanded rail renders at 1440, in both themes
- **THEN** the Defects item holds ONE badge of two numbers, "99+" in the
  open lane's colour then "99+" in the suggested lane's, a thin divider
  between them and no glyph in its DOM; the link's name reads "Defects
  99+ 99+: 150 open defects, 1211 suggestions" — the shown pair right
  behind the label, then the counts in words — and an axe scan of the
  side nav reports no `label-content-name-mismatch` (restoring the
  words-only name reds it); the badge's title keeps the counts in
  words; reverting to the two-chip form, or restoring a glyph, reds the
  pin

#### Scenario: The name holds at an uncapped two-lane pair too

- **WHEN** the counts read 3 and 12 (uncapped, both lanes live) and the
  expanded rail renders at 1440
- **THEN** the side-nav axe scan reports no `label-content-name-mismatch`
  (the name reads "Defects 3 12: 3 open defects, 12 suggestions" and the
  row's visible text tokenizes "Defects 3 12"); deleting the whitespace
  text node between the two numbers reds the scan (the digits glue to
  "312"), and so it would at 2/2, 12/3, 99/99 and the raw demo's own
  counts — the side-nav cell scans the uncapped pair beside the 99+ pair

#### Scenario: The hover tooltip speaks to humans

- **WHEN** a mouse user hovers the Defects label
- **THEN** the link's `title` reads the words-only form ("Defects, 150
  open defects, 1211 suggestions"), never the shown forms; the
  accessible name is unchanged

#### Scenario: The label is never truncated for the badge

- **WHEN** both counts read 99+ at the expanded rail's width, in both
  themes
- **THEN** the "Defects" label's `scrollWidth` does not exceed its
  `clientWidth` (no ellipsis), and the same holds for "Test runs" with
  its badge; the side-nav axe cell measures exactly that for both
  labels (the pin: the two-chip revert — the wider cluster — squeezes
  the label and reds it)

### Requirement: The shell's named sites meet the keyboard and touch floors

The Milestones row menu's trigger (`MilestoneRowMenu.vue`) SHALL be
named "Actions for <milestone name>". On a coarse pointer, Milestones'
Re-derive, Show archived and New milestone actions and the crumb's root
link at the compact tier SHALL have a hit area of at least 44 px tall
(the crumb's icon-only root 44 px wide as well). Visual geometry on a
fine pointer SHALL NOT change.

#### Scenario: The row menu's trigger is named

- **WHEN** the Milestones page renders with row menus
- **THEN** each row menu's trigger is announced "Actions for <milestone
  name>", and an axe scan reports no `button-name` violation

#### Scenario: The floor holds at Milestones and in the crumb

- **WHEN** Milestones and the shell render at 390 with touch on
- **THEN** Re-derive, Show archived, New milestone and the crumb's root
  link each measure a hit area of at least 44 px tall

### Requirement: Standing axe cells for the review's four sites

The a11y gate (`web/tests/visual/a11y.vis.ts`) SHALL scan Milestones,
Settings › General in the project scope, Settings › Server in the
global scope, the builder in edit mode (at the tiers where it renders), and the side nav
on the Defects page (a cell scoped to the side-nav element, never to
`#main`). Each cell SHALL report zero serious or critical violations and
SHALL add no entry to the known list.

#### Scenario: The four sites are clean

- **WHEN** the a11y gate runs after this change
- **THEN** Milestones, Settings General, Settings Server, the builder and
  the Defects nav badge report zero serious or critical violations, and
  `a11y-known.json` gains no entry

#### Scenario: A regression on a site reds its cell

- **WHEN** the Milestones trigger's name, the file input's label, the
  builder item's role or the chip's pair is reverted
- **THEN** the site's cell fails naming the rule (`button-name`,
  `label`, `aria-required-parent` or `color-contrast`)

### Requirement: The no value group on the Test runs list

The grouped list SHALL render the no value group's head reading "no value" (the existing
head-label law for an empty value) in the muted text token, at the wide cell and at the
compact row; the raw reserved key SHALL stay on `data-group`, `aria-controls` and the
test ids. The head SHALL sit last among its level's siblings. On a PROPERTY level the
head SHALL carry a keyboard-reachable link, beside the expand toggle, that narrows the
list with `(key=='',key=isnull=true)` (the empty compare OR the key-absent compare; the
`=isnull=` spelling is the B3-02 ruling's); a LABEL level's head SHALL carry no link (a
label kind is not filter-addressable on testruns) and neither SHALL a valued head. On a
PROPERTY level the leaf fetch of an expanded no value group SHALL use the same predicate,
so the header's count SHALL equal the runs a viewer sees on expanding it; this holds for
numeric-typed keys too (the empty compare answers on every property kind). A LABEL
level's leaf expansion is out of scope (a pre-existing gap, deferred). An empty or NULL
builtin column value (`external_ref`) SHALL render the same way: "no value", muted, last. Status SHALL never be conveyed
by colour alone: the head is muted text that names itself.

The head's expand toggle and, where it renders, its link SHALL reach a hit area of at
least 44 by 44 at the compact row under a coarse pointer (390 with touch), as SHALL
every valued head's toggle: the controls' own boxes meet the floor, so no clipping
ancestor can take it away, and a tap 1px inside each edge of a control's 44 by 44
square lands on that control and activates it. A hit area SHALL be measured by where a
tap lands (`document.elementFromPoint`, then a real tap), never by a pseudo-element's
computed size: a clipping ancestor clips the hit and leaves the computed style
unchanged.

#### Scenario: The head reads "no value" and is muted

- **WHEN** the list groups a project by `PLATFORM` where 31 of 43 testruns carry no
  value
- **THEN** the last head reads "no value" in the muted text token at 1440 and at 390,
  with `data-group` carrying the raw key

#### Scenario: The head sits last

- **WHEN** the no value group holds more testruns than some valued group
- **THEN** its head still renders after every valued head at its level

#### Scenario: The link narrows to the group's runs

- **WHEN** the link on the `PLATFORM` no value head is activated
- **THEN** the list's filter gains `(PLATFORM=='',PLATFORM=isnull=true)` and the rows
  shown are exactly the group's testruns

#### Scenario: The expansion reconciles with the header

- **WHEN** the `PLATFORM` no value group's head reads 31 and is expanded
- **THEN** the leaf fetch answers exactly 31 rows (the same OR predicate), page for page

#### Scenario: A label level's head has no link

- **WHEN** the list groups by `label.env` and the no value head renders
- **THEN** the head renders muted and last with the expand toggle alone, and no link
  renders on any valued head either

#### Scenario: A numeric property's no value group expands

- **WHEN** the list groups by `build_order` and the no value head is expanded or its link
  activated
- **THEN** the rows shown are exactly the group's testruns, with no error

#### Scenario: The empty run ref reads as no value

- **WHEN** the list groups by `external_ref` and some testruns carry none
- **THEN** their head reads "no value" in the muted text token and sits last

#### Scenario: The head's controls reach 44 by 44 at 390 with touch

- **WHEN** the list groups a project by a property at 390 on a touch screen and the no
  value head renders its toggle and its link
- **THEN** for each control the points walked out from its centre while they still
  resolve to it span at least 44 by 44, a tap 1px inside the toggle's top edge expands
  the group, a tap 1px inside the link's bottom edge narrows the list, and a valued
  head's toggle measures at least 44 by 44 the same way

#### Scenario: A clipped hit extension is seen as too small

- **WHEN** a head's control keeps a 44px hit extension only as a pseudo-element that an
  ancestor clips (a 26px title part with `overflow: hidden`)
- **THEN** the measure reads the smaller hit area (44 by 26) and a tap at the edge of
  the 44 by 44 square misses the control; a computed size of 44 fools no measure

### Requirement: A label leaf expands to its rows

On the Test runs list, the leaf fetch of an expanded label leaf SHALL send the label
predicate the grammar answers (`label.<kind>==value`, the key quoted when it falls
outside the filter's field-name grammar; the no-value leaf the empty literal) and SHALL
show exactly the leaf's runs: a valued leaf one row per matching testrun, a testrun
carrying several values of the kind appearing once in each leaf it belongs to; the
no-value leaf exactly the runs its group holds. The leaf's header count SHALL reconcile
with the rows a viewer reaches by expanding and paging, the landed `?top` cap excepted
(it caps each group's counted runs; the grouped list tells whole truths). Beside an
active filter, the label predicate SHALL compose ANDed with the active filter and with
the ancestor levels' predicates, the active filter's top-level OR chains kept intact. The
one product change this implies is the key's quoting (`quoteKey` beside `quoteValue` in
`web/src/lib/rsql.ts`; `leafFilter` quotes every level's key, and `noValuePredicate` quotes its own, so a property
level's no value leaf and head link share the quoted form): the wire is byte-for-byte
today's for a kind inside the grammar and `'label.<kind>'==value` outside it. No other
product code change is implied: the leaf fetch already emits the form; this requirement
pins the reconciliation the resolution fix delivers.

#### Scenario: The valued leaf reconciles

- **WHEN** the list is grouped by `label.env` and the `linux` leaf (header: 3
  testruns) is expanded, one of the runs carrying `linux` on several latest results
- **THEN** the leaf shows exactly those 3 testruns, the several-value run once

#### Scenario: The no-value leaf reconciles

- **WHEN** the no-value leaf of the `label.env` grouping (header: the runs carrying no
  `env` value) is expanded
- **THEN** the rows are exactly that group's runs and the walk reaches the header's
  count, no empty list under a true count

#### Scenario: The composed walk

- **WHEN** an active filter `verdict==failed` is set and a label leaf at a second
  level is expanded
- **THEN** the fetch ANDs the active filter, the ancestor level's predicate and the
  label predicate, and shows exactly the runs all three hold

#### Scenario: A kind outside the grammar fetches with the quoted key

- **WHEN** the list is grouped by `label.build-number` and the `canary` leaf is expanded
- **THEN** the fetch sends `'label.build-number'==canary` and shows exactly the leaf's
  testruns, and a `label.env` leaf's fetch still sends the bare `label.env==linux`,
  byte for byte

#### Scenario: The no value link on a hyphenated property key

- **WHEN** the list is grouped by `env.build-os` and the no value head's link is used,
  and the no value leaf is expanded
- **THEN** both send `('env.build-os'=='','env.build-os'=isnull=true)` and the list answers
  exactly the group's testruns, and for `env` the wire is still `(env=='',env=isnull=true)`,
  byte for byte

### Requirement: Navigation landmarks are named apart

Every navigation landmark that renders beside another SHALL carry a name of its own: the shell's trail SHALL read "Breadcrumb", the side navigation and the bottom bar SHALL read "Primary" (one of them per tier), and the defect detail's crumb row (`DefectHeader.vue`, `nav.dhead-crumb`) SHALL read "Defect location", a name that duplicates no visible link text and the shell's trail's name. An axe scan of a page under `landmark-unique` alone SHALL report no violation, whatever the rule's impact (it is moderate: the gate's serious-and-critical reading never sees it).

#### Scenario: The defect detail at the wide tier

- **WHEN** a defect's detail renders as the split pane at 1440 (the registry's
  selection or the report's Defects tab), in the light theme
- **THEN** the page carries `nav.crumbs` named "Breadcrumb" and `nav.dhead-crumb` named
  "Defect location", the two names are non-empty and differ, and an axe scan of the
  whole page under `landmark-unique` reports zero violations; `a11y-known.json` gains
  no entry

#### Scenario: The same name back reds the cell

- **WHEN** the crumb row's `aria-label` is restored to "Breadcrumb", or dropped
- **THEN** the a11y gate's landmarks cell fails: the two names coincide (the rule fires
  naming both navs) or one reads empty

### Requirement: A group's expand toggle names the rows it shows

On the grouped Test runs list every group's expand toggle SHALL carry `aria-controls`
listing the ids of exactly the rows it renders while the group is open
(`TestRunGroupedList.vue`'s `ghead-toggle`, the grid and the compact list alike), and
SHALL carry no `aria-controls` while the group is closed or while none of its rows
renders (loading, empty, failed). Every listed id SHALL resolve to a rendered row of that group, and each
row's id SHALL read `grows-<key>-<run id>` with a key that is safe inside an id and
inside a space-joined reference list: the reserved empty key verbatim (`grows--<run id>`),
every other key percent-encoded as a whole (`encodeURIComponent`: a value with a space,
"release 1.0", or the level separator can never split into two references). `aria-expanded`
SHALL keep carrying the state alone.
The registry's group rows (`RegistryLane.vue`'s `groupControls`) are the form's
precedent and are unchanged.

#### Scenario: An expanded leaf names its rows

- **WHEN** the list groups by `PLATFORM` and the `linux` head's toggle is activated
- **THEN** the toggle reads `aria-expanded="true"`, its `aria-controls` lists exactly the
  ids of the rows rendered under the head (`grows-linux-<run id>` each, space-joined),
  and every listed id resolves to a row carrying that run

#### Scenario: A value with a space names its rows too

- **WHEN** the list groups by `PLATFORM` then `BRANCH` and the `linux › release 1.0`
  head's toggle is activated
- **THEN** its rows carry `grows-linux%1Frelease%201.0-<run id>` each, the toggle's
  `aria-controls` lists exactly those ids, and every token of the list resolves to a
  rendered row; the raw key back in a row id splits the reference into two tokens that
  resolve to nothing, and the pin reds naming the toggle

#### Scenario: A closed toggle claims nothing

- **WHEN** a head is closed, open with its rows not yet answered, answered with no rows, or a band head whose children are heads
- **THEN** its toggle reads `aria-expanded="false"` (or "true" while loading) and carries
  no `aria-controls`

#### Scenario: The dangling reference back reds the pin

- **WHEN** a toggle's `aria-controls` is restored to `grows-<group key>` (the id no
  element carries), or lists a row that is not rendered, or is set (even empty) while
  its group is closed or answered with no rows
- **THEN** the unit pin fails naming the toggle, in the grid and in the compact list

### Requirement: A nav item's badge reads one grammar on every nav surface

A nav item's new-items badge SHALL read the same grammar on both nav surfaces: the
link's accessible name SHALL be the label, the badge's shown form, then the words
("Test runs 1: 1 new test run"), its hover title the words only ("Test runs, 1 new test
run"): on the expanded rail with the count chip beside the label, on the bottom bar with
the mini DOT in the tab's icon slot and no count chip. On a page without a project in its
address (Projects, a space, Storage, Settings, Preferences) the title of each of the five
project entries SHALL also name the project it opens, after the label ("Test runs · demo,
1 new test run"; without a badge "Test runs · demo"); the accessible name SHALL stay as
above. Visiting the surface SHALL clear
the name, the title and the badge to the label alone. The navigation journey
(`web/tests/journey/nav.e2e.ts`) is this law's pin on both surfaces, green on a fresh
seed; a journey that reads a retired grammar is a red journey on a sound tree.

#### Scenario: The expanded rail's badge leg

- **WHEN** a run lands in the project after the baseline stamp and the rail rescopes
  to it on the expanded rail
- **THEN** the Test runs link reads the name `/^Test runs (\d+): \1 new test runs?$/`
  (the shown form is the count under the cap, so the two numbers agree), the title
  `/^Test runs, \d+ new test runs?$/`, and the chip beside the label shows the shown
  count alone; visiting Test runs clears the chip, the name and the title to
  "Test runs"

#### Scenario: The bottom bar's badge leg at 390

- **WHEN** the same run lands and the bar rescopes to the project at 390
- **THEN** the Test runs tab reads the same name and title, the mini DOT sits in its
  icon slot, and the bar carries no count chip

#### Scenario: The retired grammar back reds the legs

- **WHEN** the words-only form is restored as the name, or the shown forms are put in
  the title, or the bar's tab renders the chip instead of the mini dot
- **THEN** the leg's own assertion fails (the name, the title, the dot)

#### Scenario: The title names the project away from it

- **WHEN** a reader leaves the project `demo` for Storage
- **THEN** the Test runs entry's title starts with "Test runs · demo" on the rail at both
  widths and on the bottom bar, its accessible name holds no project, and back inside
  `demo` the title is the label and the badge's words alone

### Requirement: A carried query keeps only safe keys

Every carried-query builder SHALL omit the prototype-chain keys
`__proto__`, `constructor`, and `prototype` when copying and filtering
current route query parameters into a subsequent route query (session-flag
preservation, list and detail tab or filter updates, compare back and mode
links, defect route navigation, metric panel deep-link synchronization,
and legacy settings query normalization), while keeping all legitimate
session flags and query parameters intact. Omitting these three keys
SHALL leave both `Object.prototype` and the resolved route query's
prototype intact, SHALL prevent `__proto__` from being re-emitted into
URLs or mutating the resolved query's prototype, and SHALL prevent
`constructor` native-function text from leaking into written URLs. Bare
object-spread query forwards are outside this requirement.

#### Scenario: Carried-query builders omit prototype-chain keys

- **WHEN** a route or synthetic query carries `__proto__`, `constructor`,
  or `prototype` alongside legitimate session flags or filter parameters
  and a carried-query builder produces the next route query
- **THEN** the resulting route query retains the legitimate flags and
  parameters, omits `__proto__`, `constructor`, and `prototype`, leaves
  both `Object.prototype` and the resolved query's prototype unchanged,
  and emits neither `__proto__` nor `constructor` native-function text in
  the URL

### Requirement: A refused session shows the state, never a second redirect
The SPA SHALL perform at most ONE automatic single sign-on redirect per
page load. The guard's state is a module-level flag set by the single
sign-on return landing itself (`?sso=ok`, the login view's callback
handler) and read by the shell's 401 bounce: the provider's round trip
is a full-page load that RESETS the module (the flag is unset at boot
and set only when the return lands in that new document), which is
exactly what bounds one automatic redirect per reader cycle: the
pre-return page spent it, the post-return page never spends another. A
history-state flag cannot carry this (the full-page replace wipes
history state) and a persistent store would survive the reader's own
fresh load and wedge the second visit, so neither is used.

When the flag is set and a 401 fires, the shell SHALL probe
`/api/v1/me` once before anything else. When the probe says the session
is valid, the 401 is its own failure kind — a session the server says
is live but the page refuses — and the report view renders the refused-session state
instead of any redirect (other pages keep their own error states, never a
second redirect); when the probe says the session is dead,
the honest door applies as before (the guard never blocks
re-authentication, only the loop). A fresh page load allows its own one
automatic redirect; the login door's own law (the auth-tenancy
capability) is untouched: a plain visit still redirects, the local hatch
still renders, and the door sentence stays true.

THE STATE'S COPY follows the error-copy law (the design-system
capability: by failure kind, never a literal hint): the title reads
"Signed in, but this page refused your session"; the correlation id is
the id the 401's body carries, shown whole as sent on the state's id
line (no id, no line); the guidance reads "This looks like a server
fault. Retry re-checks your session once; sign out and back in if it
persists. Quote the correlation id when reporting this." The state
carries exactly two actions: Retry, which re-checks the session once
(probe, then the page's failed loads; a further 401 with a live session
re-shows the state, never a redirect) and Sign out, which clears the
session through the logout route and hands the reader to the login door
explicitly. The state never names the API key hint: the session is
valid.

#### Scenario: The second refusal shows the state, not a redirect
- **WHEN** the page load arrived through the single sign-on return
  (`?sso=ok`) and the page's report fetch answers 401 while
  `/api/v1/me` answers 200
- **THEN** the refused-session state renders with the 401's correlation
  id, and no navigation to the login door happens; with the guard
  removed, a second full-page redirect fires and the pin fails

#### Scenario: A fresh page load allows one
- **WHEN** the reader loads the report URL fresh (a new document, no
  `?sso=ok` landing in it) and the report fetch answers 401 while
  `/api/v1/me` answers 200
- **THEN** exactly one automatic redirect to the login door fires, and
  the state appears only after its return

#### Scenario: A dead session still reaches the door
- **WHEN** the flag is set, a 401 fires, and the `/api/v1/me` probe also
  answers 401
- **THEN** the shell routes to the login door as before (the honest
  re-authentication), never the refused-session state

#### Scenario: Retry re-checks once, never redirects
- **WHEN** the state is shown and Retry is pressed
- **THEN** the probe runs once, the page's failed loads re-run, and a
  further 401 with a live session re-shows the state; no automatic
  redirect ever fires from the state

### Requirement: In-app docs links resolve against the docs origin

Every link the web app renders into the documentation SHALL resolve
through the docs link registry (`DOCS_LINKS`, `web/src/docs-links.ts`)
against the documentation's own origin and base, never against the
app's: the registry's values stay site-relative paths under that base
(the deep-link contract, every value mapping to a markdown source under
`docs-site/docs/` as `web/tests/docsLinks.spec.ts` reads it, holds page
for page), and a surface SHALL turn a key, with an optional anchor,
into an absolute URL through the registry's resolver (`docsHref`), never
by binding a registry value as an `href`. THE BASE IS ONE CONSTANT:
`DOCS_BASE_URL` in the registry module, equal to the docs deployment's
`url` and `baseUrl` as `docs-site/docusaurus.config.ts` declares them
(`https://burgdev.github.io` joined to `/testorama/`), the shape the
hard-coded public base `SchemaBaseURL` (`internal/config/schema.go`)
is the precedent for; a build-time or per-instance override is no part
of this contract (a custom docs domain is a one-constant flip, and a
per-instance base waits for a landed demand). THE SURFACES:
`MyTokens.vue`'s "agent guide" (`myTokensMcp`), `TestRunsView.vue`'s
"See the upload guide" (`sendResultsCli`) and
`DetectionPolicyForm.vue`'s policy help (`jsDetectors`, anchored at
`POLICY_GUIDE_ANCHOR`) SHALL render the absolute URL, the anchor after
a `#` where there is one, and open it in a new tab under the app's
convention for an anchor that leaves the app's pages
(`target="_blank"` with `rel="noopener noreferrer"`); their visible
words do not change. NO
PIN TOUCHES THE NETWORK: a target's truth is its markdown source and,
for an anchor, the heading whose slug it is (`web/tests/jsDetectorsCopy.spec.ts`
reads the guide's heading and, where a local build exists, the built
page's id).

#### Scenario: The three surfaces render the docs origin
- **WHEN** each surface is mounted in the state that shows its link:
  `MyTokens` signed in with the tokens read answered; a project's
  testruns page with no testrun and no filter; the detection policy
  form loaded
- **THEN** the rendered `href` is
  `https://burgdev.github.io/testorama/developers/mcp/`,
  `https://burgdev.github.io/testorama/send-results/cli/` and
  `https://burgdev.github.io/testorama/guides/js-detectors/#add-the-detector-to-a-policy`
  respectively, each carrying `target="_blank"` and
  `rel="noopener noreferrer"`, and the words "agent guide", "See the
  upload guide" and the help link's own unchanged; a surface binding
  its registry value directly (`DOCS_LINKS.myTokensMcp` and its like in
  place of the resolver's answer) reds its pin and the walk, and a
  surface dropping the two attributes reds its pin

#### Scenario: The resolver joins the base, the site path and the anchor
- **WHEN** the resolver is asked for every registry key, with and
  without an anchor
- **THEN** every answer is an absolute `https:` URL that begins with
  `DOCS_BASE_URL`, carries the key's site path whole and ends with
  `#<anchor>` only when an anchor was given, and a key the registry
  does not carry throws (never an href ending in `undefined`); with the
  base removed from the resolver every answer is a root-absolute path
  and the pin reds (the registry pin that reds on a root-absolute value
  reaching an `href`), and with the anchor dropped the anchored answers
  red

#### Scenario: The base is the docs deployment's
- **WHEN** `DOCS_BASE_URL` is read beside the `url` and the `baseUrl`
  the docs deployment declares, offline
- **THEN** the base equals the one joined to the other; the registry's
  base edited alone reds the pin, and so does the deployment's
  `baseUrl` edited alone

#### Scenario: Only the registry module names the registry
- **WHEN** `web/src` is walked, the registry module alone excepted
- **THEN** the identifier `DOCS_LINKS` appears in no file (a surface
  names its key to the resolver, never the value) and no docs-path
  literal appears (the standing walk over the docs sections); a
  component that binds `DOCS_LINKS.<key>` as its `href` reds the walk
  naming the file and the line's text. The walk is lexical and says so:
  a value re-exported from the registry module under another name, or a
  path built by concatenation in a section the literal walk does not
  list, escapes it

#### Scenario: A registry value stays a site path
- **WHEN** the registry's values are read
- **THEN** each is a site-relative path under the docs base: a leading
  slash, lowercase letters, digits, hyphens and slashes, and a trailing
  slash (the API reference's page route excepted, which carries none);
  never an absolute URL, never a bare word; a value rewritten as an
  absolute URL reds the shape pin

### Requirement: The pinned badge in the runs list
The runs list's row SHALL carry a pinned chip in the triage exceptions family
when its run answers pinned: the pin glyph and the word "pinned", a title
attribute holding the whole sentence (the exemption and the quota law), text
and glyph together so the row's accessible name carries it — the family's own
law — rendered in every row form the family serves. The card view SHALL NOT
carry the chip (the card renders neither the hidden flag nor the stability
tags; the exceptions family is the table row's), and the last-runs strip
carries no pinned mark under the same law: its cells are the case's
verdict-colored history, never a run row's exceptions. The list's live consumer
SHALL patch the row's pinned state in place on the run's pin and unpin events
(the badge appears or leaves without a refetch).

#### Scenario: A pinned run's row shows the badge
- **WHEN** the runs list renders a row whose run answers pinned true
- **THEN** the row's triage cell shows the pinned chip (glyph and word, the title sentence) in the flat table row, the grouped list's row and the narrow tier's two-line row; a missing chip reds the cell

#### Scenario: The badge follows the stream
- **WHEN** a run is pinned or unpinned while its row is on screen
- **THEN** the row's chip appears or leaves in place from the event, and no full refetch fires

#### Scenario: Cards carry no badge
- **WHEN** the list's card view renders a pinned run
- **THEN** the card shows no pinned chip (the card's own law: no exceptions family)

### Requirement: The identity trigger shows only the name

For a signed-in user the shell's identity trigger SHALL show the user's
display name and nothing else: no initials, avatar, icon, email, login
handle beside the name, role or organization. With an empty display name it
SHALL show the login handle, and never the email or an id. The trigger's
accessible name SHALL be the text it shows, and its `title` SHALL hold the
whole name.

The name SHALL stay on one line and be cut at its end with an ellipsis: at
most 160px wide from 641 up; at 640 and below, where the trigger sits in the
bottom bar's More sheet, at most the room its row leaves beside the theme
toggle.

The identity chip SHALL paint with the house's control style in all four of
its states (signed in, API key, anonymous, signed out), the rules living with
the component that renders the chip. On a coarse pointer the signed-in
trigger's hit area SHALL be at least 44px tall. The content and the target of
the other three states SHALL NOT change.

#### Scenario: The trigger is the name

- **WHEN** a user whose display name is "Ada Lovelace" is signed in, at 1440
  or in the More sheet at 390, in either theme
- **THEN** the trigger's whole text is "Ada Lovelace", it holds no icon, and
  its accessible name is "Ada Lovelace"

#### Scenario: No display name

- **WHEN** the signed-in user has an empty display name, the login `ada` and
  the email `ada.l@example.test`
- **THEN** the trigger reads "ada"

#### Scenario: A long name

- **WHEN** the display name is wider than the room its trigger has, at 1440
  and at 390
- **THEN** the name stays on one line and ends in an ellipsis, no wider than
  160px at 1440 and inside its row at 390, the page no wider than its
  viewport, and the `title` holds the whole name

#### Scenario: The house style reaches the chip

- **WHEN** the chip renders signed in, with an API key, anonymous, or signed
  out (the Sign in door, read while the first profile request is held)
- **THEN** its computed border is 1px solid in the state's token colour and
  its height 28px, never the browser's own button style

### Requirement: The identity menu groups who, where to and sign out

The signed-in trigger SHALL open one menu, in this order:

1. A head that is not an item: the name in full, the email, and the roles
   summary in sentence case. Without an email its line SHALL be absent.
2. Preferences, then Settings. Settings SHALL be present only for a principal
   with a settings write capability, and SHALL open the project the shell
   acts on.
3. A separator, then Sign out, last.

The menu SHALL NOT repeat a control that has its own home in the shell: the
theme toggle beside the trigger, the project select in the trail, the space
selector in the rail. Sessions and access tokens SHALL stay in Preferences.

The menu SHALL render through `ui/TorPopover` with `kind="menu"` and keep the
popover keyboard contract at every tier. Its accessible name SHALL say who is
signed in: "Signed in as", the name and, when there is one, the email. Opening
it SHALL move focus to the first item; Down on the trigger SHALL open it at
the first item and Up at the last. The Down and Up arrows SHALL walk the items,
Home and End SHALL go to the first and the last, and Tab from an item SHALL
close the menu and land on the control after the trigger. Escape SHALL close
the menu alone and return focus to the trigger, also inside the More sheet.

The menu SHALL be a dropdown at every width, at least 240px and at most the
smaller of 320px and 90vw wide, inside the viewport at the 8px gutter. A long
name or email SHALL wrap in the head. On a coarse pointer each item SHALL be
at least 44px tall.

#### Scenario: An administrator opens the menu

- **WHEN** a signed-in administrator with an email opens the menu
- **THEN** the head shows the name, the email and "Admin · all projects", the
  items read Preferences, Settings, Sign out in that order, and one separator
  stands before Sign out

#### Scenario: A viewer opens the menu

- **WHEN** a signed-in user without a settings write capability and without an
  email opens the menu
- **THEN** the items read Preferences, Sign out, the head has no email line,
  and the menu's accessible name ends with the user's name

#### Scenario: Escape inside the More sheet

- **WHEN** the menu is open from the More sheet at 390 and the reader presses
  Escape
- **THEN** the menu closes, the sheet stays open and focus is on the trigger;
  a second Escape closes the sheet

#### Scenario: The keyboard walks the menu

- **WHEN** a keyboard reader opens the menu at 1440 and presses Down, End,
  Home and Tab
- **THEN** focus moves to the second item, the last and the first, then the
  menu closes with focus on the theme toggle

#### Scenario: The trigger's arrows open the menu

- **WHEN** focus is on the trigger, the menu is closed and the reader presses
  Up
- **THEN** the menu opens with focus on Sign out, and Home moves it to
  Preferences

#### Scenario: The menu on a phone

- **WHEN** the menu opens at 390 with touch, with a long name and email, in
  either theme
- **THEN** its box lies inside the viewport at the 8px gutter, every item is
  at least 44px tall, the name and the email are readable whole, the page is
  no wider than its viewport, and an axe scan of the menu reports no serious
  or critical violation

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

### Requirement: A list whose filter cannot be read offers Edit and Clear

Test runs and Test cases SHALL show one error state in the list's place when
the server refuses the filter (a 400 whose code is `bad-filter` or
`unknown-field`): the title "This filter cannot be read", the server's reason
without its "malformed filter:" lead and without its character position, and two
verbs, Edit filter and Clear filter. No Retry SHALL be offered. The state SHALL
be the same whether the refused filter came with the address or was typed over
a loaded list: rows from the filter before it SHALL NOT stay on screen, no
"could not refresh" note SHALL show, and nothing on the page SHALL state a count
or a result for the refused filter (the header's count and its details, the
status counts, the cases overview, the export). An arriving live event SHALL NOT
ask the server again for a refused filter.

Edit filter SHALL focus the filter's text input with the filter unchanged.
Clear filter SHALL remove `filter` and `saved` from the address and keep every
choice the address holds under another key (Test cases' quick filters and
status picks, grouping, sorting); a saved filter's chip is part of `filter`
and leaves with it. After a Clear by keyboard,
focus SHALL land on the filter's text input; a Clear by pointer SHALL NOT focus
it, so no phone keyboard opens. Every other failure SHALL keep its state, its
note over kept rows and its Retry.

#### Scenario: A refused filter in the address
- **WHEN** Test runs opens with `?filter=verdict==broken` at 1440, 390 and 360
- **THEN** the state reads "This filter cannot be read" and a reason that
  starts "Invalid value" and names `verdict`, with Edit filter and Clear
  filter and no Retry, and the header shows no count; with the kind dropped
  from the copy table the state reads "Test runs unavailable" with a Retry

#### Scenario: A refused filter typed over a loaded list
- **WHEN** Test cases shows its rows and the reader types `nofield==1`
- **THEN** no row, no count, no status count and no "could not refresh" note
  is on the page, the state is the one the address gives, and the overview
  states no result; with the rows kept the count of rows reads above zero

#### Scenario: The two verbs
- **WHEN** the reader chooses Edit filter, then Clear filter, on Test runs
  with a grouping set and on Test cases with the Flaky quick filter on
- **THEN** Edit lands on the filter's text input with the condition still
  there; Clear leaves the grouping and Flaky, removes `filter` and `saved` from the
  address and the rows return

#### Scenario: A live event under a refused filter
- **WHEN** a test run arrives while Test runs shows the refused state
- **THEN** no list request is sent and the state does not flash a skeleton

#### Scenario: A failure that is not the filter's
- **WHEN** the list answers 500, or 400 with another code, with a filter set
- **THEN** the state and the note over kept rows are as before, with Retry
  and without Edit filter

### Requirement: The storage page speaks in the reader's words
The storage page SHALL name its four figures "Attachments", "Pinned",
"Database" and "Test results", and its visible text SHALL NOT name the
database's probe, blobs, the ledger, the rollup or database rows. The exact byte counts
of Attachments and Database, the probe that measured the database and the key of
each retention rung SHALL be in the tooltip of the element they explain. The
Attachments tooltip SHALL name what the total holds beside test attachments.
The two label laws SHALL stay visible text: the project rows do not add up to
the total, and a project's database size is an estimate. The retention line
SHALL read "Kept for", every rung with its number (a grace of 0 reads "no extra
time after a view"), and the next pass SHALL read as a cleanup, with its time in
server time when the server has a fixed one and without a time when it has none.

#### Scenario: An admin opens Storage
- **WHEN** the usage read answers a total measured by `page_count*page_size`
- **THEN** the page reads "Attachments", "each file counted once", "Pinned",
  "Database", "the whole database" and "Test results"; `page_count*page_size`
  and the exact bytes are in the Database figure's tooltip and nowhere in the
  visible text; the probe's name back in the note reds the cell

#### Scenario: The rows do not add up
- **WHEN** the page lists its projects
- **THEN** the text above them reads "A file used by two projects counts in both,
  so the rows do not add up to the total. Database sizes per project are
  estimates."; either half dropped, or moved to a tooltip, reds the cell

#### Scenario: No fixed cleanup time
- **WHEN** the usage read answers a next sweep with an empty anchor
  (`TESTORAMA_GC_AT=off`)
- **THEN** the line reads "in about 24 h" and nothing after it; a line that
  prints "daily at" without a time reds the cell

#### Scenario: On a phone
- **WHEN** a project without attachments is listed below 1024
- **THEN** its row reads "no attachments" and names no blob, DB or row, and
  nothing scrolls sideways at 390

### Requirement: The sign-in page says what to do next
The sign-in page SHALL NOT explain how a session is stored or sent, nor where
API keys live. When a password sign-in is refused with a 401 the page SHALL show
its own two sentences, chosen by the status and never by the server's prose:
"Login or password is wrong", then "If they are right, the account may be
disabled or have no password. Ask an admin." They SHALL NOT reveal which cause
applies. Every other failure SHALL keep the server's message and guidance. The
server's sentences SHALL stay as they are for its other clients.

#### Scenario: A wrong password
- **WHEN** the sign-in answers 401, once with the message "login failed" and once
  with another message
- **THEN** the two sentences show both times and the server's message shows
  nowhere, so the text is the same for an unknown login, a wrong password, a
  disabled account and an account without a password; a pair chosen by the
  message reds the second

#### Scenario: Another refusal
- **WHEN** the sign-in answers 429 with its message and guidance
- **THEN** the page shows that message and that guidance; the 401's sentences
  shown for every failure red the cell

#### Scenario: The form at rest
- **WHEN** the page renders with single sign-on off
- **THEN** it holds the login, the password, "Device name (optional)" and the
  button, with no text below the button

### Requirement: The keyboard help lists only keys that work
The generated keyboard help SHALL leave out a binding that is reserved for later
and never runs. The reservation itself SHALL stay in the key registry.

#### Scenario: The palette's key
- **WHEN** the keyboard help opens while Ctrl+K is reserved
- **THEN** no entry names Ctrl+K or the word "reserved", the registry still
  holds the reserved binding, and pressing Ctrl+K runs nothing; a sheet built
  without the filter reds the cell

### Requirement: A test run card names only a finish worth reading
A test run card SHALL NOT show the finish reason of a run that was finished
explicitly, as the runs table and the report do not. Any other finish reason
SHALL stay on the card.

#### Scenario: Two finished runs as cards
- **WHEN** one run finished with the reason "explicit" and one by a timeout
- **THEN** the first card shows no reason and the second shows its own; a card
  that hides every reason reds the cell

### Requirement: Milestones and test case panels use plain words
The New milestone form SHALL say that milestones also appear by themselves when
a run names one, with the default property set as code, and the empty milestones
list SHALL say the same; neither SHALL name source rules, ingest or an origin. A
milestone without case data SHALL say "no case data" once in its row, in the
Verdict; Readiness SHALL show the empty mark with its spoken word. In a test
case's comments and members the post button, the attach button and the user id
field SHALL be in sentence case.

#### Scenario: The New milestone form
- **WHEN** the form is open
- **THEN** its hint reads "Milestones also appear by themselves when a run names
  one (in its milestone property by default).", with `milestone` as code

#### Scenario: A milestone no finished run belongs to
- **WHEN** its row renders in the table
- **THEN** "no case data" is in the row once and Readiness is read as "none"; the
  words in both cells red the cell

#### Scenario: Commenting on a test case
- **WHEN** an editor opens the comments and the members
- **THEN** the controls read "Comment", "Attach (0/5)" and "User id", and adding
  a member without an id answers "Enter a user id"

### Requirement: Every route has its own browser title

The web UI SHALL set the document's title for every route a reader can
settle on. The title SHALL read the page's own name first, then the
project's name on a project-scoped route, then "Testorama", joined by
" · ", in sentence case and without an em dash.

The page's own name SHALL be the name of the thing the address names: the
test run on its report, the test followed by its run when a test is
selected or opened on its own, the test case, the defect, the dashboard,
the space, or the open section of Settings and Preferences. A list page
SHALL carry its own name, and a selection held only in a list's query
SHALL NOT change it.

The title SHALL follow the navigation and the data: when a name arrives
after the navigation, the title SHALL take it. Until then, and when the
load fails, it SHALL show the entity's short id (the display prefix plus
the last 7 characters) or the page's noun. A title SHALL NEVER contain a
full id that the web UI put there, and a name loaded for one id SHALL
NEVER appear under another id's address. A project SHALL be named by its
listed name or left out.

One table SHALL hold the titles, one entry per named route that is not a
redirect, and one place in the web UI SHALL write the document's title.

#### Scenario: A walk through three routes

- **WHEN** a reader opens the Test runs list of the project "demo", then
  the run "Nightly #141", then the test "api/login" in it, at 1440 or at
  390
- **THEN** the title reads "Test runs · demo · Testorama", then "Nightly
  #141 · demo · Testorama", then "api/login · Nightly #141 · demo ·
  Testorama", and Back restores the run's title

#### Scenario: The run's name arrives late

- **WHEN** a report opens and the run's detail has not answered yet
- **THEN** the title starts with the run's short id, `RUN-` and 7
  characters, and starts with the run's title once the detail lands; when
  the detail fails, the short id stays

#### Scenario: No name crosses over

- **WHEN** a reader switches from one run to another whose detail is held
  back
- **THEN** the title shows the second run's short id, never the first
  run's name

#### Scenario: The project listing is not loaded

- **WHEN** a project-scoped page opens and the project listing has not
  answered, or does not hold the project
- **THEN** the title has no project part, and no full id appears in it

#### Scenario: A route without a title

- **WHEN** a named route that is not a redirect is added to the route
  table without an entry in the title table, or an entry names no route
- **THEN** the unit gate fails and names it

### Requirement: Preferences ends the breadcrumb

On every Preferences address the shell's breadcrumb SHALL end in the plain
leaf "Preferences", marked as the current page, as it does for Settings
and Storage.

#### Scenario: The Preferences trail

- **WHEN** a reader opens any section of Preferences, at 1440 or at 390
- **THEN** the breadcrumb's last segment reads "Preferences" with
  `aria-current="page"`

### Requirement: An unknown address offers a way home

An address that matches no page SHALL answer with a page that says what
happened and what to do next: the heading "Nothing at this address", the
sentence "The link may be old or mistyped. Check the address, or go to
your projects.", and a link "Go to projects" to the projects overview. The
copy SHALL NOT explain the server or the router.

Inside the web app the page SHALL also link to the last project this
browser visited, as "Go to" and the project's name, only while the loaded
project listing holds that project.

The server's own page SHALL also link to `/` as "Go to your start page",
SHALL carry the title "Nothing at this address · Testorama", and SHALL run
no script. It SHALL keep the 404 status, the security headers, the escaped
path and the JSON payload in its source, the payload behind a closed
disclosure. The reserved planes (`/api/`, `/files/`, `/testruns/`) SHALL
keep their JSON answer.

#### Scenario: An unknown address at the server

- **WHEN** a browser opens an address that no plane owns, at 1440 or at
  390
- **THEN** the answer is a 404 page with the heading, the sentence and the
  two links, nothing scrolls sideways, and "Go to projects" opens the
  projects overview

#### Scenario: An unknown address inside the app

- **WHEN** a reader who last visited the project "demo" opens an unknown
  address under a project
- **THEN** the app's page shows the heading, the sentence, "Go to
  projects" and "Go to demo", and the second link opens that project's
  dashboards

#### Scenario: The last project is gone

- **WHEN** the last visited project is no longer in the listing, or this
  browser has visited none
- **THEN** only "Go to projects" shows

#### Scenario: An API client keeps its JSON

- **WHEN** a client requests an unknown path under `/api/`, `/files/` or
  `/testruns/`
- **THEN** the answer is the JSON 404 as before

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

Where the rows of a list have one height under a coarse pointer and another under a fine one, the
spacers SHALL count each row not yet mounted at the height it has under the reader's pointer, so the
list's length does not change as its rows mount: 45 px under a coarse pointer for a row of Test runs,
in the wide and in the narrow form, and for a row of Test cases.

#### Scenario: The first render of a long list

- **WHEN** a list of 2,700 rows renders before its scroller is known
- **THEN** fewer than 100 rows are mounted; the old answer (mount everything)
  reds the cell

#### Scenario: A hidden list

- **WHEN** a long list is hidden and shown again
- **THEN** fewer than 100 rows are mounted at every moment, and the window
  stands at the former place

#### Scenario: A long list under a finger

- **WHEN** the narrow Test runs list holds 240 test runs and Test cases 300 test cases, and the reader
  scrolls from the top to the end with touch on
- **THEN** the scroll height at the end is the one on opening (it grew by 657 px and by 279); one number
  for both pointers reds the cell

#### Scenario: The same lists with a mouse

- **WHEN** the same two lists open with a fine pointer
- **THEN** their spacers count 42 px a test run and 44 px a test case, as before

### Requirement: A project switch shows only the new project
A view kept across a project switch SHALL show the new project's numbers and
rows alone. An answer asked of the former project,
landed or failed, SHALL be dropped. This holds for the Milestones list and its
Unassigned count, the Unassigned tab's runs and the Defects registry with its
new-items pill. Defects SHALL read the new project in full on the switch.
Each read SHALL be keyed to its ask, not only to its project: an answer to
an earlier ask for the same project, landing after the reader left it and
returned, SHALL be dropped. Defects SHALL read the new project under the keys
its address shows: the search, the filter, the chips, the category, the
override, the sort and the grouping follow the address at the switch, as at
a load.

#### Scenario: A late answer on Milestones
- **WHEN** the former project's list and Unassigned count answer after the new
  project's, or its list fails while the new one is read
- **THEN** the new project's list and count stand, and no error state of the
  former project shows; with any of the three answer checks dropped the pin
  fails

#### Scenario: Away and back on Milestones
- **WHEN** the reader switches from a project whose list and count are still
  being read, to another, and back, and the first visit's answers land
  or fail before or after the second visit's
- **THEN** only the second visit's list and count stand, no row, number or
  error state of the first visit shows, and the placeholder stands until
  the second visit answers; the read keyed by project alone reds the pin

#### Scenario: Defects with a count waiting in the pill
- **WHEN** the new-items pill holds a count and the reader switches project
- **THEN** no pill stands while the new project is read, and its rows take the
  placeholder's place when it answers; with the pill not cleared, or with no
  full read on the switch, the pin fails

#### Scenario: Defects under an address without its keys
- **WHEN** the registry is filtered by its address (a status chip, a search,
  a structured filter) and the reader switches project, which drops the
  address's keys
- **THEN** no chip is pressed, the search and the filter are empty, and the
  new project is read with none of those keys; a key kept across the
  switch reds the pin

#### Scenario: The Unassigned tab is open across the switch
- **WHEN** the tab shows runs and the reader switches to a project whose runs
  are held back
- **THEN** the placeholder stands and no run of the former project; with the
  lane not keyed by project the pin fails

### Requirement: The shell answers a finger without growing

The shell's controls SHALL each answer a finger over at least 44 px of height on a coarse
pointer: the rail's items, the brand mark, the build info button, the rail's space button
(drawn only with a second space), the theme switch, the
account chip, the section crumb and the run's crumb on compare; and those that show an icon alone over 44 px of width. A rail item keeps its own width: its label is there, hidden for the eye only. The
top bar SHALL stay 48 px tall while its trail fits one line. Where the trail wraps, the
first line's hit area SHALL NOT be cut by the window's edge. On a phone a long section
name SHALL still be cut with an ellipsis, and the cut SHALL NOT clip the crumb's hit area.

#### Scenario: The top bar at both widths
- **WHEN** Test runs renders at 390 and 820, and a board at 390, with touch on
- **THEN** the bar is 48 px tall and every control in it meets the floor; the crumb given
  a 44 px box of its own makes the bar 53 and reds the cell

#### Scenario: A trail on two lines
- **WHEN** a board renders at 820 with touch on and its trail wraps
- **THEN** the section crumb answers over 44 px; without the bar's block padding it answers
  over 40 and the cell reds

#### Scenario: No sideways scroll
- **WHEN** the shell renders at 320 and 390 with touch on
- **THEN** the page does not scroll sideways

### Requirement: A sort menu's direction is a menu choice

In the sort menus of Test runs and of Defects, Ascending and Descending SHALL be
`menuitemradio` items with `aria-checked`, in a group named "Direction", exactly one of
them checked. On a coarse pointer each SHALL stand at least 44 px tall. Opening
either menu SHALL put focus on the checked key, or on the first key where none is checked.
In both menus ArrowDown and ArrowUp SHALL walk the keys and then the pair, and wrap. Picking a
direction SHALL keep the sort key and close the menu.

#### Scenario: Both menus read as menus
- **WHEN** each menu is open and axe reads it
- **THEN** there is no `aria-required-children` finding; the pair back on `aria-pressed`
  reds the cell

#### Scenario: The keyboard reaches the direction
- **WHEN** the reader opens the Test runs sort menu and presses ArrowDown past the last key
- **THEN** focus lands on Descending, then Ascending, then the first key, and Enter on
  Ascending sorts the same key the other way

#### Scenario: A finger on the direction
- **WHEN** each menu is open at 390 with touch on
- **THEN** Descending and Ascending each answer over 44 px (35 and 31 before)

### Requirement: A page states nothing it has not read

Until a read has answered for the first time, no page SHALL show a number, a status pill
with a number, a pager total or a sentence such as "none" or "No projects yet" that stands
for what the read holds. This SHALL hold for the count lines and tabs of Test runs, Test
cases, Defects, Milestones, Projects, Manage dashboards and a space, for the status pills of
Test cases and the report, for the overview beside Test cases, for the pager over an open
defect, for the chips of the comparisons and for the project select of Settings
with the guidance under it. A status pill that waits SHALL keep its icon and SHALL say
that it is loading; it SHALL NOT take a click. The first read is the first of what the page
shows: after a switch to another project, no number and no row of the former project SHALL
stand while the new project is read. A retry of a failed first read is still before the
first answer.

A first read that fails SHALL show the error state, never a zero. A number that sums several
reads SHALL wait for all of them: a space's counter bar SHALL stand only when the latest run
of every member was read. A space's roll-up by verdict is no such sum: it counts each
project once its latest run is read and an unread one in no row ("A pass rate names the run
it comes from"). A later read of the same thing SHALL leave what stands until it answers.

#### Scenario: Test cases on a slow line
- **WHEN** Test cases opens at 390 or 1440 and its first read is held back
- **THEN** no "0 test cases" and no pill with a number is on the page, and the overview
  does not say "No cases in this window yet."; passing the count while the list loads
  reds the cell

#### Scenario: Another project is picked
- **WHEN** Test runs, Test cases, Defects or Milestones has answered and the reader switches
  to another project whose reads are held back
- **THEN** no number and no row of the former project is on the page, and the placeholder and
  the held count line stand; a state not keyed by project reds the cell

#### Scenario: A list that is empty
- **WHEN** the first read answers with nothing
- **THEN** the count line reads "0 milestones" and the empty state stands

#### Scenario: A space with one slow member
- **WHEN** the latest run of one of a space's projects is held back
- **THEN** no counter bar stands; when it answers the bar shows the whole sum; a bar over
  the members read so far reds the cell

#### Scenario: Settings before the projects are read
- **WHEN** Settings opens at the project scope and the project list is held back
- **THEN** neither the select nor the guidance under it says "No projects yet"; with an empty
  list both do

### Requirement: A list's head stands from the first frame

Test runs, Test cases, Defects, Milestones, Projects and Manage dashboards SHALL draw
their title, their verbs and their filter bar before the list has answered, and the
filter SHALL take input. They SHALL stay when that read fails, the error state standing where
the rows would, and the count line's place SHALL stay held, empty, so nothing above the
error state moves. While the board list is unread, the dashboard tab strip above Manage
dashboards SHALL hold the height its tabs will give it. The count line's place SHALL be held at its own height, so the list's first
line (a row, or a group's heading where the list opens with one) SHALL stand where the
placeholder's first row stood, within 2 px. On Defects this is read on a project without
Custom patterns: that section takes its place above the rows when its own read answers, as
"The Custom patterns section closes with a rule and offers its create verb when empty" says.

#### Scenario: Defects on a slow line
- **WHEN** Defects opens and its first reads are held back
- **THEN** "Defects", its verbs and its filter are on the page over a placeholder of rows;
  the placeholder in place of the whole lane reds the cell

#### Scenario: Defects cannot be read
- **WHEN** Defects opens and its first reads answer 500
- **THEN** "Defects", its verbs and its filter stand over the error state with Retry, and no
  "0 defects"; the error state in place of the whole lane reds the cell

#### Scenario: The number lands
- **WHEN** the count arrives at 390
- **THEN** the list does not move; the count line left out while it loads reds the cell
  (26 px on Test runs)

### Requirement: A run is never named by its full id

The run switcher, the selectors of a comparison and the comparison's trail SHALL show, until
a run's name is known and when its read fails, the run's short id, `RUN-` and its last 7
characters, in their text and in their accessible name; the full id SHALL stand in the
title attribute only. The switcher SHALL show no status dot for a run it has not read.

#### Scenario: A report on a slow line
- **WHEN** a report opens and the run's detail is held back
- **THEN** the trail ends in `RUN-` and 7 characters without a dot, then in the run's name;
  the raw id reds the cell

### Requirement: The section strips of Settings and Preferences follow the open section

Below 1024 Settings, and at 640 and below Preferences, SHALL draw their sections as one line that
scrolls sideways and never wraps. An edge of the strip SHALL fade only while more entries lie
behind it, by the shared `useScrollFades`, also when entries come or go after the strip is drawn. The open section's entry SHALL stand whole inside the
strip, clear of the fade, on arrival, after a pick, after a scope switch, and when the strip's
width or its entries change. Only the strip SHALL move, never the page, and it SHALL move at once,
without an animation. In these two strips an entry the keyboard focuses SHALL stand whole and
clear of the fade too, and a pointer's focus alone SHALL move nothing. The report's tab strip and
these two SHALL share one composable for it. The
entries SHALL stay navigation: buttons in Settings and links in Preferences, the open one marked
`aria-current="page"`, inside a named `nav`; they SHALL NOT take the tab role.

#### Scenario: The last section on a phone
- **WHEN** Server opens at Global, or Milestone sources at a project, at 390
- **THEN** its entry stands whole in the strip, the left edge fades and the right one does not,
  and the page has not scrolled; without the reveal the entry is off the screen and the cell reds

#### Scenario: The first section on a phone
- **WHEN** General opens at a project, or Spaces at Global, at 390
- **THEN** its entry stands at the strip's start, the right edge fades and the left one does not

#### Scenario: A tablet
- **WHEN** the last section of either scope is open at 820
- **THEN** the entries stand on one line and the open one is in view; wrapped lines red the cell

#### Scenario: Preferences on a phone
- **WHEN** Connection & data, and then Appearance, is open at 390
- **THEN** the open entry stands whole, and the edge that hides the others fades; at 641 and up
  Preferences keeps its column

#### Scenario: The account entries come late
- **WHEN** Preferences opens at 640 and the sign-in answers after the strip is drawn
- **THEN** the account entries join the strip and its right edge fades; a fade that watches only
  the entries of the first frame reds the cell

#### Scenario: The keyboard walks a strip
- **WHEN** Tab, and then Shift+Tab, goes through every entry of Settings' strip at 390 and 820,
  or of Preferences' at 390, with the first section open
- **THEN** each focused entry stands whole and clear of an edge that fades, and the page has not
  scrolled; a strip that leaves the scroll to the browser reds the cell

### Requirement: The shell acts on one project

The shell SHALL act on one and the same project in its five project entries, their badges,
the `g` keys, the links to Settings and a Settings page without a project in its address:
the address's project; else, on Settings, its `project` query; else the project remembered
in this browser, while the listing still holds it; else the first listed. A badge SHALL
show only a count read for that project: on a switch the project counts SHALL clear until
the new answer, an answer for another project SHALL be dropped, and a failed read SHALL
never leave another project's count up. The storage badge is the instance's and SHALL not
clear.

#### Scenario: Storage after a visit to the second project

- **WHEN** a reader leaves `demo`, which is not the first project listed, for Storage
- **THEN** the five entries link into `demo`, the badge request names `demo`, the Defects
  badge shows `demo`'s counts, and `g` then `d` opens `demo`'s Defects

#### Scenario: Settings follows its own pick

- **WHEN** Settings opens with `?project=mobile`, and then without a project
- **THEN** the first shows `mobile` in the entries, the badges and the page; the second
  edits the project the entries link into

#### Scenario: A late answer for the project just left

- **WHEN** the counts of the previous project arrive after the switch, or the new
  project's read fails
- **THEN** no badge shows the previous project's number

### Requirement: The rail names the project its entries open

On a page without a project in its address the expanded rail SHALL show the name of the
project its five entries open, in one line of text above them: at `--tor-text-min`, muted,
cut with an ellipsis, the whole name in its title. The line SHALL be no control and no
heading, SHALL show a listed name and never a raw id, SHALL hold its room without text
while the listing is unread, and SHALL be absent when there is no project. On a page with
a project in its address there SHALL be no line. The line SHALL move the entries by at
most 16 px, so that a press at an entry's place on a project's page meets the same entry.
The line SHALL stand above the list, outside it. The collapsed rail and the bottom bar
SHALL show no line and move no entry. The rail's list of the five entries, expanded or
collapsed, SHALL take the project as its accessible name on those pages; the bottom bar
holds its four tabs without a list, and there the project is named on arrival, by the
page's title and the breadcrumb's select. The highlighted entry SHALL be the page's own;
an entry of a project the page is not about SHALL never be highlighted.

#### Scenario: The five pages at 1440

- **WHEN** a reader leaves `demo` for Projects, a space, Storage, Settings or Preferences
- **THEN** the rail reads "demo" above Dashboards; Storage, Settings and Preferences
  highlight their own entry, and Projects and a space highlight none

#### Scenario: Inside a project

- **WHEN** the reader opens `demo`'s Test runs
- **THEN** the rail shows no project line and the breadcrumb's select names `demo`

#### Scenario: The collapsed rail and the phone

- **WHEN** Storage opens at 820 and at 390 after a visit to `demo`
- **THEN** at 820 each entry stands where it stands inside `demo` and the list's
  accessible name is "demo"; at 390 each tab stands where it stands inside `demo`, and
  Test runs opened from the bar lands on `demo`'s list, its title reading
  "Test runs · demo · Testorama"

### Requirement: A long list is one tab stop

Test runs, Test cases and Defects SHALL each be one tab stop, flat, grouped or as a tree,
at every tier, a test run report's Defects tab (the same list) included. Tab SHALL enter
at the row last focused, else at the first. The row last focused SHALL be kept in memory
for the visit, per list; a reload starts at the first row. When the list does not show that
row, Tab SHALL enter at its group's head, else at the first row. The up and down arrows SHALL
move the focus to the neighbouring row, group head or note control, Home and End to the
ends; a target outside the mounted window SHALL be mounted, scrolled to and focused, and
at an end the key SHALL do nothing. On a group's head the right arrow SHALL open it and
the left arrow close it; on a row the two SHALL do nothing (left and right page an open
detail from the detail's own pane, as before). The stop SHALL be the row's own open
control (the run's link in Test runs at both tiers, the title in Test cases and Defects,
the toggle on a group's head, the one control of a group's note row: "Show n more", "Show
all n in this group", Retry); the row itself SHALL be no stop. The focus ring SHALL be the
control's own: round the row where the control lies over it, round the link, the title or
the toggle elsewhere. A key press on a note's control SHALL put the focus on the first run it
brought; while the read runs the focus SHALL wait on the group's head, and a read that
brings no run SHALL give it to the note's control, else to the group's last shown run,
never to the page. Other controls of a row SHALL be tab stops on the current row
only; on the Defects page the checkbox SHALL be none, `x` and Shift+X selecting from the
row; in a test run report's Defects tab, which has no such keys, the checkbox SHALL be a
stop on the current row. No hit area SHALL shrink and nothing at rest SHALL move.

#### Scenario: Through the list by Tab

- **WHEN** a reader tabs into Test runs with 18 rows and presses Tab again
- **THEN** the focus passes one run's link and then leaves the list

#### Scenario: Past the mounted rows

- **WHEN** the focus is on the first test case of a windowed list and the reader presses
  the down arrow 40 times, and then End
- **THEN** the focus stands on the 41st row, and then on the last

#### Scenario: Back to the list

- **WHEN** a reader opens a run from its row by Enter and goes back
- **THEN** Tab enters the list at that run, or at the head of its group when the group has
  come back closed

#### Scenario: A link stays a link

- **WHEN** the reader presses Ctrl+Enter on a focused run, at 1440 or at 390
- **THEN** the run opens in a new tab

#### Scenario: Selecting a defect

- **WHEN** the focus is on a defect's title on the Defects page and the reader presses `x`
- **THEN** its checkbox is checked, and Tab does not stop at the checkbox

#### Scenario: Selecting a defect in a test run's report

- **WHEN** the reader tabs into the list of a test run report's Defects tab, and presses
  Tab and then Space
- **THEN** the checkbox of the current row takes the focus and is checked, and no other
  row's checkbox is a stop

#### Scenario: The control in a group's foot

- **WHEN** a group holds more runs than it shows, and the reader presses the down arrow on
  its last shown run, and then Enter
- **THEN** the arrow puts the focus on "Show n more", Enter shows the next runs, and the
  focus stands on the first of them

### Requirement: Space opens a focused run in every form of the list

In Test runs, Space without Ctrl, Alt, Meta or Shift on a run's focused link SHALL open that run, as
Enter does, in the flat table, in the grouped table and in the narrow rows, and SHALL NOT scroll the
page. In the wide grouped table the address SHALL be the link's own, `?show=hidden` of a hidden run
included, and Enter SHALL stay the browser's on the link. In every form a press with Ctrl, Meta or
Shift SHALL stay the browser's. Space on another control of the row SHALL stay that control's.

#### Scenario: A wide grouped run

- **WHEN** Test runs is grouped at 1440, the focus is on a run's link and the reader presses Space
- **THEN** the run opens at the link's address and the list has not scrolled (it scrolled 333 px and
  opened nothing); the walk's keys alone on that row red the cell

#### Scenario: A new tab

- **WHEN** the reader presses Ctrl+Enter on the same link
- **THEN** the run opens in a new tab, as before

### Requirement: The filter syntax help is asked for when it is first opened

The filter field SHALL NOT ask for the syntax help's text until the
reader first opens the help, from the picker's "Filter syntax" or the
expanded dialog's Help. The dialog itself SHALL open at once, with its
title and its close, and SHALL hold the text's place until it lands. Focus
SHALL be in the dialog, and SHALL return to its opener on close, whatever
became of the fetch. A fetch that fails SHALL say so in the dialog's body
and offer Retry there.

#### Scenario: A first visit

- **WHEN** a view with the filter field is opened and the help never is
- **THEN** no script of the help's text is asked for; with the static
  import restored the Test cases view asks for more script than its budget

#### Scenario: The help's fetch fails

- **WHEN** the help is opened, from the picker or from the expanded
  dialog, and its script is refused
- **THEN** the help dialog stands on top with "The filter syntax help did
  not load" and Retry, both in reach, and Retry, the script answered, draws
  the text; with the whole dialog loaded late the error stands behind the
  expanded dialog and the cell fails

#### Scenario: The help is closed

- **WHEN** the reader closes the help, after a first open or after a Retry
- **THEN** focus returns to the filter's input, or to the expanded dialog's
  Help when that opened it

