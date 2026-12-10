# Design — fix-house-picker-models-2

Basis: the master's brief of 2026-12-10 ("THE BATCH:
fix-house-picker-models-2 (KEYBOARD MODELS of the house pickers ...)"), THE
FOURTH UNDER THE OWNER's SPEED-UP (the words verbatim in the proposal),
against the tip `7afb24da`. THE RECORDS: the milestone picker's archived
change (`2026-12-10-fix-milestone-picker-keyboard-model`: its design 3 the
model carried, its 3.4 the ArrowUp split, its 6 the kin hosts' Tab-stop
rows, its spec review's R4 with the counts); the clipped card's archived
design 6a (the dead first-Escape law) and the ledger's O-1; the milestone
code review's candidate ruling (the settle scroll); the entity id change's
design 6 (the unparked cursor); the test mechanics batch's design 9 (the
group scope). THE CODE: `TorGroupByPicker.vue` (`onSearchKeydown`: the local
Escape with its scope branch, both arrows from nowhere to `listed[0]`, the
scroll under the arrows; `settle`; the template's two option buttons: the
none row and the field rows' one, no `tabindex`; the star-name input's
`@keydown.esc.prevent`, the fifth local Escape, found by the round-1
review), `TorFilterPicker.vue` (`onSearchKeydown` alike; one option button;
`watch(flatRows)`), `RunSwitcher.vue` (`onFilterKey`: two local Escape
branches; `settleCursor` and `watch(visible)`; `scrollActive` under `move`
alone), `MilestoneCombobox.vue` (`settleCursor`, `watch(listed)`,
`scrollRowIntoView` under `moveCursor` alone), `ResultDefectLinks.vue`
(`onFilterKey`: two local Escape branches; `watch(options)`: the cursor
parked on row 0 when THAT row is pickable, else nowhere), `TorFilter.vue`
(`scopeOptions`: `group` enabled, no reason; the panel roots'
`@keydown.esc="closePopovers()"`; its expand dialog's `TorDialog`, no
`dirty`), read only: `ui/TorPopover.vue` (`tabbablesIn`, K3 to K5),
`ui/layers.ts` (`onEsc`: the capture-phase listener; `escHeldByEntry`; the
IME's guard). THE LAWS: design-system "The popover keyboard contract"
(Escape the stack's, never a local handler), "Grouping levels are one
primitive", "The milestone picker's panel is a dialog over its list",
"TorDialog mask taps close closable dialogs"; web-ui-query-builder "One
filter component, every surface" (the inline variant "riding the dialog's
own layer, the engine unmounted"); web-ui-shell "Open, back and close";
web-ui-reports "Run context in nav"; web/STYLEGUIDE.md "Esc in a text field"
and "The dirty guard is every layer's"; the WAI-ARIA combobox pattern (the
field the stop, the list none; ArrowUp from nowhere the last; the active
descendant must be visible).

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/pkm-spec`, branch
`pkm-spec`. ONE TREE built by the web recipe's own steps by hand (no
install; under the compile slot): the tip, served on 127.0.0.1:8983 with a
fresh sqlite database and its own fs store, the demo seed and the journey
extras, and the probe's own world through the public API (twelve milestones
overflowing the picker's 264 px box, the probe run assigned the last-listed;
nine defects under two words, linked rows first; one saved filter). THE
BROWSER: Playwright 1.64.1's Chromium (HeadlessChrome; the only engine
installed here), axe-core 4.14.1; a REAL composition through the CDP
(`Input.imeSetComposition`). EMULATED (no product file kept): in the page,
the `tabindex` and the settle scroll; in the clone's unit tier, the batch
and the star's strike; on two builds, the dirty ask (section 3b). Records
under `~/.tmp-ci/pkm-spec-logs/` (the fix round's under `fix1/`); every
server stopped by its recorded pid (exe and cwd read). Four cells
throughout: 1440 with a fine pointer, 390 with touch, the light and the dark
theme.

## 0. The batch under A16, and the emulation

Six items, ONE class (the keyboard models of the search-first pickers), one
lane over one zone map, one code review, one UI review (interactions and
pixels move). Each item keeps its own pins and mutants (section 7). THE
EMULATION (the proposal's Impact bullet carries its counts): 460 of 462
standing unit cells green with items 1, 3 and 5 applied (the star's handler
not among them: no cell names it); the one red the old law's own pin,
re-pinned by Z7; the one journey cell re-pinned by Z8.

## 1. Item 1: the grouping and filter pickers' rows are tab stops

**Finding.** The milestone picker's spec review, R4: "grouping 4 of 10,
filter 11 of 17 tabbables are option buttons"; returned by its design 6 and
7a. **Measure** (`probe1-*.log`, all four cells identical). THE GROUPING
PICKER (the add-level picker on Test runs): 10 tabbables, 4 option buttons;
from the search 9 stops inside (the gallery's row, the nav's four, the four
options), Tab 10 closes the panel on the first tabbable after the trigger;
under a search ("e") 24 options, 29 tabbables; a chip's picker: 9 and 4. ON
AN OPTION (Tabbed to): the arrows and the letters dead (the selected option
and the search value unmoved), Enter firing the row's click (the none row
closes the panel; a field row applies `group_by=verdict`). THE FILTER PICKER
(by Enter on the add verb): 17 tabbables, 11 option buttons; from the search
16 stops inside, Tab 17 closes it; from the add verb three bar controls
first; on an option Enter opens that row's value step. INLINE (the expand
dialog): the same shape, the walk running on into the dialog. Shift+Tab from
the search closes on the trigger (the bar's input for the filter picker).
axe: zero violations over each panel, before and emulated (at 390 the filter
picker's `color-contrast` reads 16 incomplete nodes on the tip: its
scroller's clip). THE MODEL, EMULATED: the walks 6 and 5 stops inside, Tab 7
and 6 closing; axe zero. **Ruling.** THE MILESTONE PICKER's MODEL IS
CARRIED, IN ITS LETTER: each option stays its row button with its role, its
id, its `aria-selected`, its inset ring and its click, and takes
`tabindex="-1"` (two template spots in the grouping picker: the none row and
the field rows' one; one in the filter picker). The search stays the
combobox naming its cursor. THE FIELD IS NOT THE PANEL's ONE TABBABLE HERE,
as the milestone letter has it: the gallery's rows, the star and the nav
(the grouping picker), the nav's and the saved rows (the filter picker) are
real controls with no other keyboard road (the gallery none), so they stay
tab stops and the contract's K3 closes at the LAST of them, after the
trigger, as today. The list carries no `tabindex` (its scroller is never
reached: K3 closes first). A row's press keeps its click (the milestone
model: a `tabindex="-1"` button still clicks). **Pins 1 to 4.**

## 2. Item 2: the grouping picker's ArrowUp from nowhere

**Finding.** The milestone spec's design 3.4: "the grouping picker takes
both arrows from nowhere to its first row: a house split this picker does
not follow". **Measure** (`probe2.log`, all four cells). THE GROUPING
PICKER: its cursor rests nowhere only under a search that matches nothing,
and there the listbox stands with ONE option, the none row: ArrowUp and
ArrowDown both rest the cursor on it (first and last are that one row). THE
FILTER PICKER: nowhere in the Saved pane and under "zzzz", no listbox, no
row: both arrows quiet, the panel open. THE RUN SWITCHER: "zzzzqq", no row:
both quiet. THE MILESTONE PICKER: the one host where nowhere coexists with
listed rows (an unassigned run: twelve options, none selected): ArrowUp
takes the LAST, ArrowDown the FIRST. **Ruling.** THE HOUSE's ONE SHAPE IS
THE WAI-ARIA COMBOBOX's: ArrowUp from nowhere takes the last listed row,
ArrowDown the first: the run switcher's line, the milestone picker's model,
and the defect picker's line already read so. The grouping and the filter
pickers MEET it on the page at every nowhere their settle can reach; their
`at < 0 ? listed[0]` is the same row as the last in every such state. NO
LINE MOVES: an edit whose difference no reachable state shows has no red
oracle, and a mutant no cell can kill is no pin (A9). A COMMENT FOLD at each
picker's arrows (A8's class, riding item 1's edit of the same handler) names
the ruled shape and why the line stands. The design-system sentence "an
arrow from nowhere SHALL rest the cursor on the list's first row" stands
true (the one row). **No pin owed.** (The round-1 review keeps the fold: the
line stands.)

## 3. Item 3: the first-Escape law, and the inline save form's Escape

**Finding.** The clipped card's design 6a: "THE PICKER's FIRST-ESCAPE LAW IS
DEAD: `TorFilterPicker`'s `onSearchKeydown` clears a typed group scope on
the first Escape and closes on the second, but the stack's capture-phase
listener closes the layer first"; the ledger's O-1: "Escape in the inline
save form closes the whole expand dialog (the inline panels push no layer)".
**Measure** (`probe3*.log`). THE PAGE MOUNT: with "label." typed in the
grouping picker, ONE Escape closes it on the trigger: the two-step law is
dead; the filter picker alike. THE IME's ESCAPE IS NOT DEAD THERE: with a
composition active (the CDP's `Input.imeSetComposition("ka")`; the browser's
own keydown `Escape composing=true keyCode=27`) the grouping picker, the
filter picker, the run switcher and the defect picker (`probe3b`, both
sizes) CLOSE (focus on their triggers); the milestone picker (no local
handler: the model) stays open. In the dispatched form (`isComposing: true`
on the search): the grouping picker with a scope typed stays open but its
typed text is CLEARED (the scope branch), under a plain search it closes;
the filter picker, the run switcher and the defect picker close. The stack
leaves that key to the IME by its own guard ("AN IME's ESC IS THE IME's",
`layers.ts`, pinned in `layers.spec.ts`); the four components' local
handlers have no such guard. THE FIFTH (the round-1 review's find,
re-measured here: `fix1/probe-f2-star.log`, four cells alike): the grouping
picker's STAR-NAME input's `@keydown.esc.prevent="starOpen = false"` (Vue
3.5.44's `withKeys` guards no composition): the IME's Escape COLLAPSES THE
STAR FORM, focus on the BODY, the panel open, no key of the picker acting
there; a real Escape never reaches it (the stack closes the panel first); no
standing cell pins it. THE INLINE VARIANT (four cells alike): the first
Escape in the inline picker ("label." typed), the save form (a name typed)
and the value step closes the WHOLE EXPAND DIALOG with its typed name and
unsaved draft: no layer left, focus on the expand verb, the reopened dialog
bare. **Ruling.** (a) ESCAPE IS THE ENGINE's ALONE: the local Escape
branches of the four components are struck
(`TorGroupByPicker.onSearchKeydown`, `TorFilterPicker.onSearchKeydown`,
`RunSwitcher.onFilterKey`'s two, `ResultDefectLinks.onFilterKey`'s two) WITH
THE FIFTH, the star-name field's `@keydown.esc.prevent` in
`TorGroupByPicker.vue`'s template: the popover contract's "never a local
Escape handler" true in the five pickers' every field, the IME's Escape left
to the IME in every picker and the star form, the first real Escape closing
as today. The standing cells stay green without them (pin 9).
`TorFilter.vue`'s four panel roots keep `@keydown.esc`, made to HONOUR the
stack's contract (`defaultPrevented`): on the tip it is dead weight in both
mounts (the stack consumes the key first; inline `TorDialog`'s
`display-directive="if"` unmounts the nested bar: measured), and unguarded
it empties the form an ask stands over. (b) THE INLINE VARIANT ASKS WHEN ITS
DIALOG IS DIRTY: the house's dirty law REACHES the expand dialog, which
holds unsaved input (a draft Cancel discards and Apply saves; the in-flow
save form a typed name) and declares none today. THE LAW: design-system
"TorDialog mask taps close closable dialogs" ("a dirty-guarded dialog SHALL
interpose its inline ask"); web-ui-shell "Open, back and close" ("a surface
with a dirty state SHALL register it on its layer's dirty contract"; the
scenarios "Unsaved dialog" and "Forward with unsaved input");
web/STYLEGUIDE.md ("The dirty guard is every layer's");
`web/styleguide/TorDialog.md` (`dirty`: "declare unsaved input"). RULED: the
dialog DECLARES it (the draft drifted from the applied filter, or a nested
panel's typed value: the save form's name, the named card's rename or edited
expression; a `dirtyLabel` naming what is lost): a dirty dialog's first
Escape, from any panel, shows the inline ask and closes NOTHING (the form
keeps its name under it); Keep editing keeps all, Discard closes the dialog
with its panels; a clean dialog's first Escape closes as today. EMULATED on
two builds (`fix1/probe-f6-*.log`, four cells alike): the roots unguarded,
the ask stands over an EMPTIED form (the name lost before the reader
answers); guarded, as pin 8 reads. A PANEL-FIRST ESCAPE (a layer per inline
panel) stays RETURNED (section 8a). **Pins 6 to 9.**

## 4. Item 4: the settle scroll

**Finding.** The milestone picker's code review: "THE RULING ON THE HOME ROW
UNDER THE FOLD: RIGHT AS BUILT ... QUEUED AS A CANDIDATE RULING (not a fix
round): a scroll on the settle would be a deliberate improvement over the
house shape, to be recorded as such." **Measure** (`probe4-*.log`, all four
cells alike). THE MILESTONE PICKER: at each open (the lazy first and the
cached second) the cursor on the home row, index 12 of 13, the list at
scroll top 0: the row 163 px (1440) and 332 px (390) below the list's bottom
edge; ArrowDown wraps to the top, ArrowUp back scrolls 163/332. THE RUN
SWITCHER: at open in its ref scope one row; the scope widened to every
testrun (21 rows): the cursor on the current testrun, index 20 of 21, 900 px
and 644 px under the fold; a search typed and cleared: the remembered
testrun at index 9, 262 px and 138 px under. THE FILTER PICKER at 390 (the
Status list overflows: 525 over 420): "s" typed, nine ArrowDowns, cleared:
the cursor on the FIRST row while the list kept 105 px of scroll: 74 px
ABOVE the top edge (at 1440 the list fits: seen). THE GROUPING PICKER at
390: "label." typed, fifteen ArrowDowns, "t" narrowing to thirteen options:
the cursor on the third match, the list keeping its clamped scroll: 29 px
above the edge; emulated (a MutationObserver on the descendant), every
cell's row whole inside the box. **Ruling. THE HOUSE GAINS THE SCROLL ON THE
SETTLE:** wherever the cursor comes to rest by the picker's own hand (the
open's home, every settle of the listed rows, the arrows) its row is
scrolled into view; the HOVER NEVER SCROLLS (the row the pointer rests on is
seen by construction, and a hover scroll jumps the row out from under the
pointer). THE WHY (the requirement's own): the named row must be visible; a
reader is told an unseen row, Enter commits it, the first arrow jumps from
an unseen place. THE LAW: ONE ADDED REQUIREMENT in design-system, binding
the five hosts; no other block is re-cut (the milestone picker's arrows'
clause stands; the other laws are silent on the scroll; the first batch's
precedent: the one delta is the item that moves law). THE HAND: the scroll
hangs on the SETTLE's watcher (the rows' change) and on the arrows' `move`
(never on a cursor watcher: hazard 3). In the run switcher and the milestone
picker `settleCursor` RETURNS EARLY when the cursor's row is still listed
(the toggle's and the cached open's case), so the scroll runs in the `watch`
after the call, whatever it returned. In the defect picker it runs after the
park (item 5). **Pins 10 to 15.**

## 5. Item 5: the defect picker's cursor not parked when the first row is linked

**Finding.** The entity id change's design 6: "a fresh answer parks the
cursor on the first row only when THAT row is pickable ... its comment says
'the first pickable row'." **Measure** (`probe5-cursor.log`, all four
cells). ONE LINKED ROW FIRST (three candidates): the cursor NOWHERE (no
descendant, no selected option) while two rows are pickable; ArrowDown from
nowhere takes the LINKED row (`aria-disabled`), where Enter is quiet (the
links count 3 before and after); a second ArrowDown reaches the first
pickable row. FIVE LINKED ROWS FIRST (eight candidates): nowhere with three
pickable; six ArrowDowns cross five linked rows; at 390 the list overflows
(352 over 220) and the arrows scroll. **Ruling.** A FRESH ANSWER PARKS THE
CURSOR ON ITS FIRST PICKABLE ROW (`watch(options)`: the first row whose id
is not linked; nowhere while every row is linked): the watcher's own stated
intent, made true. The arrows keep walking every listed row (a linked row is
named and marked "linked", Enter quiet there: WAI-ARIA's disabled option,
focusable and inert). The law rides item 4's requirement (its clause and its
scenario: the parked row seen, at 390 the sixth row the first under the
fold). **Pins 16 to 18.**

## 6. Item 6: the named card's group scope (the save path)

**Finding.** The ledger: "the card's GROUP scope answers 400 at the wire
without a group chosen (the right id, a server-owned rejection)"; the test
batch returned it as the save path's UX. **Measure** (`probe6-scope.log`,
all four cells). THE SAVE FORM: the scope's buttons `personal` (pressed),
`group` and `project`, all three ENABLED, `group` with no reason (`title`
null); "group" clicked takes the press and NO control follows to choose the
owning group (the form holds none); "Save filter": `POST /filters` with
`"scope":"group"` and no `groupId`, the server's 400, the toast "Save
failed: group scope requires groupId (the owning group)", nothing saved. THE
NAMED CARD: the same three buttons; "group" clicked: `PUT /filters/{id}`
with `{"scope":"group"}`, 400, "Filter not updated: ...", the scope
unchanged. THE WIRE IS THE SERVER's (`service.go`'s `FilterScopeGroup` asks
for `groupId`, an RBAC group); THE WEB READS NO GROUP LIST (the only group
routes are `/api/v1/admin/groups/...`): no chooser can be filled today.
**Ruling.** THE `group` OPTION IS DISABLED WITH ITS REASON in `scopeOptions`
(one edit serves the save form and the named card: the house's own pattern
for `project`: "Needs maintainer access to share with the project"): the
reason "Needs an owning group, which this form cannot choose yet";
`personal` and `project` unchanged; an existing group-scoped filter's card
keeps its scope words and can still move to personal or project. The chooser
is a WIRE ADDITION (a groups list the web may read; the server already takes
`groupId`): QUEUED as its own change (`add-filter-group-scope-chooser`). NOT
TAKEN: hiding the option (the house tells, it does not hide); leaving it
with a softer toast (a road that always fails is no road). **Pins 19 to
21.**

## 7. Pins and the mutants that red them

| # | Item | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | 1 | journey (1440 and 390 touch, both themes; the chip's picker at 1440); unit | every grouping option `tabindex="-1"`; none among the panel's tabbables; Tab from the search walks the gallery, the star and the nav and the next closes after the trigger; Shift+Tab closes on the trigger; Tab from the trigger enters the search | an option's `tabindex` dropped (the walk stands on that row) |
| 2 | 1 | journey (page and inline); unit | the filter picker alike: the search and the nav (the saved rows) its stops; Tab closes after the root; inline the walk passes to the dialog's next control | an option's `tabindex` dropped |
| 3 | 1 | unit (guards) | every OTHER row control stays a tab stop (the gallery's rows, the star, the nav; the nav, the saved rows); a row's click still picks (grouping: `apply`; filter: the value step) | the nav made untabbable too (over-reach); the click dropped with the `tabindex` |
| 4 | 1 | journey (guards) | the arrows on the search walk every row; Enter picks the cursor's row; a row's press picks; axe zero over each panel in each state | (tip-green: the model's own guards) |
| 5 | 2 | none | no code moves; the comment names the ruled shape | none owed (section 2) |
| 6 | 3 | journey (a REAL composition through the CDP) and unit (`isComposing` dispatched) | AN IME's ESCAPE LEAVES EVERY PICKER OPEN: its typed text kept, its cursor unmoved, in the grouping, filter, run switcher and defect pickers, and the grouping picker's star form open with its name kept; the milestone picker the model | a local Escape handler restored in any of the five (RED on the tip for each) |
| 7 | 3 | journey (guards) | the first REAL Escape closes each picker on its trigger, the URL unmoved; with a scope typed in the grouping and filter pickers ONE Escape, never two | (tip-green) |
| 8 | 3 | journey (the inline variant, 1440 and 390 touch, both themes) | a DIRTY dialog (the save form's name typed; once the draft drifted, no panel open): the first Escape shows the inline ask naming what is lost, the dialog and its form stay, the name kept, focus on Keep editing; Keep editing keeps all; the Escape again asks again; Discard closes the dialog with its panels, no layer left, focus on the expand verb; a CLEAN dialog's first Escape (the picker open, no draft) closes as today; the dialog reopened shows no stale panel | the `dirty` predicate never true (no ask: red); the predicate blind to the save form's name (red under a typed name); a panel root's Escape ignoring `defaultPrevented` (the form empties under the ask: red); all RED on the tip but the clean close and the reopen (tip-green) |
| 9 | 3 | unit (guards and the new cells) | the stack alone carries Escape in jsdom: the filter picker's standing cell (an Escape on the step's Back button, the bar's input after) green without the local branch; the grouping picker's star form stands an `isComposing` Escape dispatched on its name field; `TorFilter.vue`'s dialog reads `dirty` true under a typed name or a drifted draft and false clean, and a CONSUMED Escape (`defaultPrevented`) dispatched on a panel root closes no in-flow panel | (the standing cell tip-green: the emulation's 175, 145 of 145 in seven files with the star's strike, 460 of 462; the star form RED on the tip, green with the strike; the dialog's two cells RED on the tip) |
| 10 | 4 | journey (1440 and 390 touch, both themes) | the milestone picker's open (lazy and cached): the home row whole inside the list's box (163 and 332 px scrolled; the PAGE's `scrollX` and `scrollY` unmoved) | the settle's scroll dropped; the scroll run before the lazy rows render |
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

## 8. Found on the way, returned; and not taken

RETURNED WITH THE MEASURE: (a) A PANEL-FIRST ESCAPE for the inline panels (a
layer per in-flow panel: the stack's capture listener is window's and first;
no element listener can precede it; `data-tor-esc-self` is a text entry's
opt-in and the save form's focused control is often a button): RETURNED as a
candidate ruling (section 3b; the dirty-ask road is TAKEN there). (b) THE
GROUP-SCOPE CHOOSER (`add-filter-group-scope-chooser`: a wire addition). (c)
THE RUN SWITCHER HAS NO PRESS GUARD: a pointer press on its scope toggle
leaves focus on `run-switcher-scope`, where the arrows are dead until the
quick filter is clicked again (measured): the milestone model's sixth law,
not carried by that host; its own item. (d) A LOCAL ESCAPE BRANCH RESTORED
BEHIND ITS OWN `isComposing` GUARD would survive pin 6: the code review
reads the five handlers against the contract's letter; the scanner arm that
would catch it (L15 reads `window` and `document` listeners alone) is the
scanner's own item. (e) the inline named card opened by no pointer click in
the probe's road: unmeasured (the save form, the picker and the value step
carry the measure). NOT TAKEN: the search as the panel's ONE tabbable (the
gallery and the nav lose their only keyboard road); roving tabindex and a
bare `li[role=option]` (the milestone spec's C2, C3); the milestone block
re-cut for item 4 (its letter stands); deltas for items 2, 3, 5 and 6 (no
law moves: the first batch's precedent); hiding the group scope (section 6).

## 9. Zones, the deltas, the order and the tiers

NINE ZONES. Z1 `web/src/components/filter/TorGroupByPicker.vue` (items 1, 3;
item 2's comment). Z2 `web/src/components/filter/TorFilterPicker.vue` (items
1, 3, 4). Z3 `web/src/components/report/RunSwitcher.vue` (items 3, 4). Z4
`web/src/components/milestones/MilestoneCombobox.vue` (item 4). Z5
`web/src/components/defects/ResultDefectLinks.vue` (items 3, 4, 5; its style
block untouched: the contrast batch's). Z6
`web/src/components/filter/TorFilter.vue` (item 6's `scopeOptions`; item 3's
panel roots and the dialog's `dirty`). Z7 the unit cells:
`web/tests/torGroupByPicker.spec.ts` (the old law's pin re-pinned, the new
cells), `torFilterPicker.spec.ts`, `torFilter.spec.ts` (item 6),
`reportV3RunSwitcher.spec.ts`, `milestoneCombobox.spec.ts`,
`defectsCustomPatterns.spec.ts` (the defect picker's unit home). Z8 the
journey: `web/tests/journey/house-picker-models-2.e2e.ts` (new) and the [P3]
cell of `ds-runs-narrow.e2e.ts` re-pinned to the arrows' road. Z9 the two
delta files. NOT TOUCHED: `ui/TorPopover.vue`, `ui/layers.ts`,
`ui/TorInput.vue` (the engine and the stack: an engine finding returns to
the popover batch), `TorGroupLevels.vue`, `TorFilterValueStep.vue`, every
token and style block, `web/STYLEGUIDE.md` (no line names these keys). DOCS:
the deltas are the doc (rule 5). THE DELTAS, re-derived by a script
(`deltas.py`, its `--check` the proof): design-system MODIFIED "Grouping
levels are one primitive" (two lost spans: `focusable,` in the body and
`(focusable,` with "Tab still reaches the rows and Enter on a focused row
picks it" in the scenario "The listbox's options are the row buttons"; one
scenario added) and ADDED "The cursor's row is seen wherever the cursor
settles" (seven scenarios); web-ui-query-builder MODIFIED "One filter
component, every surface" (two lost words; one scenario). THE WEB SURFACES
(task 10.3's list): the Test runs list, the run page's report head, a
result's Defects tab, the expand dialog.  THE ORDER: the phone batch (its
zones: `ResultDefectLinks.vue`, `TorFilter.vue`, `MilestoneCombobox.vue`,
and its Z8 cells `torFilter.spec.ts`, `torFilterPicker.spec.ts` and a cell
of the `ds-runs-narrow` family, shared with Z7 and Z8 here) and the contrast
batch (`ResultDefectLinks.vue`'s style block: that file's FIRST owner, the
phone batch the SECOND, this change the THIRD) are in flight: this change
LANDS AFTER BOTH and its implementer works on the tip that holds them,
naming any re-pin in a file they touched. THE UI REVIEW's SUBJECTS (the
tiers are the tasks' header; A10, one commit): the Tab walks at 1440 and 390
in both themes (the spec lane's `shots/item1-*-tip-*` the BEFORE, `*-c1-*`
the emulated AFTER), the milestone picker's open (`item4-milestone-tip-*`
and `-emulated-*`), the IME cells, the dirty ask over the save form
(`fix1/shots/fix1-f6-*`), the defect picker's parked row, the disabled group
button in both surfaces.

## 10. Hazards (the implementer's, A4)

(1) jsdom walks no Tab: the unit cells read an option's `tabIndex` and the
engine's reader's count; the Tab walk is the journey's. (2) jsdom lays
nothing out: the settle's scroll is read as the stubbed `scrollIntoView`'s
call (the milestone spec's house stub), once per settle and after the row
renders. (3) The scroll NEVER hangs on a watcher over the cursor's state
(the hover writes it): on the settle's watcher (after the early return) and
the arrows' `move`. (4) The milestone picker's first open: the scroll runs
when the lazy answer LANDS (the `listed` watcher), never in the open's
watcher. (5) The landing's own focus calls (`panelEl.focus()`, the field's)
scroll the PAGE, not the list: the journey reads the list's `scrollTop` a
tick after the landing. (6) `scrollIntoView({ block: 'nearest' })` climbs
every scrollable ancestor on BOTH axes (`inline` is `nearest` by default
too): the journey reads the PAGE's `scrollX` and `scrollY` beside the list's
`scrollTop` in pin 10 (a guard the implementer adds; unmeasured here; at 390
on the tip the milestone panel stands 32 px past the right edge, the phone
batch's item 5 measure, whose `shift-into-view` lands first). (7) The
journey's IME cell needs the CDP (`Input.imeSetComposition`, then
`keyboard.press`): Playwright 1.64 carries no `keyboard.imeSetComposition`;
the browser's own keydown reports `isComposing` true (measured); Chromium
alone. (8) The Enter cells write on the journey's own world and reset
through the API: the defect picker's Enter attaches (never on a linked row).
(9) Every read settles past Vue's flush and the exit fade; counts are facts
read before a cell acts. (10) The re-pins name their old law in their
comment (the Tab road to a row; "a Tab stop (focusable)"). (11) A typed
scope's text survives the strike (the `watch(search)` keeps it). (12) The
dialog's `dirty` compares the draft with the applied filter NORMALIZED
(`namedDrifted`'s road: whitespace alone is no drift) and reads the nested
bar's typed values through its parent. (13) Item 6's reason is UI copy:
sentence case, no em-dash.
