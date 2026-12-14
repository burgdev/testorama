# Block 0 — Mobile + information-architecture strategy (fable, round 1)

Reviewer: fable (Claude Fable 5.1). Date: 2026-11-13. Evidence read: the
plan (`review-plan.md`), 28 captures from `.review/screens/manifest.json`
(the 390 + 1440 light pairs of every route, plus the dark report pair),
`web/src/App.vue`, `web/src/router/routes.ts`, the template skeleton and
layout CSS of `web/src/views/TestRunReportView.vue`, and the narrow rules
of every view/component that has one (`grep @media` over `web/src`).

The owner's mandate this block answers, verbatim:

> We should also start to make it mobile friendly which sometimes need a
> refeactor of the web ui. Make sure it works well on desktop, it is okay
> if functionality is reduces on mobile, but everything needs to be
> visible.

> keep it simple, but give advanded feature if needed

Reading of the mandate used throughout: **visible** means every piece of
information the desktop shows is reachable on the phone without pinching
or guessing (scroll, tap, expand, or open a sheet are all fine).
**Reduced** means a capability (drag-resize, side-by-side, the visual
filter builder, bulk actions) may be absent or simplified on the phone,
as long as the data it operates on is still shown and the URL still
works. Desktop (1440) never regresses; its before/after pairs are the gate.

---

## 1. Where we are today (what the 390 captures show)

The app is a desktop app that happens not to crash at 390px. There is
one shell breakpoint (`App.vue:1563`, 860px → the 56px mini rail) and six
unrelated inner breakpoints (980, 900, 860, 720, 700, 560 — see §2.1).
Nothing is named, nothing is shared, and the two surfaces that matter
most (the report and the dashboards) are broken at 390:

| Capture | What the 390 capture shows |
|---|---|
| `report-summary-populated-light-mobile.png` | The left pane ends at the status chips (`Total 16 · Failed 2 · Broken 1 · Passed 12`, Skipped cut). **The results tree is not on screen at all.** Below it the right pane's chrome (⤢ ↗) and the Overview donut render in a half-height pane. The pane tabs cut at `Failures · D`. The breadcrumb cuts at `Tes` and the RunSwitcher is off-screen. The `⋮` kebab is half visible. |
| `ag-report-populated-light-mobile.png` | Same stacking; 758 results, no tree. |
| `report-history-…` / `report-retries-…` (both viewports) | Pixel-identical to the summary capture: `?tab=` is not a report parameter (the pane tabs are view state). The history/retries surfaces were not captured. |
| `landing-populated-light-mobile.png` | Four KPI tiles at ~70px: titles collapse to `P · N · F · R`, `92.6%` is clipped to `2.6%`. The board tab reads `Las`. Project crumb `avantgarde-syst…` then the row cuts. |
| `dashboards-populated-light-mobile.png` | Board tab `Tre`; topbar wraps to two rows (identity + theme on row 2); charts are readable but their 24-column grid keeps desktop spans. |
| `testruns-populated-light-mobile.png` | Filter input squeezed to ~190px under the crumbs; the toolbar row is clipped at `Show hidden │` and `No grouping ▾ │` with CSV orphaned on a third row; the table shows only VERDICT and TESTRUN with no sign that five more columns exist (they scroll, `TestRunTable.vue:448`, but nothing says so). |
| `ag-testruns-populated-light-mobile.png` | Same; the triage chip is sliced mid-word (`implicit-batch`). |
| `testcases-populated-light-mobile.png` | `muted only` / `show hidden` spread over two rows; the CASE column clips at the right edge; OWNER / RUNS / FLAKINESS / LAST SEEN invisible with no affordance. |
| `defects-populated-light-mobile.png` | **Works** as a stack (`DefectsView.vue:1352`): list, then Overview. Rows truncate (`Failed: firefox x bo…`), `Muted 0` wraps alone. This is the one two-pane surface with a real narrow rule. |
| `milestones-populated-light-mobile.png` | 7-column table clips at `Ope`; no scroll affordance. |
| `space-populated-light-mobile.png` | Layout fine, but the seeded space shows **"No projects in this space"** at both viewports although `demo` and `avantgarde-…` live under `/spaces/testing/…` (evidence or product bug — handed to 1b, B0-18). |
| `settings-…` / `storage-…` (both viewports) | **404 "Nothing at this address"**: the sweep used `/spaces/testing/projects/demo/settings` and `…/storage` (`scripts/screenshot-sweep.mjs:30-31`); the real routes are `/settings?project=` and `/storage` (`routes.ts:364,367`). Not reviewed. |
| `login-populated-light-mobile.png` | Fine: centered card, no shell. |
| Every shell capture | The 56px mini rail stays and eats 14% of 390; the topbar grows to two rows (crumbs; then filter + identity + theme); the crumb trail `Projects / [project ▾] / Tes…` overflows because `.crumbs { flex: none }` (`App.vue:1297`) never shrinks. |

The parity oracle does not help here: the vendored Awesome report has a
single `min-width: 1024px` rule (its overview grid) and
`@allurereport/web-components` a single 768px rule (a trigger min-width).
Allure Awesome is desktop-only. **Mobile is Testorama's own law**; the
components stay reused (the tree rows, status chips, counters, code
viewer are all width-agnostic), only the layout is ours.

---

## 2. THE MOBILE LAW (what every later block reviews against)

### 2.1 Breakpoints — three tiers, two lines, one source

| Tier | Width | Meaning | Today's equivalent |
|---|---|---|---|
| **compact** | ≤ 640px | phones, portrait. One column, one pane at a time, drawer nav. | none |
| **narrow** | 641–1023px | tablets, half-screen laptops. Mini rail, stacked or scroll-faded panes. | the 860/900/980 pile |
| **wide** | ≥ 1024px | the desktop the product is built for. Unchanged. | everything |

Rules:

1. **One source.** `web/src/lib/viewport.ts` exports the two numbers
   (`COMPACT_MAX = 640`, `NARROW_MAX = 1023`) and a `useViewport()`
   composable (`matchMedia`, guarded like `App.vue:497`) returning
   `{ compact, narrow, wide }`. CSS cannot read custom properties inside
   `@media`, so the CSS literals are allowed **only** as
   `(max-width: 640px)` and `(max-width: 1023px)`; the token lint
   (already in `just check`) fails any other `max-width:` value under
   `web/src`. The existing 980/900/860/720/700/560 rules migrate to the
   nearest tier (980/900/860 → 1023; 720/700/560 → 640).
2. **The rail line moves from 860 to 1023** so the shell and the panes
   change posture on the same line (today the rail goes mini at 860 while
   the report and defects stack at 980 — a 120px band where a mini rail
   hosts two half-panes). Owner decision D2 (§6): this touches 861–1023
   only; 1440 is untouched.
3. **Height is not a breakpoint.** Per-pane scrolling stays; no rule keys
   on `max-height`.
4. **Pointer, not width, decides touch affordances**:
   `@media (hover: none)` hides hover-only reveals and enlarges hit areas
   (§2.6). A 1024px tablet still gets touch targets.

### 2.2 The nav model on mobile

Desktop (wide): unchanged — the 220px rail, the mini pref, the topbar.

Narrow: the 56px mini rail (exists). The collapse toggle stays hidden
(exists). Nothing else changes.

**Compact: the rail leaves the grid and becomes a drawer.**

- The shell grid is one column; the topbar's first control is a `☰`
  button (`aria-label="Open navigation"`, `aria-expanded`), which opens
  the **same** `<nav class="sidenav">` as an `NDrawer` from the left
  (Naive is already the modal/overlay system; no new dependency). Same
  items, same badges, the space selector, Storage/Settings, the build
  info — one rail law, three triggers (expanded / mini / drawer).
- Drawer closes on route change, on backdrop tap, on Escape; focus
  returns to `☰`. The drawer is **not** URL state (no history entry).
- The brand mark stays visible in the topbar at compact as the link to
  `/projects` (today the brand lives only in the rail).
- Why not a bottom tab bar: the product has five main sections plus
  Storage, Settings, info and a space selector; a tab bar would split
  the nav into two places and invent a second component. The drawer
  reuses everything and keeps the mental model identical. Owner
  decision D1 records the alternative.

**The topbar at compact is two deliberate rows, not an accidental wrap:**

- Row 1: `☰` · brand mark · breadcrumb (compressed) · identity · theme.
- Row 2 (only on `meta.filterable` routes and the report): the global
  filter as a full-width block (`.torf.block` already exists,
  `TorFilter.vue:1692`).
- **Breadcrumb compression at compact**: `Projects /` root and the
  section leaf are dropped (the drawer and the page title carry them);
  what remains is the thing you can *change* on this page — the project
  select, or on a board the dashboard select, or on the report the
  RunSwitcher. `.crumbs` must be `min-width: 0; flex: 1 1 auto` so it
  shrinks before the identity cluster wraps (`App.vue:1291-1297`).

### 2.3 The four layout patterns (and when each applies)

Every surface is assigned exactly one pattern per tier in §2.4.

| Pattern | What it is | Use when |
|---|---|---|
| **stack** | Columns become rows, in reading order; every row keeps full width. | Overview grids, settings layouts, KPI tiles, forms. The default. |
| **sheet** | The master list is the page; selecting pushes the detail as a full-screen `NDrawer` (placement `right`, width 100%) with a header `← Back · title · actions`. Closing is the browser Back. | Master-detail surfaces: the report, defects, compare, the case detail's run list. |
| **scroll-fade** | The element scrolls horizontally with edge fades (the `useScrollFades` pattern already on the report's pane tabs, `TestRunReportView.vue:3447-3463`). | Tab strips, chip rows, wide tables at *narrow*, matrix tables. |
| **reduced** | A capability is simplified or absent at compact; the data stays. The spot where it was shows what replaced it (a chip, a menu, a link to the wide view). | Drag/resize, dual compare, the visual filter builder, bulk selection. |

Two laws across all four:

- **URL law is unchanged.** The sheet is open exactly when the URL says a
  result/defect is selected (`#hash` on the report, `/defects/:id`); the
  existing push-on-open / replace-on-step rule means hardware Back
  closes the sheet with zero new state. No surface forks its URL grammar
  for mobile.
- **No hidden data.** `display: none` on a data cell or value is
  forbidden at any tier (today: `SpaceView.vue:407-410` hides pass rate
  and run count at 720). Move it to a second line, a chip, or the sheet.
  Hiding *chrome* (a divider, a duplicate control, the collapse toggle)
  is fine.

### 2.4 Per-surface law

Columns: surface · files · **compact (≤640)** · **narrow (641–1023)** ·
what reduces · what must stay visible.

| Surface | Files | Compact | Narrow | Reduces at compact | Must stay visible |
|---|---|---|---|---|---|
| **Shell** | `App.vue`, `components/nav/*` | drawer nav; 2-row topbar; crumb compression | mini rail (exists) | the expanded-rail pref, the `Projects /` crumb root, the section leaf | brand link, every nav item + badge, space selector, identity, theme, the project select, the run/dashboard switcher where in scope |
| **Landing `/`, `/projects`** | `AppLanding.vue`, `DashboardView.vue` | stack (project cards 1-up) | stack 2-up | nothing | every project card with its health + recent runs |
| **Space landing** | `SpaceView.vue` | stack; the member row is 2 lines (name + verdict / rate + runs) | as today (720 rule → 640) | nothing | pass rate and run count (today hidden, B0-17) |
| **Dashboards shell + board** | `DashboardsShell.vue`, `DashboardTabs.vue`, `DashboardRuntime.vue`, `WidgetRenderer.vue` | tab strip **removed** (the crumb's dashboard select is the switcher); toolbar collapses to `More ▾` + `Edit`; **board grid stacks**: every widget spans the full width, order by `(y, x)`, height `gridPos.h × ROW_H`; KPI-type widgets group 2-up (`minmax(150px,1fr)`); chart x-axis labels thin out | tab strip scroll-fade; grid stays 24-col but widgets narrower than 6 cols promote to 6; tiles 2-up | auto-refresh toggle and fullscreen move into `More`; `Edit` opens the builder **reduced** (settings panel stacked, `DashboardBuilder.vue:466`; drag/resize off; add/remove/reorder by buttons) | every widget, every title (no 1-letter titles), every value unclipped, the `5 widgets · updated` footer, `Shared with project` / `Only you` marks |
| **Board `?nav=0` / `&tv=1`** | `DashboardBoardView.vue` | same stack law | same | n/a | same |
| **Test runs** | `TestRunsView.vue`, `TestRunTable.vue`, `TestRunCard.vue` | **cards** (reuse `TestRunCard`): verdict · title · subtitle · started · duration · counter bar · pass% · triage chip; grouping headers stay; toolbar = saved-filter chip + grouping select + `⋯` menu (Auto, refresh, Show hidden, CSV) | table with scroll-fade + sticky first two columns | sort by column header (cards sort via a `Sort ▾` in `⋯`); CSV stays (it's a download) | every column's data per run, the live `Auto` state, the count, the group headers |
| **Test cases** | `CasesView.vue` | 2-line rows: status + name / owner · runs · flakiness · last seen | table with scroll-fade | column sort → `Sort ▾`; `muted only` / `show hidden` into `⋯` | all five columns' data per case |
| **Case detail / metrics** | `CaseDetailView.vue`, `CaseMetricsView.vue`, `MetricHistoryPanel.vue` | stack (900 rule → 1023 and 640); run list → sheet for a run | stack (exists) | nothing | the collab side, metrics plots (full width) |
| **The report** | `TestRunReportView.vue`, `components/report/*` | **sheet**: the left pane *is* the page (header, pane tabs scroll-fade, summary fold **collapsed by default**, search, quick chips scroll-fade, the tree full-height); a selection pushes the detail sheet whose header is the `rp-rightbar` (back · prev/next · title · ↗ external); the Overview is reached by the `Overview` button and is the sheet too | tree-only pane (the 980 intent, fixed — B0-01) + the same sheet | the resizable split (SplitDivider hidden); the full-size modal (`NModal` → the sheet is already full); `dual` compare → `diff` only | title/status/labels, every pane tab (Summary · Infos · Failures · Defects · Attachments …), every status chip + count, the whole tree with counters, the RunSwitcher, every detail section incl. history, matrix (scroll-fade), retries, attachments (bare viewer) |
| **Compare (run pairing, history, matrix, defect modes)** | `TestRunCompareView.vue`, `CompareModeView.vue`, `compare/*` | sheet: the change list is the page, a pair pushes the diff; `dual` → stacked base-over-target with a sticky mode chip | stack | side-by-side (dual) | the base/target selectors, every change row, the diff |
| **Defects** | `DefectsView.vue`, `components/defects/*` | **sheet** (the list is the page, `/defects/:id` is the sheet) — replaces the 980 stack at compact for consistency with the report | stack (exists today, keep) | bulk select checkbox → inside `⋯`; the pattern editor regex helper stacks | counts tabs, every row (title full on 2 lines, not truncated at 20 chars), the Overview numbers, the detail tabs |
| **Milestones** | `MilestonesView.vue` | 2-line rows (name · status · verdict / readiness · runs · open defects · dates) | table scroll-fade | column sort | all seven columns' data, Re-derive, New milestone, show archived |
| **Settings** | `SettingsView.vue`, `components/settings/*` | stack (exists at 860 → 640); the settings nav is a scroll-fade chip row | stack | nothing | every section, every form (RequirementsConfigForm already stacks at 700) |
| **Storage** | `StorageView.vue` | stack; the `tor-nums` table scroll-fade with a sticky first column | same | nothing | every number |
| **Login, NotFound, bare attachment, report-external, board-widget** | bare routes | as today | as today | nothing | n/a (already single-column, chrome-free) |
| **Overlays** (`NModal` confirms, the filter builder pickers, `IssueComposer`, dropdown menus) | `TorFilter.vue`, `IssueComposer.vue`, Naive | every modal/popover wider than 320px becomes a full-screen sheet at compact; the filter builder at compact = saved chips + free text + `+` opening the builder sheet (the picker steps stack) | as today | the inline chip editing in the bar | the active filter's chips (readable, wrapping), the help `?`, save |

### 2.5 What reduces vs what must stay visible (the short list)

**May reduce at compact** (capability, not data): drag-resize of splits
and dashboard widgets; side-by-side compare; column-header sort on
tables (replaced by a Sort menu); inline chip editing in the filter bar;
bulk selection; the full-size result modal; hover-reveal row actions
(become an always-visible `⋯` per row or live in the sheet); the
expanded-rail preference.

**Must stay visible at every tier** (data and primary actions): every
count, status, chip, column value and chart; the whole results tree; the
RunSwitcher on the report; every pane/detail tab; the saved-filter chips
and the active filter; CSV; Auto-refresh state; the project and space
selectors; the identity; the theme toggle; the build info in the drawer.

### 2.6 Interaction rules on mobile (the impeccable/DESIGN.md hooks)

- Touch targets ≥ 40px tall on `(hover: none)`; tree rows, tabs, chips,
  table rows get `min-height: 40px` there (desktop density unchanged).
- Nothing is hover-only. Any affordance revealed by `:hover` today (row
  kebabs, the widget `⋯`, the split handle) gets a visible resting state
  on `(hover: none)`.
- Horizontal scroll always has the edge fade (`useScrollFades`); a
  table that scrolls also pins its identifying column (`position:
  sticky; left: 0`) so a row stays nameable while you scroll.
- Sheets and the drawer: `prefers-reduced-motion` → no slide, opacity
  only (the existing motion tokens); focus trap on; Escape closes; the
  opener gets focus back.
- `100dvh` stays the height unit (the shell already uses it); sheets
  pad `env(safe-area-inset-bottom)`.
- Nothing requires pinch zoom: `html { min-width }` is forbidden; the
  gate in §4 asserts `document.documentElement.scrollWidth ≤ viewport`.

### 2.7 How later blocks review against this

For every surface in their zone, Blocks 1a/1b/2 state: tier → pattern
(from §2.4), one 390 capture and one 1440 capture of the same state,
and a yes/no on "every datum of the 1440 capture is reachable in the 390
capture". A `no` is a **must** finding referencing the §2.4 row.
Block 5 adds the mobile payload (what the drawer/sheet code splitting
costs). Block 4 checks the sheet/drawer for focus-trap and scroll-lock
escapes and that `?nav=0` + the sheet do not expose anything new.

---

## 3. The refactor list, ranked by cost (lanes follow the normal pipeline)

| # | Lane | Cost | Must/should | Scope (files) | Unblocks |
|---|---|---|---|---|---|
| **R1** | Viewport tokens + the stopgap | S (½ day) | must | new `lib/viewport.ts` + `useViewport`; token-lint rule for `max-width:`; migrate the six ad-hoc breakpoints; **fix B0-01** (the one-line source-order bug) so narrow = tree-only today; re-sweep | everything below |
| **R2** | Shell: drawer nav + 2-row topbar + crumb compression | M (1–2 days) | must | `App.vue`, `nav/*`, `Breadcrumbs.vue`, `TorFilter.vue` block mode | every surface gets its width back |
| **R3** | The detail sheet + the report at compact | L (3–4 days) | must | new `components/DetailSheet.vue` (NDrawer wrapper owning header/back/focus); `TestRunReportView.vue` (pane posture, summary fold default, rightbar → sheet header); `RunOverview` in the sheet | B1a's core journey |
| **R4** | Dashboards narrow mode | M (2 days) | must | `DashboardRuntime.vue` (stack layout), `WidgetRenderer.vue` (tile 2-up, no 1-letter titles), `DashboardTabs.vue` (hide at compact), the toolbar `More` | the landing page, which is a board |
| **R5** | List surfaces: cards + scroll-fade tables + `⋯` toolbars | M (2 days) | should | `TestRunsView`/`TestRunTable`/`TestRunCard`, `CasesView`, `MilestonesView`, `StorageView`, shared `useScrollFades` + sticky first column | B1a/B1b |
| **R6** | Defects + compare adopt the sheet | M (1–2 days) | should | `DefectsView.vue` (compact), `CompareShell`/`DualReport` (stack dual) | consistency; today's defects stack stays acceptable at narrow |
| **R7** | Evidence pack fixes | S (½ day) | must (evidence) | `scripts/screenshot-sweep.mjs`: real `/settings?project=demo` and `/storage` paths; the report tabs captured by clicking (not `?tab=`); add compare, case-detail, defect-detail, board-edit, overlay-open, drawer-open, sheet-open states; the `scrollWidth` gate | every re-show |
| **R8** | Touch polish | S–M | nice | `(hover: none)` rules, 40px targets, sticky columns, safe-area | B2 |

Order: R1 → R7 → R2 → R3 → R4 → R5 → R6 → R8. R1 and R7 are tiny and
make every later screenshot honest; R2 before R3 because the sheet
needs the topbar's `☰`/back grammar settled.

---

## 4. Gates (what "done" means for a mobile lane)

1. `just check` passes the new token-lint rule (only 640/1023 under `web/src`).
2. The sweep at 390 and 1440 for the lane's routes; the 1440 pair is
   pixel-stable against the pre-lane capture (desktop never regresses).
3. A Playwright assertion per swept route at 390:
   `document.documentElement.scrollWidth <= 390` and no element with a
   bounding box crossing the viewport's right edge except inside a
   `[data-scroll]` scroll-fade container.
4. For sheet surfaces: open → URL changes; Back → sheet closes and the
   list scroll position survives; Escape → same; focus returns.
5. For the drawer: `☰` has `aria-expanded`; Tab stays inside while open.

---

## 5. Findings (round 1)

Schema: `B0-<id> | must/should/nice | surface/file | problem | proposed fix | owner-decision? y/n`

| ID | Sev | Surface / file | Problem | Proposed fix | Owner? |
|---|---|---|---|---|---|
| B0-01 | must | `TestRunReportView.vue:3203-3214` vs `:4119` | The narrow rule hides `.rp-right` (`display:none` at 3211, intent "the browser is the surface"), but `.rp-right { display:flex }` at 4119 comes later in source with equal specificity and wins. Result at 390 (`report-summary-populated-light-mobile.png`): both panes stack, the tree gets no height, the overview shows in a half pane. The tree, the report's core, is unreachable. | Stopgap in R1: move the media block below 4119 or raise specificity (`.rp.rp .rp-right`). Real fix R3 (§2.4 report row). | n |
| B0-02 | must | shell, `App.vue:1563` + `:1291-1297` + `:1317` | At 390 the mini rail stays (56px of 390) and the crumb trail (`flex: none`, project select `min(200px,40vw)`) overflows: `Projects / demo / Tes` cut on every mobile capture; the RunSwitcher is off-screen on the report; identity + theme wrap to a second row by accident. | R2: drawer nav + 2-row topbar + crumb compression (§2.2). | y (D1, D2) |
| B0-03 | must | dashboards, `DashboardRuntime.vue:125`, `dashboardLayout.ts:17` | The 24-column grid keeps desktop spans at any width: four KPI tiles at ~70px, titles reduced to `P · N · F · R`, `92.6%` clipped to `2.6%` (`landing-populated-light-mobile.png`). Data is not visible, violating the mandate. | R4: stack layout at compact (full-width widgets ordered by y,x; tiles 2-up), promote sub-6-col widgets at narrow. | n |
| B0-04 | must | dashboards tabs, `DashboardTabs.vue` (+`:838`) | Board tabs collapse to `Las` / `Tre` at 390 (`landing…mobile.png`, `dashboards…mobile.png`) — unreadable; the crumb already carries a dashboard select. | R4: hide the strip at compact; scroll-fade at narrow; never truncate below a readable minimum (ellipsis after ≥ 8 chars or wrap). | n |
| B0-05 | must | test runs, `TestRunsView.vue:1072-1096`, `TestRunTable.vue:443-448` | Toolbar clips mid-control (`Show hidden │`, `No grouping ▾ │`, CSV orphaned); the table scrolls (QA5) but shows no affordance, so TRIAGE/STARTED/DURATION/COUNTERS/PASS are invisible to a user who doesn't guess (`testruns…mobile.png`, `ag-testruns…mobile.png`). | R5: cards at compact reusing `TestRunCard`; scroll-fade + sticky first column at narrow; the toolbar's secondary actions into `⋯`. | y (D3) |
| B0-06 | must | test cases, `CasesView.vue:485-489` | Same as B0-05: CASE column clips, OWNER/RUNS/FLAKINESS/LAST SEEN invisible, `muted only`/`show hidden` spread over two rows (`testcases…mobile.png`). | R5: 2-line rows at compact; scroll-fade at narrow. | n |
| B0-07 | must | report pane tabs, `TestRunReportView.vue:3434-3463` | The tab strip already scroll-fades (good, keep as the pattern) but at 390 the fade mask is not visible in the capture (`Failures · D` just cuts). Verify the `data-scroll` state is set at mount on narrow viewports (the `useScrollFades` measurement may run before layout). | R3: assert the fade renders at 390 in the sweep's report capture; fix the measurement timing if not. | n |
| B0-08 | must | breakpoints, six files | 980 (report, defects), 900 (case detail), 860 (shell, settings, run overview), 720 (space, issue composer), 700 (requirements form), 560 (metadata section): six unrelated lines, none named, none in DESIGN.md. | R1: §2.1 tokens + lint; a DESIGN.md "Viewport tiers" section (spec delta). | n |
| B0-09 | must | the sweep, `screenshot-sweep.mjs:30-31,35-36` | Settings and storage captured a 404 (wrong paths); `report-history`/`report-retries` are identical to summary (`?tab=` is not a param). Block 0 could not review settings, storage, history, retries, compare, case detail, defect detail, board edit, or any open overlay. | R7 (§3). Re-show these before Block 1a/1b run. | n |
| B0-10 | should | defects, `DefectsView.vue:1352-1380` | The 980 stack works and is today's only honest narrow surface, but at compact it diverges from the report's sheet (two different "open a detail" gestures on a phone) and rows truncate titles at ~20 chars with the 9× count and chip taking the rest. | R6: sheet at compact; titles wrap to 2 lines; chip + count on line 2. Keep the stack at narrow. | n |
| B0-11 | should | compare, `TestRunCompareView.vue`, `CompareModeView.vue`, `compare/*` | No narrow rule at all (only `DualReport` and `CaseRunGroups` touch `matchMedia`); not captured. The dual mode cannot fit 390. | R6: stack dual; sheet for the change list; capture in R7. | n |
| B0-12 | should | milestones, `MilestonesView.vue` | 7-column table clips at `Ope` with no affordance (`milestones…mobile.png`). | R5: scroll-fade + sticky first column; 2-line rows at compact. | n |
| B0-13 | should | filter, `TorFilter.vue:1688-1693` | `.torf { flex:1; min-width:180px }` inside the wrapping topbar gives a ~190px filter box at 390 squeezed between crumbs and identity; the builder's pickers are desktop popovers. | R2: row 2 block mode at compact; pickers as sheets (§2.4 overlays). | y (D5) |
| B0-14 | should | dashboards toolbar + edit, `DashboardBoardView.vue`, `DashboardBuilder.vue` | `Off · ⤢ · More ▾ 1 · Edit` fits at 390 but Edit opens the drag builder, unusable on touch. | R4: Edit reachable, builder reduced (stacked panel, button-driven reorder). | y (D4) |
| B0-15 | should | shell, `App.vue:1600` | At narrow the content padding halves (`--tor-space-4`) but the uncapped routes (report, defects, compare) have none; at compact every surface should go edge-to-edge with a 12px gutter for consistency. | R2: one compact gutter token. | n |
| B0-16 | should | touch, global | No `(hover: none)` rules anywhere; row kebabs and the widget menu are hover-revealed; the SplitDivider renders on touch where it cannot be dragged. | R8 (§2.6). | n |
| B0-17 | should | space landing, `SpaceView.vue:402-410` | Pass rate and run count are `display:none` below 720 — hidden data, against the mandate. | Move them to a second line of the member row. | n |
| B0-18 | should (cross-block → 1b) | space landing / demo seed | `/spaces/testing` shows "No projects in this space" at both viewports while `demo` and `avantgarde-…` resolve under it. Either the seed assigns no space members or the view filters wrongly. | 1b to verify with the seeded dataset; if the view, must. | n |
| B0-19 | nice | report header, `TestRunReportView.vue` headrow | At 390 `back · Overview · External report · ⋮` fits only without the external button; the kebab is half-cut. | R3: at compact the external link moves into `⋮`. | n |
| B0-20 | nice | KPI tile values, `WidgetRenderer.vue:343-349` | `.wtitle-text` ellipsis is correct in principle; the value below has no min-width guard and clips on the left. | R4: values `overflow: visible` with `font-size: clamp()` down to `--tor-text-lg`. | n |

Must findings: B0-01 … B0-09 (nine). All nine are closable by R1–R5 + R7.

---

## 6. Owner decisions (verbatim questions, with my recommendation first)

- **D1 — nav at compact.** Drawer (recommended: reuses the rail as-is,
  one nav law) or a bottom tab bar (thumb-friendly, but splits nav and
  invents a component)?
- **D2 — the rail line.** Move the mini-rail breakpoint from 860 to
  1023 so the shell and the panes change posture together (recommended;
  only 861–1023 changes), or keep 860 and accept the 120px band with a
  mini rail over two half-panes?
- **D3 — test runs at compact.** Cards reusing `TestRunCard`
  (recommended: every column visible without scrolling) or a scrolling
  table with fades (cheaper, data reachable but hidden until scrolled)?
- **D4 — dashboard edit on a phone.** Reachable-but-reduced builder
  (recommended, honors "everything visible") or `Edit` hidden at compact
  with a "edit on a wider screen" note?
- **D5 — the filter builder at compact.** Saved chips + free text + a
  builder sheet (recommended) or free text only?
- **D6 — Space landing hidden columns (B0-17).** Confirm "no
  `display:none` on data" as the law, so 1a/1b can grade on it.

---

## 7. Spec delta this block implies

`openspec/changes/add-fable-deep-review/specs/` gets a `mobile-law`
spec with §2.1–§2.6 verbatim; DESIGN.md gets a "Viewport tiers"
section (the two lines, the four patterns, the no-hidden-data law, the
touch rules); each refactor lane R1–R8 is its own change with proposal +
tasks per hard rule 7.

---

VERDICT: NOT HAPPY (round 1) — must: B0-01, B0-02, B0-03, B0-04, B0-05,
B0-06, B0-07, B0-08, B0-09; should: B0-10 … B0-18; nice: B0-19, B0-20;
owner: D1–D6. Re-show after R1 + R7 (the fixed sweep at 390 for every
route incl. settings, storage, the report tabs by click, compare, and
one open sheet/drawer), then after R2–R4 for the shell, report and
dashboards pairs.

## 8. The owner's rulings (2026-11-13, verbatim)

> "1. Bottom bar
> 2. Yes
> 3. Probably scrolling?
> 4. Hidden
> 5. Filter builder mobile
> 6. Don understand, mobile can show less"

Decoded into the law (round 2 reviews against these):

- **D1 — CONFIRMED: bottom tab bar** at compact (NOT the drawer;
  fable's recommendation overridden — the rail becomes a bottom bar,
  thumb-friendly; invent the component, one nav law)
- **D2 — CONFIRMED: the rail breakpoint moves 860 → 1023** (shell and
  panes change posture together)
- **D3 — LEANING: scrolling table with fades** for test runs at
  compact ("probably" — implement scrolling first; cards remain a
  follow-up if the scroll proves awkward in use)
- **D4 — CONFIRMED: dashboard Edit hidden at compact** with the
  "edit on a wider screen" note
- **D5 — CONFIRMED: the filter builder reaches mobile** (saved chips
  + free text + the builder sheet — fable's recommended variant)
- **D6 — THE LAW SOFTENED: mobile may show less.** The strict
  "no display:none on data" rule is NOT adopted; at compact, data may
  be hidden or reduced (the owner's words: "mobile can show less").
  Blocks 1a/1b grade on: primary content visible, secondary content
  reachable or honestly reduced — never a broken layout.

R2 (shell) now builds the BOTTOM BAR, not the drawer. R5 implements
the scrolling tables.

---

## Round 2 (advisor: opus 5.5, 2026-11-16)

**Evidence.** I read this doc, `review-plan.md`, and the sweep manifest
(197 entries, 98 at mobile). I spot-checked 11 captures from the
2026-11-15 14:38–14:42 sweep, which runs after R1–R6 and has the
corrected theme keys: report-summary (dark), report-detail (dark),
landing (dark), testruns (dark), filter-overlay (dark), board-edit
(dark), defect-detail (dark), compare (dark), compare-matrix (dark),
testcases (light) and milestones (light). For the fade question I
sampled edge pixels. I also checked `git log` for shell/nav/filter
changes after the sweep. The only one is f15f658, a token lane that
does not touch the bottom bar's item count. Ledger context came from
`block-1b-evidence.md` (B1B-03) and `block-1a-fable.md` (B1AR2-06).

**The question.** Would the owner use this every day on a phone? Very
nearly. The report is now a real phone surface: tree first, summary
folded, RunSwitcher in the crumb, and the sheet with Back, 12/16 and
prev/next. Dashboards stack with readable, unclipped tiles. Defects
and compare work. Three small defects show on almost every screen, and
one of them hides the information that D3's scrolling-table choice
depends on.

### Round-1 musts: closure

| ID | State | Evidence |
|---|---|---|
| B0-01 | CLOSED | `report-summary-…-dark-mobile`: the tree runs from y≈460 to the bar. The summary is folded. |
| B0-02 | CLOSED (bar defect carried as B0R2-01) | Crumbs read `demo / … / Python de… ⌄` with the RunSwitcher visible. Identity and theme sit on a deliberate row 2. No mini rail at 390. |
| B0-03 | CLOSED | `landing-…-dark-mobile`: tiles are 2-up with full titles and `92.6%` unclipped. |
| B0-04 | CLOSED | Board tabs read in full (`Last test runs`, `Trends`). See B0R2-09. |
| B0-05 / B0-06 | PARTIAL → B0R2-02 | D3's scrolling table and sticky identity columns shipped. The edge-fade affordance does not render. |
| B0-07 | CLOSED | The report pane tabs end in an overflow `⌄` control, which is an explicit affordance. |
| B0-08 | CLOSED | R1 tiers and lint (from the lane review; not re-read). |
| B0-09 | CLOSED | The sweep now covers settings, storage, compare (×4), case detail, defect detail, board-edit, filter-overlay and the report detail. All 98 mobile entries pass `scrollGate` (scrollWidth ≤ 390). The `nav-drawer` entry is `skipped`, which is correct under D1. |

### Owner rulings D1–D6

- **D1 bottom bar:** built and present on every compact surface,
  active state correct. **It still has six items**, which is
  B0R2-01.
- **D2 rail at 1023:** not testable from the evidence, because the
  sweep has no 641–1023 leg (B0R2-12). I accept it on the R1/R2 lane
  reviews.
- **D3 scrolling tables:** delivered, with sticky VERDICT+TESTRUN,
  CASE and Milestone columns. The fade is missing (B0R2-02).
- **D4 Edit hidden at compact:** the hidden half holds, since
  `board-edit-…-mobile` shows no Edit. The "edit on a wider screen"
  note has no evidence (B0R2-06).
- **D5 filter builder on mobile:** reachable (`filter-overlay-…-mobile`),
  but it renders as a popover, not the sheet (B0R2-04).
- **D6 softened law:** honored. Nothing primary is missing, and
  secondary columns are reachable by scrolling.

### Strategy laws

Tiers: held. Sheet URL law: the sheet opens with Back, a position
counter and stepping, and 1a's mobile deep-link fix (ebf2bac) covers
the hash. That is accepted on the lane gates; stills cannot show
history. One-height filter: **broken** (B0R2-03). Scroll-fade:
**broken at the right edge** (B0R2-02). Reduced motion: stills cannot
show it; accepted on R3's gate.

### Findings

Schema: `B0R2-<id> | sev | surface/file | problem | fix | owner?`

| ID | Sev | Surface | Problem | Fix | Owner? |
|---|---|---|---|---|---|
| B0R2-01 | must | BottomBar (every compact capture) | B1B-03 was not delivered. The bar still has six items (Dashboards · Test runs · Test cases · Defects · Milestones · More), and `Dashboar…` is truncated on every 390 capture. Nothing in nav changed after the sweep. At 360, Milestones and Test cases would truncate too. | Apply B1B-03's rule: five items at compact (Dashboards · Test runs · Test cases · Defects · More), with Milestones in the More sheet. More shows the active indicator when the route is milestones. Labels stay full; there is no "Boards". Gate: a 360 capture with no ellipsis in any bar label. FABLE-DECIDED: this amends D1's decode in §8 to a five-item bar. | n (FABLE-DECIDED, B1B-03) |
| B0R2-02 | must | Scroll-fade tables (`testruns-…-dark-mobile`, `testcases-…-light-mobile`, `milestones-…-light-mobile`) | At scroll-left 0 there is **no right-edge fade**. Sampled pixels stay flat (row surface `20,27,27` dark / `246,248,248` light) right up to the 1px border. The TRIAGE chip is cut off at `untriag`, OWNER and Readiness are cut at the edge, and nothing signals that more columns exist. This matches the ledger's fade-direction inversion: the fade is keyed to the wrong edge or measured before layout (the B0-07 lineage). Under D3 the fade is the *only* scroll affordance, so this re-opens the B0-05 problem. | Fix the direction: right fade while `scrollLeft < scrollWidth − clientWidth`, left fade while `scrollLeft > 0`. Re-measure on ResizeObserver and after data arrives. Add a sweep assertion: at mount on each scroll table, the right fade is visible (a `data-scroll` value or an edge-pixel delta). | n |
| B0R2-03 | must | Compact filter bar (`testruns`, `testcases`, `filter-overlay` at 390) | B1AR2-06 is confirmed and is Block 0's to fix. An empty band about 40px tall sits above the input on every filterable route: a chip row reserved even when there are no chips. This breaks the one-height filter law and costs about 5% of the fold on every list. FABLE-DECIDED: raised from nice to must. It is on every list surface, it looks broken, and "never a broken layout" is the D6 bar. | Do not render the chip row (`v-if`) when the bar has no chips. The bar is one row tall when empty and grows only with chips. | n (FABLE-DECIDED) |
| B0R2-04 | should | Filter builder at compact (`filter-overlay-…-dark-mobile`) | D5 confirmed a builder **sheet**. What shipped is an approximately full-width popover with two columns, and the saved-filter column truncates to `Faile…` / `verdic…`. It is usable, but saved names are unreadable. | At compact, render the picker full-width as one column: the field list, then the values/saved names on their own lines. Or reuse DetailSheet. | n |
| B0R2-05 | should | Test runs toolbar (`testruns-…-dark-mobile`) | An orphaned `│` divider sits after refresh, and another before `⋮`. The toolbar spans two rows, with Auto and refresh stranded on the right of row 1. | Hide the toolbar dividers at compact. Put Auto, refresh, the saved chip, grouping and `⋯` on one wrapping row. | n |
| B0R2-06 | should | Board edit at compact (`board-edit-…-mobile`) | D4's note ("edit on a wider screen") has no evidence. The capture shows the board without Edit, and `More 2` is closed. | Add a sweep state with More open at 390 showing the note, or show the note inline on the board's `⋮`. | n |
| B0R2-07 | should | Report detail sheet (`report-detail-…-dark-mobile`) | The status row `━━Normal 1ms` collides with the history-dot strip. Long label values clip at the pane edge (`demo-login-matrix-firefox-b`) instead of wrapping. | Wrap the status row at compact. Let label value chips use `overflow-wrap: anywhere`. | n |
| B0R2-08 | should | Defect detail sheet (`defect-detail-…-dark-mobile`) | The lifecycle chain clips at `Closed: fixe` on the right edge. | Let the lifecycle chain wrap (it already wraps once) or stack it at compact. | n |
| B0R2-09 | nice | Board tab strip at compact (landing, board-edit) | §2.4 removed the strip at compact. It still shows, but now as readable chips. FABLE-DECIDED: accepted. A readable strip meets B0-04's intent and gives one-tap switching. Amend §2.4's dashboards row to "tab strip scroll-fade at every tier". | Spec amendment only. | n (FABLE-DECIDED) |
| B0R2-10 | nice | Compare at compact (`compare-…-dark-mobile`) | §2.4 asked for a sheet: the change list is the page and a pair pushes the diff. What shipped is a stacked split (list above, diff below), which Block 1b already ruled. FABLE-DECIDED: accepted. The list and the selected pair are both visible, stepping works (`1/4 ›`), and the matrix variant reads well. Amend §2.4's compare row to "stack". | Spec amendment only. | n (FABLE-DECIDED) |
| B0R2-11 | nice | Milestones at compact | The sticky Milestone column is about 66px wide and wraps names over two lines (`Release / 1.3`). | Give the sticky identity column a `min-width` of about 110px at compact. | n |
| B0R2-12 | nice | The sweep | There is no 641–1023 (narrow) leg, so D2 (the rail at 1023) and the narrow patterns are not covered by screenshot evidence. | Add a 768×1024 leg for the shell, report, testruns and defects. | n |

**Re-show for round 3 (only the changed evidence):** the bottom bar at
390 and 360. Testruns, testcases and milestones at 390, light and dark,
at scroll 0 with the right fade visible. The empty filter bar at 390
(one row tall). One capture each for B0R2-04 to B0R2-08 if those ride
the same lane. All three musts are small and fit one lane in the
shell/table/filter zone.

VERDICT: NOT HAPPY (round 2) — must: B0R2-01 (five-item bottom bar, B1B-03), B0R2-02 (right-edge scroll fade), B0R2-03 (one-height filter, B1AR2-06); should: B0R2-04…08; nice: B0R2-09…12 (09/10 are FABLE-DECIDED spec amendments).

## Round 3 (advisor: opus 5.5, 2026-11-16)

**Evidence.** I ran a playwright probe against the live demo at
127.0.0.1:8670 on 2026-11-16, with viewports 390×800 and 360×800 in
both themes. It recorded DOM state (bar items, label overflow,
`aria-current`, `.tscroll` `data-scroll`/overflow, the wrap's
`data-fade` and `::after` gradient, `.torf` height) and took captures
that I looked at myself: `dark-390-testruns`, `light-360-testruns`,
`dark-390-testcases` and `light-390-milestones`. All captures are in
`/tmp/b0r3/`. Fixes under review: 6e37079 (B0R2-01) and 849a898
(B0R2-02, B0R2-03).

### Round-2 musts: closure

| ID | State | Evidence |
|---|---|---|
| B0R2-01 | CLOSED | At 390 and 360, in light and dark, the bar has exactly five items: `Dashboards · Test runs · Test cases · Defects · More`. No label overflows (`scrollWidth ≤ clientWidth` on every label). The 360 captures show full text. On `/milestones`, More carries `aria-current=page` and the active tint. |
| B0R2-02 | CLOSED | At scroll 0 on all three tables in both themes: `data-scroll=start`, `data-fade=right`, and `::after` is a `linear-gradient(to right, transparent → surface)` (`232,237,238` light, `14,20,20` dark). Overflow is 664/680 px (testruns at 390/360), 192 px (testcases) and 339 px (milestones). In the captures, the TRIAGE chips (`untriag…`), the testcases column after RUNS and the milestone readiness bars all fade out at the right edge. The affordance now reads. |
| B0R2-03 | CLOSED | On testruns and testcases at 390 and 360, `.torf` has a single child (`torf-bar`) and is 32 px tall. No empty chip row renders, and no band shows in the captures. |

### Round-2 shoulds and nices seen in passing (not graded in depth)

- **B0R2-05: still open.** The testruns toolbar still spans two rows at
  390 and 360 (`Auto · refresh │ Failed runs` / `Group by nothing │ ⋮`),
  with `│` dividers left in both rows.
- **B0R2-11: still open.** On milestones at 390, the sticky Milestone
  column is still about 66 px wide and wraps `Release / 1.3` and
  `Sprint / 43`.
- B0R2-04, 06, 07 and 08 were not probed; their surfaces are outside
  this re-show.

### Findings

| ID | Sev | Surface | Problem | Fix | Owner? |
|---|---|---|---|---|---|
| B0R3-01 | should | Test runs toolbar (390/360) | B0R2-05 carries unchanged: the toolbar takes two rows with orphaned dividers. | As B0R2-05. FABLE-DECIDED: this goes to the Block 1 ledger. It does not hold Block 0, because it is untidy but nothing breaks or gets clipped. | n (FABLE-DECIDED) |
| B0R3-02 | nice | Milestones sticky column (390) | B0R2-11 carries: names wrap in a narrow identity column. | As B0R2-11 (`min-width` of about 110 px at compact). | n |
| B0R3-03 | nice | Ledger | B0R2-04, 06, 07, 08 and 12 are not re-shown. | FABLE-DECIDED: they carry into the Block 1 ledger as open shoulds and nices, and do not hold Block 0. | n (FABLE-DECIDED) |

VERDICT: HAPPY (round 3) — Block 0 closes: B0R2-01/02/03 verified on the live demo (five-item bar at 390+360 with no truncation, right fade at scroll-0 on all three tables in both themes, one-row 32px filter bar); shoulds/nices B0R2-04…08, 11, 12 carry to the Block 1 ledger (B0R3-01…03).
