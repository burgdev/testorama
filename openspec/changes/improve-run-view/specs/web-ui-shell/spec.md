# web-ui-shell delta

## MODIFIED Requirements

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
