# dashboards Specification (ux-overhaul lane C delta)

## ADDED Requirements

### Requirement: The board view's edit surface (ux-overhaul lane C)

The dashboards section SHALL offer exactly ONE primary Edit action per
board: the tab strip's Edit button in view mode (which reads "Edit a
copy" for a project board the caller cannot maintain), with the strip's
right cluster (Edit, refresh cadence, fullscreen) replaced by the sticky
edit bar while on the `board-edit` route. The viewer's filter bar SHALL
render as one row directly under the tab strip, before the board title
and the widget grid. A board with no widgets SHALL render the shared
empty state with the edit verb ("Add widgets", or "Edit a copy" for a
non-maintainer on a project board) instead of a blank grid, and widget
counts SHALL pluralize ("1 widget", "2 widgets").

#### Scenario: One Edit button, in the strip
- **WHEN** a board renders in view mode
- **THEN** exactly one primary Edit action exists (the tab strip's),
  and while the `board-edit` route is active no Edit, refresh, or
  fullscreen control renders in the strip (the edit bar owns the
  surface)

#### Scenario: The filter bar sits directly under the tabs
- **WHEN** a board renders in view mode with filters declared or
  applied
- **THEN** the filter bar precedes the board title header and the
  widget grid in the DOM and on screen (edit mode's draft-bound bar
  keeps its place under the edit bar)

#### Scenario: An empty board teaches
- **WHEN** a board has zero widgets and renders in view mode
- **THEN** the shared empty state renders with the edit verb, never a
  blank grid; in bare/TV mode the state renders without the verb

### Requirement: Leaving edit mode and the bare board (ux-overhaul lane C)

The unsaved-draft leave bar's Save SHALL persist the draft exactly once
(one request, one success toast, one navigation to the original leave
target). A dirty draft SHALL also arm the browser's `beforeunload`
guard while the builder is mounted. The leave bar SHALL take keyboard
focus on its safe action (Keep editing) when it appears, and Escape on
the bar SHALL mean Keep editing. Escape SHALL exit the bare (`?nav=0`)
and TV (`&tv=1`) board back to the normal view (dropping the `nav`/`tv`
query tokens, keeping every filter), with focus-in-place Escape taking
precedence when a widget is focused; an Escape aimed at a text-entry
surface (input, textarea, select, contenteditable) SHALL never exit
bare or focus mode.

#### Scenario: The leave bar saves once
- **WHEN** the caller leaves `:id/edit` with a dirty draft and picks
  Save on the inline confirm bar
- **THEN** exactly one dashboard PUT is issued, one success toast
  renders, and the navigation follows the original leave target

#### Scenario: Escape and focus on the leave bar
- **WHEN** the leave bar rises over a dirty draft
- **THEN** focus lands on Keep editing, and Escape keeps editing (the
  bar closes, the draft stays open)

#### Scenario: Escape exits the bare board
- **WHEN** the caller presses Escape on a bare or TV board outside a
  text-entry surface
- **THEN** the board returns to the normal view with the `nav` and `tv`
  tokens removed and every filter preserved; a focused widget returns
  to the grid first

#### Scenario: The tab-close guard
- **WHEN** the caller closes the tab or window while a builder draft
  is dirty
- **THEN** the browser's unsaved-changes prompt arms (the guard is
  disarmed for a clean draft and when the builder unmounts)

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
  route; a project with no visible boards renders the template-picker
  empty state instead of redirecting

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
