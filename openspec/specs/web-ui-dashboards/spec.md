# web-ui-dashboards Specification

## Purpose

The dashboards surface: scoped JSON documents, the 24x40 grid builder, batched widget data, fullscreen boards and the trend surfaces that follow the same laws.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `dashboards` — 26 requirements — scoped dashboard documents, the grid builder, widget data, fullscreen boards
## Requirements
### Requirement: Dashboards as scoped JSON documents
A dashboard SHALL be one stored document — `{version, name, widgets}` —
where each widget carries a registered `type`, a `title`, a `gridPos`
rectangle on a 12-column grid, a guided `query` (source, RSQL filters,
groupBy, metric, dims, window) and an optional raw ECharts `option`
override. Saves SHALL validate the whole document (version, registry
membership, grid sanity, RSQL parseability at save time, source/type
mapping, kpi vocabulary, size caps) and refuse invalid documents with a
400 — a stored document SHALL always round-trip valid.

#### Scenario: Invalid document refused at save
- **WHEN** a create or update submits a document with an unknown widget type, a grid cell past the 12-column edge, a duplicate widget id, or an unparsable `filters` RSQL
- **THEN** the write answers 400 naming the first broken piece and nothing is stored

#### Scenario: Normalization at save
- **WHEN** a widget omits `query.source` or a kpi widget omits `query.metric`
- **THEN** the stored document carries the defaults for its type (source; `pass_rate`) with free-text fields trimmed

### Requirement: Project|personal scoping on the saved-filter pattern
Dashboards SHALL carry scope `project` or `personal`. Project dashboards
SHALL be readable by every project member and writable (create, edit,
delete, re-scope) by maintainers only; personal dashboards SHALL be
created and edited by their owner alone, and a personal dashboard of
another user SHALL answer 404 (never a leak). Re-scoping SHALL require
the maintainer marker. Mutations SHALL be audited and SHALL write
`dashboard.*` outbox events in the mutation transaction (broadcast on
the project topic).

#### Scenario: Editor saves personal, not project
- **WHEN** an editor creates a personal dashboard and a project dashboard
- **THEN** the personal create succeeds and the project create answers 403 with the maintainer guidance

#### Scenario: Foreign personal dashboard is invisible
- **WHEN** any user reads or lists dashboards and another user's personal dashboard exists
- **THEN** that row appears in neither the list nor a direct read (404), for maintainers and admins-by-role too

### Requirement: Default templates served read-only
Three default templates — Last test runs, Trends, Quality — SHALL ship
as code constants and be served read-only; templates SHALL never be
stored rows, and creating from one SHALL be an ordinary create with the
template's document (the owner's personal copy).

#### Scenario: Templates are always available and never rows
- **WHEN** the templates endpoint is read on any project
- **THEN** the three shipped templates answer with valid documents and the dashboard list stays unchanged

### Requirement: One batched widget-data surface
Every widget type's data SHALL come through one endpoint — a batched
`POST /projects/{p}/dashboards/data` with at most 16 queries, each
answered in order, aligned on the caller's `ref`. A query that is
individually bad (unknown type, unknown or unusable label kind, bad
window) SHALL answer its own 400-class error in its result slot without
failing the batch. The aggregate family SHALL cover verdict-trend
(stacked status counts per run), counts-bar (run counts by a registry
key, or latest-result counts by a label kind), verdict-pie (the latest
run's status mix), metric-line (the metric-history series surface),
quality-stack (known/new/flaky per run) and kpi (one vocabulary metric
over the latest run).

#### Scenario: Mixed batch isolates failures
- **WHEN** a batch contains one query with an unknown widget type and one valid kpi query
- **THEN** the response carries both results: the bad one with its error, the good one with its data

#### Scenario: Unknown label kind is a per-query error
- **WHEN** a counts-bar query groups results by a kind missing from the project's label registry (or hidden, or draft)
- **THEN** that query answers a 400-class group-by error and the batch's other queries still answer

### Requirement: Standing filters apply to every widget query
Every widget-data query SHALL compose the widget's RSQL filter with the
caller's standing-filter boundary through the same composition point
the testRun list uses, before compilation. A bounded viewer's widget
data SHALL never include runs the boundary excludes — trends drop them,
latest-run widgets resolve the newest visible run, and result/label
aggregates count only visible runs' results. A widget filter SHALL NOT
be able to widen the boundary. A boundary that cannot be resolved SHALL
fail the whole batch closed (500), never render unbounded widgets; the
metric-line widget SHALL ride the metrics surface's own run gate wired
through the same seam.

#### Scenario: Bounded viewer's charts exclude invisible runs
- **WHEN** a user bounded to `label.platform == im910` queries a verdict-trend, a kpi, and a counts-bar over platforms
- **THEN** the trend lists only im910 runs, the kpi resolves the newest im910 run, and the buckets contain no other platform

#### Scenario: Widget filter cannot widen the boundary
- **WHEN** the same bounded user's widget carries `filters: label.platform != im910`
- **THEN** the composed query matches nothing — the boundary ANDs on top of the widget filter

#### Scenario: Broken boundary fails closed
- **WHEN** the stored standing predicate no longer parses or the auth store cannot resolve the boundary
- **THEN** the whole widget-data batch refuses with a 500 visibility error and no partial, unbounded results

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
Remove; the bar is the drag handle); under a coarse pointer the three
verbs stand behind one, per "A tile in the editor shows one verb under a
finger", resize grips SHALL be visible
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
The quick-access set SHALL render as tabs (router-driven anchors with real hrefs) under a `role=tablist` contract: `aria-selected` on the active board only, a roving tabindex, arrow keys moving focus and Enter opening; Alt+ArrowLeft/Right and pointer drag SHALL reorder and persist to the caller's tab list. The default board SHALL carry a muted home glyph and lead; personal boards SHALL carry a muted person glyph (a glyph, never a hue). The active tab SHALL use the nav-active text color, weight 600, and a 2px FULL underline in the intent color (never a side stripe). Tabs beyond the measured width SHALL collapse into a More popover (always present at the wide tier) with a search input, Pinned/Project/Personal sections (name, widget count, pin toggle), and a footer of + New dashboard and Manage dashboards. The More trigger's count SHALL be the number of tabs NOT rendered in the strip: zero or none renders no count and the trigger reads "More" alone; at the narrow tier, where every tab scrolls into view, it SHALL carry no count. The active board's tab SHALL always render in the strip: when its board lies behind the measured prefix, the prefix SHALL yield until the active tab and its ⋯ lie whole inside the scroller (both budgeted beside the More trigger's reserve), and the strip SHALL re-measure when the active board changes. Every board SHALL appear ONCE in the popover and in the compact sheet: a pinned board under Pinned alone, an unpinned board under its scope's section.

The tablist SHALL own tabs and nothing else. At the wide and narrow tiers the strip row (the element the suites know as `dashboard-tabs`) SHALL carry no role; the tablist SHALL be a list element carrying the strip's name and the explicit `role=tablist` whose entries are presentational wrappers holding exactly one tab each; the scroller (the measured prefix's container, the narrow scroll-fade's scroller) SHALL NOT be a list element and SHALL NOT carry a role; the right cluster (refresh cadence, fullscreen, the More trigger, Edit) SHALL be a sibling of the scroller, outside the tablist. The active tab's ⋯ (its context menu's trigger) SHALL render outside the tablist, as the tablist's sibling, positioned after the active tab by the flex order (its box unchanged: 1 px after the active tab), so that every tab's nearest role ancestor is the tablist and no control but a tab lies under it. The active tab's underline SHALL span the tab alone (it ends at the tab's right edge; the ⋯ is a separate control). At the compact tier ON A BOARD ROUTE the chip strip SHALL render the active board's chip first (`aria-selected`, the roving tabindex's stop, its marks kept), then the other tabs in strip order as far as the row fits beside the More trigger, the rest behind More and counted; off a board route every chip renders and scrolls. The chip strip (a `role=tablist` whose children are tabs) and its More trigger (a sibling of the tablist) SHALL keep their shape. The compact More trigger's accessible name SHALL contain its visible text ("More", and the count when one renders) both closed and open. An axe scan of the strip SHALL report zero serious or critical violations at the wide, narrow and compact tiers on a board route.

#### Scenario: The tab context menu
- **WHEN** the caller right-clicks a tab (or opens the ⋯ on the active tab)
- **THEN** the menu offers Set as my default, Set as project default (maintainers, project boards), Unpin, Duplicate, Publish to project (maintainers, personal), Make a personal copy (project boards), Open fullscreen, and Copy link

#### Scenario: The tablist owns tabs only
- **WHEN** a board renders at the wide or narrow tier
- **THEN** the strip row carries no role; the element with `role=tablist` lies inside it and holds, through presentational wrappers, only tabs; no button lies under it; the refresh cadence, fullscreen, More and Edit controls and the scroller lie outside it

#### Scenario: Every tab's tablist is its nearest role ancestor
- **WHEN** the reader walks up from any tab, skipping presentational wrappers and role-less elements (a role is read as the accessibility tree reads it: the explicit attribute, else the implicit role; a bare `ul` is a `list`, never skipped)
- **THEN** the first role met is `tablist`, and no `ul` or `ol` inside the strip lacks an explicit role

#### Scenario: The ⋯ stays on the active tab, outside the tablist
- **WHEN** a board renders in view mode at the wide or narrow tier
- **THEN** exactly one ⋯ renders, the active board's, outside the tablist, 1 px after the active tab and on its line; arrows, Home and End, Enter, Alt+arrows and the drag reorder behave as before; the collapse law (the measured prefix, the active tab always kept) is unchanged

#### Scenario: The count is the hidden count
- **WHEN** a project has five boards and the wide strip fits three of them
- **THEN** the trigger reads "More 2"; when every tab fits, or at the narrow tier, it reads "More" with no count, and its accessible name follows its visible text

#### Scenario: The active tab behind More is budgeted
- **WHEN** six boards render at 1024px, 1150px and 1280px with the active board the last in strip order or the one before it, with short names and again with long ones
- **THEN** the active tab and its ⋯ lie whole inside the scroller at every width, the scroller clips nothing, and the trigger reads "More N" with N the boards not rendered (or "More" alone when every tab fits); a pick from the popover re-measures the strip for the new active tab

#### Scenario: The ⋯ is budgeted wherever the active tab sits
- **WHEN** the active board is the prefix's last member on a wide strip that fits it (seven short names at 1150px, seven long names at 1440px)
- **THEN** the active tab and its ⋯ lie whole inside the scroller, the ⋯'s right edge answers `elementFromPoint` with the ⋯ itself, and the trigger reads the hidden count

#### Scenario: The active tab on a direct load at the narrow tier
- **WHEN** a viewer lands on the last of six long-named boards at 900px, 820px or 700px by a direct load, a reload or an in-app entry
- **THEN** the scroller rests with the active tab whole inside it

#### Scenario: One entry per board
- **WHEN** the active board is pinned and personal and the viewer opens More
- **THEN** the board appears under Pinned alone; the Personal section lists only the unpinned personal boards

#### Scenario: The active chip at 390
- **WHEN** a board of a three-board project renders at the compact tier and the row fits one chip beside More
- **THEN** that chip is the active board's (`aria-selected="true"`, the tab order's stop), the trigger reads "More 2", and the sheet still lists every board (the active one marked) with its pin toggle and the active board's verbs; an axe scan of the strip at 390 reports zero serious or critical violations

#### Scenario: The compact More trigger's name holds its visible text
- **WHEN** the compact tier renders the More trigger on a board with chips behind it, and again with none
- **THEN** its accessible name contains its visible text — "More N" with N the hidden chips, closed ("open the dashboard tools") and open ("close the dashboard tools"), and "More" alone when none hide — and an axe scan of the strip at 390 reports zero serious or critical violations

#### Scenario: The gate is clean on the board
- **WHEN** the a11y gate scans a board at 1440 light
- **THEN** `aria-required-children`, `aria-required-parent` and `list` report nothing on the strip, and the known list gains no entry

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

### Requirement: The dashboard document is v2 (24×40 grid)
The dashboard document SHALL carry `version: 2` with a 24-column,
40-pixel-row, 12-pixel-gap grid (`x ∈ [0,24)`, `w ∈ [1,24]`, `x+w ≤ 24`);
newly MINTED dashboard ids carry the `dsh_` prefix (the URL grammar —
`/projects/p/dashboards/dsh_…`; legacy unprefixed ids stay valid
forever, both forms opaque to every reader). v1 (12×72) documents SHALL remain valid forever: saves accept v1 (after
v1-bounds checks) and stores them migrated to v2, reads normalize v1
  rows to v2 at scan time, and the client migrates at load. The v1→v2
  mapping SHALL be x×2, w×2, and y/h scaled PIXEL-TRUE
  ((72+12)/(40+12) = 84/52) with h ≥ 2 and collision compaction in
  reading order — the rendered geometry of every widget SHALL stay
  within ±1 v2 row (52px) of the v1 rendering, at ANY depth (the naive
  n×72/40 drifts with depth and breaks the bound by y=7; the pixel
  scale is the contract, golden-tested client and server side).
  Templates SHALL ship as v2. Minimum sizes per type SHALL be enforced
  by the editor's resize clamps: kpi 4×2, verdict-pie 6×6, every chart
  8×5.

#### Scenario: A v1 dashboard opens after the upgrade
- **WHEN** a v1 row is read (list, get, or template copy)
- **THEN** the served doc is v2 with geometry within the ±1-row golden
  bound, no overlaps, and everything inside the 24-column bounds; a
  second migration of the same doc changes nothing (idempotent)

#### Scenario: The v1 error surface stays
- **WHEN** a caller saves a v1 doc that violates the v1 bounds (w=13)
- **THEN** the save is refused with the v1 grid error, not silently
  clamped into v2

### Requirement: Filter layers compose client-side and cannot widen
Dashboard filter layers SHALL compose client-side and MUST NOT widen
visibility: a dashboard MAY declare `filters.pinned` (RSQL over the
  testRun grammar, parsed at save), `filters.vars` (≤ 6 quick-filter
  menus: key, label, default, multi), and `filters.time` (a preset
  24h/7d/30d/90d/all or a custom epoch-ms range). Viewers add an ad-hoc
  filter and a time range through the filter bar, with every selection
  in the URL (`?v.<key>=`, `?filter=`, `?from`/`?to`) so a filtered
  board is shareable. Each widget request composes client-side as the
  RSQL AND of: pinned + selected quick values + ad-hoc + the widget's
  own filter, with the time range INTERSECTED onto the widget window
  (narrow-only: from = max of the froms, to = min of the tos — a
  dashboard range can never widen a widget's own tighter window; this
  NARROWS design 4's "overrides the widget window start" wording per
  the narrow-only law); layers are parenthesized unconditionally so the
  composition stays a pure AND. The server's standing-filter boundary
  ANDs on top: a composed filter can NEVER widen the boundary or drop
  the widget's own filter (exhaustively tested over the selection
  space). Per-widget opt-outs (`ignoreDashboardFilters`: vars, adhoc,
  time — never pinned) skip exactly the opted layers and mark the
  widget header so nothing is silent. On any filter change widgets KEEP
  their last data, dim to 0.6, and show a 2px progress hairline in the
  intent color instead of a loading replace; stale responses are
  dropped by the request sequence id. In edit mode the ad-hoc popover
  offers Pin to dashboard, promoting the RSQL into filters.pinned.

#### Scenario: A filter can never widen the boundary
- **WHEN** any combination of quick values, ad-hoc filters, and time
  range is composed into a widget request for a bounded caller
- **THEN** the effective population is a subset of the boundary's (the
  pinned layer and the widget's own filter survive every opt-out; OR
  groups stay parenthesized so the AND never flips), and the time
  range only ever narrows a widget's own window

#### Scenario: A filtered board is shareable
- **WHEN** a viewer picks quick values, builds an ad-hoc filter, or
  sets a time range
- **THEN** the selections live in the URL, Reset appears only once the
  viewer deviated from the board's defaults, and opening the link
  elsewhere restores the same view

#### Scenario: Widgets keep their data while refetching
- **WHEN** any filter layer changes
- **THEN** widgets dim to 0.6 with the progress hairline over their
  LAST data (no layout jump), and a response from a superseded request
  is dropped by the sequence id

### Requirement: Keyboard, undo, and first-fit placement in the builder
The grid editor SHALL be keyboard-operable per the a11y law: Tab
  reaches widgets (tabindex on grid items, aria geometry in the label),
  arrows move one cell, Shift+arrows resize one cell (minimum sizes per
  type, collisions denied with an announcement), Delete removes (with
  an undo toast), Enter opens the config panel, Esc deselects and never
  discards. Every move/resize/add/remove SHALL announce through a
  polite live region ("Nightly trend moved to column 9, row 4").
  Ctrl/Cmd+Z and Shift+Z drive a 50-op snapshot history over the draft
  (undo/redo work from anywhere in edit mode); Ctrl/Cmd+S saves. + Add
  widget SHALL place the new widget at the FIRST free slot large enough
  for the type's default size (not always the bottom), select it, open
  its config, scroll it into view, and play a one-shot 320ms accent
  outline pulse (skipped under reduced motion). The builder SHALL be
  split: DashboardGridEditor (grid + gestures), WidgetConfigPanel (the
  shared TorFilter with raw-RSQL text mode, the pinned-filters
  read-only line, a group-by select fed by registry keys + label kinds,
  and a Display section: x-axis labels / run label / legend, stored as
  widget.display), DashboardSettingsPanel (name, visibility, pinned +
  quick filters, auto-refresh default, set-as-project-default, delete
  with an inline confirm), WidgetPalette (a LIST of types, never a card
  grid), and a useDashboardDraft composable owning the draft + history.
  Config changes preview debounced at 400ms in place on the grid; a
  save 400 highlights the NAMED widget's panel inline (no hint copy).

  CONSUMED ESCAPE IN THE GRID EDITOR AND CLEAN BOARD DRAFT (openspec
  fix-product-follow-ups-batch-3, item 2: `DashboardBoardView`'s
  `board-draft` layer stayed on `ui/layers.ts` even when clean, so
  `layers.ts` `onEsc` marked Escape `defaultPrevented` unconditionally
  on a clean board, while `DashboardGridEditor` `onKeydown` ignored
  `defaultPrevented` and still deselected a focused widget behind a
  dirty `unsaved-confirm` or an open overlay). `DashboardBoardView`'s
  `board-draft` layer SHALL pass `escOnlyWhenDirty: true` to
  `pushLayer` so a clean draft leaves Escape unconsumed for the grid
  and inline editors while a dirty draft (or any popover/dialog stacked
  above `board-draft`) consumes Escape in capture phase.
  `DashboardGridEditor` `onKeydown` SHALL honour `e.defaultPrevented` on
  Escape (leaving the focused widget selected when an earlier consumer
  already handled the key), and SHALL call `e.preventDefault()` when it
  deselects a selected widget on an unconsumed Escape (leaving Escape
  unprevented when no widget is selected).

#### Scenario: The keyboard contract
- **WHEN** a focused widget receives ArrowDown, Shift+ArrowRight,
  Delete, Enter, or Esc
- **THEN** it moves one cell, grows one column, is removed with an undo
  toast + announcement, opens its config, or deselects (respectively);
  a blocked move announces the block and mutates nothing

#### Scenario: Consumed Escape never also deselects a focused grid widget while clean Escape still deselects
- **WHEN** a focused selected grid widget receives Escape on a clean
  board edit (with `board-draft` pushed via `escOnlyWhenDirty: true`),
  and then receives Escape on a dirty board draft (where `layers.ts`
  marks `defaultPrevented: true` and raises `unsaved-confirm`) or with
  a popover/dialog stacked above `board-draft`
- **THEN** the clean Escape arrives unprevented, deselects the widget,
  and marks `defaultPrevented` (an unconsumed Escape with nothing
  selected leaves `defaultPrevented` false), while the dirty or
  overlay-consumed Escape leaves the widget selected
  (`aria-current="true"`, no `select(null)` emitted); dropping
  `escOnlyWhenDirty: true` on `board-draft` breaks clean-board
  deselection, and dropping `e.defaultPrevented` or `e.preventDefault()`
  in `DashboardGridEditor.onKeydown` reds the unit and journey pins

#### Scenario: Undo over the draft history
- **WHEN** the caller presses Ctrl/Cmd+Z (or Shift+Z) anywhere in edit
  mode after layout or config edits
- **THEN** the last semantic operation is undone (redone), up to 50
  operations; Esc never discards the draft

#### Scenario: First-fit placement
- **WHEN** a widget type is picked from the palette
- **THEN** it lands at the first free slot fitting its default size,
  is selected with its config open, scrolls into view, and pulses once
  in the accent color

### Requirement: The fullscreen board (derived bare, ?nav=0)
A board in zen (`?zen=1`; the legacy `?nav=0` read in place as the alias) SHALL render inside the full shell with the app chrome hidden and with ONE header logic: the tab strip reduced to its tablist (no cadence, no fullscreen, no Edit, no active-tab ⋯; the More trigger only while tabs are hidden), and the slim 40px board bar carrying the active filter summary as READ-ONLY chips (pinned + selected quick values + ad-hoc + time range), a "last updated" stamp with a live dot while auto-refresh runs, and on the right browser fullscreen (`requestFullscreen`, aria-labeled and state-reflecting) but NO Exit of its own: the shell's Exit zen pill SHALL be the one exit. Above 640px the strip's row and the bar SHALL keep the pill's top-right corner free (a reserve the width of the pill's box plus its inset); at 640px and below no reserve is made (the pill sits bottom right). The board's name SHALL print in ONE of the two rows: the active tab names it where the strip renders, the bar where it does not. `&tv=1` SHALL drop the tab strip entirely (the board bar is the only chrome), set `--tor-dash-scale: 1.25` on the board root (widget text, KPI values, and ECharts fontSize multiply, the canvas side in code), hide every interactive affordance (the widget menus), and auto-hide the bar after 3s of no pointer movement (transform/opacity only, 0ms under reduced motion; any movement or keyboard focus brings it back).

#### Scenario: Zen keeps the tabs and one exit
- **WHEN** a board renders at `?zen=1` at 1024px or wider
- **THEN** the strip shows its tabs (and "More" only while tabs are hidden), no cadence, fullscreen, Edit or ⋯; the bar shows the filter chips, the stamp and browser fullscreen, no Exit; the pill overlaps no control; the board's name prints once

#### Scenario: TV mode scales for the room
- **WHEN** the board carries ?zen=1&tv=1
- **THEN** no strip renders, the bar names the board and auto-hides after 3s idle (returning on pointer movement, staying while focused), the board root carries --tor-dash-scale 1.25, and the widget menus are gone

#### Scenario: The bar reserves the pill's corner
- **WHEN** a board renders in zen at 1440px and the viewer measures the bar's last control and the pill
- **THEN** the control's right edge lies left of the pill's left edge; at 390px the bar makes no such reserve

#### Scenario: An old fullscreen board link
- **WHEN** a wall screen opens a board URL with ?nav=0&tv=1
- **THEN** the board renders in zen at the TV scale with no strip, and the exit pill is available

### Requirement: Auto-refresh cadence and the live trigger
The ⟳ control in the tab strip SHALL offer Off / 30s / 1m / 5m / On run
finish, writing its choice to `?refresh=` (shareable; `off` collapses
away only when the board has no stored default); the effective cadence
is the URL token (seconds, MIN 30, clamped) over the doc's stored
default. An interval cadence SHALL re-run the widget batch on its
timer through the SAME sequence-id pipeline (a superseded response is
dropped — a trigger never fights the stale-drop). Independently of the
timer, a finished testrun in the project SHALL trigger a refresh
through the live event store in BOTH live modes (interval and
run-finish — `testrun.finished` is the one frame both share; a started
run never triggers a live-SSE board); the run-finish mode SHALL
additionally ride the transport's POLLING true-up ticks (a polling
deployment delivers no frames at all, so its periodic true-up is the
last signal — and it is loose there by design, started runs and
reconnects riding the same ticks); OFF mode subscribes to NOTHING (no
live connection is held open on an off board or embed). A bare/TV
header and the single-widget surface read the same cadence.

#### Scenario: The cadence composes with the URL
- **WHEN** a board with a stored 5-minute default is opened at
  ?refresh=30
- **THEN** the control reads 30s and the batch refetches every 30
  seconds; a finished run refetches immediately on top of the timer

#### Scenario: A run finishes
- **WHEN** the live store reports testrun.finished for the project and
  the cadence is interval or run-finish
- **THEN** the widget batch refetches; with the cadence off nothing
  auto-refetches

### Requirement: Focus in place and the single-widget embed
The widget `⋯` menu SHALL offer **View larger** (view mode; never in TV mode or on a solo surface), pushing `?focus=<wid>`, that widget rendering across the full board area with the filter bar still active (a route state, never a modal), and Esc or Back returns (a visible exit rides the focus bar; an Esc-only exit is an a11y hole). It SHALL also offer **Copy embed code**, building the same-origin iframe snippet for the widget's standalone page. The standalone route `/projects/:p/dashboards/:id/widgets/:wid` (name `board-widget`, meta.bare) SHALL render ONE widget edge to edge (fetching ONLY that widget) and SHALL name it ONCE: the optional title bar (`?title=0` hides it) carries the title and the widget card's own title yields. When the page is the top document (`window.self === window.top`) the title bar SHALL start with a link reading "‹ <board name>" to the board carrying the page's own filter params and `focus=<wid>` (never `title` nor `theme`); the way-back link SHALL also omit the prototype-chain keys (`__proto__`, `constructor`, `prototype`), leaving both `Object.prototype` and the resolved route query's prototype intact and preventing inherited properties or `constructor` native-function text from leaking into the board link; inside a frame the link SHALL NOT render. The page SHALL inherit the board's URL filter grammar (`?v.*`, `?filter`, `?from`/`?to`, the same client-side composition; the server boundary still ANDs on top) and the refresh cadence, and `?theme=light|dark` SHALL force the scheme while the surface is open (restoring the viewer's mode on leave). The tab-strip fullscreen controls (the ⛶ button and the context-menu item) SHALL navigate to the board's zen.

#### Scenario: The widget route inherits the filters
- **WHEN** the widget URL carries ?v.label.platform=im910&filter=env==prod
- **THEN** the single widget request composes (pinned);(quick);(ad-hoc) exactly as the board would, and only that widget is fetched

#### Scenario: The widget page names its widget once and offers its way back
- **WHEN** a viewer opens the standalone widget page as a tab of its own
- **THEN** one title prints (the bar's), and the bar starts with a link to the board at `?focus=<wid>`

#### Scenario: The way back reaches the coarse floor
- **WHEN** the page renders at 390px under a coarse pointer
- **THEN** the link's hit area sweeps 44px tall from `elementFromPoint` (the title bar grows to host the band), and a tap below the link's text returns to the board; under a fine pointer the bar keeps its height

#### Scenario: An embed carries no way back
- **WHEN** the same page renders inside a same-origin iframe
- **THEN** the title bar prints no link to the board

#### Scenario: Focus returns
- **WHEN** a focused widget receives Esc (not consumed by an open menu) or the focus bar's exit, or Back
- **THEN** the full board renders again with no refetch (the data never left)

#### Scenario: The widget back link omits prototype-chain keys
- **WHEN** the standalone widget route carries `constructor`, `prototype`,
  or an own `__proto__` entry alongside valid filter params
- **THEN** the way-back link keeps `focus=<wid>` and the valid filter
  params, omits `__proto__`, `constructor`, and `prototype`, leaves both
  `Object.prototype` and the resolved query's prototype intact, and leaks
  neither inherited properties nor `constructor` native-function text into
  the board URL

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
#### Scenario: The dark palette holds AA on every composed surface
- **WHEN** the dashboard board renders on the dark scheme with an overlay
  open (widget menu, filter popover)
- **THEN** every `--color-text-secondary`/`--color-text-muted` usage on
  those surfaces measures at least 4.5:1, and no composed report surface
  re-scales type outside `.tor-type-v1`

### Requirement: Trend charts link their runs
Every dashboard chart that plots per-run data SHALL navigate to the
clicked point's run report. A `verdict-trend` or `quality-stack` chart
SHALL open the run at the clicked x position (every stacked series
shares the run axis, so any segment of a column opens that column's
run); a `verdict-pie` stands for exactly one run (the latest) and
SHALL open that run from any segment. Charts that plot no single run
(counts-bar buckets are aggregates; metric-line points are metric
captures) SHALL NOT navigate and SHALL NOT show a pointer cursor, so
the cursor never promises a destination that does not exist. Links
SHALL be off entirely on TV/kiosk boards (a stray click must not
navigate the display) and in the builder's preview cells. Navigation
SHALL use the SPA router's named `testrun-report` route (or a
safeHref-vetted same-origin path in anchor form), never a raw URL
string.

#### Scenario: clicking a trend column opens that run's report
- **WHEN** a viewer clicks any status segment of the column at x
  position i on a verdict-trend or quality-stack widget
- **THEN** the app navigates to the testrun-report route for the run
  at index i of the plotted series, and no navigation happens for an
  out-of-bounds or missing click position

#### Scenario: the verdict pie opens its one run
- **WHEN** a viewer clicks any status segment of a verdict-pie widget
- **THEN** the app navigates to the report of the latest run the pie
  summarizes (a pie segment names a status within one run, never a
  second run)

#### Scenario: aggregates show no false affordance
- **WHEN** a viewer hovers a counts-bar bucket or a metric-line point
- **THEN** the cursor stays default and a click navigates nowhere

#### Scenario: keyboard and screen-reader access to the run links
- **WHEN** a linked chart renders
- **THEN** it carries a fallback list of real anchors, one per linked
  run (label = run title or short-id form, full id on the anchor's
  title attribute), visually clipped until keyboard focus reveals the
  strip over the chart's bottom edge without shifting the canvas;
  anchor hrefs pass the safe-URL allowlist and modifier-clicks
  (middle-click, open in new tab) keep working

#### Scenario: TV mode and the builder stay inert
- **WHEN** a board renders in TV/kiosk mode (`?tv=1`) or a widget
  renders as a builder preview cell (no project context)
- **THEN** no fallback list renders and chart clicks navigate nowhere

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

### Requirement: Other trend surfaces follow the same law
Every other per-run trend surface SHALL expose its runs the same way: the
defect header's history dots already link their runs (FX-2); the defects
registry overview's occurrence chart is reworked by the parallel
defects-polish lane and SHALL adopt run links in its follow-up (noted
here so the ask's coverage is explicit, not silently dropped).

#### Scenario: A linked chart clicks through to its run
- **WHEN** a user clicks a bar of a verdict-trend chart that carries a run
- **THEN** the app opens that run's report (named route, never a raw URL)

### Requirement: Label-value widget queries are project-scoped seeks

The group-by-label-value widget query SHALL resolve the label
dictionary under (project_id, groupBy kind) first and reach results
through the integer pair index — an unscoped label-name seek that
visits same-named labels of OTHER projects is a defect.

#### Scenario: cross-project isolation

- **WHEN** two projects carry the same label name with different
  values and a dashboard groups by that label in one project
- **THEN** only that project's values appear, with counts over that
  project's results only

#### Scenario: plan shape

- **WHEN** EXPLAIN QUERY PLAN runs the widget query on SQLite
- **THEN** no label-side SCAN appears and no name=? seek without a
  project-bound index prefix appears

### Requirement: The board grouping re-points every groupable widget

The dashboard filter bar SHALL carry the grouping dimension picker
(the same TorGroupByPicker the test runs list carries) writing
`?group_by=`; the picked dimension SHALL re-point EVERY runs-source
widget that can re-bucket:

- counts-bar (runs): `query.groupBy` re-pointed (existing law).
- verdict-trend / quality-stack: when the composed query carries the
  board dimension, the widget-data answer SHALL be one point per
  GROUP — the group's runs' counters summed, the point's label the
  group value — rendered by the same chart builders (the time axis
  becomes the group axis).
- verdict-pie (runs): grouped mode answers run counts per group value.
- kpi: scalars never re-bucket.
- results-source counts-bars and metric widgets keep their authored
  grouping (a run dimension does not apply; metric widgets speak
  dims).

Every widget that follows the board dimension SHALL carry a
`grouped by <dim>` mark in its header; the mark vocabulary joins the
existing `Ignores …` marks. The `label.<kind>` dimension SHALL be
groupable on runs surfaces through the labels join (a run joins the
group of each label value its latest results carry) — never a silent
empty.

#### Scenario: A trend board visibly re-buckets

- **WHEN** the viewer picks "platform" on a board whose widgets are a
  verdict-trend and a quality-stack
- **THEN** both widgets re-fetch with the composed groupBy and render
  one stacked bar per platform value, each carrying the "grouped by
  platform" mark

#### Scenario: A label dimension groups runs

- **WHEN** the board dimension is `label.env` and the project's
  results carry env labels
- **THEN** the grouped widgets answer one group per env value (runs
  whose latest results carry that value), not an empty answer

#### Scenario: A kpi board honestly ignores grouping

- **WHEN** the board dimension is picked on a board of kpi widgets
- **THEN** the kpis keep their own numbers and no "grouped by" mark
  appears on them

### Requirement: The board view's edit surface (ux-overhaul lane C)

The dashboards section SHALL offer exactly ONE primary Edit action per
board: the tab strip's Edit button in view mode (which reads "Edit a
copy" for a project board the caller cannot maintain), with the strip's
right cluster (Edit, refresh cadence, fullscreen) replaced by the sticky
edit bar while on the `board-edit` route. The viewer's header and filter
bar SHALL follow the Board anatomy (openspec add-ui-page-anatomy, D8 and
the rulings on the Board): the tab strip stays above everything (it is
the section's navigation and stays mounted across board switches), then
the `TorPageHeader` (the board's name, "Shared with project" as the meta,
and "n widgets · updated …" as the count/meta: the header carries the
title, the meta and the count ONLY, with no `actions` slot; the one
primary Edit action stays the tab strip's, never the header's; and no
`TorToolbarMore` of its own: the title-row menu is deleted
because its two verbs are a strict subset of the active tab's menu),
then the filter bar (the `DashboardFilterBar`, whose `TorFilter` sits
inside a `TorFilterBar` in both view and edit mode; the edit surface's
own pickers are not page filters) as one row directly under the header, before the
widget grid (this reverses add-dashboard-refactoring section 4.1; the
gain is the 390 cell, where the title was the third row and
truncated). A board with no widgets SHALL render the shared
empty state with the edit verb ("Add widgets", or "Edit a copy" for a
non-maintainer on a project board) instead of a blank grid, and widget
counts SHALL pluralize ("1 widget", "2 widgets"). The footer meta line
under the grid ("n widgets · updated …") SHALL move into the header's
count/meta and SHALL NOT render twice.

#### Scenario: One Edit button, in the strip

- **WHEN** a board renders in view mode
- **THEN** exactly one primary Edit action exists (the tab strip's),
  and while the `board-edit` route is active no Edit, refresh, or
  fullscreen control renders in the strip (the edit bar owns the
  surface)

#### Scenario: The filter bar sits under the header

- **WHEN** a board renders in view mode with filters declared or
  applied
- **THEN** the header precedes the filter bar, which precedes the
  widget grid in the DOM and on screen (edit mode's draft-bound bar
  keeps its place under the edit bar), and the title is the first
  content row under the tab strip

#### Scenario: One menu, in the strip

- **WHEN** a board renders in view mode
- **THEN** the title row carries no menu of its own; "Publish to
  project" and "Make a personal copy" are reached from the active
  tab's menu, or the strip's More sheet at the compact tier (where the
  strip renders no tabs); Publish shows only to a maintainer (no
  disabled twin), and the "More" trigger of the strip stays (the
  tabs law)

#### Scenario: The count sits in the header

- **WHEN** a board with two widgets renders
- **THEN** "2 widgets · updated …" renders once, in the header's
  count/meta, and no meta line renders under the grid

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

### Requirement: The board groups in up to three levels

The board's grouping SHALL accept up to three ordered levels (`?group_by=a,b,c`). Level 1 SHALL be the category axis of every grouped widget. Level 2 SHALL split a counts-bar into stacked series and a grouped pie into an outer ring (categorical hues); on the status-stacked widgets (verdict trend, quality stack), whose series are already the statuses, the axis SHALL carry two tiers of category labels: level-2 labels inside their level-1 band, the band's level-1 label on the second tier, bands in level 1's order, a 1px `--color-border-subtle` rule between bands. The two tiers SHALL NOT share a line: on a vertical plot the band's label SHALL sit below the leaf labels' drawn extent, one label margin under the leaf row, at every label rotation (flat, angled or vertical) and in the compact tier, and the plot SHALL carry the band row inside the chart's height (the plot's bottom rises by the row and no label is cut off). Level 3 SHALL join the level-2 label. Grouped buckets SHALL carry `parts` (one value per level) beside the unchanged joined `key`. Under two or more levels the bucket limit SHALL count level-1 bands, each carried whole; no band SHALL render cut. A widget following the board grouping SHALL name every level in its "grouped by" mark.

#### Scenario: A counts bar under two levels

- **WHEN** a runs counts-bar renders under `group_by=verdict,env.os`
- **THEN** each verdict is one category and each os value one stacked series in a categorical hue

#### Scenario: The wire carries the parts

- **WHEN** the widget-data surface answers a two-level grouping
- **THEN** every bucket carries `parts` of length two, the group's level values (which `key` joins with ` · `)

#### Scenario: A trend under two levels

- **WHEN** a verdict trend renders under `group_by=verdict,external_ref`
- **THEN** each band of the axis is one verdict, the labels inside a band are the run refs, and its header mark reads "grouped by verdict › run ref"

#### Scenario: The band row sits under the leaf row

- **WHEN** a verdict trend renders under `group_by=verdict,PLATFORM` on a board at 1440 or at 390
- **THEN** the band's label ("failed") prints on its own row one label margin below the leaf labels ("darwin", "linux", "windows"), no band label covers a leaf label, the rule between bands stays on the plot, and the plot is shorter by the band row with every label inside the chart

#### Scenario: The band row clears rotated leaves

- **WHEN** a trend renders under `group_by=PLATFORM,external_ref` and the leaf labels rotate, angled or vertical
- **THEN** the band's label prints below the rotated leaves' ends by at least one label margin (the truncation cap's measure may add a few pixels and never takes any), by the measure of the rotation the leaves took (never the flat row's), and no label is cut off

### Requirement: Starred and recent groupings are one click away

The board and the Test runs list SHALL show the viewer's starred groupings (the grouping presets marked favorite, the surface's own context) as quick chips after the levels, at most three by position then name, from 1024 up; below 1024 they SHALL live in the picker's gallery only. The picker's gallery SHALL carry a Recent section of the last five distinct groupings applied in the project, kept in the account preference `grouping_recent` (per project, most recent first) and written whenever a grouping becomes active by a pick, a preset, a quick chip or a URL. Starring SHALL save the whole level list.

#### Scenario: One click to a starred grouping

- **WHEN** the viewer has starred "by platform + branch" and clicks its quick chip on a 1440 board
- **THEN** the board groups by both levels and the chip reads pressed

#### Scenario: A grouping applied by URL is remembered

- **WHEN** the viewer opens a board at `?group_by=env.os,lifecycle`
- **THEN** the picker's Recent section lists `env.os › lifecycle` first at its next opening

### Requirement: A board carries its own default grouping

The board document SHALL accept an optional `groupBy` (the `?group_by=` grammar, at most three levels, validated as a widget's `groupBy`). The board's default selection SHALL include it, Reset SHALL return to it, and the board SHALL count as deviating only when the viewer's grouping differs from it (an empty `?group_by=` is an explicit clear, and a deviation when the document declares a grouping). A non-empty `?group_by=` in the URL SHALL win. The builder's settings panel SHALL set it through the same `TorGroupLevels` control. The add-level picker's "No grouping" row SHALL clear every level through the same write law: the board groups by nothing, the `group_by` key is dropped on a board that declares no grouping and left empty on one that declares a grouping, and Reset shows on the latter alone.

#### Scenario: Reset returns to the author's grouping

- **WHEN** a board whose document groups by `env.os` is viewed with `?group_by=verdict` and the viewer presses Reset
- **THEN** the board groups by `env.os` and Reset hides

#### Scenario: Clearing the author's grouping

- **WHEN** a board whose document groups by `env.os` is opened without `?group_by=` and the viewer removes that level
- **THEN** the board groups by nothing, the URL carries an empty `group_by`, and Reset shows

#### Scenario: The author's default is not a deviation

- **WHEN** a board whose document groups by `env.os` is opened without `?group_by=`
- **THEN** the board groups by `env.os` and Reset stays hidden

#### Scenario: The add picker's "No grouping" clears every level

- **WHEN** a board is viewed at `?group_by=verdict,PLATFORM` and the viewer opens the add-level picker and picks "No grouping"
- **THEN** the board groups by nothing, the control reads "Group by: None", the `group_by` key is dropped (a board that declares no grouping) or left empty (one that declares a grouping), and Reset shows only in the latter case

### Requirement: The section landing keeps the query

Every redirect from the dashboards section landing to a board SHALL carry the incoming query and hash.

#### Scenario: A grouped deep link survives the landing

- **WHEN** a viewer opens `/projects/p/dashboards?group_by=external_ref`
- **THEN** the default board opens grouped by `external_ref`

### Requirement: Every chart widget offers its family's forms

Chart widgets SHALL offer the forms of their family and axis: a run trend on the time axis (verdict trend, quality stack) Stacked bars (default), Lines, Stacked area, Steps, 100% stacked, Horizontal bars, Table; the same widgets on a group axis (under a board grouping) Stacked bars (default), Horizontal bars, 100% stacked, Table, never Lines, Steps or Area; a counts bar Bars (default), Horizontal bars, Donut, Table; a verdict pie Donut (default), Horizontal bar, Table; a metric line Lines (default), Steps, Bars, Area, Table; a KPI none. 100% stacked SHALL normalise each x position to 100. Every run-trend form SHALL keep the run links (bars, points and table rows open the run; the table's run cell reads the list row's run reference (the external ref, else the title, else the `RUN-` short id) with the full id in its title). The table form SHALL scroll inside the widget body and keep three columns below 640 (the key, the total, the rate).

#### Scenario: The trend as lines keeps its links

- **WHEN** a verdict trend renders as Lines and the viewer clicks a point
- **THEN** the point's run report opens

#### Scenario: 100% stacked

- **WHEN** a verdict trend renders as 100% stacked
- **THEN** every x position's stacked values sum to 100

#### Scenario: A grouped trend offers no false line

- **WHEN** a verdict trend renders under a board grouping
- **THEN** its form menu lists Stacked bars, Horizontal bars, 100% stacked and Table only

#### Scenario: A hover after a switch

- **WHEN** the viewer hovers a mark of a chart widget, then switches the widget's form through the form menu or the widget's data updates, and hovers again, in either theme, under reduced motion and at the default motion
- **THEN** the widget paints as one created in the picked form paints: at rest and with the pointer away every mark wears its own scheme-keyed fill, and under the hover the hovered mark alone takes the emphasis (a single-series plot's other marks unchanged; a multi-series plot's other series in the house blur), never a neighbour's fill and never the axis text's colour

#### Scenario: The unit pin runs the sequence on the engine itself

- **WHEN** the pin mounts the vendored ECharts in its server-side mode with a verdict counts bar's Bars option from `countsBarOption`, highlights one datum and downplays it, then sets the Horizontal bars option as a form switch lands it (by a plain merge; the defect holds under every merge plan) and, in a second case, the Bars option again with one count changed (a data update), under reduced motion
- **THEN** in both cases the downplayed datum's element keeps its own hue as its fill, and the mutant that drops both guards — the zero state animation from `chartAnim()` and the builders' flag — reds both with a fill the canvas cannot parse

#### Scenario: The visual cell reads a hover after a switch

- **WHEN** the visual cell beside `dashboardsTooltip.vis.ts` runs the finding's sequence on a board (a hover on a Bars row, Horizontal bars picked in the form menu, a hover again, the pointer rested away), both themes, under reduced motion
- **THEN** each of the first two rows' fills counts its scheme's chart-status entry on the canvas at rest and with the pointer away, and the row away from the pointer keeps its count under the hover; the cell is red on the tree before this change and green after

#### Scenario: A data update under reduced motion keeps every fill valid

- **WHEN** under reduced motion, the pointer never on the chart, a grouped chart widget's data updates so that a series appears before the existing ones and every existing series' index-keyed hue moves
- **THEN** every mark wears its new hue as its fill, and the pin built on `countsBarOption` finds every datum's element so — red, with a fill the canvas cannot parse, when the builders write `universalTransition` at a zero update duration

### Requirement: The chart form persists in two layers

A widget's form SHALL resolve as: the viewer's account preference `chart_forms` (per project, keyed `<boardId>/<widgetId>`; read only where the form trigger renders, so the TV board, the single-widget surface and the builder show the author's form), else the document's `widget.display.form`, else the family default; a stored form the family does not offer on the current axis SHALL fall to the default. The viewer's switch SHALL autosave at once (anonymous and signed-out viewers keep it in the browser's local bucket). Both preference values SHALL be trimmed under the server's 4 KiB value cap before every write, the coldest project's coldest board's entries first (the value is a project map: projects in write order, a project's boards in write order), so the sync never meets a 400. The author's default SHALL be set in Edit through the widget config panel and saved with the board. The board's Reset SHALL clear the viewer's forms for that board only, and SHALL show while any widget of the board wears the "your view" mark. The URL SHALL carry no form.

#### Scenario: The viewer's form follows them

- **WHEN** a signed-in viewer switches a counts bar to Horizontal bars and opens the board in another browser
- **THEN** the counts bar renders as Horizontal bars there

#### Scenario: Reset clears only this board

- **WHEN** the viewer presses Reset on board A
- **THEN** board A's widgets return to their document forms and board B's stored forms are unchanged

#### Scenario: A form without an axis falls back

- **WHEN** a viewer stored Lines for a verdict trend and then groups the board
- **THEN** the trend renders Stacked bars, and renders Lines again when the grouping clears

### Requirement: The compact chart-axis law reaches the board

A board chart's category axis SHALL never rotate its labels at a viewport of 640 px or less, whatever the display mode, and SHALL take the tile budget below the measured body height: the compact tier SHALL reach every chart builder through the renderer's context, read once at setup.

#### Scenario: A phone board

- **WHEN** a board with a verdict trend renders at a 390 px viewport
- **THEN** the trend's category labels lie flat (rotation 0), sampled and truncated at the measured slot, and the tooltip carries the full labels

### Requirement: Labels tell neighbours apart
When the run titles of a trend's axis share a longest common prefix longer than 12 characters, the Auto run label SHALL be the text after it, with a common suffix dropped too, both cuts at word boundaries (the prefix ends before a whole word, the suffix begins at one), so "Synthetic scale fixture (4000 results), run 1/10 (series daily)" reads "run 1/10"; when the shared prefix holds no space (one-token labels such as run references), the prefix cut SHALL fall at its last `-`, `_`, `/` or `:` instead, while the suffix cut keeps the whitespace law; when a cut would leave any label empty the titles stay. THE OUTLIER GUARD: when the whole set's common prefix is 12 characters or less, ONE title SHALL be set aside and the rest stripped by their own common prefix when it exceeds 12 characters and the rest are two or more; the set-aside title SHALL keep its whole title (truncated at the slot, whole in the tooltip); with two unlike titles every title stays. The label SHALL still be truncated at the measured slot, and in the title-and-date composition the title row is the stripped label; the full title SHALL ride the axis tooltip and the run-link strip. A grouped axis SHALL apply the same law within each level-1 band. An explicit author run-label mode SHALL still win.

#### Scenario: Ten runs named alike
- **WHEN** ten runs titled "Synthetic scale fixture (4000 results), run N/10 (series daily)" render their verdict trend on Auto
- **THEN** the labels read "run 1/10" to "run 10/10"

#### Scenario: One run named unlike its neighbours
- **WHEN** the same ten runs render beside one titled "Nightly regression 30/30"
- **THEN** the ten still read "run 1/10" to "run 10/10", and the nightly run's label and tooltip carry its whole title

#### Scenario: Two unlike titles keep every title
- **WHEN** the set holds two titles that share nothing with the rest
- **THEN** every label is its whole title

#### Scenario: One-token references read their tails
- **WHEN** a grouped trend's leaves are the run references "huge-4000-20261203204444-r1", "huge-4000-20261203211502-r1" and "huge-4000-20261204080011-r1" on Auto
- **THEN** the labels read "20261203204444-r1", "20261203211502-r1" and "20261204080011-r1"

#### Scenario: Distinct titles keep theirs
- **WHEN** the titles share no prefix longer than 12 characters, nor does any set of them minus one
- **THEN** the Auto labels are the titles, as before

### Requirement: The KPI states its moment in the house grammar
A KPI tile's as-of line SHALL read the scope and the relative time of the value's run, "Latest run · 10h ago" (`relTime`), never a bare `toLocaleString()` and never the absolute time in the line; the house absolute time (`absTime`) SHALL ride the line's `title`. With no run behind the value (`createdAt` 0) the line SHALL be empty and carry no title. A KPI count SHALL print through `toLocaleString()` with the `.tor-nums` class ("4,000", never "4000"); a ratio keeps one decimal and its percent sign.

#### Scenario: The as-of line
- **WHEN** a KPI tile describes a run created (`createdAt`, the field the subline reads) at 21:10:53 on 3 December 2026, ten hours earlier, in an en-US locale
- **THEN** its as-of line reads "Latest run · 10h ago" and its title reads "Dec 03, 2026, 09:10 PM"

#### Scenario: The count
- **WHEN** a KPI tile's value is 4000
- **THEN** it prints "4,000"

### Requirement: The board's popovers ride the one popover engine

The board's popovers SHALL render through `ui/TorPopover`, each with a
`label`, and SHALL inherit the popover keyboard contract: the More
popover (`DashboardTabs.vue`), a variable's values, the ad hoc filter
and the time range (`DashboardFilterBar.vue`), the widget palette
(`WidgetPalette.vue`) and New dashboard (`DashboardNewPopover.vue`). Their
content, testids and behaviour SHALL be unchanged. The compact tier's
More sheet is not a popover and SHALL NOT change.

#### Scenario: The More popover answers the keyboard

- **WHEN** the board's More trigger is pressed by Enter
- **THEN** the popover opens with focus in its panel; Escape closes it
  and returns focus to the trigger; Tab from the panel's last control
  closes it and lands on the next control after the trigger; a widget's
  ⋯ trigger taking focus closes it, leaving that menu the one popover
  open

#### Scenario: A variable's values load when its popover opens

- **WHEN** a variable chip's popover opens
- **THEN** its values are fetched and listed as before; a pick applies
  as before

#### Scenario: New dashboard's nested select keeps the popover open

- **WHEN** the New dashboard popover is open and an option is chosen in
  its select (whose menu Naive renders outside the panel)
- **THEN** the popover stays open and the choice is applied

### Requirement: The builder's items are named widget groups

Each item of the builder grid (`DashboardGridEditor.vue`) SHALL carry
`role="group"` and `aria-roledescription="widget"`. Its accessible name
SHALL hold the widget's title and its geometry (column, row, size). The
selected item alone SHALL carry `aria-current="true"`. No item SHALL be
a `gridcell` or carry `aria-selected`. The keyboard contract (arrows
move, Shift+arrows resize, Delete removes, Enter opens the config,
Escape deselects and never discards) and the live-region announcements
SHALL be unchanged.

#### Scenario: The builder is axe-clean and announced

- **WHEN** the builder renders in edit mode at 1440
- **THEN** an axe scan reports no `aria-required-parent`, each item is a
  named widget group with its title and geometry, and only the selected
  item carries `aria-current`

#### Scenario: The keyboard contract holds

- **WHEN** a focused item receives ArrowDown, Shift+ArrowRight, Delete,
  Enter or Escape
- **THEN** it moves one cell, grows one column, is removed, opens its
  config, or deselects, each announced as before

### Requirement: The no value bucket on the board

A grouped widget SHALL carry the no value bucket for the runs of its window without a
value at a property or label level: one bucket on the reserved key (the empty string in
`parts`), rendered "no value" wherever a level value prints (the axis label, the legend
entry, the tooltip (the counts plot's axis heading excepted, below), the table form's
key cell), in the muted text token. The bucket SHALL
be the LAST band of the axis and its own mark SHALL take the muted neutral
(a stacked-status form keeps the status hues and carries the group through
the muted label), with its label
always present: membership is never colour alone. Under the band limit the no value band
SHALL be kept whole and last, the valued bands taking the remaining slots (the keep
lives in the widget batch's band cut, server-side); the valued bands SHALL rank by
today's order (a band by its largest leaf), never by a deeper level's no value group.
When the bands fit the limit and each run carries at most one value at every level, the
buckets' testrun counts, the no value bucket included, SHALL sum to the widget window's
run count (the board's summary figure); over the limit the landed cut law holds (the
valued bands beyond the limit are cut whole) and the no value band SHALL still be kept
whole and last. A widget whose window holds no valueless run SHALL render unchanged.

In the pie and the ring the reserved entry's legend TEXT SHALL print in the muted text
token (its swatch already does), and a slice whose path carries the reserved key at any
level (the flat reserved slice, the reserved band and its leaves, a leaf whose deeper
level is the reserved group) SHALL name itself in its tooltip in the muted text token.
Both SHALL be decided by the RAW key, never by the printed label. The pie's legend
entries SHALL be keyed by the raw key: a genuine value literally reading "no value"
SHALL keep its own slice, its own legend entry (unmuted, in its scheme hue) and its own
count beside the reserved group's, in the engine's order, and toggling either entry
SHALL hide its slice alone; in the two-ring pie each of the two bands SHALL carry its
own inner slice and count. The stacked counts bars SHALL keep the two apart the same
way, by the raw key: the counts bar's columns, series and cells are keyed by the raw
level values (the printed label is the display name alone), so a genuine value literally
reading "no value" keeps its own column (a level-1 value) or its own series (a deeper
level), unmuted, in its hue, with its own count, beside the reserved group's muted
column or series, in the engine's order, and two series that print the same label stay
two series (distinct ids, two legend entries, the reserved one's swatch the muted
neutral). The flat counts bar keeps them apart as it does today. The counts
plot's axis tooltip (the counts bar and the
horizontal bars) SHALL keep its heading in the tooltip's own text colour: an
axis-triggered rich text tooltip takes one text colour (BLOCKED on the charting
library, recorded in the change's Deferred). Its marker dot, the mark's own fill, reads
the muted neutral.

#### Scenario: The band renders muted and last

- **WHEN** a runs counts-bar renders under `groupBy=PLATFORM` on the demo board
- **THEN** the last band reads "no value" in the muted token and its mark is the muted
  neutral, labelled, at 1440 and at 390

#### Scenario: The band limit keeps it whole

- **WHEN** a grouping answers more valued bands than the limit, with a no value band
  present
- **THEN** the chart carries limit-1 valued bands and the whole no value band, last

#### Scenario: The buckets reconcile with the window

- **WHEN** the same widget's buckets are summed, the no value bucket included, the
  level's bands fit the limit, and each run carries one value at the level
- **THEN** the sum equals the window's run count, the figure the board's summary states

#### Scenario: Over the limit, the cut law holds

- **WHEN** a grouping answers more valued bands than the limit, with a no value band
  present
- **THEN** the valued bands beyond the limit are cut whole (the landed law) and the
  whole no value band is kept, last

#### Scenario: A valueless window changes nothing

- **WHEN** every run of a widget's window carries the grouped property
- **THEN** the widget renders as today, no no value band present

#### Scenario: The kept bands are the largest

- **WHEN** a two-level grouping answers a 10-run band whose runs all lack the level-2
  value, a 2-run valued band and a no value band, under a limit of 2
- **THEN** the kept bands are the 10-run band and the no value band, last

#### Scenario: The legend text is muted, by the raw key

- **WHEN** a grouped pie renders the buckets `linux` and the reserved key
- **THEN** the legend's reserved entry prints "no value" with its text in the muted text
  token and the `linux` entry's text keeps the legend's own text colour

#### Scenario: The pie's tooltip names the reserved slice in the muted token

- **WHEN** the pointer rests on the reserved slice of a grouped pie or ring, on a leaf
  of the reserved band, or on a leaf whose deeper level is the reserved group
- **THEN** that slice's tooltip reads in the muted text token, while a valued slice's
  tooltip keeps the tooltip's own text colour

#### Scenario: A literal "no value" value and the reserved group are two entries

- **WHEN** a flat grouping answers `alpha` (3 testruns), a genuine value literally
  reading "no value" (2) and the reserved key (7), and a two-level grouping answers a
  band literally reading "no value" beside the reserved band
- **THEN** the flat pie carries three slices under three distinct names and three legend
  entries, two of them reading "no value" (the literal's unmuted in its scheme hue, the
  reserved's muted), toggling either hides its slice alone, and the two-ring pie gives
  each of the two bands its own inner slice and its own count

#### Scenario: A literal "no value" value and the reserved group are two columns and two series in the counts bar

- **WHEN** a two-level grouping answers one testrun whose level-1 value literally reads
  "no value" beside nine testruns of the reserved key (the level first), and one testrun
  whose level-2 value literally reads "no value" beside four of the reserved key (the
  level in the middle), the counts bar rendering in bars and in horizontal bars, in
  either theme
- **THEN** the first order carries two columns both printing "no value" (the genuine
  one's mark in its hue, the reserved one's the muted neutral) with the counts 1 and 9,
  never one column of 10; the middle order carries two series both printing the same
  label with the counts 1 and 4, never one series of 5, distinct ids and two legend
  entries (the reserved one's swatch the muted neutral); the reserved column's axis
  label and the tooltip's heading still read "no value"; and the flat counts bar (one
  level) carries the genuine and the reserved bucket as two bars with their own counts,
  as it does today

### Requirement: The widget's marks take a row by tile width
A chart widget's header marks ("Ignores time range", "grouped by …", "your view: …") SHALL sit inline with the title while the tile's inline size is 480px or more (the shrink budget and the title's floor as before), and SHALL take their own row under the title, whole, under 480px: the tile is a named size container and the switch is a container query (the compact tier's mark row's grammar), never a media breakpoint. The full text SHALL ride each mark's `title` at every size.

#### Scenario: Three marks on a six-column tile
- **WHEN** a tile 292px wide carries "Ignores time range", "grouped by verdict › env.os" and "your view: Lines"
- **THEN** the three marks print whole on a row under the title, and the tools keep their place on the title's line

#### Scenario: Two marks on a full row
- **WHEN** a tile 1170px wide carries two marks
- **THEN** they sit inline after the title, untruncated

### Requirement: A grouped value reads through its anatomy
Where a dashboard or the Test runs list renders a grouping level's value in DOM (the table form's key cell, the group head's label), a `verdict` level's value SHALL print the status dot and the lowercase palette word (`TorStatusLabel`'s grammar, L36), never a bold mono value; any other level's value SHALL print as text. The helper `groupValueStatus(levelKey, value)` SHALL answer the palette word for a verdict level's value and null for every other level. In the table form below 640px, when the last level's value appears on more than one row, the key cell SHALL carry a second, muted line naming the levels above it joined `›`; a value unique in the table SHALL carry no second line; the cell's `title` SHALL keep the whole path.

#### Scenario: A verdict level in the table
- **WHEN** a grouped verdict trend renders as a table with the verdict as a level
- **THEN** each verdict cell shows the status dot and the word (failed, passed, unstable, no results), and a lifecycle level's cells show plain text

#### Scenario: A verdict level on the Test runs list
- **WHEN** the Test runs list groups by `verdict`
- **THEN** each group head prints the dot and the word at the wide table and at the compact row, and a lifecycle level's heads print plain text

#### Scenario: The compact table tells repeating keys apart
- **WHEN** the compact table groups by `platform › verdict` and "failed" appears on several rows
- **THEN** each of those cells carries a second line naming the platform, and a verdict appearing once carries none

### Requirement: The builder names a tile once
In edit mode the grid's preview tiles SHALL render no title row of their own: each tile's edit bar (its grip, its name and its configure, duplicate and remove verbs) is the tile's one name, and the preview shows the widget's body only. View mode SHALL render the title row as before. The edit bar's narrow-tile law (no title below `EDIT_BAR_MIN`, the identity riding the gridcell's aria-label) SHALL be unchanged.

#### Scenario: Edit mode
- **WHEN** a board with five titled widgets renders in edit mode at 1440px
- **THEN** each tile prints its title once, in the edit bar, and no preview header prints it again

### Requirement: Manage spans the page
The dashboards manage page SHALL take the content column's full width under the strip (no cap on its root), so the header's primary action ("New dashboard") ends at the strip's right edge, the List anatomy's law; its template picker SHALL keep a 920px frame (three across at 1440). The landing keeps its empty state's 920px frame. The template chips SHALL wear the registered `plus` glyph through `TorIcon`, never a text "+": Manage's template row and the picker card's count line alike.

#### Scenario: Manage at 1440
- **WHEN** the manage page renders at 1440px with the strip above it
- **THEN** the New dashboard button's right edge aligns with the strip's rightmost control's, and each template chip starts with the plus glyph

#### Scenario: The picker keeps its frame in both pages
- **WHEN** the manage page or the landing renders its template picker at 1440px
- **THEN** the cards lay three across inside a 920px frame, and no card or chip prints a text "+"

### Requirement: The percent form's tooltip speaks in shares

A chart in the 100% stacked form SHALL print each tooltip value as a share at one
decimal with a percent sign, the pie tooltip's own form (`Math.round(v * 10) / 10`:
"9.2%", "50%"), through one helper (`shareText` in `dashboardCharts.ts`, which the pie
tooltip's share line calls too): a counts plot's built tooltip SHALL print the share in
place of its count line (the series name and its marker kept where the legend pages), and
a trend's axis tooltip SHALL carry a `valueFormatter` printing the share. The tooltip
SHALL never print a raw quotient ("9.166666666666666") nor a share with a count noun
("9.167 test runs"). The value axis label SHALL stay `{value}%`. RULING (hard rule 6):
the vendored oracle (`@allurereport/web-awesome` 3.16.0) carries no 100% stacked trend
(its trends are count stacks; its one count-beside-share print is the treemap label);
the house tooltips
print the share alone, in the pie's grammar (the richText ruling: canvas text is no HTML
sink and the names are data).
 The version named in the ruling is the one MEASURED (the vendored version
of the day). The vendored version follows the rule in web-ui-reports'
Embedded Allure viewer requirement. Every re-vendor re-measures the ruling
against the new oracle; an oracle that then carries the form re-opens the
ruling, never silently.

#### Scenario: A leveled counts bar at 11 of 120

- **WHEN** a counts bar of two series over one category renders as 100% stacked and its
  tooltip formatter is called with the shares 9.166666666666666 and 90.83333333333333
- **THEN** the lines read "<marker><series>: 9.2%" and "<marker><series>: 90.8%" over the
  category, and a single-series plot reads "<marker>9.2%" alone; in the stacked bars form
  the same formatter still reads "<marker><series>: 11 test runs"

#### Scenario: A trend at one sixth

- **WHEN** a verdict trend renders as 100% stacked
- **THEN** its tooltip keeps `trigger: 'axis'` and its `valueFormatter` maps
  16.666666666666664 to "16.7%" and 50 to "50%"; in the stacked bars form the tooltip
  carries no `valueFormatter`

#### Scenario: The raw quotient back reds the pins

- **WHEN** the percent flag is dropped from the counts plot's tooltip (the count line
  back: "9.167 test runs") or the trend's `valueFormatter` is removed
- **THEN** the unit pins fail naming the tooltip

### Requirement: The horizontal bars tooltip is the vertical bars' tooltip

A chart in the Horizontal bars form SHALL carry the tooltip its vertical bar form carries for the same data, from the same builder line: a counts plot's built tooltip (rich text, confined, the category's name over each series with a segment on the row: its marker dot and its count in the surface's unit, the series name where the legend pages), and a trend's axis tooltip. A pointer resting on a horizontal bar SHALL paint that tooltip. RULING (hard rule 6): the vendored Allure report (@allurereport/web-awesome 3.16.0) draws one horizontal stacked status bar per report state in its History block (layout "horizontal", stacked, no legend, the index named current or the history timestamp); the board's Horizontal bars form is another surface — every family's vertical form transposed — and its tooltip is the vertical form's by construction: a recorded difference from the oracle's history bar, never silent drift.
 The version named in the ruling is the one MEASURED (the vendored version
of the day). The vendored version follows the rule in web-ui-reports'
Embedded Allure viewer requirement. Every re-vendor re-measures the ruling's
anatomy against the new oracle; a changed anatomy re-opens the ruling,
never silently.

#### Scenario: A counts bar read flat and sideways

- **WHEN** a counts bar's answer is built as Bars and as Horizontal bars
- **THEN** the two tooltips agree on trigger, render mode, confine and the axis pointer,
  and the built formatter prints the same lines for the same params: the category's
  name, the marker, the count in the surface's unit

#### Scenario: A trend read sideways

- **WHEN** a verdict trend, a quality stack, a grouped trend or a grouped quality stack
  is built as Horizontal bars and as Stacked bars
- **THEN** the two tooltips agree on trigger and the axis pointer

#### Scenario: A pie read sideways

- **WHEN** a verdict pie or a grouped pie is built as Horizontal bars
- **THEN** its tooltip is the trends' axis tooltip (axis-triggered, the shadow pointer);
  the donut's own item tooltip stays the donut's

#### Scenario: The pointer rests on a horizontal bar

- **WHEN** a counts bar renders as Horizontal bars on the board, inside the viewport,
  and the pointer rests on one of its rows
- **THEN** the tooltip paints over the chart: the row's name, the marker dot in the
  bar's fill, the count in the surface's unit

#### Scenario: The tooltip dropped for the form reds the pins

- **WHEN** `renderPlot` builds no tooltip for the Horizontal bars form
- **THEN** the unit pins fail naming the form, and the visual cell reads no tooltip
  over the canvas

### Requirement: The More browser's widget count reads the secondary tier on the active board's row

The More browser's widget count SHALL read `--color-text-secondary` on
the active board's row (`.more-row.active`: the nav-active fill, at
rest while that board is the active one, in the popover at the wide
tier and in the compact sheet alike), on a row's open button under the
pointer (`.more-open:hover`: the control-hover fill, a hover part of
the step-up rule, the master's ruling beside the law) and
`--color-text-muted` on a
plain row: the muted-on-fill law (design-system's L21) applied where
its landed scanner cannot see (the row's fill arrives through a
`:class` binding). The plain rule (`.more-count`) SHALL keep the muted
token, and the step-up SHALL name the token and never a literal.

#### Scenario: The active board's row in the More browser

- **WHEN** the More popover opens at the wide tier, or the More sheet
  at the compact tier, on the active board
- **THEN** the active board's row shows its widget count in
  `--color-text-secondary` (`rgb(184, 194, 193)` dark, `rgb(70, 81, 79)`
  light) and the other rows' counts keep the muted token; the count
  measures at least 4.5:1 in both themes on the nav-active fill over
  the popover's overlay (6.04:1 dark and 6.56:1 light by the gate's
  unrounded math) and over the sheet's primary surface (7.43:1 and
  6.27:1), where the muted tier read 4.67:1 and up before this change

#### Scenario: The gate measures the count and reads the source law

- **WHEN** the contrast gate's walk runs with the More browser's two
  placements among its sites
- **THEN** each measures at least 4.5:1 in both themes and neither is
  skipped; the source law finds `.more-row.active .more-count` and
  `.more-open:hover .more-count` naming
  `--color-text-secondary` and never a literal, and `.more-count` still
  naming the muted token; with the step-up dropped its source-law pin
  fails while its number reads the muted tier at 4.67:1 and up (on the
  nav-active fill the source law is the gate, not the number)

### Requirement: The metric history panel's failed load reads its failure by kind
`MetricHistoryPanel` SHALL derive its error state's copy from the failure
kind through the one shape the design-system spec states (it mounts on
the case view's Metrics tab and the case metrics route), under the
operation "Metrics unavailable": a 5xx reads "Metrics unavailable:
server error (<status>)" with the correlation id whole as sent and the
quote hint (today the panel shows the server's message with no hint at
all), a network failure and a 401 or 403 keep the reachability hint, a
4xx keeps its own message and guidance.

#### Scenario: The registry read fails
- **WHEN** the metrics registry answers 500 with the correlation
  sentence
- **THEN** the panel reads "Metrics unavailable: server error (500)",
  shows the id whole between the title and the hint, and the hint reads
  "Quote the correlation id when reporting this."; under a network
  failure the reachability hint renders, and under a 404 the server's
  own message; with the panel passing the raw message the pin fails

### Requirement: The dashboards landing says none only when there are none
The dashboards landing SHALL state that a project has no dashboards ("No
dashboards yet", the count "0 dashboards", the template picker) only after the
project's board list has been read and holds no board. Until the list is read,
and from the moment boards are known until the board's page has taken the
landing's place, it SHALL show a board-shaped placeholder and nothing about the number of
boards. The same placeholder SHALL stand while the board and its first widgets are read: when
the board has answered, its own head and filter bar take the place of the placeholder's title,
and the placeholder's cards stand until the widgets land. When the read fails it SHALL show
the failure in the house error state, as an alert, with Retry; a Retry that
finds boards SHALL open the landing board exactly as a first read does, with
the incoming query and hash. A board created from the landing SHALL be opened
once, by the verb that created it.

#### Scenario: Boards exist and the board's page is slow
- **WHEN** a project holds one board, the section opens, and the board page's
  code is held back
- **THEN** the landing shows the placeholder for the whole wait, neither "No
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

#### Scenario: From the address to the widgets
- **WHEN** the dashboards section opens on a project with a board, and each read is held
  back in turn
- **THEN** the placeholder's cards are on the page at every step until the widgets land; a
  sentence between them ("Opening…", "Loading dashboard…", "Loading widgets…") reds the cell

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
the landing SHALL show its placeholder.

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

### Requirement: Every control of a board answers a finger over 44 px

Under `@media (pointer: coarse)` every control of the dashboards SHALL answer a tap over at
least 44 px of height, and one without visible text over 44 px of width too, at rest and with
its sheets, menus, popovers and questions open: the tab strip (a tab's menu, the pin,
Auto-refresh, Fullscreen, Edit, More), the More sheet and menu with Manage dashboards,
Manage (a board's row menu, the templates, the new popover, the delete question), the filter
bar (Filter, Time range, Reset, a variable, Apply, the time presets, the ad-hoc group and its
verbs), the bare header's icons, the zen and focus views' exits, the empty board's verb, and
the editor (Refresh data, Cancel, Save, Dashboard settings, Add widget, the palette, the
settings panel's verbs, a checkbox's line in the config panel). A sheet SHALL open clear of
its own trigger's band. A menu's own trigger, while its menu is open, is a control under an
open layer: the menu opens where the engine places it, and the trigger answers 44 the moment
the menu closes. The board's filter row SHALL stand 44 instead of 32 under a coarse
pointer, and all under it 12 px lower; Manage SHALL keep its height. With a fine pointer no
box and no baseline SHALL change.

#### Scenario: A board and its sheets under a finger

- **WHEN** a board renders at 390, 820 and 1024 with touch on, at rest, with the More sheet,
  a tab's menu, the refresh menu, the Filter, Time range and ad-hoc sheets, the widget menu,
  zen, focus and the empty board
- **THEN** every control's hit area spans at least 44 px tall (44 wide where it is
  icon-only), no point of a control's paint answers another, the Filter and Time range chips
  answer 44 with their sheet open, and a tap 1 px inside the band of Auto-refresh, Edit,
  Manage dashboards and Apply does what a tap at the centre does; on the tip 205 of their
  readings were short and the chips 42 at 390; at 1440 with a mouse no box differs

#### Scenario: Manage under a finger

- **WHEN** Manage renders at 390 and 820 with touch on, with the new popover and the delete
  question open
- **THEN** every row's menu stands 44 wide, a template answers 44 tall with 18 px between
  the lines, Cancel, Create, Delete and Keep answer 44 tall, and the page keeps its height;
  on the tip the menu was 26 by 26 and the templates 26 tall

### Requirement: A tile in the editor shows one verb under a finger

Under `@media (pointer: coarse)` a tile in the board's editor SHALL show ONE icon verb in its
bar, 44 by 44 at the bar's right end, named "Actions for" and the widget's title; its menu
SHALL hold Configure, Duplicate and Remove, with the words and the effects they have today,
and Configure's test id. The bar SHALL stand 44 tall instead of 32 and the tile SHALL keep
its size. The top resize handle SHALL stop short of the verb. Both forms SHALL be in the
markup and the pointer SHALL pick one, the other `display: none`, so no reader hears both.
With a fine pointer the three verbs SHALL stand as today, 24 by 24 and 2 px apart.

#### Scenario: A tile's bar under a finger

- **WHEN** the editor renders at 820 and 1024 with touch on
- **THEN** each tile's bar shows one verb whose name holds the widget's title, its box is 44
  by 44, the menu's three rows do what the three verbs do, and a drag that starts on the bar
  beside the verb moves the tile; on the tip the three verbs stood 24 by 24, 2 px apart, in a
  bar of 32

#### Scenario: A tile's bar with a mouse

- **WHEN** the editor renders at 1440 and 820 with a fine pointer
- **THEN** the three verbs Configure, Duplicate and Remove are drawn as today, the one verb
  is in the markup and not in the accessibility tree, and no box differs from the tip

### Requirement: The quick filter's key has a line of its own in the settings panel

From 1024 up a quick filter's key field in the builder's settings panel SHALL take the whole width
of its row, and its label, its default, Multi and its remove verb
SHALL stand on the line under it, with a mouse and with touch. No control of the row SHALL overlap
another. Below 1024 the row SHALL keep the form it has there. Under a coarse pointer the row's
controls SHALL keep the floors they have. The placeholder of the default SHALL stand whole in its field,
at every width and under both pointers: it reads "Default", and the field's accessible name SHALL go on
naming the quick filter it belongs to.

#### Scenario: A laptop with a mouse

- **WHEN** the settings of a board with one quick filter are open at 1024, 1280 and 1440 with a mouse
- **THEN** the key field is as wide as its row (266 px; it was 18) and overlaps no neighbour; the
  rule left under the coarse pointer alone reds the cell

#### Scenario: Below the panel

- **WHEN** the same settings are open at 1023
- **THEN** the row keeps the form and the widths it had

#### Scenario: The default's placeholder

- **WHEN** the same settings are open with an empty default at 820, 1024 and 1440, with a mouse and with
  touch on
- **THEN** the placeholder's words are no wider than the field's content; "Default value" (77 px in 46 to
  57) reds the cell

