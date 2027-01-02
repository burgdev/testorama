# Design: fix-touch-rest

Measured on `main` `5b66828c`, 2027-01-01: the bundle of that commit, one server without sign-in over
a fresh journey seed, Chromium. An "after" figure is the prototype's: the cures written in the
sources, bundled and served, then reverted (`_work/prototype.patch`). Probes, logs and shots, all
git-ignored: `_work/`; the floors' own sweeps: the lane's logs folder.

**Standing law**: the floor is `design-system`, "Every control answers a finger over 44 px", and "A
touch band never takes a neighbour's tap": controls closer than their bands reach get more room,
never a shorter band. Layout follows the width, the floor follows the pointer.

## Item 1. A press on a resting condition

**Mechanism.** In `TorFilter` a press gives the chip the focus; `onRootFocusin` opens the editing
bar; the grips appear and push every chip 24 px to the right, before the release. The click then
lands on what slid under the pointer. Under a finger the bar draws no grip and no cross (the
touch-floors change, R6), so nothing moves.

**Measured** (`items-base.log`, `press.log`; mouse, `title~=checkout`, alone and with a second
condition; the lists refuse that filter with a 400, so the cells use `title==checkout`):

| Press | 1440 | 390 |
|---|---|---|
| the cross, first click | its left edge 357 → 381; the condition and the address stand | 137 → 161; the same |
| the cross, second click | removed | removed |
| the name, 4 px inside its left edge | no card | no card |
| the value, 4 px inside its left edge | no edit | no edit |
| the middle of the name or the value | works | works |
| touch: name and value, both places | work | work |

The brief named the cross. The name and the value miss for the same reason, at their left ends.

- **R1. A primary press on a condition, a named filter or a connector of the resting bar keeps the bar
  at rest until the release**, so the click lands on what was pressed. One rule on the bar, not one a
  button. The removed condition leaves the bar at rest and the focus on the page, as a removing click
  leaves it today. A name's card and a value's edit then open the bar themselves, as today.
- **R2. Three things keep their road.** A press with Shift selects, and selecting opens the bar. A
  press while the bar is open is untouched, so an open value edit is still committed by it. The
  keyboard's focus opens the bar. Under a finger removing stays two taps, in the card
  (the owner's ruling). The rule reads the press, not the pointer: a tap takes no focus either, so a card
  or an edit opens as before and a connector's tap leaves the bar at rest.
- **R3. The press stays visible to the rest of the page**: another open popover or menu still closes
  on it, and a field focused outside the bar (a comment being written beside the list) still loses the
  focus, as today; cancelling `mousedown`'s default alone would leave the focus there. The prototype stopped the focus by cancelling `pointerdown`, which also withholds
  `mousedown`; a cure that cancels `mousedown`'s default does not. The means are the lane's, C3
  decides.

**After** (`press-proto.log`): the first click removes at 1440 and 390; all four edge presses open the
card or the edit; Shift still selects; touch as before. **Cost**: none on the page.

Refused: room kept for the grips at rest (24 px a condition, and the bar at 390 shows fewer), and
grips drawn without moving the chips (they would cover the names).

## Item 2. The base menu on the screen, at its mark

**Mechanism.** `BaseTrigger` opens a `TorPopover` 460 px wide, hung from the trigger's right end,
without the engine's `shift-into-view`. Its list scrolls inside 420 px and opens at its top; the list
is by date and the default base is the oldest.

**Measured** (`compare-base.log`; a defect compare, 53 entries):

| Width | The card, left to right | The base's mark on opening |
|---|---|---|
| 320 | -30 to 274 mouse, -48 to 256 touch | out of sight |
| 390 | 38 to 412 mouse (the page 22 px wider than the screen), 20 to 394 touch (the page 4 px wider) | out of sight |
| 820 | 170 to 630 mouse, whole | out of sight |
| 1440 | 794 to 1254 mouse, whole | out of sight: at 1653, the menu ends at 515 |

It is out of sight for the default base and for one from a later page, under both pointers. The list
is 1588 px tall with a mouse and 2384 under a finger.

- **R4. The menu stands on the screen** at every width, and the page does not widen. The engine's own
  shift does it; no width is set by hand.
- **R5. The menu opens with the current base in view.** Only the menu's list scrolls, never the page,
  and only when the mark is outside it: a mark already in view does not move. It happens on opening
  alone; rows that arrive while the menu is open do not scroll it.
- **R6. The mark is the run's own entry, and it says so**: `aria-current` on it in History and Defect (it
  was a class alone there, so a screen reader heard no base). In Matrix the mark is the base's row of the
  parameter table, which already reads "base"; the rail and the report's Matrix tab draw the same table, so
  it takes no attribute. "Oldest occurrence" keeps its paint and never carries `aria-current`. With the base on no entry the menu opens at its top. The focus stays where
  the engine puts it.

**After** (`compare-proto.log`): 8 to 312 at 320, 8 to 382 at 390, the page no wider than the screen;
the mark inside the menu in all 16 reads; the page not moved. **Cost**: a reader who wants the newest
run scrolls up, where until now the reader who wanted the base scrolled down.

Matrix mode's menu holds a table with a scroll of its own; with the fixture's 2 variants it does not
scroll. R5 binds it too: the nearest box that scrolls is the one moved.

## Item 3. The height a list assumes

**Mechanism.** `useVirtualList` counts each unmounted row at its `estimate`. The narrow list of
`TestRunTable` says 42 and `CasesView` 44, both right for a mouse; `TorListRow` stands 45 under a
coarse pointer. The wide table already asks the pointer (45 or 35).

**Measured** (`items-base-2.log`; 240 test runs, 300 test cases; the scroll height on opening, then
after every row has been mounted):

| List | Touch | Mouse |
|---|---|---|
| Test runs, 390 and 820 | +657 (10395 to 11052), +654 | -1, 0 |
| Test cases, flat, 390, 820, 1440 | +279, +278, +280 | 0 |
| Test cases, tree, 390, 820, 1440 | +285, +284, +286 | -49, -48, -49 |

- **R7. Both lists ask the pointer**: 45 under a coarse one, else 42 and 44 as today.

**After** (`items-proto.log`): 0 under touch in all eight reads, the mouse as it was. **Cost**: none.
The tree's -49 with a mouse is its group heads, 32 px tall counted at 44: another cause, returned.
The cards (one height per pointer) and the report's tree (`rowHeight`) are already right.

## Item 4. The compare head at 1024

**Mechanism.** `CompareModeView`'s actions are one cluster that does not shrink. With touch its
icon verbs stand 44 wide, and it needs 803 px; with the rail expanded the room is 788.

**Measured** (`compare-base.log`, `rest-8977.log`): at 1024, touch, rail expanded, History: "Side by
side" ends at 1031 in a pane that ends at 1024. Whole in every other read: History at 1100, 1180, 1280
and 1440, with a mouse, with the rail collapsed; Matrix and Defect at 1024 under both pointers.

- **R8. From 1024 up the head's verbs stay on one line inside the pane, and the base trigger's date
  gives way** with an ellipsis. The word "Base" and the run's id never do (the ULID display law). The
  whole date stays in the pair's header and in the menu.

**After**: "Side by side" ends at 1015, 9 px inside, the trigger 316 → 300. **Cost**: at that one
width the date loses its end ("Jan 01, 2027, 09:0…"). Refused: the cluster wrapping (a third line:
the head 207 → 253 tall on a screen 800 tall).

## Item 5. The reviews' two questions and the placeholder

- **R9. Confirm and Hide stay 12 px apart under a finger: nothing is done.** Measured with touch: 12 in
  the rows at 1024, 8 at 390, 4 in the table at 820, 1180 and 1440. All are whole and on the spacing scale.
  One distance everywhere needs a second copy of the 664 px line, for no floor and no lost tap. Closed, as
  the UI review of `fix-reader-visible-defects` lot 4 ruled. With a mouse the rows give 8, but in the table
  the two touch (0 px at 820 and 1440) and at 1180 they stand on two lines: another defect, a mouse's,
  returned.
- **R10. The quick filter's placeholder reads "Default".** "Default value" needs 77 px; the field
  offers 46 (touch, 1024 up), 57 (mouse, 1024 up) and 56 (820). "Default" needs 43. The field's
  accessible name ("Quick filter 1 default") does not change. Refused: a wider field, which takes its
  room from the label beside it.
- **R11. The type's editor stands at least 8 px in from its ground on all sides, and Save type and Cancel
  are one group** that wraps whole (that review's Q1). In the table form the cell's own padding adds to the
  8: 15.5 above, 16 at the right. At base "Type" stands 0 px from the edge of its
  tinted ground at every width; at 390 Save type stands at the far right and Cancel alone on a line
  under it; at 820 the two stand on two lines. This holds in the table form as in the rows, so the
  editor is one thing. **After**: 8 px in at the left, both verbs on one line, no sideways scroll at 390, 820, 1024, 1180 and 1440.
  **Cost**: the fields give up 16 px; at 1024 the verbs' line stands where it stood.

## Item 6. The controls in none of the tables

Archived task 6.7 and lot 5's handoff named eight; a comment of the owed list holds a ninth.
Measured with the floors' own reader (`owed-1024.log`, `owed-wide.log`, `rxh-base.log`), then on the
prototype (`owed-proto.log`, `owed-hist.log`, `owed-last.log`, `rxh-proto.log`). Cost is under a
finger alone.

| Control | Painted, answers | Cut by | Room given | After | Cost |
|---|---|---|---|---|---|
| a. the compare heads' "‹ Run report" and "Compare whole runs" (1024; 1180 rail expanded) | 94x28 and 149x28, 40 tall | the top bar, 4 px | 8 px above the head's first line | 44 | the head 4 px taller; 2 px where it is one line |
| b. the comment editor's "Quote" (1024, rail expanded) | 44x44, 21 wide | the bar's clip | the tools wrap to a second line | 44 wide | the bar one line taller there |
| c. History's "×2" toggle under defect chips (1024; 1180 rail expanded) | 45x20; its lowest points go to the next row | the next row's compare square | 12 px above, 16 below, in a row with chips | 44 | about 28 px on such a row |
| d. a suggestion draft's Save (1024, 1180, 1440) | 128x28, 36 tall | Dismiss under it | 8 px between the two lines | 44 | 8 px |
| e. a twin's Copy fingerprint (1440, rail expanded) | 74x24, 38 tall | Remove of the next row | the row stands 44 | 44 | up to 20 px a row |
| f. the census's status chips, wide table | 28 to 66 wide, 20 tall | no band at all | the band, 25 px between lines, 13 above and below | 45 | the census 26 px taller |
| g. the census's case names, wide table | 19 tall | no band | the band; the rows stand 44.5 apart already | 45 | none |
| h. the census's run links, wide table | 80x12, 16 tall | no band | the band | 45 | none |
| i. the pattern editor's "Regex helper", split strip open (390 and 1024: 34 tall; 820, 1180, 1440: 42) | 110x24 | the Replace switch under it | 12 px under the helper | 44 | 12 px |

- **R12. All nine are ruled into this change.** None needs a layout of its own, the dearest costs 28 px
  on a rare row, and all pass on the built prototype with no point taken from a neighbour.
- **R13. Room, never a shorter band.** c takes 16 below because 12 answered 40: a row's own hairline
  and the next square's band reach further down than up. It binds from 1024 up: at 820 the toggle
  passes at base.
- **R14. f's room stands in `base.css`**, beside the wide milestones table's expand verb and under the
  same marker class: two pins of `milestones.spec.ts` refuse a pointer query in the table's own sheet.
- **R15. The owed list is empty after lot 3.** The eight entries go with their cures (a listed control
  that passes reds J1); the comment that names i goes with them, and a view reads the pattern editor
  with the strip open.

## Cells and mutants

Red at the lot's base, green at its tip; a guard is green on both. Homes are proposals (A4).

| Cell | Pins | Mutants that red it |
|---|---|---|
| C1 (journey, mouse, 1440 and 390) | one click on the cross removes the condition and changes the address, alone and with a second condition | M1: R1 dropped |
| C2 (journey, mouse, 1440 and 390) | a press 4 px inside the left edge of the name opens its card, of the value its edit | M2: the rule kept to the cross alone |
| C3 (journey, guard) | Shift selects; with a value edit open, a press on another condition commits it; a sort menu left open closes on the press; a field focused outside the bar loses the focus; Tab opens the bar; a finger's tap on the name opens the card | M3: Shift not let through; M4: the rule applied while the bar is open; M5: the press withheld from the page; M27: the focus left in the other field |
| C4 (journey, 320 and 390, both pointers) | the menu's card inside the screen, the page no wider | M6: the shift dropped |
| C5 (journey, 390, 820 and 1440) | on opening the base's entry is inside the list, for the default and a later base; the page's scroll is unmoved | M7: R5 dropped |
| C6 (unit) | in History and Defect one entry carries `aria-current`, the run's own, and none where the base is not listed; in Matrix the base's row reads "base"; with the boxes stubbed, opening scrolls the nearest scrolling box to the mark in each mode; rows arriving in an open menu do not scroll it | M8: the policy's entry taken as the mark; M9: the scroll run on every change of the rows; M26: the mark looked for by `aria-current` alone, so Matrix never scrolls |
| C7 (journey, touch, 1024, 1180 and 1440, both rails) | the three modes' last verb ends inside the pane, the verbs on one line, the trigger's run id whole | M10: the date not giving way; M11: the id giving way |
| C8 (unit) | the spacer counts 45 a row under a coarse pointer, 42 and 44 under a fine one, in both lists | M12, M13: one number in each list |
| C9 (journey, both pointers, 390, 820, 1024, 1440) | the editor's first label 8 px inside its ground; Save type and Cancel share a top; no sideways scroll | M14: the inset dropped; M15: the group undone |
| C10 (journey, both pointers, 820, 1024 and 1440) | the placeholder's measured width fits the field's content room | M16: "Default value" back |
| J1, J2 (the floors' sweep) | a to i at the widths of the table, the rail expanded and collapsed: 44, no point stolen, nothing on the owed list | M17 to M25: each room or band dropped, one a control |
| D1 (guard) | at 1440 with a mouse no band is drawn and no box differs; its figures stand, and each lot adds the boxes its rooms size, read at its base: lot 2 how far the compare head's back link stands under the head's top (the row's 44 px minimum hides the room from its height); lot 3 the height of a History row with chips, of a twin's row and of the census's chips, and the distance under a draft's first line and under the Regex helper | M28 (lot 2): a's room not kept to the coarse pointer; M29 (lot 3): the rooms of c to f and i not kept to it, each box red |

**Pins that move.** `listsScrollTables.spec.ts` reads the narrow list's `42` in the source. The
placeholder's text, where a spec names it. The prototype ran 13 unit specs: that pin was the only red
with R14 in place. Another moved pin goes to the master.

## The lots

| Lot | Items | Files | Count |
|---|---|---|---|
| 1 | 1, 3, 5 (R11) | `TorFilter.vue`, `TestRunTable.vue`, `CasesView.vue`, `PropertyTypeRegistry.vue`; `web/STYLEGUIDE.md`; `filter-field.e2e.ts`, `touch-floors-settings.e2e.ts`; `listsScrollTables.spec.ts`, `caseMasterDetail.spec.ts` | 9 |
| 2 | 2, 4, 6a | `BaseTrigger.vue`, `CompareModeView.vue`; `compare-base.e2e.ts`, `defectCompareGroups.spec.ts`; `touchFloors.ts`, `touch-floors.e2e.ts` | 6 |
| 3 | 5 (R10), 6b to 6i | `DashboardSettingsPanel.vue`, `MilestonesTable.vue`, `TorMarkdownEditor.vue`, `ComposedResultDetail.vue`, `ResultDefectsTab.vue`, `SignatureTab.vue`, `PatternEditor.vue`, `base.css`; `touchFloors.ts`, `touch-floors.e2e.ts` | 10 |

**Order.** 1 and 2 share no file and may run at once; 1 and 3 share none either. 3 starts after 2 has
landed: both write the floors' two journey files. Each lot is whole without the others. The guide is
lot 1's alone. Lots 2 and 3 owe it one line each (a menu opens at its mark; the wide census wears the
band): each words its line in its handoff and the master applies it at that lot's landing (A8), so the
guide never says what is not built.

**Against `fix-false-claims-rest`** (in spec): its lot 3 writes `CompareModeView.vue`,
`compare-base.e2e.ts` and `defectCompareGroups.spec.ts`. Never beside this lot 2; the second starts
from the first's landing. That change restates "The base menu of a defect compare lists every base it
has read", so item 2 stands here as a requirement of its own and modifies nothing of it. Its named
base, once listed, is the entry R6 marks.

**Costs.** One bundle a lot (45 s here), no Go. A floors cell takes 2 to 10 s. Reviews: a code
review and a full UI review a lot.

## Evidence (A18)

Full form for all three: a style or a control moves. The before at the lot's base on `main`, the after
at its tip, one committed recipe; each side's log names its commit and every shot's sha256. Light and
dark. Every other view of the recipe is equal by its sum.

| Lot | Shots | Widths and pointer |
|---|---|---|
| 1 | the bar after ONE click on the cross, and after one press on the name's left end | mouse 390, 1440 |
| 1 | the type's editor open, regex off and on | both pointers, 390, 820, 1024, 1180, 1440 |
| 1 | Test runs and Test cases at the end of their scroll: equal shots, the scroll heights in the log | touch 390, 820; Test cases 1440 too |
| 2 | the base menu as it opens, default and later base | both pointers, 320, 390, 820, 1440 |
| 2 | the head in the three modes, the rail expanded and collapsed | touch 1024, 1180, 1440; mouse 1024, 1440, equal by sum |
| 3 | the quick filter's row, empty default | both pointers, 820, 1024, 1440 |
| 3 | b to h, each at the widths of its row in item 6 | touch 1024, 1180, 1440, the rail expanded and collapsed; mouse 1440, equal by sum |
| 3 | i, the split strip open | touch 390, 820, 1024, 1440; mouse 1440, equal by sum |

## Returned

| To | What | Why |
|---|---|---|
| closed, nothing done | Confirm and Hide 12 px apart | R9 |
| `fix-false-claims-rest` | a hidden test run opened by Enter or Space loses `?show=hidden` | that change holds it |
| the queue | with a mouse, in the property keys' table, Confirm and Hide touch (0 px at 820 and 1440) and stand on two lines at 1180 | R9: a mouse's matter; 4 px more may wrap them elsewhere, so it is measured first |
| the queue | Test cases' tree with a mouse shrinks by 49 px over 300 cases as it is scrolled: its 32 px group heads are counted at 44 | not a pointer's matter: a height per kind of row, as the report's tree has |

## Unsure of

- **No real finger and one engine**: touch is Chromium's emulation. Item 1's cause is the focus a
  press gives; Firefox and Safari were not run.
- **R3 was not tried**: the prototype cancelled `pointerdown`, and no other popover was open. C3
  settles it.
- **A named filter, an unparsed condition and a connector** were not pressed: none was drawn in the
  probe's bar. They carry the same class and R1 covers them.
- **Two marks at once.** The code paints "Oldest occurrence" and the run's own entry together when the
  server answers the default policy; the one read of the default base found the run's entry first. R6
  rules it either way.
- **Matrix mode's menu with more variants than it can show**, and the History menu's mark with many
  attempts, were not read: the seed has 2 variants and 4 attempts.
- **c from 1024 alone** (R13): the prototype bound it from 641 up. The effect at 1024 and 1180 is the
  measured one; 820 is then the base's own.
- **The type check, the lint and the whole unit suite** were not run on the prototype; the token lint
  and 13 unit specs were.
- **Dark** was not read: no cure chooses a colour. The pairs read it.

## For the owner

No question blocks the change. Two rulings change words the owner reads and are theirs to overturn: R8, the
base trigger's date cut at 1024 with touch (the alternative is a third line, 46 px), and R10, "Default"
for "Default value".
