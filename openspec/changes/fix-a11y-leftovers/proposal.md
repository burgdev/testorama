# Name the shell's landmarks apart, tell the truth in aria-controls, round the percent tooltip, and measure the coarse floor where a tap lands

## Why

A BUNDLE of the four small leftovers tonight's reviews queued in `openspec/FOLLOWUPS.md`
(the entries of 2026-12-07 after 17:00), each too small for a change of its own and each
a truth the assistive tree or a probe owes the reader:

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

THE OWNER'S WORDS, verbatim: "Do all thd follow-ups." and "Fix the gaps and do all the
final changes needed ..". The lane skills' lesson, verbatim: "A HIT AREA IS MEASURED,
NEVER READ OFF A STYLE".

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
  `id="grows-<group key>-<run id>"` (the raw key, the reserved empty key included, as
  the archived P12 law asks of `aria-controls`); the toggle's `aria-controls` lists
  those ids while the group is open and rows render, and is absent otherwise (the
  registry's form). `aria-expanded` is unchanged.
- **The percent tooltip speaks in shares.** One helper, `shareText(v)`, prints
  `Math.round(v * 10) / 10` with a percent sign (the pie tooltip's own expression,
  which now calls it). In the percent form a counts plot's tooltip prints the share in
  place of the count line, and a trend's axis tooltip carries a `valueFormatter`
  printing the share. The axis label (`{value}%` on nice ticks) is unchanged.
- **The P16 cell measures where a tap lands.** A per-element sweep (the control's
  centre, 1 px each way while `document.elementFromPoint` resolves inside it) replaces
  `hitOf` in `floorOf`, the tree rows and `tapPoint`; the edge taps sit 1 px inside the
  swept edge; the cell clips one measured control at runtime (its parent
  `overflow: hidden` at the control's own height), asserts the measure reads short,
  and restores it: the probe's self-check, which the computed reading cannot pass.
- **The nav journey reads the landed grammar (test mechanics only).** Each leg's
  assertion moves to the landed name (`/^Test runs (\d+): \1 new test runs?$/`: the shown
  form is the count itself under the cap, so the name's two numbers agree) and gains the
  title (`/^Test runs, \d+ new test runs?$/`, the words only: the old name's regex);
  leg (a) reads the expanded chip's text (the shown count) and both attributes gone
  after the visit; leg (b) keeps its compact form, the mini DOT in the tab's icon slot
  (`NavBadge.vue`'s `mini` branch, `BottomBar.vue`'s `<NavBadge mini />`: the landed
  compact badge, the owner's 2026-11-08 ruling; the 2026-12-07 stadium with no glyph is
  the EXPANDED rail's Defects badge), and its title says so. No product code.
- **No wire shape change.** No migration, no column, no endpoint, no token, no
  primitive: `components/ui/**` and `styles/base.css` are untouched; no pixel moves at
  rest.

## Impact

- **Specs**: `web-ui-shell` (ADDED "Navigation landmarks are named apart", ADDED "A
  group's expand toggle names the rows it shows", ADDED "The nav journey reads the landed
  badge grammar"), `web-ui-dashboards` (ADDED "The
  percent form's tooltip speaks in shares"), `design-system` (MODIFIED "The
  coarse-pointer floor reaches the named sites": the measure is where a tap lands, and
  the probe sees a clip). No MODIFIED block of "The no value group on the Test runs
  list": its raw-key clause keeps its letter (each row id carries the raw key).
- **Code** (by symbol): `DefectHeader.vue`'s `.dhead-crumb` `aria-label`;
  `TestRunGroupedList.vue`: `rowDomId`, `rowControls` (new, beside `leafOpen`), the two
  `ghead-toggle` `aria-controls`, the two rows' `id`; `dashboardCharts.ts`: `shareText`
  (new), `plotTooltip(unit, percent)`, `renderPlot`'s tooltip line, `pieTooltip`'s share
  line; `coarseFloor.vis.ts`: the P16 cell's measure and taps (`hitOf` retired).
  Tests: `web/tests/visual/a11y.vis.ts` (the landmarks cell), `web/tests/
  testRunsGroupedLevels.spec.ts` (the toggles pin), `web/tests/dashboardChartForms.spec.ts`
  (the percent pins), `web/tests/journey/nav.e2e.ts` (the two badge legs), `web/STYLEGUIDE.md` "A11y floors" (one line).
- **Zones** (the design's table): A11L-N, A11L-T, A11L-P, A11L-F, A11L-D, A11L-J. THE
  LANDING ORDER: LAST, after `unify-defects-runs-look` (C1), `improve-dashboards-2` (C2)
  and `fix-no-value-groups-floor-and-legend`: every product file this change edits is
  one of theirs in flight; the hunks are disjoint (the three clones read: the design's
  zone rows); `nav.e2e.ts` is named by none of them.
- **Review tiers**: spec review on opus (A6, round 1); code review on sonnet (product
  code: the names, the attribute, the tooltip) with the test mechanics on the routine
  tier; UI review on opus (the UI is affected: the landmarks in the accessibility tree,
  the tooltip's text on the board).
- **Parity note (hard rule 6)**: Allure's percent trend tooltip prints the count beside
  the share; the house tooltips print the share alone in the pie's grammar (the
  richText ruling: canvas text is no HTML sink and the names are data). A RULING,
  recorded in the design (D-P), never silent drift. The landmarks, the toggles and the
  probe are the product's own laws: no Allure surface matches or diverges.

## Deferred

- **The first honest run of the P16 cell.** The sweep reads a hit area a later
  sibling's band covers as short (base.css: "DOM order wins the overlap"), where the
  computed reading read 44. A control the re-cut finds below the floor is a FINDING with
  its numbers, returned to the master: its fix rides this lane where it is a few lines
  in a file this change owns, else it is its own change; the cell is never loosened.
- **Not changed: the registry's group rows and the defect's runs tab.** Their
  `aria-controls` already name their rows (`RegistryLane.vue`'s `groupControls`;
  `RunsSurface.vue`'s `runs-group-rows-<key>`).
- **Not changed: `Breadcrumbs.vue`'s "Breadcrumb".** It renders on the bare mounts
  only (`?nav=0`, `shellPresent` false), never beside the shell's trail.
- **Not reopened: the 100% axis label.** `{value}%` prints ECharts' nice ticks; only
  the tooltip carried raw quotients.
- **Not changed: the compact DOT.** The owner's report of 2026-12-07 ("just two numbers
  with different colors", no glyph) is the EXPANDED rail's Defects badge, landed by C3;
  the mini rail's and the bottom bar's badge is still the DOT (the owner's 2026-11-08
  ruling, `NavBadge.vue`'s `mini` branch, untouched by C3). Read otherwise, removing
  the compact dot is a product change (`NavBadge.vue`, `BottomBar.vue`, the mini rail)
  and its own change; this item pins the landed tree as it is.
