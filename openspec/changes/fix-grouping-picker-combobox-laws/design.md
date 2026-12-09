# Design: fix-grouping-picker-combobox-laws

Basis: the master's brief of 2026-12-09 (quoted in the proposal) against
HEAD `e98d8976`. THE RECORD: the `fix-pickers-combobox-laws` proposal's
Deferred (this picker's laws drafted: the measure, the candidates N1 to
N3, the pins (i) to (v), the zones, the order); the archived
`fix-filter-picker-empty-listbox` proposal's Deferred (the pickers name no
active descendant; `aria-selected` tracks the cursor, not the pick: the
archived code review's OBS-1); the archived `fix-switcher-cursor-after-filter`
design 3.1 (the house rule read: the pickers clamp an index) and its 5 (a)
and (b). THE CODE: `TorGroupByPicker.vue` (`flatRows`, `activeIdx` and its
`watch(flatRows)` clamp, `watch(open)`, `selectNav`, `pick`,
`onSearchKeydown`, the search's and the options' bindings, the options'
`@mousemove`, `triggerEl`); `TorGroupLevels.vue` (the two hosts: a chip's
picker `mode="replace"` on its level; the `+` in `mode="add"`, its
`modelValue` pinned to `''`; `onChipPick`, `onAdd`); `TorPopover.vue` (the
engine's focus return); `layers.ts` (`announce`); `groupDims.ts`
(`groupDims`, `REGISTRY_GROUPS`); `torGroupByPicker.spec.ts` (pins 20 and
21, the P4 describe). THE LAWS: design-system "Grouping levels are one
primitive"; design-system "The popover keyboard contract" (unmoved);
web-ui-reports "Run context in nav" as the cursor spec MODIFIES it (the law
applied here, cited); the WAI-ARIA combobox pattern (the field names the
focused option by `aria-activedescendant`; a listbox's selection follows
its focus).

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/gpl-spec`, branch
`gpl-spec`, at `e98d8976`. The web built BY HAND (the worktree's
`node_modules` symlinked, no install; the buildstamp, `vue-tsc -b`,
`vite build`, the embed bridge, the Go binary at four workers; the compile
slot around the whole, its files under `~/.tmp-ci`; the devtool's and
just's web build forbidden by the brief). `serve --insecure` on
127.0.0.1:8945 (the pid recorded; stopped by `scripts/stop-recorded-pid.sh`
through the lane's stop script), a fresh sqlite database and its own fs
store, the demo seed and the journey seed through the public API (so the
registries list a Build group, an Env group and a Label group of
eighteen rows). THE BROWSER: Playwright 1.64.1's Chromium 156.0.8078.4
(HeadlessChrome), the only engine installed; axe-core through
`@axe-core/playwright`; the tree through the protocol's
`Accessibility.queryAXTree`. THE CANDIDATES were emulated in the page on
the built tip, no product file edited. Probes, logs and shots:
`~/.tmp-ci/gpl-probe/*.mjs`, `~/.tmp-ci/gpl-spec-logs/*.log`,
`~/.tmp-ci/gpl-shots/{tip,candidates}/`. No screen reader is installed:
the tree and the region are measured; utterances are not.

## 1. The facts, measured on the tip

Four cells (the light and the dark theme at 1440 with a fine pointer and
at 390 with touch), every line alike in all four. The page:
`/projects/demo/testruns`, the add-level picker (`group-by-add`) opened by
KEYBOARD (the add trigger focused, Enter).

| The key or path | On the tip (`e98d8976`) |
|---|---|
| Open (zero levels) | focus on the search; `expanded=true`, `controls=tgp-list`, `autocomplete=list`; no active descendant; `aria-selected` on "No grouping" (picked at zero levels); `#tor-live` empty; axe zero violations, zero incomplete |
| ArrowDown twice | in the tree ONLY the two options' `selected` flags flip; the combobox unchanged |
| "ver" typed a letter at a time, Enter | [No grouping (selected, filled), Verdict, severity]; the cursor ON "NO GROUPING"; ENTER APPLIES NO GROUPING ("Group by: None", no `group_by`); the add trigger focused |
| At `verdict › env`: "life", Enter | "Group by: None": BOTH LEVELS LOST; one ArrowDown first, and Lifecycle is appended |
| A chip's picker, the first level, at `verdict › env`: "life", Enter | the level REMOVED ("Group by: env"); one ArrowDown first, and the slot reads "Lifecycle › env" |
| The cursor on the third row ("Lifecycle"), "e" | Lifecycle listed fourth; the cursor on the THIRD row, "Verdict"; Enter applied `verdict` |
| The cursor on "Lifecycle", "v" | [No grouping, Verdict, env, severity]; the cursor on "env"; Enter applied `env` |
| The cursor on "Run ref" (fourth row), "r" | Run ref listed first of the fields; the cursor on `requirement`; Enter applied it |
| The Label view, the cursor on "feature" (sixth), "s" | feature gone; the cursor on "parentSuite" (sixth); Enter applied `label.parentSuite` |
| A chip's picker at `verdict` | the Verdict row PICKED (its fill), `aria-selected="false"`; the none row `aria-selected="true"` |
| "zzzz" (no field matches) | [No grouping] selected under "No matching field."; `expanded=true` (truthful: one option); live EMPTY; axe zero; Enter: "Group by: None" (from `verdict › env`) |
| PageDown; a nav row's click | the search cleared, the cursor on "No grouping" (home); after the CLICK focus sits on the nav row: typed text goes nowhere and an arrow moves nothing |
| The search cleared (the cursor had been on Verdict) | the cursor on Verdict still: index 1 kept, right by the list's shape alone |
| A hover over the fourth row (fine) | the cursor on "Run ref"; focus kept on the search |
| Tab from the search | the template row, the four nav rows, the four options (Tab stops); with focus ON an option the fill and `aria-selected` stay on the search's cursor, ArrowDown there moves nothing, Enter picks the focused option |
| Escape with "ver" typed | the picker closes WHOLE; the add trigger focused; the URL unchanged |

THE TREE. The search is `combobox "Search grouping fields…"` (its
placeholder), `hasPopup=listbox`, `autocomplete=list`, `expanded`,
`controls=tgp-list` (the id unique in the document: the panel renders
while open alone, measured with a chip's picker open at one level); no
`activeDescendant` property in any state. `#tgp-list` is `listbox
"Grouping fields"`; an option is named by its content ("No grouping One
flat list, no groups", "Verdict enum", "severity label.severity text").

THE CANDIDATES, emulated in the page (3.5): with `aria-activedescendant`
set on the cursor's option the combobox carries `activedescendant` as an
idref to that option, and axe reads zero in all four cells; LEFT DANGLING
with the cursor nowhere, `aria-valid-attr-value` CRITICAL x1 on the search
in all four; the cursor NOWHERE (the none row unselected, nothing named)
reads zero; `aria-selected` set on the pick's row while the fill sits on
the none row tells a reader "Verdict selected" where Enter then applies
"Group by: None" (measured). THE NONE ROW HIDDEN while a search is typed
(N3): the first field row jumps up 33 px at 1440 (45 at 390: the row and
its gap); with nothing matched the listbox is EMPTY:
`aria-required-children` CRITICAL x1 in all four; its role dropped alone
(the note's item left presentational) reds `list` SERIOUS x1.

## 2. The cause: a pinned row, a position, no name

THE PINNED ROW. `flatRows = [null, ...rows]`: the none row is index 0 of
every list. `activeIdx` is an index, `watch(flatRows)` clamps it to the new
length, and 0 is in range under EVERY search. So the cursor resting on the
none row (at open: `activeIdx.value = 0`; after a group switch:
`selectNav`'s hand) rests there under "ver", and
`pick(flatRows.value[activeIdx.value] ?? null)` emits `''` with the source
`none`: the add picker's row clears every level (`onAdd`), a chip's removes
its level (`onChipPick`). The cursor is truthful (a listed row) and wrong
(not what the search matched). THE POSITION. In range the index is KEPT
(the row beneath it: "Run ref" fourth became "Lifecycle"); out of range it
falls to the LAST row. THE UNNAMED CURSOR: no binding
(`RunSwitcher.vue` and `ResultDefectLinks.vue` bind
`:aria-activedescendant="activeId"`). THE SILENCE: no call to `announce`.
THE PICK: `aria-selected` follows `activeIdx`; `.picked` alone is the
pick's. THE DEAD REF: `triggerEl` is bound to no element (neither trigger
carries its `ref`): its three `focus()` calls are no-ops, and the ENGINE
returns focus to the opener (measured after every pick).

## 3. The ruling: N2, the none row's place

TAKEN: THE SEARCH NAMES ITS CURSOR; `aria-selected` IS THE CURSOR's; THE
CURSOR BELONGS TO A ROW AND A SEARCH RESTS IT ON NO NONE ROW; THE PICKER
SPEAKS. All in the picker's zone; the engine, the hosts, the list's shape
and the other pickers do not move.

### 3.1 The search names its cursor

The search carries `aria-activedescendant` with the id of the cursor's
row exactly while the cursor rests on a row (`<testid>-row-<n>`: the ids
stay by index, the landed law and the standing cells' regex), and no
attribute while it rests nowhere. MEASURED, both themes at 1440 and at
390: on the cursor's option the panel reads ZERO violations and ZERO
incomplete and the tree carries the reference; DANGLING, `aria-valid-attr-value`
CRITICAL x1 in all four cells (the law's second half is not optional).
The row ids by index let a refilter change the row under one id (the
cursor's row moves to a new index and a new id: the reader hears the row
the descendant now names: the one residual, for the UI review's ear).

### 3.2 `aria-selected` is the cursor's

The tip binds it so; the ruling makes it a law and pins it: the cursor's
row is the listbox's ONE `aria-selected="true"` option, none while the
cursor rests nowhere. A listbox's selection follows its focus, and Enter
acts on the cursor: bound to the pick, the tree says "selected" of a row
Enter will not apply (measured, 1). THE PICK stays the control's
accessible name ("Group by: verdict › env"), the chips and the row's
picked fill, as the run switcher's current testrun stays its class.

### 3.3 The cursor belongs to a row; a search rests it on no none row

THE STATE is the cursor's row: the none row, a field's id (`Row.id`), or
NOWHERE; its index is derived for the options, the descendant and the
scroll; the row it rested on is remembered while it rests nowhere. ONE
SETTLE runs on every change of the listed rows; its rules, each on the
tip's measured lists:

- AT REST (no search typed): its row while the shown group's list holds
  it, else HOME, the none row: at open and on a group switch (a nav row,
  PageDown, PageUp: the search cleared, the hand stays, as before), and
  on a cleared search whose row the group does not list.
- WHILE A SEARCH IS TYPED: the cursor's FIELD row still matched, KEPT at
  its new place; ELSE the first field row matched, or NOWHERE when none
  is. The else is ONE rule for four roads: from home (THE FINDING: "ver"
  from "No grouping" rests on Verdict, where the tip applied no grouping;
  home, "l": [No grouping, Lifecycle, Run ref …] rests on Lifecycle),
  from a walk to the none row, once its field row has left the list
  ("Lifecycle" under "v" rests on Verdict, the first field row; the tip:
  env), and from nowhere once a field row is matched again. The third row
  "Lifecycle" under "e" stays Lifecycle, fourth (the tip: Verdict);
  "Run ref" fourth under "r" stays Run ref, second (the tip:
  `requirement`). No first-letter case exists: the first letter is the
  first change that finds the cursor on the none row.
- THE ARROWS AND THE HOVER move the cursor to any listed row, the none row
  included, and it stays there until the search changes again (a reader
  who walked to "No grouping" mid-search presses Enter; a next letter
  runs the settle: the combobox's own convention, every keystroke back on
  the top match). From nowhere the first arrow rests the cursor on the
  list's first row (the none row in the no-match state: the deliberate
  road to it, two keys, never one).
- WITH NO FIELD ROW MATCHED: nowhere, its row remembered. "zzzz": nothing
  selected, nothing named, "No matching field." spoken, Enter QUIET (no
  emit: the picker open, the URL unchanged); the tip removed the grouping.
- ENTER: `apply` with the cursor's row and its source, as before; with the
  cursor nowhere, nothing.
- THE SEARCH CLEARED: its row where the shown group's list holds it, else
  home. A group switch's PageDown mid-search clears the search: home.

### 3.4 The picker speaks

Through `layers.ts`'s `announce` (the polite `#tor-live`, its node
replaced so two equal words both fire), as `ResultDefectLinks.vue` speaks:
(1) "No matching field." when a search COMES to match nothing (on entering
the state, not on each further letter); (2) "<group label>, <n> fields"
(singular "field" at one) when the KEYBOARD switches group: at rest the
hand rests the cursor on the none row whose id is `row-0` before and
after the switch, so the descendant's value does not change (the filter
picker's 6 (g)): the word makes the switch heard. A clicked nav row names itself (the focused
button). NOT a word per arrow (the descendant names each row) nor the
count per keystroke.

### 3.5 The candidates against each other

| Candidate | "ver" from home, Enter | A walk to the none row mid-search | A search matching nothing | The list under the typing hand | The listbox | The standing cells | The scope |
|---|---|---|---|---|---|---|---|
| N1, the tip | the none row; NO GROUPING applied | kept | the none row selected; Enter REMOVES the grouping | still | never empty | green | the finding stands |
| N2: home at rest, no search's rest (TAKEN) | Verdict; applied | kept until the search's next letter, then the first field row | nowhere; Enter quiet; an arrow reaches the none row | still | never empty | green | the picker, its cells, the block |
| N3: the none row leaves the list while a search is typed | Verdict; applied | impossible: the row is gone | an EMPTY listbox (`aria-required-children` critical; the role dropped alone reds `list` serious: the archived empty-listbox law for a SECOND picker) | JUMPS one row (33 px; 45 at 390) | can empty: a design-system requirement opens | the none-row cells red, re-worded | the list's DOM, `aria-expanded`, the note's item, the journeys that read the none row |

N3's merit is real: with the none row gone the cursor's law alone yields
the first match. Its cost is measured: a jump under the typing hand at
every search's first letter and clearing, the "second list that can empty"
(the archived change's own deferral) with its axe-critical findings, a standing
cell and the header's own ruling moved ("the pinned first row of every
view"), and a reader typing toward "No grouping" losing the row until the
search is cleared. N2 buys the same first match with ONE rule (the
settle's else) and moves no pixel but the cursor's fill. THE
NO-MATCH ROAD under N2: (a) nowhere and quiet, TAKEN (the filter picker's
road in the pickers' approved spec; the APG's: no option is active, nothing
is applied) over (b) the tip's (measured: a typo'd "zzzz" and Enter at
`verdict › env` lost both levels).

### 3.6 What stays

`aria-expanded="true"` constant and `aria-controls` (the listbox always
owns the none row); the none row pinned first in every view; the listbox's
shape and its standing scenario (Tab reaches the options; Enter on a
focused option picks it); the row ids by index; Enter's meaning with a row
under the cursor; Escape (the scope prefix cleared first, else the picker
closed whole); the close paths and the engine's focus return; the pick's,
the gallery's and the focus-return laws; the 44 px floors; the CSS. The
one visible change: the cursor's FILL rests on the first match after a
search, and on no row in the no-match state.

### 3.7 The scope and the order

ONE change, this picker's four laws. Its file pair is shared with no
change in flight but the DAILY MICRO `fix-micro-2026-12-09` (its spec
landed at `7675392e`, after the brief): H-3 removes one template line of
the picker (the section head's unused id binding) and H-5 rewords one
parenthetical of this block. THE MICRO LANDS FIRST; if it has not when
this implementation opens, the implementer leaves H-3's line untouched and
the master re-cuts the block after both (the cut script re-reads the main
spec). The pickers' change (landed at `dc5a79ab`) shares no file; this spec cites it. The Tab trap and the cursor spec are archived: their journeys are this
lane's guards.

## 4. Pins and the mutants that red them

The journey's world: the lane's own server on its private port, the demo
and journey seeds (the registries' rows), Test runs, the add picker opened
by KEYBOARD.

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, 1440 fine, each theme | zero levels: "ver" typed a letter at a time: the one selected option's text is the FIRST field row matched ("Verdict"; the listed rows read as facts), the search naming it; Enter: "Group by: Verdict", the URL `group_by=verdict` | THE TIP (the none row selected; no grouping applied); the settle leaving the cursor on the none row; the hand to the LAST field row matched |
| 2 | journey, the same cells | at `verdict › env`: "life", Enter: `verdict,env,lifecycle` ("Verdict › env › Lifecycle") on the add picker; the first chip's picker: the chips read "Lifecycle › env", the URL `lifecycle,env` | THE TIP (both levels lost: "Group by: None"; the chip's level removed: "Group by: env"); the settle leaving the cursor on the none row |
| 3 | journey, the same cells | at open the descendant is the none row's id, the one selected option's; ArrowDown twice: together on the third row; a hover over a fourth row (the pointer parked away after): together; a no-match search: the attribute absent, nothing selected, axe's `aria-valid-attr-value` zero; ArrowDown: the none row selected and named; cleared: together again; the tree read once (reported) | the binding dropped; bound to one row; left on with the cursor nowhere (axe critical); the arrow from nowhere dropped |
| 4 | journey, the same cells | the cursor placed by arrows (its text read), then a search typed a letter at a time: the third row under "e" is still "Lifecycle", fourth; under "v" the cursor rests on "Verdict", the first field row matched, and Enter applies `verdict`; the fourth row under "r" is still "Run ref", second; "zzzz" from a field row: nothing selected, nothing named, Enter quiet (the picker open, the URL unchanged); cleared: the row first read where the shown group lists it, else the none row; PageDown: the none row selected and named; "ver", ArrowUp (the none row selected), "d": the first field row matched again | THE TIP ("Verdict", "env", "requirement" under the cursor; Enter removing the grouping); the tip's clamp; every change to the first row (the kept cells); the memory dropped (the return cell); the home dropped (the PageDown cell); the tip's Enter taken with the cursor nowhere (the quiet cell); a walk kept across the search's next letter (the walk cell) |
| 5 | journey, the same cells | a no-match search: `#tor-live` "No matching field."; PageDown and PageUp: "<label>, <n> fields" (the label and the nav row's count read as facts) | each word dropped |
| 6 | journey, the same cells | at `verdict` a chip's picker: the Verdict row reads picked and `aria-selected="false"`, the none row `aria-selected="true"`; ArrowDown: Verdict selected; the add picker at `verdict`: no field row picked, the none row selected at open | `aria-selected` bound to the pick |
| 7 | journey, 390 touch, each theme | pins 1, 3 (its first read and the nowhere road) and 5 | as above |
| 8 | unit, the new describe | the attribute equals the selected option's id and is absent with the cursor nowhere; the cursor handed by the settle (from home, from a walk to the none row), kept, re-parked on the first match, rested nowhere, returned and homed; `apply` after Enter in each state and NO emission with the cursor nowhere; the two words | the mutants above, by dispatch |
| 9 | the UI pairs | the add picker after "ver" at 1440 in both themes and at 390 with touch (BEFORE: the fill on "No grouping", `~/.tmp-ci/gpl-shots/tip/*-B-search.png`; AFTER: the fill on "Verdict", every other pixel as before); the nowhere state's look (the note, no fill) | none (evidence) |

GUARDS kept green on the tip and after: the P4 describe (the row id
regex, the none row selected at open, the no-match note with the none row
alone), pins 20 and 21; the Tab trap's journey pin 7 (this picker's walk);
`ds-runs-narrow.e2e.ts`'s picker cells (axe over the panel in every state,
the 44 px floors, the row's name whole at 390). BY READING, no standing
cell rides the tip's cursor under a search: `ds-runs-narrow.e2e.ts`'s
`cellRegistryRow` arms an ArrowDown only when its row is not active (under
the law the row is active at once), its other picker cells pick by tap or
by Tab; the unit files that mount the picker (`torGroupLevels.spec.ts`,
`resultGrouping.spec.ts`, `groupingPresets.spec.ts`,
`auditFixCluster2.spec.ts`) read no cursor under a search: the lane runs
them as guards. A9: the mutants run on the
shared caches and are logged, each restored. A4: the mechanics are the
implementer's; ten hazards to honour. (1) jsdom lays nothing out: the unit
tier dispatches the keys ON the search and reads the attributes and
`emitted('apply')` after the flush. (2) The typed road is a sequence of
input events, one a letter (`setValue` per letter in the unit,
`keyboard.type` in the journey): `fill()` fires one event and would hide
the settle's work on the none row. (3) Which rows a search matches and their order are
FACTS read from the page before each cell acts: pins 1 and 4 ride the Run
group's three built-ins ("ver", "e", "v" and "r" match "Verdict",
"Lifecycle" and "Run ref" by their keys and names on any seed; the
registry rows rank after their own group's). (4) A row's `mousemove` moves
the cursor: after any pointer step the mouse is parked in a corner before
a keyboard cell. (5) `#tor-live` is the app's one region: each read follows
its own action and compares the exact string. (6) A pick and an Escape are
read after the exit fade. (7) The descendant's VALUE is compared with the
selected option's id (a relation), never a literal index. (8) The
registries land after open: a cell waits for the nav rows' counts (a
stable fact), never a fixed sleep. (9) `vue-tsc -b` type-checks the tests.
(10) The unit describe reuses `mountPicker` and its mocked registries (the
Run group's three built-ins, a Build row, an Env row, a Label row) by
name; the standing describes are not edited.

## 5. The kin pickers and hosts, by reading and by measure

- `TorFilterPicker.vue` (the pickers' change, landed at `dc5a79ab`): the
  nearest twin after that landing (the cursor by row, its index derived,
  the settle in `watch(flatRows)`, `aria-activedescendant` bound, both
  words spoken); on the tip (`e98d8976`) it read as this picker reads now
  (the clamp, `selectNav`'s `activeIdx.value = 0`, no binding, no word).
  Its Saved pane and its value step are its own. Its `selectNav` leaves
  focus on the nav row alike. NOT this zone: landed already; each block
  states its picker's laws once.
- `RunSwitcher.vue`: THE MODEL (the named cursor; the cursor's law
  landed). This change is that law applied, with one rule the switcher
  needs no twin of: nothing is pinned first in its list.
- `ResultDefectLinks.vue`: the model for the words. `MilestoneCombobox.vue`:
  a select with no search: not this shape.
- `TorGroupLevels.vue`, THE HOST: `onAdd` and `onChipPick` act on the
  `apply` source (a `none` clears every level from the add picker, removes
  the level from a chip's): a QUIET Enter emits nothing and changes nothing
  there. The `+` trigger does not open on ArrowDown (the Tab trap's 6 (f)):
  the host's.

## 6. Found on the way, flagged to the master, NOT absorbed

(a) A NAV ROW's CLICK LEAVES FOCUS ON THE NAV ROW (measured: typed text
goes nowhere, the arrows move nothing until the search is clicked again;
`TorFilterPicker.vue` by reading the same): a refocus of the search in
`selectNav`, one line a picker, is a candidate fold for each picker's own
change (this picker's: the master's call). (b) A
TAB-FOCUSED OPTION IS A SECOND CURSOR (measured: the fill and
`aria-selected` stay on the search's cursor; the arrows are dead on the
option; Enter picks the focused one): this change's descendant names the
SEARCH's cursor alone; a `@focus` hand or the APG's grouped listbox is the
next picker change's. (c) `triggerEl` IS A DEAD REF (design 2): the micro's
class. (d) ESCAPE WITH A TYPED SEARCH CLOSES THE PICKER WHOLE (measured):
the house's standing law (the filter picker's alike); a "clear the search
first" road is the owner's call. (e) "ver" MATCHES `severity` by substring
(the rank over keys): the ranked list's law, recorded for the reader's
expectation, no defect.

## 7. Not taken (with the why)

- **N1, the tip** (the finding). **N3** (3.5's row: the jump, the empty
  listbox, a standing cell and a standing ruling moved, for what one rule
  buys). **The tip's no-match road** (measured harm).
- **THE OPEN's HOME ON THE PICKED DIMENSION** ("where the reader is": the
  cursor spec's constant): a new logic question, not this finding (at open
  nothing was typed and the fill is seen before any key): the add picker
  has no picked field row (its `modelValue` pinned empty), and a registry
  dimension sits outside the group shown at open (the home would switch
  the view). The owner's: a fold, or its own change (the proposal's first
  Deferred).
- **A walk to the none row kept across the search's next letter** (a
  flag for an edge of an edge): the reader who walked there presses Enter;
  a next letter runs the settle, as every combobox returns to its top
  match (design 3.3).
- **The none row matched by its own name** (a search for "no" or "none"):
  a vocabulary question; under N2 the row is one ArrowUp from the first
  match, or one arrow from nowhere.
- **`aria-current="true"` on the picked row**: a reader's ear beyond this
  brief's laws. **A word per arrow** (the descendant names each row);
  **the count per keystroke**; **row ids by row** (the landed law).
- **A law in the engine** (it disowns roving, its header's §3.6); **the
  filter picker here** (the pickers' zones); **a styleguide hunk** (no
  line is falsified; `web/STYLEGUIDE.md` is the micro's file in flight
  (the pickers' hunk landed): the sentence queues to the next micro, A13).

## 8. Zones, docs and the landing order

THREE ZONES AND THE BLOCK, by symbol in the proposal's Impact and step by
step in the tasks: Z1 `TorGroupByPicker.vue`; Z2 `torGroupByPicker.spec.ts`
(a new describe); Z3 `web/tests/journey/grouping-picker-combobox-laws.e2e.ts`
(new); Z4 the block (`openspec/specs/design-system/spec.md`, MODIFIED at
the landing: 333 lines kept, one split where the law is inserted, 155
added, none dropped; the cut script `~/.tmp-ci/gpl-probe/cut-delta.py`
re-reads the main spec as the landing finds it). NOT TOUCHED: the race's
three files, the pickers' three, `TorGroupLevels.vue`, `TorPopover.vue`,
`layers.ts`, `groupDims.ts`, `filterContexts.ts`, the CSS,
`web/STYLEGUIDE.md`, `web/styleguide/*`, `web/tests/designLaw/*` (the
ratchet's lists stay empty), the styleguide baselines (the fill is the
cursor's own rule on another row), `ds-runs-narrow.e2e.ts`,
`switcher-overflow-tab.e2e.ts`. DOCS: the block and the component's header
comment (rule 5). WEB SURFACES for the landing's gates (the token lint and
the LAW specs by file): the Test runs list's grouping control (the add
picker and a chip's). THE ORDER: design 3.7.

THE REVIEW TIERS (the ledger's standing word: until Dec 13 every
Claude-tier verdict is a fallback's PRE-REVIEW, opus re-confirming at the
wake): the spec review opus, round 1 (A6; re-check rounds on sonnet); the
code review sonnet, a fresh context (product code: a cursor's state and
two bindings), by mutation (A9); the UI review opus (rule 2's tier for
UX), in parallel on one commit (A10), on a live server with the journey's
seed: the cursor's fill on the first match after "ver" at 1440 in both
themes and at 390 with touch, the tree's combobox with its active
descendant through the protocol, the two words read from the region, the
nowhere state (the note, no fill, Enter quiet), a chip's picker's road,
and, where the reviewer has a reader, 3.1's residual by ear.
