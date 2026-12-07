# Design: improve-dashboards-2

The owner (2026-12-06), verbatim: "Do a full ui review afterwards. I still see many issues." /
"Improve dashboards. More flexible, better/faster grouping. E.g. change graph between lines and bars
or therrs". Register: product. FALLBACK (the GLM profile): opus re-confirms.
R1's fold round (fifteen items, 2026-12-07) is FALLBACK work too: opus re-confirms F1 to F3 by name.
Basis: DESIGN.md "Dashboards: quick-access tabs, defaults, preferences" (the tabs law, the forms
and the label law), "Color semantics" (the shared status dialect; the chart-fills damp), the
design-system DESIGN.md §7.6 (zen) and §8.9 (S6b: the board's zen); `web/STYLEGUIDE.md` (the
grouping levels, the chart form switch, the copy laws, the a11y floors); the review's brief
(`_work/briefs/full-ui-review-2026-12-07.md`: DSH-1 to DSH-10, GRP-1, the deferred 11 and 12).
Evidence: the review's shots under `~/.tmp-ci/fur/`, re-read here; the palette measured by a
script (design 4); the code as cited.

## 0. What the review measured, re-read here

| Fact | Where | Number |
|---|---|---|
| Zen: the strip (tabs, ⟳, ⤢, More 1, Edit) and the bar (name, stamp, Exit, ⤢) both render; the pill covers Edit and grazes More | `flows/F7-zen-clicked.png` | y 27 to 117; the pill 1330 to 1389 over Edit at 1364 |
| TV: the bar slid away at 6 s and the strip shows whole beneath it | `flows/F7-tv-6s.png` | the strip y 28 to 58 |
| 390: the strip is "More 1" alone, on two boards | `dash-board-390-light.png`, `landing-390-dark.png` | one trigger, no chip |
| One board: "More 1" lists it under Pinned and under Personal | `flows/F2-more-open.png` | two rows, one board |
| No chart tile shows a control at rest at 1440 | `dash-board-1440-dark.png` | five tiles, none |
| failed against broken: 1.41:1, 11 L*; dark passed 12.77:1 on its card against failed's 9.73 | design 4's script | both themes |
| KPI "4000"; four tiles one stamp | every board shot | `kpiDisplay` |
| The builder prints each title twice | `dash-edit-1440-light.png` | five tiles, y 362 and 398 |
| Manage stops at x 1164; the strip's More ends at 1393 | `dash-manage-1440-light.png` | `.dashboards { max-width: 920px }` (Manage); the landing's is `.empty` |

## 1. Zen and TV: one header, one exit (DSH-1; Q6 PENDING)

**Options.** (a) Keep both rows and move the pill. (b) In zen the strip keeps its TABS only and the
pill is the one exit. (c) Drop the strip in every zen. **Ruling: (b), and (c) on a TV wall (Q6).**

- **R1.1 The strip in zen.** On a board in zen (`useZen().active`, not TV) `DashboardTabs` renders
  the tablist and nothing else: no cadence, no fullscreen, no Edit, no active-tab ⋯. The More
  trigger renders ONLY while tabs are hidden (design 2's count): it is the tablist's overflow. §7.6's
  "tab strips stay" named the strip as the switcher; its actions are management, and zen reads.
  The cadence's effect stays stated by the bar's live dot; changing it is one Esc away. A conscious
  trade, recorded. It amends the design-system DESIGN.md §8.9 (S6b: "the strip and its right
  cluster survive zen … a wall screen's verbs, not a trap"): the verbs stay one Esc away, and a
  wall's URL carries its `refresh=`. The compact sheet in zen lists boards alone: its cadence,
  fullscreen and Edit rows stay out.
- **R1.2 TV drops the strip (Q6, PENDING).** Under `zen=1&tv=1` `DashboardsShell` renders no
  `DashboardTabs`: nobody switches boards on a wall, and the fixed bar covered it. The view's
  44 px runtime inset stays (the bar's). The fallback if the owner says no: R1.1 in TV too.
- **R1.3 One exit.** `BoardBareHeader` renders no Exit button; its `exit` emit goes. The shell's
  pill (`ui/TorZenPill`, App.vue) is zen's one exit by §7.6. The bar keeps the stamp, the live dot
  and browser fullscreen (a browser-level act, not zen's).
- **R1.4 The pill's corner stays free.** The pill is fixed at the top right above 640. In zen each
  of the two rows reserves it: a trailing spacer in the strip's row and at the bar's end, its
  min-width the pill's box plus its right inset, read from the pill's root (`.tor-zen-pill`, the
  hook the pill's chapter names) by `components/dashboards/zenPillReserve.ts`: a `ResizeObserver`
  on the pill once zen mounts it, re-read on resize, 0 at 640 and below and when no pill renders.
  A runtime `:style` binding, never a token. (The primitive publishes nothing: a second zen
  surface needing the reserve moves the read into the pill, the extraction threshold.)
- **R1.5 The name once.** Where the strip names the active board (zen, not TV, at every tier) the
  bar's name yields; in TV the bar names it. The chips, the stamp and the verbs keep their places.
- **The bare view's own Esc** (the `board:exit-focus` rung, the layer stack) is unchanged.

## 2. The strip tells the truth (DSH-2, DSH-3; Q4 PENDING)

- **R2.1 The More count is the hidden count (Q4, PENDING).** Wide: the tabs beyond the measured
  prefix, the active tab counted as shown. Narrow: none (every tab scrolls), so no count. Compact
  on a board: the chips behind More. Zero hidden: the trigger reads "More" with no count; its
  accessible name follows its visible text. The popover, the sheet, search, pin and Manage stay.
- **R2.2 One entry per board.** `moreSections` files a pinned board under Pinned alone; the
  Project and Personal sections list the UNPINNED boards of each scope. The sheet likewise.
- **R2.3 The active tab always renders (DSH-2, PENDING: it amends E2 of fix-ux-escalations,
  "the crumbs and the tab strip yield").** At compact on a board the chip strip renders the ACTIVE
  board's chip first (`aria-selected`, the roving stop, the default board's home glyph kept), then
  the other tabs in strip order as far as the row fits beside the More trigger; the rest are the
  count. The h1 stays: at 1440 the tab and the h1 name the board twice already, and the strip is
  the switcher's state, not a second title. E2's crumb half stands.
  The sheet lists every board as today. The fallback if the owner says no: today's `only-more`
  row with R2.1's count.
- The compact measurement rides the wide tier's `recomputeOverflow` shape, at the chip row.

## 3. The chart form in sight, the marks whole, the legend legible (DSH-4, deferred 11, DSH-5)

- **R3.1 The form trigger is visible at rest at every tier (Q3, PENDING).** `WidgetRenderer`'s
  `.wform` loses the opacity reveal and gains `title` = its label ("Chart form: Stacked bars"). The
  `...` menu keeps its hover and focus-within reveal from 1024 and stays always visible below.
  The fallback if the owner says no: the shared reveal, as today.
- **R3.2 The marks take a row by tile width (deferred 11).** The marks get one wrapper in the
  title row. The tile is a container (`container-name: widget-tile`, the KPI tile's precedent):
  under 480 px inline size the wrapper takes its own row under the title, its marks whole (the
  compact tier's `.wmarks` grammar); at 480 and up it is `display: contents` and the inline
  shrink budget holds. A container query is not a media breakpoint (L8 is untouched). The
  implementer measures the floor on the demo (two marks beside the tools) and records it.
- **R3.3 The legend's swatch is a 12 px mark** (`itemWidth` and `itemHeight` 12, the icon ladder's
  12) in every status chart; the line forms keep their symbols.

## 4. The chart-status fills, with the proof (DSH-5; Q5 PENDING)

**The defect, measured** (`CHART_STATUS_PALETTE`, the dark entries in both themes, the owner's
2026-11-22 call): failed `#ffaca5` against broken `#e68a80` is 1.41:1 and 11 L*; on the dark card
(`#141b1b`) passed reads 12.77:1, skipped 10.66, unknown 11.07 against failed's 9.73: the quiet
statuses outshine the alarm, and passed is a pastel mass.

**Options.** (a) One fixed map, re-stepped: it would have to be the dark map (failed stays the
night pink to outshine passed there), and on the light card the RE-STEPPED dark map makes failed the LEAST
contrasted fill (1.68:1 against passed's 2.30 and skipped's 4.58), so L-B fails, and passed leaves
the owner's 2026-11-22 green. (b) Amber for broken (Allure's own fill): "THE SALMON STAYS" (opus,
2026-11-25, on the owner's a47085c); not opened here. (c) Two maps, each tuned as marks.
**Ruling: (c), PENDING.** `CHART_STATUS_PALETTE` becomes `Record<Scheme, StatusPalette>` (the
categorical ramp's shape); the 2026-11-22 pin (light equals dark) is replaced by the proof's pins.

| Status | Light | L* | on the card | Dark | L* | on the card | Source |
|---|---|---|---|---|---|---|---|
| failed | `#b50f21` | 38 | 6.45 | `#ffaca5` | 78 | 9.73 | light: red-day-darken-5 (the AA text step); dark unchanged |
| broken | `#e68a80` | 67 | 2.37 | `#ad5b55` | 48 | 3.66 | light unchanged; dark: the brand's salmon, stepped between its `#c25450` and `#8f4a44` |
| passed | `#8ef2a0` | 88 | 1.28 | `#31bd58` | 68 | 7.11 | light unchanged (the owner's call); dark: green-night-darken-4, Allure's own dark chart step |
| skipped | `#c3cbd4` | 81 | 1.54 | `#677281` | 48 | 3.58 | dark: Allure's dark chart fill (gray-neutral-500) |
| unknown | `#efbcff` | 83 | 1.48 | `#b367d2` | 56 | 4.81 | dark: Allure's dark chart fill (purple-night-darken-4) |

**The proof, four laws, pinned in `statusContrast.spec.ts`:**
- **L-A, the named confusion:** failed against broken is at least 2.5:1 and 25 L* apart in each
  scheme (measured: light 2.72 and 28.6; dark 2.66 and 29.9). The non-text floor of 3:1 is
  reachable only by a near-black crimson in light (`#990018`, 31 L*) and a brick at the dark
  card's own floor (`#9c564f`, 3.21:1): a dead segment, not a read one. Lightness is the channel
  every colour-vision deficiency keeps; the salmon hue is the second.
- **L-B, worst-first:** failed's contrast on its card is the highest of the five in each scheme
  (light 6.45; dark 9.73): the eye lands on failures before passes.
- **L-C, the dark silhouette:** every dark fill is at least 3:1 on the dark card.
- **L-D, the owner's light call kept:** light's broken, passed, skipped and unknown equal the
  2026-11-22 values, by hex. Light's silhouette is the owner's (passed 1.28:1 is the green asked
  for); only failed deepens, from the night pink to the dialect's own deep red.

**Consumers.** `statusColor(status, scheme)` in `dashboardCharts.ts` reads the scheme's map (the
`ctx.scheme` the builders already take); `unstable` stays `#f59e0b` in both. The report's donut
reads the CSS `-chart-fill` tokens and is NOT this change's (Deferred): its failed `#f43f3b`
against broken `#c25450` measures 1.20:1, the report wave's. `STATUS_PALETTE`, brand.css, the
capsule ink law and the row segments' damp are untouched.

## 5. Labels past one outlier (DSH-9; Q7 PENDING)

**Options.** (a) First and last labels only: loses the middle. (b) Per-band stripping past one
outlier. **Ruling: (b), PENDING.** `neighbourLabels(titles)`: when the whole set's common prefix is
12 characters or less, ONE title may be set aside: for each candidate, the prefix of the rest; the
longest wins when it exceeds 12 and the rest are two or more. The rest strip as today (word
boundaries, the one-token cut, the suffix law); the outlier keeps its whole title, truncated at the
slot, whole in the tooltip. Two outliers empty it: the titles stay. The demo board's seven unlike
titles stay whole (five outliers): that instance of DSH-9 is the slot's truncation, not the guard's.
Grouped axes run it per level-1 band (`leafLabels`), as today. The report's trend does not read
this helper: the report wave's.

## 6. Grouping that reads (GRP-1, deferred 12)

- **R6.1 Names in sentence case.** `BUILTIN_RUN_DIMS`: "Verdict", "Lifecycle", "Run ref". A
  registry's display name stays its own; `dimLabel` unchanged otherwise. The chip, the "grouped by"
  mark and the table's level columns read the name.
- **R6.2 A row says a thing once.** `TorGroupByPicker`'s row prints the name, then the key in mono
  ONLY for a registry field (a property path a viewer may type: `env.os`), then the kind. A
  built-in's key column goes ("Verdict", not "verdict verdict").
- **R6.3 Under its trigger.** The picker's `placement` is `bottom-start` (its start edge at the
  trigger's), flipping at the viewport's edge: never over the sidebar.
- **R6.4 A status-valued level through the status anatomy.** `groupValueStatus(levelKey, value)` in
  `groupDims.ts` answers the palette word for a `verdict` level's value (`failed`, `unstable`,
  `passed`, `no-results`), else null. Where the dashboards render a level's value in DOM (the
  table form's key cell), a verdict level prints the status dot and the lowercase word (L36), never
  the mono key. The Test runs list's group head prints the same anatomy at both of its sites (the
  wide `.gid` cell and the compact row): `TestRunGroupedList.vue` reads
  `groupValueStatus(props.levels[node.depth], node.value)` and renders `TorStatusLabel`;
  `nodeLabel` keeps the word.
- **R6.5 The compact table's key (deferred 12).** In `bucketTable`'s compact key, a last-level
  value that appears on more than one row carries a second, muted line: the levels above it,
  joined `›`. A unique value carries none. The cell's `title` keeps the whole path.

## 7. Tiles and pages (DSH-6, DSH-7, DSH-8, DSH-10)

- **R7.1 The KPI tile (DSH-6).** `kpiDisplay`: the count through `toLocaleString()` ("4,000").
  The as-of line reads the relative time in the copy law's grammar and names its scope: "Latest
  run · 10h ago" (every KPI metric is the latest run's, the type's own hint), the absolute time in
  `title`. With no run behind the value (`createdAt` 0) the line is empty and carries no title.
  R4.3 of improve-dashboards (the absolute in the line) is reversed with its why: five
  identical stamps on one board are noise, and the house grammar is the relative one.
- **R7.2 The single-widget page (DSH-7).** `BoardWidgetView`: the title bar names the widget ONCE;
  the card's own title yields on the solo surface (`DashboardRuntime`'s `solo` to the renderer).
  When the surface is the top document (`window.self === window.top`) the bar's start carries
  "‹ <board name>", a link to the board carrying the page's own filter params and `focus=<wid>`
  (never `title` nor `theme`): the larger view, the widget in place. An iframe never shows it.
  The in-place focus surface (`?focus=` on the board) keeps both: its bar's title and the card's
  row, which carries the marks.
- **R7.3 Manage spans the page (DSH-8).** The `920px` column cap goes from Manage's root alone
  (`.dashboards`): the header's primary action sits at the page's right edge, under the strip's.
  The template picker keeps its measured frame in both pages (`max-width: 920px` on the picker's
  frame: three across at 1440, the recorded ruling): the landing's `.empty` keeps its cap and
  Manage's empty state caps its picker. The template chips wear the registered `plus` glyph through
  `TorIcon`, as `DashboardNewPopover` does: Manage's `.tpl-chip` row and the picker card's
  "+ N widgets" line (`DashboardTemplatePicker.vue`).
- **R7.4 The builder names a tile once (DSH-10).** In `DashboardGridEditor`'s cells the preview
  renders no title row: the edit bar is the tile's name and its verbs.

## 8. The wire, the document, the preferences

None moves. No API field, no migration, no preference. `CHART_STATUS_PALETTE`'s shape changes for
its TypeScript readers (design 4). The board's visual baselines (`keyViews`: `board`, the zen and
TV sheets) are re-taken once, on this change's tree.

## 9. Zones (disjoint; one owner per file)

| Zone | Files | Wave |
|---|---|---|
| DB2-C (charts) | `web/src/lib/dashboardCharts.ts`, `web/src/components/dashboards/{WidgetRenderer,DashboardRuntime}.vue`, `zenPillReserve.ts` (new); BORROWED by the zone map: `web/src/styles/statusPalette.ts`, `web/tests/statusContrast.spec.ts`; their specs | 1 |
| DB2-Z (zen, the strip) | `web/src/components/dashboards/{DashboardTabs,BoardBareHeader}.vue`, `web/src/views/{DashboardsShell,DashboardBoardView}.vue`; their specs `web/tests/{boardFullscreen,dashboardTabs,dashboardNarrowMode,boardAnatomy}.spec.ts`, the journeys `dashboards.e2e.ts` and `ds-shell-zen.e2e.ts` (they pin the bare Exit, the strip's Edit in zen and E2) | 2 |
| DB2-G (grouping) | `web/src/lib/groupDims.ts`, `web/src/components/filter/{TorGroupByPicker,TorGroupLevels}.vue`, `web/src/components/runs/TestRunGroupedList.vue`, `web/tests/testRunsGroupedLevels.spec.ts`; their specs | 1 |
| DB2-V (pages) | `web/src/views/{DashboardsManage,DashboardsLanding}.vue`, `web/src/components/dashboards/{BoardWidgetView,DashboardGridEditor,DashboardTemplatePicker}.vue`; their specs | 2 |
| DB2-D (docs) | `DESIGN.md`, `web/STYLEGUIDE.md`, `web/styleguide/{TorZenPill,TorFilterBar}.md`, `docs-site/docs/guides/dashboards.md`, the zone map | 3 |

Wave 1's two zones and wave 2's two are file-disjoint and run beside each other; one order
inside wave 1: `groupValueStatus` (2.3) lands before the table's verdict cell (1.5). THE ORDER
(the master's ruling, 2026-12-07: C4, C3, C1, C2). (a) `components/filter/**` is C1's (UDL-F,
FIRST): C1 OWNS `TorGroupByPicker.vue`, `TorGroupLevels.vue` and `torGroupLevels.spec.ts` until
it lands; DB2-G rebases onto its files and its archived block (F1c). (b) C3 lands first and owns,
until it lands, its blocks in `DashboardTabs.vue` and `DashboardGridEditor.vue` (the engine swap,
the items' roles, the hit areas) and `statusContrast.spec.ts`'s badge block: DB2-Z, DB2-V and
DB2-C rebase onto them and leave them whole. (c) `components/runs/TestRunGroupedList.vue` is
DB2-G's. DB2-G's block for `Grouping levels are one primitive` is REBASED at landing on C1's
archived block (its `groups` and `maxLevels` sentences, "groups its rows by a dimension", "or
the surface's own law", its scenarios whole); C2's sentences and its two scenarios append.
`lib/chartForms.ts` is named in the brief and untouched here (no form moves). Untouched by name:
every `components/ui/` primitive, `App.vue`, `useZen`, `styles/brand.css`, the report.

## 10. Pins, and the mutants that must red them

Behaviour first; the mechanics are the implementer's. Each pin's mutant, named after "red", fails it.

1. Q3: at 1440 the form trigger's computed opacity is 1 at rest and its `title` equals its label. Red: the reveal kept.
2. Q4 wide: five boards, three in the prefix: the trigger reads "More 2"; five in the prefix: "More". Red: the total; a count at zero.
3. Q4 narrow: no count. Red: the hidden count computed at narrow.
4. Q4 compact, a board: three boards, one chip in the row: "More 2". Red: `everyRow.length`.
5. R2.2: a pinned personal board appears under Pinned alone; an unpinned one under Personal. Red: the scope sections listing pinned boards.
6. R2.3 (PENDING): at 390 on a board the active chip renders, `aria-selected="true"`, the roving stop; the others as far as fit. Red: `v-if="!onBoard"` on the chips.
7. R1.1: in zen (not TV) the strip renders no cadence, fullscreen, Edit or ⋯; More renders only while tabs are hidden. Red: the right cluster rendered in zen.
8. R1.2 (PENDING): under `zen=1&tv=1` no strip renders. Red: the strip mounted in TV.
9. R1.5: in TV the bar names the board; in zen with the strip, it does not. Red: the name printed in both.
10. R1.3: the bar renders no Exit. Red: `board-bare-exit` kept.
11. R1.4: at 1024 in zen the last control of each row ends left of the pill's box; at 640 and below the reserve is 0. Red: the spacer removed.
12. Q5 shape: `CHART_STATUS_PALETTE` is keyed by scheme. Red: a flat map.
13. L-A, L-B, L-C per scheme with the script's numbers (2.5:1, 25 L*, the highest, 3:1). Red: dark passed at `#8ef2a0`; dark broken at `#e68a80`.
14. L-D: light's four by hex. Red: light's passed at `#31bd58`.
15. `statusColor('failed', 'light')` is `#b50f21`; `'dark'` is `#ffaca5`. Red: the scheme ignored.
16. Every status legend measures 12 by 12. Red: 8.
17. Q7: ten alike and one unlike: the ten stripped, the one whole in the label list and the tooltip data. Red: the guard removed; the outlier stripped to an empty label.
18. Q7 limits: two outliers keep every title; a lone title keeps its own; per band, two bands strip apart. Red: one global pass.
19. R6.1: `dimLabel` of `verdict` is "Verdict"; a registry name unchanged. Red: the raw key.
20. R6.2: a built-in row prints no key; a registry row prints its key. Red: the key for a built-in.
21. R6.3: the picker's placement is `bottom-start`. Red: `bottom-end`.
22. R6.4: `groupValueStatus('verdict', 'failed')` is `failed`; `('lifecycle', 'live')`, `('env.os', 'linux')` are null; the table's verdict cell carries the dot. Red: a dot for lifecycle.
23. R6.5: two compact rows sharing a last-level value carry the parent line; a unique one does not; the title keeps the path. Red: the line always; never.
24. R7.1: 4000 reads "4,000"; the line reads "Latest run · <relTime>"; `title` is the absolute time; no run: the line is empty. Red: `String(...)`; the absolute in the line; a `title` on the empty line.
25. R3.2: a tile at 420 px inline size carries the marks in the row under the title, whole; at 520 px inline. Red: the wrapper without the query.
26. R7.2: the solo surface prints one title; top-level, a link to the board with `focus=<wid>`; the link carries the page's filter params; framed, none. Red: the card's title kept; the link in a frame; the params dropped.
27. R7.3: at 1440 Manage's action ends at the strip's right edge; both pages' pickers lay three across in a 920px frame; no card or chip prints a text "+". Red: the cap kept; the frame lost; a text "+".
28. R7.4: the builder's grid renders no `.wtitle`; view mode renders it. Red: the header rendered in edit mode.
29. The row: a verdict level's group head on the Test runs list carries `TorStatusLabel` at both sites. Red: the mono value kept.

## 11. The UI review's oracle (opus)

Sheets, both themes, localStorage cleared: the board at 1440 and 390 with the form trigger at rest
and a "your view" mark; grouped two levels with three marks on a 6-column tile (the row); every
family in bars and lines (failed against broken told apart at a glance; dark passed calm; the
swatches 12 px); zen at 1440 and 390 (the tabs only, the pill clear of every control, one name);
TV at 0 s and 6 s (no strip, the bar, the pill clear); "More" with no count and one entry per board;
390 on a board with the active chip and "More 2"; the picker under its trigger at 1024 and 1440; the
grouped table at 390 with its parent line; the KPI tiles ("4,000", "Latest run · 10h ago"); the
widget page top-level (one title, the way back) and framed; Manage at 1440 (the action at the
right edge, the plus glyphs, the picker three across); edit mode (one name per tile). Pass when:
no control sits under the pill at any width above 640; the strip, the picker and the popover work
by keyboard alone; status is never colour alone in any form; at 390 nothing rotates and the active
chip is the roving stop; every interaction works on the demo data. Tiers: glm-5.3-flash did-it-render,
sonnet the component states, opus the surface audit and the pair evidence.

## 12. PENDING the owner's word (opus's recommendations, concurred in; the fallback named)

Q3 the form trigger always shown (fallback: the shared reveal). Q4 the hidden count or none (no
fallback named: the total is the defect). Q5 the scheme-keyed fills
(light's skipped and unknown measure 1.54:1 and 1.48:1 on the card (kept by L-D); fallback: today's
map, the finding open). Q6 TV drops the strip (fallback: R1.1 in TV). Q7 the per-band outlier guard
(fallback: today's law). DSH-2 the active chip at 390, amending E2 (fallback: `only-more`).

## 13. Not in this change

The report's donut and trend (the report wave; parity's). ECharts' aria decals on the stacks (a
pattern per status: the owner's call if the lightness step reads short on a wall). The CSS
`-chart-fill` tokens mirroring the map (the report's and the rows' seams; a micro-change once the
owner rules Q5).
