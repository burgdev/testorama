# Fix the no value head's coarse floor and mute the no value legend and tooltip

## Why

A FIX-FORWARD on the landed `add-no-value-groups` (`ecb97408`, archived
`2026-12-07-add-no-value-groups`). The opus UI review of the LANDED tree
(`_work/briefs/ui-review-add-no-value-groups.landed-opus.md`: hit areas measured with
`elementFromPoint`, canvas text read by pixel) is FIX-FIRST on three findings:

- **F5 (P1), the floor is not met.** At 390 with touch the no value head's expand
  toggle and its link reach 44 by 26, not 44 by 44. The coarse block of
  `web/src/components/runs/TestRunGroupedList.vue` gives both buttons `min-width: 44px`
  and leaves the height to `.tor-hit::before`'s 44px inset (base.css). The compact
  head's title part is TorListRow's `.tor-list-row-title`: 26px tall, and its
  `overflow: hidden` clips the pseudo. Both earlier fix rounds read the pseudo's
  COMPUTED height (`web/tests/visual/coarseFloor.vis.ts`'s `hitOf`), which the clip
  does not change. Every head of the compact row is affected, the valued heads'
  toggles too.
- **F6 (P2), the text is not muted.** `pieLegend` (`web/src/lib/dashboardCharts.ts`)
  prints the reserved entry's text in the legend's own text colour, and the pie's
  tooltip heads the reserved slice in the tooltip's own text colour. The archived spec
  lists the legend entry and the tooltip among the places that print "no value" in the
  muted text token. Only the swatch is muted.
- **F7 (P2, an edge), the legend merges by name.** ECharts keys legend entries by the
  slice NAME. A genuine value literally reading "no value" and the reserved group
  therefore share one entry: the reserved grey slice loses its legend entry, and
  toggling the entry hides both slices.

THE OWNER'S WORDS, verbatim: "Fix the gaps and do all the final changes needed ..". The
owner's rulings stand and are not reopened: the group is muted, last, never a status
colour, with its true count; under a coarse pointer every interactive target reaches
the 44px floor.

## What Changes

- **F5, the floor by the surface's own rule.** The list's existing coarse block
  (`@media (pointer: coarse)`) gains `min-height: 44px` beside its `min-width` for
  `.ghead-toggle` and `.gnarrow`. The buttons' own boxes reach the floor, so no
  ancestor can clip it. The compact head's first line grows to 44px under a coarse
  pointer; the wide cell's head row grows to host it. The visuals at rest do not
  change (both buttons paint nothing until hover).
- **The measure.** A hit area is where a tap lands. The NVG cell of
  `coarseFloor.vis.ts` stops reading the pseudo's computed inset and measures BOTH
  controls, and one valued head's toggle, with `elementFromPoint`: the hit box walked
  out from each control's centre
  (the floors journey's `hitBox` sweep), and a real tap at the edge of each control's
  44 by 44 square that activates it.
- **F6, the legend's text.** `pieLegend` prints the reserved entry's text in the muted
  text token (the entry's own `textStyle`), decided by the RAW key.
- **F6, the pie's tooltip.** A slice whose path carries the reserved key at any level
  (the flat reserved slice, the reserved band and its leaves, a leaf whose deeper
  level is the reserved group) carries its own tooltip model and names itself in the
  muted text token. The mark law is unchanged.
- **F7, the identity by the raw key.** The two pie builders name every slice by its
  RAW key (the flat key; in the two-ring pie the band's raw level-1 value and the
  leaf's raw path) and print the LABEL through one mapping (the legend's formatter and
  the tooltip). The reserved key, the empty string, can never equal a genuine value
  (a missing and an empty value are ONE group), so a literal "no value" value and the
  reserved group are two slices, two legend entries, two counts, each toggled alone.
  The stacked counts bars keep the landed D9's label-keyed merge: the difference is
  recorded, not reconciled (design D7).
- **BLOCKED: the counts plot's tooltip heading.** The counts bar and the horizontal
  bars have an axis-triggered rich text tooltip. In the vendored ECharts (6.1.0) such
  a tooltip takes ONE text colour (a series' option at most) and a formatter string
  cannot name a rich style of its own (the only registered style is the marker's, a
  dot, not a text fill). Its heading stays in the tooltip's text colour; its MARKER
  dot is already the muted neutral (the master's ruling: ECharts colours it from the
  bar's muted fill; no code, the existing mark pins and the UI re-check). Recorded
  with the receipts in the design (D5), the owner's words carried: Deferred.
- **The lesson.** One line in two lane skills (`lane-worker`, `lane-ui-reviewer`): a
  hit area is measured with `elementFromPoint` taps at the edges, never a
  pseudo-element's computed height.
- **No wire shape change.** No migration, no column, no endpoint, no token, no
  primitive: `components/ui/**` and `styles/base.css` are untouched.

## Impact

- **Specs**: `web-ui-shell` (MODIFIED "The no value group on the Test runs list": the
  head's controls reach 44 by 44, measured by taps), `web-ui-dashboards` (MODIFIED
  "The no value bucket on the board": the legend text and the pie's tooltip muted;
  the legend keyed by the raw key). Both blocks are re-cut whole from the main specs.
  No `api-query`, `design-system`, `server-ops` or `storage` delta.
- **Code** (by symbol): `TestRunGroupedList.vue`'s coarse block (`.ghead-toggle`,
  `.gnarrow`); `dashboardCharts.ts`: `pieLegend`, `pieTooltip`, `pieOption`,
  `leveledPieOption`, `bucketLeaves` (`PlotBand` gains the band's raw key);
  `coarseFloor.vis.ts`'s NVG cell; `web/tests/dashboardCharts.spec.ts`'s no value
  block. The two skills' one line each.
- **Zones** (the design's table): NVF-L, NVF-B, NVF-T, NVF-S. Against the OPEN change
  `improve-dashboards-2` (C2: DB2-C owns `dashboardCharts.ts`, DB2-G names
  `TestRunGroupedList.vue`; in flight in its clone). This fix-forward lands FIRST if
  C2 has not landed (C2 rebases two one-spot conflicts, named in the design); else
  after C2.
- **Review tiers**: spec review on the routine tier (this pre-review and its fix
  round; opus gates round 2); code review sonnet (product code); UI review opus (the
  UI is affected): the 390 hit measurements and the legend and tooltip pixels.
- **Parity note (hard rule 6)**: no Allure surface matches or diverges (the vendored
  report has no cross-run property grouping; the landed change recorded the ruling).
  The floor and the muted text are the product's own laws, applied.

## Deferred

- **BLOCKED: the counts plot's tooltip heading.** The pie and the ring are fixed; the
  counts bar's and the horizontal bars' axis tooltip cannot print its heading per
  category in ECharts 6.1.0. The paths that would lift it, neither taken here: an
  item-triggered tooltip (it drops the stacked form's column list and the form's
  hover cue, a trade beyond a P2 text colour) or an ECharts capability (a per-category
  tooltip model, or a rich text style a formatter can register). It comes back with
  the owner's words, verbatim: "Fix the gaps and do all the final changes needed ..".
- **Not reopened: the two-ring pie's mark for a level-2 reserved leaf.** A leaf under
  a VALUED band whose deeper level is the reserved group keeps its band's shade (the
  ring's landed design: a leaf reads as its band's child). This change mutes its
  tooltip (the label law) and leaves its mark; a mark-law reading is its own change.
- **Not pinned: the wide cell under a coarse pointer.** The coarse block is
  tier-agnostic (as its `min-width` half already was), so the wide cell's head reaches
  the floor by construction. The pin measures the compact row at 390 (the finding's
  surface); a tablet-landscape glance rides the UI re-check, not a new cell.
- **Queued: `fix-coarse-floor-probe-taps`.** The P16 coarse cell of
  `coarseFloor.vis.ts` still reads a pseudo-element's computed height (`hitOf`), the
  reading the lesson forbids, and other `.tor-hit` controls may sit under an
  `overflow: hidden` ancestor: re-measured by `hitBox` and edge taps in that change,
  queued in `openspec/FOLLOWUPS.md`. It comes back with the owner's words, verbatim:
  "Fix the gaps and do all the final changes needed ..".
- **Recorded, not reconciled: the bars and the donut of one widget** (design D7). A
  follow-up opens only if a real value reading "no value" is ever seen in one widget's
  two forms.
