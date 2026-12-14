# Design: improve-dashboards

The owner (2026-12-06), verbatim: "Improve dashboards. More flexible, better/faster
grouping. E.g. change graph between lines and bars or therrs". Register: product.
Basis: DESIGN.md "Dashboards: quick-access tabs, defaults, preferences" (the tabs
law), "Page anatomy" (Group by in the `quick` slot), "Typography & spacing" (the
filter geometry, the run short-id form law), "Color semantics" and "Iconography" (one
path, no custom glyph); `web/STYLEGUIDE.md` (TorPopover, motion); the preference
registry (`lib/prefs/registry.ts`: account for what I read, device for screen-shaped
choices); the allure-parity skill ("dashboards" are deliberately ours).

RESUME NOTE (the fallback profile). An opus lane measured the baseline and surveyed
the demo (8670, build `c942d0a5`) and drafted designs 1 to 3 before its window closed;
this resumes that draft and keeps its sound rulings. Numbers marked R were re-measured
here while other lanes ran (about 1.8x the quiet wall times; the ratios hold). Changed
against the draft: the trigger, the grouped forms, chip reorder, the dwell, design 4,
the zones and `tasks.md` (the landing commit's message has each).

## 0. The measured baseline (the demo on 8670)

Fixture `examples-huge`: 42 visible runs, 52,800 results (eleven runs of 4,000, thirty
of 160). Browser 1440x900, light; three-run ranges unless marked R (five runs).

| Path | Query | Client | User cost |
|---|---|---|---|
| Board re-group (7 widgets, one POST `/dashboards/data`) | 2 to 5 ms; R 4.4 to 6.6 ms one level, 5.8 to 7.1 two, 6.6 to 8.2 three | settles ~122 ms (the chart update animation), 0 long tasks | 2 clicks (Run field), 3 (env or label field), 2 (a starred preset) |
| Board, second level | R 5.8 to 7.1 ms | none | no UI path: the built-in "by platform + branch" or a typed URL (R: the trigger then shows the raw keys) |
| Test runs, group aggregate `?group_by=` | 1 to 3 ms; R 2.0 to 2.5 ms | | 2 to 3 clicks |
| Test runs, expand one group (42 runs) | 170 ms curl; R 314 ms | 476 to 634 ms in the browser; one long task 55 to 236 ms (42 rows) | 1 click, ~0.7 s to stable |
| Test runs, ungrouped walk (`limit=1000`) | 310 ms; R 331 ms | one long task 72 ms | |
| Chart form change | none exists | | Edit, delete, re-add another type: 6 or more clicks; no run trend offers lines |

The expand's server time: `limit=1` 13 ms (R 38), `limit=10` 145 ms (R 314), `limit=50` 170
ms (R 314): linear in the page's RESULT count (about 14 ms per 4,000-result run), not in
rows. The cause is `ingest.ResolvedSinceFailsBatch` (`Service.enrichResolvedSince`): on the
fixture's database copy 93 to 99 ms (R 159 to 180) of the 170 (R 314), walking 6,831 failing
results through four correlated subqueries to answer ZERO badges (the fixture's 12 defects
are all open). The group aggregate and the widget data never call it; the probe of design 2
answers the same page in 1 to 5 ms (R, on the copy).

Two more truths, verified in the code, behind design 4. `WidgetRenderer` calls
`useViewport()` INSIDE its `option` computed, whose mount hook never registers, so
`compact` is always false there: at 390 the trend labels rotate and clip. And the
server's `top` keeps each group's NEWEST N runs in the counters (`runGroupsCore`), not
"groups to return" as the OpenAPI line says: "10 test runs in 1 group" over 42 rows.
So the board's grouping is fast and costly in CLICKS, the list's costly in the ROW
EXPAND and untruthful in its counts: designs 1, 2 and 4 cut those.

## 1. Flexible grouping: levels, quick switches, a board default

**Options.** (a) Keep the one trigger; the picker grows "Add as level" per row: levels
stay hidden, removing one is 3 clicks. (b) A level-chip row: each level a chip; a chip
re-picks its level through the same picker, `+` adds one, an `x` removes one. (c) A
side panel with drag lists: a second surface for three items; modal-as-first-thought.
**Ruling: (b), `TorGroupLevels`**, a primitive in `web/src/components/filter/` hosting
the existing `TorGroupByPicker` per level; it gains `mode: 'replace' | 'add'` and
nothing else. `replace`, a CHIP's picker: dimensions only, its pick swaps that level,
its "No grouping" row removes the level. `add`, the `+` picker, alone carries the
gallery (Favorites, Recent, Templates) and the star: a dimension appends, none at
three levels; a gallery pick or a star REPLACES the whole list (a star is a list).

- **Anatomy.** The `rows` glyph and "Group by", the level chips joined by a muted `›`
  (`aria-hidden`), then `+`, always (below three "Add a grouping level"; at three
  "Grouping gallery"). A chip is a 24px token (`--tor-filter-token-h`, radius 6)
  holding TWO sibling buttons (never nested, `web-ui-defects`' "No interactive
  nesting in the run header (M8)"): the pick button reading the `dimLabel` in mono,
  and an `x` (label "Remove level <name>"). Zero levels: one chip reading "None"
  (the anatomy's copy law: the control reads "Group by: None"),
  no `x` (dropped at the compact tier, as today).
- **Levels.** At most THREE: the server's own law (`runGroupsCore` refuses a fourth
  key). A dimension appears once; picking one already used MOVES it to the new
  position. Level 1 is the outer group. Reorder by keyboard, Alt+Left/Right on a
  focused chip (the tab strip's grammar). No drag: a 24px token that opens a popover
  and carries a remove button cannot take a third gesture without mis-fires; the
  pointer reorders by re-picking. The URL stays `?group_by=a,b,c`.
- **Quick switches.** Starred groupings (the `grouping-presets` favorites, per user,
  server-stored, the surface's own context) show as quick chips after the levels at
  `--tor-filter-quick-h` 28: at most three by position then name, from 1024 up, one
  click (from 2), the active one `aria-pressed`; below 1024 the gallery only. The
  gallery gains a **Recent** section between Favorites and Templates: the last five
  distinct groupings applied in this project, the account preference
  `grouping_recent`, written whenever a grouping becomes active (a pick, a preset, a
  quick chip or a URL; the `grouping_last` precedent: a recorded deliberate choice,
  not tie-breaker 3's last-viewed note). Starring stars the WHOLE level list.
- **The board's own grouping.** The board document gains `groupBy?` (the same
  grammar): the author's default, set as a "Default grouping" row of
  `DashboardSettingsPanel` through the same `TorGroupLevels`. `defaultSelection`
  reads it, Reset returns to it, `deviatesFromDefault` is false while the viewer's
  grouping equals it. The URL wins; an empty `?group_by=` is an explicit clear and
  therefore a deviation (the quick vars' law). `setGroupBy` DELETES the key today;
  it writes an empty `group_by` when the last level leaves a board that declares one
  (the quick vars' write law, `toggleVarValue`), and `reset()` alone deletes it.
- **Deep links survive the landing.** `DashboardsLanding`'s replace drops
  `route.query` today (verified: `/dashboards?group_by=external_ref` lands with "Group
  by nothing"); every landing replace carries the query and the hash, as
  `ProjectSpaceRedirect` does.
- **Charts under levels.** Grouped buckets carry `parts: string[]` (one value per
  level; the joined `key` stays). Level 1 is the category axis. Level 2 splits: a
  counts bar and a grouped pie take it as SERIES (stacked bars in categorical hues;
  nested rings for the donut); the status-stacked widgets (verdict trend, quality
  stack) take a TWO-TIER category axis (a second category axis; ECharts 6.1.0 has no nested category data):
  level-2 labels inside their level-1 band, bands in level 1's order, a 1px
  `--color-border-subtle` rule between bands. Level 3 joins the level-2 label. THE
  BUCKET LIMIT COUNTS BANDS: `runGroupBuckets` truncates FLAT buckets today (a
  band's children would be cut, a false composition); under two or more levels it
  stops at the limit of level-1 bands and carries each whole (bounded: the window's
  runs, one leaf each). The table form shows one column per level. Labels obey R4.2
  (today every bar under two levels reads "failed · huge-4000-…", verified).
- **The Test runs list nests.** One header per level (a level-2 header indented
  `--tor-space-4`), the reconciled counts per header (`groupRatePct` over summed
  counters, the unchanged law); leaf rows fetch with the composed filter of EVERY
  ancestor predicate. Latest per group applies at the leaf, its toggle offered at
  every level count (today `singleKeyGroup` gates both the pill and the `...` item).

**Clicks after.** A Run field 2 (same). Add a level 2 (from no path). Remove a level 1
(from 2). Clear 1 (from 2).

## 2. Faster grouping: the lever, with its numbers

**Options.** (a) Server: make the badge cheap. (b) Client: bound and prefetch the expand.
(c) Drop the badge from list rows: rejected, a shipped law (api-query "The runs list batches
the live badge enrich"). **Ruling: (a) and (b), in that order of weight.**

- **(a) Resolved defects first.** `ResolvedSinceFailsBatch` first runs ONE probe per project
  of the page: does any defect sit resolved (`fixed`, `verified`, `invalid`) with its close
  time (the badge's COALESCE) after the OLDEST `finished_at` of that project's runs? None:
  every badge is zero and `test_results` is never read (measured 1 to 5 ms, R). Some: the
  batch drives from those defects' occurrences and case links into the page's failing
  results (the few resolved defects outer, the many results inner), still comparing each
  defect's close time with ITS run's finish, and COUNTS BY RESULT: a failing result counts
  once however many qualifying defects link it (the per-run form's `COUNT(*)` is over
  results). Semantics are UNCHANGED (the parity test the existing requirement pins keeps
  passing, plus pin 13's boundaries). Expected on the fixture: the batch from 93 to 99 ms (R
  159 to 180) to a few ms; the expand's server call from 170 ms (R 314) to about 75. The
  lane measures before and after on the same copy and records both.
- **(b) Bound the expand.** An expanded group renders its first 10 rows and a `TorLoadMore`
  reading "Show n more" (n the group's run count minus the rows shown; a press reveals
  loaded rows first and walks on when they run out). The long task scales with rows (55 to
  236 ms at 42), so the cap holds it near a quarter. A collapsed header prefetches its rows
  after a 120 ms dwell (a constant, the `TorPopover` hover-preview precedent:
  `--tor-motion-fast`'s value, never read from the token, which is 80 ms under reduced
  motion; no TS reads a token) on pointer enter and at once on focus, one request in flight
  at a time, the answer kept in the list's row cache: a sweep of the pointer down the
  headers never becomes a sweep of the server.
- **The board** has no query lever (2 to 8 ms at every level count); its ~122 ms settle is
  the chart update animation, the intended motion (reduced motion takes it to zero).

**Budget (the UI review's oracle).** On `examples-huge` at 1440, light, on the quiet
box: expanding the 42-run group shows its first rows within 250 ms of the click (from
~700), no long task over 80 ms, the expand's server call under 90 ms.

## 3. Charts: the forms, the switch, the persistence

**The forms per family** (`web/src/lib/chartForms.ts`, the one table; a form is
offered only where its axis makes it true):

| Family | Default | Forms offered |
|---|---|---|
| Run trend, time axis (verdict trend, quality stack) | Stacked bars | Stacked bars · Lines · Stacked area · Steps · 100% stacked · Horizontal bars · Table |
| Run trend, group axis (the same widgets under a board grouping) | Stacked bars | Stacked bars · Horizontal bars · 100% stacked · Table |
| Counts bar | Bars | Bars · Horizontal bars · Donut · Table |
| Verdict pie (latest run, or grouped) | Donut | Donut · Horizontal bar · Table |
| Metric line | Lines | Lines · Steps · Bars · Area · Table |
| KPI | (none) | (no switch) |

A GROUPED run trend offers no Lines, Steps or Area: its categories are sorted by size,
and a line across them draws a trend that does not exist. Horizontal bars exist
because long category labels (run refs, env values) read flat instead of rotated. 100%
stacked normalises each x position to 100 (Allure's `percent` mode). Table is a real
`<table>` (a `<th scope>` per header; status columns carry the status word, never
color alone) scrolling INSIDE the widget body, never the page; below 640 it keeps
three columns: the key, the total, the rate (under levels the key is the LAST level,
the one that tells the rows apart, its whole path in the cell's title; the two headers
yield a line when the tile is narrow: the re-check's N3).

**The switch. Options.** (a) A per-widget form trigger in the widget header. (b) A
board-wide switch: wrong grain, a board mixes families. (c) A "Chart form" submenu of
the widget's `...` menu: one step deeper, the current form invisible. (d) Only in
Edit: today's cost, the problem itself. **Ruling: (a)**, under three laws:

- **Anatomy.** A 24px icon trigger beside the `...` menu wearing the REGISTERED `charts`
  glyph and a chevron, label "Chart form: <form>", opening a `TorPopover` menu
  (`kind="menu"`, roving focus, one text row per form, the current one checked). NO new
  glyphs: the icon laws forbid custom icons, and the pinned sets carry none for Steps or
  100% stacked (Lucide 0.552.0, Allure 3.22.1); a name reads better than a 14px glyph.
- **Where.** Exactly where the `...` menu shows (`menuEnabled`: view mode on a board; never
  the TV board, the single-widget surface or the builder, where the author's form is the
  config panel's select). From 1024 up its reveal is the menu's own (`.wmenu`: `opacity: 0`
  at rest, 1 on hover and focus-within); below 1024 the trigger AND the menu are ALWAYS
  visible (no hover on touch): one `(max-width: 1023px)` rule in `WidgetRenderer.vue`,
  DASH-C's, closing section 10's item 8.
- **Your view.** A widget whose resolved form differs from its document's wears a
  muted mark in the mark slot, "your view: Lines" (the "grouped by" mark's grammar).
  Two clicks: the trigger, the form.

**Persistence. Options.** (a) A device preference (the split width). (b) An account
preference. (c) The document only. (d) The URL. The rule: a choice about the DATA I
read follows me (account); a choice about the SCREEN I sit at stays with the screen
(device). **Ruling: two layers.** The AUTHOR's default is `widget.display.form`, set
in Edit through `WidgetConfigPanel`. The VIEWER's switch is the account preference
`chart_forms` (`projectMap: { [projectId]: { "<boardId>/<widgetId>": form } }`, the
whole value LRU-trimmed under the SERVER's 4 KiB value cap: `maxSettingValue` answers
400 `bad-settings-value` above it, the `stores/dashboards.ts` precedent
`MAX_PREF_BYTES`; the coldest project's coldest board drops first (the value is a project map: projects in write order, a project's boards in write order); `grouping_recent` likewise),
autosaving at once like every Preference; anonymous and signed-out viewers keep it in
the browser's local bucket (the prefs store's law). Resolution: the preference (only where the trigger renders), else
the document's `display.form`, else the family default; a stored form the family does
not offer on the current axis falls to the default (validate, never throw). Reset
clears (and shows for) the viewer's forms of THAT board. The URL carries no form.

**Status and shape.** The line forms (Lines, Steps, Area) give every series a DISTINCT
symbol, in series order from `triangle, diamond, circle, rect, pin` (repeating beyond
five, a metric family's groups), always shown; the legend shows unless `tileBudget`
hides it, in which case the tooltip names every series. The pies obey the same law,
their block BOUNDED to one scroll row (the two-ring donut lists its bands, the tooltip
names each leaf under its band: fifteen rows once printed over the rings, the re-check's
N2); a grouped counts bar takes the same bound (twelve leaf names once wrapped into
twelve rows over its bars), its built tooltip naming every segment's series (a flat bar:
the count alone). Status hues stay `CHART_STATUS_PALETTE` (the owner's ruling of
2026-11-22); non-status series stay `CATEGORICAL_PALETTE`. Every run-trend form keeps the
click map (`widgetRunLinks`): bars, points and table rows open the run; the table's first
cell is the run's link in the list row's own grammar (`runRef`: external ref, else title,
else the `RUN-` short id, the ULID display law; the full id in `title`).

**Motion.** Bars, lines, area, steps, 100% and the donut morph through ECharts'
`UniversalTransition` (stable series ids) at `chartAnim()`'s update duration (200 ms).
Measured: 24,700 raw, 6,258 bytes gzip (echarts 6.1.0,
`lib/animation/universalTransition.js`), under the 8 KB per-feature budget (ruled here: no
recorded budget exists in DESIGN.md, the STYLEGUIDE or the specs; re-measured 6,293 B gzip
at the default level): ruled in; it joins `echartsCore`'s frozen `REGISTERED` set and its
pin test. Table crossfades at `--tor-motion-fast`. Reduced motion: instant.

## 4. What else the dashboards need under the design laws

Seen on the demo (R) and ruled here because each sits inside this change's surfaces;
the rest of the survey is section 10.

**R4.1 The compact law reaches the board.** At 390 the trend's labels rotate 90
degrees and clip: the label stack stands about 140 px against a 155 px plot. Options:
(a) hoist `useViewport()` to `WidgetRenderer`'s setup, so its mount hook registers and
`compact` flows through the context the builders take; (b) re-derive the tier in the
builders from `widthPx`; (c) a CSS undo. Ruling (a): one line at the cause; (b) is a
second breakpoint source (the mobile law's ban); (c) cannot reach canvas.

**R4.2 Labels tell neighbours apart.** At 1440 ten labels "Synthetic scale fixtu..."
rotated spend about 110 px of a 350 px chart; the titles differ only in "run N/10". Options:
(a) Auto strips what the labels share; (b) the short id; (c) the author's run-label
mode. Ruling (a): when the titles' longest common prefix exceeds 12 characters, the
label is the text after it, a common suffix dropped too ("run 10/10"), both cuts at
word boundaries (a cut that would empty a label keeps the titles), still truncated at
the measured slot; the full title rides the axis tooltip and the run-link strip; a
ONE-TOKEN prefix (run refs, no space) cuts at its last `-`, `_`, `/` or `:` instead
(the UI review's F5a; the suffix keeps the whitespace law, "run 1/10" keeps its
"/10"). (b) loses "run N/10"; (c) makes every viewer pay on every board. Grouped
labels obey it within their band. An explicit author mode still wins. F5b (ONE
unlike title empties the prefix; the alike labels stay whole): proposal, Deferred, 9.

**R4.3 The KPI's as-of line.** Every tile reads "12/3/2026, 9:10:53 PM" (`kpiDisplay`
calls `toLocaleString()` bare). Options: (a) the house absolute time
`absTime(createdAt)` ("Dec 03, 2026, 09:10 PM"), the STARTED column's grammar, the
relative form in `title`; (b) relative only; (c) one as-of line per board. Ruling (a):
each tile states the moment ITS number describes, in the grammar the list reads; (b)
hides the day on long-lived boards; (c) breaks a tile embedded singly.

**R4.4 The grouped list tells whole truths.** "10 test runs in 1 group" and a header of 10
over 42 rows, because the list sends `top=10`; the header's five total pills wrap to two
lines. Options: (a) the list asks for whole groups (it sends `top` only when the URL carries
it) and the pills never wrap; (b) keep `top=10` and label the headers "newest 10"; (c) raise
the default to 50. Ruling (a): the reconcile law ("sums that reconcile with the rows shown")
and the whole-set law (the registry chips' precedent) both say the number is the set's; (b)
makes every grouped view a sample; (c) only moves the lie. The server keeps `top`'s meaning
for a caller who asks. Whole-group counters cost the aggregate one more scan of the filtered
set (the cardinality guard's size); the lane records the un-topped time beside the topped
one. The header's totals sit on ONE line: RUN TOTALS sizes to the header's pills; below 1024
the two-line row carries them on their own line.

## 5. The wire, the doc, the preferences

- `WidgetDisplay.form?: ChartForm` (additive; the doc stays v2).
- `DashboardDoc.groupBy?: string` (additive; validated as a widget's `groupBy`: at
  most 128 chars, no leading `_`, at most three levels).
- `CountBucket.parts?: string[]` (additive; present under two or more keys).
- Registry: `chart_forms` and `grouping_recent`, both account, `projectMap`, declared
  in `PREF_REGISTRY`, read only through `usePref` (the prefs storage law).
- OpenAPI: those fields, and the `top` line reading "each group's newest N runs in the
  counters".

## 6. Parity note (the vendored Allure report)

Dashboards are deliberately ours (the allure-parity skill). Where a form matches an
Allure surface: `TrendChartWidget` (`@allurereport/web-components` 3.22.1, a nivo line
chart) draws status trends as LINES under a `ChartMode` of raw, percent or diverging;
our Lines and 100% stacked speak that vocabulary. Our DEFAULT stays stacked bars, with
its why: the bars are the run links (owner round 3, item 9) and a bar is a bigger
target than a point. Diverging is not offered (it needs a signed baseline we do not
define). Status hues remain the shared dialect.

## 7. Zones (disjoint; one owner per file)

The `DASH-` prefix: the design-system map already owns an S, a C and a D.

| Zone | Files | Wave |
|---|---|---|
| DASH-S (server) | `internal/ingest/verdict.go` (`ResolvedSinceFailsBatch`, its tests), `internal/query/dashboards.go` (bucket `parts`, the doc's `groupBy` validation, tests), `internal/server/openapi.go`, `api/openapi-v1.json` (the golden `TestOpenAPIGolden` pins byte for byte; `just openapi` regenerates it) | 1 |
| DASH-C (charts) | `web/src/lib/chartForms.ts` (new), `web/src/lib/{dashboardCharts,echartsCore}.ts`, `web/src/api/types.ts`, `web/src/lib/prefs/registry.ts`, `web/src/components/dashboards/{WidgetRenderer,WidgetConfigPanel,DashboardRuntime}.vue`, `web/tests/echartsCore.spec.ts`; their specs | 1, then 2 |
| DASH-G (grouping) | `web/src/components/filter/{TorGroupByPicker,TorGroupLevels}.vue`, `web/src/lib/{groupDims,groupingPresets,dashboardFilters}.ts`, `web/src/composables/useGroupingRecent.ts` (new), `web/src/components/dashboards/{DashboardFilterBar,DashboardSettingsPanel}.vue`, `web/src/views/DashboardsLanding.vue`; their specs | 2 |
| DASH-L (lists) | `web/src/views/TestRunsView.vue`, `web/src/components/runs/TestRunGroupedList.vue`; their specs | 3 |
| DASH-D (docs) | `openspec/changes/archive/2026-11-24-add-design-system/zones.md` (this table, first), `DESIGN.md` (the dashboards section), `web/STYLEGUIDE.md`, `docs-site/docs/guides/dashboards.md` | 0, then 4 |

`api/types.ts` and `prefs/registry.ts` are DASH-C's: C lands the additive fields and
both preferences in wave 1, before G reads them; so is `DashboardRuntime.vue` (the
board id to the renderer, the `your view` mark, `markFor`'s per-level name). THE
ORDER: B2 (`fix-web-followups`) LANDS FIRST; waves 2 to 4 open after that landing and
rebase onto it. SHARED with B2 until then, by the master's call only:
`DashboardFilterBar.vue` (`.chip.pinned`), `TestRunsView.vue` (`.live-pill.paused`),
`DESIGN.md` and `web/STYLEGUIDE.md` (other sections of each) and the `board` and
`runs` keyViews baselines (each change refreshes them once, on its own tree); a wave
dispatched early owns the code file and carries the one-line fix (VERBATIM-TRIVIAL,
A8), landing after B2. SHARED with `fix-triage-followups` (Z4), which lands FIRST and
owns `internal/server/openapi.go` and `api/openapi-v1.json`; DASH-S rebases and
regenerates the golden on the landed tree. The wave check reads `web/src` only; the
Go, golden, doc and baseline shares are read by eye at each dispatch. The batch keeps
its signature (`[]string`), reading the page's projects and finishes from `testruns`
itself: `internal/query/service.go` and `badge_detail_postgres_test.go` untouched. No
new token (`styles/tokens.css` is B2's). Untouched by name: `DashboardView.vue` (the
projects landing), `DashboardsManage.vue`, `MilestonesView.vue`, `DashboardTabs.vue`,
`BoardBareHeader.vue` and every `components/ui/` primitive. The master runs
`just check-design-zones --wave DASH-S,DASH-C,DASH-G,DASH-L,DASH-D` at each dispatch.

## 8. Pins and the mutants that must red them

Behaviour first; test mechanics are the implementer's. Each pin's mutant, named after
"red", must fail it.

1. `formsFor(family, axis)` returns design 3's table in order; the group axis offers
   no Lines, Steps or Area. Red: Lines on the group axis.
2. Under `lines` line series with no `stack`; under `area` `areaStyle` and one stack;
   under `steps` `step: 'end'`; under `percent` values summing to 100 per x (within
   0.01). Red: percent un-normalised.
3. The line forms give each series a DISTINCT symbol. Red: one symbol.
4. Resolution: preference, then `display.form`, then the family default; an unoffered
   stored form falls to the default; the builder and the wall skip the preference. Red: the first two swapped; the preference read in the builder.
5. `chart_forms` and `grouping_recent` are `sync: 'account'` with `projectMap`; a
   value grown past 3,800 bytes is trimmed under it before the write. Red:
   `device`; the trim removed.
6. Reset clears that board's `chart_forms` entries and no other board's. Red: the
   project's map cleared.
7. Levels: `a,b,c` round-trips; a fourth is refused; a repeated dimension moves. Red:
   the duplicate kept.
8. `defaultSelection` reads `doc.groupBy`; `deviatesFromDefault` is false at the doc's
   grouping and at no grouping over a doc without one (`''` equals `''`, the quick vars'
   law), true at another and at an empty `?group_by=` over a doc that declares one. Red:
   always true under a grouping; an empty `?group_by=` over a doc without one.
9. The landing keeps every query key. Red: `query` dropped.
10. Grouped buckets carry `parts` equal to the split levels; `key` unchanged; under
    two levels no band is cut at the limit. Red: `parts` omitted on two levels;
    the flat limit kept.
11. A leaf's row fetch composes EVERY ancestor predicate. Red: level 1's dropped.
12. An expanded group renders at most 10 rows plus "Show n more", n the group's count
    minus the rows shown. Red: all rows rendered.
13. The badge batch equals the per-row badge across: no resolved defect; one resolved
    BEFORE the finish (zero); AFTER (counted); at exactly `finished_at` (zero, the
    strict `>`); by occurrence and by case link; ONE result linked to two
    qualifying defects counts one, two results linked to one defect count two; a
    virtual page across two projects. Red: `>` as `>=` in the batch; the driven
    query counted by defect; the probe without project scope.
14. The probe path never reads `test_results` when no defect resolved after the oldest
    finish, nor when one resolved EXACTLY at it (a recording `RowsQuerier` the test
    supplies; none today). Red: the short-circuit removed; the probe's `>` as `>=`.
15. Quick chips: at most three starred groupings from 1024 up, none below. Red:
    rendered below 1024.
16. At a 640 viewport a board trend's category axis carries `rotate: 0` under a
    display mode or a measured width that would otherwise rotate. Red: the
    composable back inside the computed.
17. Auto labels a run by the text after a common prefix over 12 characters, a common
    suffix dropped, both cuts at word boundaries; an empty remainder keeps the titles; a
    short prefix keeps the title. Red: the full title always; a cut mid-word.
18. The KPI subline is `absTime(createdAt)`. Red: the bare `toLocaleString()`.
19. The list sends `top` only when the URL carries it; a 42-run group's header and the
    count line read 42. Red: `top=10` sent.
20. The group header's totals render one line at 1024 and 1440. Red: the wrap allowed.
21. `UniversalTransition` is in `REGISTERED`; a switch keeps the series ids; under
    reduced motion the update duration is 0. Red: it unregistered.

## 9. The UI review's oracle (opus)

Sheets: the board (light, dark) at 1440 and 390; grouped one, two and three levels; each
family in each form on both axes; the form menu opened by keyboard; a "your view" mark; the
KPI as-of line; Test runs grouped two levels with a leaf open; the picker with Recent; the
TV board and the single-widget surface without the trigger. Pass when: the level chips read
as one control with the filter bar's geometry (24/28/32; `.tor-hit` at a coarse pointer);
the form menu works by keyboard alone; status is never color-alone in any form; Table never
scrolls the page; at 390 nothing rotates; the expand budget of design 2 holds (the UI review's in-browser measurements; a DevTools trace owed at a quiet window); every interaction works on the demo data (evidence and tiers: task 5.2).

## 10. Noted for the full UI review (recorded, not designed here)

The survey's eight items and the round's later notes live under "Deferred, BLOCKED" in
`proposal.md` (seven not designed here; item 8 closes with design 3; items 9 to 11 are the
re-check's and the fix round's); task 5.6 hands that list to the master.
