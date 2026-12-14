# Design: fix-pickers-combobox-laws

Basis: the master's brief of 2026-12-09 (THE FINDINGS 1 and 2, quoted in
the proposal) and its two findings of the same day, A (the grouping picker's
Enter after a matching search applies "No grouping": taken in if it is the
same law, else named) and B (the pickers' clamp keeps an index across a
search: the run switcher's class, "the cursor belongs to a row, kept while
listed, else the first match"), against HEAD `35ea837f`. THE RECORD: the
archived `fix-filter-picker-empty-listbox` proposal's Deferred (the value
step lands focus nowhere; the pickers name no active descendant;
`aria-selected` on the cursor; the no-match announcement);
`fix-switcher-cursor-after-filter`'s design 5, (a) and (b), which hands
both pickers' findings to this spec. THE CODE: `TorFilterPicker.vue`
(`sections`, `flatRows`, `activeIdx` and its `watch(flatRows)` clamp,
`selectNav`, `openField`, `backToFields`, `onSearchKeydown`, the bindings);
`TorFilterValueStep.vue` (the Back button, the operator select, the value
search, `addFree`); `TorFilter.vue` (`openPicker`, `closePopovers`,
`returnFocusFromPanel`, the wrapper's `@keydown.esc`), `TorPopover.vue` (K2
to K6) and `layers.ts` (`onEsc`, `popInternal`, `announce`) by reading.
THE LAWS: web-ui-query-builder "One filter component, every surface";
design-system "The popover keyboard contract"; web-ui-reports "Run context
in nav" as the cursor spec MODIFIES it; the WAI-ARIA combobox pattern (the
listbox popup: the field names the focused option by
`aria-activedescendant`); WCAG 2.4.3 (Focus Order) and 2.5.3 (Label in
Name).

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/pcl-spec`, branch
`pcl-spec`: at `61ab2df5`, then at `35ea837f` when the tip moved (between
the two only the engine file, its chapter, its unit cells and a journey
file changed: this change's zones, the host and the block byte-identical;
every fact below was read on BOTH trees and is the same). The web built BY
HAND (the worktree's `node_modules` symlinked, no install; the buildstamp,
`vue-tsc -b`, `vite build`, the embed bridge, the Go binary at four
workers; the compile slot around the whole; the devtool's and just's web
build forbidden by the brief). `serve --insecure` on 127.0.0.1:8929, a
fresh sqlite database and its own fs store, the demo seed through the
public API and two saved filters ("pcl short", "pcl long expression"), so
the Saved pane shows at open. THE BROWSER: Playwright 1.64.1's Chromium
156.0.8078.4 (HeadlessChrome), the only engine installed; axe-core 4.14.1;
the tree through the protocol's `Accessibility.queryAXTree`. THE
CANDIDATES were emulated in the page on the built tip, no product file
edited (focus moved by script to each landing; the attribute set by a page
listener after each key; the live region's node replaced as `announce`
does). Probes, logs and shots: `~/.tmp-ci/pcl-probe/*.mjs`,
`~/.tmp-ci/pcl-logs/tip2-*.log`, `~/.tmp-ci/pcl-shots/{tip2,candidates2}/`.
No screen reader is installed: what a reader UTTERS is not measured; the
tree and the region are.

## 1. The facts, measured on the tip

Four cells (the light and the dark theme at 1440 with a fine pointer and at
390 with touch) on Test runs, every line alike in all four; two extra cells
at 1440 dark (the run view's results filter, the expand dialog's inline
picker). The page: `/projects/demo/testruns`; the picker opened by KEYBOARD
(the add action focused, Enter).

| The key or path | On the tip (`35ea837f`) |
|---|---|
| Open | the Saved pane; focus on the search; `expanded=false`, no active descendant; `#tor-live` empty |
| PageDown (a group's list, 11 rows) | focus kept; `expanded=true`, `controls=tfp-list`; `aria-selected` on `tfp-row-0`; no active descendant; live empty |
| ArrowDown twice | `aria-selected` on `tfp-row-2`; in the tree ONLY the two options' `selected` flags flip, the combobox unchanged; live empty |
| A hover over a fourth row (fine) | `aria-selected` moves to the hovered row; focus kept |
| A search matching nothing | the note in a plain list, `expanded=false`, nothing selected; the note is seen, NOT spoken (live empty) |
| Enter on the cursor's row; a click on a row | THE VALUE STEP, FOCUS ON THE BODY, the card open (K6: a move to nothing closes nothing) |
| Tab from the body | the Back button ("Back to the field list"), the house ring; again: the operator select; the walk reaches "Add filter" and Enter commits (`verdict= failed`), the input focused |
| Shift+Tab from the body | `ci-nightly#1` (1440), the bottom bar's More (390): the page BEHIND the card, THE CARD STILL OPEN |
| Escape, focus on the body | the card closes; FOCUS ON THE BODY; the editing overlay collapsed |
| Escape, focus inside the step | the card closes whole (no step back); the input; the overlay open |
| Back (pointer) | the field list; the search focused; the cursor kept |
| The commit by pointer, by keyboard, with No value; a saved row's click | the card closes; the input; the overlay open (`verdict= failed`, `verdict= no value`, the named token) |
| Tab from the search at open | the four nav rows, the two saved rows, then out by K3 (the card closed) onto the grouping add trigger |
| The run view's results filter | open: the search; Enter: the body; Escape: the body, the overlay collapsed |
| The inline picker (the expand dialog) | open by key: the search; Enter: the body; Escape, from the body or a control: THE DIALOG closes, focus on the expand action |

THE TREE. The search is `combobox "Search all fields…"` (its placeholder;
no `aria-label`), `hasPopup=listbox`, `autocomplete=list`, `expanded`,
`controls` only while the listbox exists; no `activeDescendant` property in
any state. The value step under `dialog "Add filter condition"`: `button
"Back to the field list"` (the key a separate text node, NOT in its name),
"FILTER CONDITIONS", `generic "Filter conditions"` (the operator select),
"equals one value", `textbox "Search values…"`, a `list` of checkboxes,
`switch "{ } No value"`, `button "Add filter"` (disabled until a value).
With `aria-activedescendant` set by script the combobox carries
`activedescendant`, an idref to the option. axe on the step reads
`label-content-name-mismatch` SERIOUS on the Back button (its visible text,
the key, is not in its name) and `aria-prohibited-attr` on the operator
select's wrapper (design 6 (c)).

THE CURSOR (finding B). The cursor at the third row ("known fails"): "fail"
(three rows), "e" (sixteen), "a" (thirteen) typed: the cursor stays on the
THIRD row ("new fails", "passed", "new fails") and Enter opens it. From the
first row the common road holds (type, Enter: the first match).

## 2. The cause: a landing unmounted, a cursor unnamed, a position kept

THE LANDING. The search is `v-if="!stepField"`: Enter sets `stepField`, the
element that held focus leaves the document and the platform moves focus to
the body; `TorFilterValueStep.vue` mounts nothing that takes it. From the
body no keydown reaches the card's wrapper (`TorFilter.vue`'s
`@keydown.esc`): Escape is the stack's capture listener's alone; it closes
the layer, `popInternal` calls `opener.focus()` on the root (a container
that takes no focus), the component's `returnFocusFromPanel` sees no focus
that was in the panel and returns nothing, and the collapse law reads the
body as "focus left the bar". Shift+Tab: the platform's focus navigation
starting point sits where the search was, and backward it leaves the layer
container (after `#app` in the document) for the page's last tabbable; K6
listens on the panel and the trigger, and the move came from neither. Tab
forward lands inside by that starting point alone (measured in this engine
alone). The unit cell "Enter ... opens that row's value step" reads the
step's presence, never the landing; the archived UI review saw it and
carried it.

THE UNNAMED CURSOR. No binding: `RunSwitcher.vue` and `ResultDefectLinks.vue`
bind `:aria-activedescendant="activeId"` and both headers cite "the WAI-ARIA
editable-combobox shape TorFilter uses", a claim the pickers do not keep.
With the cursor's row marked only inside the list, a reader at the field
hears no arrow. THE SILENCE: the picker never calls `announce`. THE
POSITION: `activeIdx` is an index and `watch(flatRows)` clamps it to the new
length: in range it is KEPT (another row beneath it); out of range it falls
to the LAST row (the clamp's arm), to the first only when the cursor started
there. The run switcher's N3, the same shape.

## 3. The ruling: four laws, the filter picker's

TAKEN: THE SEARCH NAMES ITS CURSOR; THE CURSOR BELONGS TO A ROW; THE VALUE
STEP LANDS FOCUS AND SPEAKS ITS FIELD; THE PICKER SPEAKS TWO MORE STATES.
All in the filter picker's zone; the engine, the host and the other
pickers do not move.

### 3.1 The search names its cursor

The search carries `aria-activedescendant` with the id of the cursor's row
exactly while the cursor rests on a row, and no attribute while it rests
nowhere (the Saved pane, a search that matches nothing). MEASURED, both
themes at 1440: with it on the cursor's option the panel reads ZERO
violations and ZERO incomplete; absent with no row, zero; LEFT DANGLING with
no row, `aria-valid-attr-value` CRITICAL x1 in all four cells (the law's
second half is not optional). The 390 cells read the archived record's
`color-contrast` incomplete alone (x16 with the list, UI-3's), as the tip.
`aria-selected` IS RULED THE CURSOR'S for this picker: it adds a condition
and keeps no pick, so its cursor is the listbox's only selection (exactly
one `aria-selected="true"` while the cursor rests on a row: the standing
cells' reading). The pointer's hover moves the cursor, as before (carried:
Enter then acts on the row under the pointer, and the search names it). The
row ids stay by index (`tfp-row-N`: the landed law and the standing cell in
`torFilter.spec.ts`); one case is named for the UI review's ear (6 (g)).

### 3.2 The cursor belongs to a row, never to a position

The cursor spec's law, applied: the cursor's state is the row under it (its
`group:field` id); its index is derived for the options, the descendant and
the scroll; on every change of `flatRows` under one group view (a search
typed or cleared, a letter at a time; a scope prefix) the cursor rests on
its row while that row is listed, at its new place, and on the FIRST listed
row once its row has left; with no rows it rests nowhere and its row is
remembered, so the cleared search returns it; a group switch (`selectNav`:
a nav row, PageDown, PageUp) hands the cursor the group's first row, as
before (the archived scenario's "the cursor on the first row" stands). The
candidates, measured: the tip's clamp (the kept
cell reds on every search of design 1); EVERY change to the first row (the
kept cell reds: "fail" still lists "known fails"); the clamp's LAST row when
its row leaves (a position still). Enter is not re-ruled: it opens the row
under the cursor (landed), which is now the row the reader names.

### 3.3 The value step lands focus and speaks its field

The picker asks the step to land when it opens it; the step lands on its
BACK button (the first control, the way up). Measured in all four cells
(the ring: light `rgb(4, 108, 115)`, dark `rgb(39, 202, 133)`, offset 2 px):

| Candidate | The landing reads | Tab | Shift+Tab | Escape | Enter on it |
|---|---|---|---|---|---|
| A2 the Back button (TAKEN) | "Back to the field list", ring | the operator select | the card closes, the input, the overlay open (K4) | the same | the field list, the search focused, the cursor kept |
| A1 the step's search | "Search values…", ring | the first value's checkbox | the operator select (inside) | the input, the overlay open | nothing (empty); the typed text ADDED as a value (6 (d)) |
| A3 the first checkbox | a nameless checkbox, ring | the next checkbox | the step's search (inside) | the input, the overlay open | that value ticked |

A2 is taken: the first control in order; the one Tab already reaches by the
platform's courtesy (the law makes it the product's); Shift+Tab from it is
K4's outcome, never a leap behind the card; a button names itself to a
reader. A1 invites typing on a step whose Enter adds the typed text as a
value on a closed vocabulary (6 (d)); A3 is empty on a free-form field and
while values load. The landing is the PICKER's call: the step exposes it,
the condition popover's host asks it not (its landing is the engine's panel
today, measured: Tab to the Back button, Shift+Tab to the input by K4;
`TorFilter.vue` is the named card's file and does not move). THE
NAME: "Back to the field list: <field key>" (the visible text in the name:
the tip's serious `label-content-name-mismatch` reads zero; taken from the
measure because the landing makes this name the first a reader hears). THE
WORD on entry: "Values for <field name>." (the dialog's name does not change
on the swap; the Back button's name carries the key, not the field's name).
Escape still closes the card WHOLE (no step back: the dialog's law; the
Back button is the way up; design 7).

### 3.4 The picker speaks

Through `layers.ts`'s `announce` (the polite `#tor-live`, its node replaced
so two equal words both fire), as `ResultDefectLinks.vue` speaks: (1) "No
matching field." when a search comes to match nothing (the archived
deferred word); (2) "<group label>, <n> fields" (singular "field" at one)
when the keyboard switches group: the hand puts the cursor on the new
group's first row whose id is `tfp-row-0` before and after, so the
descendant's VALUE does not change (6 (g)): the word makes the switch
heard; (3) "Values for <field name>." on the step's entry. NOT the count on
every keystroke (design 7).

### 3.5 What stays

The listbox-exists law with its two archived scenarios; the Saved pane's
laws (the cursor rests nowhere there: no attribute, no selected option);
Enter with no row; the picks' landings (the input); Escape's meaning; the
close paths; the engine's contract; the standing cells (design 4). The
inline picker lands alike (the same call); its Escape still closes the
dialog (6 (a)).

### 3.6 The scope and the order

ONE change for the FILTER picker (these four laws); the GROUPING picker's
laws are its OWN change (design 5): its file is outside this brief's zones,
and finding A is not this law (the cursor is truthful there: it rests on a
row that is always listed; the missing law is its none row's place, a new
ruling with candidates). THE ORDER: `fix-named-card-keyboard-walk` (in
implementation) MODIFIES this block and edits `torFilter.spec.ts`: this
change lands after it, its block re-cut at the landing (the law where this
delta puts it; the five scenarios after its four), its standing cells green
on both. The cursor spec (the run switcher's block and file) and the Tab
trap (landed) share no file: either order.

## 4. Pins and the mutants that red them

The journey's world: the lane's own server on its private port, the demo
seed, two saved filters through the public API, Test runs, the picker
opened by keyboard.

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, 1440 fine, each theme | PageDown: the search's `aria-activedescendant` is the one `aria-selected` option's id; ArrowDown twice: the two together on the third row; a hover over a fourth row: together; a search matching nothing: the attribute absent, nothing selected, axe's `aria-valid-attr-value` zero; cleared: together again | the binding dropped; bound to one row (the arrows disagree); left on with no row (axe critical) |
| 2 | journey, the same cells | from a row that is not the first (its text read as a fact): a search that keeps it (typed letter by letter): the selected option's text is that row's, the descendant its id; cleared: the same row; a search that leaves it out: the FIRST listed row (read) and Enter opens that row's step; a search matching nothing: nothing selected; cleared: the row first read; a search listing more than one group's rows, the cursor on a row that is not the first field of its group's unsearched list, that group's nav row clicked: the group's first row | the tip's clamp (the kept cell: the third row); every change to the first row (the kept cell); the memory dropped (the return cell); the hand dropped (the searched row stays selected: the settle keeps a listed row, so the Saved pane's PageDown lands on the first row with or without the hand and is no kill) |
| 3 | journey, the same cells | Enter on the cursor's row: `document.activeElement` is the Back button, named "Back to the field list: <key>", the ring painted (`outline-style` not `none`), the card open, `#tor-live` "Values for <name>."; Tab: the operator select; Shift+Tab: the card gone after the fade, the input, the overlay open; Escape: the same; Enter on the landing: the field list, the search focused, the cursor's row kept | the call dropped (the body, then the tip's three readings); the landing moved to the search (the Back button skipped); the key dropped from the name (axe serious); the word dropped |
| 4 | journey, the same cells | a click on a row: the landing of pin 3 (the focus and the word; never the ring: a pointer entry lights none) | the call on Enter's road alone |
| 5 | journey, the same cells | a search matching nothing: `#tor-live` "No matching field."; PageDown and PageUp: "<label>, <n> fields" (the label and the nav row's count read as facts) | each word dropped |
| 6 | journey, 390 touch, each theme | pin 1's first read and pin 3's landing (the ring after the keyboard's entry, the word) | as above |
| 7 | unit, the new file | the attribute equals the selected option's id and is absent with none; the cursor kept, parked, returned, handed; `document.activeElement` after Enter, after a row's click, after the landing's own back and after an Escape dispatched on the landing; the three words | the mutants above, by dispatch |
| 8 | the UI pairs | the landing's ring in both themes at 1440 and at 390 (BEFORE: the body, no ring: `tip2/*-F-valuestep.png`; AFTER: the house ring on the Back button: `candidates2/*-A-back.png`); the named cursor and the words move no other pixel | none (evidence) |

Guards kept green on the tip and after: the archived picker cells in
`ds-runs-narrow.e2e.ts` and the P3 describe in `torFilter.spec.ts` (the
row id regex, the one selected option, Enter opening the step, the Saved
pane's nothing); the picks' landings; the named card's "a Tab keydown on the
picker's content wrapper closes its card" (the wrapper holds focus only
when clicked).

A9: the mutants run on the shared caches and are logged, each restored.
A4: the mechanics are the implementer's; twelve hazards to honour. (1) jsdom
lays nothing out and walks no Tab: the unit tier dispatches the keys ON the
search and reads `document.activeElement` after the flush (the landing is
the component's own `focus()`, which jsdom honours), never a Tab walk. (2)
The landing is read after Vue's flush: the picker focuses on the tick after
the step mounts. (3) The Back button is found by its accessible name, never
by a class. (4) Which row the cursor rests on, which rows a search matches
and their order are FACTS read from the page (the seed's registries), never
hand-typed: each cell reads the selected option's text before it acts. (5)
One search is typed letter by letter (`pressSequentially`): `fill()` fires
one input event and would hide a law that holds only per keystroke. (6)
The ring is read after a KEYBOARD entry: a pointer entry lights none (the
global `:focus-visible` law), so the click's cell pins the focus alone. (7)
`#tor-live` is the app's one region: each read follows its own action at
once and compares the exact string. (8) Escape is read after the exit fade
(350 ms) and names the two askers (the wrapper's binding and the stack's
listener), whose race the host already rules. (9) The step's value list is
a scroll container: under the Tab trap's landed step a list that overflows
is a Tab stop after the value search; no pin Tabs past the operator select
(the seed's verdict holds three values and fits). (10) The cursor's index
is derived, never written: the keys and the hover write the row. (11) The
unit file is NEW: its mount copies the P3 describe's helpers by name, and
`torFilter.spec.ts` (the named card's file until it lands) is not edited.
(12) The reads compare the descendant's VALUE with the selected option's id
(a relation), never a literal index, so the law holds wherever the row sits.

## 5. The kin hosts and the kin picker, by reading and by measure

- `ResultDefectLinks.vue` is THE MODEL, not a patient: it binds
  `:aria-activedescendant="activeId"`, speaks "No matching defect." and the
  counts through `announce`, parks the cursor on the first pickable row of
  a fresh answer; its landing is its search (a control); its candidate list
  is a scroll container, the Tab trap's landed step. NOT this shape.
- `FacetMenu.vue`: `kind="dialog"` over a checkbox list; no combobox, no
  cursor, no listbox. Its landing is its first checkbox
  (`querySelector('input')?.focus()`); with every checkbox disabled that
  call focuses nothing and focus stays where K2 put it, the engine's panel
  (ringless: the named card's design 6 (b), a design-system question). A
  landing on SOMETHING, not on nothing: NOT this shape.
- `RunSwitcher.vue`: the named cursor; the cursor's law is its own change's
  (in flight). `MilestoneCombobox.vue`: by reading, no law on a refilter; a
  cursor past its list makes Enter a dead key there, never a wrong pick
  (the cursor spec's (c)).
- `TorGroupByPicker.vue`, THE KIN PICKER (finding A and finding B's other
  half): by reading, `aria-expanded="true"` constant, `aria-controls`, no
  active descendant, `aria-selected` on the cursor while the pick lives in
  `.picked` alone (the archived OBS-1), `flatRows = [null, ...rows]` with
  the same clamp, the trigger focused after a pick, no value step.
  MEASURED (1440 dark): at open the cursor on "No grouping" (index 0);
  "ver" typed: [No grouping, Verdict, severity] with the cursor STILL on
  "No grouping" (selected, active); Enter: NO GROUPING APPLIED (the chip
  "Group by: None", no `group_by`), the trigger focused; "life" and "run"
  alike; ONE ArrowDown first: Verdict applied; "branch", "status" (no field
  matches): the none row alone, selected, and Enter applies none; live
  empty. WHY NOT THIS CHANGE: outside its zones, and the cursor's law alone
  cannot fix it (the none row is always listed, so "kept while listed"
  keeps it): its none row's PLACE is a new ruling with candidates; the
  drafted ruling, pins, mutants and order are the proposal's Deferred, for
  its own change.

## 6. Found on the way, flagged to the master, NOT absorbed

(a) THE INLINE PICKER's ESCAPE CLOSES THE EXPAND DIALOG, from its search
and from its value step alike (measured): the dialog is the topmost layer
and the stack's capture listener acts first, while `TorFilter.vue`'s own
comment says the inline pickers "ride their own component-scoped Esc". A
question for the filter's and the engine's zones: is it the ruling? (b) THE
EXPAND DIALOG's `+` EATS ITS FIRST POINTER CLICK on an empty draft
(measured: the focusin turns editing on, the empty tokens lane inserts and
the button moves 14 px; the click lands on the bar, which focuses the
input; the second click opens; a non-empty draft opens on the first). The
named card's file. (c) THE OPERATOR SELECT's EXPOSURE: Naive's root
`div.n-select` wears this step's `aria-label="Filter conditions"`
(`aria-prohibited-attr`, needs review) and the tree shows `generic "Filter
conditions"`, no combobox role. This change's zone, not its laws: the value
step's next question. (d) ENTER IN THE VALUE STEP's SEARCH ADDS THE TYPED
TEXT AS A VALUE on a CLOSED vocabulary (measured: "fai" on verdict becomes
a checked extra and `verdict==fai` commits): `addFree` checks no `freeform`
while the list's add row does. This change's zones; a value-correctness
ruling, the master's (a fold here, or its own item). (e) The card covers
the bar's `+` while it is open: the standing scenario "the add action
clicked while the value step is open" has no pointer road on this seed.
(f) THE HOVER MOVES THE CURSOR: carried, ruled in 3.1. (g) ROW IDS BY
INDEX: a refilter can keep the descendant's
value while the row beneath it changes (3.4's case); whether a reader hears
the replaced node is not measurable here: for the UI review's ear. (h)
Carried verbatim from the archived proposal, not re-measured: the card at a
phone width; the dead narrow variant; the compact buttons at touch; the
grouped listbox in the APG's shape; the Saved pane's semantics; the micro's
doc line. (i) CTRL OR META WITH AN ARROW MOVES THE CURSOR, never a group
switch (measured: PageDown switches, Ctrl+ArrowDown moves one row): the
plain arrow's branch takes the key first; the header's "Ctrl+↑/↓ switch
group" is a dead promise, one branch reordered in this zone: a key law
this spec does not pin, the master's fold.

## 7. Not taken (with the why)

- **A1, the step's search; A3, the first checkbox** (3.3's table): the Back
  button skipped, and a landing whose Enter adds a value (6 (d)); a
  nameless landing, empty on a free-form field and while values load.
- **A `tabindex="-1"` wrapper as the landing** (the named card's shape):
  the engine reads a non-control child as a menu's item (the named card's
  design 2); the step holds controls. **The step landing on every mount**:
  the condition popover's host would change landing by stealth and K2 takes
  it back a tick later: the host asks, or it does not.
- **Escape stepping back one level**: the dialog's law closes the card; the
  Back button is the way up (the owner may rule otherwise: a fold).
- **The count on every keystroke** (the defects picker's): the named row
  already speaks as the list narrows. **Row ids by row**: the landed law
  and the standing cell; the run switcher's shape (6 (g) names the case).
- **Every change resting the cursor on the first row** (a walk undone by
  the next filter: the cursor spec's refusal); **the clamp's last row** (a
  position still); **the grouping picker in this change** (design 5);
  **the landing asked by the condition popover's host** (the named card's
  file; the engine's landing by its own law).

## 8. Zones, docs and the landing order

FIVE ZONES AND THE BLOCK, by symbol in the proposal's Impact and step by
step in the tasks: Z1 `TorFilterPicker.vue`; Z2 `TorFilterValueStep.vue`;
Z3 `web/tests/torFilterPicker.spec.ts` (new); Z4
`web/tests/journey/filter-picker-combobox-laws.e2e.ts` (new); Z5
`web/STYLEGUIDE.md` (one hunk in "A11y floors", after the empty listbox's
sentence: "THE PICKER'S SEARCH NAMES ITS CURSOR (`aria-activedescendant` on
the selected option's id, absent with no row), ITS CURSOR BELONGS TO A ROW
(kept while listed, else the first listed row, remembered while the list
is empty), ITS VALUE STEP LANDS FOCUS on its Back button (which speaks its
field through `#tor-live`), and the picker speaks its empty search and its
group switches through `#tor-live` (fix-pickers-combobox-laws)."); and the
block (`openspec/specs/web-ui-query-builder/spec.md`, MODIFIED at the
landing). NOT TOUCHED: `TorFilter.vue` (the named card's),
`TorGroupByPicker.vue`, `TorPopover.vue`, `layers.ts`, the CSS,
`torFilter.spec.ts`, `torGroupByPicker.spec.ts`, `ds-runs-narrow.e2e.ts`,
`web/styleguide/*`, `web/tests/designLaw/*` (the ratchet's lists stay
empty), the styleguide baselines (the ring is the global rule's own). WEB
SURFACES for the landing's gates: the Test runs list's filter bar and its
card; the run view's results filter. THE ORDER: design 3.6.

THE REVIEW TIERS: the spec review opus, round 1 (A6; re-check rounds on
sonnet); the code review sonnet, a fresh context (product code: a focus
call, a cursor's state, three bindings), by mutation (A9); the UI review
opus (rule 2's tier for UX), in parallel on one commit (A10), on a live
server with the seed and two saved filters: the named cursor in the tree
through the protocol, the landing's ring and walk at 1440 in both themes and
at 390 with touch, the three words read from the region, the picks' landings
as before, and, where the reviewer has a reader, 6 (g)'s case by ear.
