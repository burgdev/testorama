# Improve the stacked bars' axis mark: a verdict level's label wears its status dot in every form

DRAFT for the opus spec review (the pipeline law: the spec first, reviewed at opus; then sonnet
code, a sonnet code review and the opus UI review). The owner's word of 2026-12-08 is the ruling
it implements.

## Why

THE OWNER'S WORD (2026-12-08, verbatim): "Do as suggested".

THE SUGGESTION is the master's. First the note the owner answered (the ledger,
`openspec/FOLLOWUPS.md`, verbatim): "A NOTE FOR THE OWNER (not a finding), SEEN BY THE MASTER's OWN
EYE (`~/.tmp-ci/idb2-opus4-shots/r56-vFirstRef-bars-light.png`): with the verdict FIRST (two or
three levels) the stacked bars' column labelled failed is stacked in the CATEGORICAL RAMP (teal,
lime, blue, pink) because the pieces are lifecycle (and external ref) series: the master's
recorded ruling D-2 (the series keep the ramp: level 1 is the axis) is defensible (the pieces are
another dimension, and the legend is shared across columns) but at first glance it reads as the
original O3-B (a verdict in unrelated hues). THE MASTER's RECOMMENDATION: keep the pieces in the
ramp, and give the VERDICT AXIS LABEL its status mark (the dot in the status hue beside failed,
passed, broken, as the tree and the table do) so the column says its verdict at a glance: a small
change (`improve-stacked-bars-axis-mark`), or into the polish change; the alternative (the pieces
in shades of the verdict's hue) costs the legend (two colours per series) and says degrees of
failed."

Then the brief this spec lane took (the master's, verbatim): "KEEP the pieces in the ramp (ruling
D-2 stands); give THE VERDICT LEVEL'S LABEL ITS STATUS MARK (the dot in the scheme-keyed status
hue beside the value, as the tree and the table do) in every form that labels a verdict level:
the stacked bars' axis labels, the counts bar's horizontal band labels, the compact table's key
cell, the pie's and donut's legend entries. The no-value group's mark stays muted. No other
colour changes."

What was seen (design 0): under a verdict FIRST the counts bar's stacked columns are stacked in
the categorical ramp, because the pieces are another level's series (the landed ruling of
improve-dashboards-2, fix round 5). It is right by the law and reads as the old defect at a
glance: nothing on the axis says the column is a verdict.

## What changes

1. **A verdict level's label wears its status mark** (design 1): the house's status dot (a round
   dot, the status dot's size; the hollow muted ring for `no-results`), beside the word, wherever
   a chart form prints a verdict level's own value — the counts bar's axis labels (stacked bars,
   horizontal bars, the 100% build, flat and under levels), the nested axis's band words and leaf
   labels (the grouped trend, the grouped quality stack, the grouped pie's horizontal bars), the
   table form's cells and the compact key cell's second line, and a pie's and donut's legend
   entries (whose swatch already is the mark).
2. **The dot is the tree's and the table's dot** (design 2): the status TEXT hue of the scheme
   (`TorStatusLabel`'s dot, the `--color-status-<word>-text` token), never a chart fill — on the
   light card five of six fills measure under 2.4:1 where every text hue clears 5.6:1. `no-results`
   wears the house's hollow muted ring: the same four marks as the house in every site, the master's
   ruling on the spec pre-review's F1 (design 2's THE RING ON CANVAS).
3. **The mark's value is its verdict level's own** (design 3): the level key decides, a joined
   label takes the verdict's own part, and the dot sits beside that part (leading the printed
   label where the neighbour law stripped it).
4. **The mute wins** (design 4): the no value group's label stays muted with no status dot; the
   compact key cell's own reserved value mutes the cell, not its second line.
5. **The pieces keep their colors** (the ruling): no series, bar, slice or swatch is recolored;
   the legend's swatch stays its slice's fill and gains no second mark (design 6).
6. **The text stays the bare word** (design 7): the category data, the tooltips, the legend's
   names and the model's strings are unchanged; the dot is a drawn shape, never a text
   character; it rides inside the label's slot (a word loses at most the dot's width; the
   overlap law reads the drawn label, so at the wide tiers a label with less than the dot's width
   of clearance to a shown neighbour may yield to it, as to a longer word); it scales with its
   label on a TV wall.

No server change, no migration, no new preference, no token and no palette value moves. One
comment sentence in `web/src/styles/statusPalette.ts` gains the one exception to "chart code
never reads `STATUS_PALETTE`" (the label's dot).

## Impact

- Web: `web/src/lib/dashboardCharts.ts` (the mark in `countsModel`'s and `bucketLeaves`' models,
  composed in `categoryAxisBlock` and `bandAxisBlock`; the table's second line in `bucketTable`),
  `web/src/components/dashboards/WidgetRenderer.vue` (the second line's parts),
  `web/src/components/dashboards/tvScale.ts` (the mark's box scales).
- Their specs under `web/tests/`: `dashboardCharts.spec.ts`, `dashboardChartForms.spec.ts`,
  `dashboardGroupedAxisRender.spec.ts` (as the engine draws it), `dashboardPieLegend.spec.ts`
  (as the engine draws it); the `board` cells of `keyViews.vis.ts` re-taken once.
- Docs: `DESIGN.md` (the dashboards' grouping bullet: the label law), `web/STYLEGUIDE.md` (the
  status anatomy's paragraph: the canvas mark and the second line),
  `docs-site/docs/guides/dashboards.md` (one sentence).
- Specs: `design-system`, one ADDED requirement. No delta in `web-ui-dashboards`: "A grouped
  value reads through its anatomy" and "The no value bucket on the board" hold as they read.
- The demo: the Quality template's "testRuns by verdict" tile wears the dot on every board that
  carries it.

## For the review's ruling (three readings, each recorded in the design)

- AX2, the dot's hue: the status text token (the tree's and the table's dot), with the chart
  fills' numbers beside it (design 2); `no-results` the house's hollow ring on canvas as in DOM
  (the master's ruling of 2026-12-08 on the pre-review's F1). The legend's swatch stays the
  slice's fill: on light one verdict shows two greens, the fill and the dot, as a capsule and a
  tree row do today.
- AX1, the reach: the nested axis's band words and leaf labels and the flat counts bar are IN,
  read from the ruling's "every form that labels a verdict level" (design 1).
- AX5, the second line: it stays the muted line R6.5 names and gains only the dot (design 5);
  `TorStatusLabel` whole would amend the standing requirement.

## Deferred, BLOCKED with the owner's words

Nothing of the ruling is deferred. Closed by it: the pieces in shades of the verdict's hue ("the
alternative ... costs the legend (two colours per series) and says degrees of failed"). Standing
elsewhere (design 12): ECharts' aria decals on the stacks (the owner's call of
improve-dashboards-2 design 13); the tooltips; a dot on the status axes and the status stacks'
table headers (statuses, not a verdict level); a unique compact key's missing parents (R6.5's
law); `STATUS_PALETTE`'s light skipped against its token (the micro-change's).
