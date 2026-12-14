# Design: fix-journey-preexisting-reds

## 1. The measurement: what the four reds are on the tip

THE SETUP: a clone of the worktree at `d37d20fb` under `~/.tmp-ci/jpr-spec`,
branch `jpr-spec`; the web built by hand (`vue-tsc -b`, `vite build`, the
embed bridge) and the binary with the dist embedded, under the compile
slot, the Go compile at four workers; the scratch server on the private
port 8933 with the recipe's own seeds (`demo-seed.sh`, `seed-journey.sh`).
No `pnpm install`, no devtool or just web build. The four cells run as
they stand, then their LAWS are measured with their legs replaced.

THE FIRST FACT: every red is a LEG. Each cell dies in a `waitForSelector`
or a `toBeVisible` on a selector the product retired; no law assertion
runs. The landing log agrees (`journeys.log`: four "waiting for locator"
lines, three of them test timeouts).

| # | Cell | The leg, and who retired it | The law, measured on the tip with the leg at the truth |
|---|---|---|---|
| 1 | `audit-cells.e2e.ts` "the switcher at 390: the menu is CONTENT-SIZED on its 240px floor with 44px rows" | `[data-testid="testrun-table"]`: below 1024 the List is `ul[data-testid="testrun-rows"]` (`TestRunTable.vue`, the tier switch; `add-ui-page-anatomy`, `6aaed1e2`, 2026-12-01) | HOLDS. At 390: no table, 16 two-line rows; the trigger 74x28; the menu 240 wide on its floor (70 to 310), computed `min-width: 240px`, `max-width: 300px`; option rows 44 and 44; All-projects 44; zero failed fetches |
| 2 | `audit-cells.e2e.ts` "the new-dashboard popover at 390 spans >=90vw" | `.new-dash-pop`: the popover rides `ui/TorPopover` since law L38 (`fix-a11y-floors-and-popovers`, `2b5bb950`, 2026-12-07); the form is `[data-testid="new-dashboard-popover"]`, the card `.tor-pop` | BROKEN. The card 326px = 83.6vw at 390 and at 640 (50.9vw); 326 at 641 and at 1440 |
| 3 | `audit-cells.e2e.ts` "the coarse-pointer floor at 390" (QUARANTINED, `test.fail`) | `[data-testid="defect-search-input"]`: the registry's filter is the one `TorFilterBar` (`add-ui-page-anatomy` lane B, `4e4773fa`, 2026-12-01; `defectsRegistryFilter.spec.ts` pins the old testid gone). The MEASURE too: the element's OWN box 44x44 | The own-box sweep lists 20 on the tip. By the landed measure (the hit where a tap lands): 37 controls in reach, NONE under 44 tall, FOUR icon-only triggers 24 wide: `[filter-add]`, `[filter-save]`, `[filter-expand]`, `[filter-help]`, each own 24x24, hit 24x44 |
| 4 | `ds-runs-grid.e2e.ts` "Test runs grouped by two keys at 1440: the header counts the runs (P1-B)" | `[data-testid="testrun-table"] tbody tr.tor-list-row`: every grouping renders the nested grid since `improve-dashboards` (`b4a617ca`, 2026-12-06; web-ui-shell "The Test runs list nests its groups by level") | HOLDS. The count line "16 test runs · in 4 groups"; the three level-1 heads read 10, 5, 1; the four leaf heads sum to 16; the palette's word "no results", never "no-results" |

THE TIMELINE: cell 3 was quarantined on 2026-11-28 (`54cadef6`) as the one
true red; its leg died three days later, under the annotation, so the run
reported an expected failure whose cause had changed. Cells 1 and 4 went
red on their legs on the landings that moved the contracts. Cell 2 went
red on 2026-12-07, the day its law broke.

THE RULINGS:
- Cells 1 and 4 are STALE CELLS: a landed ruling moved the contract and the
  law holds. This change re-pins them, citing the ruling (journey-battery
  "A stale journey is brought to the product's truth").
- Cell 2 is a STALE LOCATOR over a PRODUCT DEFECT (D-A): the landed law did
  not move (`fix-a11y-floors-and-popovers`' own delta: "Their content,
  testids and behaviour SHALL be unchanged"); the product broke it.
- Cell 3 is a STALE LEG and a STALE MEASURE over a PRODUCT DEFECT (D-B): the
  landed rulings replaced the own-box floor with the hit-area floor
  (`auditFixCluster1.spec.ts`'s S-C5 block pins "the button family extends
  its HIT area, never its box"; `fix-a11y-floors-and-popovers` design 5;
  `unify-defects-runs-anatomy`'s `hitBox`), and the filter bar's actions
  are under the general icon-only rule they landed.

## 2. D-A: the New-dashboard panel's mobile width

THE CAUSE, one sentence: `2b5bb950` replaced the tier rule
(`.n-popover.new-dash-pop { width: 92vw }` under `max-width: 640px`, the
form `auto`) with one rule on the form,
`width: min(300px, calc(92vw - 26px))`, whose comment still reads "At the
<=640 tier the panel spans 92vw": `min()` returns 300px wherever
`92vw - 26px` exceeds it, that is above a 354px viewport, so no phone
sees the tier.

THE LAW IT BREAKS: `fix-audit-cluster-1`'s design-system delta (archived
2026-11-26): "panels WITHOUT a content-sized law span >=90vw at the <=640
tier", its scenario "The form popover spans the mobile panel law: WHEN the
new-dashboard popover opens at 390px THEN the popover box spans at least
90vw (92vw landed)"; `add-frontend-audit`'s: "a panel WITHOUT a
content-sized grammar dropping under 90vw on mobile ... THEN the standing
suite fails". FINDING F-gap: neither block is in `openspec/specs/` today
(`git log -S` finds no commit that carried either there). This change
ADDS the requirement to design-system with their rulings (the spec delta).
The one panel-width law the main spec DOES hold is ui-shell's, for the
project switcher's menu (`min(90vw, max-content)`, fix-mobile-parity-2's
formula): the added requirement names it the earlier ruling (F-shell,
design 7).

THE FIX (Z1, `DashboardNewPopover.vue`, the scoped style block): the tier
is its own rule.

    .new-pop { ...; width: 300px; }
    @media (max-width: 640px) {
      .new-pop { width: calc(92vw - 2 * var(--tor-space-3) - 2px); }
    }

The panel of record is `.tor-pop` (`TorPopover.vue`: `padding:
var(--tor-space-3)`, a 1px border a side), so the form is the tier's
92vw less the card's 26px of chrome. The breakpoints law holds (640 and
1023 only). The comment is reworded to say what the rule computes.

MEASURED WITH THE FIX (the rebuilt bundle, `index-BfQznwHs.js`): 390: the
form 332.8, the card 358.8 = 92.0vw, left 19.2, right 378, the document
390 wide, light and dark; 640: 588.8 = 92vw; 641: 326; 1440: 326 in both
themes, the tip's own numbers. The pair: `~/.tmp-ci/jpr-spec-logs/shots/`
(`before/` on the tip's binary, `after/` on the fix), both themes.

## 3. D-B: the filter bar's four icon-only actions

THE CAUSE, one sentence: `.tok.add` and `.torf-action` are 24 wide
(`--tor-filter-token-h`) and wear `.tor-hit`, whose band reaches up and
down only ("never sideways into an adjacent inline target"), so on a
coarse pointer they hit 24x44.

THE LAW IT BREAKS: `web/STYLEGUIDE.md` "A11y floors": "Since
fix-a11y-floors-and-popovers that is every icon-only square trigger's
rule (no visible text: its hit area stands 44 wide as well as 44 tall);
a text control keeps its own width"; that change's design R8: "This
change makes that the rule for every trigger with no visible text". The
main spec's sentence is scoped to its table ("An icon-only trigger among
them"): the filter bar was no named site, which is how it was missed.
This change MODIFIES the block: the rule stated generally, the filter bar
named (the spec delta).

THE COMPARE BEFORE THE LIFT (test-strategy "A bulk quarantine...": "the
sweep SHALL compare before it lifts"): 39 under 44 at the quarantine
(own box, 2026-11-28) ; 20 on the tip by the same sweep: the skip link
(off-screen until focused), the crumb root 44x20, the pane head's four
verbs (28, 28, 32 and 26 high), the quick row's and the chip strip's ten
32-high controls, and the filter's four 24x24 actions; by the landed
measure the fifteen controls in reach among them hit 44 tall (their
bands), the skip link is out of reach, and the four actions hit 24 wide.
With the fix: none.

THE FIX (Z2, `TorFilter.vue`, one rule after `.torf-action:disabled`):

    @media (pointer: coarse) {
      .tok.add,
      .torf-action {
        min-width: 44px;
      }
    }

`TorToolbarMore.vue`'s shape for the same rule ("the trigger stands 44
WIDE (its .tor-hit band is already 44 high): the box keeps its height").
Fine pointers are untouched: the rule sits under `(pointer: coarse)`.

MEASURED WITH THE FIX: Defects at 390, light and dark: the four actions
44 wide (own 44x24), hit 44x44; the input lane 248 to 168; the document
390 wide. Test runs at 390: 240 to 160, "Filter test runs" whole. Test
runs at 820 with touch: 434 to 354. At 1440 with a fine pointer, Defects
and Test runs: 24x24, hit 24x25, the input 224 and 434, the tip's own
numbers.

RULING R1 (the designer's, `lane-designer`, BEFORE the UI review): at 390
the Defects placeholder clips, "Search: words, status==o" (160px of text
room). Four 44-wide targets and a 248px lane do not fit a 374px row; the
letter of R8 and a whole placeholder cannot both hold at 390 without an
information-architecture change (fewer actions on the row at the compact
tier), which is a designer's change, never a side-fix. THE DEFAULT: the
placeholder is the bar's hint at rest and the bar's documented law
already calls it decorative ("the + button opens the picker; focus flips
the bar to the editing overlay, where ... typing happens",
`TorFilter.vue`, `.inputrow`); accept the clip, record it beside the
STYLEGUIDE phrase, and let the opus UI review judge the pair. The
alternative: shorter compact copy for the Defects placeholder; a third
road, one CSS line, for the designer: an ellipsis on the placeholder at
rest, if the engines honor `text-overflow` on `::placeholder` (the
designer's probe decides), which reads as a truncation, not a broken
clip. Either way
the ruling is RECORDED in the change before the fix round closes; the
precedent is named (a clipped placeholder was a P1 of an earlier UI
review), so silence is not an option.

## 4. The four cells re-pinned (Z3)

Each rewrite cites the source that holds the new truth; no assertion is
loosened; every cell keeps its fetch guard. THE SPEC AUTHOR'S RUNNABLE CUT
of the four cells, green on the fixed build and red where design 5 says,
is `~/.tmp-ci/jpr-spec-logs/scratch/repr.e2e.ts` (its own Playwright
config beside it, against a scratch server through `TOR_JOURNEY_BASE`),
with the probes and the shots under `~/.tmp-ci/jpr-spec-logs/`: a
starting point for the implementer, whose test mechanics are their own
(A4).

CELL 1 (the switcher). The leg: `page.waitForSelector('ul[data-testid="testrun-rows"] > li.tor-list-row[data-testrun]')`
(`TestRunTable.vue`, `data-testid="testrun-rows"`; design-system "List
tables below 1024 render as TorListRow rows"). The assertions as they
stand (the floor at least 240, wider than the trigger by 40, the cap at
most 300.5, the option row and All-projects at least 43.5), plus the
menu's box inside the viewport (left at least 0, right at most 390.5).
The header's "cell 1" paragraph gains the tier sentence.

CELL 2 (the New-dashboard popover). The panel of record:
`.tor-pop:has([data-testid="new-dashboard-popover"])`, its width read by
the file's `settledWidth` (the engine's entrance is a scale transform;
the journey-battery law binds new code to a fact, not a fixed sleep). At
390: width / 390 at least 0.9; left at least 0; right at most 390.5; the
document at most 390 wide (Law L38's "An open panel never widens the
page"); Escape closes it. At 1440, a second context: the card under
340px (the 300px density plus the card's chrome). The comment's "AFTER:
the <=640 tier spans 92vw" stays true again.

CELL 3 (the coarse-pointer floor; the quarantine lifted). The leg: the
registry's own facts (`ds-defects-floors.e2e.ts`'s `openRegistry`: the
app ready, `[data-testid="defect-list"]`, the first treeitem), and the old
testid asserted gone. THE SWEEP, the cell's own function: every element
of the audit's INT selector that renders a box, measured in a position
where its box lies WHOLLY between the sticky top bar (`header.topbar`)
and the bottom tab bar: pass A is the page at rest (the old cell's
world), the later passes page the registry's one scroller
(`[data-testid="defect-list"]`) down, each pass waiting on the scroll
position as a fact and the self-check's restore leg on a settled read
(journey-battery "A journey waits on a stable fact", which binds new
journey code: no fixed sleep); chrome inside a bar is measured at
rest; a strip's item off to the side is scrolled into reach by its own
strip. THE HIT: from the control's centre (floored and ceiled) a 1px walk
each way while `document.elementFromPoint` resolves inside the control
(`ds-defects-floors`' `hitBox`; `coarseFloor.vis.ts`'s `sweepOf`). THE
LAW: every measured control hits at least 44 tall; a control that renders
no visible text (no text node outside `.tor-sr` or an `aria-hidden`
ancestor with a range box of 2px or more) hits at least 44 wide; a text
control keeps its width. THE WORLD, stated: an element no pass frees
whole is a finding (`neverFree`, asserted empty; measured: none); the
skip link is off-screen until focused and keyboard-only (logged as out of
reach, measured: that one alone). THE SELF-CHECK (design-system: "the
coarse-floor cell SHALL prove its own measure"): `[data-testid="registry-refresh"]`'s
parent set to `overflow: hidden` at the control's own height reads below
the floor through the same sweep, and reads the floor again once
restored. `test.fail(` and the QUARANTINE block are deleted together
(`scripts/check-quarantine.sh` reads both; the count falls by one).

CELL 4 (the grouped runs). The leg: `[data-testid="grouped-runs"] table`
and the count line (`TestRunGroupedList.vue`,
`data-testid="grouped-runs"`). The table's own truth: the level-1 heads
(`tr.ghead[data-level="1"]`, `.gcount` parsed) sum to the runs; every
band opened until the leaf heads (`tr.ghead.leaf`) render; the leaves are
the groups and sum to the same runs (web-ui-shell "The grouped list tells
whole truths"). The count line (`[data-testid="tor-page-header-count"]`)
contains "{runs} test runs", does not match `\b{groups} test runs`, and
contains "in {groups} group"; the palette's word through
`tr.ghead .gval`. No number is written: the seed drifts (the same
cell read "in 4 groups" in this spec's first measurement and "in 3
groups" half an hour later, the seed's two live runs having finished),
which is why the expectation is the table's own.

## 5. Pins and the mutants that red them

| Pin | Zone | Reds on | Run |
|---|---|---|---|---|
| J1 the switcher cell | Z3 | the tier's rows gone below 1024 (the wait); the floor rule dropped (the menu under 240 on the seed's short names); the cap: see F-ceil | green on tip and fix |
| J2 the popover cell | Z3 | m2a the inverted `min()` restored: "got 83.6vw, 326px"; m2b the tier's media dropped: the 1440 half (the form 1298.8, the card 1324.8: the tier's 92vw gone global); m2c the form's width rule deleted: the card at its content's width, under 90vw | m2a RUN on the tip binary; m2b, m2c by reading |
| J3 the sweep cell | Z3 | m3a the coarse rule dropped: the four named, "own 24x24 hit 24x44"; m3b `min-width` written `min-height` (the box grows): the four named at 24 wide; m3c the runtime clip: the self-check's own red | m3a RUN on the tip binary; m3c RUN in the cell (green on the fix) |
| J4 the grouped cell | Z3 | m4 `count` reading the envelope's total again: "Expected '16 test runs', received '3 test runs · in 3 groups'"; the leaf sum drifting from the level-1 sum: the whole-truths line | m4 RUN |
| U1 `auditFixCluster1.spec.ts`, S-C4 block, re-cut | Z4 | `.new-pop` carrying `width: 300px`; a `@media (max-width: 640px)` block setting the form's `calc(92vw - 2 * var(--tor-space-3) - 2px)`; `not.toMatch(/min\(300px,\s*calc\(92vw/)`: m2a and m2b red; the raw `26px` gone (U1's own `not.toMatch(/26px/)`: the token lint polices definitions and tier lines, not raw px) | by reading |
| U2 `auditFixCluster1.spec.ts`, S-C5 block, one pin | Z4 | `TorFilter.vue` carrying `@media (pointer: coarse)` with `.tok.add` and `.torf-action` and `min-width: 44px`; m3a and m3b red | by reading |
| V1 `coarseFloor.vis.ts`, one row | Z4 | Defects registry: the four actions by `sweepOf` (44x44); a real tap 1px inside the help action's left band opens the syntax help and Escape closes it; m3a red | by reading |

THE LANE'S OWN RECORD: the implementer runs each mutant once and records
the red line beside it (A9 reads the record; the reviewer re-runs the
risky ones: m2a, m3a, m4).

## 6. Zones, docs, baselines, the landing order

| Zone | Files | The edit |
|---|---|---|
| Z1 | `web/src/components/dashboards/DashboardNewPopover.vue` | the scoped style block: the two rules, the comment |
| Z2 | `web/src/components/filter/TorFilter.vue` | one coarse rule after `.torf-action:disabled` |
| Z3 | `web/tests/journey/audit-cells.e2e.ts`, `web/tests/journey/ds-runs-grid.e2e.ts` | the four cells, the headers, the quarantine lifted |
| Z4 | `web/tests/auditFixCluster1.spec.ts`, `web/tests/visual/coarseFloor.vis.ts` | U1, U2, V1 |
| Z5 | `web/STYLEGUIDE.md` | "A11y floors" names the filter bar's four actions; R1's outcome beside them |

UNTOUCHED: `App.vue`, `TestRunTable.vue`, `TestRunGroupedList.vue`,
`TestRunsView.vue`, `TorPopover.vue`, `TorToolbarMore.vue`, `base.css`,
`tokens.css`, `ds-defects-floors.e2e.ts`, every other journey and spec.

THE ORDER: `fix-named-card-keyboard-walk` owned `TorFilter.vue` and has
LANDED (`af6ae6cb`, 2026-12-09; its archive pending): Z2 is free.
`fix-pickers-combobox-laws` (in implementation) holds the picker files
and ONE HUNK of `web/STYLEGUIDE.md`'s "A11y floors" bullet (after the
empty listbox's sentence); this change's Z5 hunk sits a dozen lines
earlier in the same bullet (the 44-wide enumeration): it lands after the
pickers' hunk, or the master folds it by pathspec. Z1, Z3 and Z4
conflict with nothing open.

THE BASELINES: none moves. No visual baseline is taken with a coarse
pointer (`hasTouch` appears in `coarseFloor.vis.ts` alone, which measures
and compares no image), and no baseline shows the New-dashboard popover
open (`grep new-dashboard tests/visual/*.vis.ts`: nothing). The fine
pointer's pixels of both surfaces are the tip's (measured, design 3).

THE WEB GATES AT THE LANDING (the lane-worker law): `bash
scripts/token-lint.sh`, `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
`reportTypeFloor.spec.ts` by file beside the change's own slice
(`auditFixCluster1.spec.ts`, the four journey cells by file on the
lane's scratch server), then the whole journey once on the committed tree
(the master's check): 208 run, 0 failed, the quarantine count one lower.

## 7. Not taken (with the why), and found on the way

- NOT TAKEN, F-ceil: the switcher cell's ceiling half (at most 300.5)
  cannot fail on the seed. Measured: the menu reads its 240 floor (the
  longest project name is `demo`); the mutant m1 (the mobile cap dropped
  from `App.vue`) leaves the cell GREEN (RUN: the menu 240, the computed
  `max-width: 351px`). Making it able to fail needs a long-named project
  in the switcher's one list, and that list is one width: with the probe
  present the FLOOR half can no longer fail. Two worlds, one server: not
  this change's to seed into the shared scratch (a world change the
  master rules: a probe seeded by `seed-journey.sh`, sorting after
  `demo` per `helpers.ts`' rail-link law, and a second cell). The unit
  pin (`auditFixCluster1.spec.ts`, S-C4: the cap's rule and grammar)
  stands meanwhile. The assertions are kept byte for byte.
- NOT TAKEN, F-gap: the two audit deltas never reached the main spec.
  This change carries the WIDTH law in (its cells' law). The rest of
  those two blocks (the S-C2 scroll law, the S-C5 own-box sentence, the
  S-C6 and S-C8 sentences, the harness requirement) is the master's to
  review: one of them (own box, 44px) now CONTRADICTS the landed hit-area
  rulings and must not be carried in as written.
- NOT TAKEN, F-shell: ui-shell "Mobile parity for the switcher, the
  status numbers, the defect counts, and the scroll hide" still sizes the
  project switcher's menu to `min(90vw, max-content)`: the formula before
  add-frontend-audit's floor and fix-audit-cluster-1's anchor-safe cap,
  stale in the main spec since 2026-11-26 (the code and cell 1 follow the
  later rulings; `App.vue`'s `.tor-switcher-menu` carries them). The
  added requirement names the precedence; rewriting that block is the
  master's F-gap review, not this change's zone.
- NOT TAKEN, F-scope (the master rules: scope or sweep): the carried law
  reads "every panel" and was measured on S-C4's class alone; by reading,
  at 390 three trigger panels follow neither grammar:
  `TorToolbarMore.vue`'s command menu (`.pop.menu`: a 200px floor,
  content-sized), `MilestoneCombobox.vue`'s list (`.mst-pop`: 280 to
  360px) and the Defects Overview's fact popover (`OverviewTab.vue`,
  `.ov-pop`: `max-content` under `min(480px, 90vw)`), plus the nav tip
  (`NavInfoItem.vue`, `.nav-info-tip`, under `min(400px, calc(100vw -
  80px))`) if the law reads tips as panels; none is measured by a cell.
  The author's gloss "a menu of unrelated rows" is dropped from the delta
  for that reason (it would read the command menu under the 90vw law).
- NOT TAKEN, F-scroll: in the registry's one scroller a control passing
  under the sticky top bar reads short for as long as it is under it
  (measured: the refresh 44x38 with the list scrolled 6px, the Sort
  control 34 tall at the scroll's end). That is a sticky bar over a
  scroller, not a floor defect (the landed cells centre their controls
  before measuring); the sweep gives each control room first and states
  it. If the master wants the scroll's end measured too, it is a cell of
  its own with its own numbers.
- NOT TAKEN: a `--tor-*` token for the 44 (none exists; `TorToolbarMore.vue`
  writes the raw 44 under the same rule; a token is the design system's
  change).

## 8. The review tiers

THE SPEC: opus round 1 (A6); the re-checks on sonnet (A5: round 2 is
APPROVED or APPROVED-WITH-FOLDS). THE CODE REVIEW (sonnet: two style
rules on product components and four cells): by mutation, the lane's
record read, m2a, m3a and m4 re-run (A9). THE UI REVIEW (opus, A10, on the
same commit): the New-dashboard popover at 390 in both themes against
`after/newdash-390-*.png`; the filter row at 390 on Defects and Test runs
in both themes against `after/defects-390-*.png` and
`after/testruns-390-light.png`, and Defects at 390 once with a token
filter applied (the 80px then comes from the chips lane: more chips
behind the +N pill, R1's second half); 1440 in both themes against the
`before/` shots (nothing may differ); the glance; R1's recorded outcome
judged.
Visual verification's tier (the testorama-design law): sonnet for the two
components' layout and state, opus for the surface audit; a screenshot
pair per surface, localStorage cleared, the theme asserted before each
shot.
