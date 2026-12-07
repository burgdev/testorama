# Fix the band row over the leaf row, the add picker's "No grouping", and the chart-form trigger's glyph

## Why

THE MASTER'S WORDS (the brief and the steer of 2026-12-07, verbatim,
carried as spec content):

> A-1 (P1): with a two-level grouping (verdict then PLATFORM) the BAND
> LABEL PRINTS OVER A LEAF LABEL ("failed" over "linux" at 1440 and 390):
> `bandAxisBlock` in `web/src/lib/dashboardCharts.ts` puts a second bottom
> axis with no `offset`, so both label rows share one line: THE FIX: offset
> the band axis by the leaf labels' height (a pin that fails if the offset is
> removed: a drawn pin through ECharts' SVG renderer like the band-rule pins).
>
> A-2 (P2): the "No grouping" row in the add picker does nothing (`onAdd`
> ignores 'none'): THE FIX: 'none' clears every level (its pin and mutant).
>
> (the steer) `web/tests/glyphLaw.spec.ts`'s "glyphLaw 2: no file names an
> audited entity literal as an icon value outside glyphs.ts/TorIcon.vue" fails
> on `web/src/components/dashboards/WidgetRenderer.vue` line 454:
> `name="charts"` (the chart-form trigger wears the registered `charts`
> glyph, which is the audited entity literal of the DASHBOARDS entity:
> `ENTITY_GLYPH.dashboards = 'charts'`). THE MASTER'S RULING: the chart-form
> switch is not the dashboards entity: per the law's own alternative, PICK A
> NON-ENTITY chart glyph from the registry (`web/src/lib/glyphs.ts`: one of
> the registered chart glyphs no entity uses, e.g. a line or column glyph
> that exists there; NEVER a new glyph: the icon laws forbid custom icons),
> update the trigger's name, its spec expectations and the accessible name
> if they name the glyph, with the glyph law's own pin green as the
> acceptance (and its mutant: `charts` back). Record in this change's
> proposal that the archived dashboards design's sentence "the registered
> charts glyph" is corrected here (the archived change is never edited).

THE MASTER'S RULING ON G (the spec fix round of 2026-12-07, verbatim,
carried as spec content; it supersedes the steer above for G alone):

> for G THE MASTER'S RULING: PATH (1): register ONE Lucide package glyph
> BY NAME, `chart-form` → Lucide's `ChartNoAxesCombined` (a mixed-form
> chart: the switch's meaning), in `web/src/lib/glyphs.ts` per the
> registry's own way (the pinned Lucide set: never a custom path), the
> trigger wears it, and the design-system requirement "The chart form
> switch pattern" is MODIFIED by this change so that its sentence "No new
> icon SHALL be registered for a chart form" reads (exact wording yours,
> the meaning fixed): the switch wears the registered `chart-form` glyph,
> a package glyph registered by name; never a custom icon; no glyph per
> form. Record in the proposal that the archived dashboards design's "the
> registered charts glyph" and its no-new-icon sentence are corrected
> here (the archive is never edited). The pin: glyphLaw 2 green and
> `chart-form` registered and rendered by the trigger (its mutant: the
> trigger back on `charts`). PATH (2) (an allowlist entry for `charts`) is
> REJECTED: it would weaken the law's scan. OPUS RE-CONFIRMS G (A6): say
> so in the proposal.

The file, by the registry's own way (the ruling's own words): a name
maps to its SVG source in `web/src/components/ui/TorIcon.vue`'s `LUCIDE`
map ALONE; `web/src/lib/glyphs.ts` imports no icon package (DESIGN.md
"One path", L24) and holds the concept maps (the entities', the defect
states'), none of which takes this name. The registration line is
`'chart-form': ChartNoAxesCombined,` in `TorIcon.vue`; `lib/glyphs.ts` is
untouched.

The three findings come from opus's re-confirmation of the landed
`improve-dashboards` (`b4a617ca`; the record
`_work/briefs/reconfirmation-2026-12-07-big-opus.md`, its A-1 and A-2) and
from the master's full web check on the landed tree `7884e948` (298 files,
4410 tests green, ONE red: item 3). All three are reproduced on the demo
(`http://127.0.0.1:8670`, GETs and the board's own widget-data read batch
only; `evidence.md` carries the readings, the scripts and the PNGs are
transient under `$HOME/.tmp-ci/band-spec/`, the `.parity/` class).

**A-1, the band row (P1).** On the demo's board `examples-huge` / "Last
test runs" at `?group_by=verdict,PLATFORM`, the verdict trend's axis reads
"darwin", then "failed" printed BOLD over "linux", then "windows": at 1440
the band word's rect (x 595.5 to 628, y 306 to 318) lies over the middle
leaf's (x 598.5 to 625, y 306 to 318); at 390 both rows share y 282 to 294.
Under `?group_by=PLATFORM,external_ref` (twelve leaves at 45 degrees) each
band word sits on its neighbours' rotated labels (six intersections). The
mechanism, in two lines: `bandAxisBlock` adds a second x axis at
`position: 'bottom'` with no `offset`, and ECharts lays a bottom axis on
the grid's bottom edge plus its offset (`cartesianAxisHelper`'s `layout`),
so both axes stand on one line and print their labels in one row, the band
word at its band's centre leaf, on top of that leaf's label. The grid's
label containment then reserves one row (`Grid`'s `resize`, 6.1.0).

**A-2, the add picker's row (P2).** On the same board at two levels, `+`
then "No grouping, One flat list, no groups": the popover closes and the
URL stays `?group_by=verdict,PLATFORM`, both chips stay. The row also
WEARS `picked` while two levels are active. The mechanism, in two lines:
`TorGroupLevels`'s `onAdd` answers `'dimension'` and `'gallery'` only, and
`TorGroupByPicker`'s pinned first row emits `('none')`, which nobody
answers; and the add host pins that picker's `model-value` to `''`, so
every picked comparison inside it compares against "no grouping".

**Item 3, the trigger's glyph.** The chart-form trigger wears
`name="charts"`, the Dashboards entity's glyph (`ENTITY_GLYPH.dashboards`):
the drift glyphLaw 2 forbids ("read ENTITY_GLYPH (or pick a non-entity
glyph)"). The switch is no entity.

THE CORRECTION OF RECORD: the archived change's design
(`2026-12-06-improve-dashboards`, design 3, "wearing the REGISTERED
`charts` glyph and a chevron"), its tasks line ("the `charts` glyph")
AND its requirement's sentence "No new icon SHALL be registered for a
chart form" are corrected HERE, by this change; the archived change is
never edited. The first brief's steer for G ("pick a non-entity chart
glyph from the registry; NEVER a new glyph") is superseded by the
ruling above: no registered glyph is free (`pie` is the `verdict-pie`
widget type's, `activity` the `metric-line` type's, `charts` the
Dashboards entity's), so ONE name is registered, for a package glyph.
The spec review's record: `_work/briefs/spec-review-fix-dashboards-band-row.round1.md`
(R1, FIX-FIRST on G alone; A-1 and A-2 approved with folds F1 to F7,
applied).

## What Changes

- **Ruling A1: the band row sits BELOW the leaf row.** The band axis of a
  vertical grouped plot takes an `offset` equal to the leaf labels' drawn
  extent below their axis line: the label margin plus the label block's
  height at the rotation the leaf axis resolves (the line height at 0
  degrees; the truncation width's projection, with the line's share, at 45
  and 90). The band words then print one label margin under the leaves,
  centred over their bands as today; the plot pays the row (its bottom
  rises by it); nothing leaves the canvas. The horizontal form (the band
  axis on the right) changes nothing.
- **Ruling A2: the add picker's "No grouping" row clears every level.**
  `onAdd`'s `'none'` writes the empty grammar; the host's write law does
  the rest (a board that declares no grouping drops the key, one that
  declares one writes an empty `group_by`, Reset shows there alone). The
  row reads picked only at zero levels, and the add picker's gallery rows
  read picked when their grouping IS the level list (today they compare
  against the pinned empty value and never do).
- **Ruling G: the chart-form trigger wears the registered `chart-form`
  glyph, ONE name registered by this change.** `'chart-form'` maps to
  Lucide's `ChartNoAxesCombined` (a mixed-form chart: bars under a line,
  the switch's meaning), a package glyph registered by name in
  `TorIcon.vue`'s `LUCIDE` map (the pinned 0.552 set; never a custom
  icon; never an entity's and never a widget type's mark; one glyph for
  every form, never one per form). The design-system requirement "The
  chart form switch pattern" is MODIFIED: its sentence "No new icon SHALL
  be registered for a chart form" is replaced, its premise (a fitting
  registered glyph) being false. The trigger's label ("Chart form:
  <form>") names no glyph and stays. Path 2, an allowlist entry for
  `charts` in `glyphLaw 2`, is REJECTED by the master: it would weaken
  the law's scan.
- **Unchanged, by ruling:** the band rule between bands (the band axis's
  splitLine, drawn over the grid's rect, not its line), the band word's
  style (primary text, weight 600, truncated in its room), the leaf
  labels' neighbour law, the compact chart-axis law (no rotation at or
  below 640: the flat measure alone), the chip picker's "No grouping"
  (removes ITS level), the fourth-level refusal, the quick chips, the
  form switch's reveal, its menu and its persistence.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-ui-dashboards`: TWO requirements are MODIFIED.
  - **"The board groups in up to three levels"** (the home of the
    two-tier category axis): the delta adds the band-row law: the band's
    label SHALL sit below the leaf labels' drawn extent at every rotation
    tier and inside the chart's height, and the plot SHALL carry the row.
  - **"A board carries its own default grouping"** (the home of the
    `group_by` write law): the delta adds the second clear path: the add
    picker's "No grouping" row leaves the board grouped by nothing, the
    key dropped or empty by the same law as the chip's remove button, and
    Reset shows only on a board that declares a grouping.
- `design-system`: TWO requirements are MODIFIED.
  - **"Grouping levels are one primitive"** (the `TorGroupLevels`
    contract, both surfaces: the board and the Test runs list): the delta
    states the add-level picker's "No grouping" row (it clears every
    level) and the picked state of its rows (the none row at zero levels,
    a gallery row when its grouping is the level list). The brief named
    `web-ui-dashboards` alone; this requirement is where the chip
    picker's row is already stated, and the add picker's row was stated
    NOWHERE, which is how the defect shipped: a delta that left it out
    would lag the code it archives.
  - **"The chart form switch pattern"**: the trigger's glyph is the
    registered `chart-form` glyph (ONE name registered by this change for
    a Lucide package glyph), never an entity's and never a widget
    type's; the sentence "No new icon SHALL be registered for a chart
    form" is MODIFIED to say so (the owner's ruling: it reverses an
    archived sentence).

## Impact

- `web/src/lib/dashboardCharts.ts`: `bandAxisBlock` (the offset), one
  measure helper beside `categoryAxisLabel` (the leaf block's height at
  the resolved rotation), the head comment's two-tier paragraph.
- `web/src/components/filter/TorGroupLevels.vue`: `onAdd`'s `'none'`
  branch; the head comment's line on the add picker.
- `web/src/components/filter/TorGroupByPicker.vue`: the picked
  comparisons read the active grouping (the level list when the host
  passes one, else the value); the head comment.
- `web/src/components/ui/TorIcon.vue`: the `LUCIDE` map gains ONE entry,
  `'chart-form': ChartNoAxesCombined` (the import from
  `lucide-vue-next`, a comment citing this change). `lib/glyphs.ts` is
  untouched.
- `web/src/components/dashboards/WidgetRenderer.vue`: the trigger's
  `name` (`charts` to `chart-form`) and the three comments naming the
  glyph.
- `DESIGN.md` ("The switch") and `web/STYLEGUIDE.md` ("The chart form
  switch"): the glyph's name. The docs-site guide says "chart icon" and
  stays true.
- Tests: `web/tests/dashboardGroupedAxisRender.spec.ts` (the drawn pins
  of A1), `web/tests/torGroupLevels.spec.ts` (A2, the unit tier),
  `web/tests/dashboardGrouping.spec.ts` (A2, the board tier: the URL
  law), `web/tests/dashboardChartFormSwitch.spec.ts` (the trigger's
  glyph `chart-form` is registered, renders, and is no entity's and no
  widget type's); `web/tests/glyphLaw.spec.ts` and
  `web/tests/torIconRegistry.spec.ts` are UNCHANGED: the first turns
  green by the fix, the second holds its lower bound with one more name.
- No visual baseline moves: the `board` pair is shot at the wide tier,
  where the trigger rests at `opacity: 0`, and no baseline groups a
  board.
- Review tiers (the owner's ruling of 2026-12-03): spec opus (two rounds
  at most, A5; G, the fix round's logic item, takes opus's
  re-confirmation, A6); code sonnet (product code), by mutation (A9);
  UI opus on the pairs at 1440 and 390, in parallel with the code
  review (A10); implementers never commit.
