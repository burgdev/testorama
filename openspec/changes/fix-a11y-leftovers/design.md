# Design: fix-a11y-leftovers

A BUNDLE of four small leftovers queued by the reviews of 2026-12-07 (the ledger's
entries after 17:00): two accessibility truths, one tooltip precision, one probe.
Register: product UI and test mechanics. Basis: the owner's words, verbatim, "Do all
thd follow-ups." and "Fix the gaps and do all the final changes needed .."; the lane
skills' lesson "A HIT AREA IS MEASURED, NEVER READ OFF A STYLE"; `web/STYLEGUIDE.md`
"A11y floors"; base.css's floor law; `web-ui-defects` "The registry tree ARIA structure"
(the `aria-controls` precedent); the archived `add-no-value-groups` P12 (the raw key on
`data-group` and the test ids). Landed and read: `fix-a11y-floors-and-popovers` (the P16
cell, `a11y.vis.ts`) and `fix-no-value-groups-floor-and-legend` (the NVG cell's sweep).

## 1. The findings, by symbol

- **N, the landmarks.** `DefectHeader.vue`'s `nav.dhead-crumb` reads "Breadcrumb", the
  name `App.vue`'s `nav.crumbs` reads; together on the detail route and the report's
  Defects tab at the wide tier: `landmark-unique`. The rail and the bottom bar ("Primary"
  each) never share a tree (`v-if="compact"`; `display: none` under 640).
- **T, the toggles.** `TestRunGroupedList.vue`'s two `ghead-toggle`s carry
  `aria-controls="grows-${node.key}"`; no element carries that id (a leaf's rows are
  the header's siblings in the shared `tbody`/`ul`).
- **P, the tooltip.** `renderPlot` normalises under `percent`; `plotTooltip` prints
  `pluralize(share, unit)` ("9.167 test runs"); the default axis tooltip prints the raw
  quotient. `pieTooltip` rounds (`Math.round(p.percent * 10) / 10`).
- **F, the probe.** `coarseFloor.vis.ts`'s P16 cell measures by `hitOf` (the pseudo's
  computed inset) in `floorOf`, the tree rows and `tapPoint`.
- **J, the journey.** `nav.e2e.ts`'s two badge legs (lines 286 and 370) read the name
  as `/^Test runs, \d+ new test runs?$/`; the landed `navAriaLabel` prints "Test runs 1:
  1 new test run" and `navTitle` the words alone (`toBottomTab` hands both to the bar).

## 2. The behaviour

- **L1.** The crumb row is "Defect location"; the shell's trail stays "Breadcrumb".
- **L2.** A row renders with `id="grows-<group key>-<run id>"`; an open group's toggle
  lists its rendered rows' ids; a closed or unanswered group's toggle lists nothing.
- **L3.** The percent tooltip prints "9.2%" and "50%": the counts plot's lines, the
  trend's axis tooltip.
- **L4.** The P16 cell measures where a tap lands, taps 1 px inside the swept edge, and
  clips one control at runtime to prove it sees a clip.
- **L5.** Both badge legs read the landed name (a backreference ties the shown form to
  the count) and the words-only title; leg (b) keeps the compact DOT, which is landed.

## 3. Decisions

- **D-N, "Defect location".** Named for the nav's purpose (the detail's place in its
  list: the back verb and the group word), not for one control. Rejected: "Defects
  breadcrumb" (two trails told apart by one word); "Back to Defects" (the button's
  `title`: a landmark is named for its content). The report's Defects tab mounts the
  same `DefectView`, so one attribute serves both surfaces.
- **D-T, the registry's form, the key in every id.** `rowDomId(key, id)` and
  `rowControls(node)` beside `leafOpen`: present iff `isOpen(node)` and `visibleRows`
  answers rows. Each id carries the RAW key (the reserved empty key included, as P12
  asks of `aria-controls`), so the no value head's toggle reads `grows--<run id>`: no
  MODIFIED block of "The no value group on the Test runs list" (its delta is in flight
  in the fix-forward). Rejected: dropping the attribute (truthful, but it loses the
  relation the registry keeps); a per-group region (none exists: a `tbody` per group or
  a nested `ul` is a restructure that moves the rows under the journeys' feet). The
  note rows (loading, empty, the walk's "Show n more", failed) are not listed: they are
  the fetch's and the walk's, not the toggle's rows.
- **D-P, the pie's expression, once.** `shareText(v)` = `Math.round(v * 10) / 10` plus
  the sign; `pieTooltip`'s share line calls it (behaviour unchanged, its pins hold).
  `plotTooltip(unit, percent)` prints the share in place of the count line; the trend's
  tooltip gains `valueFormatter` under `percent` (receipt: the vendored 6.1.0's
  `TooltipView.js:414-416` reads it from the built axis model). RULING (hard rule 6):
  Allure's percent tooltip prints the count beside the share; ours prints the share
  alone, the pie's grammar. Rejected: `toFixed(1)` (the tables' "50.0%": a tooltip
  follows the tooltips).
- **D-F, a per-element sweep, beside NVF's copy.** `sweepOf(el)` travels into the page
  through `evaluate` (the centre after `scrollIntoView`, four walks capped at 80, the
  walks returned for the taps): `floorOf` reads `w`/`h`, `tapPoint` sits 1 px inside the
  swept edge, the tree rows read `h`. NVF's `hitBox(page, sel)` stays the journey's byte
  copy (its own spec's letter); `hitOf` is deleted. The self-check clips the first
  Milestones control's parent at runtime, reads it short, restores it.
- **D-Z, lands LAST.** Every file is an open change's; the hunks are disjoint (read in
  the three clones, section 5). The lane rebases onto each landing before it edits
  `dashboardCharts.ts` or `coarseFloor.vis.ts` (the fix-forward's zones).
- **D-J, the legs move to the grammar, not the grammar to the legs.** The old regex is
  the TITLE's now; the name's regex gains a backreference (the shown form equals the
  count under the cap, so "99+" would not match, as it should not on one fresh run).
  Leg (b)'s DOT stays: `NavBadge.vue`'s `mini` branch and `BottomBar.vue`'s `<NavBadge
  mini />` are the landed compact badge (the owner's 2026-11-08 ruling; C3's stadium is
  the expanded Defects badge); its title says exactly that. Rejected: re-cutting the
  legs to expect a stadium on the bar (nothing renders it there).

## 4. Pins, and the mutants that must red them

| # | The pin | Red |
|---|---|---|
| P1 | Visual (`a11y.vis.ts`, the landmarks cell): the detail route at 1440 light; `nav.crumbs` and `nav.dhead-crumb` present, their names non-empty and distinct; axe `landmark-unique` over the whole page, zero violations | the crumb row's name back to "Breadcrumb" (the rule fires); the name dropped (empty) |
| P2 | Unit (`testRunsGroupedLevels.spec.ts`): by `PLATFORM`, `linux` expanded: `aria-controls` equals the rendered rows' ids, each resolving to that run; closed heads and the not-yet-answered head carry none; the compact list the same (a `matchMedia` stub) | `grows-${node.key}` back (unresolved id); an id listed with no row; the attribute while closed |
| P3 | Unit (`dashboardChartForms.spec.ts`): the counts bar and the verdict trend in percent form | the percent flag dropped from `plotTooltip` ("9.167 test runs"); the `valueFormatter` dropped |
| P4 | Visual (`coarseFloor.vis.ts`, the P16 cell): every control swept at least 44 tall (44 wide where icon-only), the edge taps, the runtime clip read short then restored | `hitOf` restored (the clip reads 44: the self-check fails) |
| P5 | Journey (`nav.e2e.ts`, the two badge legs, on a fresh seed): the name's backreference regex and the title's words-only regex on the rail and on the bar; the expanded chip's shown count; the compact DOT in the tab's icon slot | the words-only name back (`navAriaLabel`); the shown forms in the title (`navTitle`); the bar's `mini` dropped (a chip in the bar, no dot) |

## 5. Zones, and the landing order

| Zone | Files | Against the open changes (their clones, read) |
|---|---|---|
| A11L-N | `web/src/components/defects/DefectHeader.vue` (the `aria-label` alone); `web/tests/visual/a11y.vis.ts` (the landmarks cell) | C1's `udl-c1` edits `DefectHeader.vue` at lines 34, 300, 547 to 631, 1081 to 1143 (ours is 497); `a11y.vis.ts` is touched by none |
| A11L-T | `web/src/components/runs/TestRunGroupedList.vue`: `rowDomId`, `rowControls`, the two toggles' `aria-controls`, the two rows' `id`; `web/tests/testRunsGroupedLevels.spec.ts` | C2's DB2-G (`idb2-clone`): the `.gval` status label at 394, 627 and a script hunk after 220; NVF-L (`nvf-impl`): the coarse block at 906 to 914; C2 appends to the spec after its line 494 |
| A11L-P | `web/src/lib/dashboardCharts.ts`: `shareText`, `plotTooltip`, `renderPlot`'s tooltip line, `pieTooltip`'s share line; `web/tests/dashboardChartForms.spec.ts` | C2's DB2-C: the legend lines 884 and 886 of the same return, and `pieLegend`'s line 909; NVF-B: `pieLegend`, `pieOption`, `leveledPieOption`, `pieTooltip`'s lines 927 and 936 to 938 (the share line 929 is between, untouched) |
| A11L-F | `web/tests/visual/coarseFloor.vis.ts`: the P16 cell (lines 1 to 233) | NVF-T (`nvf-impl`): the NVG cell, lines 238 to 288 |
| A11L-D | `web/STYLEGUIDE.md` "A11y floors": one line | C1 and C2 edit the patterns section (84 to 191), not 306 to 326 |
| A11L-J | `web/tests/journey/nav.e2e.ts`: the two badge legs (283 to 297, 355 to 374) and leg (b)'s title | named by none of the three; byte-identical in all three clones |

Untouched by name: `App.vue`, `BottomBar.vue`, `Breadcrumbs.vue`, `RegistryLane.vue`,
`RunsGroupHeader.vue`, `components/ui/**`, `styles/base.css`, `DESIGN.md`.

**THE LANDING ORDER.** LAST, after `unify-defects-runs-look`, `improve-dashboards-2` and
`fix-no-value-groups-floor-and-legend`: each hunk above sits outside theirs (the clone
reads), so each rebase is clean; the lane re-reads the two NVF files after that landing.

## 6. Risks / Trade-offs

- [The sweep reads a later sibling's overlap as short (base.css: "DOM order wins")] → the
  first honest run's shortfalls are FINDINGS returned to the master (a few lines in a
  file this change owns: here; else its own change); the cell is never loosened (D-F).
- [Two sweeps in one file (NVF's byte copy, the P16's per-element one)] → recorded: the
  journey's copy is the fix-forward's letter; the P16 cell needs element handles (`all`
  rows) and the four walks for its taps.
- [The counts tooltip loses its count in the percent form] → the count is the stacked
  form's; the percent form is the share's (D-P).
- [`aria-controls` grows with a group's page] → the registry's form already lists every
  row; a page is 10 rows.
- [The compact DOT read as removed by the 2026-12-07 report] → it is the expanded
  Defects badge that lost its glyph (D-J); removing the compact dot is a product change
  of its own, never this item's.

## 7. The visual verification (testorama-design's tiers)

glm-5.3-flash: the defect detail at 1440 (both themes) and the board's percent tooltip
on a leveled counts bar and a trend. sonnet: nothing new to see at rest (no pixel moves;
the attribute changes read in the accessibility tree). opus: the landmarks in the a11y
tree at 1440 and the tooltip's text by pixel; the P16 cell's first honest run read.
