# Design — fix-house-picker-models-2

Basis: the master's brief of 2026-12-10 ("THE BATCH: fix-house-picker-models-2
(KEYBOARD MODELS of the house pickers ...)"), THE FOURTH UNDER THE OWNER's
SPEED-UP (the words verbatim in the proposal), against the tip `7afb24da`.
THE RECORDS: the milestone picker's archived change
(`2026-12-10-fix-milestone-picker-keyboard-model`: its design 3 the model
carried, its 3.4 the ArrowUp split, its 6 the kin hosts' Tab-stop rows, its
spec review's R4 with the counts); the clipped card's archived design 6a (the
dead first-Escape law) and the ledger's O-1; the milestone code review's
candidate ruling (the settle scroll); the entity id change's design 6 (the
unparked cursor); the test mechanics batch's design 9 (the group scope).
THE CODE: `TorGroupByPicker.vue` (`onSearchKeydown`: the local Escape with
its scope branch, both arrows from nowhere to `listed[0]`, the scroll under
the arrows; `settle`; the template's two option buttons: the none row and
the field rows' one, no `tabindex`), `TorFilterPicker.vue` (`onSearchKeydown`
alike; one option button; `watch(flatRows)`), `RunSwitcher.vue`
(`onFilterKey`: two local Escape branches; `settleCursor` and
`watch(visible)`; `scrollActive` under `move` alone), `MilestoneCombobox.vue`
(`settleCursor`, `watch(listed)`, `scrollRowIntoView` under `moveCursor`
alone), `ResultDefectLinks.vue` (`onFilterKey`: two local Escape branches;
`watch(options)`: the cursor parked on row 0 when THAT row is pickable, else
nowhere), `TorFilter.vue` (`scopeOptions`: `group` enabled, no reason; the
panel roots' `@keydown.esc="closePopovers()"`), read only: `ui/TorPopover.vue`
(`tabbablesIn`, K3 to K5), `ui/layers.ts` (`onEsc`: the capture-phase
listener; `escHeldByEntry`; the IME's guard). THE LAWS: design-system "The
popover keyboard contract" (Escape is the stack's, "never a local Escape
handler"; Tab from the last tabbable closes after the trigger), "Grouping
levels are one primitive", "The milestone picker's panel is a dialog over its
list" (the model carried); web-ui-query-builder "One filter component, every
surface" (the inline variant "riding the dialog's own layer, the engine
unmounted"); web-ui-reports "Run context in nav" (the cursor belongs to a
testrun); web/STYLEGUIDE.md "Esc in a text field" (the opt-in
`data-tor-esc-self`); the WAI-ARIA combobox pattern (the field the stop, the
list none; ArrowUp from nowhere the last; the active descendant must be
visible).

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/pkm-spec`, branch
`pkm-spec`. ONE TREE built by the web recipe's own steps by hand (no install;
under the compile slot): the tip, served on 127.0.0.1:8983 with a fresh sqlite
database and its own fs store, the demo seed and the journey extras, and the
probe's own world through the public API (twelve milestones so the milestone
picker's list overflows its 264 px box, the probe run assigned the
last-listed; nine defects under two words, linked so a search answers the
linked rows first; one saved filter). THE BROWSER: Playwright 1.64.1's
Chromium (HeadlessChrome), axe-core 4.14.1; Chromium is the only engine
installed here; a REAL composition through the CDP
(`Input.imeSetComposition`). THE CANDIDATES emulated in the page (no product
file edited): the options `tabindex="-1"`; a scroll on the descendant's
change; and once in the clone's unit tier, restored at once. Probes, logs
and 61 shots under `~/.tmp-ci/pkm-spec-logs/` (the shots in `shots/`); the
server stopped by its recorded pid (exe and cwd read). Four cells throughout:
1440 with a fine pointer and 390 with touch, the light and the dark theme.

## 0. The batch under A16, and the emulation

Six items, ONE class (the keyboard models of the search-first pickers), one
lane over one zone map, one code review, one UI review (interactions and
pixels move). Each item keeps its own pins and mutants (section 7). THE
EMULATION: with items 1, 3 and 5 applied to the clone's four files (the
`tabindex`, the four components' local Escape branches struck, the park) and restored at
once, 460 of 462 standing unit cells in twelve files stay green
(`unit-emu-batch.log`); the one red is the OLD LAW's OWN PIN
(`torGroupByPicker.spec.ts`: "a Tab stop (focusable): expected -1 to be +0"),
re-pinned by Z7; one standing journey cell Tabbed onto a row
(`ds-runs-narrow.e2e.ts`, [P3]: "Tab reaches the option row"), re-pinned by
Z8 to the arrows' road.

## 1. Item 1: the grouping and filter pickers' rows are tab stops

**Finding.** The milestone picker's spec review, R4: "grouping 4 of 10,
filter 11 of 17 tabbables are option buttons"; returned by its design 6 and
7a. **Measure** (`probe1-*.log`, all four cells identical). THE GROUPING
PICKER (the add-level picker on Test runs): 10 tabbables, 4 option buttons;
from the search 9 stops inside (the gallery's row, the nav's four, the four
options), Tab 10 closes the panel on the first tabbable after the trigger
and the next rests further on; under a search ("e") 24 options, 29
tabbables; a chip's picker: 9 and 4. ON AN OPTION (Tabbed to): three arrows
dead (the selected option [0] before and after), two letters dead (the
search value unmoved), Enter fires the row's click (the none row: the panel
closes; a field row: `group_by=verdict` applied). THE FILTER PICKER (by
Enter on the add verb): 17 tabbables, 11 option buttons; from the search 16
stops inside, Tab 17 closes it; from the add verb three bar controls first;
on an option Enter opens that row's value step. INLINE (the expand dialog):
the same shape, the walk running on into the dialog. Shift+Tab from the
search closes on the trigger (the bar's input for the filter picker). axe:
zero violations over each panel, before and emulated (at 390 the filter
picker's `color-contrast` reads 16 incomplete nodes on the tip, on the rows
its scroller clips). THE MODEL, EMULATED (`tabindex="-1"` on the options): the grouping
picker's walk 6 stops (a Recent row, the gallery's, the nav's four), Tab 7
closes; the filter picker's 5 (the nav's), Tab 6 closes; axe zero.
**Ruling.** THE MILESTONE PICKER's MODEL IS CARRIED, IN ITS LETTER: each
option stays its row button with its role, its id, its `aria-selected`, its
inset ring and its click, and takes `tabindex="-1"` (two template spots in
the grouping picker: the none row and the field rows' one; one in the filter picker). The search stays the combobox
naming its cursor. THE FIELD IS NOT THE PANEL's ONE TABBABLE HERE, as the
milestone letter has it: the gallery's rows, the star and the nav (the
grouping picker), the nav's and the saved rows (the filter picker) are real
controls with no other keyboard road (the gallery none; the nav PageDown and
PageUp, a group switch that is also its click), so they stay tab stops and
the contract's K3 closes at the LAST of them, after the trigger, as it does
today. The list carries no `tabindex` (under the contract its scroller is
never reached: K3 closes at the last nav row first). A row's press keeps its
click: a `tabindex="-1"` button still takes a pointer press (measured on the
milestone model: "a `tabindex=\"-1\"` button still clicks"). **Pins 1 to 4.**

## 2. Item 2: the grouping picker's ArrowUp from nowhere

**Finding.** The milestone spec's design 3.4: "the grouping picker takes both
arrows from nowhere to its first row: a house split this picker does not
follow". **Measure** (`probe2.log`, all four cells). THE GROUPING PICKER:
its cursor rests nowhere only under a search that matches nothing, and there
the listbox stands with ONE option, the none row: ArrowUp and ArrowDown both
rest the cursor on it (first and last are that one row). THE FILTER PICKER:
nowhere in the Saved pane and under "zzzz", no listbox, no row: both arrows
quiet, the panel open. THE RUN SWITCHER: "zzzzqq", no row: both quiet. THE
MILESTONE PICKER: the one host where nowhere coexists with listed rows (an
unassigned run: twelve options, none selected): ArrowUp takes the LAST,
ArrowDown the FIRST. **Ruling.** THE HOUSE's ONE SHAPE IS THE WAI-ARIA
COMBOBOX's: ArrowUp from nowhere takes the last listed row, ArrowDown the
first: the run switcher's line, the milestone picker's model, and the defect
picker's line already read so. The grouping and the filter pickers MEET it
on the page at every nowhere their settle can reach; their `at < 0 ? listed[0]`
is the same row as the last in every such state. NO LINE MOVES: an edit whose
difference no reachable state shows has no red oracle, and a mutant no cell
can kill is no pin (A9). A COMMENT FOLD at each picker's arrows (A8's class,
riding item 1's edit of the same handler) names the ruled shape and why the
line stands. The design-system sentence "an arrow from nowhere SHALL rest
the cursor on the list's first row" stands true (the one row). If the review
counts the one-line alignment worth an unkillable edit, the fold is struck
and the line moved: the review's call, named here. **No pin owed.**

## 3. Item 3: the first-Escape law, and the inline save form's Escape

**Finding.** The clipped card's design 6a: "THE PICKER's FIRST-ESCAPE LAW IS
DEAD: `TorFilterPicker`'s `onSearchKeydown` clears a typed group scope on the
first Escape and closes on the second, but the stack's capture-phase listener
closes the layer first"; the ledger's O-1: "Escape in the inline save form
closes the whole expand dialog (the inline panels push no layer)".
**Measure** (`probe3*.log`). THE PAGE MOUNT: with "label." typed in the
grouping picker, ONE Escape closes it on the trigger: the two-step law is
dead; the filter picker alike. THE IME's ESCAPE IS NOT DEAD THERE: with a
composition active (the CDP's `Input.imeSetComposition("ka")`; the browser's
own keydown `Escape composing=true keyCode=27`) the grouping picker, the
filter picker, the run switcher and the defect picker (`probe3b`, both
sizes) CLOSE (focus on their triggers); the
milestone picker (no local handler: the model) stays open. In the dispatched
form (`isComposing: true` on the search): the grouping picker with a scope
typed stays open but its typed text is CLEARED (the scope branch), under a
plain search it closes; the filter picker, the run switcher and the defect
picker close. The
stack leaves that key to the IME by its own guard ("AN IME's ESC IS THE
IME's", `layers.ts`, pinned in `layers.spec.ts`); the four components' local
handlers
have no such guard. THE INLINE VARIANT (all four cells): the first Escape in
the inline picker ("label." typed), in the save form (a name typed) and on
the value step closes the WHOLE EXPAND DIALOG: no layer left, focus on the
expand verb, the panel gone; reopened, the dialog shows no panel, the typed
name is reset and the unsaved draft is gone (the bar reads "Add filter
condition" alone). **Ruling.** (a) ESCAPE IS THE ENGINE's ALONE: the local
Escape branches of the four components are struck (`TorGroupByPicker.onSearchKeydown`,
`TorFilterPicker.onSearchKeydown`, `RunSwitcher.onFilterKey`'s two,
`ResultDefectLinks.onFilterKey`'s two): the popover contract's "never a
local Escape handler" made true, the IME's Escape left to the IME in every
picker, the first real Escape closing as today. The emulation proves the
standing cells green without them (175 cells in five files with the two
pickers' branches struck alone; 460 of 462 in twelve with the batch's edits). `TorFilter.vue`'s panel roots keep
`@keydown.esc="closePopovers()"`: on a page surface the engine's report
clears the content and the wrapper's ask is idempotent; INLINE it is the one
hand that clears the in-flow panel once the stack has closed the dialog
around it (the nested bar's `popKind` would else show a stale panel at the
dialog's next open). (b) THE INLINE VARIANT STAYS: its panels ride the
dialog's layer by the landed law; O-1 is that law's own consequence, recorded
here (every panel of the dialog, the dialog's own fields alike: one Escape
closes the dialog with its draft). A PANEL-FIRST ESCAPE there needs each
inline panel to be a LAYER of its own (the stack's capture listener is
window's and first; no element listener can precede it; `data-tor-esc-self`
is a text entry's opt-in and the save form's focused control is often a
button): RETURNED as a candidate ruling with the measure (section 8).
**Pins 6 to 9.**

## 4. Item 4: the settle scroll

**Finding.** The milestone picker's code review: "THE RULING ON THE HOME ROW
UNDER THE FOLD: RIGHT AS BUILT ... QUEUED AS A CANDIDATE RULING (not a fix
round): a scroll on the settle would be a deliberate improvement over the
house shape, to be recorded as such." **Measure** (`probe4-*.log`, all four
cells alike). THE MILESTONE PICKER: at each open (the lazy first and the
cached second) the cursor on the home row, index 12 of 13, the list at scroll
top 0: the row 163 px (1440, 31 px rows) and 332 px (390, 44 px rows) below
the list's bottom edge; ArrowDown wraps to the top, ArrowUp back scrolls
163/332. THE RUN SWITCHER: at open in its ref scope one row; the scope
widened to every testrun (21 rows): the cursor on the current testrun, index
20 of 21, 900 px and 644 px under the fold; a search typed and cleared: the
remembered testrun at index 9, 262 px and 138 px under. THE FILTER PICKER at
390 (the Status list overflows: 525 over 420): "s" typed, nine ArrowDowns,
cleared: the cursor on the FIRST row while the list kept 105 px of scroll:
74 px ABOVE the top edge (at 1440 the list fits: seen). THE GROUPING PICKER
at 390: "label." typed, fifteen ArrowDowns, "t" narrowing to thirteen
options: the cursor on the third match, the list keeping its clamped scroll:
29 px above the edge (the other letters narrow the list to fit, or keep the
walked row in view). THE EMULATED SHAPE (a MutationObserver scrolling the
descendant's row into view): every cell's row whole inside the box. **Ruling.
THE HOUSE GAINS THE SCROLL ON THE SETTLE:** wherever the cursor comes to
rest by the picker's own hand (the open's home, every settle of the listed
rows, the arrows) its row is scrolled into view; the HOVER NEVER SCROLLS
(the row the pointer rests on is seen by construction, and a hover scroll
jumps the row out from under the pointer). THE WHY: the search names its
cursor through `aria-activedescendant`, and the WAI pattern's own condition
on that name is a visible row; a reader is told a row the list does not
show, Enter commits it, and the first arrow jumps the list from an unseen
place. THE LAW: ONE ADDED REQUIREMENT in design-system ("The cursor's row is
seen wherever the cursor settles"), binding the five hosts; the milestone
picker's block is not re-cut (its arrows' clause stands: the arrows keep
their scroll); the run switcher's, the grouping picker's, the filter
picker's and the defect picker's laws are silent on the scroll and are not
re-cut (the first batch's precedent: the one delta is the item that moves
law, and this is it). THE HAND: the scroll hangs on the SETTLE's watcher
(the rows' change) and on the arrows' `move`, never on a watcher over the
cursor's state (the hover writes that state in all five hosts). In the run
switcher and the milestone picker `settleCursor` RETURNS EARLY when the
cursor's row is still listed (the toggle's and the cached open's case), so
the scroll runs in the `watch` after the call, whatever it returned. In the
defect picker it runs after the park (item 5). **Pins 10 to 15.**

## 5. Item 5: the defect picker's cursor not parked when the first row is linked

**Finding.** The entity id change's design 6: "a fresh answer parks the
cursor on the first row only when THAT row is pickable ... its comment says
'the first pickable row'." **Measure** (`probe5-cursor.log`, all four cells).
ONE LINKED ROW FIRST (three candidates): the cursor NOWHERE (no descendant,
no selected option) while two rows are pickable; ArrowDown from nowhere
takes the LINKED row (`aria-disabled`), where Enter is quiet (the links
count 3 before and after); a second ArrowDown reaches the first pickable
row. FIVE LINKED ROWS FIRST (eight candidates): nowhere with three pickable;
six ArrowDowns cross five linked rows; at 390 the list overflows (352 over
220) and the arrows scroll. **Ruling.** A FRESH ANSWER PARKS THE CURSOR ON
ITS FIRST PICKABLE ROW (`watch(options)`: the first row whose id is not
linked; nowhere while every row is linked): the watcher's own stated intent,
made true. The arrows keep walking every listed row (a linked row is named
and marked "linked", Enter quiet there: WAI-ARIA's disabled option, focusable
and inert); Home still reaches the first row. The law rides item 4's
requirement (its clause and its scenario: the parked row seen, at 390 the
sixth row the first under the fold). **Pins 16 to 18.**

## 6. Item 6: the named card's group scope (the save path)

**Finding.** The ledger: "the card's GROUP scope answers 400 at the wire
without a group chosen (the right id, a server-owned rejection)"; the test
batch returned it as the save path's UX. **Measure** (`probe6-scope.log`,
all four cells). THE SAVE FORM: the scope's three buttons `personal`
(pressed), `group` and `project`, all three ENABLED, no reason (`title`
null); "group" clicked takes the press and NO control follows to choose the
owning group (the form holds none); "Save filter": `POST /filters` with
`"scope":"group"` and no `groupId`, the server answers 400, the toast "Save
failed: group scope requires groupId (the owning group)", the panel stays,
nothing saved. THE NAMED CARD: the same three buttons; "group" clicked:
`PUT /filters/{id}` with `{"scope":"group"}`, 400, "Filter not updated: ...",
the scope unchanged. THE WIRE IS THE SERVER's (`service.go`'s
`FilterScopeGroup` asks for `groupId`, an RBAC group): right. THE WEB READS
NO GROUP LIST (grep: the only group routes are `/api/v1/admin/groups/...`;
no client lists them), so no chooser can be filled today. **Ruling.** THE
`group` OPTION IS DISABLED WITH ITS REASON in `scopeOptions` (one edit serves
the save form and the named card: the house's own pattern for `project`:
"Needs maintainer access to share with the project"): the reason "Needs an
owning group, which this form cannot choose yet"; `personal` and `project`
unchanged; an existing group-scoped filter's card keeps its scope words and
can still move to personal or project. The chooser is a WIRE ADDITION (a
groups list the web may read; the server already takes `groupId`): QUEUED as
its own change (`add-filter-group-scope-chooser`). NOT TAKEN: hiding the
option (a scope the reader never hears of; the house tells, it does not
hide); leaving it and softening the toast (a road that always fails is no
road). **Pins 19 to 21.**

## 7. Pins and the mutants that red them

| # | Item | Tier | The pin | Red (the mutant) |
|---|---|---|---|---|
| 1 | 1 | journey (1440 and 390 touch, both themes; the chip's picker at 1440); unit | every grouping option `tabindex="-1"`; none among the panel's tabbables; Tab from the search walks the gallery, the star and the nav and the next closes after the trigger; Shift+Tab closes on the trigger; Tab from the trigger enters the search | an option's `tabindex` dropped (the walk stands on that row) |
| 2 | 1 | journey (page and inline); unit | the filter picker alike: the search and the nav (the saved rows) its stops; Tab closes after the root; inline the walk passes to the dialog's next control | an option's `tabindex` dropped |
| 3 | 1 | unit (guards) | every OTHER row control stays a tab stop (the gallery's rows, the star, the nav; the nav, the saved rows); a row's click still picks (grouping: `apply`; filter: the value step) | the nav made untabbable too (over-reach); the click dropped with the `tabindex` |
| 4 | 1 | journey (guards) | the arrows on the search walk every row; Enter picks the cursor's row; a row's press picks; axe zero over each panel in each state | (tip-green: the model's own guards) |
| 5 | 2 | none | no code moves; the comment names the ruled shape | none owed (section 2) |
| 6 | 3 | journey (a REAL composition through the CDP) and unit (`isComposing` dispatched) | AN IME's ESCAPE LEAVES EVERY PICKER OPEN: its typed text kept, its cursor unmoved, in the grouping, filter, run switcher and defect pickers; the milestone picker the model | a local Escape branch restored in any of the four (RED on the tip for each) |
| 7 | 3 | journey (guards) | the first REAL Escape closes each picker on its trigger, the URL unmoved; with a scope typed in the grouping and filter pickers ONE Escape, never two | (tip-green) |
| 8 | 3 | journey (the inline variant; recorded guards) | the first Escape in the inline picker, the save form and the value step closes the dialog with its panel and its draft, no layer left; the dialog reopened shows no stale panel | (tip-green: the landed law's consequence, recorded) |
| 9 | 3 | unit (guards) | the stack alone carries Escape in jsdom: the filter picker's standing cell (an Escape on the step's Back button, the bar's input after) green without the local branch | (tip-green: the emulation's 175 and 460 of 462) |
| 10 | 4 | journey (1440 and 390 touch, both themes) | the milestone picker's open (lazy and cached): the home row whole inside the list's box (163 and 332 px scrolled) | the settle's scroll dropped; the scroll run before the lazy rows render |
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

RETURNED WITH THE MEASURE: (a) THE INLINE PANELS' OWN ESCAPE (a layer per
in-flow panel: the stack's owner's, or the filter bar's own change; section
3b). (b) THE GROUP-SCOPE CHOOSER (`add-filter-group-scope-chooser`: a wire
addition). (c) THE RUN SWITCHER HAS NO PRESS GUARD: a pointer press on its
scope toggle leaves focus on `run-switcher-scope`, where the arrows are dead
until the quick filter is clicked again (measured: ArrowUp there moved
nothing; the filter focused again, ArrowUp scrolled 842 px): the milestone
model's sixth law, not carried by that host; its own item. (d) A LOCAL
ESCAPE BRANCH RESTORED BEHIND ITS OWN `isComposing` GUARD would survive pin
6: the code review reads the four handlers against the contract's letter;
the scanner arm that would catch it (L15 reads `window` and `document`
listeners alone) is the scanner's own item. (e) THE INLINE NAMED CARD did
not open by its token's pointer click in the probe's road at any cell: not
measured; the save form, the picker and the value step carry O-1's measure.
NOT TAKEN: the search as the panel's ONE tabbable (the gallery and the nav
lose their only keyboard road); roving tabindex (a stop inside the list,
the letters dead on the row: the milestone spec's C2); a bare `li[role=option]`
(the landed shape rewritten: its C3); the milestone block re-cut for item 4
(its letter stands); deltas for items 2, 3, 5's park alone and 6 (no law
moves: the first batch's precedent); hiding the group scope (section 6).

## 9. Zones, the deltas, the order and the tiers

NINE ZONES. Z1 `web/src/components/filter/TorGroupByPicker.vue` (items 1,
3; item 2's comment). Z2 `web/src/components/filter/TorFilterPicker.vue`
(items 1, 3, 4). Z3 `web/src/components/report/RunSwitcher.vue` (items 3,
4). Z4 `web/src/components/milestones/MilestoneCombobox.vue` (item 4).
Z5 `web/src/components/defects/ResultDefectLinks.vue` (items 3, 4, 5; its
style block untouched: the contrast batch's). Z6
`web/src/components/filter/TorFilter.vue` (`scopeOptions` alone; item 6).
Z7 the unit cells: `web/tests/torGroupByPicker.spec.ts` (the old law's pin
re-pinned, the new cells), `torFilterPicker.spec.ts`, `torFilter.spec.ts`
(item 6), `reportV3RunSwitcher.spec.ts`, `milestoneCombobox.spec.ts`,
`defectsCustomPatterns.spec.ts` (the defect picker's unit home). Z8 the
journey: `web/tests/journey/house-picker-models-2.e2e.ts` (new) and the [P3]
cell of `ds-runs-narrow.e2e.ts` re-pinned to the arrows' road. Z9 the two
delta files. NOT TOUCHED: `ui/TorPopover.vue`, `ui/layers.ts`,
`ui/TorInput.vue` (the engine and the stack: an engine finding returns to
the popover batch), `TorGroupLevels.vue`, `TorFilterValueStep.vue`, every
token and style block, `web/STYLEGUIDE.md` (no line names these keys).
DOCS: the deltas are the doc (rule 5). THE DELTAS, re-derived by a script
(`deltas.py`, its `--check` the proof): design-system MODIFIED "Grouping
levels are one primitive" (one lost word, `focusable,`; one scenario) and
ADDED "The cursor's row is seen wherever the cursor settles" (seven
scenarios); web-ui-query-builder MODIFIED "One filter component, every
surface" (two lost words; one scenario). WEB SURFACES for the landing's
gates: the Test runs list (the filter bar, the grouping control), the run
page's report head (the run switcher, the milestone picker, a result's
Defects tab), the expand dialog. THE ORDER: the phone batch (its zones:
`ResultDefectLinks.vue`, `TorFilter.vue`, `MilestoneCombobox.vue`) and
the contrast batch (`ResultDefectLinks.vue`'s style block) are in flight:
this change LANDS AFTER BOTH and its implementer works on the tip that holds
them, naming any re-pin in a file they touched. THE TIERS (A19): the spec's
round 1 on GLM-5.4, round 2 on GLM-5.3; the code review on GLM-5.4
(PRE-REVIEW for the sonnet tier: product code, components' keyboard models),
by mutation (A9), in parallel with the UI review on GLM-5.3 (PRE-REVIEW for
the opus tier; A10) on one commit: the Tab walks at 1440 and 390 in both
themes (the spec lane's `shots/item1-*-tip-*` the BEFORE, `*-c1-*` the
emulated AFTER), the milestone picker's open (`item4-milestone-tip-*` and
`-emulated-*`), the IME cells, the defect picker's parked row, the disabled
group button in both surfaces.

## 10. Hazards (the implementer's, A4)

(1) jsdom walks no Tab: the unit cells read an option's `tabIndex` and the
engine's reader's count; the Tab walk is the journey's. (2) jsdom lays
nothing out: the settle's scroll is read as the stubbed `scrollIntoView`'s
call (the milestone spec's house stub), once per settle and after the row
renders. (3) The scroll NEVER hangs on a watcher over the cursor's state (the
hover writes it): on the settle's watcher (after the early return) and the
arrows' `move`. (4) The milestone picker's first open: the scroll runs when
the lazy answer LANDS (the `listed` watcher), never in the open's watcher.
(5) The landing's own focus calls (`panelEl.focus()`, the field's) scroll
the PAGE, not the list: the journey reads the list's `scrollTop` a tick after
the landing. (6) `scrollIntoView({ block: 'nearest' })` climbs every
scrollable ancestor: the journey reads the PAGE's `scrollY` beside the
list's `scrollTop` in pin 10 (a guard the implementer adds; unmeasured
here). (7) The journey's
IME cell needs the CDP (`Input.imeSetComposition`, then `keyboard.press`):
Playwright 1.64 carries no `keyboard.imeSetComposition`; the browser's own
keydown reports `isComposing` true (measured); Chromium alone. (8) The Enter
cells write on the journey's own world (its run, its defects, its filter) and
reset through the API: the defect picker's Enter attaches (never on a linked
row). (9) Every read settles past Vue's flush and the exit fade; the counts
are facts read before a cell acts (the registry rows' counts, the list's
overflow). (10) The re-pins name their old law in the comment (the Tab road
to a row; "a Tab stop (focusable)"). (11) The search text of a typed scope
survives the strike (the `watch(search)` keeps the scope; only the Escape
branch goes). (12) Item 6's reason is UI copy: sentence case, no em-dash.
