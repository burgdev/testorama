# add-dashboard-refactoring: UX design

Status: design (claude-opus-5-5, plan mode, read-only). The implementation lanes
build from this. Sources: proposal.md (user, verbatim), impeccable (product
register), DESIGN.md, PRODUCT.md, and the current code (pointers inline).

Scene sentence (impeccable theme law): *a QA lead checks the project's health on a
27" office monitor between meetings, and a management TV in the team room cycles the
same board all day; the on-call engineer opens it at night in dark mode.* That gives
three requirements: (1) the board has to be readable from across a room, (2) dark mode
can't lose its secondary text, (3) both schemes keep shipping.

## 0. What the code does today (the root causes)

| User complaint | Root cause in code |
|---|---|
| "Cannot define project dashboards" | `DashboardsView.vue` `createFromTemplate` always POSTs `scope: 'personal'`. The UI has no blank-create action and no scope chooser. The API already supports project scope (`routes_dashboards.go`: `SharedWrite` = `project-settings:write`). This is a UI gap, not a server gap. |
| "Resize/drag not obvious" | `DashboardBuilder.vue`: the drag handle is a hover-only `⋯` at `opacity: 0 → 0.7`, 11px. The resizer is grid-layout-plus's unstyled default corner. The remove `×` only appears on hover. |
| "I don't see the grid" | `GridLayout` renders no lanes. The placeholder (`.vgl-item--placeholder`) is unstyled. |
| "Dark text too dark" | (a) ECharts text is never themed. `CHART_TEXT_STYLE` (`lib/echartsCore.ts`) sets only `fontFamily`, so axis labels fall back to ECharts' `#6E7079` (**3.54:1** on dark `--color-bg-primary`, fails AA) and legends to `#333` (**1.38:1**, nearly invisible). (b) Dark `--color-text-muted #7c8887` measures **3.92:1** on `--color-bg-overlay` and 4.33 on raised: AA fails on menus and cards. (c) Charts don't recolor on a theme flip: `dashboardCharts.ts theme()` reads `dataset.theme` non-reactively. |
| "Text too small" | `--tor-text-*` is 12/13/14/15, and **239 hard-coded `font-size: Npx`** declarations bypass the tokens (95 of them are 10px or 11px, e.g. `.kpi-sub 11px`, `.cfg-hint 11px`). Changing the tokens alone does not reach them. |
| "Column names vertical/angled; dates" | Category axes use `axisLabel: { hideOverlap: true }` only, so labels get dropped instead of rotated. `runLabels()` shows the title OR the date, never both. |
| "Hover dims too much" | `verdictTrendOption` sets `emphasis: { focus: 'series' }` without a `blur` state, so ECharts uses its default blur opacity (~0.1) and the other series nearly disappear. |
| "Open with dashboards" | `nav.ts` `NAV_ITEMS[0]` = Projects. `routes.ts` `/` redirects to `dashboard` (the projects overview). `FIRST_SECTION = 'testruns'`. |

## 1. Navigation

### 1.1 Left menu (`web/src/lib/nav.ts`)

```ts
export const FIRST_SECTION = 'dashboards'
export const NAV_ITEMS: NavItem[] = [
  { name: 'dashboards', label: 'Dashboards', icon: 'charts' },
  { name: 'testruns',   label: 'Test runs',  icon: 'play' },
  { name: 'cases',      label: 'Test cases', icon: 'layers' },
  { name: 'defects',    label: 'Defects',    icon: 'shield' },
  { name: 'storage',    label: 'Storage',    icon: 'database', global: true },
]
```

The Projects entry goes away. Settings stays below the separator, unchanged. Update the
nav-link contract test (every NAV_ITEM resolves to a named route) to match.

### 1.2 Navbar (`web/src/App.vue` `.crumbs`)

Projects stays reachable from the navbar only, in two places:

- **Breadcrumb root** `Projects /` (it already exists, `to="/projects"`) stays as the
  "all projects" door.
- **Project switcher** (`NSelect data-testid="project-switcher"`): add a footer action
  "All projects" (NSelect `#action` slot) that routes to `{ name: 'dashboard' }`. When no
  project is selected (on `/projects`), the switcher shows a "Select project" placeholder
  instead of disappearing, so the navbar is the one place project selection happens.

`switchProject()` change: from `settings`, `dashboard`, `storage` → `{ name: 'dashboards',
params: { project } }` (it follows `FIRST_SECTION`). Detail→section mapping already sends
`board` → `dashboards` (`DASH_SECTIONS`). With §2.4, that lands on the new project's
default board.

### 1.3 The opening route

`routes.ts`: `{ path: '/', component: AppLanding }` (a new tiny resolver view, the same
pattern as `ProjectHomeRedirect.vue`; vue-router redirects are synchronous). It resolves
the project in this order:

1. user pref `default_project` (an existing overlapping key, user > project > global);
2. `localStorage['testorama.lastProject']` (written by App.vue whenever `project` changes);
3. `projects.items[0]`;
4. no projects → `{ name: 'dashboard' }` (the projects overview owns the empty or first-run state).

It then does `router.replace({ name: 'dashboards', params: { project } })`.
`ProjectHomeRedirect.vue` (`/projects/:project`) collapses to the same replace, because
default resolution moves into the dashboards shell (§2.4) and is no longer duplicated in
two views.

`DashboardView.vue` (the 1031-line projects overview) is unchanged apart from not being
the landing. It keeps its route name `dashboard`, so the URL stays stable.

## 2. Dashboard information architecture

### 2.1 Surfaces

```
/projects/:project/dashboards                     DashboardsShell (tabs + active board)
  ''                                              → resolves default, replace() to :id
  ':dashboardId'                                  name 'board'          view mode
  ':dashboardId/edit'                             name 'board-edit'     edit mode
  'manage'                                        name 'dashboards-manage' (today's list)
/projects/:project/dashboards/:id/widgets/:wid    name 'board-widget'   (bare, §5)
```

These are nested routes under one parent component, `views/DashboardsShell.vue`, so the
tab strip stays mounted across tab switches with no remount flash. The board area swaps
inside a `<router-view>` with a 120ms opacity crossfade (`--tor-motion-fast`). Edit is a
**route**, not a toggle. That makes it shareable, lets Back exit edit mode, and gives a
leave guard for unsaved drafts (`onBeforeRouteLeave` → inline confirm bar, not
`window.confirm`).

`board` stays the route name, so existing links keep working. Today's `DashboardsView.vue`
content (the Project/Personal lists plus templates) becomes `DashboardsManage.vue`.

### 2.2 The tab strip (`components/dashboards/DashboardTabs.vue`)

```
┌──────────────────────────────────────────────────────────────────────────┐
│ ⌂ Health │ Nightly │ Mobile │ Perf (me) │  More ▾ (12)    ⟳ 1m  ⛶  ✎ Edit │
└──────────────────────────────────────────────────────────────────────────┘
  filter bar (§4)
  board
```

- **Quick access = the tabs.** Each tab is a `router-link` (middle-click opens a new tab;
  `role="tablist"` / `role="tab"` / `aria-selected`; arrow keys move between tabs, Enter
  opens). The default board carries a small home glyph (`TorIcon home`, 12px, muted) and
  is always first. Personal boards carry a "me" mark (a person glyph, not a colored chip),
  so the scope reads without hue.
- **Priority+ overflow.** Tabs that don't fit the width (ResizeObserver) collapse into
  **More ▾**. That trigger always exists and its count shows the total.
- **More menu** (`NPopover` with a searchable list, not a modal). It has a search input,
  then sections **Pinned**, **Project**, **Personal**. Each row shows a name, a widget
  count, and a pin toggle (pin = add to tabs). The footer holds **+ New dashboard**
  (§2.5) and **Manage dashboards** (→ `dashboards-manage`).
- **Tab context menu** (right-click or a `⋯` on the active tab): Set as my default ·
  Set as project default (maintainers only) · Unpin · Duplicate · Open fullscreen ·
  Copy link.
- **Reorder:** drag tabs (pointer and keyboard: Alt+←/→ on a focused tab). Order
  persists to the user's tab list (§2.3).
- Active tab: `--color-nav-item-text-active` text, a 2px underline in
  `--color-intent-primary-bg`, weight 600. Inactive: `--color-text-secondary`, and
  `--color-text-primary` plus `--color-control-bg-hover` on hover. This is a full
  underline, not a side stripe, so the ban doesn't apply.

### 2.3 Where preferences live (server and local, both designed)

| Data | Plane | Key / location | Who writes |
|---|---|---|---|
| Project default board | project settings | `default_dashboard` (exists) | maintainers (`project-settings:write`) |
| Project tab order (the default quick-access set for everyone) | project settings | **`dashboard_tabs`** (new): JSON `string[]` of ids, ≤ 20 | maintainers |
| User default override | user prefs | **`dashboards`** (new): `{ [projectId]: { default?: string, tabs?: string[] } }` | self (`settings:self`, `PUT /api/v1/me/prefs`) |
| Last viewed tab | local | `localStorage['testorama.dash.<project>.last']` | client |
| Offline/anonymous fallback | local | `localStorage['testorama.dash.<project>.prefs']` (same shape as the user pref) | client, when `/me/prefs` is 401/403 (single-admin anonymous read) |

Server work (internal/query/settings.go): register value-shape validation for
`dashboard_tabs` (array of ≤20 strings of ≤64 chars) and `dashboards` (an object of ≤200
projects, each `{default?: string≤64, tabs?: string[]≤20}`). Neither key is
"overlapping" (no user > project resolution at the KV layer). The client resolves them,
because the user value is per project and its shape differs. Stale ids (deleted, or no
longer visible) are skipped at read and pruned on the next write. That replaces today's
`DELETE default_dashboard` on a stale hit, which a non-maintainer can't do anyway.

The server stays the source of truth because preferences must follow the user across
machines. Local storage covers only ephemeral state (last tab) and principals that can't
write prefs.

### 2.4 Resolution rules (`stores/dashboards.ts`, new Pinia store)

The store holds, per project: `list` (Dashboard[]), `projectDefault`, `projectTabs`,
`userPrefs`, `canShare` (SharedWrite). Getters:

- **tabs** = `user.tabs ?? project.dashboard_tabs ?? [project boards by position, then
  the caller's personal boards by position]`, filtered to visible ids. Default is first.
- **defaultId** = `user.default ?? project.default_dashboard ?? tabs[0] ?? null`.
- **landing** (shell `''` child) = `last-viewed (local) if visible`? **No.** The landing
  is always `defaultId`. "Default" has to mean what it says. Last-viewed is used only to
  restore the tab when coming *back* from another section within the same session
  (sessionStorage), so Dashboards → Test runs → Dashboards returns you to where you were.
- `defaultId === null` → the shell shows the template-picker empty state (today's
  `.empty` block, moved into `DashboardsManage`'s empty mode and reused).

The store replaces the scattered `api()` calls in `DashboardsView`, `DashboardBoardView`
and `ProjectHomeRedirect` (there's no dashboards store today).

### 2.5 Project vs personal scoping (the "cannot define project dashboards" fix)

**+ New dashboard** opens an inline popover (not a modal) with three fields:

1. **Name**.
2. **Start from**: Blank · each template (`/dashboards/templates`) · Copy of the current board.
3. **Visible to**: `Only me` (personal) / `Everyone in <project>` (project). The project
   option is disabled for non-maintainers, with the hint "Project dashboards are curated by
   maintainers. Create it as yours, then ask a maintainer to publish it." The default
   choice is **project** when the caller is a maintainer and the project has no project
   boards yet; otherwise personal.

On create: POST with the chosen `scope`, auto-pin it to the caller's tabs, navigate to
`board-edit`.

Moving between scopes, from the context menu and the edit-mode settings panel:
**Publish to project** (personal → project, maintainers; a PUT with `scope: 'project'`.
The API already gates on `SharedWrite`) and **Make a personal copy** (project → POST a
copy, personal). Editing a project board as a non-maintainer: the Edit button becomes
"Edit a copy", which forks a personal copy and opens edit on it. This is the
"Editor saves personal, not project" spec scenario, now made visible.

The **scope mark** in the board header replaces the `scope-chip` text with an icon plus
label ("Shared with project" / "Only you"), muted, no status hue.

## 3. Edit mode

### 3.1 Grid: 24 columns × 40px rows (doc v2)

The 12-column, 72px grid is too coarse. A KPI tile is 3×2 = 144px tall, and widths jump
by 8.3% of the viewport. **v2 = 24 columns, row height 40px, gap 12px.** That's twice the
horizontal resolution and finer vertical snap, while keeping familiar proportions.
Migration is lossless: v1 → v2 maps `x*2, w*2`, and `y, h` → `round(y*72/40),
max(2, round(h*72/40))` with collision compaction.

- Client: `lib/dashboardLayout.ts` `migrateDoc(doc)` runs on load, and edit mode saves v2.
- Server (`internal/query/dashboards.go` validation and normalization): accept
  `version: 2` with `x∈[0,24)`, `w∈[1,24]`, `x+w≤24`. v1 docs stay valid and get
  normalized to v2 at read, so old docs and templates keep working. Templates move to v2.
- Runtime (`DashboardRuntime.vue` `gridStyle`): `repeat(24, minmax(0,1fr))`,
  `grid-auto-rows: 40px`, gap 12.
- Minimum sizes per type (also enforced via GridItem `min-w`/`min-h`): kpi 4×2,
  verdict-pie 6×6, every chart 8×5.

### 3.2 A visible grid

In edit mode, `.gridwrap` paints the snap lattice behind the items:

```css
.gridwrap.editing {
  /* --col-w, --gap, --row-h are set from a ResizeObserver over the
     GridLayout's measured colWidth (gap 12, row 40) */
  background-image:
    repeating-linear-gradient(to right,
      var(--tor-grid-lane) 0 var(--col-w),
      transparent var(--col-w) calc(var(--col-w) + var(--gap))),
    repeating-linear-gradient(to bottom,
      transparent 0 var(--row-h),
      var(--tor-grid-line) var(--row-h) calc(var(--row-h) + 1px),
      transparent calc(var(--row-h) + 1px) calc(var(--row-h) + var(--gap)));
  background-position: 0 0;
  border-radius: var(--tor-radius-pane);
  outline: 1px dashed var(--color-border-default); outline-offset: 6px;
}
```

New tokens (`tokens.css`, both themes, documented in DESIGN.md):

| Token | Light | Dark |
|---|---|---|
| `--tor-grid-lane` | `color-mix(in oklab, var(--color-text-primary) 4%, transparent)` | `… 6% …` |
| `--tor-grid-line` | `var(--color-border-subtle)` | `var(--color-border-subtle)` |
| `--tor-grid-target-bg` | `var(--color-accent-bg-subtle)` | same |
| `--tor-grid-target-border` | `var(--color-accent-border)` | same |

The lattice fades in over `--tor-motion-base` (opacity on a `::before` layer, never
layout properties) when entering edit, so the board visibly "unlocks". The grid always
extends 6 empty rows past the last widget, so there's always room to drop below.

### 3.3 Drag and resize affordances

- **Edit-mode widget chrome** is always visible in edit mode, not hover-only. It's a 32px
  header bar (`--tor-control-h`) with a grip icon (Lucide `grip-vertical`, 16px,
  `--color-text-muted`), the title, and on the right: Configure (`settings-2`),
  Duplicate (`copy`), Remove (`trash-2`, failed-text on hover). The whole bar is the
  drag handle (`drag-allow-from=".edit-bar"`), with `cursor: grab` and `grabbing` while
  dragging. The body is click-to-select, which opens the config panel.
- **Resize:** use grid-layout-plus `resizeOption` (it's passed to interact.js) to enable
  **right, bottom, and bottom-right** edges. The corner gets a visible 12px diagonal grip
  (two 1.5px strokes, `--color-text-muted` at 70%, 100% plus `--color-intent-primary-text`
  on hover) with a 20×20 hit area. Edge handles are 6px hit strips with `col-resize` and
  `row-resize` cursors and a 2px accent line on hover. Spike task: confirm grid-layout-plus
  1.1 honors edge config through `resizeOption`. If it doesn't, ship corner-only plus
  keyboard resize.
- **During a gesture:**
  - The moving item lifts: `--tor-shadow-overlay`, `opacity: .92`, and z above the others.
  - **Placeholder / drop target** (`:deep(.vgl-item--placeholder)`): fill
    `--tor-grid-target-bg`, `1.5px dashed --tor-grid-target-border`, `--tor-radius-card`,
    no default red/blue.
  - A **size badge** in the placeholder's top-right shows `8 × 5` (`--tor-font-mono`,
    `--tor-text-xs`, overlay bg), so you can read the snap.
  - Neighbors reflow with a `transform` transition of 200ms `--tor-ease-out` (CSS
    transforms are already on). Reduced motion falls back to 0ms through the tokens.
- **Selection:** a 2px `--color-focus-ring` outline (it exists today) plus `aria-selected`.
- **Keyboard (a11y law):** Tab to a widget, then arrows move it one cell, Shift+arrows
  resize one cell, Delete removes it (with an Undo toast), and Enter opens config. Moves
  are announced through a live region ("Nightly trend moved to column 9, row 4").
- **Undo:** Ctrl/Cmd+Z and Shift+Z over a draft-history stack of layout and config ops
  (cap 50). Ctrl/Cmd+S saves, Esc deselects. Esc never discards the draft.

### 3.4 Add and edit flow (keep the builder surface; improvements named)

The current builder layout stays: toolbar, grid, and a right-hand config panel.

Toolbar, which becomes a sticky **edit bar** replacing the tab strip's right cluster while
in `board-edit`:

`Editing "Nightly"` · `● Unsaved changes` (when dirty) · `+ Add widget` ·
`Dashboard settings` · spacer · `Cancel` · `Save` (primary)

**+ Add widget** opens a popover list. Each row has a type icon, label, and the hint from
`WIDGET_TYPES`. It's a list, not an identical card grid. Selecting a type:

1. inserts it at the **first free slot** large enough for the type's default size
   (`dashboardLayout.ts firstFit`), not always at the bottom like today's `y: maxRow`;
2. selects it, opens config, and scrolls it into view;
3. plays a one-shot 320ms accent outline pulse, so it's clear where it landed.

Drag-from-palette onto the grid is a stretch goal (grid-layout-plus external drop is
fiddly), so it's out of the first cut.

Config panel (split into `components/dashboards/WidgetConfigPanel.vue`):

- **Filter:** replace the raw RSQL `<input>` with the shared chip builder
  (`components/FilterBuilder.vue`, the same component as the topbar). Raw RSQL stays
  reachable through its text mode. Show a read-only "Also filtered by: branch == main"
  line listing the dashboard's pinned filters (§4), so authors see the composition.
- **Group by:** an `NSelect` fed by registry keys plus `label.<kind>` from the
  label-kinds API, instead of free text.
- **Display** (new section, stored as `widget.display`, v2): x-axis labels
  (`Auto` / `Horizontal` / `Angled 45°` / `Vertical`), run label (`Auto` / `Title` /
  `Date` / `Title + date`), legend (`Auto` / `Show` / `Hide`).
- **Preview:** the widget re-fetches on config change (debounced 400ms) in place on the
  grid. That's already the model; keep it.
- The hint copy "The server validates the whole document…" goes away. A 400 on save
  instead highlights the named widget and field inline.

**Dashboard settings** (the panel's mode when no widget is selected, opened from the
toolbar): name, visibility (scope, §2.5), pinned filters and quick filters (§4),
auto-refresh default, "Set as project default" (maintainers), and Delete (with an inline
confirm row).

Builder split: `DashboardBuilder.vue` (495 lines) becomes `DashboardGridEditor.vue`
(GridLayout plus edit chrome), `WidgetConfigPanel.vue`, `DashboardSettingsPanel.vue`,
`WidgetPalette.vue`. The draft and undo state move to a composable
(`composables/useDashboardDraft.ts`).

## 4. Filters (recommended: both, layered)

The user's "either a menu to select, or fixed for a dashboard" maps to three layers that
compose with AND, in this order:

```
standing-filter boundary (server, unchanged)  AND
pinned dashboard filter   (author-fixed, doc.filters.pinned)  AND
quick filters             (author-declared menus, viewer picks values)  AND
ad-hoc filter             (viewer-built, URL ?filter=)  AND
time range                (dashboard-wide, overrides widget window start)  AND
widget filter             (widget.query.filters)
```

### 4.1 The filter bar (`components/dashboards/DashboardFilterBar.vue`)

It's one row directly under the tabs, 40px tall, and it disappears entirely when a board
declares nothing and nothing ad-hoc is applied (it collapses to a single `+ Filter`
control).

```
🔒 branch == main   Platform: [im910 ▾]   Env: [All ▾]   [+ Filter]   Last 30 days ▾   Reset
```

- **Pinned chips** (`doc.filters.pinned`, RSQL) render with a lock glyph in muted style.
  They aren't removable in view mode. The tooltip reads "Fixed by the dashboard author".
- **Quick filters** (`doc.filters.vars: [{ key: 'label.platform', label: 'Platform',
  default?: string, multi?: boolean }]`, ≤ 6) render as dropdown chips. Values come from
  the existing facets query, scoped by the pinned filter. Selections live in the URL
  (`?v.platform=im910`), so a filtered board is shareable.
- **+ Filter** opens the shared `FilterBuilder` popover in ad-hoc mode (`?filter=`).
  In edit mode, the ad-hoc filter offers **Pin to dashboard**, which promotes it into
  `doc.filters.pinned`.
- **Time range** (`doc.filters.time`, default `null` = each widget's own window):
  Last 24h / 7d / 30d / 90d / All / Custom. URL `?from=&to=`. It maps to the widget
  window `start_from`/`start_to` that already exist in `WidgetWindow`.
- **Reset** appears only when the viewer has deviated from the board's defaults.

### 4.2 How widgets react

- Composition happens **client-side** into each request's `query.filters`
  (`lib/dashboardFilters.ts composeFilters(...)` → `(a);(b);(c)` RSQL AND). That needs no
  new server surface: the server already ANDs the boundary on top, and a widget filter
  can't widen it (spec "Widget filter cannot widen the boundary"). Malformed composition
  produces a per-widget 400 error slot, never a blank board.
- On any filter change, the batch re-fetches (≤16 per request, chunked, as today). Each
  widget keeps its last data, dims to `opacity: .6`, and shows a 2px top progress hairline
  in `--color-intent-primary-bg`, instead of replacing the content with "loading…". That
  keeps the layout stable and shows that state changed. Stale responses are dropped by a
  request sequence id.
- `results`/label-kind widgets receive the same testRun-grammar filter: it selects the
  runs whose results they aggregate. That's the existing semantics.
- **Per-widget opt-out** (`widget.query.ignoreDashboardFilters?: ('vars'|'adhoc'|'time')[]`):
  for example a "Last 90 days trend" that should ignore the time picker. The widget then
  shows a small "ignores time range" mark in its header so nothing is silent. Pinned
  filters can't be opted out of, since they define what the board is.

Server delta: doc v2 validation accepts `filters` (pinned RSQL parses at save, vars ≤6
with known key shapes, time enum or range) and `widget.display` /
`ignoreDashboardFilters`.

## 5. Fullscreen, standalone, and embedding

### 5.1 Fullscreen board (same origin, logged in): slice D, no new auth

- **URL:** `/projects/:p/dashboards/:id?nav=0`. This reuses the report's derived-bare
  pattern. `App.vue` `embedMode` gets `|| (route.name === 'board' && route.query.nav === '0')`.
- **Layout:** no sidenav or topbar. A slim 40px header holds the board name, the active
  filter summary (read-only chips, so management sees what they're looking at), a "last
  updated 12:04" stamp with a live dot when auto-refresh is on, and on the right Exit
  (back to `nav` on) and Browser fullscreen (`requestFullscreen()`). The header
  auto-hides after 3s of no pointer movement in TV mode.
- **TV / kiosk:** `?nav=0&tv=1&refresh=60`.
  - `tv=1` sets `--tor-dash-scale: 1.25` on the board root. Widget text, KPI values, and
    ECharts `fontSize` multiply by it, for across-the-room reading.
  - It also hides all interactive affordances (no context menus).
  - `refresh` (seconds, min 30) drives auto-refresh. Separately, the live SSE store
    (`stores/live.ts`) triggers a refresh when a testrun in the project finishes, so
    boards update when data changes, not only on a timer.
- The **⟳ refresh control** in the tab strip (Off / 30s / 1m / 5m / On run finish) is
  available in normal view too. The doc's `refresh` is the default; the URL overrides it.

### 5.2 Single widget

- **Focus in place:** the widget `⋯` menu → View larger opens
  `/projects/:p/dashboards/:id?focus=<wid>`, which renders that widget across the full
  board area with the filter bar still active. Esc or Back returns. This is a route
  state, not a modal (ban).
- **Standalone or embed:** `/projects/:p/dashboards/:id/widgets/:wid` (`board-widget`,
  `meta.bare: true`). It renders the widget only, edge to edge, plus an optional title
  (`?title=0` hides it). It inherits the URL filter params (`v.*`, `filter`, `from/to`,
  `refresh`) and the theme from `?theme=light|dark` (the default is to follow the viewer).
  The widget menu's **Copy embed code** builds
  `<iframe src="…/widgets/<wid>?nav=0" width="600" height="320" frameborder="0"></iframe>`.

### 5.3 What security allows (and what it doesn't, yet)

Today: CSP `frame-ancestors 'self'` (`internal/server/routes_ui.go:162`) and
cookie-session or PAT auth.

- **Same-origin embeds work with no change**, for example a Testorama plugin UI or an
  internal page served by the same host. The user's session cookie authenticates, and all
  visibility and standing filters apply as the viewer.
- **Cross-origin embeds** (Confluence, a wiki, a TV browser with no login) are blocked
  twice: by `frame-ancestors 'self'`, and because third-party iframes don't send
  SameSite cookies. We do **not** relax SameSite or put PATs in URLs. Instead, a later
  slice (§7 slice E) adds **dashboard share links**, which are security-critical
  (rule 4: adversarial tests, a separate fresh-context review):
  - **Table** `dashboard_shares` (migration in `internal/db/migrations/`):
    `id, project_id, dashboard_id, widget_id NULL, created_by, secret_hash, expires_at
    NOT NULL (≤ 365d), revoked_at, last_used_at, created_at`.
  - **URL** `/s/<shareId>#k=<secret>`. The secret lives in the **fragment**, so it never
    reaches server logs, proxies, or `Referer`. The SPA sends
    `Authorization: Share <shareId>.<secret>`. The secret is hashed at rest (the PAT
    pattern), compared in constant time, and shown once at mint.
  - **Principal** kind `share`: read-only and bound to one dashboard (or one widget). The
    data endpoint `GET /api/v1/shares/{id}/data` **evaluates the stored doc server-side,
    and client-supplied queries are ignored**. Otherwise a share token becomes an
    arbitrary query oracle. Only declared quick-filter values (`v.*`, validated against
    the var's key) and the time-range enum are accepted as parameters. There is no free
    RSQL.
  - **Boundary:** each request evaluates as the **creator's current** standing filter and
    visibility. If the creator loses access or is deleted, the share dies. It can never
    see more than its creator.
  - **Mint and revoke:** project boards require `project-settings:write`; personal boards
    the owner. Behind an org setting `sharing.links` (default **off**). Audited
    (`share.create` / `share.revoke` / `share.use`), rate-limited per share, and listed
    under Dashboard settings → Sharing and the admin settings.
  - **Framing:** a config key `server.embed.frame_ancestors: []` (an origin allowlist,
    default empty) is applied **only** to the `/s/*` SPA shell response. Every other route
    keeps `frame-ancestors 'self'`.
  - **Adversarial tests:** a token reused against another dashboard or project gets 403;
    a widget share requesting other widgets gets 403; forged `query` bodies are ignored;
    an expired or revoked token gets 401; a creator who is demoted means the share narrows
    or dies; a secret placed in the query string instead of the fragment is refused; CSP
    on non-`/s/` routes is unchanged; a timing-safe compare; the secret never appears in
    audit or logs.

## 6. Theme and type

DESIGN.md token changes ride this change. Sequencing: DESIGN.md is owned by the
fonts/binary-diet lane until binary-diet-1 lands (§7).

### 6.1 Dark-theme text contrast (`web/src/styles/brand.css`, `:root[data-theme='dark']`)

Measured WCAG 2.x contrast against the dark surface ramp
(canvas `#0e1414` / primary `#141b1b` / raised `#1b2424` / overlay `#212c2c`):

| Token | Now | Ratios now | **New** | Ratios new |
|---|---|---|---|---|
| `--color-text-primary` | `#e8eeed` | 15.8 / 14.9 / 13.5 / 12.2 | unchanged | — |
| `--color-text-secondary` | `#aab4b3` | 8.8 / 8.2 / 7.5 / 6.8 | **`#b8c2c1`** | 10.2 / 9.6 / 8.7 / 7.9 |
| `--color-text-muted` | `#7c8887` | 5.1 / 4.8 / 4.3 ✗ / 3.9 ✗ | **`#94a09f`** | 6.9 / 6.5 / 5.9 / 5.3 |

That makes muted AA on every surface, including menus and cards where it fails today.
Hue stays teal-tinted (~190°), and the step ordering primary > secondary > muted is
preserved (12.2 > 7.9 > 5.3 on the worst surface).

- **Synced copy:** `internal/reports/assets/brand.css` carries the same binding (the
  "SYNCED COPY" section) and must change in the same commit, so the embedded viewer's dark
  muted text gets the same AA fix. This is a lightness-only change, so it's recorded under
  DESIGN.md "measured deviations".
- **Light theme:** unchanged. It already passes, per the add-web-brand review numbers.

### 6.2 Charts read the theme (the main "too dark" fix)

In `lib/echartsCore.ts`, add `chartChrome(scheme)`. It reads the **resolved** CSS vars via
`getComputedStyle(document.documentElement)`, because canvas can't resolve `var()`:

```ts
{
  textStyle: { fontFamily, fontSize: 13 * scale, color: textSecondary },
  legend:   { textStyle: { color: textSecondary }, inactiveColor: borderStrong },
  categoryAxis/valueAxis/timeAxis: {
    axisLabel: { color: textSecondary },        // dark 9.6:1, light ≥ 7:1
    axisLine:  { lineStyle: { color: borderDefault } },
    axisTick:  { lineStyle: { color: borderDefault } },
    splitLine: { lineStyle: { color: borderSubtle } },
    nameTextStyle: { color: textMuted },
  },
  tooltip: { backgroundColor: bgOverlay, borderColor: borderDefault,
             textStyle: { color: textPrimary }, extraCssText: '' /* richText mode stays */ },
  axisPointer: { shadowStyle: { color: accentBgSubtle } },
}
```

Register it as two ECharts themes (`echarts.registerTheme('tor-light' | 'tor-dark', …)`)
and pass `:theme` to every `VChart` (`WidgetRenderer`, `MetricPlot`, `RunOverviewView`,
`MetricSparkline`), keyed on `useTheme().resolved`. vue-echarts re-inits on a theme
change, which fixes the "charts don't recolor on a theme flip" bug. `statusColor()` in
`dashboardCharts.ts` must read `resolved` reactively too: pass the scheme into the
builders instead of reading `dataset.theme`. Re-registering themes on the flip covers the
case where tokens change at runtime.

### 6.3 Type scale bump (`web/src/styles/tokens.css`, plus a sweep)

| Token | Now | **New** | Use |
|---|---|---|---|
| `--tor-text-2xs` | — | **12px** | new floor: dense meta only (badges, axis-like captions). Nothing below 12. |
| `--tor-text-xs` | 12 | **13px** | labels, hints, chips |
| `--tor-text-sm` | 13 | **14px** | table cells, secondary UI |
| `--tor-text-base` | 14 | **15px** | UI body |
| `--tor-text-md` | 15 | **16px** | emphasized body, panel titles |
| `--tor-text-lg` | — | **19px** | section titles (h2) |
| `--tor-text-xl` | — | **24px** | page titles (today hard-coded `24px` in views) |
| `--tor-text-kpi` | — | **34px** | KPI tiles (today `30px`) |

Ratios: 13→15 is 1.15, 15→19 is 1.27, 19→24 is 1.26. That's ≥ 1.25 between the major
steps, per the DESIGN.md law; the minor steps in between are fine for product density.

- **Line heights:** UI body 1.45, tables 1.35.
- **Row height:** `--tor-row-height` 32 → **34px** (14px cells need the air);
  `--tor-control-h` stays 32.
- **Naive UI overrides** (`App.vue` `overrides.common`): `fontSize '15px'`,
  `fontSizeSmall '14px'`, `fontSizeMini '13px'`.
- **ECharts:** base `fontSize 13` (it was the default 12), via `chartChrome`.
- **The sweep:** the 239 hard-coded `font-size: Npx` declarations move to tokens
  (10px/11px → `--tor-text-2xs`, 12 → `-xs`, 13 → `-sm`, 14 → `-base`, 15/16 → `-md`,
  18–20 → `-lg`, 24 → `-xl`). Add a lint (an extension of the existing token lint) that
  bans raw `font-size: \d+px` in `web/src/**/*.vue|css`, with an allowlist for the pinned
  block below.

**Allure parity guard.** Our composed report surfaces (25 components under
`web/src/components/report/` read `--tor-text-*`) are matched to the AWESOME oracle's type
sizes. Bumping them would break parity, which is user law. So the report roots
(`TestRunReportView`, `ReportExternalView`, `TestRunCompareView`, `CompareResultsView`)
carry a class `.tor-type-v1`:

```css
.tor-type-v1 { --tor-text-2xs: 11px; --tor-text-xs: 12px; --tor-text-sm: 13px;
               --tor-text-base: 14px; --tor-text-md: 15px; --tor-row-height: 32px; }
```

That pins them to today's scale. Whether the report should follow the bump is a separate
parity decision, made only with an ours-vs-awesome screenshot pair. It's out of scope
here. The embedded vendored viewer isn't affected (tokens.css isn't injected; only
brand.css is).

### 6.4 Axis labels: angled, vertical, and dates (`lib/dashboardCharts.ts`)

Builders take a context `{ scheme, widthPx, display }`. `WidgetRenderer` measures its body
width with a ResizeObserver and passes it in, so builders stay pure and testable.

`categoryAxisLabel(labels, widthPx, mode)`:

- `mode = display.xLabels ?? 'auto'`.
- `auto`: estimate `need = n × (maxLabelChars × 7px + 8)`.
  - `need ≤ widthPx` → `rotate: 0`;
  - `need ≤ 2.2 × widthPx` → `rotate: 45` (**angled**, the default escalation);
  - otherwise `rotate: 90` (**vertical**).
- Every rotation sets `{ width: 120, overflow: 'truncate', hideOverlap: true,
  interval: 'auto' }`. The full label is always in the tooltip.
- The `grid.containLabel: true` that already exists reserves the space.

Run labels: `runLabels(points, display.runLabel ?? 'auto')`:

- `title` / `date` / `title+date`. `title+date` renders two lines,
  `'{t|Nightly #812}\n{d|Nov 7}'`, using ECharts `rich` styles (`d`: `--color-text-muted`,
  `fontSize` −1). That's canvas text, so there's no HTML sink.
- `auto` = `title+date` when titles exist and the window spans more than one day;
  `date` when titles are missing or all identical; `title` otherwise.
- Date format: `Intl.DateTimeFormat(undefined, { month: 'short', day: 'numeric' })`, plus
  `HH:mm` when two points share a day.

Apply this to `verdictTrendOption`, `qualityStackOption`, and `countsBarOption`.
`metricLineOption` keeps its time axis, but its labels get `chartChrome` coloring and
`hideOverlap`.

### 6.5 Softer hover dimming

One shared constant in `echartsCore.ts`:

```ts
export const SERIES_EMPHASIS = {
  emphasis: { focus: 'series', blurScope: 'coordinateSystem' },
  blur: { itemStyle: { opacity: 0.55 }, lineStyle: { opacity: 0.5 },
          areaStyle: { opacity: 0.3 }, label: { opacity: 0.7 } },
} as const
```

- Bars use **0.55** (it was effectively 0.1), so non-highlighted columns stay readable
  while the focused series still stands out. That's the user's "don't dim them so much".
- Spread it into every bar and line series (`verdictTrendOption`, `qualityStackOption`
  which has none today, `countsBarOption`, `metricLineOption`) and into `MetricPlot`.
- Pie: `emphasis: { scale: true, scaleSize: 4 }`, with blur 0.55 likewise.
- The axis `shadow` pointer uses `--color-accent-bg-subtle` (via `chartChrome`), so the
  hovered column band reads as a soft highlight, not a gray slab.

## 7. Sequencing

Zones are disjoint per rule 3. One owner at a time for `routes.ts`, `App.vue`,
`tokens.css`, `brand.css`, `DESIGN.md`, and `web/package.json`.

**Slice A: quick wins (no structural change, ships first).**

1. Theme and charts: `brand.css` dark text plus the synced `internal/reports/assets/brand.css`;
   `echartsCore.ts` `chartChrome` + themes + `SERIES_EMPHASIS`; `dashboardCharts.ts`
   rotation, run labels, emphasis, reactive scheme; VChart `:theme` in all 4 mounts.
2. Type: `tokens.css` scale and pinned `.tor-type-v1` on report roots; the Naive overrides;
   the hard-coded font-size sweep and the lint. This is the largest diff, mechanical.
3. Nav: `nav.ts`, `routes.ts` (`/` → AppLanding), `App.vue` switcher footer, and the
   `switchProject` target.
4. Project dashboards: the scope chooser and blank create in today's `DashboardsView`
   (the §2.5 popover, without tabs yet).
5. Edit visibility on the current 12-col grid: always-on edit bar, visible resize grip,
   lattice background, placeholder styling, size badge.

**Slice B: IA.** The `stores/dashboards.ts` store; `DashboardsShell` plus nested routes
(`board`, `board-edit`, `dashboards-manage`); `DashboardTabs` with More, context menu, and
reorder; prefs (`dashboards` user key, `dashboard_tabs` project key, plus server shape
validation in `internal/query/settings.go`); resolution rules; Publish / Personal copy /
Edit a copy.

**Slice C: doc v2 and flexibility.** 24×40 grid plus migration (client
`dashboardLayout.ts`, server `dashboards.go` validation/normalization, templates to v2);
the filter layers (`DashboardFilterBar`, `dashboardFilters.ts`, doc `filters`, per-widget
opt-out); `WidgetConfigPanel` upgrade (FilterBuilder reuse, group-by select, Display
section); keyboard move/resize; undo; first-fit placement; builder split.

**Slice D: fullscreen and same-origin embed.** `?nav=0`, TV mode, auto-refresh plus
SSE-triggered refresh, `?focus=`, `board-widget` bare route, Copy embed code. No new auth.

**Slice E: share links (security-critical, separate review).** §5.3 in full: migration,
`share` principal, server-evaluated data endpoint, fragment secrets, `frame_ancestors`
config scoped to `/s/*`, the org toggle, audit, and the adversarial suite.

Each slice ships its docs (rule 6): `docs/how-to/build-a-dashboard.md` (create,
project vs personal, edit, filters), `docs/how-to/share-a-dashboard.md` (slice D/E), nav
entries in `docs/zensical.toml`, and spec deltas under
`openspec/changes/add-dashboard-refactoring/specs/dashboards/spec.md` (scope chooser,
defaults/tabs resolution, doc v2 + filters composition, fullscreen/embed, shares) plus a
`web-ui`/nav delta for the landing change.

### Risks and laws

- **Allure parity:** report surfaces are pinned with `.tor-type-v1`. Chart chrome only
  touches our own ECharts mounts (`RunOverviewView` is ours and not an awesome-parity
  surface; verify with a screenshot pair anyway). The embedded viewer only gets the
  dark-muted AA lift through the synced brand.css; re-capture one dark screenshot pair as
  evidence.
- **The type sweep touches ~100 files:** the risk is layout overflow in dense tables and
  toolbars. Gate it with a screenshot pass of every top-level route, both themes, at
  1280 and 1920 widths (vision review per the DESIGN.md process).
- **Doc v2 migration:** v1 docs must round-trip (golden test: v1 → v2 → render geometry
  within ±1 row). The server keeps accepting v1 forever (alpha, but cheap).
- **grid-layout-plus edge handles** are unverified, hence the spike in slice A. The
  fallback is corner plus keyboard.
- **Client-side filter composition** depends on RSQL `;` AND semantics and on the server's
  boundary AND (already spec'd). Add a test: a composed filter can't widen the boundary
  (it extends the existing scenario).
- **Share links** are the only new attack surface. They're isolated to slice E, off by
  default, and must pass the adversarial list above before merge.
- **Impeccable laws:**
  - No modals: create, add widget, and More are popovers; delete is an inline confirm;
    focus is a route.
  - No side stripes: tabs use a full underline.
  - No identical card grids: the widget palette is a list.
  - Status hues for status only: scope marks and grid tokens are neutral or accent.
  - Motion is 120/200/320ms ease-out-quart, transform/opacity only, and reduced motion is
    honored.
  - Every interactive element ships hover, focus, active, and disabled states.
  - No em dashes in UI copy.
- **Vocabulary gate:** use testrun/testcase only in copy and code.
