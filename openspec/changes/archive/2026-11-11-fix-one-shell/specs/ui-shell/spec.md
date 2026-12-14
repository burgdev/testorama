# ui-shell Specification (delta)

## ADDED Requirements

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
