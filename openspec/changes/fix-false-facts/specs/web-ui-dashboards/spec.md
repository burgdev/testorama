# web-ui-dashboards Specification (delta)

## MODIFIED Requirements

### Requirement: The dashboards shell owns the section IA
The dashboards section SHALL live under one parent shell so the tab
strip stays mounted across board switches; its nested routes SHALL be
`''` (name `dashboards`, resolving the landing board), `:dashboardId`
(name `board`, view), `:dashboardId/edit` (name `board-edit`) and
`manage` (name `dashboards-manage`), with the `board` route name kept
stable so existing links keep working. Edit mode SHALL be a route with
an `onBeforeRouteLeave` guard that raises an INLINE confirm bar (never
`window.confirm`) when the draft is unsaved, offering Keep editing /
Discard / Save. The section landing SHALL resolve the session's
last-viewed board (sessionStorage) when still visible, else defaultId;
NO cross-session restore SHALL exist (user ruling 1, add-ux-overhaul:
"Go to default view") — the `localStorage testorama.lastDashboard.<project>`
mirror is never written or read, and stale copies an older build left
behind are removed by the shell.

#### Scenario: The section landing resolves the default board
- **WHEN** a caller opens `/projects/{p}/dashboards` in a fresh session
- **THEN** the '' child resolves defaultId (user.default ??
  project.default_dashboard ?? tabs[0]) and replaces onto the board
  route; a project with no visible boards never redirects: with test
  runs it renders the read-only default board, without any the
  template-picker empty state

#### Scenario: The session restores the last-viewed board
- **WHEN** the caller returns to the dashboards section from another
  section within the same tab session
- **THEN** the '' child lands on the session's last-viewed board when
  still visible (sessionStorage mirror); a stale mirror id never
  restores and a fresh session always lands on defaultId

#### Scenario: No cross-session restore (user ruling 1)
- **WHEN** a fresh session opens the section and a legacy
  `testorama.lastDashboard.<project>` localStorage key names another
  visible board
- **THEN** the landing still resolves defaultId (the key is never
  read), and the shell removes the stale key while mirroring the
  session's last-viewed board

#### Scenario: An unsaved draft blocks leaving edit mode
- **WHEN** the caller navigates away from `:id/edit` with a dirty draft
- **THEN** the navigation is blocked and the inline confirm bar offers
  Keep editing / Discard / Save; a clean draft leaves without a prompt

### Requirement: The project overview's pass curve links the latest run
The projects landing's per-card pass-rate curve SHALL be a single link
to the card project's LATEST run report. The curve link's accessible
name SHALL state both the trend fact (plotted run count, latest pass
rate) and the destination. Clicking the curve SHALL open the run
report WITHOUT triggering the card's own open-project navigation; the
card remains clickable elsewhere. A card with no plotted runs SHALL
render no curve link. Per-point hit areas are deliberately NOT built:
a 32px decorative polyline offers no honest per-point hover grammar
and per-point anchors would add up to 12 tab stops per card; full
per-run navigation lives on the project boards, where the trend charts
link every point.

#### Scenario: the curve opens the latest run, the card opens the project
- **WHEN** a viewer clicks a card's pass curve
- **THEN** the app navigates to the latest run's report and the card's
  open-project handler does not fire
- **WHEN** a viewer clicks the card elsewhere (or focuses it and
  presses Enter)
- **THEN** the project opens at its opening section as before

#### Scenario: a project without runs has no dead link
- **WHEN** a project card renders with no plotted runs
- **THEN** no curve link renders (the honest "no runs yet" state
  stands for a project without runs, "no results yet" for one whose runs
  hold no results, and nothing while its latest run is unread)

## ADDED Requirements

### Requirement: The dashboards landing says none only when there are none
The dashboards landing SHALL state that a project has no dashboards ("No
dashboards yet", the count "0 dashboards", the template picker) only after the
project's board list has been read and holds no board. Until the list is read,
and from the moment boards are known until the board's page has taken the
landing's place, it SHALL show its opening line and nothing about the number of
boards. When the read fails it SHALL show the failure with Retry; a Retry that
finds boards SHALL open the landing board exactly as a first read does, with
the incoming query and hash. A board created from the landing SHALL be opened
once, by the verb that created it.

#### Scenario: Boards exist and the board's page is slow
- **WHEN** a project holds one board, the section opens, and the board page's
  code is held back
- **THEN** the landing shows its opening line for the whole wait, neither "No
  dashboards yet" nor a template card is painted at any moment, and the board
  opens when the code arrives; rendering the landing whenever the list is not
  loading reds the cell

#### Scenario: Retry after a failed read
- **WHEN** the first read of the board list fails, the reader presses Retry and
  the second read answers one board
- **THEN** the board opens; resolving the landing only when the page mounts
  reds the cell (the landing would stand over an existing board)

#### Scenario: A project without boards
- **WHEN** the list is read and holds no board, on a project without test runs
- **THEN** the page reads "Dashboards", "0 dashboards" and "No dashboards yet"
  with the template picker

### Requirement: A project with test runs and no board opens on a read-only default board
The dashboards landing SHALL, for a project with at least one test run and no
visible board, render the shipped template "Last test runs" as a read-only board
from the project's own data: the template's name as the page's title, a fact
line that says the view is the default one and is not saved, the template's
widgets with their links to test runs, and no widget menu and no edit verb. The
page's one primary action SHALL be "Save as my dashboard", which creates the
reader's personal copy of the template and opens it; "New dashboard" SHALL
stand beside it as the plain verb, so the other templates stay in reach.
Showing the default board SHALL create nothing: the board list, the tabs and
the reader's preferences do not change until the reader saves. A project
without test runs, a project whose number of runs could not be read or is not
carried by the listing (a virtual project) and a server that serves no such
template SHALL keep the template picker. While the number of runs is being read
the landing SHALL show its opening line.

#### Scenario: Runs and no board
- **WHEN** a reader opens the dashboards section of a project that has test
  runs and no visible board
- **THEN** the "Last test runs" widgets show the project's data under the
  title, the fact line says the view is not saved, "No dashboards yet" is not
  on the page, and the project's board list is still empty; keeping the picker
  for such a project reds the cell

#### Scenario: Save as my dashboard
- **WHEN** the reader presses "Save as my dashboard"
- **THEN** one personal board with the template's document exists and is open;
  a refused save says so in a toast and the read-only board stays

#### Scenario: No runs
- **WHEN** the project has no test run and no board
- **THEN** the landing shows "No dashboards yet" and the template picker
