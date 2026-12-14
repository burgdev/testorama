# Improve dashboards, second wave: one exit in zen, a truthful strip, the chart form in sight, told-apart fills

APPROVED at the opus tier (drafted and pre-reviewed on the fallback
profile; opus confirmed it). Every ruling marked RULED carries opus's
recommendation, concurred in by the master; the owner's word of 2026-12-07 is "yes" on all of them.

## Why

The owner's words (2026-12-06), verbatim: "Do a full ui review afterwards. I
still see many issues." / "Improve dashboards. More flexible, better/faster
grouping. E.g. change graph between lines and bars or therrs".

The full UI review (opus, 2026-12-07; `_work/briefs/full-ui-review-2026-12-07.md`,
47 surfaces at 1440, 820 and 390, light and dark) read the dashboards after
`improve-dashboards` landed and found what that change left or caused, each
seen on a shot and measured where a number applies:

- **Zen and TV show two headers and four exits.** Under zen the tab strip
  keeps its actions (refresh cadence, fullscreen, More, Edit) under the slim
  board bar; the shell's "Exit zen" pill sits on the strip's Edit button, so a
  board shows the pill, the bar's Exit, the bar's fullscreen and the strip's
  fullscreen at once (DSH-1). Loaded straight at `?zen=1&tv=1`, the TV bar
  half-covers the strip.
- **The strip lies at 390 and in its count.** On a phone the strip reads
  "More 1" and no tab (DSH-2). With ONE board the trigger still counts it
  (DSH-3), and the popover lists that board twice, under Pinned and under
  Personal.
- **The chart form, the owner's own ask, is invisible at rest from 1024 up**
  (DSH-4): the trigger shares the `...` menu's hover reveal.
- **The stacked fills cannot be read** (DSH-5): failed and broken measure
  1.41:1 apart in both themes; in dark, passed outshines failed (12.77:1
  against the card to failed's 9.73), the "pastel mass". The legend dots are
  about 5 px.
- **Grouping copy stutters** (GRP-1): the picker's rows read "verdict
  verdict" and "external_ref run ref", the chip reads the raw key, and the
  picker opens about 330 px left of its trigger, over the sidebar.
- The rest: KPI tiles print "4000" and the same absolute stamp on every tile
  (DSH-6); the single-widget page has no way back and shows its title twice
  (DSH-7); Manage's header stops 229 px short of the strip's right edge and
  its chips spell "+" as text (DSH-8); one unlike title empties the neighbour
  prefix (DSH-9, deferred 9); edit mode prints every tile's title twice
  (DSH-10); the marks truncate at their floor (deferred 11); the compact
  table's key repeats across rows (deferred 12).

## What changes

1. **One exit, one header, in zen and on a TV wall** (design 1). In zen the
   strip keeps its tabs and nothing else; the bar drops its own Exit (the
   shell's pill is the exit) and reserves the pill's corner; the board's name
   prints in one of the two rows, never both. TV mode drops the strip
   (Q6, RULED by the owner's word of 2026-12-07).
2. **A truthful strip** (design 2). The More trigger counts the tabs it
   hides, or nothing when it hides none (Q4, RULED by the owner's word of 2026-12-07); every board appears
   once in the popover; at 390 on a board the active tab always renders and
   the overflow starts after it (DSH-2, RULED by the owner's word of 2026-12-07: it amends E2 of
   fix-ux-escalations).
3. **The chart form in sight** (design 3). The form trigger is visible at
   rest at every tier (Q3, RULED by the owner's word of 2026-12-07) and names itself on hover; the marks
   take their own row by tile width (deferred 11); the legend swatch is a
   12px mark.
4. **Fills the eye can tell apart** (design 4, Q5 RULED by the owner's word of 2026-12-07). The chart-status
   palette becomes scheme-keyed and is proven: failed and broken 2.5:1 and
   25 L* apart in each theme, failed the most contrasted fill on its card,
   every dark fill 3:1 on the dark card. Light keeps the owner's 2026-11-22
   values for four of five statuses.
5. **Labels past one outlier** (design 5, Q7 RULED by the owner's word of 2026-12-07): the neighbour prefix
   is stripped per band, and one unlike title no longer empties it.
6. **Grouping that reads** (design 6): dimension names in sentence case, a
   picker row that says a thing once and opens under its trigger, a
   status-valued level rendered through the status anatomy, the compact
   table's key carried by its parent levels.
7. **Tiles and pages** (design 7): the KPI's count and moment in the house
   grammar; the single-widget page names its widget once and, visited
   top-level, offers its way back; Manage spans the page, the template chips of
   both pages wearing the `plus` glyph; the builder's tile is named once.

No server change, no migration, no new preference: every change is in the
web client's rendering, one constant map's shape, and the docs.

## Impact

- Web: `web/src/components/dashboards/{DashboardTabs,BoardBareHeader,DashboardRuntime,WidgetRenderer,DashboardGridEditor,BoardWidgetView}.vue`,
  `web/src/views/{DashboardBoardView,DashboardsShell,DashboardsManage,DashboardsLanding}.vue`,
  `web/src/components/filter/{TorGroupByPicker,TorGroupLevels}.vue`,
  `web/src/components/runs/TestRunGroupedList.vue`,
  `web/src/lib/{dashboardCharts,groupDims,chartForms}.ts`;
  BORROWED by the zone map (design 9): `web/src/styles/statusPalette.ts`
  and `web/tests/statusContrast.spec.ts` (the chart-status map and its
  gate), `web/src/components/ui/TorZenPill.vue` (the pill publishes its box).
- Their specs under `web/tests/` (`dashboardTabs`, `dashboardChartForms`,
  `dashboardChartLabels`, `dashboardCharts`, `groupDims`, `torGroupLevels`,
  `testRunsGroupedLevels`, `boardWidgetView`, `dashboardsListsAnatomy`,
  `statusContrast`, the board's
  visual baselines re-taken once).
- Docs: `DESIGN.md` (the dashboards section: the More law, zen and TV, the
  KPI line, the label law; Color semantics: the chart fills), `web/STYLEGUIDE.md`
  (the chart form switch and the grouping levels patterns),
  `docs-site/docs/guides/dashboards.md` (TV mode, the More trigger, the
  widget page), the design-system zone map.
- Specs: `web-ui-dashboards`, `design-system`. No delta in `web-ui-shell`:
  its zen text ("filters and tabs reachable") holds, and `tv` is the board's
  own state.
- Not touched: the report's donut, `STATUS_PALETTE`, brand.css. THE
  REPORT'S RUN-OVERVIEW TREND IS REACHED, recorded: it renders through
  the shared `verdictTrendOption` (`RunOverviewView` was this builder's
  consumer before the change), so the scheme's fills (Q5) and the 12px
  legend mark (R3.3) land there now — one scheme-keyed palette for
  every chart-status surface, the owner's ruling of 2026-12-07; its
  two `report-*` keyViews cells are re-taken with their three causes
  named (task 6.1). No revert.

## Deferred, BLOCKED with the owner's words

"Better/faster grouping": the Test runs list's group row (GRP-1's third
bullet) is TAKEN (the master's ruling of 2026-12-07); `groupValueStatus`
ships with it.

"Do a full ui review afterwards. I still see many issues.": the report's
trend labels (DSH-9's second instance) and the report's donut (failed
`#f43f3b` against broken `#c25450`, 1.20:1) are the later report wave's;
this change's guard and palette reach the dashboards' charts, and the
report's Run-overview trend through the shared builder (the Impact
note above records it: the ruling, never silent drift).
