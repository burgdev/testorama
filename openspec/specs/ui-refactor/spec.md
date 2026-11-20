# ui-refactor Specification

## Purpose
TBD - created by archiving change add-ui-refactor. Update Purpose after archive.
## Requirements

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
  pattern, per-URL): no sidenav/topbar, no Overview back button in the
  report header
- **AND** the report view's own ThemeToggle renders ONLY when the shell
  is absent — with the shell present the topbar's toggle is the one
  control, never a duplicate

#### Scenario: Shell on (default)

- **WHEN** `/projects/{p}/testruns/{id}/report` opens
- **THEN** the shell renders around the report, the Overview back
  button is present, and no second theme toggle appears in the report
  header

#### Scenario: Shell off (?nav=0)

- **WHEN** the report URL carries `?nav=0`
- **THEN** the report owns its whole viewport, the Overview back button
  is absent, and the report header carries its own theme toggle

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
The header navigation is `(< back)` (closes the selected test,
disabled when nothing is selected) plus an `(Overview)` button
(explicit destination); both return to the overview pane. The bare
run-detail route (`/projects/{p}/testruns/{run}` without `/report`)
is RETIRED: it redirects to the report route preserving query and
hash, and no in-app surface links to it anymore.

#### Scenario: Report opens on the overview

- **WHEN** a user opens `…/testruns/{run}/report` with no hash
- **THEN** the right pane is the overview dashboard (summary donut,
  trend, environment, executor) — no "Select a test" empty state

#### Scenario: Back from a test

- **WHEN** a test is selected and the user clicks `(< back)` or
  `(Overview)`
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
The expanded navigation rail SHALL center the brand row horizontally in
the rail's width, and every nav row (main items, tail items, the
build-stamp row) SHALL be right-anchored: the label first, the badge
chip beside the label, the icon in a right-hand column adjacent to the
rail's divider. Expanded-mode icons SHALL render at 18px and labels at
the 16px type token (`--tor-text-md`). The mini rail (56px, lane G's
ratified grammar) keeps its centered icons, 16px glyphs, and dot
badges, and the badge chip keeps its auto-margin-free placement (the
row owns the right anchor).

#### Scenario: The logo is centered, everything else is to the right

- **WHEN** the rail renders expanded
- **THEN** the brand row's center matches the rail's center (measured
  delta ≤ 1px), and each nav row reads `[label][badge chip][icon]` with
  the icons forming one right-aligned column at the divider

#### Scenario: Icon and text sizes in normal mode

- **WHEN** the rail renders expanded
- **THEN** nav icons render at 18px and labels at `--tor-text-md`
  (16px); in mini the icons stay 16px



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
list view (the projects table) keeps its columns unchanged.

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
