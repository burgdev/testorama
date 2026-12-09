# Fix the filter picker's combobox laws: the search names its cursor, the cursor belongs to a row and the value step lands focus

## Why

THE MASTER'S BRIEF, verbatim: "THE FINDINGS: (1) carried verbatim in
`openspec/changes/archive/2026-12-09-fix-filter-picker-empty-listbox/proposal.md`
under Deferred: the value step lands focus nowhere (Enter on any row unmounts
the search and `TorFilterValueStep.vue` takes no focus, so focus falls to the
body: WCAG 2.4.3); (2) the same list: the pickers name no active descendant;
aria-selected tracks the keyboard's cursor, not the pick; a live
announcement; `ResultDefectLinks`' candidate list and `FacetMenu`'s
all-disabled menu have the same shape (by reading)." And the brief's ask:
"Reply: the commit, the measured facts, the scope you recommend (one change
or two), the risks." Two findings joined it while this spec was measured (the
master, the same day). A: "A FINDING for your scope decision, measured by
the cursor spec's lane on the tip: THE GROUPING PICKER's ENTER AFTER A
MATCHING SEARCH APPLIES "NO GROUPING" (the row the search matched is not
the row Enter applies). It reads like the pickers' combobox law (Enter acts
on the keyboard's cursor, named by aria-activedescendant or the pick): take
it into your change if it is the same law, with a pin and a mutant;
otherwise name it for its own change in your reply. No other change to your
brief." B: "A SECOND FINDING for your scope, from the cursor spec's design 5
(b), by reading: THE PICKERS' CLAMP KEEPS AN INDEX ACROSS A SEARCH (the
`watch(flatRows)` clamp in both pickers): the keyboard's cursor keeps its
position number while the list narrows under it, the same class as the run
switcher's finding (its spec,
`openspec/changes/fix-switcher-cursor-after-filter/`, rules: the cursor
belongs to a row, kept while listed, else the first match). Measure it on
the tip; take it into your change with a pin and a mutant if it is the
pickers' law, or name it for its own change in your reply. No other change
to your brief." (The brief's lane instructions, the clone on the branch
`pcl-spec` and the private port 8929, are this lane's method: design 1.)

MEASURED, ON THE BUILT TIP (design 1; Chromium 156.0.8078.4, four cells: the
light and the dark theme at 1440 with a fine pointer and at 390 with touch,
and two extra cells: the run view's results filter and the expand dialog's
inline picker). ENTER ON A ROW, by key and by click: THE VALUE STEP OPENS
WITH FOCUS ON THE BODY, the card open, in every cell and on both surfaces.
In this engine the next Tab rests on the step's Back button by the
platform's own starting point and the walk reaches "Add filter"; Shift+Tab
lands on the page BEHIND the card (a testrun's reference at 1440, the bottom
bar's More at 390) with the card STILL OPEN; Escape closes the card and
LEAVES FOCUS ON THE BODY with the editing overlay collapsed (the house's own
"the input, the overlay open" unmet). The picks land well: the commit by
pointer, by keyboard and "No value", and a saved row's click each close the
card with focus on the bar's input. THE TREE: the search is a combobox named
by its placeholder, with `hasPopup=listbox` and `autocomplete=list`; it names
NO active descendant in any state; ArrowDown twice flips only two options'
`selected` flags (nothing at the focus changes); a pointer's hover moves the
cursor; `#tor-live` stays EMPTY through every state (the "No matching field."
note, the cursor's moves, the step's entry). THE CURSOR IS A POSITION NUMBER:
three searches of three, sixteen and thirteen rows typed under a cursor that
rested on "known fails" left the third row under it ("new fails", "passed",
"new fails"), and Enter opened that row's step. The grouping picker: after a
MATCHING search its cursor stays on its pinned "No grouping" row and Enter
applies no grouping (design 5).

THE CAUSE (design 2), measured and cited: the search is `v-if="!stepField"`,
so Enter unmounts the element that held focus and the step mounts nothing
that takes it; the picker's unit cell reads the step's presence, never the
landing; no binding names the cursor; `activeIdx` is an index that
`watch(flatRows)` clamps to the new length; the picker never calls
`announce`.

## What Changes

- **THE SEARCH NAMES ITS CURSOR (design 3.1).** `TorFilterPicker.vue`'s
  search carries `aria-activedescendant` naming the cursor's row (that
  option's id) exactly while the cursor rests on a row, and none while it
  rests nowhere (the Saved pane; a search that matches nothing: measured, a
  dangling reference reds `aria-valid-attr-value` critical; bound, the scan
  reads zero).
- **`aria-selected` IS RULED THE CURSOR's FOR THIS PICKER (design 3.1).** The
  picker adds a condition and keeps no pick of its own: its cursor's row is
  the listbox's one selected option; the pointer's hover moves the cursor, as
  before. The pick's selection is the grouping picker's question (design 5).
- **THE CURSOR BELONGS TO A ROW, NEVER TO A POSITION (design 3.2; the
  master's finding B, taken in).** The run switcher's law (openspec
  fix-switcher-cursor-after-filter), applied to this picker: on every change
  of the listed rows under one group view the cursor rests on its row while
  that row is listed, at its new place, and on the first listed row once its
  row has left the list; a group switch hands the cursor the group's first
  row, as before; with no rows the cursor rests nowhere and its row is
  remembered.
- **THE VALUE STEP LANDS FOCUS (design 3.3; the brief's finding 1).** When
  the picker opens the value step (Enter on the search, a click on a row)
  focus lands on the step's Back button, named with its visible text ("Back
  to the field list: <field key>"), and `#tor-live` reads "Values for
  <field name>." Shift+Tab and Escape from the step then close the card and
  return focus to the bar's input with the overlay open, as from any control
  of the card; Enter on the landing returns to the field list. The value
  step exposes the landing; the picker asks it; the condition popover's host
  (`TorFilter.vue`, the named card's file) asks it not and its landing does
  not move. The name's key is taken from the measure: axe reads
  `label-content-name-mismatch` serious on that button on the tip, and the
  landing makes it the first word a reader hears.
- **THE PICKER SPEAKS (design 3.4).** Three words through `layers.ts`'s
  `announce` (polite `#tor-live`, its node replaced): "No matching field." on
  a search that matches nothing (the archived change's deferred word, as
  `ResultDefectLinks.vue` speaks "No matching defect."); "<group label>,
  <n> fields" on a group switch by the keyboard; "Values for <field name>."
  on the value step's entry.
- **The pins (design 4):** four journey cells (the named cursor; the cursor
  across searches; the landing and its walk; the words), the 390 cells, the
  unit cells in a NEW spec file, the standing cells kept green, the UI pairs
  (the landing's ring in both themes at 1440 and 390).
- **The mutants:** each pin's, named per pin (design 4).
- **Spec:** ONE MODIFIED requirement (below), cut from the current main spec
  (`35ea837f`).
- **Docs:** one styleguide hunk ("A11y floors") and the block.
- **No engine, host, token, wire, grammar, migration, CSS or Escape change.**
  Not breaking.

## Capabilities

### New Capabilities

(None.)

### Modified Capabilities

- `web-ui-query-builder`: ONE requirement, MODIFIED.
  - "One filter component, every surface": the block AS THE MAIN SPEC READS
    IT (byte for byte this change's base: 300 lines kept, one of them split
    where the law is inserted, its words in order) plus one law, THE SEARCH
    NAMES ITS CURSOR, THE CURSOR BELONGS TO A ROW, THE VALUE STEP LANDS
    FOCUS AND THE PICKER SPEAKS, and five scenarios: "The search names its
    cursor", "The cursor belongs to a row across a search", "The value step
    lands focus and speaks its field", "The picker speaks its empty search
    and its group switches" and "The laws in the unit tier", each naming its
    mutant.
- NOT MODIFIED, and why: design-system "The popover keyboard contract" (the
  engine does not move: the landing is the picker's own focus call inside an
  open card; `fix-switcher-overflow-tab-trap`, landed, owns that block's
  last edit); web-ui-reports "Run context in nav" (`fix-switcher-cursor-after-filter`,
  in flight, owns it: this change APPLIES its law and cites it); the
  design-system grouping requirement and `TorGroupByPicker.vue` (outside this
  brief's zones: the grouping picker's findings, measured here, are its own
  change's, design 5); web-ui-defects "Manual secondary defect links"
  (`ResultDefectLinks` names its cursor and speaks its counts already: the
  house's model, not a patient); the compare surfaces (`FacetMenu` lands on
  its first checkbox, else on the engine's panel: not this shape, design 5).

## Impact

- **Code (by symbol; five zones and the block, design 8):** Z1
  `web/src/components/filter/TorFilterPicker.vue` (`openField`: the landing
  call; the search's `aria-activedescendant`; the cursor's state by row, the
  derived index, the settle on every change of `flatRows`, the hand in
  `selectNav`, the keys' and the hover's writes; the three words; the header
  comment); Z2 `web/src/components/filter/TorFilterValueStep.vue` (the
  landing: the Back button's focus, exposed to the host; the Back button's
  name; the header comment); Z3 `web/tests/torFilterPicker.spec.ts` (new);
  Z4 `web/tests/journey/filter-picker-combobox-laws.e2e.ts` (new); Z5
  `web/STYLEGUIDE.md` (one hunk); the block. NOT TOUCHED: `TorFilter.vue`
  (the named card's, in flight), `TorGroupByPicker.vue`, `TorPopover.vue`,
  `layers.ts`, `base.css`, `tokens.css`, `torFilter.spec.ts` (the named
  card's Z2), `torGroupByPicker.spec.ts` (the Tab trap's run),
  `ds-runs-narrow.e2e.ts`, `web/styleguide/*`, `web/tests/designLaw/*`.
- **Pins and mutants (design 4):** eight pins; the mutants that red them
  named per pin.
- **Docs:** the block and the styleguide hunk (rule 5); no other line is
  falsified.
- **THE SCOPE, RECOMMENDED (design 3.6 and the reply): TWO changes.** This
  one holds the FILTER picker's four laws. The GROUPING picker's (the named
  cursor, the cursor's law with its none row's place, `aria-selected` on the
  pick, its words) is its own: `TorGroupByPicker.vue` lies outside this
  brief's zones, and its Enter after a matching search needs a ruling the
  cursor's law alone cannot make (its none row is always listed: design 5).
  No file is shared: either order lands.
- **The order:** after `fix-named-card-keyboard-walk` lands (the same
  requirement block and its standing cells in `torFilter.spec.ts`): the
  block re-cut at the landing, this change's five scenarios after its four
  (design 3.6).

## Deferred

- **The grouping picker's combobox laws**: its own change (design 5:
  `fix-grouping-picker-combobox-laws` is this lane's suggestion for its
  name; the master names it): the master's finding A and finding B's other
  half, `aria-selected` on the pick (the archived code review's OBS-1),
  its named cursor and its words. THE RULING IT NEEDS (drafted, not ruled
  here): the none row's PLACE, which the cursor's law alone cannot settle
  (the none row is always listed, so "kept while listed" keeps it): N1 as
  the tip; N2 a search's cursor rests on the first FIELD row it matched,
  the none row one ArrowUp away and the cursor's home at rest; N3 the none
  row leaves the walk while a search is typed, which opens the archived
  "second list that can empty" question; and its no-match road (no row and
  Enter quiet, as the filter picker's; or the tip's: Enter removes the
  grouping). ZONES: the picker, a NEW unit file, a NEW journey file, the
  design-system block. PINS: (i) a matching search: the cursor on a field
  row and Enter applies it (the tip reds); (ii) the cursor's law with the
  none row's place (the clamp; every change to the first row); (iii)
  `aria-selected` as ruled (the cursor's binding reds); (iv) the named
  cursor and the words in this change's shape; (v) the none row's home at
  rest (the hand dropped). ORDER: after the Tab trap's archive (it runs
  `torGroupByPicker.spec.ts` and pins the grouping picker's walk); no file
  shared with this change.
- **Found on the way, flagged to the master, NOT absorbed (design 6):** the
  inline picker's Escape closes the expand dialog; the expand dialog's `+`
  eats its first pointer click on an empty draft; the operator select's
  exposure; Enter in the value step's search adds a non-vocabulary value on
  a closed vocabulary (in this change's zones: a value-correctness ruling,
  the master's); row ids by index and the same-string case; Ctrl or Meta
  with an arrow moves the cursor and never switches group (the header's
  dead promise); the condition popover's Back button, one component, wears the
  new name too, though its road there is the input, not a field list (the
  tip's name already said so: the master's micro).
- **Carried verbatim from the archived proposal:** the filter picker's card
  at a phone width; the dead narrow variant; the compact buttons of the
  button family at touch; a grouped listbox in the APG's shape; the Saved
  pane's own semantics; a doc line for the micro (A13).
