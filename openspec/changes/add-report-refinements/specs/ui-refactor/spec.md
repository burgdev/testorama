# ui-refactor Specification

## MODIFIED Requirements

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

### Requirement: Projects landing view toggle

- **WHEN** the projects landing renders with at least one project
- **THEN** a segmented toggle offers Card view (default) and List view
- **AND** the choice persists per user in localStorage
  (`tor-projects-view`), defaulting to cards on first visit
- **AND** both views open a project into its Test runs section

## ADDED Requirements

### Requirement: Parameterized run chrome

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
