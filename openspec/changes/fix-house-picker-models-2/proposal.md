# Fix the house pickers' keyboard models in one batch: the options leave the Tab order, the first Escape is the stack's alone, the cursor's row is seen wherever it settles, the defect picker parks on a pickable row, the group scope waits for its chooser

## Why

THE OWNER'S DIRECTIVE, verbatim (2026-12-10; the fourth batch under it):

> Yes, do the lane speed up changes. ... If possible combine issues
> into one proposal/spec. We need much better development speed with
> sinimilar quality and guard rails ..

THE BATCH LAW this change runs under (AGENTS.md A16, the owner's ruling
of 2026-12-10): LIKE ITEMS BATCH INTO ONE CHANGE: one proposal and ONE
spec with a section per item, ONE implementation lane, ONE code review,
and ONE UI review where pixels move (this batch moves interactions: one
is owed); a batch names every item it absorbs and every item it
returns; an item that outgrows the batch returns to the queue, never
swells it. The queue the ledger regrouped by class holds this batch as
change (3): "fix-house-picker-models-2 (the grouping and filter
pickers' rows as tab stops; the grouping picker's ArrowUp from nowhere;
the first-Escape law; the milestone picker's settle scroll; the cursor
not parked when the first row is linked; the named card's group scope
(the save path))".

THE CLASS: the KEYBOARD MODELS of the house's search-first pickers,
measured on one tip (`7afb24da`) in one session. Every item was read in
the ledger (`openspec/FOLLOWUPS.md`) and in the archived changes that
returned it: (1) the milestone picker's spec review, R4 (its round-1
record: "grouping 4 of 10, filter 11 of 17 tabbables are option
buttons"), returned by its design 6 and 7a; (2) the milestone spec's
design 3.4 ("a house split this picker does not follow, flagged to the
master"); (3) the clipped card's archived design 6a ("THE PICKER's
FIRST-ESCAPE LAW IS DEAD") and the ledger's O-1 ("Escape in the inline
save form closes the whole expand dialog"); (4) the milestone picker's
code review ("RIGHT AS BUILT ... QUEUED AS A CANDIDATE RULING: a scroll
on the settle would be a deliberate improvement"); (5) the entity id
change's design 6 ("the picker's cursor is not parked when the FIRST row
is linked"); (6) the test mechanics batch's returned item 9 ("the wire
is right; the defect is the save path's UX").

## What Changes

One lane, one code review, one UI review, one landing by strict
pathspec. Six items, each with its measure, its ruling and its pins:

- **1. THE GROUPING AND FILTER PICKERS' ROWS ARE TAB STOPS (absorbed;
  design 1).** Measured at 1440 and 390 touch, both themes, identical
  in each: the grouping picker's panel holds 10 tabbables at rest, 4 of
  them option buttons (29 under a search, 24 of them), the filter
  picker's 17, 11 of them; on an option the arrows and the letters are
  dead and Enter picks. THE MILESTONE PICKER's LANDED MODEL IS CARRIED
  (archived 2026-12-10): every option keeps its button, its role, its
  id and its `aria-selected` and takes `tabindex="-1"`; the search stays
  the combobox naming its cursor; the panel's other controls (the
  gallery, the star, the nav, the saved rows) stay tab stops; Tab from
  the last of them closes the panel after the trigger, as the engine's
  contract already says.
- **2. THE GROUPING PICKER's ARROWUP FROM NOWHERE (closed by ruling; no
  code; design 2).** Measured: the nowhere state of the grouping, the
  filter and the run switcher pickers never coexists with a second
  listed row (a search matching nothing leaves the grouping picker one
  option, the none row; the other two list none, and both arrows are
  quiet), so the split reads in the code alone. RULED: the house's one
  shape is the WAI-ARIA combobox's, ArrowUp from nowhere takes the LAST
  listed row (the run switcher's line and the milestone picker's model,
  the only host that can show it: measured); no line moves (an edit
  whose difference no state shows has no red oracle, A9); a comment
  fold at the two arrows names the ruled shape.
- **3. THE FIRST-ESCAPE LAW (absorbed; design 3).** Measured: on the page
  mount ONE Escape closes each picker, a typed scope included (the stack's
  capture-phase listener first): the pickers' local two-step branches are
  dead there. They are not dead everywhere: AN IME's ESCAPE (a composition
  set through the CDP; the browser's own keydown, `isComposing` true) CLOSES
  the grouping picker, the filter picker, the run switcher and the defect
  picker, where the stack leaves that key to the IME by its own guard; the
  milestone picker (no local handler) stays open; the grouping picker's
  star-name field, a FIFTH local handler the round-1 review measured,
  collapses its star form. RULED: Escape is the engine's alone; the four
  components' local Escape branches, the star-name field's,
  `TorFilter.vue`'s four panel roots' and its named card's rename field's
  are struck (ten sites; the popover contract's "never a local Escape
  handler" true in the five pickers' fields and the expand dialog's own
  panels), the IME's Escape leaves every picker, the star form, the save
  form and the named card open. THE INLINE VARIANT: the first Escape in the
  inline picker, the save form and the value step closes the whole expand
  dialog with its draft and the typed name (measured, all four cells). RULED
  ON THE HOUSE's DIRTY LAW, WHICH REACHES THE EXPAND DIALOG (it holds
  unsaved input, a draft Cancel discards and Apply saves, and declares none
  today): design-system "TorDialog mask taps close closable dialogs" ("a
  dirty-guarded dialog SHALL interpose its inline ask"), web-ui-shell "Open,
  back and close" ("a surface with a dirty state SHALL register it on its
  layer's dirty contract"; its scenarios "Unsaved dialog" and "Forward with
  unsaved input"), web/STYLEGUIDE.md ("The dirty guard is every layer's"),
  web/styleguide/TorDialog.md (`dirty`: "declare unsaved input"). The dialog
  DECLARES its dirty state (the draft drifted from the applied filter; a
  nested panel's typed value: the save form's name, the named card's rename
  or edited expression) under a label naming what is lost: a dirty dialog's
  first Escape, from any of its panels, shows the inline ask and closes
  nothing (the form keeps its name under it), Keep editing keeping all and
  Discard closing all; a clean dialog closes as today; no panel of the
  dialog carries a local Escape handler (emulated on three builds: a root or
  the rename field's handler left standing, the ask stood over an EMPTIED
  form or a COLLAPSED rename form). THE TEXT ENTRIES' OWN (the round-2
  return, measured in the fix round on the same build): the bar input's
  handler closed a panel by its own hand under a dirty dialog's ask (an
  ELEVENTH site, struck) and, with no panel, blurred the input under an
  IME's Escape as under a real one; the chip's value edit's cancel and the
  text-mode bar's clear, and the RSQL lane's cancel (outside the zones),
  were fired by an IME's Escape alike. RULED: a text entry's own act, with
  no layer for the stack to act on, is not struck (a spec'd or pinned road):
  it takes the stack's own guards in the zones (`isComposing`; on the bar
  input's blur `defaultPrevented` too, a consumed key closing the top layer
  only: the round-3 review's find, measured on its builds) and returns
  outside them, with the master's named outside sites (rename and label
  cancels: the same class by reading; `ResultsTreeSidebar`'s a layer close
  by a local hand: design 8e). THE PATTERN: the house's pickers carried
  local Escape handlers as a habit; the contract's "never a local Escape
  handler" is the law; this batch strikes every layer close by a local hand
  in its zones (eleven sites) and guards the text entries' own acts, and a
  SOURCE-LAW PIN keeps them out (pin 22: the five picker files name no
  keydown Escape handler; no panel of the bar answers an IME's Escape by its
  own hand; one handler put back reds it; RED on the tip, green with the
  strike in this lane's scratch cells). O-1 is a defect against that law,
  closed here; a PANEL-FIRST Escape (a layer per inline panel) stays
  RETURNED as a candidate ruling (the stack owner's).
- **4. THE SETTLE SCROLL (absorbed; design 4).** Measured: four pickers
  settle the cursor on a row the list does not show: the milestone
  picker at its open (the home row 163 px and 332 px under the fold),
  the run switcher after its scope toggle (900 px and 644 px under) and
  after a cleared search, the filter picker at 390 after a cleared
  search (74 px above the edge), the grouping picker at 390 after a
  narrowed search (29 px above). RULED: THE HOUSE GAINS THE SCROLL ON
  THE SETTLE, for every search-first picker: wherever the cursor comes
  to rest by the picker's own hand, its row is scrolled into view; the
  hover never scrolls. ONE ADDED REQUIREMENT (design-system) states it,
  with the milestone picker's own block untouched (its arrows' clause
  stands).
- **5. THE DEFECT PICKER's CURSOR NOT PARKED WHEN THE FIRST ROW IS
  LINKED (absorbed; design 5).** Measured: a fresh answer with a linked
  row first leaves the cursor NOWHERE while two (then three) rows are
  pickable; ArrowDown from nowhere takes the linked row, where Enter is
  quiet. RULED: a fresh answer parks the cursor on the FIRST PICKABLE
  row (the watcher's own stated intent), nowhere while every row is
  linked; the park rides item 4's requirement (its clause) and its
  scroll.
- **6. THE NAMED CARD's GROUP SCOPE (absorbed; design 6).** Measured in
  the save form and the named card, all four cells: the `group` scope
  is offered enabled with no reason and no way to choose the owning
  group; every road ends in the server's own 400 ("group scope requires
  groupId (the owning group)") as a toast. RULED: the option is
  DISABLED with its reason in `scopeOptions` (the house's own pattern
  for `project`), one edit for both surfaces; the chooser it needs is a
  wire addition (the web reads no group list today) and is QUEUED as
  its own change.

## Capabilities

### New Capabilities

- `design-system`: ONE requirement, ADDED: "The cursor's row is seen
  wherever the cursor settles" (items 4 and 5): the law, the why, the
  measure on the tip, and seven scenarios, each naming its mutant: the
  milestone picker's open, the run switcher's two settles, the filter
  picker's cleared search, the grouping picker's narrowed search, the
  defect picker's park and scroll, the hover guard, the unit tier.

### Modified Capabilities

- `design-system`: ONE requirement, MODIFIED: "Grouping levels are one
  primitive" (item 1): the options are no tab stops (two lost spans:
  `focusable,` in the body and `(focusable,` with "Tab still reaches the
  rows and Enter on a focused row picks it" in the scenario "The
  listbox's options are the row buttons"), and one scenario, "The options
  are no tab stops".
- `web-ui-query-builder`: ONE requirement, MODIFIED: "One filter
  component, every surface" (item 1): the same law for the filter
  picker (two lost words: `focusable,` in the body and `(focusable,` in
  its scenario), and the same-named scenario.
- NOT MODIFIED, and why: design-system "The popover keyboard contract"
  (no clause moves: K3, K4 and K5 hold with fewer tabbables; "never a
  local Escape handler" is the letter item 3 enforces); "The milestone
  picker's panel is a dialog over its list" (its arrows' scroll clause
  stands; the new requirement widens the scroll to every settle);
  web-ui-reports "Run context in nav" and web-ui-defects "The defect
  picker's linked mark names its disabled row" (silent on the scroll and
  the park: the new requirement carries both); design-system "TorDialog
  mask taps close closable dialogs" and web-ui-shell "Open, back and
  close" (the dirty law item 3b applies AS WRITTEN: the expand dialog
  conforms to it; no letter moves). By the first batch's precedent a delta
  only for an item that MOVES LAW: items 2, 3 and 6 move none.

## Impact

- **Code (by symbol; nine zones, design 9):** Z1
  `TorGroupByPicker.vue` (items 1, 3; item 2's comment); Z2
  `TorFilterPicker.vue` (items 1, 3, 4); Z3 `RunSwitcher.vue` (items 3,
  4); Z4 `MilestoneCombobox.vue` (item 4); Z5 `ResultDefectLinks.vue`
  (items 3, 4, 5); Z6 `TorFilter.vue` (item 6's `scopeOptions`; item 3's struck
  roots and rename handler, and the expand dialog's `dirty`);
  Z7 the unit cells (six files; the old law's own pin re-pinned); Z8
  the journey (one new file; one standing cell re-pinned); Z9 the two
  delta files. NOT TOUCHED: `ui/TorPopover.vue`, `ui/layers.ts`,
  `ui/TorInput.vue` (the engine and the stack), `TorGroupLevels.vue`,
  `TorFilterValueStep.vue`, every token and every style block.
- **Pins and mutants (design 7):** twenty-two, each item's own, the
  product items RED on the tip.
- **Emulated in the clone, restored at once (design 0):** with items 1,
  3 and 5 applied, 460 of 462 standing unit cells in twelve files stay
  green (the star's strike alone: 145 of 145 in seven; the sixth class's
  five sites, the eleventh and the guards: 226 of 226 in nine, re-run in
  round 3 with the blur under both of the stack's marks, its page cell RED
  with the bare blur and green with `defaultPrevented`: `fix3/`); the dirty
  ask and N1's three builds, on emulated builds (`fix1/` to `fix3/`); the
  one red is the old law's own pin
  (`torGroupByPicker.spec.ts`: "a Tab stop (focusable)"), re-pinned by
  this change; one standing journey cell Tabbed onto a row
  (`ds-runs-narrow.e2e.ts`, [P3]) is re-pinned to the arrows' road.
- **The UI review (A18):** ONE, for the whole batch (interactions and
  pixels move: the Tab order, a list's scroll at its open, the inline
  dirty ask over the save form, a disabled button's fill).
- **The order:** this change lands AFTER the phone batch (in flight) and the
  contrast batch (landed at `d018752c`), both owners of
  `ResultDefectLinks.vue` (the phone batch also of `TorFilter.vue` and
  `MilestoneCombobox.vue`): the implementer works on the tip that holds
  them and names any re-pin in a file they touched.
- **Returned with the measure (design 8):** a panel-first Escape for the
  inline variant (a layer per inline panel; the dirty-ask road is taken in
  item 3); the text entries' local Escape handlers outside the zones
  (`TorFilterLane.vue`, and the master's named `MilestonesTable` twice,
  `DefectHeader`: the same class, by reading), and `ResultsTreeSidebar`'s
  label input in an engine popover (a layer close by a local hand: the
  struck class, by reading); the group-scope chooser (a wire addition);
  found on the way: the run switcher's pointer press on its scope toggle
  leaves focus on the button, where the arrows are dead until the quick
  filter is clicked again (no press guard in that host).

## Deferred

None of this change's own. The three returns above are the master's to
queue, each with its measure.
