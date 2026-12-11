# Design — fix-house-picker-models-2

Basis: the master's brief of 2026-12-10 ("THE BATCH:
fix-house-picker-models-2 (KEYBOARD MODELS of the house pickers ...)"), THE
FOURTH UNDER THE OWNER's SPEED-UP (the words verbatim in the proposal),
against the tip `7afb24da`. THE RECORDS: the milestone picker's archived
change (design 3 the model carried, 3.4 the ArrowUp split, 6 the kin hosts'
rows, its review's R4); the clipped card's design 6a and the ledger's O-1;
the milestone code review's candidate ruling; the entity id change's design
6; the test batch's design 9. THE CODE: `TorGroupByPicker.vue`
(`onSearchKeydown`: the local Escape and its scope branch; both arrows from
nowhere to `listed[0]`; `settle`; the template's two option buttons: the
none row and the field rows' one, no `tabindex`; the star-name input's
`@keydown.esc.prevent`, the fifth local Escape, found by the round-1
review), `TorFilterPicker.vue` (`onSearchKeydown` alike; one option button;
`watch(flatRows)`), `RunSwitcher.vue` (`onFilterKey`: two; `settleCursor`;
`scrollActive` under `move` alone), `MilestoneCombobox.vue` (`settleCursor`;
`scrollRowIntoView` under `moveCursor` alone), `ResultDefectLinks.vue`
(`onFilterKey`: two; `watch(options)`: parked on row 0 when pickable, else
nowhere), `TorFilter.vue` (`scopeOptions`: `group` enabled, no reason; its
four panel roots' and its named card's rename field's `@keydown.esc`; its
expand dialog's `TorDialog`, no `dirty`), read only: `ui/TorPopover.vue`
(`tabbablesIn`, K3 to K5), `ui/layers.ts` (`onEsc`: the capture-phase
listener; `escHeldByEntry`; the IME's guard). THE LAWS: design-system "The
popover keyboard contract" (Escape the stack's, never a local handler),
"Grouping levels are one primitive", "The milestone picker's panel is a
dialog over its list", "TorDialog mask taps close closable dialogs";
web-ui-query-builder "One filter component, every surface" (the inline
panels ride the dialog's layer); web-ui-shell "Open, back and close";
web-ui-reports "Run context in nav"; web/STYLEGUIDE.md "Esc in a text
field", "The dirty guard is every layer's"; the WAI-ARIA combobox pattern
(the field the stop, the list none; ArrowUp from nowhere the last; the named
row visible).

THE MEASURE (the skill's rules, on a clone: `~/.tmp-ci/pkm-spec`, branch
`pkm-spec`). The tip, built by the web recipe's own steps by hand (no
install; the compile slot) and served on 127.0.0.1:8983 with a clean seed
and the probe's world through the public API (twelve milestones overflowing
the picker's 264 px box; nine defects under two words, linked rows first;
saved filters). Playwright 1.64.1's Chromium (the only engine here),
axe-core 4.14.1; a REAL composition through the CDP
(`Input.imeSetComposition`). EMULATED (no product file kept): in the page,
the `tabindex` and the settle scroll; in the unit tier, the batch, the
star's strike, the sixth class and N1's guard; on builds, the dirty ask and
N1's three. Records under `~/.tmp-ci/pkm-spec-logs/` (`fix1/` to `fix3/`:
the fix rounds); every server stopped by its recorded pid (exe and cwd
read). Four cells throughout: 1440 fine, 390 touch, light and dark.

## 0. The batch under A16, and the emulation

Six items, ONE class (the search-first pickers' keyboard models), one lane,
one code review, one UI review (interactions and pixels move). Each item
keeps its own pins and mutants (section 7). THE EMULATION (the proposal's
Impact bullet carries its counts): 460 of 462 standing unit cells green with
items 1, 3 and 5 applied (the star's handler not among them: no cell names
it); the one red the old law's own pin, re-pinned by Z7; the one journey
cell re-pinned by Z8.

## 1. Item 1: the grouping and filter pickers' rows are tab stops

**Finding.** The milestone picker's spec review, R4: "grouping 4 of 10,
filter 11 of 17 tabbables are option buttons"; returned by its design 6 and
7a. **Measure** (`probe1-*.log`, all four cells identical). THE GROUPING
PICKER (Test runs' add-level picker): 10 tabbables, 4 option buttons; from
the search 9 stops inside, Tab 10 closing after the trigger; under a search
("e") 24 options, 29 tabbables; a chip's picker 9 and 4; on an option the
arrows and the letters dead, Enter firing its click. THE FILTER PICKER (by
Enter on the add verb): 17 tabbables, 11 options; from the search 16 stops,
Tab 17 closing; from the add verb three bar controls first; on an option
Enter opens that row's value step; inline (the expand dialog) the same
shape. Shift+Tab from the search closes on the trigger (the bar's input for
the filter picker). axe zero over each panel, before and emulated (at 390:
16 incomplete `color-contrast` nodes on the tip, the scroller's clip).
EMULATED: the walks 6 and 5 stops, Tab 7 and 6 closing; axe zero.
**Ruling.** THE MILESTONE PICKER's MODEL IS CARRIED: each option keeps its
row button, role, id, `aria-selected`, inset ring and click, and takes
`tabindex="-1"` (two template spots in the grouping picker, one in the
filter picker); the search stays the combobox naming its cursor. THE FIELD
IS NOT THE PANEL's ONE TABBABLE HERE: the gallery's rows, the star and the
nav (the grouping picker), the nav's and saved rows (the filter picker) have
no other keyboard road: tab stops, K3 closing at the LAST of them after the
trigger; the list carries no `tabindex` (its scroller is never reached). A
row's press keeps its click (the milestone model: a `tabindex="-1"` button
still clicks). **Pins 1 to 4.**

## 2. Item 2: the grouping picker's ArrowUp from nowhere

**Finding.** The milestone spec's design 3.4: "the grouping picker takes
both arrows from nowhere to its first row: a house split this picker does
not follow". **Measure** (`probe2.log`, all four cells). THE GROUPING
PICKER: nowhere only under a search that matches nothing, where the listbox
stands with ONE option, the none row: both arrows rest the cursor on it
(first and last are that row). THE FILTER PICKER: nowhere in the Saved pane
and under "zzzz" (no listbox, no row): both arrows quiet, the panel open.
THE RUN SWITCHER: "zzzzqq", no row: both quiet. THE MILESTONE PICKER: the
one host where nowhere coexists with listed rows (an unassigned run):
ArrowUp takes the LAST, ArrowDown the FIRST. **Ruling.** THE HOUSE's ONE
SHAPE IS THE WAI-ARIA COMBOBOX's: ArrowUp from nowhere takes the last listed
row, ArrowDown the first (the run switcher's line, the milestone picker's
model, the defect picker's). The grouping and the filter pickers MEET it at
every nowhere their settle reaches: their `at < 0 ? listed[0]` is the last
row there. NO LINE MOVES: an edit no reachable state shows has no red oracle
(A9). A COMMENT FOLD at each picker's arrows (A8's class, riding item 1's
edit) names the ruled shape; the design-system sentence "an arrow from
nowhere SHALL rest the cursor on the list's first row" stands true (the one
row). **No pin owed.** (The round-1 review keeps the fold: the line stands.)

## 3. Item 3: the first-Escape law, and the inline save form's Escape

**Finding.** The clipped card's design 6a: "THE PICKER's FIRST-ESCAPE LAW IS
DEAD: `TorFilterPicker`'s `onSearchKeydown` clears a typed group scope on
the first Escape and closes on the second, but the stack's capture-phase
listener closes the layer first"; the ledger's O-1: "Escape in the inline
save form closes the whole expand dialog (the inline panels push no layer)".
**Measure** (`probe3*.log`). THE PAGE MOUNT: with "label." typed, ONE Escape
closes the grouping picker on its trigger (the filter picker alike). THE
IME's ESCAPE IS NOT DEAD: under a REAL composition (the CDP's
`Input.imeSetComposition`; the browser's keydown `composing=true`) the
grouping, filter, run switcher and defect pickers CLOSE (`probe3b`), the
milestone picker (no local handler) staying open; the dispatched form alike,
the grouping picker's scope branch clearing the typed text. The stack leaves
that key to the IME by its own guard ("AN IME's ESC IS THE IME's",
`layers.ts`, `layers.spec.ts`); the four components' local handlers have no
such guard. THE FIFTH (the round-1 review's find, re-measured here:
`fix1/probe-f2-star.log`, four cells alike): the grouping picker's STAR-NAME
input's `@keydown.esc.prevent="starOpen = false"` (Vue 3.5.44's `withKeys`
guards no composition): the IME's Escape COLLAPSES THE STAR FORM, focus on
the BODY, the panel open, no key of the picker acting there; a real Escape
never reaches it (the stack closes the panel first); no standing cell pins
it. THE SIXTH CLASS (the round-2 review's find, re-measured on two
hand-built builds: `pkm-review2-glm54-logs/probe-tip.log` and
`probe-guard.log`, four cells alike): `TorFilter.vue`'s OWN panels keep
local Escape handlers, the four roots' `@keydown.esc="closePopovers()"` and
the named card's rename field's `@keydown.esc="renaming = false"`; under an
IME's Escape, which the stack leaves unconsumed, they CLOSE the save form
with its typed name (in the dialog focus on the BODY; on the page the
popover gone) and the named card in both mounts; and with the roots guarded
and the dialog dirty, a typed rename's first REAL Escape shows the ask over
a card whose rename form ALREADY COLLAPSED (Keep editing returns to a card
without the field). THE INLINE VARIANT (four cells alike): the first Escape
in the inline picker, the save form or the value step closes the WHOLE
EXPAND DIALOG with its typed name and draft (no layer left, focus on the
expand verb, the reopened dialog bare). **Ruling.** (a) ESCAPE IS THE
ENGINE's ALONE: the local Escape branches of the four components are struck
(`TorGroupByPicker.onSearchKeydown`, `TorFilterPicker.onSearchKeydown`,
`RunSwitcher.onFilterKey`'s two, `ResultDefectLinks.onFilterKey`'s two) WITH
THE FIFTH, the star-name field's `@keydown.esc.prevent` in
`TorGroupByPicker.vue`'s template: the popover contract's "never a local
Escape handler" true in the five pickers' every field, the IME's Escape left
to the IME in every picker and the star form, the first real Escape closing
as today. WITH THEM THE SIXTH CLASS: `TorFilter.vue`'s four panel roots'
`@keydown.esc` and its named card's rename field's are STRUCK (ten sites:
the same letter; a real Escape is the stack's in both mounts, the popover's
close on the page, the dialog's close or ask inline; `openNamedCard` already
resets `renaming`: no stale form outlives a close), the IME's Escape left to
the IME in the save form and the named card too. The standing cells stay
green without them, or are re-pinned to the stack's road (pin 9).
Re-measured here before the strike (`fix2/probe-g1-guarded.log`); N1 on
three builds of this lane's (`fix3/probe-n1-*.log`, 1440, both themes; the
unit cell: `fix3/unit-n1-*.log`): the tip and the fixed guard keep the
input, the lettered strike blurs it under the same key. (b) THE INLINE
VARIANT ASKS WHEN ITS DIALOG IS DIRTY: the house's dirty law REACHES the
expand dialog, which holds unsaved input (a draft Cancel discards, a typed
name) and declares none today. THE LAW (read at its letter; the quotes in
the proposal): design-system "TorDialog mask taps close closable dialogs";
web-ui-shell "Open, back and close" (its scenarios "Unsaved dialog" and
"Forward with unsaved input"); web/STYLEGUIDE.md "The dirty guard is every
layer's"; `web/styleguide/TorDialog.md` (`dirty`: "declare unsaved input").
RULED: the dialog DECLARES it (the draft drifted from the applied filter, or
a nested panel's typed value: the save form's name, the named card's rename
or edited expression; a `dirtyLabel` naming what is lost): a dirty dialog's
first Escape, from any panel, asks inline and closes NOTHING (the typed
value kept under it); Keep editing keeps all, Discard closes the dialog with
its panels; the footer's Cancel is the host's own discard, a host-driven
close that asks nothing (the × and the mask ask through the primitive's
`requestClose`); a clean dialog's first Escape closes as today. EMULATED on
three builds (the fix round's two, `fix1/probe-f6-*.log`; the round-2
review's guarded one, `probe-guard.log` F1; four cells alike): a root left
unguarded, the ask stands over an EMPTIED form; the rename field's handler
left standing, over a COLLAPSED rename form (N3); both struck, as pin 8
reads. THE TEXT ENTRIES' OWN (R1, measured on the same build,
`fix2/probe-r1-*.log`): `TorFilter.vue` keeps four more local Escape
handlers, none a layer close. The bar input's (`onInputKeydown`) is two
acts: with a panel open, a close by its own hand (measured: under a dirty
dialog's ask the picker closed: the sixth class's ELEVENTH site, struck);
with none, the overlay's spec'd blur (web-ui-query-builder, "Named saved
filters"), which an IME's Escape fired too; the chip's value edit's cancel
and the text-mode bar's clear (`onTextKeydown`) alike: a REAL Escape's only
road (no layer for the stack), each fired by an IME's Escape as well
(measured); the RSQL lane's cancel (`TorFilterLane.vue`) the same, outside
the zones; the token grip's release (`gripKey`) sits on a button, where no
composition starts: nothing owed. RULED: a text entry's own act is NOT
struck (that deletes a spec'd or pinned road): it takes THE STACK's OWN
GUARDS in the zones (three sites: item 3's): `isComposing` on all three, and
on the bar input's blur and the value edit's cancel `defaultPrevented` too (THE ROUND-3 REVIEW's FIND,
pin 7's cell: the struck first branch was also the `else` that kept the blur
off an open panel; a consumed key closes the top layer only, web-ui-shell
"Open, back and close") and returns outside them (the lane's; the master's
named outside sites: section 8e). THE PATTERN: the house's pickers carried
local Escape handlers as a habit; the contract's "never a local Escape
handler" is the law; this batch strikes every layer close by a local hand in
its zones (eleven sites) and guards the text entries' own acts; a SOURCE-LAW
PIN keeps them out (pin 22). **Pins 6 to 9, and 22.**

## 4. Item 4: the settle scroll

**Finding.** The milestone picker's code review: "THE RULING ON THE HOME ROW
UNDER THE FOLD: RIGHT AS BUILT ... QUEUED AS A CANDIDATE RULING (not a fix
round): a scroll on the settle would be a deliberate improvement over the
house shape, to be recorded as such." **Measure** (`probe4-*.log`, all four
cells alike). Four pickers settle the cursor on a row the list does not show
(the numbers are the ADDED requirement's own): the milestone picker at each
open (lazy and cached: the home row under the fold); the run switcher after
its scope toggle and a cleared search (the current and the remembered
testrun under the fold); the filter picker at 390 after a cleared search
(the first row ABOVE the edge; at 1440 the list fits); the grouping picker
at 390 after a narrowed search (the third match above the edge); emulated (a
MutationObserver on the descendant), every cell's row whole inside the box.
**Ruling. THE HOUSE GAINS THE SCROLL ON THE SETTLE:** wherever the cursor
comes to rest by the picker's own hand (the open's home, every settle of the
listed rows, the arrows) its row is scrolled into view; the HOVER NEVER
SCROLLS (the pointed row is seen by construction). THE WHY is the
requirement's own. THE LAW: ONE ADDED REQUIREMENT in design-system, binding
the five hosts; no other block is re-cut (the milestone picker's arrows'
clause stands; the other laws are silent on the scroll; the first batch's
precedent: the one delta is the item that moves law). THE HAND: the scroll
hangs on the settle's watcher (the rows' change) and the arrows' `move`
(never a cursor watcher: hazard 3); the run switcher's and the milestone
picker's `settleCursor` returns early when the cursor's row is still listed
(the toggle's and the cached open's case), so the scroll runs in the `watch`
after the call, whatever it returned; in the defect picker after the park
(item 5). **Pins 10 to 15.**

## 5. Item 5: the defect picker's cursor not parked when the first row is linked

**Finding.** The entity id change's design 6: "a fresh answer parks the
cursor on the first row only when THAT row is pickable ... its comment says
'the first pickable row'." **Measure** (`probe5-cursor.log`, all four
cells). ONE LINKED ROW FIRST (three candidates): the cursor NOWHERE (no
descendant, none selected) while two rows are pickable; ArrowDown takes the
LINKED row (`aria-disabled`), where Enter is quiet. FIVE LINKED FIRST (eight
candidates): nowhere with three pickable; six ArrowDowns cross five linked
rows; at 390 the list overflows (352 over 220) and the arrows scroll.
**Ruling.** A FRESH ANSWER PARKS THE CURSOR ON ITS FIRST PICKABLE ROW
(`watch(options)`: the first row not linked; nowhere while every row is):
the watcher's own stated intent, made true. The arrows keep walking every
listed row (a linked row is named and marked "linked", Enter quiet there:
WAI-ARIA's disabled option). The law rides item 4's requirement (its clause
and scenario). **Pins 16 to 18.**

## 6. Item 6: the named card's group scope (the save path)

**Finding.** The ledger: "the card's GROUP scope answers 400 at the wire
without a group chosen (the right id, a server-owned rejection)"; the test
batch returned it as the save path's UX. **Measure** (`probe6-scope.log`,
all four cells). THE SAVE FORM: the scope's buttons `personal` (pressed),
`group` and `project`, all three ENABLED, `group` with no reason (`title`
null) and NO control to choose the owning group; "Save filter": `POST
/filters` with `"scope":"group"` and no `groupId`, the server's 400 as the
toast "Save failed: group scope requires groupId (the owning group)",
nothing saved. THE NAMED CARD: the same buttons; "group": `PUT
/filters/{id}` `{"scope":"group"}`, 400, "Filter not updated: ...", the
scope unchanged. THE WIRE IS THE SERVER's (`service.go`'s `FilterScopeGroup`
asks for `groupId`, an RBAC group); THE WEB READS NO GROUP LIST (the only
group routes are `/api/v1/admin/groups/...`): no chooser can be filled
today. **Ruling.** THE `group` OPTION IS DISABLED WITH ITS REASON in
`scopeOptions` (one edit serves the save form and the named card: the
house's own pattern for `project`: "Needs maintainer access to share with
the project"): the reason "Needs an owning group, which this form cannot
choose yet"; `personal` and `project` unchanged (an existing group-scoped
filter's card keeps its scope words and can move to either). The chooser is
a WIRE ADDITION (a groups list the web may read): QUEUED
(`add-filter-group-scope-chooser`). NOT TAKEN: hiding the option (the house
tells, it does not hide); leaving it with a softer toast (a road that always
fails is no road). **Pins 19 to 21.**

## 7. Pins and the mutants that red them

| # | Item | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | 1 | journey (1440 and 390 touch, both themes; the chip's picker at 1440); unit | every grouping option `tabindex="-1"`; none among the panel's tabbables; Tab from the search walks the gallery, the star and the nav and the next closes after the trigger; Shift+Tab closes on the trigger; Tab from the trigger enters the search | an option's `tabindex` dropped (the walk stands on that row) |
| 2 | 1 | journey (page and inline); unit | the filter picker alike: the search and the nav (the saved rows) its stops; Tab closes after the root; inline the walk passes to the dialog's next control | an option's `tabindex` dropped |
| 3 | 1 | unit (guards) | every OTHER row control stays a tab stop (the gallery's rows, the star, the nav; the nav, the saved rows); a row's click still picks (grouping: `apply`; filter: the value step) | the nav made untabbable too (over-reach); the click dropped with the `tabindex` |
| 4 | 1 | journey (guards) | the arrows on the search walk every row; Enter picks the cursor's row; a row's press picks; axe zero over each panel in each state | (tip-green: the model's own guards) |
| 5 | 2 | none | no code moves; the comment names the ruled shape | none owed (section 2) |
| 6 | 3 | journey (a REAL composition through the CDP) and unit (`isComposing` dispatched) | AN IME's ESCAPE LEAVES EVERY PICKER OPEN: its typed text kept, its cursor unmoved, in the grouping, filter, run switcher and defect pickers, and the grouping picker's star form open with its name kept, and the expand dialog's save form and named card standing under the same key with their typed values kept, in the dialog and on the page; the milestone picker the model | a local Escape handler restored at any of the ten sites (RED on the tip for each) |
| 7 | 3 | journey (guards) | the first REAL Escape closes each picker on its trigger, the URL unmoved; with a scope typed in the grouping and filter pickers ONE Escape, never two; ON THE PAGE at 1440, the named card's or the save form's popover open and the bar's input focused (a real click on its exposed right end): the first Escape closes the popover, the input keeping focus and the editing overlay standing; the second blurs and collapses (the spec'd road; under the picker's popover and at 390 the panel covers the input: unreachable) | (tip-green: the guards; the blur behind `isComposing` alone RED on the round-3 review's emulated build, `pkm-review3-glm54-logs/probe-fix-EXR.log`: one key closed the popover, blurred the input and collapsed the overlay) |
| 8 | 3 | journey (the inline variant, 1440 and 390 touch, both themes) | a DIRTY dialog (the save form's name typed; once the named card's rename typed over a drifted draft; once the draft drifted, no panel open): the first Escape shows the inline ask naming what is lost, the dialog and its form stay, the name (the typed rename) kept, focus on Keep editing; Keep editing keeps all and returns to the field; the Escape again asks again; Discard closes the dialog with its panels, no layer left, focus on the expand verb; a CLEAN dialog's first Escape (the picker open, no draft) closes as today; the dialog reopened shows no stale panel | the `dirty` predicate never true (no ask: red); the predicate blind to the save form's name (red under a typed name); a root's or the rename field's handler restored (the form empties, the rename form collapses, under the ask: red); all RED on the tip but the clean close and the reopen (tip-green) |
| 9 | 3 | unit (guards and the new cells) | the stack alone carries Escape in jsdom: the filter picker's standing cell (an Escape on the step's Back button, the bar's input after) green without the local branch; the grouping picker's star form stands an `isComposing` Escape dispatched on its name field; `TorFilter.vue`'s save form and named card stand one dispatched on the name and the rename field, and no panel root carries an Escape listener; `TorFilter.vue`'s dialog reads `dirty` true under a typed name, a typed rename or a drifted draft and false clean | (the standing cell tip-green: the emulation's 175, 145 of 145 in seven files with the star's strike, 460 of 462; the star form RED on the tip, green with the strike; the save form's and the card's cells RED on the tip; the root-listener cell RED on the tip; the dialog's cells RED on the tip) |
| 10 | 4 | journey (1440 and 390 touch, both themes) | the milestone picker's open (lazy and cached): the home row whole inside the list's box (163 and 332 px scrolled; the PAGE's `scrollX` and `scrollY` unmoved) | the settle's scroll dropped; the scroll run before the lazy rows render; the scroll a jump (`block: 'start'`, a bare `scrollIntoView()`): the PAGE moves and its guard reds |
| 11 | 4 | journey (both sizes) | the run switcher after its scope toggle and after a cleared search: the cursor's row inside the box | the scroll kept to the arrows (both red); the scroll inside `settleCursor`'s late branch alone (the toggle's early return: red) |
| 12 | 4 | journey (390 touch, both themes) | the filter picker after a cleared search: the first row inside the box, the list back at its top | the settle's scroll dropped |
| 13 | 4 | journey (390 touch, both themes) | the grouping picker after a narrowed search: the third match whole inside the box | the settle's scroll dropped |
| 14 | 4 | journey (guards) | the hover moves the cursor and never the list's scroll, in three hosts; the arrows keep their scroll | the scroll bound to a cursor watcher (the hover scrolls: red) |
| 15 | 4 | unit | `scrollIntoView` stubbed: called on the cursor's row once per settle, after its row renders, in the five components | the call dropped from a settle; moved ahead of the rows |
| 16 | 5 | journey (both sizes); unit | a fresh answer parks the cursor on the FIRST PICKABLE row (the second; the sixth), named and selected; Enter attaches that defect | the park back to row 0 when pickable (nowhere: red); the park on row 0 whatever its link (`aria-disabled`: red) |
| 17 | 5 | journey (390 touch) | the parked sixth row whole inside the list's box | the settle's scroll dropped |
| 18 | 5 | unit (guards) | every row linked: nowhere, Enter quiet; Home reaches a linked row, Enter quiet there | (tip-green) |
| 19 | 6 | unit | `scopeOptions`' `group` entry disabled with its reason, in the save form and the named card; `personal` and `project` unchanged | `disabled: false` restored (RED on the tip) |
| 20 | 6 | journey (both sizes) | the save form's `group` button disabled, its `title` the reason, `aria-pressed` false; a save with `personal` answers 201; no request carries `scope: "group"` from the form | the option enabled |
| 21 | 6 | unit (guards) | an existing group-scoped filter's card reads its scope words and its PUT to `personal` carries the scope | (tip-green) |
| 22 | 3 | unit (the source law) | the five picker files of the zones name no keydown Escape handler outside their comments (source); no panel of the bar answers an IME's Escape by its own hand: an `isComposing` Escape dispatched on the root and on every element of each open panel (the picker, the save form) leaves it standing with its typed values; the bar's text entries (the input's blur, the value edit's cancel, the text-mode clear) stand one too; with a panel open, an `isComposing` Escape dispatched on the bar input closes no panel (the eleventh site's cell) | one handler put back, the eleventh site's branch with them: in a picker file the source cell reds, on a panel root or field the dispatched cell reds, on the bar input its cell reds; a guard dropped from a text entry: its cell reds (RED on the tip for the four pickers, the bar's panels and the eleventh site's branch; this lane's scratch cells green with the strike: `fix2/unit-sourcelaw*.log`) |

## 8. Found on the way, returned; and not taken

RETURNED WITH THE MEASURE: (a) A PANEL-FIRST ESCAPE for the inline panels (a
layer per in-flow panel): RETURNED as a candidate ruling (the dirty-ask road
is TAKEN, section 3b). (b) THE GROUP-SCOPE CHOOSER
(`add-filter-group-scope-chooser`: a wire addition). (c) THE RUN SWITCHER
HAS NO PRESS GUARD: a pointer press on its scope toggle leaves focus on the
button, the arrows dead until the quick filter is clicked again (measured).
(d) A LOCAL ESCAPE BRANCH RESTORED BEHIND ITS OWN `isComposing` GUARD would
survive pin 6 and the dispatched cells: pin 22's source read reds it in the
five picker files, and the code review reads the eleven struck sites against
the contract's letter; the scanner arm that would catch it (L15 reads
`window` and `document` listeners alone) is the scanner's own item. (e) THE
TEXT ENTRIES' LOCAL ESCAPES OUTSIDE THE ZONES (`TorFilterLane.vue`'s
RSQL-lane cancel; `MilestonesTable` twice, `DefectHeader`;
`ConsequenceStrip`'s own cancel, which `stopPropagation` cannot keep from
the stack's capture listener: by reading, no layer of its own): the same
class, each owner's; `ResultsTreeSidebar`'s label input sits in an engine
popover: a layer close by a local hand, the STRUCK class (by reading in the
round-3 review), each owner's. NOT TAKEN: the search as the panel's ONE
tabbable (the gallery and the nav lose their road); roving tabindex and a
bare `li[role=option]` (the milestone spec's C2, C3); the milestone block
re-cut for item 4; deltas for items 2, 3, 5 and 6; hiding the group scope.

## 9. Zones, the deltas, the order and the tiers

NINE ZONES. Z1 `web/src/components/filter/TorGroupByPicker.vue` (items 1, 3;
item 2's comment). Z2 `web/src/components/filter/TorFilterPicker.vue` (items
1, 3, 4). Z3 `web/src/components/report/RunSwitcher.vue` (items 3, 4). Z4
`web/src/components/milestones/MilestoneCombobox.vue` (item 4). Z5
`web/src/components/defects/ResultDefectLinks.vue` (items 3, 4, 5; its style
block untouched: the contrast batch's). Z6
`web/src/components/filter/TorFilter.vue` (item 6's `scopeOptions`; item 3's
struck roots and rename handler, and the dialog's `dirty`) (its text
entries' guards too: R1). Z7 the unit cells:
`web/tests/torGroupByPicker.spec.ts` (the old law's pin re-pinned),
`torFilterPicker.spec.ts`, `torFilter.spec.ts` (items 3 and 6),
`reportV3RunSwitcher.spec.ts`, `milestoneCombobox.spec.ts`,
`defectsCustomPatterns.spec.ts`. Z8 the journey:
`web/tests/journey/house-picker-models-2.e2e.ts` (new) and the [P3] cell of
`ds-runs-narrow.e2e.ts` re-pinned to the arrows' road. Z9 the two delta
files. NOT TOUCHED: `ui/TorPopover.vue`, `ui/layers.ts`, `ui/TorInput.vue`
(the engine and the stack), `TorGroupLevels.vue`, `TorFilterLane.vue`,
`TorFilterValueStep.vue`, every token and style block, `web/STYLEGUIDE.md`.
THE DELTAS are the doc (rule 5), re-derived by a script (`deltas.py`,
`--check` the proof): design-system MODIFIED "Grouping levels are one
primitive" (two lost spans: `focusable,` in the body and `(focusable,` with
"Tab still reaches the rows and Enter on a focused row picks it" in the
scenario "The listbox's options are the row buttons"; one scenario added)
and ADDED "The cursor's row is seen wherever the cursor settles" (seven
scenarios); web-ui-query-builder MODIFIED "One filter component, every
surface" (two lost words; one scenario). THE WEB SURFACES (task 10.3's
list): the Test runs list, the run page's report head, a result's Defects
tab, the expand dialog. THE ORDER: the phone batch (its zones:
`ResultDefectLinks.vue`, `TorFilter.vue`, `MilestoneCombobox.vue`, and its
Z8 cells `torFilter.spec.ts`, `torFilterPicker.spec.ts` and a cell of the
`ds-runs-narrow` family, shared with Z7 and Z8 here) and the contrast batch
(`ResultDefectLinks.vue`'s style block: that file's FIRST owner, LANDED at
`d018752c`, its two rules standing; the phone batch the SECOND, this change
the THIRD): the phone batch is in flight: this change LANDS AFTER BOTH and
its implementer works on the tip that holds them, naming any re-pin in a
file they touched. THE UI REVIEW's SUBJECTS (the tiers are the tasks'
header; A10, one commit): the Tab walks at 1440 and 390 in both themes (the
lane's shots: `item1-*-tip-*` against `*-c1-*`, `item4-milestone-tip-*`
against `-emulated-*`, `fix1/fix1-f6-*`), the IME cells, the rename under
the ask, the defect picker's parked row, the disabled group button.

## 10. Hazards (the implementer's, A4)

(1) jsdom walks no Tab: the unit cells read an option's `tabIndex` and the
engine's reader's count; the Tab walk is the journey's. (2) jsdom lays
nothing out: the settle's scroll is read as the stubbed `scrollIntoView`'s
call (the milestone spec's house stub), once per settle, after the row
renders. (3) The scroll NEVER hangs on a cursor watcher (the hover writes
it): on the settle's watcher (after the early return) and the arrows'
`move`. (4) The milestone picker's lazy first open: the scroll runs when the
answer LANDS (`listed`), never in the open's watcher. (5) The landing's
focus calls scroll the PAGE, not the list: the list's `scrollTop` is read a
tick after the landing. (6) `scrollIntoView({ block: 'nearest' })` climbs
every scrollable ancestor on BOTH axes (`inline` is `nearest` by default
too): the journey reads the PAGE's `scrollX` and `scrollY` beside the list's
`scrollTop` in pin 10 (a guard the implementer adds; unmeasured here; at 390
on the tip the milestone panel stands 32 px past the right edge, the phone
batch's item 5 measure, whose `shift-into-view` lands first). (7) The
journey's IME cell needs the CDP (`Input.imeSetComposition`, then
`keyboard.press`; Playwright 1.64 has no `keyboard.imeSetComposition`): the
browser's keydown reports `isComposing` true (measured); Chromium alone. (8)
The Enter cells write on the journey's own world and reset through the API
(never on a linked row); every read settles past Vue's flush and the exit
fade, counts read as facts first. (9) The re-pins name their old law in
their comment (the Tab road to a row; "a Tab stop (focusable)"). (10) A
typed scope's text survives the strike (the `watch(search)` keeps it). (11)
The dialog's `dirty` compares the draft with the applied filter NORMALIZED
(`namedDrifted`'s road) and reads the nested bar's typed values through its
parent; every text entry's own Escape handler leaves a composition's key
alone (`isComposing`: the stack's own guard), and the bar input's blur a
consumed key too (`defaultPrevented`); item 6's reason is UI copy (sentence
case, no em-dash).