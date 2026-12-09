# Design: fix-switcher-cursor-after-filter

Basis: the master's brief of 2026-12-09 ("THE FINDING (N3, P2) … After
a filter is typed in the run switcher, the keyboard's cursor keeps its
old position number, so it can rest on some other run, and Enter opens
that run. The usual behaviour: keep the same run if it is still listed,
else the first match. Measure first, on the tip: where the cursor rests
after a filter, what Enter opens, in the report and the compare panels.
Read the engine's and the grouping picker's cursor laws for the house
rule"), against HEAD `9dbc4028`. THE RECORD:
`_work/briefs/ui-reconfirmation-fix-run-switcher-row-semantics-opus.md`,
its N3 and its ruling on it. THE CODE: `web/src/components/report/RunSwitcher.vue`
(`visible`, `currentRow`, `active`, `activeId`, `watch(open)`,
`onFilterKey` and its `move`, `scrollActive`, `watch(visible)`,
`toggleScope`, the option's `@mousemove`); `web/src/components/ui/TorPopover.vue`
(its header: roving is not in the primitive); `web/src/components/filter/TorGroupByPicker.vue`
and `TorFilterPicker.vue` (`watch(flatRows)`); `web/src/components/milestones/MilestoneCombobox.vue`
(`watch(open)`, `onKeydown`); `web/src/components/defects/ResultDefectLinks.vue`
(`onQuery`, `watch(options)`); `web/src/components/detectors/DetectorsSection.vue`
(`watch(tiersWithRows)`); `web/tests/reportV3RunSwitcher.spec.ts`
(`mountSwitcher`, `bodyFind`, `rowIds`, `fadeSettled`). THE LAWS:
web-ui-reports "Run context in nav"; add-design-system's DESIGN.md §3.6;
the storage law `uq_testruns_project_ref` ("Test run identity: one
testrun per (project, external_ref)", `internal/db/migrations/00001_core.sql`,
and the public API's `external-ref-required`).

THE MEASURE (the skill's rules, on a clone). The clone the brief
named, `~/.tmp-ci/caf-spec`, on its branch of the same name. TWO TREES built by hand (never the devtool's or
just's web build, no install: `web/node_modules` a symlink to the
worktree's; `gen-web-buildinfo.sh`; then under the compile slot
`pnpm run build`, `gen-embed.sh` and `go build` at `-p=4`): THE TIP
`98b4ec15` (`edge-98b4ec15`) and THE CANDIDATE (that tree plus design
3.2's patch: 37 lines added, 18 removed, in `RunSwitcher.vue` alone).
The component, its unit spec and the reports block are byte-identical
at `9dbc4028`. Each `serve --insecure` on the private port 127.0.0.1:8928
in turn (the first stopped with its pid, exe and cwd read the lane's
own; the port read free between), a fresh sqlite database and fs store
each, `TESTORAMA_HEARTBEAT_TIMEOUT=24h` (the live lanes stay live), the
demo seed through the public API (7 testruns in `demo`), and a world
made through the API in a second project (7 testruns, one ref each:
`Cursor kept one` … `Cursor kept six`, the newest `Cursor dropped
seven`). THE BROWSER: the repository's engine, Playwright's Chromium
(HeadlessChrome), the only engine installed, 1440 by 900. Probes,
outputs, shots, logs and the patch: `~/.tmp-ci/caf-spec-tmp/`
(`probe/spectrum.cjs`: `spectrum.out`, `spectrum-after.out`;
`toggle.cjs`: `toggle-{tip,after}.out`; `world.cjs`: `world.out`,
`world-after.out`; `basecell.cjs`, `kin.cjs`, `cut-delta.py`;
`shots/before-*`, `shots/after-*`; `logs/`; `candidate.patch`;
`pins-draft.spec.ts`). The servers are stopped, the port free.

## 1. The defect, measured on the tip

The spectrum: three panels (the report's trail switcher; the compare
page's Base and Current selectors) by every current testrun of the seed
(7) by five filters (`live`, `nightly`, `failed`, `passed`,
`regression`), 105 cells, one page load each, the road to every testrun
walked as a reader walks it (the scope toggle, an Escape, a reopen).

| The list's change | The cursor on the tip | Enter opens | The law says |
|---|---|---|---|
| The open (scoped: one row) | the current testrun (105 of 105 by the reopen road too) | nothing | HOLDS |
| The scope toggle | the NEWEST testrun, index 0: 95 of 105 (in the other 10 the current testrun is the newest) | the newest testrun: 19 of 21 cells over the three panels (in 2 the current testrun is the newest) | the current testrun, still listed |
| A filter | ANOTHER testrun in 17 of 105: the current testrun still listed and an OLDER one under the cursor in 3 (the record's own example: the report of `live-run-44`, "live": `live-run-43` at index 2, the current at 1); the current testrun gone and a LATER match in 14 (the last in 12, a middle one in 2: "nightly" rests on the third match) | that testrun: its report, a new compare base, another compare page | the current testrun at its new place; else the first match |
| The same text by two roads | "kept" typed straight: `Cursor kept two` (index 4); through a state that matched nothing: `Cursor kept three` (index 3) | `Cursor kept two` / nothing | one testrun by every road |
| A walk off the current testrun, then a filter keeping the walked testrun | BACK on the current testrun (`Cursor kept three` at index 3; the walked `Cursor kept one` sits at 5) | nothing | the walked testrun |

THE COMPARE PAGE on the tip (the world of THE MEASURE: the compare
page of `Cursor kept three` with the base `Cursor kept six`): the Base
selector after "kept": the cursor on `Cursor kept five` at index 1, Enter
moving the base to it, the trigger reading "Choose the compare base run:
Cursor kept five"; the Current selector: Enter opening `Cursor kept
two`'s compare page. THE INVARIANT HOLDS on the tip: in all 105
cells and the world's `aria-activedescendant` names a listed, active
option (the old guard); the wrong is WHICH row. A POINTER TOGGLE leaves
focus on the scope button: Enter there re-toggles (measured: the URL did
not move); the cells put focus back on the quick filter first.

## 2. The cause: the cursor is a position

`active` is an index (`ref(-1)`), written by four hands: the open
(`watch(open)`: the current testrun's place in `visible` as it stands
then), the law on a list change (`watch(visible)`: the index kept; out
of range, the current testrun re-found, else 0), the keys (`move`) and
the pointer (`@mousemove="active = i"`). Every change of the list is
read through the OLD index against the NEW list.

- THE OPEN against a cold list reads the one-row list `visible` shows
  while the rows load (the current testrun's detail merged in): index 0.
  The rows land, index 0 is in range, and the cursor stays on whichever
  row is first now. Scoped, that row is the current testrun (one testrun
  per ref): the open holds there.
- THE TOGGLE is that open again: the rows are dropped, the one-row list
  (the detail known) or none shows, the rows land; index 0 is kept: the
  newest testrun. A reopen finds the current testrun in the cached rows.
- A FILTER keeps the index while it is in range: the row at that index
  is another testrun whenever a row above left the list, and a later
  match whenever the current testrun left it. Out of range the current
  testrun is re-found: the tip is index-first in range and the page's
  testrun out of it, and neither road answers "the testrun the cursor
  rested on".

The record's correction stands: the cursor keeps its INDEX; it does not
always park at 0.

## 3. The ruling: the cursor belongs to a testrun

TAKEN: THE STATE IS THE TESTRUN. THE CURSOR BELONGS TO A TESTRUN, NEVER
TO A POSITION: the open hands it the current testrun; every change of
the listed rows rests it on the testrun it rested on while that testrun
is still listed, at its place in the new list, and on the first listed
testrun once it has left the list; with no rows it rests nowhere and its
testrun is remembered. The brief's "the same run" is read on the
cursor's own testrun (at the open, the current one), never on the
page's: a walk is the reader's own move, and the next filter does not
undo it (design 1's last row).

### 3.1 The house rule, read

- THE ENGINE HAS NO CURSOR LAW. add-design-system's DESIGN.md §3.6:
  "Menu/listbox keyboard (arrow roving) is not in the primitive. The
  filter pickers keep their own roving … they adopt only TorPopover's
  open/close/outside/Esc core."
- THE PICKERS CLAMP AN INDEX. `TorGroupByPicker.vue` and
  `TorFilterPicker.vue`: `watch(flatRows, () => { activeIdx.value =
  Math.min(activeIdx.value, Math.max(0, flatRows.value.length - 1)) })`.
  Measured once, on the Test runs list's add picker (not this change's):
  "verdict" typed leaves two options ("No grouping", "Verdict"), the
  cursor on "No grouping" at index 0, and Enter applies "Group by: None";
  an ArrowDown first keeps it on "Verdict" at index 1 and Enter applies
  "Group by: Verdict".
- THE DEFECT LINKS rest on the first row: `ResultDefectLinks.vue`'s
  `onQuery` sets `active` to -1 and its `watch(options)` parks it on
  "the first pickable row".
- THE MILESTONE COMBOBOX opens WHERE YOU ARE: "keyboard flows start at
  'where you are'" (`watch(open)` pre-selects the current milestone); it
  has no law on a refilter (its cursor is not watched against its
  options; Enter's `if (opt)` guards one past the end).
- THE DETECTORS keep a selected tier while it has rows
  (`watch(tiersWithRows)`: "a tier that lost its last row falls back to
  All"): identity, for a selected value.
- THE CONSTANT is the open: a cursor starts where the reader is (the
  milestone combobox says it; the switcher's open parks on the current
  testrun). THE GAP: no host states a law for a list that changes under
  a cursor; the pickers and the switcher keep an index, the others
  never hold one across a change. This change carries the constant one
  step: the cursor's testrun is "where you are" after the open too.

### 3.2 The candidate, measured

The sites, by symbol (the patch at `~/.tmp-ci/caf-spec-tmp/candidate.patch`):

- `active` (a `ref`) is retired. `activeRunId`, a `ref` of the held
  testrun's id, is declared after `visible`, and `active` is a computed:
  the held testrun's place in `visible`, -1 while it is not listed.
  `activeId`, the options' `aria-selected` and `active` class,
  `scrollActive` and Enter's read of `visible[active]` do not move.
- `watch(open)` hands `activeRunId` the current testrun (`props.current`)
  and runs the law; the index arithmetic goes.
- `settleCursor`, run by `watch(visible, settleCursor)`, is the law: no
  rows, nothing (the id is kept); the held testrun listed, nothing (the
  derived place moved with it); otherwise the first listed testrun.
- `move` clamps as before and writes the id of the testrun at the
  clamped place; the option's `@mousemove` writes `r.id`.
- `toggleScope`, `loadPage`, the rescope, project and visibility
  watchers, `retry`, `pick`, `close`, the template's roles and names,
  the CSS: untouched.

MEASURED AFTER, the same probes on the same port: the spectrum's 105
cells keep the law in 105 (the current testrun under the cursor wherever
it is listed, the first match wherever it left: Enter opens that first
match in 60, nothing in 45); the toggle rests on the current testrun in
105 (10 on the tip) and Enter stays quiet in 21 of 21 cells; the world's
7 filter cells (4 broken on the tip) and its 6 roads rest on the law's
testrun (the walked testrun kept at its new place: `Cursor kept one` at
index 5); the descendant names a listed, active option everywhere. THE
UNIT TIER (the real spec file plus one describe, a scratch copy never
committed, run by hand): the 26 standing cells and the 13 new ones
green, 39 of 39.

### 3.3 The candidates against each other

"Kept" typed over the world with the current testrun (`Cursor kept
three`) at index 4; the walks: ArrowDown onto `Cursor kept two`, twice
onto `Cursor kept one`, and Home onto the first row.

| Candidate | The current after "kept" | The toggle | The walked testrun kept by the filter | The walk to the first row, then dropped | The roads | The cold open, detail unknown | The pointer |
|---|---|---|---|---|---|---|---|
| NOW (the tip) | `two` at 4 | newest at 0 | undone (`three` at 3) | `six` at 0 (the first match, by the index) | two testruns | the current | moves |
| A, the testrun as the state (TAKEN) | `three` at 3 | `three` at 4 | `one` at 5 | `six` at 0 (the first match) | one testrun | the current | moves |
| every change to the first row | `six` at 0 | `six` at 0 | `six` at 0 | `six` at 0 | one testrun | the first row | moves |
| the page's testrun first, else the first row | `three` at 3 | `three` at 4 | `one` at 5 | `three` at 1 (the page's testrun) | one testrun | the current | moves |
| the held testrun cleared when the list empties (the law then rests the first row) | `three` at 3 | `three` at 4 with the detail, the first row without it | `one` at 5 | `six` at 0 | the road through nothing to `six` at 0 | the first row | moves |
| the index as the state, the held testrun beside it (NOT BUILT) | as A, by construction | as A | as A | as A | as A | as A | as A |

(`three` is `Cursor kept three`, the current testrun; `one`, `two` and
`six` its world's other testruns.)

The rows after the first were run as mutants of A in the unit tier
(design 4); the tip's row is design 1.

### 3.4 What stays

The open's law (a reopen and a scoped open: 105 of 105 on both trees);
the keys' clamping and their reads (ArrowDown from the cursor's row, End
on the last, Home on the FIRST option, never on the current testrun);
Enter's meaning (`pick`: quiet on the current testrun); the close paths;
the roles and names of the row semantics' U2 and U3; the U1 words rule
(it follows `.rs-opt.active`); the scope's memory across opens; the
filter's fields; Load older runs (rows land below a kept testrun).

### 3.5 The order

No file and no requirement block shared with the two changes in flight
at `9dbc4028` (`fix-named-card-keyboard-walk`: the filter, its spec
cells, its own journey file, the query-builder block;
`fix-switcher-overflow-tab-trap`: the engine, its spec cells, its own
journey file, the design-system block). Either order lands.

## 4. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, the report's trail switcher at 1440 with a fine pointer, the journey's own world (tasks 4.1) | the scope toggled, an Escape, a reopen: the cursor on the current testrun (third of five); "kept" typed a letter at a time: still on it, at index 1 (`aria-activedescendant`, alone under `aria-selected`); Enter: the URL unchanged, the panel closed | THE TIP: the cursor on `Kept two` at index 2, Enter opening it; every change to the first row: `Kept six` at index 0 |
| 2 | journey, the compare page (the testrun `Kept three`, the base `Kept six`), both selectors | "kept" typed: the Base selector's cursor on `Kept six` at index 0 and the Current selector's on `Kept three` at index 0; Enter in each: `?base=` and the page's testrun unchanged | THE TIP: `Kept two` under both cursors; the base moves, the page opens `Kept two`'s compare |
| 3 | journey, the report | "passed" typed (the current testrun failed: out; four stay): the cursor on the first match; Enter opens it | THE TIP: the third match at index 2; the page's testrun first: n/a (it is out) |
| 4 | journey, the report | the scope toggle, read at once: the cursor on the current testrun at index 2; focus back on the quick filter; Enter: the URL unchanged | THE TIP: `Dropped seven` at index 0, Enter opening it; every change to the first row |
| 5 | journey, the report, two walks | ArrowDown onto `Kept two` (index 3), "kept" typed: the cursor on `Kept two` at index 2; ArrowDown twice onto `Kept one` (index 4), "kept" typed: the cursor on `Kept one` at index 3; Enter opens the walked testrun | THE TIP: `Kept one` at index 3 on the first walk (the index kept, the row below the walked one) and BACK on `Kept three` at index 1 on the second (the index past the list's end, the page's testrun re-found); every change to the first row: `Kept six` (the page's-testrun-first candidate keeps a walked testrun that is still listed: it differs on the first row's walk alone, pin 6) |
| 6 | unit, `reportV3RunSwitcher.spec.ts`, a new describe: the kept testrun at once and typed, the typo's road, the first match, the walked testrun, the empty road, the cleared filter, the walk to the first row then dropped | the law's testrun at each step, Enter's pick read off `emitted('select')` | THE TIP: five cells red; every change to the first row: five; forgotten when empty: two; the page's testrun first: one (the walk to the first row) |
| 7 | unit: the toggle (the detail known and unknown), the cold open (the detail known; and no ref scope, no detail, a current testrun named: the compare page's guidance-row selector) | the cursor on the current testrun at its place | THE TIP: two red (the toggle with the detail, the cold open with the detail); every change to the first row: four; forgotten when empty: two; the open's hand dropped: one (the guidance row's road) |
| 8 | unit: the pointer (`mousemove` on a row, then ArrowDown, End, Home, Enter) and the invariant (after every filter, clear, empty state and toggle: one selected option and the descendant naming it, or none) | the pointer's testrun held; the invariant | the template still writing an index: the pointer's cell |
| 9 | the UI pairs | the report's trail switcher after "kept" at 1440 in both themes and at 390: the fill on the current testrun's row (`shots/before-*` are the BEFORE) | none (evidence) |

THE UNIT TIER, RUN: the 13 cells of pins 6 to 8 are green on the
candidate with the 26 standing cells (39 of 39); on the tip seven red
(the kept testrun at once and typed, the first match, the walked
testrun, the cleared filter through its narrowing step, the toggle with
the detail, the cold open with the detail) and six hold (the empty road,
the toggle without the detail, the pointer, the invariant, the walk to
the first row, the cold open without the detail). THE MUTANTS of the
candidate, each restored: every change to the first row reds nine cells;
forgotten when the list empties reds four; the page's testrun first reds
one; the template's index write reds one; the open's hand dropped reds
one (`logs/pins-{candidate,tip,mutants}.log`). A4: the mechanics are
the implementer's; ten hazards to honour. (1) ONE TESTRUN PER REF: the
scoped list is the current testrun alone; a unit world gives every row
its own ref (a two-row lineage is a state the product cannot reach). (2)
THE ROAD to every testrun in the unit is the journey's: the toggle, a
close through the engine's exit fade, a reopen; a cell that filters right
after the toggle reads the toggle's defect on the tip, not the filter's.
(3) A POINTER TOGGLE leaves focus on the scope button: a journey cell
puts focus back on the quick filter before Enter. (4) THE QUICK FILTER
matches the id and the ref too: the world's refs share no letter of the
filter's words (a "k" matched every row of the world through its
refs, which all carried the letter). (5) jsdom fires one input event per `setValue`: the typed road
is a sequence of them; the journey types for real. (6) A COMPUTED
ASSIGNED IN A TEMPLATE is a silent no-op in a production build (a
warning in development only): the pointer's cell dispatches a real
`mousemove`. (7) `vue-tsc -b` type-checks the tests: the pins' helpers
are typed (the awaited wrapper, the mock's params with their arrays) or
the web build reds (measured: the first draft red it). (8) Every read
settles after Vue's flush (`flushPromises` in the unit; in the journey
ONE fact waited by a soft web-first assertion, never a fixed sleep:
`journey-battery`'s "A journey waits on a stable fact"). (9)
The compare selectors are found by their accessible names inside
`.cv-actions` (the shell's trail carries a switcher on the report alone).
(10) The journey makes its own world through the public API (one ref per
testrun) and states it by facts read before each cell (the rows' order).

## 5. Found on the way, flagged to the master, NOT absorbed

(a) THE GROUPING PICKER's ENTER AFTER A MATCHING SEARCH applies "No
grouping" (design 3.1's cell, measured on the tip): the pickers' law,
the master's "pickers' combobox laws" spec (opened 15:11, port 8929).
(b) THE PICKERS' CLAMP keeps an index across a search (design 3.1, by
reading): the same class as this finding, the same spec's. (c)
`MilestoneCombobox` has no law on a refilter (by reading): a cursor past
its narrowed list makes Enter a dead key there (its guard), never a
wrong pick. (d) A POINTER TOGGLE of the scope leaves focus on the scope
button (design 1): the platform's own; a note for the Tab trap's UI
review, no finding.

## 6. Not taken (with the why)

- **Every change to the first row** (the ARIA combobox's list
  autocomplete): it takes the cursor off the current testrun whenever a
  narrowing removes a row above it (the record's own example would rest
  it on `live-run-45` after "live") and undoes a walk.
- **The page's testrun first.** Once the cursor's testrun has left
  the list it jumps back to the page's testrun wherever that one sits,
  not to the first match (pin 6's walk to the first row).
- **A hand of the current testrun in `toggleScope`.** Equivalent on
  every state the product reaches (the scoped list is the current
  testrun: the held testrun at the toggle IS the current one; measured:
  the toggle's cells green without it): a line no pin can red.
- **The index as the state, the held testrun remembered beside it.**
  The same outcomes by construction, two states to keep in step at four
  hands against one.
- **A law in the engine.** The engine disowns roving (§3.6); its hosts
  differ (the pickers clamp).
- **The pickers.** Not this change's zone: the master's spec.

## 7. Zones, docs and the landing order

FOUR ZONES. Z1 `web/src/components/report/RunSwitcher.vue` (`activeRunId`
and the derived `active`; `settleCursor` and its watch; the open's
hand; `move`; the option's `@mousemove`; the header's KEYBOARD paragraph
and the state's comment). Z2 `web/tests/reportV3RunSwitcher.spec.ts`
(pins 6 to 8: a new describe). Z3 `web/tests/journey/run-switcher-cursor-after-filter.e2e.ts`
(pins 1 to 5: new). Z4 the spec block
(`openspec/specs/web-ui-reports/spec.md`: this change's MODIFIED block at
the landing; cut from the main spec at `9dbc4028`: its 171 lines kept in
order, 138 added, the law 25 and the scenarios 111 and two blank lines,
none dropped). NOT TOUCHED: `TorPopover.vue`, `TorPopover.spec.ts`,
`TorGroupByPicker.vue`, `TorFilterPicker.vue`, `TorFilter.vue`,
`torFilter.spec.ts`, `TorFilterValueStep.vue`, `layers.ts`, `base.css`,
`tokens.css`, `web/styleguide/*`, `web/STYLEGUIDE.md` (no line of it
states the switcher's cursor law: nothing falsified), `web/tests/designLaw/*`
(the ratchet's lists stay empty), the styleguide section and its
baselines (no pixel moves: the fill is the same on another row). DOCS:
the block is the doc (rule 5), with the component's header comment. WEB
SURFACES for the landing's gates (the token lint and the LAW specs by
file): the report's trail switcher, the compare page's two selectors.
THE ORDER: none (design 3.5). The spec lane's clone carries no product
change: the candidate is a patch under its tmp directory.

## 8. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: sonnet, a fresh context (product code: a component's state), by
mutation (A9). The UI review: opus (rule 2's tier for UX), in parallel
on one commit (A10), on a live server: the report of a testrun that is
not the newest, the toggle, "kept" typed (the fill on the current
testrun's row at 1440 in both themes and at 390), Enter quiet; the
compare page's two selectors likewise; a walk then a filter (the walked
testrun kept); the BEFORE and AFTER pairs (`shots/before-*` and
`shots/after-*`).
