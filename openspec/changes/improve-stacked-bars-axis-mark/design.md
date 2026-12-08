# Design: improve-stacked-bars-axis-mark

THE OWNER'S WORD (2026-12-08, verbatim): "Do as suggested". THE SUGGESTION is the master's
(`openspec/FOLLOWUPS.md`, the beat before the owner's word; carried verbatim in the proposal).
Register: product, a small change. Basis: the archived `improve-dashboards-2` (design 4: O3-B and
its fix rounds 5 and 6, the round-5 ruling "with the verdict FIRST the stacked bars' series keep
the ramp"; design 13: the owner's decals call), its requirement "A verdict-grouped chart wears the
status law"; `web/src/lib/dashboardCharts.ts` (`countsModel`, `renderPlot`,
`categoryAxisBlock`, `bandAxisBlock`, `bucketLeaves`, `pieLegend`, `leveledPieOption`,
`bucketTable`); `web/src/components/dashboards/WidgetRenderer.vue` (the table);
`ui/TorStatusLabel.vue` and `base.css`'s `.tor-status-dot`; DESIGN.md "Color semantics" (the
quiet presentations). Evidence: the master's own shot
(`~/.tmp-ci/idb2-opus4-shots/r56-vFirstRef-bars-light.png`), the palettes as they stand in the
tree, the charting library's source as installed (ECharts 6.1.0, zrender 6.1.0), and the contrast
numbers of design 2, re-derived by a script from those hexes on the card (`--color-bg-primary`:
`#f6f8f8` light, `#141b1b` dark; the same measure that reproduces design 4's 6.45, 9.73, 7.11 and
3.66).

## 0. What was seen

With `verdict` FIRST (two or three levels) `countsModel` takes level 1 as the axis and the deeper
levels as the series, and the series keep the categorical ramp (the round-5 ruling: level 1 is
the axis, the legend is shared across columns). So the column labelled failed is stacked in teal,
lime, blue and pink — the SHAPE of the original O3-B defect (a verdict in unrelated hues),
though every piece is a lifecycle (or an external ref) and the legend says so. The master saw it
on the light board, put it to the owner with a recommendation, and the owner ruled as
recommended. The alternative (the pieces in shades of the verdict's hue) costs the legend (two
colors per series) and says degrees of failed: closed.

## 1. The ruling as law: every form that labels a verdict level

A label that prints a verdict level's own value wears that value's status mark beside the word.
The sites, by builder:

| Site | The code that prints it | Today | This change |
|---|---|---|---|
| The counts bar's axis labels: stacked bars, horizontal bars, 100% (level 1) | `countsModel`'s `cats` through `renderPlot` → `categoryAxisBlock` | the bare word | the dot |
| The same, flat (`verdict` alone; the Quality template's "testRuns by verdict") | the same | the bare word beside a status-hued bar | the dot |
| The nested axis's band word (the grouped trend, the grouped quality stack, the grouped pie's horizontal bars) | `bucketLeaves`' bands through `bandAxisBlock` | the bare bold word | the dot |
| The nested axis's leaf label | `categoryAxisBlock`'s formatter over `leafLabels` | the bare joined words | ONE dot beside the verdict's own part |
| The table, wide: a verdict level's cells | `bucketTable`'s `statuses` → `TorStatusLabel` | the dot and the word (R6.4) | standing, pinned |
| The table, compact: the key cell's own value (the verdict last) | the same | the dot and the word (R6.4) | standing, pinned |
| The table, compact: the key cell's second line (the verdict above) | `cellSub` → `.wcell-sub` | a muted joined string | the verdict's dot before its muted word |
| A pie's and a donut's legend entry | `pieLegend`, the slices' fills | the swatch is the slice's fill: the status hue for a verdict level (the chart-status law) | standing, pinned; no second mark |

AX1, a reading recorded: the master's brief names four sites (the stacked bars' axis labels, the
counts bar's horizontal band labels, the compact table's key cell, the pie's and donut's legend
entries) under the words "every form that labels a verdict level". The nested axis's band words
and leaf labels are IN: they print a verdict level's own value exactly as the counts bar's axis
does, on the same widgets one form switch away (`verdict,lifecycle` as a trend: the band word is
"failed" over a status stack; `lifecycle,verdict`: the leaf is "failed" in every band), and a law
that stopped at the counts bar would leave the same word, unmarked, one switch away. So is the
FLAT counts bar by verdict (one grammar for one axis, whether or not a second level is added).
The alternative (the four sites alone) is closed.

## 2. AX2: the mark's hue is the status TEXT token, never a chart fill

The mark is the tree's and the table's dot: `TorStatusLabel`'s `.tor-status-dot`, 8px, whose
color is the scheme's `--color-status-<word>-text` (unstable `--tor-status-unstable-text`), a
`no-results` value taking unknown's. In DOM the table already prints it. On canvas the builders
read the live token the house's way, `chartVar(token, fallback)` — `noValueColor` reads the
muted token so, and the muted label color so — so the dot on canvas equals the dot in the tree
and the table in both themes by construction. The fallback (a host without the stylesheet: the
unit pins') is the scheme's status text hex.

WHY NOT THE CHART FILL, the hue the same value's bar or slice paints: the chart-status palette is
tuned as AREAS (the four laws of improve-dashboards-2 design 4; light keeps the owner's 2026-11-22
values by L-D), and an 8px dot is a mark on its card:

| Status | Text hue, light | on the card | Chart fill, light | on the card | Text hue, dark | Chart fill, dark |
|---|---|---|---|---|---|---|
| failed | `#b50f21` | 6.45 | `#b50f21` | 6.45 | `#ffaca5` | `#ffaca5` |
| broken | `#a23b38` | 6.12 | `#e68a80` | 2.37 | `#e68a80` | `#ad5b55` |
| passed | `#006f2d` | 5.95 | `#8ef2a0` | 1.28 | `#8ef2a0` | `#31bd58` |
| skipped | `#55647a` | 5.64 | `#c3cbd4` | 1.54 | `#c3cbd4` | `#677281` |
| unknown | `#7e22ce` | 6.55 | `#efbcff` | 1.48 | `#efbcff` | `#b367d2` |
| unstable | `#a04a06` | 5.67 | `#f59e0b` | 2.01 | `#f59e0b` | `#f59e0b` |

On light, five of six fills sit under 2.4:1 as a dot where every text hue clears 5.6:1. A passed
dot in `#8ef2a0` on `#f6f8f8` is a dot the eye must look for: the mark would fail its one job,
to say the verdict at a glance. The owner's 2026-11-22 word was about the chart FILLS ("the
color of the echart donut and bars for status"); the tree's and the table's dot has been the
text hue all along, and the ruling says "as the tree and the table do".

A consequence, named: a legend's swatch stays its slice's FILL (design 6), so on light the same
verdict shows the light fill in a donut's legend and the text hue as a bar's axis dot. That is the
house's standing fill/text split (a capsule's fill against `TorStatusLabel`'s dot), not a new
one. `styles/statusPalette.ts`'s header says chart code never reads `STATUS_PALETTE`: it was
written for marks, and gains the one exception, the label's dot (no value moves). The map's light
skipped (`#64748b`) is not the token's `#55647a` nudge: the map is this mark's fallback alone,
the token is read first; the mirror's repair is the micro-change's (design 12).

## 3. AX3: the mark's value is its verdict level's own, and it sits beside its own part

The mark routes exactly as a fill does (`pathStatus`): by the value at the verdict level among
the label's own parts, wherever that level sits, and the LEVEL KEY decides — the same words under
a level that is not the verdict level are categorical data and wear nothing. A label of ONE
level's value (a counts bar's level-1 word, a band word, a leaf of one deeper level, a legend
entry, a table cell) wears the dot before the word. A JOINED label (a leaf's deeper levels joined
` · `, the compact table's second line joined ` › `) wears ONE dot, beside the verdict's OWN
part: "b1 · ● failed", never "● b1 · failed" (the dot before "b1" would read as the build's).

## 4. AX4: the mute wins

The no value group's label stays what it is: the muted word, and no status mark. A label whose own
parts carry the reserved key at ANY level mutes whole (fix round 6's law) and wears no dot even
when its parts also carry a verdict value ("no value · failed"): the group's mark mutes in every
form, and a status dot on a muted label would be the scheme-keyed color that group never takes.
A reserved VERDICT value is no status (`groupValueStatus` answers null for the empty string).

## 5. AX5: the second line stays muted and gains the dot

The compact table's key cell is the LAST level; under a verdict FIRST the verdict reaches it only
through the second line (R6.5: the levels above a repeating key). There a verdict level's part
gains the status DOT before its word — the house's own `.tor-status-dot` (`TorStatusLabel`'s;
`RunSwitcher.vue` wears the same class), `aria-hidden`, in the status text token — and the line
stays what the standing requirement calls it: a second, MUTED line. The alternative
(`TorStatusLabel` whole, the word in its status color inside the line) would amend that
requirement's text, a MODIFIED block this change does not carry, and lift a secondary line over
its own key; the primitive is untouched either way. The key cell's own value (the verdict last)
and the wide table's cells stand as R6.4 left them: this change pins them and moves nothing.

## 6. AX6: the legend's swatch is the mark, and there is no second one

A pie's and a donut's legend entry names a slice, and its swatch is that slice's fill (ECharts'
legend takes the first series whose data carries the entry's name: the inner ring's slice for a
two-ring donut, the slice itself for a flat pie). For a verdict level the fill is the status hue
by the chart-status law, so the entry already wears a 12px status-hued mark beside the bare word,
as the table's cells do. It changes in nothing: the swatch stays the FILL (design 2's
consequence), no second mark is added, and the reserved entry stays muted in swatch and text.

## 7. The text stays bare, the mark is drawn, and it costs nothing its label had

- THE TEXT. The model's strings (`cats`, `leafLabels`, the bands' labels, the legend entries'
  names) stay the bare words: the neighbour law strips prefixes on words, the standing pins and
  the tooltips compare words. The tooltip's heading is the raw category (ECharts 6.1.0 hands the
  counts plot's tooltip the scale's label of the category, `getValueLabel` in its tooltip view),
  never the axis label's formatter: the mark cannot reach it.
- A DRAWN SHAPE. Never a text character standing for an icon (the house's law, R7.3's "never a
  text `+`"). The engine's rich text draws it: a fragment with its own `width`, `height`,
  `backgroundColor` and `borderRadius` and no glyph — zrender 6.1.0's `parseText` honors a
  fragment's own width and background, and truncates token by token inside the label's width.
  The precedent on the same axis block is the run label's `nameRich` (a formatter and its `rich`
  styles under the same truncation cap); a value composed into rich markup rides `richSafe`'s
  law (a brace never opens a style).
- THE SLOT. The mark rides inside its label's slot: the label's block stays as wide as it was, so
  the overlap law hides no label that printed before, and a word gives up the mark's width at
  most (the compact tier's first-and-last law reads the slot, not the text, and is untouched).
  zrender clears a token of an explicit width before it cuts the next one: a slot too narrow for
  both loses the dot first, never more of the word than the slot itself cuts.
- THE BAND ROW keeps its law: `leafLabelExtent` reads the leaf block as built (its `rotate` and
  its `width`), so the band words stay clear of the leaves at every rotation tier; the block
  keeps its width, so the number holds too. A rotated label turns as one block: the dot leads
  the word in the reading direction.
- THE TV SCALE. `tvScale`'s walk multiplies `fontSize`; the mark's box scales with it, so a TV
  wall's dot keeps its proportion to a 15px word.

## 8. Options, closed

(a) The pieces in shades of the verdict's hue: the master's own alternative, closed with the
ruling (two colors per series in the legend; "degrees of failed"). (b) The mark in the chart
fill: closed by design 2's numbers. (c) ECharts' aria decals on the stacks: the owner's call of
improve-dashboards-2 design 13, standing, not opened here. (d) The four named sites alone: closed
by AX1. (e) `TorStatusLabel` whole in the second line (a status-colored word inside it): closed
by AX5. (f) A dot on the single-run verdict pie's status axis and the status stacks' table
headers: not a verdict LEVEL, never marked (the status series are named by their legend swatches
and their column words): design 12.

## 9. Zones (disjoint; one owner per file)

| Zone | Files |
|---|---|
| AXM (the mark) | `web/src/lib/dashboardCharts.ts`, `web/src/components/dashboards/{WidgetRenderer.vue,tvScale.ts}`; their specs `web/tests/{dashboardCharts,dashboardChartForms,dashboardGroupedAxisRender,dashboardPieLegend}.spec.ts`; the `board` cells of `web/tests/visual/keyViews.vis.ts` re-taken once |
| AXM-D (docs) | `DESIGN.md`, `web/STYLEGUIDE.md`, `docs-site/docs/guides/dashboards.md` |

BORROWED, one comment sentence and no value: `web/src/styles/statusPalette.ts` (its header's
"never STATUS_PALETTE"). Untouched by name: every `components/ui/` primitive (the table prints
through `TorStatusLabel` as it is), `base.css`, `brand.css`, the palettes' values, the report,
the Test runs list's group head, the builders of the run trends and the metric line.

## 10. Pins, and the mutants that must red them

Behaviour first; the mechanics are the implementer's. Each pin's mutant, named after "red",
fails it.

1. Scenario 1 and 2 (the counts bar): under `verdict,lifecycle` in bars, horizontal bars and
   percent, and under `verdict` alone, in each scheme, every level-1 label of a verdict value
   carries a mark whose fill is the text hue (failed `#b50f21` light, `#ffaca5` dark; passed
   `#006f2d`, `#8ef2a0`; unstable `#a04a06`, `#f59e0b`; `no-results` unknown's `#7e22ce`,
   `#efbcff`); `cats` and `leafLabels` are the bare words; each series' color equals the
   categorical ramp's entry it wore; the legend data is unchanged. Red: the mark dropped (the
   banded call; the flat call); the hue read through `statusColor` (light passed `#8ef2a0`);
   the scheme ignored (dark reads light); the mark written into `cats`.
2. Scenario 3 (the nested axis): under `verdict,lifecycle` the band labels carry the mark and no
   leaf does; under `lifecycle,verdict` the leaves do and no band does; under
   `lifecycle,verdict,build` and `lifecycle,build,verdict` every leaf carries ONE mark, at the
   verdict's part (the first and the second). Red: the band branch dropped; the leaf branch
   dropped; the joined text consulted (the three-level leaves carry none); the mark pinned to the
   label's start (the last order reds).
3. Scenario 4 (the level key): a registry field answering "failed" and "passed" labels without a
   mark, in every builder. Red: the word decides.
4. Scenario 5 (the mute): "no value · failed" and the verdictless leaf's "no value" muted, no
   mark; the counts bar's "failed" label marked beside its muted piece. Red: the status test
   run before the mute.
5. Scenario 6 (the table): `widgetTable` at the compact tier under `verdict,build` answers the
   second line's parts with the verdict's palette word on its own part and null on the build's;
   the mounted renderer prints the status dot (`.tor-status-dot` in the verdict's class,
   `aria-hidden`) inside `.wcell-sub` before the verdict's part, the `›` join and the line's
   muted color kept; the cell's title is the whole path; under `build,verdict` the key cell's
   `TorStatusLabel` stands (pin 22 of improve-dashboards-2). Red: the second line left a joined
   string; the verdict's word re-colored (the line no longer muted).
6. Scenario 7 (the legend): the donut under `verdict` and under `verdict,lifecycle`: the legend's
   names are the raw keys, the slice each entry names carries the scheme's chart-status entry,
   and as the engine draws it (the SSR harness of `dashboardPieLegend.spec.ts`) the swatch beside
   "failed" is filled with that entry and no shape but the swatch sits beside the word; the
   reserved entry's swatch is the muted neutral. Red: a second mark added; the swatch re-hued to
   the text hue.
7. Scenario 8 (as drawn, the SSR harness of `dashboardGroupedAxisRender.spec.ts`): the words are
   the bare verdict words; each has exactly one shape in the failed text hue; every category's
   word draws at a compact width where the slots are tight; no word is cut further than the
   mark's width against the same option with its mark stripped; every label lies inside the
   chart; the band words clear the leaves at the flat, 45 and 90 tiers. Red: a "●" in the
   formatter (the words carry it); the block widened by the mark (a neighbour hidden at the
   compact width); the dot kept where the slot cannot hold both (the word cut past the slot's
   own cut).
8. Scenario 9: a run trend, a quality stack, a metric line, the single-run verdict pie's
   horizontal bars and a board grouped by a non-verdict level carry no mark in any builder. Red:
   the word deciding on the status axis.

## 11. The UI review's oracle (opus)

Sheets, both themes, localStorage cleared: the Quality template's "testRuns by verdict" tile in
Bars, Horizontal bars and Donut; a board grouped `verdict,lifecycle` in stacked bars, horizontal
bars and 100% (the owner's shot's before pair); `lifecycle,verdict` as a trend in stacked and
horizontal bars; `lifecycle,verdict,build` and `lifecycle,build,verdict` (the mark beside its own
part); the two-ring donut with the verdict first; the compact table at 390 under `verdict,build`
and `verdict,lifecycle`; a run with no lifecycle under `lifecycle,verdict` (the muted leaves);
a tile dense enough to turn the labels 45 and 90 degrees; the TV board at the 1.25 scale; 390
flat. Pass when: every verdict label shows its dot in the tree's hue (a dot beside "failed" in
the failed red reads at a glance, beside "passed" in the passed green); no piece, slice, swatch
or series changed color; the same labels print as before and none overlaps; the tooltips and the
legends read the bare words; the muted group shows no status dot. Tiers: glm-5.3-flash
did-it-render, sonnet the component states, opus the surface audit and the pair evidence.

## 12. Not in this change

The pieces' hue under a verdict level 1 (closed by the ruling). The aria decals (design 13). The
tooltips (their headings and markers as they stand). A dot on the single-run verdict pie's status
axis and the status stacks' table headers (statuses, not a verdict level). A UNIQUE compact key
under a verdict first: it carries no second line (R6.5's law), so the compact table names no
verdict for that row beyond the cell's title — an observation for the polish change, not a
finding. `STATUS_PALETTE`'s light skipped against the token's nudge (design 2; the
micro-change's). The report's donut and the CSS `-chart-fill` tokens (design 13 of
improve-dashboards-2).
