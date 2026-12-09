# Fix the grouping picker's combobox laws: the search names its cursor, the cursor belongs to a row and a search rests it on no none row, and the picker speaks

## Why

THE MASTER'S BRIEF, verbatim: "THE FINDING (P2): the grouping picker's
combobox laws. Its measure, candidate rulings (N1 to N3 on the none row's
place), pins and mutants are drafted in
`openspec/changes/fix-pickers-combobox-laws/proposal.md` under Deferred. In
short: after a matching search the cursor rests on "No grouping" (a row
always listed), so Enter applies no grouping; aria-selected tracks the
cursor, not the pick; the picker names no active descendant. Measure first
on the tip, in both themes at 1440 and 390. Write
`openspec/changes/fix-grouping-picker-combobox-laws/`: proposal, design
(400 lines or fewer), tasks, spec deltas cut from the CURRENT main specs;
the pins and their mutants; the zones (`TorGroupByPicker.vue`, its spec
file, a new journey file; no file shared with the changes in flight: the
race holds `TorFilter.vue`, `torFilter.spec.ts` and `runsFilterBar.spec.ts`;
the pickers hold `TorFilterPicker.vue` and `TorFilterValueStep.vue`).
Reply: the commit, the measured facts, the none-row ruling you recommend,
the zones, the risks." (The brief's lane instructions, the clone on the
branch `gpl-spec` and the private port 8945, are this lane's method:
design, THE MEASURE.)

MEASURED, ON THE BUILT TIP (design 1; Chromium 156.0.8078.4, four cells:
the light and the dark theme at 1440 with a fine pointer and at 390 with
touch, every line alike in all four). A MATCHING SEARCH: "ver" typed a
letter at a time lists "No grouping", "Verdict" and a registry row; the
cursor STAYS ON "NO GROUPING" (selected, filled) and ENTER APPLIES NO
GROUPING (the control reads "Group by: None", the URL carries no
`group_by`). The harm by the level: at `verdict › env` "life" then Enter
loses BOTH levels; in the first chip's picker at `verdict › env` it
REMOVES that level ("Group by: env"; one ArrowDown first, and each pick
lands as it should). THE CURSOR IS A
POSITION NUMBER: the fourth row of the Run view ("Run ref") stayed fourth
under "e" and became "Lifecycle"; the sixth row of the Label view
("feature") became "parentSuite"; the third row ("Lifecycle") became
"Verdict" under "e" and "env" under "v", Enter applying each. A SEARCH
THAT MATCHES NOTHING leaves "No grouping" selected under the note and
Enter REMOVES THE GROUPING. THE TREE: the combobox (named by its
placeholder) reads `expanded`, `controls` and `autocomplete=list` and
names NO active descendant in any state (the arrows flip only the
options' selected flags); `aria-selected` is the cursor's while the
picked row reads unselected; `#tor-live` stays EMPTY through every
state; axe reads zero violations and zero incomplete over the panel in
every cell and state. THE CANDIDATES, emulated in the page: the cursor
named reads zero everywhere; the reference left on with the cursor
nowhere reds `aria-valid-attr-value` CRITICAL; the none row hidden while
a search is typed jumps the list 33 px (45 at 390) under the typing hand
and, with nothing matched, an EMPTY listbox (`aria-required-children`,
critical).

THE CAUSE (design 2), measured and cited: `flatRows` pins the none row
first and `activeIdx` is an index that `watch(flatRows)` clamps, so a
cursor resting on index 0 is in range under every search; no binding
names the cursor; the picker never calls `announce`.

## What Changes

- **THE SEARCH NAMES ITS CURSOR (design 3.1).** `TorGroupByPicker.vue`'s
  search carries `aria-activedescendant` naming the cursor's row (that
  option's id) exactly while the cursor rests on a row, and none while it
  rests nowhere (a reference to nothing reds `aria-valid-attr-value`
  critical, measured in all four cells).
- **`aria-selected` IS RULED THE CURSOR's (design 3.2; the archived code
  review's OBS-1).** The cursor's row is the listbox's one selected option
  and none other: the tip binds it so, and the ruling pins it (bound to the
  pick, a reader is told "Verdict selected" while Enter applies "No
  grouping": measured). The pick stays the control's name, the chips and
  the picked fill.
- **THE CURSOR BELONGS TO A ROW AND A SEARCH RESTS IT ON NO NONE ROW
  (design 3.3: candidate N2, the none row's place).** The cursor's state is
  its row, never a position. "No grouping" is its HOME at rest (at open and
  on a group switch, as before) and stays the pinned first row of every
  view. WHILE a search is typed, on every change of the matched rows the
  cursor rests on the field row it rested on while that row is still
  matched, and ELSE on the first field row matched: from home (the
  finding), from a walk to the none row, once its field row has left the
  list, from nowhere once a field row is matched; with no field row
  matched it rests NOWHERE, its row remembered, Enter is QUIET (no level
  applied, removed or replaced) and an arrow from nowhere rests it on the
  none row; the arrows and the hover may rest it on the none row until the
  search changes again; the search cleared returns it to its row where the
  shown group lists it, else to home. ONE settle, no first-letter case.
- **THE PICKER SPEAKS (design 3.4).** Two words through `layers.ts`'s
  `announce` (the polite `#tor-live`, its node replaced): "No matching
  field." when a search comes to match nothing (the archived deferred
  word, as the defects picker speaks "No matching defect."); "<group
  label>, <n> fields" when the keyboard switches group.
- **The pins (design 4):** journey cells in a NEW file at 1440 in both
  themes and at 390 with touch (the finding, on the add picker and a chip's;
  the named cursor; the cursor's law; the words), the unit cells in a new
  describe of the picker's own spec file, the standing cells kept green,
  the UI pairs (the cursor's fill on the first match).
- **The mutants:** each pin's, named per pin (design 4).
- **Spec:** ONE MODIFIED requirement (below), cut from the current main
  spec (`e98d8976`; the block byte-identical at `81badbb9`).
- **Docs:** the block and the component's header comment; no styleguide
  hunk (no line of `web/STYLEGUIDE.md` states a cursor law: nothing is
  falsified; the file is the daily micro's alone in flight, the pickers'
  hunk landed; a sentence for its "The grouping levels" passage queues to
  the next micro, A13).
- **No engine, host, token, wire, grammar, migration, CSS, list-shape or
  Escape change.** The listbox never empties (the none row stays listed),
  so no empty-listbox law comes to this picker. Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `design-system`: ONE requirement, MODIFIED.
  - "Grouping levels are one primitive": the block AS THE MAIN SPEC READS
    IT (byte for byte at `e98d8976`: its 333 lines kept in order, one of
    them split where the law is inserted, its words kept; 155 added; none
    dropped; its 22 scenarios kept as they stand) plus one law, THE SEARCH
    NAMES ITS CURSOR, THE CURSOR BELONGS TO A ROW AND A SEARCH RESTS IT ON
    NO NONE ROW, and five scenarios: "A search rests the cursor on no none
    row", "The search names its cursor", "The cursor belongs to a row
    across a search", "The picker speaks its empty search and its group
    switches" and "The laws in the unit tier", each naming its mutant.
- NOT MODIFIED, and why: `web-ui-query-builder` "One filter component,
  every surface" (the pickers' block, landed at `dc5a79ab`: its four laws are the
  FILTER picker's; this change APPLIES the named cursor and the cursor's
  law to the grouping picker and cites them); design-system "The popover
  keyboard contract" (the engine does not move: the picker's keys, its
  roving and its close paths are its own, the engine's header §3.6);
  `web-ui-reports` "Run context in nav" (the cursor's law's home, landed:
  cited, not edited); the hosts' blocks (web-ui-dashboards,
  web-ui-defects, web-ui-shell: they name the primitive and state no
  cursor law).

## Impact

- **Code (by symbol; three zones and the block, design 8):** Z1
  `web/src/components/filter/TorGroupByPicker.vue` (the cursor's state by
  row and its derived index; the settle on every change of the matched
  rows; ONE settle on every change of the matched rows; the home at open and on a group
  switch; the keys', the hover's and Enter's reads; the search's
  `aria-activedescendant`; the two words; the header comment); Z2
  `web/tests/torGroupByPicker.spec.ts` (a NEW describe: the combobox laws;
  its standing cells stay green); Z3
  `web/tests/journey/grouping-picker-combobox-laws.e2e.ts` (new); Z4 the
  block (`openspec/specs/design-system/spec.md`, MODIFIED at the landing).
  NOT TOUCHED: `TorFilter.vue`, `torFilter.spec.ts`,
  `runsFilterBar.spec.ts` (the race's); `TorFilterPicker.vue`,
  `TorFilterValueStep.vue`, `torFilterPicker.spec.ts` (the pickers');
  `TorGroupLevels.vue`, `TorPopover.vue`, `layers.ts`, `groupDims.ts`,
  `filterContexts.ts`, the CSS, `web/STYLEGUIDE.md`, `web/styleguide/*`,
  `web/tests/designLaw/*` (the ratchet's lists stay empty),
  `ds-runs-narrow.e2e.ts`, `switcher-overflow-tab.e2e.ts` (guards, run by
  the lane).
- **Pins and mutants (design 4):** eight pins; the mutants that red them
  named per pin.
- **Docs:** the block and the component's header comment (rule 5); no
  other line is falsified.
- **THE ORDER (design 3.7):** after the daily micro
  `fix-micro-2026-12-09` lands. Its spec (landed at `7675392e`, after this
  brief) holds two items in this change's zones: H-3 removes one template
  line of `TorGroupByPicker.vue` (the section head's unused id binding) and
  H-5 rewords one parenthetical of this block. No other change in flight
  shares a file with this one (the race's and the pickers' zones are
  disjoint from it, file by file). The block is RE-CUT at the landing by
  its script, as every MODIFIED block is.
- **Measured, not assumed:** this lane built the tip by hand (the clone at
  `~/.tmp-ci/gpl-spec`, the worktree's `node_modules` symlinked, no
  install, the compile slot around the whole) and measured the tip and the
  candidates on its private server (127.0.0.1:8945, the demo and journey
  seeds): the logs under `~/.tmp-ci/gpl-spec-logs/` (`measure-tip.log`,
  `candidates.log`, `extra.log`, `rawprops.log`), the shots under
  `~/.tmp-ci/gpl-shots/{tip,candidates}/`. The figures in the delta's
  scenarios are these; the implementer re-measures at its own build and
  reports any that moves.

## Deferred

- **The open's home ("where the reader is"):** the cursor rests on the none
  row at open, so Enter at open applies "No grouping" (in a chip's picker:
  removes the level). The cursor spec's constant (a cursor starts where the
  reader is: the milestone combobox's, the run switcher's) would park it on
  the picked dimension's row: a NEW logic question (the add picker has no
  picked field row, its `modelValue` pinned empty; a registry dimension
  sits outside the group shown at open). The owner's: a fold, or its own
  change. Not this change's finding (design 7).
- **A nav row's click leaves focus on the nav row** (measured: typed text
  goes nowhere and the arrows move nothing until the search is clicked
  again; `TorFilterPicker.vue`'s `selectNav` is the same shape by reading):
  a refocus of the search on a group switch, one line in each picker; the
  pickers' zones for the one, this picker's for the other. For the master.
- **A Tab-focused option is a second cursor** (measured: with focus on an
  option the fill and `aria-selected` stay on the search's cursor; the
  arrows are dead on the option; Enter picks the focused one). The
  "grouped listbox in the APG's shape" question (carried below) or a
  `@focus` hand: the next picker change's.
- **`triggerEl` is a dead ref** (measured by reading: bound to no element;
  its three focus calls are no-ops; the ENGINE returns focus to the
  trigger, measured after every pick). The daily micro's class (A13).
- **Escape with a typed search closes the picker whole** (measured; the
  scope prefix is cleared first, as before): the house's standing law; a
  "clear the search first" road is the owner's call.
- **The none row is no match of its own name** (a search for "no" or
  "none" matches nothing: the row is pinned above the list, not of it).
  Not taken here (design 7); a vocabulary question.
- **The picked row wears no ARIA state** (the control's name tells the
  pick): `aria-current="true"` on the picked row is a candidate for a
  reader's ear; not this change's laws.
- **A styleguide sentence** for "The grouping levels" (this change's four
  laws): the next micro (A13); `web/STYLEGUIDE.md` is the micro's file
  today (the pickers' hunk landed).
- **Carried verbatim from the archived proposals, not re-measured:** the
  filter picker's card at a phone width; the dead narrow variant; the
  compact buttons of the button family at touch (this picker's star row:
  `.tgp-starbtn` and `.tgp-starsave`, 26 px); a grouped listbox in the
  APG's shape; the Saved pane's own semantics (the filter picker's).
