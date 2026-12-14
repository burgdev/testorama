# Name the shell's landmarks apart, tell the truth in aria-controls, round the percent tooltip, measure the coarse floor where a tap lands, give the compact report head its bands' room, and pin the horizontal bars tooltip's parity

## Why

A BUNDLE of the five small leftovers tonight's reviews queued in `openspec/FOLLOWUPS.md`
(the entries of 2026-12-07 after 17:00), each too small for a change of its own and each
a truth the assistive tree or a probe owes the reader, plus the one product fix the
honest probe found first and the one pin a false finding left worth keeping (the last
two bullets; the seventh is `fix-horizontal-bars-tooltip` FOLDED IN by the master's
ruling, that change dropped: the same subject, file and line as the percent tooltip; one
owner; A14's cap; its slot was opened for a gap that does not exist):

- **`fix-shell-unnamed-navs` (moderate, axe `landmark-unique`).** The ledger and the
  review's note call them "two unnamed navs"; the code says otherwise. Every `<nav>` in
  `web/src` carries an `aria-label`; the violation is two navigation landmarks with the
  SAME name: the shell's trail (`web/src/App.vue`, `nav.crumbs`, "Breadcrumb") and the
  defect detail's crumb row (`web/src/components/defects/DefectHeader.vue`,
  `nav.dhead-crumb`, "Breadcrumb" too). They render together wherever the detail is the
  split pane (the registry's selection and the report's Defects tab at the wide tier):
  the review's cells 1, 2 and 6 (`~/.tmp-ci/udl-final-ui/.rv/results-w.json`: the
  detail at 1440 light, report-defects at 1440 in both themes) carry the rule; the
  registry, Cases and every narrow tier (the detail is a sheet there, the crumb row
  unmounted) are clean. The side
  navigation and the bottom bar are NOT the pair: both read "Primary" and never share a
  tree (`BottomBar` is `v-if="compact"`, the rail `display: none` under 640; the 390,
  360 and 820 cells are clean). Pre-existing at the base of
  `unify-defects-runs-look` (`nav.dhead-crumb` came with `5ca6ba5f`, Defect view v3,
  2026-11-10).
- **`fix-group-toggle-aria-controls` (since `b4a617ca`).** The grouped list's expand
  toggles (`TestRunGroupedList.vue`, both tiers' `ghead-toggle`) carry
  `aria-controls="grows-<group key>"`, and no element ever carried that id: the list is
  flat (a leaf's rows are the header's siblings in the shared `tbody` or `ul`). axe
  tolerates the dangling reference only while `aria-expanded="false"`. The registry's
  group rows already tell the truth (`RegistryLane.vue`'s `groupControls`: the ids of
  the rows it shows, the attribute absent while collapsed; `web-ui-defects`, "The
  registry tree ARIA structure").
- **`fix-percent-tooltip-rounding`.** In the 100% stacked form `renderPlot`
  (`web/src/lib/dashboardCharts.ts`) normalises every position to a share and prints it
  raw: the default axis tooltip of a trend reads "9.166666666666666", and a counts
  plot's built tooltip prints a share with a count noun ("9.167 test runs" through
  `pluralize`'s `toLocaleString`). The neighbours round: `pieTooltip` prints the share
  at one decimal ("9.2%", "50%"); the tables' `pct` prints `toFixed(1)`.
- **`fix-coarse-floor-probe-taps`.** The P16 coarse cell of
  `web/tests/visual/coarseFloor.vis.ts` still measures every control by `hitOf`, the
  pseudo-element's computed inset, the reading the landed lesson forbids
  (`fix-no-value-groups-floor-and-legend` proved it green on a 44 by 26 control). The
  fix-forward re-cut its own cell by the `hitBox` sweep and edge taps; this change gives
  the P16 cell the same measure (test mechanics only).
- **`fix-nav-e2e-stale-legs` (a journey red on the landed tree).** The master ran
  `web/tests/journey/nav.e2e.ts` on the LANDED tree `cd52e10a` by the recipe on a
  private port: 2 FAILED, 24 passed. Both legs red on the same assertion, the side nav
  link's `aria-label` read as `/^Test runs, \d+ new test runs?$/`: since
  `fix-a11y-floors-and-popovers` the accessible name carries the badge's SHOWN forms
  behind the label (`App.vue`'s `navAriaLabel`: "Test runs 1: 1 new test run") and the
  words-only form moved to the hover `title` (`navTitle`). Leg (a) "nav badges G6: a
  new run badges Test runs, visiting clears it" (line 286) and leg (b) "nav at
  390px: the bottom bar is the primary nav (D1), DOT badges on its tabs, and a TAP pins
  the info popover in the More sheet" (line 370; `toBottomTab` hands the bar's tab the
  same name and title). The legs predate the landing and were never re-cut.
- **The compact report head's room (the scratch probe's finding; the bundle's item 6).**
  The re-cut's sweep ran FIRST as a throwaway probe against the landed tree (the clone
  `~/.tmp-ci/a11l-probe` at `f33e0d16`, the tree's own `web/dist`, built 2026-12-08 00:21
  with no `web/` change since the landing; a private server on 8861; the script
  `~/.tmp-ci/a11l-probe/web/tests/visual/a11l-probe.vis.ts`, its table and JSON under
  `.journey/a11l-probe/`, the log `.journey/a11l-probe-run.log`). At 390 with touch it
  swept the P16 table's 34 controls: 28 PASS (Milestones' three at 44; the five Cases
  chips at 45; the board's More and Filter at 44; the shell crumb 45 by 44; Zen and
  Report menu 45 by 44; the run switcher at 45; the ten tree rows at 44; the traceback
  viewer's four at 45, 44 wide where icon-only) and SIX SHORT, every one in the report
  head: the status chips `total`, `failed`, `passed` and `skipped` at 33 (23 up, 9
  down), `broken` at 42, and the milestone control at 34 (12 up, 21 down). Two
  mechanisms. The compact Arrange cluster (Group and Sort, 32 px boxes 4 px under the
  chips' 26 px boxes) is the LATER sibling: its bands start at 339.9, 11 px inside the
  chips' band (306.9 to 350.9), so each chip's lower band and the last 4 px of its own
  box are the Arrange buttons'. The milestone control's band (44 px centred on a 22 px
  box) is CLIPPED above by `.rp-titleblock` (`overflow: hidden`; its top edge is the
  control's own). The computed reading (`hitOf`) reads 44 on all six: the landed P16
  cell is green on this tree with six controls short. The centred and the `nearest`
  scroll read identical on every control.
- **The horizontal bars tooltip's parity (the bundle's item 7).** The UI pre-review of
  `fix-no-value-groups-floor-and-legend` (its fallback tier's
  `_work/briefs/ui-review-fix-no-value-groups-floor-and-legend.prereview-flash.md`,
  observation O-N1) reports that the Horizontal bars form shows no tooltip at all ("every
  hover point of every row, both themes, zero pixel diff"), reproduced on the landed
  control `ecb97408`, and calls for a follow-up change. THE FINDING IS FALSE; the product
  carries no gap, the probes never hovered the chart. `renderPlot` builds ONE `tooltip`
  for every cartesian form on one line (`opts.measure ? plotTooltip(opts.measure) :
  { trigger: 'axis', axisPointer }`: no branch reads `horizontal` there, and the landed
  M1 pin already asserts the horizontal counts bar's tooltip). The vendored ECharts 6.1.0
  binds an axis tooltip to the ORDINAL axis whatever its dim (`Grid.getTooltipAxes('auto')`
  → `Cartesian2D.getBaseAxis()`: the y category axis of a transposed chart). The probes
  read the fifth card's `boundingBox()` below a 900 px viewport and never scrolled it
  into view: `page.mouse.move` landed outside the viewport, where
  `document.elementFromPoint` answers null; no hover happened, so no tooltip. With the
  card scrolled in, the hover paints it in both themes ("no value" over the muted dot,
  "5 test runs"; "us" over the categorical dot, "1 test run": `~/.tmp-ci/hbt-probe/
  shot-real-w5-light-hover.png`, `shot-real-w5-dark-hover-us.png`). What the words leave
  worth doing is the LAW with the pins it lacks: no pin compares the two forms' tooltips,
  no visual cell hovers a chart at all, and the review method that produced the false
  finding has no lesson.

THE OWNER'S WORDS, verbatim: "Do all thd follow-ups." "Fix the gaps and do all the final
changes needed .." and (item 7's) "Improve dashboards. More flexible, better/faster
grouping. E.g. change graph between lines and bars or therrs". The lane skills' lesson,
verbatim: "A HIT AREA IS MEASURED, NEVER READ OFF A STYLE".

## What Changes

- **The landmarks are named apart (one attribute).** `DefectHeader.vue`'s crumb row
  reads `aria-label="Defect location"`: its purpose (the detail's place in its list: the
  back verb and the group), distinct from the shell's "Breadcrumb", from the visible
  texts ("Defects", the group word) and from "Primary". `App.vue`, `BottomBar.vue` and
  `Breadcrumbs.vue` (the bare mounts' trail) are untouched. A fifth kind of axe cell
  gates it: the defect detail route at 1440, the whole page under
  `landmark-unique` alone, whatever the impact (the gate's `scan` reads serious and
  critical only, and this rule is moderate).
- **The toggles name the rows they show.** Each rendered row of a leaf carries
  `id="grows-<key>-<run id>"`: the reserved empty key verbatim (`grows--<run id>`),
  every other key percent-encoded as a whole (`encodeURIComponent`), so a value with a
  space ("release 1.0") or the level separator can never split the reference (a group
  key is the join of RAW dimension values; P12's letter is the reserved key's alone);
  the toggle's `aria-controls` lists those ids while the group is open and rows render,
  and is absent otherwise (the registry's form). `aria-expanded` is unchanged.
- **The percent tooltip speaks in shares.** One helper, `shareText(v)`, prints
  `Math.round(v * 10) / 10` with a percent sign (the pie tooltip's own expression,
  which now calls it). In the percent form a counts plot's tooltip prints the share in
  place of the count line, and a trend's axis tooltip carries a `valueFormatter`
  printing the share. The axis label (`{value}%` on nice ticks) is unchanged.
- **The P16 cell measures where a tap lands.** A per-element sweep (the control's
  centre after a CENTRED scroll, 1 px each way while `document.elementFromPoint`
  resolves inside it) replaces `hitOf` in `floorOf`, the tree rows and `tapPoint`; the
  edge taps sit 1 px inside the swept edge; the cell clips one measured control at
  runtime (its parent `overflow: hidden` at the control's own height), asserts the
  measure reads short, and restores it: the probe's self-check, which the computed
  reading cannot pass. The scratch probe ran first (the Why); the re-cut cell is
  committed only onto a tree where it is green: the bundle's own, item 6 in.
- **The compact report head gets its bands' room (the bundle's item 6; a few lines, in
  a file no open change owns after C1 lands).** Two rules in `TestRunReportView.vue`
  under `(pointer: coarse)`: the Arrange cluster parts from the status row by its
  band's reach (the cluster's band starts at or below the chips': 11 px more room
  today), and the title block hosts the milestone control's band (12 px of top
  padding: its clip no longer cuts the band). The head's other banded controls keep
  their bands (the back and Overview verbs read 45 today and stay clear: their bands
  end 2 px above the title block's top). Pixels move there only: the compact report
  head on a coarse pointer grows by 23 px (a wide-tier coarse pointer takes the title
  block's 12 alone: `.rp-arrange` is compact-only); no fine-pointer surface and no committed baseline changes (the 390 baselines are fine-pointer cells).
- **The nav journey reads the landed grammar (test mechanics only).** Each leg's
  assertion moves to the landed name (`/^Test runs (\d+): \1 new test runs?$/`: the shown
  form is the count itself under the cap, so the name's two numbers agree) and gains the
  title (`/^Test runs, \d+ new test runs?$/`, the words only: the old name's regex);
  leg (a) reads the expanded chip's text (the shown count) and both attributes gone
  after the visit; leg (b) keeps its compact form, the mini DOT in the tab's icon slot
  (`NavBadge.vue`'s `mini` branch, `BottomBar.vue`'s `<NavBadge mini />`: the landed
  compact badge, the owner's 2026-11-08 ruling; the 2026-12-07 stadium with no glyph is
  the EXPANDED rail's Defects badge), and its title says so. No product code.
- **The horizontal bars tooltip is pinned to the vertical's (the seventh item; no
  product code: `dashboardCharts.ts` is read, never edited).** A unit pin in
  `web/tests/dashboardChartForms.spec.ts` beside item 3's: every cartesian builder's
  `horizontal-bars` option against the same builder's `bars` option (the comparator stays
  the literal `form: 'bars'`, never the family's default: lines, area and steps legitimately
  differ, and percent will after item 3), field-equal on `trigger`, `renderMode`,
  `confine` and `axisPointer`; the counts plot's built formatter prints the same lines for
  one params list (equal output, never closure identity); the pies' horizontal branches
  carry the trend's axis tooltip shape. A visual cell (`web/tests/visual/
  dashboardsTooltip.vis.ts`, new): a scratch board grouped by verdict, both themes, the
  three guards (scrolled in, the canvas box inside the viewport, `elementFromPoint`
  resolving to the canvas), a rest-versus-hover canvas diff by an EXACT compare with the
  overlay token's colour among the changed pixels, the `limit: 20` window, the settle
  wait, and a teardown by name first, in `finally` and in `afterEach`; one board, two
  themes, about ten seconds. One lesson in `lane-ui-reviewer`'s "The method": a hover
  lands in the viewport, and the point is proven the target's before it is measured.
- **No wire shape change.** No migration, no column, no endpoint, no token, no
  primitive: `components/ui/**` and `styles/base.css` are untouched; no pixel moves at
  rest on a fine pointer, and on a coarse pointer only the compact report head's two
  gaps (item 6); item 7 moves no pixel at all (the parity is landed; its pins guard it).

## Impact

- **Specs**: `web-ui-shell` (ADDED "Navigation landmarks are named apart", ADDED "A
  group's expand toggle names the rows it shows", ADDED "A nav item's badge reads one
  grammar on every nav surface"), `web-ui-dashboards` (ADDED "The
  percent form's tooltip speaks in shares", ADDED "The horizontal bars tooltip is the
  vertical bars' tooltip", five scenarios), `design-system` (MODIFIED "The
  coarse-pointer floor reaches the named sites": the main text plus the addition: the
  measure is where a tap lands, the probe sees a clip, and the table's Report head row
  names the back and Overview verbs). No MODIFIED block of "The
  no value group on the Test runs list": its raw-key clause keeps its letter for the
  reserved key (each row id its `aria-controls` lists carries it; the Deferred notes
  the archive).
- **Code** (by symbol): `DefectHeader.vue`'s `.dhead-crumb` `aria-label`;
  `TestRunGroupedList.vue`: `rowDomId`, `rowControls` (new, beside `leafOpen`), the two
  `ghead-toggle` `aria-controls`, the two rows' `id`; `dashboardCharts.ts`: `shareText`
  (new), `plotTooltip(unit, percent)`, `renderPlot`'s tooltip line, `pieTooltip`'s share
  line; `coarseFloor.vis.ts`: the P16 cell's measure and taps (`hitOf` retired);
  `TestRunReportView.vue`: the two coarse rules (`.rp-arrange`'s room, `.rp-titleblock`'s
  top). Tests: `web/tests/visual/a11y.vis.ts` (the landmarks cell), `web/tests/
  testRunsGroupedLevels.spec.ts` (the toggles pin), `web/tests/dashboardChartForms.spec.ts`
  (the percent pins, then the parity describe), `web/tests/visual/dashboardsTooltip.vis.ts`
  (new, the hover cell), `web/tests/journey/nav.e2e.ts` (the two badge legs), `web/STYLEGUIDE.md` "A11y floors" (one line), `.agents/skills/lane-ui-reviewer/SKILL.md` "The method" (one
  bullet).
- **Zones** (the design's table): A11L-N, A11L-T, A11L-P, A11L-F, A11L-R, A11L-D,
  A11L-J, A11L-H (the hover cell and the skill line). THE LANDING ORDER: LAST, after
  `unify-defects-runs-look` (C1, landed `7952ba49`) and `improve-dashboards-2` (C2; the parity describe sits after P3's pins, clear of C2's hunks); the tooltip pin is folded in as item 7
  and dropped (its folder goes in the same commit that lands this fold); the hunks are
  disjoint (the two clones and the landed tree read: the design's zone rows);
  `nav.e2e.ts` is named by neither.
  `fix-no-value-groups-floor-and-legend` LANDED (`934afd62`) and is archived
  (`f2eb827b`): its hunks (the NVG cell's `hitBox`) are this change's base.
- **Review tiers**: spec review on opus (A6, round 1); code review on sonnet (product
  code: the names, the attribute, the tooltip) with the test mechanics on the routine
  tier; UI review on opus (the UI is affected: the landmarks in the accessibility tree,
  the tooltip's text on the board, the compact report head's two gaps at 390 with
  touch); item 7 is test mechanics on the routine tier, its visual evidence the hover
  cell's own run (glm-5.3-flash: no pixel moves at rest).
- **Parity note (hard rule 6)**: the vendored oracle (`@allurereport/web-awesome`
  3.16.0, its charts on nivo) carries no 100% stacked trend: its trends are count
  stacks, and its one count-beside-share print is the treemap label ("Number of
  tests: N (P%)"). The house tooltips print the share alone in the pie's grammar (the
  richText ruling: canvas text is no HTML sink and the names are data). A RULING,
  recorded in the design (D-P), never silent drift. The landmarks, the toggles and the
  probe are the product's own laws: no Allure surface matches or diverges. Item 7's
  RULING (hard rule 6): Allure's report has one horizontal-bars surface, its History
  block (a stacked status bar per report state, no legend, nivo's tooltip); the board's
  Horizontal bars form is every family's vertical form transposed, and its tooltip is
  that form's by construction — a recorded difference, never silent drift (parity by
  KIND: the oracle's bar is a history bar, ours every family's form).
- **The design's size**: 159 lines with the seventh item (the cap moves from 150 to 160
  for its ten; the owner's is 400, A4); the round-2 folds are line for line.

## Deferred

- **The P16 cell's first run on the bundle's tree.** The scratch probe ran first
  (the Why): its six shortfalls are item 6's, a few lines in one file. The re-cut cell
  is committed only onto a tree where it is green (the bundle's own, item 6 in); a
  control it still finds short there is a FINDING with its numbers, returned to the
  master before any further product edit: a fix of a few lines in a file this change's
  zones name rides here, any other fix is its own change and lands FIRST. The cell is
  never loosened, never `fixme`, and a red P16 cell never lands.
- **Not changed: the registry's group rows and the defect's runs tab.** Their
  `aria-controls` already name their rows (`RegistryLane.vue`'s `groupControls`;
  `RunsSurface.vue`'s `runs-group-rows-<key>`).
- **Not changed: `Breadcrumbs.vue`'s "Breadcrumb".** It renders on the bare mounts
  only (`?nav=0`, `shellPresent` false), never beside the shell's trail.
- **Not reopened: the 100% axis label.** `{value}%` prints ECharts' nice ticks; only
  the tooltip carried raw quotients.
- **Not edited: the archive of `add-no-value-groups`.** P12's archived sentence reads
  "the raw reserved key SHALL stay on `data-group`, `aria-controls` and the test ids";
  with the rows `grows--<run id>` the reserved key sits in every id its `aria-controls`
  lists. The archive is closed: noted here, never edited; the sentence keeps its
  letter.
- **Not changed: the compact DOT.** The owner's report of 2026-12-07 ("just two numbers
  with different colors", no glyph) is the EXPANDED rail's Defects badge, landed by C3;
  the mini rail's and the bottom bar's badge is still the DOT (the owner's 2026-11-08
  ruling, `NavBadge.vue`'s `mini` branch, untouched by C3). Read otherwise, removing
  the compact dot is a product change (`NavBadge.vue`, `BottomBar.vue`, the mini rail)
  and its own change; this item pins the landed tree as it is.
- **Not changed (item 7): the trend's axis tooltip is the library's own HTML markup in
  both forms** (the default axis tooltip: `renderMode` is unset on the trends). Parity
  holds; making it rich text is a change of its own.
- **Not pinned (item 7): the muted dot on a horizontal no value row** (the no value
  change's law; `dashboardCharts.spec.ts`'s marker pin reads the mark's fill, shared by
  both forms). The cell's seed, runs by verdict, carries no reserved row; a seed whose
  window answers no column renders the empty state, and the cell's first guard (a canvas)
  names it.
- **For FOLLOWUPS, the master's line (not this change's)**: `verdictPieOption`'s
  horizontal branch passes `{ links: false }`, so its bars wear the default cursor while
  `WidgetRenderer.onChartClick` → `widgetRunLinks` navigates on click: the donut says
  pointer, the bars say default, and both open the run.
- **Not changed: `openspec/FOLLOWUPS.md` and the ledger** (the master's): the O-N1 entry
  closes with this landing; the pre-review's evidence pointer correction (O-N3) is the
  pre-review's.
