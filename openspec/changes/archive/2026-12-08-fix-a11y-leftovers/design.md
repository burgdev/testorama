# Design: fix-a11y-leftovers

A BUNDLE of five small leftovers queued by the reviews of 2026-12-07 plus the one product fix the
honest probe found and the pin a false finding left (item 7, the tooltip change folded in and
dropped): two accessibility truths, two tooltip laws, one probe, two journey legs, one head's room.
Register: product UI and test mechanics. Basis: the owner's words, verbatim, "Do all thd follow-ups."
and "Fix the gaps and do all the final changes needed .."; "A HIT AREA IS MEASURED, NEVER READ OFF A
STYLE"; hard rule 6 (item 7's parity RULING); `web/STYLEGUIDE.md` "A11y floors"; base.css's floor
law; `web-ui-defects` "The registry tree ARIA structure" (the `aria-controls` precedent); the archived
P12 of `add-no-value-groups` (the raw RESERVED key). Landed and archived:
`fix-a11y-floors-and-popovers` (the P16 cell) and the fix-forward (the NVG `hitBox`).

## 1. The findings, by symbol

- **N, the landmarks.** `DefectHeader.vue`'s `nav.dhead-crumb` reads "Breadcrumb", the
  name `App.vue`'s `nav.crumbs` reads; together on the detail route and the report's
  Defects tab at the wide tier: `landmark-unique`. The rail and the bottom bar never
  share a tree.
- **T, the toggles.** `TestRunGroupedList.vue`'s two `ghead-toggle`s carry
  `aria-controls="grows-${node.key}"`; no element carries that id. A key is the join of
  RAW dimension values: one may carry a space ("release 1.0") or the level separator.
- **P, the tooltip.** `renderPlot` normalises under `percent`; `plotTooltip` prints
  `pluralize(share, unit)` ("9.167 test runs"); the default axis tooltip prints the raw
  quotient. `pieTooltip` rounds (`Math.round(p.percent * 10) / 10`).
- **F, the probe.** The P16 cell measures by `hitOf` (the pseudo's computed inset). The
  scratch probe (the proposal's Why) swept the table's 34 controls: six short, all in
  the report head.
- **R, the head's room.** The status chips' lower band is the compact Arrange cluster's
  (the later sibling); the milestone control's upper band is clipped by `.rp-titleblock`.
- **J, the journey.** `nav.e2e.ts`'s two badge legs ("nav badges G6", "nav at 390px")
  read the name as `/^Test runs, \d+ new test runs?$/`; the landed `navAriaLabel` prints
  "Test runs 1: 1 new test run", `navTitle` the words alone.
- **H, the tooltip parity.** `renderPlot` builds one tooltip line for every cartesian form; the reported gap (O-N1) was a hover outside the viewport; no pin compares the forms, no visual cell hovers a chart, and the review method has no lesson.

## 2. The behaviour

- **L1.** The crumb row is "Defect location"; the shell's trail stays "Breadcrumb".
- **L2.** A row renders with `id="grows-<key>-<run id>"`, the reserved key verbatim and
  any other key percent-encoded as a whole; an open group's toggle lists its rendered
  rows' ids; a closed, unanswered or answered-empty group's toggle lists nothing.
- **L3.** The percent tooltip prints "9.2%" and "50%": the counts plot's lines, the
  trend's axis tooltip.
- **L4.** The P16 cell measures where a tap lands, taps 1 px inside the swept edge, and
  clips one control at runtime to prove it sees a clip.
- **L5.** On a coarse pointer the compact report head's chips and milestone control sweep
  44 tall: the Arrange cluster's band starts at or below the chips', and the title block
  hosts the milestone control's band.
- **L6.** Both badge legs read the landed name (a backreference ties the shown form to
  the count) and the words-only title; leg (b) keeps the compact DOT, which is landed.
- **L7.** The `horizontal-bars` option carries the `bars` option's tooltip, field for field and output for output; a pointer resting on a horizontal bar paints it.

## 3. Decisions

- **D-N, "Defect location".** Named for the nav's purpose (the detail's place in its
  list: the back verb and the group word), not for one control. Rejected: "Defects
  breadcrumb" (two trails told apart by one word); "Back to Defects" (the button's
  `title`). The report's Defects tab mounts the same `DefectView`: one attribute serves both.
- **D-T, the registry's form; the key id-safe.** `rowDomId(key, id)` and
  `rowControls(node)` beside `leafOpen`: present iff `isOpen(node)` and `visibleRows`
  answers at least one row (answered-empty: absent, never `aria-controls=""`). The id is `grows-${encodeURIComponent(key)}-${id}`: the reserved empty
  key encodes to itself (`grows--<run id>`, P12's letter), any other key to one token
  (a space in a raw key splits `aria-controls`, a space-joined list: axe's
  `aria-valid-attr-value`, critical, fires on the expanded head). Rejected: the raw key
  (the split); dropping the attribute (it loses the relation the registry keeps); a
  per-group region (a restructure). The note rows (loading, empty, "Show n more", failed) are not listed, and a band head (no leaf) lists nothing: `rowControls` guards `node.leaf` (the registry names child groups; ours names rows alone, a recorded difference).
- **D-P, the pie's expression, once.** `shareText(v)` = `Math.round(v * 10) / 10` plus
  the sign; `pieTooltip`'s share line calls it (its pins hold). `plotTooltip(unit,
  percent)` prints the share in place of the count line; the trend's tooltip gains
  `valueFormatter` under `percent` (receipt: the vendored 6.1.0's `TooltipView` reads
  it off the built axis model into the default markup, which a function `formatter`
  bypasses). RULING (hard rule 6): the vendored oracle (`@allurereport/web-awesome`
  3.16.0) carries no percent-form trend (count stacks; its one count-beside-share print
  is the treemap label); ours prints the share alone, the pie's grammar. Rejected:
  `toFixed(1)` (the tables' "50.0%").
- **D-F, a per-element sweep, beside the NVG cell's copy.** `sweepOf(el)` travels into
  the page through `evaluate`: the centre after `scrollIntoView({ block: 'center',
  inline: 'nearest' })` (a `nearest` scroll can leave a control under a sticky band and
  cut the walk; the probe read both ways identical), four walks capped at 80, the walks
  returned for the taps. `floorOf` reads `w`/`h`, `tapPoint` sits 1 px inside the swept
  edge, the tree rows read `h`. The NVG cell's `hitBox` and `centreOf` stay; `hitOf` is
  deleted. The self-check clips the first Milestones control's parent at runtime, reads
  it short, restores it.
- **D-R, the room rides in (the master's ruling).** Two rules in
  `TestRunReportView.vue` under `(pointer: coarse)`: `.rp-arrange` parts from the status
  row until its buttons' band starts at or below the chips' (11 px more today); the title block's top padding hosts the milestone control's band (12 px; its `max-height` 132, the content's room kept). Few lines, one
  file, no open change's since C1 landed (`7952ba49`): item 6, its own pin (P6). The head grows 23 px
  on a coarse pointer; the back and Overview verbs keep their bands (45 today). Rejected:
  stacking the chips above the cluster (its buttons go short); the chips' own 44 px boxes (twice the room); the cluster's band moved downward (the tree rows take it; `.tor-hit` is a centred square); the title block unclipped (the verbs' bands take the milestone's).
- **D-Z, lands LAST**, after `unify-defects-runs-look` (C1, landed `7952ba49`: the crumb row and
  the four CSS anchors read as cited) and `improve-dashboards-2` (C2); the tooltip pin `fix-horizontal-bars-tooltip`
  is item 7 here, folded in and dropped by the master's ruling; the lane rebases onto each landing before it edits `dashboardCharts.ts`.
- **D-J, the legs move to the grammar, not the grammar to the legs.** The old regex is
  the TITLE's now; the name's regex gains a backreference (the shown form equals the
  count under the cap, so "99+" would not match, as it should not on one fresh run).
  Leg (b)'s DOT stays: `NavBadge.vue`'s `mini` branch and `BottomBar.vue`'s `<NavBadge
  mini />` are the landed compact badge (the owner's 2026-11-08 ruling; C3's stadium is
  the expanded Defects badge). Rejected: expecting a stadium on the bar (nothing
  renders it there).
- **D-H, pin, do not fix (`fix-horizontal-bars-tooltip` folded in and dropped).** Two builds of one answer against
  the literal `form: 'bars'` (lines, area and steps differ legitimately; percent will after item 3): equal OUTPUT, never
  closure identity. The cell (a new file): a scratch board by verdict, `window: { limit: 20 }`, deleted by name first, in
  `finally` and in `afterEach`; three guards; an EXACT canvas diff (a tolerant one drops the light overlay, 5 to 6 a
  channel from the card's surface), 1500 changed pixels at least with the overlay token's colour among them; half a
  second after the last move. Rejected: a baseline screenshot; `richText` on the horizontal form alone (drift, the very
  fault the law forbids); a pinned `axisPointer.axis`.

## 4. Pins, and the mutants that must red them

| # | The pin | Red |
|---|---|---|
| P1 | Visual (`a11y.vis.ts`, the landmarks cell): the detail route at 1440 light; `nav.crumbs` and `nav.dhead-crumb` present, their names non-empty and distinct; axe `landmark-unique` over the whole page, zero violations | the crumb row's name back to "Breadcrumb" (the rule fires); the name dropped (empty) |
| P2 | Unit (`testRunsGroupedLevels.spec.ts`): by `PLATFORM`, `linux` expanded, and by `PLATFORM` then `BRANCH` with "release 1.0": `aria-controls` equals the rendered rows' ids, every token resolving to that run; closed, not-yet-answered and answered-empty heads and the open band head carry none; the compact list the same (a `matchMedia` stub) | `grows-${node.key}` back (unresolved id); the raw key in a row id (two tokens, neither resolving); an id listed with no row; the attribute while closed or empty |
| P3 | Unit (`dashboardChartForms.spec.ts`): the counts bar and the verdict trend in percent form | the percent flag dropped from `plotTooltip` ("9.167 test runs"); the `valueFormatter` dropped |
| P4 | Visual (`coarseFloor.vis.ts`, the P16 cell, green on the bundle's tree with item 6 in): every control swept at least 44 tall (44 wide where icon-only), the edge taps, the runtime clip read short (its band's tap point missing) then restored | `hitOf` restored (the clip reads 44: the self-check fails) |
| P5 | Journey (`nav.e2e.ts`, the two badge legs, on a fresh seed): the name's backreference regex and the title's words-only regex on the rail and on the bar; the expanded chip's shown count; the compact DOT in the tab's icon slot | the words-only name back (`navAriaLabel`); the shown forms in the title (`navTitle`); the bar's `mini` dropped (a chip in the bar, no dot) |
| P6 | Visual (the same cell, the Report head rows): the five status chips and the milestone control sweep at least 44 tall; the head's back and Overview verbs keep 44 | `.rp-arrange`'s room removed (the chips read 33 and 42); the title block's top padding removed (the milestone control reads 34) |
| P7 | Unit (`dashboardChartForms.spec.ts`, beside P3): every cartesian builder, the `horizontal-bars` and `bars` tooltips field-equal (trigger, renderMode, confine, axisPointer), the counts plot's formatter output equal on one params list, the pies' horizontal branches to the trend's axis tooltip shape; visual (`dashboardsTooltip.vis.ts`, new): the hover paints the tooltip over the canvas, both themes, the three guards green | `renderPlot`'s tooltip line as `horizontal ? undefined : ...` (every field leg names the pair; the cell reads no overlay-coloured pixel (the emphasis alone may change a few), the guards green); `plotTooltip` dropping the marker under a horizontal flag (the output leg, and the landed M1 pin with it) |

## 5. Zones, and the landing order

| Zone | Files | Against the open changes (their clones, read) |
|---|---|---|
| A11L-N | `web/src/components/defects/DefectHeader.vue` (the `aria-label` alone); `web/tests/visual/a11y.vis.ts` (the landmarks cell) | C1 landed (`7952ba49`): its hunks are the `TorMetaLine` import, the strip's meaning script, the rename verb's `tor-hit` and the info line's rewrite (forty-seven lines below the crumb row, which keeps `aria-label="Breadcrumb"`), and their styles; C2's rebased diff names `a11y.vis.ts` no more |
| A11L-T | `web/src/components/runs/TestRunGroupedList.vue`: `rowDomId`, `rowControls`, the two toggles' `aria-controls`, the two rows' `id`; `web/tests/testRunsGroupedLevels.spec.ts` | C2's DB2-G: `nodeLabel`'s status word (the script hunk after it) and the `.gval` status label in both heads; C2 appends to the spec's end, the pin sits before the prefetch describe |
| A11L-P | `web/src/lib/dashboardCharts.ts`: `shareText`, `plotTooltip`, `renderPlot`'s tooltip line, `pieTooltip`'s share line; `web/tests/dashboardChartForms.spec.ts` (P3's pins after the percent test, then P7's parity describe: C2's end hunk clear) | C2's DB2-C: the bar `data:` line, the two legend lines of the same return and `pieLegend`; `plotTooltip`, the tooltip line and `pieTooltip` are C2's by none |
| A11L-F | `web/tests/visual/coarseFloor.vis.ts`: the P16 cell (the first describe) | the second describe is the landed NVG cell (the base), untouched |
| A11L-R | `web/src/views/TestRunReportView.vue`: the two coarse rules (`.rp-arrange`'s room, `.rp-titleblock`'s top) | C1 landed (`7952ba49`: three script hunks, none in the style block); C2's by none |
| A11L-D | `web/STYLEGUIDE.md` "A11y floors": one line | C1 and C2 edit the patterns section, not this one |
| A11L-J | `web/tests/journey/nav.e2e.ts`: the two badge legs ("nav badges G6", "nav at 390px") and the latter's title | named by neither |
| A11L-H | `web/tests/visual/dashboardsTooltip.vis.ts` (new, the hover cell); `.agents/skills/lane-ui-reviewer/SKILL.md` "The method": one bullet after the hit-area bullet NVF-S landed with its spec (`b99f9a1a`), by that precedent landed with the spec by the master (the lane never edits a skill) | named by none: C2's clone touches no `.agents/` file and adds no such cell; C1 landed |

Untouched by name: `App.vue`, `BottomBar.vue`, `Breadcrumbs.vue`, `RegistryLane.vue`,
`RunsGroupHeader.vue`, `components/ui/**`, `styles/base.css`, `DESIGN.md`. THE LANDING ORDER: LAST, after `unify-defects-runs-look`
(landed) and `improve-dashboards-2`; the tooltip change is folded in and dropped (its folder goes in the landing commit); each hunk sits outside theirs (the clones and the landed tree read), so each rebase is clean.

## 6. Risks / Trade-offs

- [A control still short on the bundle's tree] → a finding with its numbers, returned to
  the master before any further product edit (a few lines in a zone's file ride here;
  else its own change, landing FIRST); the cell is never loosened (D-F, D-R).
- [Two sweeps in one file (the NVG cell's byte copy, the P16 cell's per-element one)] →
  recorded: the P16 cell needs element handles (`all` rows) and the four walks.
- [The counts tooltip loses its count in the percent form] → the count is the stacked
  form's; the percent form is the share's (D-P).
- [`aria-controls` grows with a group's page] → the registry's form lists every row; a
  page is 10 rows.
- [The compact report head grows 23 px on a coarse pointer] → the bands' own reach; fine
  pointers and the committed baselines (fine-pointer cells) do not move; opus sees it.
- [The compact DOT read as removed by the 2026-12-07 report] → the expanded Defects
  badge lost its glyph (D-J); removing the compact dot is a change of its own.

## 7. The visual verification (testorama-design's tiers)

glm-5.3-flash: the defect detail at 1440 (both themes), the board's percent tooltip on a leveled
counts bar and a trend, the compact report head at 390 with touch, the hover cell's own run (both
themes). sonnet: nothing new at rest on a fine pointer. opus: the landmarks in the a11y tree, the
tooltip's text by pixel, the head's two gaps by pixel; the P16 cell's first run on the bundle's tree read.
