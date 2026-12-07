# Pin the horizontal bars tooltip parity; the reported gap was a hover outside the viewport

## Why

The UI pre-review of `fix-no-value-groups-floor-and-legend` (the fallback tier's
`_work/briefs/ui-review-fix-no-value-groups-floor-and-legend.prereview-flash.md`,
observation O-N1) reports that the HORIZONTAL-BARS form shows no tooltip at all ("every
hover point of every row, both themes, zero pixel diff"), reproduced on the landed
control `ecb97408`, and calls for a follow-up change.

THE FINDING IS FALSE. The product carries no gap; the probes never hovered the chart:

- **The builder gives the horizontal form the vertical form's tooltip.** `renderPlot`
  (`web/src/lib/dashboardCharts.ts`) builds ONE `tooltip` for every cartesian form on one
  line: `opts.measure ? plotTooltip(opts.measure) : { trigger: 'axis', axisPointer }`.
  The transposition touches the two axis blocks and the bar radius alone; no branch
  reads `horizontal` for the tooltip. The landed M1 pin already asserts that the
  horizontal counts bar's tooltip is axis-triggered, rich text and confined.
- **The vendored ECharts 6.1.0 binds an axis tooltip to the ORDINAL axis whatever its
  dim.** `modelHelper.collectAxesInfo` asks `Grid.getTooltipAxes('auto')`, whose base
  axis is `Cartesian2D.getBaseAxis()`: the first axis with an ordinal scale, the y
  category axis of a transposed chart. `axisTrigger`, `TooltipView._showAxisTooltip`
  and `CartesianAxisPointer.makeElOption` are form-agnostic (read, then reproduced: the
  horizontal counts bar's option shape alone, under the tor theme, on the vendored
  `dist` bundle, paints the tooltip at every point the pre-review used).
- **On the pre-review's own build and data** (`~/.tmp-ci/nvf-ui/bin/testorama`, a copy
  of its `review.db` on a private port, stopped after): with the w5 card ("deploy.region
  (horizontal)", a counts bar) scrolled into the viewport, a hover at two of the
  pre-review's points (0.75/0.8 and 0.5/0.85 of the canvas) and at three more inside the
  plot (0.5/0.45, 0.9/0.55, 0.6/0.3) paints the tooltip in both themes: "no value" over a MUTED dot and "5 test runs", "us" over the
  categorical dot and "1 test run", the shadow band over the row (`~/.tmp-ci/hbt-probe/
  shot-real-w5-light-hover.png`, `shot-real-w5-dark-hover-us.png`). D5's marker-dot claim
  holds for the horizontal bars; its evidence is not vacuous.
- **The probes read an off-screen box.** `w5try2.mjs`, `w5landed.mjs` and
  `probe2b-board.mjs`'s `walkHover` read `boundingBox()` of the fifth card (top 1215 px
  in a 900 px viewport) and never scrolled it into view: `page.mouse.move` landed
  outside the viewport, where `document.elementFromPoint` answers null. No hover
  happened, so no tooltip. The control (card 0, top 279 px) was in view and worked.

THE OWNER'S WORDS, verbatim: "Improve dashboards. More flexible, better/faster grouping.
E.g. change graph between lines and bars or therrs" "Fix the gaps and do all the final
changes needed ..". The gap these words are read against does not exist. What they leave
worth doing is to make the parity a LAW with the pins it lacks: no pin compares the two
forms' tooltips, no visual cell hovers a chart at all (the suite's cells carry no mouse
move), and the review method that produced the false finding has no lesson yet.

## What Changes

- **No product code.** `web/src/lib/dashboardCharts.ts` is read, never edited.
- **One requirement ADDED to `web-ui-dashboards`**: the Horizontal bars form carries the
  tooltip its vertical bar form carries for the same data (parity by construction: a
  counts plot's built rich text tooltip, the category's name over each segment's marker
  dot and count; a trend's axis tooltip), and a pointer resting on a horizontal bar
  paints it. RULING (hard rule 6): Allure's report has no horizontal-bars chart; the
  surface is the product's own, the vertical form's by construction, recorded here,
  never silent drift.
- **A unit pin** (`web/tests/dashboardChartForms.spec.ts`): every cartesian builder's
  horizontal-bars option carries the tooltip its bar form carries (trigger, render mode,
  confine, axis pointer), and the counts plot's built formatter prints the same lines
  for the same params.
- **A visual cell** (`web/tests/visual/dashboardsTooltip.vis.ts`, new): a scratch board
  in the demo project with one counts bar in the Horizontal bars form, both themes; the
  card scrolled into the viewport and the hover point proven the canvas's by
  `elementFromPoint` before the mouse moves; the rest-versus-hover canvas diff shows the
  tooltip.
- **The mutants** (A9): `renderPlot`'s tooltip line building nothing for the horizontal
  form (both pins red); `plotTooltip` dropping the marker under a horizontal flag (the
  formatter leg red).
- **The lesson** (one bullet in `lane-ui-reviewer`'s "The method"): a hover lands in the
  viewport, and the point is proven the target's before it is measured.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-ui-dashboards`: ADDED "The horizontal bars tooltip is the vertical bars' tooltip"
  (no MODIFIED block: the no value bucket requirement's tooltip sentence, "the counts
  bar and the horizontal bars", keeps its letter).

## Impact

- **Specs**: `web-ui-dashboards`, one ADDED requirement with four scenarios.
- **Code** (by symbol): `renderPlot` and `plotTooltip` are READ, not edited. Tests:
  `web/tests/dashboardChartForms.spec.ts` (one new `describe`),
  `web/tests/visual/dashboardsTooltip.vis.ts` (the new cell). Skill:
  `.agents/skills/lane-ui-reviewer/SKILL.md`, "The method", one bullet.
- **Zones** (the design's table): HBT-U, HBT-V, HBT-L.
- **THE LANDING ORDER**: after `improve-dashboards-2` (C2), which edits
  `dashboardChartForms.spec.ts` (and whose `renderPlot` hunk is the legend block two
  lines above the tooltip line: disjoint from anything here, since nothing here touches
  the file); beside `fix-a11y-leftovers` (A11L-P: `plotTooltip(unit, percent)`, the same
  tooltip line, the same spec file): whichever is reviewed first, the other rebases. The
  parity pins compare the two forms of ONE build, so A11L-P's percent text leaves them
  green.
- **Review tiers**: spec review on opus (A6); code review on GLM (the routine tier: two
  test files and one skill line); no UI review (no product pixel moves at rest; the
  reproduction's shots and the cell's run are the visual evidence).
- **Parity note (hard rule 6)**: recorded above as a RULING. The no value bucket's muted
  marker on the horizontal bars is the landed D5 law; this change adds no behaviour to
  it.

## Deferred

- **The trend's axis tooltip is the library's own HTML markup in BOTH forms** (the
  default axis tooltip: `renderMode` is unset on the trends). Parity holds. Making it
  rich text is a change of its own; the a11y bundle's item 3 (the percent form's
  `valueFormatter`) edits that tooltip line and lands before or after this change
  without a conflict, since nothing here touches the file.
- **Not changed**: `openspec/FOLLOWUPS.md` and the ledger (the master's); the pre-review's
  evidence pointer correction (its O-N3).
- **Not pinned here**: the muted dot on a horizontal no value row (the no value change's
  law; `dashboardCharts.spec.ts`'s marker pin reads the mark's fill, shared by both
  forms). The cell's seed, runs by verdict, carries no reserved row.
