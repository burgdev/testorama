# Fix the chart's fills after a hover and a form switch: under reduced motion the hover states are instant and the morph is off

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
  the one motion block every mount of the house builders already spreads
  (`chartAnim()`) — the bar then keeps its own hex fill on its element
  and the morph has nothing to carry.
- **The trigger is wider, and a second path needs no hover (the spec
  pre-review's F1 and F2, probed on the real builder).** The universal
  transition runs on EVERY update of a series that carries the flag — a
  form switch, and a data update that reaches the same element (an
  interval refresh, `boardRefresh.ts`). And with no hover at all, a datum
  whose fill CHANGES on an update — a series appearing or moving in an
  index-keyed ramp (`countsModel`'s `pal[i % pal.length]`) — goes through
  the same zero-span colour track and writes the same unparseable fill;
  the state entry does not reach it. THE SECOND GUARD, the owner's ruling
  at the fix round: the house builders set no `universalTransition` at a
  zero update duration — it cures both paths and drops no visible morph
  under reduced motion (the morph there is already instant; design 4).

This is the fix-forward on C2 (`improve-dashboards-2`, archived
`2026-12-08-improve-dashboards-2`): one entry in the shared motion block,
one guard at the builder's four sites, the pins the gates lacked, one
visual cell, one doc line.

## What Changes

- **Reduced motion reaches the chart's hover states.** `chartAnim()` in
  `lib/echartsCore.ts` adds, under reduced motion alone, the zero state
  animation (`stateAnimation: { duration: 0 }`): the emphasis a hover gives
  a mark and its release become instant there, as the draw and the update
  already are. Every mount of the house builders already spreads the block
  (the dashboards' `ANIM`, `metricCharts`, `RunOverviewView`, `MetricPlot`);
  at the default motion nothing changes (design 4).
- **No morph at a zero update duration.** The four sites in
  `lib/dashboardCharts.ts` that set `universalTransition` on a series
  (`renderPlot`, the two pie builders, `metricLineOption`) set it from the
  same motion probe (`MOTION.update > 0`): false under reduced motion,
  true at the default motion. The engine then forms no transition batch
  and never calls the unguarded `animateElementStyles`: a data update with
  an index-keyed hue shift keeps every fill valid with no hover at all,
  and the hover's path is cured a second time (design 4).
- **The defect has its pin.** A unit pin mounts the vendored ECharts in
  its server-side mode with a verdict counts bar's forms from
  `countsBarOption`, under reduced motion, in three cases: a hover, then a
  switch as a form switch lands it (by a plain merge; the defect holds
  under every merge plan, design 2); a hover, then a data update; and a
  hue shift with no hover — every element read keeps a fill that parses
  and equals its hue. The block and the builders' flag are pinned too
  (design 5).
- **The visual cell.** `dashboardsHoverAfterSwitch.vis.ts`, beside
  `dashboardsTooltip.vis.ts`: the finding's sequence on a board, both
  themes, under reduced motion (the suite's `prepareView` already emulates
  it), each row's fill counted by its scheme's entry (design 6).
- **One doc line.** `DESIGN.md`'s "Motion and status" bullet: the chart's
  hover states are instant under reduced motion too, and the form switch's
  morph does not run there (design 7).
- **No token, wire, grammar, migration or host-markup change.** The
  builders change at the one flag's four sites and nowhere else;
  `SERIES_EMPHASIS` and `WidgetRenderer.vue` are untouched. Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-dashboards`: MODIFIED requirement "Every chart widget offers its
  family's forms" (the main spec's block at `bbdbd226` byte-exact plus
  four scenarios: "A hover after a switch" — after a switch or a data
  update, the widget paints as one created in the picked form paints, in
  either theme, under reduced motion and at the default motion; the unit
  pin on the engine itself, with the mutant that reds it; the visual cell,
  red on the tree before this change; a data update under reduced motion
  with an index-keyed hue shift keeps every fill valid, with no hover).
  MODIFIED, not ADDED: the switch's own requirement is the home (the
  master's ruling).
- `design-system`: MODIFIED requirement "The chart form switch pattern"
  (the main spec's block at `bbdbd226` byte-exact plus one paragraph and
  two scenarios: THE SWITCH PAINTS AS A BORN FORM, AND SO DOES AN UPDATE —
  no trace of an earlier hover in the widget's marks, and under reduced
  motion the chart's state transitions instant through `chartAnim()` and
  the house builders set no `universalTransition`).

## Impact

- **Code (by symbol; five zones, design 7):** Z1 `web/src/lib/echartsCore.ts`
  (`chartAnim`, its return type and doc comment); Z2 `web/tests/` (the unit
  pins: `chartHoverAfterSwitch.spec.ts`, new, beside
  `dashboardCharts.spec.ts`); Z3 `web/tests/visual/dashboardsHoverAfterSwitch.vis.ts`
  (new; the suite registers a file by its presence);
  Z4 `DESIGN.md` (the one bullet); Z5 `web/src/lib/dashboardCharts.ts`
  (the four `universalTransition` sites). `WidgetRenderer.vue`,
  `web/STYLEGUIDE.md`, the tokens and the journeys untouched.
- **Pins and mutants (design 5, tasks 3.4):** four pins; the mutants named
  per pin (the zero state animation dropped from the block, or left
  outside the reduced-motion branch — P1 red; the builders' guard dropped,
  the literal `true` back — P4 red and P2's hue-shift case red; both
  dropped, the tree before the fix — P2 and P3 red; the cell green after).
- **A behaviour change outside the dashboards, named (design 4):** under
  reduced motion every chart's hover emphasis (the dashboards, the report's
  ring and trend, the metric surfaces) is instant instead of the engine's
  300 ms, and the dashboards' morph does not run. It is the reduced-motion
  law (add-design-system design 6.4, "The ECharts `MOTION` zeroes"),
  which the state transitions escaped.
- **Docs:** `DESIGN.md` rides the change (design 7).
- **The order:** none. No in-flight change touches Z1 to Z5 (read at the
  fix round: `fix-group-by-picker-a11y` owns `TorGroupByPicker.vue`,
  `TorFilterPicker.vue` and its journeys; `fix-popover-wrapper-overhang`
  landed at `bbdbd226`).

## Deferred

(None. The lane's probe scripts under `~/.tmp-ci/hfs-probe/` and the spec
pre-review's under `~/.tmp-ci/spec-review-hfs/` are the lanes' own, not in
the tree; the unit pin is the reproduction the repo keeps. The second
guard — no universal transition at a zero update duration — was the
owner's call at the spec pre-review and is TAKEN in this change, design 4
and design 8.)
