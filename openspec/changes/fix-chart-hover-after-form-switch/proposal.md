# Fix the chart's fills after a hover and a form switch: reduced motion reaches the chart's hover states

## Why

THE MASTER'S DISPATCH, verbatim (the lane's brief of 2026-12-08, on the
finding O1 of
`_work/briefs/ui-spotcheck-fix-a11y-leftovers-rebased-opus.md`): "THE
FINDING (opus, O1 in
`_work/briefs/ui-spotcheck-fix-a11y-leftovers-rebased-opus.md`): hover a
status Bars widget on a dashboard, switch it to Horizontal bars, hover
again: the bars you are not pointing at turn slate grey in BOTH themes (the
chart's hover state survives the form switch) while the tooltip marker
keeps its colour; they recover when the pointer leaves or after a reload; a
widget created horizontal is fine. THE FIX (the reviewer's): reset the
chart's hover state when the form changes, and add a visual cell for a
hover after a switch."

THE LANE'S READING OF O1'S OWN SHOTS AND OF THE VENDORED ENGINE (design 1
to 3; laid before the spec review, since it moves the ruled fix):

- **Wider than the brief states, and no recovery on leave.** Measured on
  O1's shots: after a hover and a switch the previously hovered bar's fill
  is INVALID, and a canvas ignores an invalid fill, so the bar paints in
  the colour of whatever was painted before it — at rest and with the
  pointer away `passed` wears `failed`'s fill (`#b50f21` light,
  `#ffaca5` dark; `HV-*-rest6s`, `HV-*-away`), under a hover the axis
  text's `--color-text-secondary` (`#46514f` light, `#b8c2c1` dark;
  `HV-*-0`). Only a reload cures it. The tooltip's marker is drawn from
  the datum, so it keeps its colour.
- **Bound to reduced motion.** Every O1 shot ran under
  `prefers-reduced-motion: reduce`. The same switch at the default motion
  is clean (three timings probed). THE CHAIN: a hover's state transition
  rewrites the bar's `fill` in the engine's `rgba(...)` string form; the
  form switch's universal transition (`animateElementStyles` to
  `animateFrom`) compares that string with the datum's `#hex` fill, finds
  them unlike, and at the zero update duration reduced motion asks for it
  starts an animator whose single keyframe yields `rgba(0,0,0,NaN)`.
- **So the ruled fix does not cure.** In both of O1's sequences the hover
  flag is already at rest when the switch lands; a `downplay` before the
  switch was probed and leaves the invalid fill, as do `notMerge` and a
  series replace (the morph carries the style into the new elements). WHAT
  CURES: the chart's state transitions instant under reduced motion, from
  the one motion block every chart mount already spreads (`chartAnim()`)
  — the bar then keeps its own hex fill on its element and the morph has
  nothing to carry. The alternative (no universal transition into the
  entered form) cures too and is set aside: it drops the designed morph.

This is the fix-forward on C2 (`improve-dashboards-2`, archived
`2026-12-08-improve-dashboards-2`): one entry in the shared motion block,
the pin the gates lacked, one visual cell, one doc line.

## What Changes

- **Reduced motion reaches the chart's hover states.** `chartAnim()` in
  `lib/echartsCore.ts` adds, under reduced motion alone, the zero state
  animation (`stateAnimation: { duration: 0 }`): the emphasis a hover gives
  a mark and its release become instant there, as the draw and the update
  already are. Every mount of the house builders already spreads the block
  (the dashboards' `ANIM`, `metricCharts`, `RunOverviewView`, `MetricPlot`);
  at the default motion nothing changes (design 4).
- **The defect has its pin.** A unit pin mounts the vendored ECharts in
  its server-side mode with a verdict counts bar's two forms from
  `countsBarOption`, highlights a datum, downplays it and switches as a
  form switch lands (by a plain merge; the defect holds under every merge
  plan, design 2), under reduced motion: the datum's element keeps its own
  hue as its fill. The block itself is pinned in `chartAnim()` (design 5).
- **The visual cell.** `dashboardsHoverAfterSwitch.vis.ts`, beside
  `dashboardsTooltip.vis.ts`: the finding's sequence on a board, both
  themes, under reduced motion (the suite's `prepareView` already emulates
  it), each row's fill counted by its scheme's entry (design 6).
- **One doc line.** `DESIGN.md`'s "Motion and status" bullet: the chart's
  hover states are instant under reduced motion too (design 7).
- **No token, wire, grammar, migration, host-markup or builder change.**
  `renderPlot`, `SERIES_EMPHASIS` and `WidgetRenderer.vue` are untouched.
  Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-dashboards`: MODIFIED requirement "Every chart widget offers its
  family's forms" (the main spec's block at `bbdbd226` byte-exact plus
  three scenarios: "A hover after a switch" — the widget paints as one
  created in the picked form paints, in either theme, under reduced motion
  and at the default motion; the unit pin on the engine itself, with the
  mutant that reds it; the visual cell, red on the tree before this
  change). MODIFIED, not ADDED: the switch's own requirement is the home
  (the master's ruling).
- `design-system`: MODIFIED requirement "The chart form switch pattern"
  (the main spec's block at `bbdbd226` byte-exact plus one paragraph and
  one scenario: THE SWITCH PAINTS AS A BORN FORM — no trace of an earlier
  hover in the widget's marks, and under reduced motion the chart's state
  transitions instant through `chartAnim()`).

## Impact

- **Code (by symbol; four zones, design 7):** Z1 `web/src/lib/echartsCore.ts`
  (`chartAnim`, its return type and doc comment); Z2 `web/tests/` (the unit
  pins: `chartHoverAfterSwitch.spec.ts`, new, beside
  `dashboardCharts.spec.ts`); Z3 `web/tests/visual/dashboardsHoverAfterSwitch.vis.ts`
  (new; the suite registers a file by its presence);
  Z4 `DESIGN.md` (the one bullet). `dashboardCharts.ts`,
  `WidgetRenderer.vue`, `web/STYLEGUIDE.md`, the tokens and the journeys
  untouched.
- **Pins and mutants (design 5):** three pins; the mutants named per pin
  (the zero state animation dropped from the block, its duration left to
  the engine, the pin's switch planned as a plain merge).
- **A behaviour change outside the dashboards, named (design 4):** under
  reduced motion every chart's hover emphasis (the dashboards, the report's
  ring and trend, the metric surfaces) is instant instead of the engine's
  300 ms. It is the design table's "Reduced motion: instant", which the
  state transitions escaped.
- **Docs:** `DESIGN.md` rides the change (design 7).
- **The order:** none. No in-flight change touches Z1 to Z4
  (`fix-popover-wrapper-overhang` owns `TorPopover.vue`, its styleguide row
  and its journeys; read at `bbdbd226`).

## Deferred

(None. The lane's probe scripts under `~/.tmp-ci/hfs-probe/` are the
lane's own, not in the tree; the unit pin is the reproduction the repo
keeps. A second guard — no universal transition at a zero update duration —
is the owner's call and is not in this change (design 8).)
