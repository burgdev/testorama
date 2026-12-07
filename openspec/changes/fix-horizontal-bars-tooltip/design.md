# Design: fix-horizontal-bars-tooltip

A PIN, not a fix: the reported gap was a probe artifact. Register: tests and one skill
line; no product code. Basis: the owner's words, verbatim, "Fix the gaps and do all the
final changes needed .."; hard rule 6 (the parity RULING); the lane laws A4 (what a test
pins, which mutant reds) and A9 (reviewers verify by mutation). Landed and read: the M1
tooltip bound (`dashboardChartForms.spec.ts`), the no value bucket's D5 (the muted
marker), the vendored ECharts 6.1.0's tooltip path.

## 1. The finding, by symbol

- **`renderPlot`** builds the tooltip on one line for every cartesian form; `horizontal`
  is read by the axis blocks (`categoryAxisBlock`, `bandAxisBlock`), the axis pair and
  the radius (`stackTopData`), never by the tooltip.
- **`plotTooltip(unit)`**: rich text, confined, axis-triggered, the shadow pointer; the
  heading is the category's name (`axisValueLabel`), each line a marker and the count.
- **ECharts 6.1.0**: `modelHelper.collectAxesInfo` chooses the tooltip axis through
  `Grid.getTooltipAxes` and `Cartesian2D.getBaseAxis` (the first ordinal scale, whatever
  its dim); `OrdinalScale.scale` rounds the pointer's data to the row;
  `SeriesModel.indicesOfNearest` finds the row's data index. Form-agnostic.
- **The probes**: `boundingBox()` is viewport-relative; the fifth card sits at 1215 px
  in a 900 px viewport; `page.mouse.move` outside the viewport hovers nothing.

## 2. The behaviour

- **L1.** The horizontal-bars option carries the tooltip the bar form carries: the same
  trigger, render mode, confine and axis pointer; the built formatter prints the same
  lines for the same params.
- **L2.** A pointer resting on a horizontal bar of a counts plot paints the tooltip into
  the chart's canvas (rich text): the row's name, the marker dot, the count in the unit.

## 3. Decisions

- **D-P, pin, do not fix.** The product is right; an edit would be a change made for a
  probe's sake. Rejected: forcing `renderMode: 'richText'` on the horizontal form alone
  (drift between the forms, the very fault the parity law forbids); a
  `tooltip.axisPointer.axis: 'y'` on the horizontal form (the library already resolves
  the ordinal axis; a pinned axis breaks the day a second y axis joins).
- **D-U, the unit pin compares two builds of one answer.** For each cartesian builder
  (`countsBarOption` flat and leveled, `verdictTrendOption`, `qualityStackOption`,
  `groupedTrendOption`, `groupedQualityOption`, and the pies' horizontal-bars branches)
  the option built with `form: 'horizontal-bars'` and the one built with the family's
  bar form are compared on `tooltip`: trigger, renderMode, confine, axisPointer; where a
  formatter exists, both are called with one params list and their strings must be
  equal (a fresh closure per build: equal OUTPUT, never equal identity). The pies have
  no vertical bar form: their horizontal branch is held to the trend's axis tooltip
  shape. Rejected: one pin on the counts bar alone (the parity is every family's).
- **D-V, the visual cell.** A new file (every shared cell file is an open change's). The
  cell posts a scratch personal board to the demo project through the API (one
  `counts-bar`, `source: 'runs'`, `groupBy: 'verdict'`: the seed's window answers a
  failed and a passed column whatever the seed's labels;
  `display: { form: 'horizontal-bars' }`), deletes it by name first and in `finally`
  (a leaked board shifts the baselines), and runs both themes through `prepareView`.
  Three guards the pre-review lacked: the card scrolled into view, the canvas box whole
  inside the viewport, `elementFromPoint` at the hover point resolving to the canvas;
  then the mouse walks onto the row and settles. The measure is the pre-review's own,
  done right: the canvas ImageData at rest against the hover, at least 1500 changed
  pixels (the tooltip's panel: about 4000 on a 580 by 420 canvas in the reproduction),
  the overlay token's colour among them; a sweep of a few heights finds a row without
  knowing the buckets. Rejected: a baseline screenshot (a seed's buckets and the
  tooltip's position make a brittle pair); the chart-form menu (the switch has its own
  spec; `display.form` is the document's own path).
- **D-L, the lesson, one bullet.** `lane-ui-reviewer`'s "The method": a hover lands in
  the viewport, and `elementFromPoint` proves the point the target's before it is
  measured. The owner approves skills; NVF set the form (a line inside the section).
- **D-Z, zones and the order.** Section 5.

## 4. Pins, and the mutants that must red them

| # | The pin | Red |
|---|---|---|
| P1 | Unit (`dashboardChartForms.spec.ts`): every cartesian builder, the two forms' tooltips field-equal; the counts plot's formatter output equal on one params list | `renderPlot`'s tooltip line built as `horizontal ? undefined : ...` (every field leg); `plotTooltip` dropping the marker under a horizontal flag (the output leg) |
| P2 | Visual (`dashboardsTooltip.vis.ts`): the hover paints the tooltip over the canvas, both themes, the three guards green | the same first mutant: zero changed pixels, the guards still green (the hover landed) |

## 5. Zones, and the landing order

| Zone | Files | Against the open changes (their clones, read) |
|---|---|---|
| HBT-U | `web/tests/dashboardChartForms.spec.ts`: one new `describe` at the end | C2 (DB2-C, `idb2-clone`) edits the spec; A11L-P adds the percent pins: appended blocks, disjoint hunks |
| HBT-V | `web/tests/visual/dashboardsTooltip.vis.ts` (new) | named by none: C2 edits `keyViews.vis.ts` and adds `capture-idb2-sheets.mjs`; A11L-F edits `coarseFloor.vis.ts`; A11L-N edits `a11y.vis.ts` |
| HBT-L | `.agents/skills/lane-ui-reviewer/SKILL.md`, "The method": one bullet | named by none (C2's clone touches no `.agents/` file) |

Untouched by name: `web/src/lib/dashboardCharts.ts` (read only: C2's `renderPlot` hunk
is the legend's `natural` block, two lines above the tooltip line; A11L-P's hunks are
`shareText`, `plotTooltip`, the tooltip line and `pieTooltip`'s share line),
`coarseFloor.vis.ts`, `keyViews.vis.ts`, `a11y.vis.ts`, `openspec/FOLLOWUPS.md`.

**THE LANDING ORDER.** After C2 (the master's order; the unit pin rebases onto C2's
edits of the spec). Beside A11L-P: whichever is reviewed first, the other rebases; the
pins compare two forms of one build, so the percent text changes nothing here.

## 6. Risks / Trade-offs

- [The cell's threshold is a number] → the reproduction's counts (about 4000 changed
  pixels in light, a full signature change in dark) sit far above it; a seed answering
  ONE row still paints.
- [A seed whose window answers no column] → the widget renders its empty state, and the
  cell's first guard (a canvas) names it; the seed is the journey's own.
- [The battery grows by one cell] → one board, two themes, about ten seconds.
- [A pin on a behaviour that already holds reads as ceremony] → it is the parity law's
  only guard, and the review method that missed it is corrected in the same landing.

## 7. The visual verification (testorama-design's tiers)

glm-5.3-flash: the cell's own run (both themes). sonnet and opus: nothing new at rest.
The reproduction's shots (light and dark, the muted and the categorical dot) ride the
proposal's record for the opus re-confirmation of the pre-review.
