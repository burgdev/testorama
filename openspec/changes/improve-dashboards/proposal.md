# Improve dashboards: grouping in levels, a faster group expand, and charts the viewer can switch

## Why

The owner's words (2026-12-06), verbatim: "Improve dashboards. More
flexible, better/faster grouping. E.g. change graph between lines and bars
or therrs" and "Do a full ui review afterwards. I still see many issues."

The dashboards section was surveyed, measured, not assumed (the demo on
8670, build `c942d0a5`, the `examples-huge` fixture of 42 visible runs and
52,800 results; the baseline table is the design's section 0, its numbers
re-measured by the resuming lane):

- **Grouping is one dimension at a time.** The picker (`TorGroupByPicker`)
  emits ONE key; a pick replaces the grouping. A second level has no UI
  path: it exists only as the built-in "by platform + branch" template or a
  hand-typed `?group_by=a,b`, whose trigger then shows the raw keys.
  Changing the grouping costs 2 clicks for a Run field, 3 for an env or
  label field, 2 for a starred grouping. A grouped deep link dies on the
  section landing, which drops the query.
- **Grouping is slow where the rows are, not where the groups are.** The
  board re-groups in one POST (2 to 8 ms for seven widgets at one, two or
  three levels; settled in ~122 ms, zero long tasks). The Test runs list's
  group aggregate answers in 1 to 3 ms, but expanding a group costs a
  170 ms list call (476 to 634 ms in the browser), then a 55 to 236 ms long
  task rendering its 42 rows. Of the 170 ms, 93 to 99 ms is the
  resolved-since badge batch scanning 6,831 failing results through four
  correlated subqueries to answer zero badges. The same list sends `top=10`
  by default, so its header reads "10 test runs" over 42 rows.
- **A chart's form is fixed by its type.** A verdict trend is always
  stacked bars; seeing it as lines means Edit, delete the widget, add
  another type (6 clicks or more), and no type offers lines for run trends
  at all. At 390 the trend's labels rotate and clip because the compact
  law never reaches the board's charts; ten run labels that differ only in
  "run N/10" all read the same.

## What changes

1. **Grouping in levels** (design 1): the Group by control becomes a row of
   level chips (up to three: `verdict › env.os`), each chip re-picking its
   own level through the existing picker, `+` adding a level, `x` removing
   one; starred groupings surface as one-click quick chips; the last five
   groupings are a "Recent" gallery section; a board may carry its own
   default grouping in its document; the section landing keeps `?group_by=`.
   Grouped buckets carry their level parts on the wire. The Test runs list
   nests its groups by level.
2. **A faster group expand** (design 2): the badge batch probes the
   project's resolved defects first and answers zero without touching
   `test_results` when none resolved after the page's oldest finish; an
   expanded group renders its first 10 rows with "Show n more"; a group
   header prefetches its rows on hover or focus.
3. **Charts the viewer can switch** (design 3): every chart widget offers
   the forms its axis supports (bars, horizontal bars, lines, area, steps,
   100% stacked, donut, table), switched from the widget header in two
   clicks; the author's default rides the board document; the viewer's
   choice is an account-synced preference that autosaves; line forms pair
   every series with a symbol shape; the switch morphs.
4. **What else the dashboards need under the design laws** (design 4): the
   compact chart-axis law reaches the board; labels tell neighbours apart;
   the KPI's as-of line reads the house time grammar; the grouped list
   tells whole truths (whole-group counts, totals on one line).
5. **The full UI review's seed** (the list under "Deferred, BLOCKED" below;
   design 10 points at it): what the survey saw that this change does not
   design, recorded for the review the owner ordered "afterwards".

## Deferred, BLOCKED with the owner's words

"Do a full ui review afterwards. I still see many issues." The review is
the master's step (D) after this change lands; the list below is its seed,
not its scope (design 10 points here). Seen on 8670, build `c942d0a5`; (R)
re-seen by the resuming lane, (P) the opus lane's reading, not re-seen.

1. (R) 390: the board's tab strip shows only "More 1"; the active board has no visible
   tab, though the tabs law collapses only tabs beyond the measured strip width.
2. (R) The More trigger's count is the TOTAL boards by law; at 390 it reads as a
   notification badge. A critique of the law: the owner's.
3. (R) Dark: the stacked trend's passed and failed fills (the chart-status palette,
   the owner's ruling of 2026-11-22) read as one pastel mass against the dark surface.
4. (R) The sidebar truncates "Def..." and "Test r..." at 1440 with two badges shown.
5. (P) Projects overview, cards: `examples-huge` reads "no runs yet" over "no runs ·
   43 runs · 2d ago" with a dash ring; the list form reads the row correctly (R):
   the cards' own defect.
6. (P) Projects overview: a grid of identical cards (the ban list); the sparkline has
   no scale or anchor.
7. (R) Projects overview: the h1 reads the space name ("General") under a "Projects"
   back link while the top bar's crumb reads "Projects".
8. (R, code) The widget's `...` menu has no always-visible rule below 1024: on a touch
   device it is invisible until focused. CLOSED by design 3: it lands with the
   trigger.
9. (R) The neighbour law's prefix is all-or-nothing: ONE unlike title on an axis
   ("Nightly regression 30/30" among ten "Synthetic scale fixture ...") empties the
   common prefix, and the alike labels stay whole and truncated (the UI review's F5b,
   round 1; design R4.2). A ruling wanted: per-band stripping past one outlier, or
   first-and-last-only.
10. (R) The badge's probe-HIT path (a defect closed after the page's oldest finish): the
    rows calls answer in 9 to 33 ms on Postgres and 300 to 620 ms on SQLite, against the
    expand budget's 90 ms (design 2), which holds on the fixture as it stands (3 to 6 ms).
    A change of its own: `speed-badge-driven-read-sqlite` (the driven read's plan on SQLite).
11. (R, fix round 2) The widget's marks at their floor: on an 8-column tile two marks read
    "grouped by P…" and "your v…"; on a six-column tile three read "I… g… y…" (14 px each).
    The laws hold (the title's 3ch floor, the tools inside the tile) and the whole text rides
    each mark's `title`; a marks row by TILE width (the KPI tile's `container-type`
    precedent) would read better. A note for the UI, not a defect of the round.
12. (R, re-check 3's P2) The compact table's key repeats across rows when the last
    level does (`PLATFORM › verdict`: "failed" on every row on a phone): level 1 should
    ride along as a second line whenever the last level repeats (the re-check's proven
    fix in `bucketTable`, its record); a polish for the next dashboards change.

## Impact

- Web: `web/src/components/filter/**` (the picker, the new level chips),
  `web/src/components/dashboards/{WidgetRenderer,WidgetConfigPanel,DashboardRuntime,DashboardFilterBar,DashboardSettingsPanel}.vue`,
  `web/src/lib/{dashboardCharts,echartsCore,dashboardFilters,groupDims,groupingPresets}.ts`,
  the new `web/src/lib/chartForms.ts` and `web/src/composables/useGroupingRecent.ts`,
  `web/src/lib/prefs/registry.ts`, `web/src/api/types.ts`,
  `web/src/views/{TestRunsView,DashboardsLanding}.vue`,
  `web/src/components/runs/TestRunGroupedList.vue`.
- Server: `internal/ingest/verdict.go` (the badge batch),
  `internal/query/dashboards.go` (bucket parts, the doc's `groupBy`),
  `internal/server/openapi.go`, `api/openapi-v1.json` (regenerated).
- Docs: `docs-site/docs/guides/dashboards.md`, `DESIGN.md`'s dashboards
  section, `web/STYLEGUIDE.md`, the design-system zone map.
- Specs: `design-system`, `web-ui-dashboards`, `web-ui-shell`, `api-query`.
  No delta in `web-ui-defects`: that capability is the defect registry and
  triage surfaces, none of which this change touches.
- No migration: the board document and the preferences ride existing JSON
  planes; every new field is additive.
