# Tasks: fix-no-value-groups-floor-and-legend

The gates go through the devtool (`dev test <Focus> <pkg>` focused, `dev visual` for the
visual tier, `dev build`, `dev check` the lane gate, `dev lint` ONCE at the end; THE
BOX). Implementers never commit; the master lands by strict pathspec and re-checks the
committed tree. THE LANDING ORDER (design 5): this change lands FIRST if
`improve-dashboards-2` (C2) has not landed (C2 rebases); else after it, re-cut on C2's
`pieLegend` return line and its duplicated comment.

## 1. NVF-L: the list's coarse floor (F5)

- [ ] 1.1 `TestRunGroupedList.vue`, the existing coarse block alone
      (`@media (pointer: coarse)`): `min-height: 44px` beside `min-width` for
      `.ghead-toggle` and `.gnarrow`; the block's comment rewritten to the truth (the
      height is the surface's own `min-height` because the compact title part clips
      `.tor-hit`'s inset; base.css's standalone-button sentence cited; the height no
      longer credited to the inset). `.tor-hit` stays on both buttons (D1). Nothing
      else in the file moves.
- [ ] 1.2 The 390 light and dark shots of the list grouped by `PLATFORM` (or
      `deploy.region`): the head's taller first line, the toggle and the link centred,
      the valued heads the same; the 1440 fine-pointer pair unchanged.

## 2. NVF-B: the legend and the tooltip (F6, F7)

- [ ] 2.1 `pieLegend(names)` (`web/src/lib/dashboardCharts.ts`): raw keys in, the
      `formatter` through `valueLabel`, the `NO_VALUE_KEY` entry's `textStyle.color`
      from `noValueColor()` (D3).
- [ ] 2.2 `bucketLeaves`: each `PlotBand` carries `key`, its raw level-1 value, beside
      `label` (D6).
- [ ] 2.3 `pieOption`: a slice carries `noValue`; a reserved item's data carries
      `tooltip: { textStyle: { color: noValueColor() } }` (D4). `leveledPieOption`: the
      flat branch names the slice `b.key` with `noValue` by `b.key`; the two-ring
      branch names the inner slice `b.key` and sums it over `ordered.slice(b.from,
      b.to)` (a bucket without `parts` never falls into the reserved band), gives a leaf
      the band whose range holds it (`bandOf` retires), names an outer leaf `b.key` (the
      raw path) with `noValue` by `p.includes(NO_VALUE_KEY)` and keeps its `band` and `leaf`
      labels, and lists the legend over `bands.map((b) => b.key)` (D6).
- [ ] 2.4 `pieTooltip`: the fallback heading `valueLabel(p.name ?? '')` (D6).
- [ ] 2.5 The pins P2, P3 and P4 in `web/tests/dashboardCharts.spec.ts`'s no value
      describe (new `it`s; its existing "the pie legend and slice read 'no value' in
      the muted neutral" pin reads raw keys as names).
- [ ] 2.6 The mutants (A9), each red exactly its leg, then restored: the `textStyle`
      dropped, `type: 'plain'` (P2); the item `tooltip` dropped, the `valueLabel`
      fallback dropped (P3); the names keyed by label, the inner sum keyed by label, the
      sum read off `parts?.[0] ?? ''` (P4). The counts bar's marker dot needs no code
      (design D5): its existing mark pin reds on `leafColors` returning the series colour.

## 3. NVF-T: the measure (F5)

- [ ] 3.1 `coarseFloor.vis.ts`, the NVG cell: for BOTH controls of the no value head
      and for one VALUED head's toggle (`[data-group]:not([data-group=""])
      [data-testid^="group-toggle-"]`: the same coarse block serves every head) the
      `hitOf` reading
      replaced by the `hitBox` sweep of `ds-runs-floors.e2e.ts` (walked from the
      control's centre while `elementFromPoint` resolves inside it), asserted at least
      44 by 44; a real tap 1px inside the top edge of the toggle's centred 44 by 44
      square flips `aria-expanded`; a real tap 1px inside the bottom edge of the link's
      centred square puts the OR predicate in the URL (the square centred on the
      control's centre, whatever the control's own box: under the P1 mutant the taps
      land off the control). The
      cell's doc comment rewritten to the truth (D2). The P16 cell and its `hitOf`
      stay as they are (queued: `fix-coarse-floor-probe-taps`, the proposal's Deferred).
- [ ] 3.2 The probe's proof, once, logged (P5): the new cell on the tree WITHOUT 1.1
      is red, reading 44 by 26; with 1.1 green. The P1 mutant (`min-height: 44px`
      removed) red on every measured head: the walk 44 by 26, the edge taps miss the
      control (they land on the head row).

## 4. NVF-S: the lesson (the owner approves skills; a line inside the existing sections)

- [x] 4.1 `.agents/skills/lane-worker/SKILL.md`, "The discipline": one bullet, a hit
      area is measured with `elementFromPoint` taps at the edges, never a
      pseudo-element's computed height (with its evidence line). DONE: landed with the
      spec at `b99f9a1a`; the implementer does not add it again.
- [x] 4.2 `.agents/skills/lane-ui-reviewer/SKILL.md`, "The method": the same lesson,
      one bullet, in the section's form. DONE: landed with the spec at `b99f9a1a`; the
      implementer does not add it again.

## 5. Gates

- [ ] 5.1 `dev build`; `dev test` focused green (2.5); `dev visual` green for the NVG
      cell (3.1); vue-tsc clean.
- [ ] 5.2 `openspec validate fix-no-value-groups-floor-and-legend --strict`;
      `bash scripts/check-vocabulary.sh`; `./devtool typos`.
- [ ] 5.3 `dev lint` ONCE, at the end (THE BOX).
