# Design: fix-chart-hover-after-form-switch

A fix-forward on C2 (`improve-dashboards-2`): after a hover, a form
switch corrupts the hovered mark's fill under reduced motion. The design
settles three things: what the defect IS (sections 1 and 2, measured and
reproduced), why the ruled fix cannot cure it (section 3), and the fix,
its pins and its zones (sections 4 to 8). The lane read O1's shots under
`~/.tmp-ci/a11l-opus5/web/_opus5/shots/`, the vendored engine
(`echarts` 6.1.0, `zrender` 6.1.0, `vue-echarts` 8.3.2) and reproduced the
defect in plain Node on the vendored engine in its server-side mode — no
install, no build, no canvas; the scripts sit under `~/.tmp-ci/hfs-probe/`
(the lane's own). The tree: `bbdbd226`, the branch `hfs-spec`, the
worktree read-only.

## 1. The defect as measured

O1's brief reads its shots by eye ("the non-hovered bars paint
`rgb(70,81,79)` light or `rgb(184,194,193)` dark"; "at rest, on
pointer-leave and after a reload it paints right"). Read by pixel (the
`passed` and `failed` rows at two x positions each, PIL over the PNGs):

| Shot (pointer)                                         | failed                  | passed    | The reading                        |
| ------------------------------------------------------ | ----------------------- | --------- | ---------------------------------- |
| `HV-light-rest6s` (away, 6 s after)                    | `#b50f21`               | `#b50f21` | passed wears FAILED's fill at rest |
| `HV-light-0` (on failed)                               | lifted                  | `#46514f` | passed wears the AXIS TEXT's fill  |
| `HV-light-away` (away)                                 | `#b50f21`               | `#b50f21` | no recovery with the pointer away  |
| `HV-dark-rest6s`, `HV-dark-away`                       | `#ffaca5`               | `#ffaca5` | dark alike                         |
| `HV-dark-0` (on failed)                                | lifted                  | `#b8c2c1` | dark's `--color-text-secondary`    |
| `H-w1-horizontal-light-a` (probe H, two hovers before) | off (`rgb(79,100,100)`) | `#46514f` | the HOVERED row is off too         |
| `HH-h1-light-0` (born horizontal)                      | lifted                  | `#8ef2a0` | the born form is right             |
| `HB-switched-*` (no hover, switch)                     | `#b50f21`               | `#8ef2a0` | no hover before, no defect         |
| `H-w1-vertical-light-b` (hover, leave)                 | `#b50f21`               | `#8ef2a0` | a leave WITHOUT a switch restores  |

Three corrections to the brief, each pinned by the table:

- **Wider than "slate under hover".** The corrupted mark paints in
  whatever the canvas painted before it: the previous bar at rest, the
  axis text under a hover. `--color-text-secondary` (`#46514f` light,
  `#b8c2c1` dark, `brand.css`) is the axis label's colour, which is where
  the brief's "slate" comes from.
- **No recovery on leave.** `HV-*-away` still reads `#b50f21` on `passed`.
  Only a reload rebuilds the elements.
- **Every shot ran under reduced motion** (`emulateMedia({ reducedMotion:
  'reduce' })` in `hv.mjs`, `hh.mjs`, `hb.mjs` and `probe.mjs`). Section 2
  shows the defect cannot occur at the default motion.

The tooltip's marker keeps its colour because the tooltip is drawn from
the datum (`plotTooltip`'s `p.marker`): the DATA is intact; the ELEMENT
is not. A widget born in the form never met a hover before its paint.

## 2. The mechanism, reproduced on the vendored engine

The reproduction (plain Node, `echarts.init(null, null, { renderer: 'svg',
ssr: true, width: 600, height: 400 })`, the bars' option built as
`renderPlot` builds a flat verdict counts bar: one `bar` series, a stable
id, `universalTransition: true`, `SERIES_EMPHASIS`, a per-datum
`itemStyle.color` in the status hues, `animationDurationUpdate: 0` as
`chartAnim()` gives under reduced motion): `highlight` on datum 1,
`downplay`, 600 ms, then `setOption(horizontalOption, plan)`. THE PLAN
IS NOT WHAT THE DEFECT LEANS ON — probed four ways, all red: a plain
merge, the axes replaced (`replaceMerge: ['xAxis', 'yAxis']`), the series
replaced too, and `notMerge: true` — the plan vue-echarts' own
`planUpdate` returns for this switch on the lane's options, a full
rebuild. Result in each: datum 1's element `style.fill` reads
`rgba(0,0,0,NaN)`; the SVG paints it black. A control without the hover
is clean.

THE CHAIN, by symbol:

1. **The hover's state transition.** A hover flags the mark's element
   (`hoverState`); the engine applies the state on its next frame
   (`applyElementStates` to `useStates`). zrender applies a state as a
   TRANSITION (`Displayable._applyStateObj`, `_transitionState`) at the
   engine's `stateAnimation` — its default 300 ms, which `chartAnim()`'s
   four keys never name, so it runs under reduced motion too. The element's
   style object is replaced by a transitional one; its `fill` is written in
   the engine's string form, `rgba(...)`.
2. **The release.** The pointer leaves: `downplay`, the same transition
   back. When it ends the element's style is a transitional object whose
   `fill` is the RIGHT colour in the OTHER string form — `rgba(142,242,160,1)`
   for a datum whose fill is `#8ef2a0`. The hover flag is at rest
   (`hoverState` 0, no state): nothing is "surviving" as a state.
3. **The switch.** `BarView` reuses or re-creates the element and
   `saveOldStyle` keeps its style object, re-applies the datum's own style
   (`useStyle`: `#8ef2a0`), then the universal transition runs
   `transitionBetween` to `animateElementStyles` to
   `animateFrom({ style: oldStyle })` — by the series id, across a rebuild
   as well. zrender's `animateToShallow` compares the two fills AS STRINGS
   (`isValueSame`): `rgba(142,242,160,1)` against `#8ef2a0` — unlike — and
   starts an animator from the old to the new.
4. **The zero duration.** Under reduced motion `MOTION.update` is 0: the
   animator's single keyframe sits at time 0 and the fill it writes is
   `rgba(0,0,0,NaN)` (observed; the zero span is the one difference from
   the default motion's run). At 200 ms the animator ends on the datum's
   fill: no defect.
5. **The canvas.** An unparseable `fill` is an assignment the canvas
   ignores: the context keeps the colour of the element painted before,
   which is section 1's table.

The probe's runs (rest fills after the switch, light hues; `rgb(0,0,0)` is
the invalid fill in SVG):

| Run (reduced motion unless named)                                  | passed's fill after the switch      |
| ------------------------------------------------------------------ | ----------------------------------- |
| control: no hover, merged switch                                   | `#8ef2a0`                           |
| hover, leave 600 ms, merged switch                                 | `rgb(0,0,0)` — the defect           |
| DEFAULT MOTION (200 ms): long hover, short hover, switch mid-leave | `#8ef2a0` in all three              |
| the switch while the emphasis is still on (keyboard)               | lifted, `#8ef2a0` after the release |
| a leave without a switch (the `H-w1-vertical-*-b` case)            | `#8ef2a0`                           |

So the defect needs three things together: a hover's release (the
transitional string form), a form switch (the universal transition) and
reduced motion (the zero duration).

## 3. The ruled fix, probed: a hover-state reset cannot cure it

The dispatch's fix: "reset the chart's hover state when the form changes"
(the reviewer's: "Clear the emphasis (dispatch `downplay`) or set the
option with `notMerge` on a form change"). Probed on the same
reproduction:

| Candidate                                                | passed's fill after the switch |
| -------------------------------------------------------- | ------------------------------ |
| `dispatchAction({ type: 'downplay' })` before the switch | `rgb(0,0,0)` — no cure         |
| `notMerge: true` on the switch                           | `rgb(0,0,0)` — no cure         |
| `replaceMerge` of the series with the axes               | `rgb(0,0,0)` — no cure         |
| `stateAnimation: { duration: 0 }` in the option          | `#8ef2a0` — cures              |
| `animation: false` in the option                         | `#8ef2a0` — cures              |
| no `universalTransition` on the entered form             | `#8ef2a0` — cures              |

The reset cannot cure because there is no hover state to reset: in both of
O1's sequences the pointer has left the chart before the pick (the menu
is opened from the header or by the keyboard, the item is clicked away
from the canvas), so the flag is already at rest and `downplay` changes
nothing; the carrier is the transitional STYLE OBJECT. A rebuild does
not cure either — and `notMerge` is what the mount ALREADY lands for this
switch (vue-echarts' planner, section 2): the universal transition
morphs the old elements' style into the new ones by the series id. THE
DEPARTURE, laid before the spec review: the fix moves from "a reset in
the renderer" to "the chart's state transitions instant under reduced
motion". The master rules at the review (A5).

## 4. The fix: reduced motion reaches the chart's hover states

`chartAnim()` (`lib/echartsCore.ts`) adds one entry, under reduced motion
alone: `stateAnimation: { duration: 0 }`. Its return type gains the key
(a discriminated return or an optional one — the implementer's, typed);
its doc comment gains the law. The `MOTION` table and `reducedMotion` are
read as they are.

WHY IT CURES. With no state transition there is no transitional style
object: the emphasis is applied through `useStyle` on a copy of the
datum's style (`_innerSaveToNormal`), the release restores that copy
(`_normalState.style`, the datum's own hex fill), and the universal
transition's string compare then finds the two fills ALIKE — no animator
starts. Probed: the pointer path (long and short hover) is clean with
the entry; the keyboard path (the switch while the emphasis is on) is
clean with and without it.

WHAT CHANGES FOR A VIEWER, and where:

- **Under reduced motion** every chart's hover emphasis and its release
  are instant on every mount that spreads the block — the dashboards'
  builders (`ANIM`), `metricCharts`, `RunOverviewView`, `MetricPlot`. It
  is the design table's "Reduced motion: instant", which the state
  transitions escaped: a behaviour change outside the dashboards, named
  in the proposal. The one mount outside the block, `AttachmentChip.vue`
  (attachment-provided options, author-controlled), keeps the engine's
  default and is not this change's.
- **At the default motion** nothing changes: the state transitions keep
  the engine's 300 ms and the morph its 200 ms (`DESIGN.md`, "Motion and
  status": bars, lines, area, steps, 100% and the donut morph through
  `UniversalTransition` at the chart update duration).

WHY NOT THE ALTERNATIVES. No `universalTransition` into the entered form
cures but drops the designed morph at the default motion (a ruling C2 made
on purpose; `improve-dashboards` design 3). `animation: false` under
reduced motion cures and is broader than its cause (it is the same
instant state in another spelling; the entry names what it governs). A
reset in `WidgetRenderer.vue` was probed and fails (section 3).

## 5. The pins and their mutants

Three pins; what each pins and the mutant that reds it (A4; the mechanics
are the implementer's, checked in the code review):

- **P1, the block.** `chartAnim()` under `prefers-reduced-motion: reduce`
  (the `matchMedia` stub, the `dashboardChartForms.spec.ts` precedent)
  carries `stateAnimation` with duration 0; at the default motion it
  carries no `stateAnimation` key. THE MUTANT: the entry dropped, or left
  outside the reduced-motion branch — P1 reds.
- **P2, the engine.** The reproduction of section 2, as a unit pin: the
  vendored `echarts` in its server-side mode (the SVG renderer, a `null`
  host, `ssr: true`; verified in plain Node on 6.1.0 — the implementer
  confirms it under vitest, a `node` environment by docblock if jsdom
  stands in the way), fed a verdict counts bar's Bars and Horizontal bars
  options from `countsBarOption` itself (the real builder, the real
  hues), real timers for the engine's frames and its 300 ms transitions;
  `highlight` on a datum, `downplay`, a wait, then the horizontal option
  under reduced motion, by a plain merge (the simplest of the four plans
  that red — the pin leans on none of them, section 2). THE ASSERTION: the
  datum's element (`getData().getItemGraphicEl`) carries a fill that
  parses and equals its own hue. THE MUTANT: P1's — the pin reds on
  `rgba(0,0,0,NaN)`.
- **P3, the cell** (section 6). THE MUTANT: P1's, run on the tree — the
  cell is red before the fix and green after; the implementer records
  both runs with their counts.

## 6. The visual cell

`web/tests/visual/dashboardsHoverAfterSwitch.vis.ts`, beside
`dashboardsTooltip.vis.ts`, collected by the suite's `testMatch` by its
presence; it rides the root justfile's `visual` recipe (the seeded
journey server, never a bare `playwright`). `prepareView` already emulates
`reducedMotion: 'reduce'` — the suite's determinism contract — so the
cell sits where the defect lives; the cell states it in its header (the
next reader must know the binding is load-bearing).

- **The board.** A scratch board like the tooltip cell's (`w1`,
  `counts-bar` over runs by verdict, `display: { form: 'bars' }`), deleted
  BY NAME before the create, in the body's `finally` and in an `afterEach`
  (the leak law C2 recorded: a timed-out test abandons its body).
- **The sequence, per theme.** (1) GUARDS: the card and its canvas whole
  inside the viewport, `elementFromPoint` at the hover point the canvas,
  the chart settled (two `getImageData` snapshots agreeing) — the tooltip
  cell's three. (2) THE FIRST HOVER: the mouse walked onto the `passed`
  row until the tooltip's overlay colour counts (the tooltip cell's
  measure: a hover that never happened reads as a pass). (3) THE SWITCH:
  the form trigger by testid, the `horizontal-bars` item, focus back on
  the trigger. (4) THE READS: the canvas's `ImageData` three times — at
  rest (the pointer parked away), under a hover on the `failed` row, and
  away again.
- **The measure.** Each of the first two rows' fills, counted by EXACT
  colour over the canvas against the scheme's entries (`CHART_STATUS_PALETTE`:
  light failed `#b50f21`, passed `#8ef2a0`; dark failed `#ffaca5`, passed
  `#31bd58`), a floor the implementer sets from a clean run (the rows are
  thousands of pixels at the suite's scale factor): at rest and away both
  counts clear their floors; under the hover `passed`'s does (the hovered
  row lifts and is not counted). ON THE DEFECT the `passed` count is zero
  (the row paints in `failed`'s fill or the axis text's); the floor never
  loosens to pass (the coarse-floor cell's law).
- **The evidence** (hard rule 8): the three reads' counts per theme, with
  the finding's shots beside them, in the handoff for the UI review.

## 7. Zones and the doc line

| Zone | Path                                                       | What                                                         |
| ---- | ---------------------------------------------------------- | ------------------------------------------------------------ |
| Z1   | `web/src/lib/echartsCore.ts`                               | `chartAnim`: the entry, the type, the doc comment            |
| Z2   | `web/tests/chartHoverAfterSwitch.spec.ts` (new)            | P1 and P2                                                    |
| Z3   | `web/tests/visual/dashboardsHoverAfterSwitch.vis.ts` (new) | P3                                                           |
| Z4   | `DESIGN.md`                                                | the "Motion and status" bullet: the hover states instant too |

The doc line (Z4), the sentence appended to "at the chart update duration
(200ms; 0 under reduced motion)": "; the chart's hover states (the
engine's `stateAnimation`) are instant under reduced motion too". Nothing
else: `dashboardCharts.ts` (`renderPlot`, `SERIES_EMPHASIS`'s spread),
`WidgetRenderer.vue` (the `VChart` mount and its `option` computed),
`web/STYLEGUIDE.md`, the tokens, the journeys and the migrations are
untouched. The builder's shape is the pin's input, not its edit.

## 8. The reviews, and what is kept out

- **Tiers (the pipeline law):** the spec review at opus (this document
  carries a departure from the brief's fix: section 3 is its case);
  product code at sonnet with the opus UI review in parallel (A10), the
  cell's screenshots as the UI review's evidence; one fix round answers
  both.
- **The landing's committed-tree check** (the lane-worker skill's web
  gates): `bash scripts/token-lint.sh` and the LAW specs by file
  (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); this change's web surfaces are
  `lib/echartsCore.ts` (Z1) and the two new test files.
- **Kept out, the owner's call:** a second guard in the builder — no
  universal transition at a zero update duration (`universalTransition`
  false under reduced motion) — would close the hazard for any future
  path that rewrites a fill's string form there. One mechanism is this
  change's; the guard is named, not taken.
- **Not a defect, recorded:** the switch while the pointer still rests on
  a mark (the keyboard's path) is clean with and without the entry.
