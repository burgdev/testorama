# Design: fix-dashboards-band-row

## 0. The words, and the three rulings

The master's brief and steer are the proposal's ("Why"), verbatim. The
rulings, carried as this change's law:

- **A1, the band row sits below the leaf row.** The band axis of a
  vertical grouped plot takes an `offset` equal to the leaf labels'
  drawn extent below their axis line (the label margin plus the label
  block's height at the rotation the leaf axis resolves). The band words
  print one label margin under the leaves. The plot pays the row.
- **A2, the add picker's "No grouping" clears every level.** `onAdd`'s
  `'none'` writes the empty grammar; the host's write law does the rest.
  The picked state of the add picker's rows reads the active grouping.
- **G, the trigger wears the `chart-form` glyph.** ONE name, registered
  by this change for Lucide's `ChartNoAxesCombined` (a package glyph,
  never a custom icon; never an entity's, never a widget type's); one
  glyph for every form.

What binds and does not move: DESIGN.md "Dashboards" (the charts'
language), the compact chart-axis law, the labels' neighbour law, the
band rules, `web-ui-dashboards`' "The board groups in up to three
levels" (its two tiers, the rule between bands), the design-system's
"Grouping levels are one primitive" and "The chart form switch pattern"
(each MODIFIED by this change's delta alone, and only where this design
says: the add picker's row; the trigger's glyph and its one sentence).
Allure has no dashboard charts (the allure-parity skill: dashboards are
deliberately ours), so there is no parity pair; the oracle is the
landed board itself, BEFORE against AFTER.

## 1. A1: the mechanism, by symbol

**Today.** `bandAxisBlock` (`web/src/lib/dashboardCharts.ts`) returns a
second category axis with the leaf axis' own data, `position: 'bottom'`,
no `offset`, its labels at `interval: 0` through a formatter that names
each band at its centre leaf only. `renderPlot` puts it at `xAxis[1]`
beside the leaf axis (`xAxis[0]`), under one `grid` with
`containLabel: true`.

**Why they share a line (ECharts 6.1.0, read in the package).**
`coord/cartesian/cartesianAxisHelper.js`'s `layout(rect, axisModel)`
places an x axis at `rect.bottom + offset` (`posBound = [rect.top -
offset, rect.bottom + offset]`; `offset` defaults to 0). Two bottom
axes with no offset stand on the grid's bottom edge, and their labels
print at the same `axisLabel.margin` (ECharts' default, 8) below it: one
row. The grid's containment is `coord/cartesian/Grid.js`'s `resize`:
with `containLabel` set and `LegacyGridContainLabel` NOT registered
(`echartsCore`'s frozen `REGISTERED` carries twelve entries and not
that feature), it takes `layOutGridByOuterBounds`, which measures every
axis label's rect under its computed transform
(`label/labelLayoutHelper.js`, `computeLabelGeometry`: `out.rect` is
the local rect under the label's transform, the axis group's offset
included) and shrinks the grid by the deepest overflow. Today the
deepest overflow is one row: 8 + 12 = 20 px under the plot.

**The fix.** The band axis takes `offset = leafExtent`, where
`leafExtent` is the leaf labels' extent below their own axis line as
the leaf axis draws them, READ FROM THE LEAF BLOCK `categoryAxisBlock`
builds (its `rotate` and `width`, through `categoryAxisLabel`), so the
two can never disagree. With `m` the label margin (8) and `h` the label
font's line height (the axis label size, 12; the live rect reads 12):

| the leaf axis resolves | the label block below the line | `offset` |
|---|---|---|
| `rotate: 0` (flat, or the compact and tile budget) | one line, `h` | `m + h` = 20 |
| `rotate: 45` | the box `w × h` turned 45 degrees | `m + (w + h) · sin 45°` = 101 at `w` = 120 |
| `rotate: 90` | the box on end | `m + w` = 128 at `w` = 120 |

`w` is the leaf label's truncation width (the 120 cap, never a measured
string): no printed leaf is wider than it, so the measure is an upper
bound by construction. The band words then print at `grid.bottom +
offset + m`: the gap between the leaf row and the band row is `m`, the
band axis's own label margin. The containment does the rest: the band
labels' rects lie `m + h` below the leaf extent (a second row), and the
grid's bottom rises by that row plus whatever the measure
over-reserves (nothing at the flat tier; the cap's surplus at a rotated
one).

**Measured on the demo's own chart instance (evidence.md, the live
simulation: the page's `setOption`, no server write).**

| cell | plot height before | after | leaf row | band row | the gap | overlaps |
|---|---|---|---|---|---|---|
| `verdict › PLATFORM`, 1440, `offset` 20 | 268 | 248 | y 286 to 298 | y 306 to 318 | 8 | 0 (was 1) |
| `verdict › PLATFORM`, 390, `offset` 20 | 244 | 224 | y 262 to 274 | y 282 to 294 | 8 | 0 (was 1) |
| `PLATFORM › run ref`, 1440 (45 degrees), `offset` 101 | 191.6 | 167 | to y 291.3 | y 306 to 318 | 14.7 | 0 (was 6) |
| the same cell, the 90-degree measure (128) | 191.6 | 140 | to y 264.3 | y 306 to 318 | 41.7 | 0 |

The last row is why the measure follows the RESOLVED rotation: the
90-degree number at 45 degrees buys a 42 px hole and 27 px of plot.
Nothing reads off-canvas after the fix: the band row ends at the canvas
bottom, as the leaf row did before (the containment's own edge; the
widget body's padding is outside the canvas).

**Unchanged by construction.** The band rules ride the band axis's
`splitLine`, which `CartesianAxisView`'s `axisElementBuilders.splitLine` draws over `gridModel
.coordinateSystem.getRect()`, not over the axis line: the offset moves
no rule (the F4 pin stays green). The horizontal form keeps `position:
'right'` and no offset: its band words sit at the plot's right edge,
beside the leaf labels on the left, never under them. A vertical band axis rides
only the grouped verdict trend and the quality stack (the status-stacked
widgets, whose leaf labels are plain text: the grouped builders pass no
run render); the grouped counts bar and the pies take level 2 as series
or rings and carry no VERTICAL band axis; the grouped pie's `horizontal-bars` form renders through `renderPlot` with its bands and takes the horizontal one (`position: 'right'`, no offset), as every horizontal form does.

**Rejected.** (a) A rich-text leaf label carrying the band word as a
second line on the centre leaf: at 45 and 90 degrees the whole block
turns and the band word prints sideways; and `width` truncation is per
block. (b) A fixed `grid.bottom`: it cannot know the leaf row's height
(the rotation, the truncation width, the compact slot), and a wrong
constant clips or wastes. (c) A per-character width estimate for the
rotated block: it can under-reserve on wide glyphs (the rotation
heuristic's 7 px a character is an average: digits and capitals run
wider), and the overlap
would return for a rare label; the pin's word is "never". (d) A canvas
text measurer threaded through `ChartContext`: exact, but a new seam in
every builder for a P1 whose data (long references at the cap) makes the
cap and the truth agree within a few pixels. If a real board shows the
hole of the last measured row, (d) is the follow-up, not this change.

## 2. A2: the mechanism, by symbol

`TorGroupLevels`'s `onAdd(value, source)` answers `'dimension'`
(`appendLevel`) and `'gallery'` (`parseLevels(value)`). The ruling adds
the third: `'none'` writes `serializeLevels([])`, the empty grammar, as
the row's own words say ("One flat list, no groups") and the landed
design's click table promised ("Clear 1 (from 2)"). The host's write law
is untouched and does the rest: `DashboardFilterBar`'s `setGroupBy('')`
deletes the key on a board that declares no grouping and writes an
EMPTY `group_by` on one that declares one (the quick vars' write law);
the Test runs list writes its own URL as it does for the chip's remove
button; the builder's settings panel, the third host, maps `''` to an absent `groupBy` in its setter, as it does for the chip's `x`. At three levels the row is not offered (the field list steps
aside, the existing law): a level leaves by its `x` or by a gallery pick.

**The picked state.** The add host pins the picker's `model-value` to
`''` (`TorGroupLevels`'s template) and passes `levels`. Inside
`TorGroupByPicker` every picked comparison reads `modelValue`: the none
row (`picked: !modelValue`, always true there: the finding's second
symptom) and the gallery rows (`p.groupBy === modelValue`, never true
while the active grouping IS that preset). The ruling: ONE active value
in the picker, `levels` serialized when the host passes a list, else
`modelValue`; the none row's and the gallery rows' picked comparisons read it (a preset IS a whole list). The dimension rows keep `modelValue` (a dimension is one level, not the list: in the add picker none reads picked, as today). A chip's picker
(`mode="replace"`, no list) keeps `modelValue`: its row is never picked
for a chip (a chip always holds a level) and its "No grouping" still
removes that level. A host of one dimension (no list) is unchanged.

## 3. G: the glyph

**The law.** `glyphLaw 2` scans `web/src` for the four audited entity
literals as icon values; `name="charts"` is one
(`ENTITY_GLYPH.dashboards`), and its message names the alternative:
"pick a non-entity glyph".

**The registry, read right (the spec review's correction, R1).** A name
maps to its SVG source in `TorIcon.vue` alone (the `ALLURE` and `LUCIDE`
maps; `lib/glyphs.ts` imports no icon package and holds the CONCEPT
maps: the entities' and the defect states'). Allure's `lineCharts*`
family in the pinned 3.22.1 set has TWO members: the bar-chart square
(`charts`, the entity's) and the timeline (`timeline`: the Activity
tab's glyph and the report's transitions'). No registered chart-family
glyph is free of a concept: `pie` is the builder palette's `verdict-pie`
widget type (`WidgetPalette.vue`'s `TYPE_ICON`, rendered through
`:name="TYPE_ICON[t.type]"` at 16 px, a binding a literal grep misses),
`activity` is `metric-line`'s, `gauge` the KPI tile's, `rows` the counts
bar's. No form menu offers a pie (`chartForms.ts`: bars, horizontal
bars, percent, lines, area, steps, donut, table). The first brief's
premise ("one of the registered chart glyphs no entity uses") is false
for every candidate, and the trigger is ICON-ONLY (its label is
`aria-label`): a sighted viewer would read a pie on a stacked bar,
beside a palette that wears that pie for "Verdict pie" (one glyph, two
concepts).

**The ruling (the master's, the fix round): `chart-form`.** ONE name,
registered by this change: `'chart-form'` maps to Lucide's
`ChartNoAxesCombined` in `TorIcon.vue`'s `LUCIDE` map, imported from
`lucide-vue-next` (the pinned 0.552.0 set exports it), its comment
citing this change. The glyph is a mixed-form chart, five bars
under a trend line: the switch's meaning (the chart's FORM,
every form by one mark). A package glyph registered by name, the
registry's own way: never a custom path (the icon laws forbid custom
icons); never an entity's mark; never a widget type's; one glyph for
every form, never one per form. The registration line is
`'chart-form': ChartNoAxesCombined,`. `lib/glyphs.ts` is untouched (no
map of its own takes it: the name is neither an entity's nor a defect
state's; DESIGN.md "One path", L24: the icon packages are imported in
`TorIcon.vue` alone). The stroke law holds by the branch (the Lucide
path passes `absolute-stroke-width`: 1.5px, non-scaling), and the
chevron beside it is Allure's, as before.

**The base sentence, MODIFIED.** `design-system`'s "The chart form
switch pattern" said "No new icon SHALL be registered for a chart form",
on the premise that a fitting registered glyph exists. That premise is
gone (`charts` is the entity's; `pie`, `activity`, `gauge` and `rows`
are widget types'), so this change MODIFIES the requirement: the
trigger's glyph SHALL be the registered `chart-form`, a NAME registered
for an installed Lucide glyph under the icon laws (Allure has no chart-form concept; Lucide carries it, by the one path), never a custom
icon, never an entity's and never a widget type's mark, worn by every
form alike. The owner's ruling: it reverses an archived sentence,
recorded below.

**Rejected: the law's allowlist (path 2).** One commented entry in
`glyphLaw 2`'s `ALLOWLIST` for `WidgetRenderer.vue`'s `charts` (the
chart's FORM, never the Dashboards entity) would keep the trigger and
move no doc line; the master REJECTED it: it would weaken the law's scan
(the audited literal would stand on the very surface the audit reads,
by exception). `glyphLaw.spec.ts` stays UNCHANGED, its allowlist as it
is.

**The correction of record.** The archived change's design
(`2026-12-06-improve-dashboards`, design 3, "wearing the REGISTERED
`charts` glyph and a chevron"), its tasks line ("the `charts` glyph")
AND its requirement's sentence "No new icon SHALL be registered for a
chart form" are corrected HERE, by this change; the archived change is
never edited. `DESIGN.md` "The switch" and `web/STYLEGUIDE.md` "The
chart form switch" take the new name.

**The re-confirmation (A6).** G is a logic change: its fix round takes
opus's re-confirmation, the one batched ask of the review's record (the
defect and its path). A-1 and A-2 take none: both are verified in the
package's sources and measured live at every tier.

## 4. The pins and their mutants

Behaviour first; the mechanics are the implementer's (A4). Each mutant
is run on a scratch copy and is RED where the table says.

| # | The pin | Mutant | Red on |
|---|---|---|---|
| P1 | DRAWN (ECharts' SSR SVG renderer, the `dashboardGroupedAxisRender.spec.ts` class), a grouped trend of two or more bands with the leaves flat (`verdict › PLATFORM`), read from the display list's text rects: (1) no band word's rect intersects a leaf label's rect; (2) the band row starts one label margin below the leaf row (8 px, within two pixels: the pin's text metrics are the renderer's); (3) every label rect ends inside the chart's height | the `offset` removed | P1 (1) |
| | | the margin dropped from the measure (the offset = the line height: the rows touch) | P1 (2) |
| | | the containment dropped for a fixed `grid.bottom` of one row (20: the room the grid paid before the fix) | P1 (3) |
| P2 | DRAWN, the rotated tier: the leaves at 45 degrees and at 90 (`PLATFORM › external_ref`, the width forcing each), on labels that fill the truncation width: (1) and (3) as P1; (2) the gap is the label margin within one line height (the measure follows the RESOLVED rotation) | the offset removed | P2 (1) |
| | | the flat measure at every rotation (20) | P2 (1) |
| | | the 90-degree measure at 45 degrees | P2 (2) |
| P3 | The band rules stay: the F4 pin (one rule at the band boundary, in the band-rule color) and F5 (the leaves' tails, the bands' names) green as they are | no new mutant: these ARE the net | any regression |
| P4 | UNIT (`torGroupLevels.spec.ts`): from `verdict,PLATFORM`, the add picker's "No grouping" row emits `''`; from one level, the same; the control then reads "Group by: None" | the `'none'` branch removed from `onAdd` | P4 |
| P5 | BOARD (`dashboardGrouping.spec.ts`): a board without a document grouping at `?group_by=verdict,PLATFORM`: the add picker's row drops the key and Reset hides; a board whose document groups by `env.os`: the row leaves `group_by=` empty and Reset shows | the `'none'` branch removed | P5 |
| P6 | UNIT: the add picker's "No grouping" row wears `picked` at zero levels and not at one, two or three; a gallery row (a favorite or a recent entry) whose grouping equals the level list wears `picked`; one that differs does not; a chip's picker never marks the row | `picked: !modelValue` (the tip) | P6 |
| P7 | The glyph: `glyphLaw 2`'s "no file names an audited entity literal" is green with NO allowlist entry added; `chart-form` is registered (the `LUCIDE` map maps it to a component) and the trigger renders `name="chart-form"`; the name is in no `ENTITY_GLYPH` value and in no `WidgetPalette` `TYPE_ICON` value | `charts` back on the trigger | P7 (the entity clause) and glyphLaw 2 (one offender) |
| | | `pie` on the trigger | P7 (the palette clause: `pie` is `verdict-pie`'s) |
| | | an unregistered name | the registry's reference pin |
| | | the `LUCIDE` entry removed | the registry's reference pin (the trigger's name no longer resolves) |
| P8 | The form switch's suites green as they are (the trigger, the menu, the keyboard, the persistence, the reveal) | no new mutant: these ARE the net | any regression |

The moved pin: none. `dashboardGrouping.spec.ts`'s "the + picker
appends" keeps its selector (`board-group-by-add`).

## 5. The UI review's oracle (opus, on the pairs)

The cells, on the demo's board (`examples-huge`, "Last test runs"): 1440
light and dark, 390 light and dark; `?group_by=verdict,PLATFORM` (flat)
and `?group_by=PLATFORM,external_ref` (45 degrees; 1440 alone, the
compact tier never rotates); the add picker open at two levels (1440
and 390); the form trigger hovered (1440) and at rest (390), light and
dark. A fresh context per shot, localStorage cleared, reduced motion.
BEFORE on the tip, AFTER on the fix. The reading: the band words bold on
their own row under the leaves, one label margin below (8 px), centred
over their bands, the rule between bands unchanged; the plot shorter by
the row and no bar narrower; at 390 the same in the compact slot; the
picker's row unpicked at two levels, the gallery's active row picked;
the trigger's glyph the combined chart (`chart-form`) at 14 px,
legible (its bars and its line), its box, hit area, label and reveal
unchanged. Evidence tiers per the design skill: sonnet for the component
check, opus for the pairs.

## 6. Zones and the order

One lane, one zone (the change is three one-line causes, one registry
line, their pins and four doc lines):

| Zone | Files |
|---|---|
| BAND | `web/src/lib/dashboardCharts.ts`, `web/src/components/filter/{TorGroupLevels,TorGroupByPicker}.vue`, `web/src/components/dashboards/WidgetRenderer.vue`, `web/src/components/ui/TorIcon.vue` (the `LUCIDE` map's ONE entry and its import), `web/tests/{dashboardGroupedAxisRender,torGroupLevels,dashboardGrouping,dashboardChartFormSwitch}.spec.ts`, `DESIGN.md` (the dashboards' "The switch" bullet), `web/STYLEGUIDE.md` ("The chart form switch"), this change's directory |

Read-only neighbours: `web/tests/glyphLaw.spec.ts` (the acceptance;
never edited to pass, its allowlist untouched),
`web/src/lib/glyphs.ts` (the concept maps untouched),
`web/tests/torIconRegistry.spec.ts` (never edited: its lower bound holds
with one more Lucide name), `web/src/lib/echartsCore.ts` (the
frozen `REGISTERED`), `web/src/components/dashboards/DashboardFilterBar.vue`
(`setGroupBy`'s law is used, not changed), `docs-site/docs/guides/dashboards.md`
("chart icon" stays true), the visual baselines (the `board` pair at
the wide tier: the trigger rests at `opacity: 0`; no baseline groups a
board). SHARED by the master's call: `TorGroupLevels.vue` with
`fix-micro-2026-12-06`'s item 12 (a comment, an A8 fold at the micro's
landing: whichever lands second rebases the one line); `DESIGN.md` and
`web/STYLEGUIDE.md` by section with `unify-defects-runs-anatomy` (ours:
the dashboards; theirs: the page anatomy). `unify` names
`TorGroupByPicker.vue` untouched. The map's historical owners (S1b for
`dashboardCharts.ts`, S6b for `components/filter/**`, DONE for `components/ui/**`, `TorIcon.vue` among them) are landed. The
master runs `just check-design-zones` at the dispatch.

## 7. Risks

- [The cap over-reserves under short rotated leaves] Bounded and
  measured: under 7 px at the cap's neighbourhood (the 45-degree row of
  design 1; the last row there shows the cost of the WRONG tier, not of
  the cap). Rotation
  on the group axis comes with many or long leaves (references at the
  cap), where the cap and the truth agree. A real board with a visible
  hole is the follow-up (d), with its number.
- [The SSR pin's text metrics differ from the browser's] The pin's
  clauses are order and containment, not pixels: a taller SSR line box
  narrows the gap and never reverses the order unless it exceeds the
  offset; the implementer sets the line-height constant from the font
  size the theme sets and reads the pin green before the fix round.
- [The picked state in a host of one dimension] Unchanged: no list is
  passed, `modelValue` is read as today (the `dashboardGrouping.spec.ts`
  and `torGroupLevels.spec.ts` pins of the single-picker hosts stay
  green).
- [`chart-form` reads small at 14 px] Lucide's combined chart draws
  five bars and a trend line on the 24 grid; at the ladder's 14 rung
  (the trigger's size) the bars stand some 2.3 px apart, centre to
  centre, at the 1.5 stroke. The trigger's label names the form for a
  screen reader; the glyph says "a chart, its form to pick". Read on
  the UI review's hovered-trigger pair (1440) and at rest (390), both
  themes. If it reads as noise, the NAME stays and the question of its
  SOURCE is a ruling of the design system's own (another package glyph
  by name; never a custom icon, never an entity's, never a widget
  type's).
