# Fix the journey battery's four pre-existing reds: two product defects under them (the New-dashboard panel's mobile width, the filter bar's icon-only actions), four stale legs re-pinned to the landed law

## Why

FOUR JOURNEY CELLS are red on every landing check since 2026-12-08, known
and tolerated: the last log is
`~/.tmp-ci/landing-sot-logs/journeys-failed.txt` (the check on `384883ed`:
204 passed, 4 failed). The owner's directive for this change: measure each
on the tip and RULE by the landed specs whether it is a PRODUCT DEFECT
(the change fixes the product) or a STALE CELL (a landed ruling moved the
law: the change re-pins the cell to the current law, citing the change
that ruled it); never widen a gate to pass.

THE MEASUREMENT (design 1; the tip `d37d20fb`, a private clone, a private
build, the scratch port 8933, the recipe's own seeds): NONE of the four
reds reaches its own law. Each fails on a LEG, a selector the product
retired, in one case on a MEASURE a later ruling replaced. With the legs
and the measure brought to the product's current truth, the four split:

| Cell | Its leg's error on the tip | With the leg at the current truth | RULING |
|---|---|---|---|
| `audit-cells` "the switcher at 390" | waits for `[data-testid="testrun-table"]` | green: the menu 240px on its floor, rows 44 | STALE CELL |
| `audit-cells` "the new-dashboard popover at 390 spans >=90vw" | `.new-dash-pop` never renders | RED: the panel 326px, 83.6vw | STALE LOCATOR + PRODUCT DEFECT |
| `audit-cells` "the coarse-pointer floor at 390" (quarantined) | waits for `[data-testid="defect-search-input"]` | by the landed measure: 37 controls in reach, none under 44 tall, FOUR icon-only triggers 24 wide | STALE LEG + STALE MEASURE + PRODUCT DEFECT |
| `ds-runs-grid` "grouped by two keys at 1440" | waits for `[data-testid="testrun-table"] tbody tr.tor-list-row` | green: "16 test runs · in 4 groups", the heads sum to 16 | STALE CELL |

THE TWO DEFECTS, one sentence each (design 2):

- **D-A, the New-dashboard panel lost the mobile panel law in the engine
  migration.** `fix-a11y-floors-and-popovers` (`2b5bb950`, 2026-12-07)
  moved the popover onto `ui/TorPopover` and wrote the <=640 tier as
  `.new-pop { width: min(300px, calc(92vw - 26px)) }`: a `min()` that is
  the desktop width wherever 92vw minus 26px exceeds 300px, that is on
  every phone wider than 354px. The comment beside the rule still
  promises 92vw. The panel measures 326px = 83.6vw at 390 and at 640,
  where the law is at least 90vw.
- **D-B, the filter bar's four icon-only actions never took the 44px
  width.** STYLEGUIDE "A11y floors" and `fix-a11y-floors-and-popovers`
  design R8 made 44px wide the rule for every trigger with no visible
  text; that change fixed its named sites and the registry's own change
  (`unify-defects-runs-anatomy`) the registry's controls, and
  `TorFilter.vue`'s add-a-condition, save, expand and syntax-help actions
  stayed 24 wide (hit 24x44: the `.tor-hit` band reaches up and down
  only). The quarantine's own Reason names them ("the filter cluster
  (24x24)") under an owner that has landed.

WHY THE CELLS DID NOT CATCH IT: the unit tier reads source text, and the
L38 migration re-wrote the S-C4 unit pin to assert the inverted rule's
own text; the journey cell that measures the panel was red on a retired
class, so its law never ran. A red on a leg hides a red on the law.

## What Changes

- **D-A, THE PRODUCT FIX** (`DashboardNewPopover.vue`, the style block
  alone): the tier is its own rule. The form is 300px; under
  `@media (max-width: 640px)` it is `calc(92vw - 2 * var(--tor-space-3)
  - 2px)`, so the PANEL (the card: the form plus its 12px padding and 1px
  border a side) is the 92vw. Measured with the fix: 358.8px = 92.0vw at
  390 (19.2 to 378, the document 390 wide), 588.8px = 92vw at 640, 326px
  at 641 and at 1440, both themes.
- **D-B, THE PRODUCT FIX** (`TorFilter.vue`, the style block alone):
  under `@media (pointer: coarse)` `.tok.add` and `.torf-action` take
  `min-width: 44px`, their height kept, `TorToolbarMore.vue`'s own shape
  for the same rule. Measured with the fix: the four actions 44 wide,
  hit 44x44 at 390 on Defects and on Test runs, the document still 390
  wide; at 1440 with a fine pointer nothing changes (24x24, hit 24x25).
  THE CONSEQUENCE FOR THE DESIGNER (design 3, RULING R1): the input lane
  yields 80px at 390 (248 to 168 on Defects) and the Defects placeholder
  clips ("Search: words, status==o").
- **THE FOUR CELLS RE-PINNED** (design 4), each citing the source that
  holds the new truth (journey-battery "A stale journey is brought to the
  product's truth"):
  - the switcher cell waits on the two-line rows
    (`TestRunTable.vue`: `ul[data-testid="testrun-rows"]`), ruled by
    design-system "List tables below 1024 render as TorListRow rows"
    (`add-ui-page-anatomy`, `6aaed1e2`); its assertions are unchanged,
    plus the menu's box inside the viewport.
  - the popover cell measures the engine's card
    (`.tor-pop:has([data-testid="new-dashboard-popover"])`), settled, at
    390 (at least 90vw, inside the viewport, no widened page) and at 1440
    (the 300px density kept).
  - the coarse-floor cell loses its leg and its measure and its
    QUARANTINE: it opens the registry on `ds-defects-floors.e2e.ts`'s own
    facts, sweeps EVERY interactive element in reach by the landed
    measure (the hit where a tap lands, `fix-a11y-floors-and-popovers`
    design 5 and `ds-defects-floors`' `hitBox`; tall for all, wide too
    where icon-only; each control given room, clear of the sticky bars),
    and proves its own measure by a runtime clip. End of the quarantine:
    FIXED (test-strategy "A bulk quarantine is a dated, owned list that
    only shrinks": the product fixed in its zone, the annotation deleted
    in the same commit, the mutant reds the test at its line).
  - the grouped cell reads the nested grid
    (`TestRunGroupedList.vue`: `[data-testid="grouped-runs"]`, one
    collapsible head per level), ruled by web-ui-shell "The Test runs
    list nests its groups by level" (`improve-dashboards`, `b4a617ca`);
    the expectation stays the table's own.
- **THE UNIT PINS** (design 5): `auditFixCluster1.spec.ts`'s S-C4 pin
  re-cut (two rules: the tier's own; the inverted `min()` its mutant) and
  its S-C5 block grown by one pin (`TorFilter.vue` carries the coarse
  rule); `coarseFloor.vis.ts` grows one row (the four actions, a real tap
  on the help action's band).
- **THE MUTANTS, run by this spec's author where marked RUN** (design 5):
  m2a the inverted `min()` restored: the journey cell red, "got 83.6vw,
  326px" (RUN: the tip binary); m4 the count reading the envelope's total
  again: "Expected '16 test runs', received '3 test runs · in 3 groups'"
  (RUN); m3a the coarse rule dropped: the sweep reds naming the four
  (RUN: the tip binary); m1 the switcher's mobile cap dropped: the cell
  stays GREEN on the seed (RUN), which is a finding, not a pass (below).
- **Spec:** design-system, ONE requirement ADDED (the two width grammars,
  carried from the archived rulings into the main spec for the first
  time) and ONE MODIFIED (the coarse-pointer floor: the icon-only rule is
  general; the filter bar named; the journey sweep's measure).
- **Docs:** one phrase in `web/STYLEGUIDE.md` ("A11y floors" names the
  filter bar's four actions); the two journey files' headers.
- **No token, wire, grammar, migration, primitive or engine change.** Not
  breaking. No visual baseline moves (no baseline captures a coarse
  pointer, and none shows the New-dashboard popover: design 6).

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: ONE requirement, ADDED.
  - "The mobile panel widths follow the two grammars": a panel without a
    content-sized grammar spans at least 90vw at the <=640 tier (92vw
    landed); a content-sized panel keeps its 240px floor and its 90vw
    ceiling through `max-width`, tightened to the anchor-safe cap at the
    <=640 tier; the panel of record is the whole box; a width rule is
    read by what it computes at the tier. Scenarios: the New-dashboard
    popover at 390 and 1440; the crumb switcher's menu; an engine
    migration keeps the law.
- `design-system`: ONE requirement, MODIFIED.
  - "The coarse-pointer floor reaches the named sites": the block as the
    main spec reads it, plus one paragraph (the icon-only rule is
    general: 44px wide under a coarse pointer with the height kept, on
    any surface; the filter bar's four actions named; the journey sweep's
    measure) and one scenario, "The filter bar's actions at 390".
- NOT MODIFIED, and why: `web-ui-dashboards` "The board's popovers ride
  the one popover engine" (its "content, testids and behaviour SHALL be
  unchanged" is the sentence D-A broke; the fix restores it, the width
  law itself is design-system's); `web-ui-defects` "Every registry
  control meets the floors on a touch screen" (the filter's actions are
  `TorFilter`'s, not the registry's, and its cell `ds-defects-floors`
  P6 is untouched); `ui-shell` "Mobile parity for the switcher, the
  status numbers, the defect counts, and the scroll hide" (its
  `min(90vw, max-content)` is the project switcher's formula before the
  floor and the anchor-safe cap: the added requirement names itself the
  later ruling; the block's rewrite is the master's F-gap review);
  `journey-battery` and `test-strategy` (this change applies their
  requirements and writes no new one).

## Impact

- **Code (by symbol; five zones, design 6):** Z1
  `web/src/components/dashboards/DashboardNewPopover.vue` (the `.new-pop`
  rule); Z2 `web/src/components/filter/TorFilter.vue` (one coarse rule
  after `.torf-action:disabled`); Z3 `web/tests/journey/audit-cells.e2e.ts`
  and `web/tests/journey/ds-runs-grid.e2e.ts`; Z4
  `web/tests/auditFixCluster1.spec.ts` and `web/tests/visual/coarseFloor.vis.ts`;
  Z5 `web/STYLEGUIDE.md`. `App.vue`, `TestRunTable.vue`,
  `TestRunGroupedList.vue`, `TestRunsView.vue`, `TorPopover.vue`,
  `base.css`, the tokens and every other journey untouched.
- **THE ORDER:** Z2 was `fix-named-card-keyboard-walk`'s file; that
  change landed (`af6ae6cb`), so `TorFilter.vue` is free. Z5 shares
  `web/STYLEGUIDE.md`'s "A11y floors" bullet with
  `fix-pickers-combobox-laws` (in implementation: one hunk after the
  empty listbox's sentence; this change's a dozen lines earlier): this
  change's hunk lands after it, or the master folds it by pathspec. No
  other zone is open.
- **Found on the way, flagged to the master, NOT absorbed (design 7):**
  F-ceil (the switcher cell's ceiling half cannot fail on the seed: the
  mobile-cap mutant leaves it green); F-gap (the audit's two design-system
  deltas never reached the main spec: this change carries their rulings
  in, the remaining blocks of those deltas are the master's to review);
  F-scroll (a control passing under the sticky top bar of the registry's
  one scroller reads short for as long as it is under it: the nature of a
  sticky bar over a scroller, not a floor defect; the sweep gives each
  control room first); F-shell (ui-shell's switcher sizing is the formula
  before the floor and the anchor-safe cap: stale in the main spec, named
  by the added requirement as the earlier ruling, its rewrite the master's
  F-gap review); F-scope (the carried width law reads "every panel" and
  three trigger panels at 390 follow neither grammar: the master rules,
  scope or sweep).
- **The cost of a stale leg:** each of the four hid its law for five to
  eight days; D-A shipped on the day of its migration.

## Deferred

NONE of this change's own. The five findings above are recorded in the
ledger by the master, each with its numbers (design 7); none is this
change's to take.
