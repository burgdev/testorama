# add-dashboard-refactoring: slice A (quick wins) — spec deltas

Status: implementing (slice B). Sources: proposal.md (user, verbatim),
design.md (claude-opus-5-5). Slice A shipped the theme/type/nav/scope/
edit-visibility deltas below; slice B extends with the IA requirements
(store resolution, shell + nested routes, tabs, preferences).

## ADDED Requirements

### Requirement: Dashboards lead the app; Projects lives in the navbar

The left menu SHALL carry Dashboards · Test runs · Test cases · Defects
(+ Storage below the fold, Settings below the separator) with NO Projects
entry; the projects overview stays a route reachable from the breadcrumb
root and a project-switcher footer action ("All projects"), and the
project switcher SHALL show a "Select project" placeholder (never
disappear) on project-less routes.

#### Scenario: The app opens on dashboards
- **WHEN** a visitor opens `/` with no prior state
- **THEN** the landing resolves the project (user pref `default_project` →
  `localStorage testorama.lastProject` → first known project → the
  projects overview when none exists) and replaces onto that project's
  dashboards section

#### Scenario: Switching projects lands on dashboards
- **WHEN** the caller switches projects from a global surface (settings,
  the projects overview, storage) or the first navigation into a project
- **THEN** the target is the dashboards section of the new project
  (FIRST_SECTION), never a hard-coded section

### Requirement: The dashboard create flow offers scope

The New-dashboard control SHALL open an inline popover (never a modal)
with a name, a start-from choice (blank · templates · copy of the
default board) and a visibility choice (Only me / Everyone in project);
the project option SHALL be disabled for callers without
project-settings:write, with the hint "Project dashboards are curated by
maintainers. Create it as yours, then ask a maintainer to publish it.",
and the default SHALL be project scope for a maintainer on a project
with no project boards yet, personal otherwise.

#### Scenario: A non-maintainer cannot create project dashboards
- **WHEN** a caller without project-settings:write opens the popover
- **THEN** "Everyone in project" is disabled with the maintainer hint and
  the create carries scope personal

#### Scenario: Scope moves from the context menu
- **WHEN** a maintainer opens a personal board's actions (list row or
  board header) or any caller opens a project board's actions
- **THEN** "Publish to project" (maintainers, personal → project) and
  "Make a personal copy" (project → personal copy) are offered, and
  editing a project board without maintain rights reads "Edit a copy"
  which forks a personal copy and opens it in edit mode

### Requirement: Edit mode is visible

The dashboard builder SHALL paint the snap lattice behind the widgets in
edit mode (lane and line tokens, neutral or accent, fading in over
200ms, always ≥6 spare rows below the last widget), every widget SHALL
carry an always-on edit bar (grip + title + Configure / Duplicate /
Remove; the bar is the drag handle), resize grips SHALL be visible
(corner grip plus right/bottom edge strips), and the drag/resize
placeholder SHALL read as a drop target carrying a live size badge in
grid units.

#### Scenario: The grid reads as a snap target
- **WHEN** edit mode opens
- **THEN** the lattice, per-widget chrome, and resize grips are visible
  without hover, the drop target is styled with the target tokens, and a
  size badge tracks the gesture in grid units (e.g. 8 × 5)

### Requirement: The dashboards shell owns the section IA

The dashboards section SHALL live under one parent shell so the tab
strip stays mounted across board switches; its nested routes SHALL be
`''` (name `dashboards`, resolving the landing board), `:dashboardId`
(name `board`, view), `:dashboardId/edit` (name `board-edit`) and
`manage` (name `dashboards-manage`), with the `board` route name kept
stable so existing links keep working. Edit mode SHALL be a route with
an `onBeforeRouteLeave` guard that raises an INLINE confirm bar (never
`window.confirm`) when the draft is unsaved, offering Keep editing /
Discard / Save.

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

#### Scenario: An unsaved draft blocks leaving edit mode
- **WHEN** the caller navigates away from `:id/edit` with a dirty draft
- **THEN** the navigation is blocked and the inline confirm bar offers
  Keep editing / Discard / Save; a clean draft leaves without a prompt

### Requirement: The dashboards store resolves tabs and defaults

One Pinia store SHALL hold, per project, the board list, the project
default, the project tab order, the caller's `dashboards` user pref,
and the maintainer gate, replacing the per-view API calls. The
resolution SHALL be: tabs = `user.tabs ?? project.dashboard_tabs ??
[project boards by position, then the caller's personal boards by
position]`, filtered to visible ids with the default board first;
defaultId = `user.default ?? project.default_dashboard ?? tabs[0] ??
null`. Stale ids SHALL be skipped at read and pruned on the next write.

#### Scenario: The resolution precedence
- **WHEN** the caller has explicit tabs (user pref), the project pins a
  tab order, or neither
- **THEN** the user tabs win, else the project order, else the position
  fallback (project boards first, then personal), and the default board
  always leads the strip regardless of source

#### Scenario: Stale references self-heal
- **WHEN** a default or tab id references a deleted or invisible board
- **THEN** it is skipped at read (falling through the precedence) and
  the next preference write prunes it; no DELETE is ever required

### Requirement: Quick access is a tab strip

The quick-access set SHALL render as tabs (router-driven anchors with
real hrefs) under a `role=tablist` contract: `aria-selected` on the
active board only, a roving tabindex, arrow keys moving focus and Enter
opening; Alt+ArrowLeft/Right and pointer drag SHALL reorder and persist
to the caller's tab list. The default board SHALL carry a muted home
glyph and lead; personal boards SHALL carry a muted person glyph (a
glyph, never a hue). The active tab SHALL use the nav-active text color,
weight 600, and a 2px FULL underline in the intent color (never a side
stripe). Tabs beyond the measured width SHALL collapse into a More
popover (always present, its count the total boards) with a search
input, Pinned/Project/Personal sections (name, widget count, pin
toggle), and a footer of + New dashboard and Manage dashboards.

#### Scenario: The tab context menu
- **WHEN** the caller right-clicks a tab (or opens the ⋯ on the active
  tab)
- **THEN** the menu offers Set as my default, Set as project default
  (maintainers, project boards), Unpin, Duplicate, Publish to project
  (maintainers, personal), Make a personal copy (project boards), Open
  fullscreen (disabled until slice D), and Copy link

### Requirement: Dashboard preferences ride the KV planes

The user default and tab order SHALL persist under the `dashboards`
user-pref key (`{ [projectId]: { default?, tabs? } }`, self plane) and
the `dashboard_tabs` project settings key (JSON string[] ≤ 20 ids,
maintainers). The client SHALL enforce the shapes (ids ≤ 64 chars, the
user map LRU-evicted under the 4 KiB server value cap) and SHALL fall
back to `localStorage testorama.dash.<project>.prefs` when /me/prefs
is refused (401/403). Server-side value-shape validation for both keys
is a NOTED follow-up (orgs-slice-2 owns internal/*).

#### Scenario: A principal that cannot write prefs
- **WHEN** /me/prefs refuses reads or writes
- **THEN** the preference plane moves local: reads consult the
  per-project mirror and writes persist there, with the session state
  standing in the UI

## MODIFIED Requirements

### Requirement: Theme contrast and type scale

`--color-text-secondary`/`--color-text-muted` on dark SHALL measure AA
(4.5:1) on every surface they touch (overlay included); the UI type
scale SHALL live in `--tor-text-*` tokens (base 15, cells 14, meta 13,
floor 12; titles 24, KPI 34) with raw `font-size: Npx` banned outside
tokens.css; the composed report surfaces SHALL be pinned to the pre-bump
scale via `.tor-type-v1` on their roots; chart text SHALL read the
scheme through registered chart themes so axis labels, legends, and
tooltips recolor on theme flips; non-hovered series SHALL dim to 0.55
opacity under series focus (never the library default ~0.1); category
axes SHALL rotate labels 0/45/90 by measured width and run labels SHALL
compose title and date (rich text, dates on the axis when titles carry
no signal).
