# Tasks: fix-horizontal-bars-tooltip

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev visual` for the
visual tier, `dev build`, `dev check` the lane gate, `dev lint` ONCE at the end; THE
BOX). Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. NO product code: `web/src/lib/dashboardCharts.ts` is read, never edited.
THE LANDING ORDER (design 5): after `improve-dashboards-2` (C2); beside
`fix-a11y-leftovers` (A11L-P), whichever is reviewed first, the other rebases.

## 1. HBT-U: the unit pin (`web/tests/dashboardChartForms.spec.ts`)

- [ ] 1.1 A new `describe` at the end of the file, "the horizontal bars tooltip is the
      vertical bars'": for `countsBarOption` (a flat answer and `LEVELED`),
      `verdictTrendOption`, `qualityStackOption`, `groupedTrendOption` and
      `groupedQualityOption`, the option built with `form: 'horizontal-bars'` and the
      one built with `form: 'bars'` carry tooltips equal in `trigger`, `renderMode`,
      `confine` and `axisPointer` (design D-U).
- [ ] 1.2 The formatter leg: both counts bar tooltips called with one params list (a
      category heading, segments with markers, one zero segment) print the same string;
      the pies' horizontal-bars branches (`verdictPieOption`, `groupedPieOption`) carry
      the trend's axis tooltip shape.
- [ ] 1.3 The mutants (A9), each red exactly its leg, then restored: `renderPlot`'s
      tooltip line as `horizontal ? undefined : ...` (P1's field legs and P2);
      `plotTooltip` under a horizontal flag that drops the marker (P1's output leg).

## 2. HBT-V: the visual cell (`web/tests/visual/dashboardsTooltip.vis.ts`, new)

- [ ] 2.1 The cell (design D-V): the scratch board through the API (deleted by name
      first and in `finally`), both themes through `prepareView`, the card scrolled into
      view, the canvas box whole inside the viewport, `elementFromPoint` resolving to
      the canvas at the hover point, the mouse walked onto the row and settled, the
      rest-versus-hover canvas diff at least 1500 changed pixels with the overlay
      token's colour among them; a sweep of heights finds the row. The file's header
      names the false finding and its mechanism (design 1).
- [ ] 2.2 The proof, once, logged (A9): the cell green on the tree as it stands (the
      behaviour is landed), red under 1.3's first mutant with the three guards still
      green.

## 3. HBT-L: the lesson (the owner approves skills; a line inside the section)

- [ ] 3.1 `.agents/skills/lane-ui-reviewer/SKILL.md`, "The method": one bullet (D-L), in
      the section's form: "Measure a hover where it lands: scroll the target into the
      viewport before its box is read, and let `elementFromPoint` prove the point is
      the target's before anything is measured (a box read off-screen hands the mouse
      to nothing, and a tooltip that never shows reads as a missing tooltip).
      Evidence: 2026-12-07, O-N1 on the fix-no-value-groups tree, a fifth card at
      1215 px in a 900 px viewport."

## 4. Gates

- [ ] 4.1 `dev build`; `dev test` focused green (1.1, 1.2); `dev visual` green for the
      new cell (2.1); vue-tsc clean.
- [ ] 4.2 `openspec validate fix-horizontal-bars-tooltip --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [ ] 4.3 `dev lint` ONCE, at the end (THE BOX).
