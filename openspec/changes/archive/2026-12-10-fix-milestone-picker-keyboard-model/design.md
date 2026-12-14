# Design: fix-milestone-picker-keyboard-model

Basis: the master's brief of 2026-12-10 ("THE FINDING (P2; the listbox
hosts' spec review, risk 5): the MILESTONE PICKER's keyboard model: its
open lands focus on the panel rather than on its field, and its options
are ALL tab stops ... rule the model (the open lands on the search; the
options roving by the arrows, no Tab stops; a named cursor)"), THE
RECORD: `_work/briefs/spec-review-fix-listbox-hosts-kind.round1-opus.md`,
its risk 5 (queue ONE change: "the open's landing via the engine's own
option, the options off the tab order behind `aria-activedescendant`,
the attach picker's shape; it is engine-adjacent, so the engine's owner
reviews it"), against HEAD `d048ecb4`. THE CODE: `MilestoneCombobox.vue`
(`onOpen`: `await nextTick()` before `searchEl.focus()`; `cursor`, an
index; `onKeydown` on the field alone; the template's `button[role=option]`
rows, no `tabindex`; `watch(open)`'s pre-select); `TorPopover.vue`
(`openNow`: `emit('update:open')`, then `nextTick(() => panelEl.focus())`;
`onPanelKeydown` = K3 and K4; `focusPanelStart` and `onTriggerKeydown` = K5;
`tabbablesIn`). THE LAWS: design-system "The popover keyboard contract"
(K2 to K5, the scroller step), "Grouping levels are one primitive" (THE
SEARCH NAMES ITS CURSOR, THE CURSOR BELONGS TO A ROW) and "The milestone
picker's panel is a dialog over its list"; web-ui-query-builder (the filter
picker's four combobox laws); web-ui-reports (THE CURSOR BELONGS TO A
TESTRUN); analytics "Membership derivation with manual precedence" (a
manual assignment is the one a Re-derive never moves); the WAI-ARIA
combobox pattern (the field holds focus, the list owns no tab stop, the
field names the cursor).

THE MEASURE (the skill's rules, on a clone). `~/.tmp-ci/mpk-spec`, branch
`mpk-spec`. ONE TREE built by the web recipe's own steps by hand (no
install; under the compile slot): `d048ecb4` (THE TIP), served on
127.0.0.1:8964 with a fresh sqlite database and its own fs store, the demo
seed and the journey extras, and the probe's own world through the public
API (one testrun with two results; eight open milestones by a stamp, so
with the seed's two the list overflows its 264 px box at both widths).
THE BROWSER: Playwright 1.64.1's Chromium 156.0.8078.4 (HeadlessChrome),
axe-core 4.14.1; Chromium is the only browser engine installed here. THE CANDIDATES were
emulated in the page on the tip (no product file edited): the rows given
`tabindex="-1"` and ids, the field the combobox's attributes, an observer
keeping the descendant and the selection on the tip's own `.hi` row.
Probes, logs and shots under `~/.tmp-ci/mpk-spec-{logs,tmp}/`; the server is stopped by its recorded pid.

## 1. The defect, measured on the tip

At both widths (1440 with a fine pointer, 390 with touch), on the report head and, in light, on the unassigned
runs lane: the landing, the Tab order, Escape, axe and the closed trigger in both themes; the cursor, the keys and the assigned run in light.

| | THE TIP (`d048ecb4`) |
|---|---|
| The landing | a click, a tap (390), Enter, Space: the focus CALL ORDER is the field, then the panel; focus rests on `div.tor-pop[role=dialog]`, which matches `:focus-visible` and paints no ring (`outline: none`); the field focused after the same open wears the inset house ring (`rgb(4, 108, 115)` light, `rgb(39, 202, 133)` dark). The house pickers read the panel, then the search (the grouping picker, the filter picker, the run switcher: measured) |
| From the landing | ArrowDown twice, Enter: the cursor, the run's assignment and the panel unmoved; Escape returns the trigger |
| The Tab order | Tab from the trigger enters the field (K5); then EVERY option in turn (10 rows: 11 Tabs to leave; 12 with the clear row), out on the pane tab "Tests" (the lane: the next row's run link), no layer left; Shift+Tab from the field closes on the trigger (K4) |
| On an option | the arrows and the letters dead ("mpk" typed: the field empty, the list unmoved); Enter commits the row it stands on |
| The cursor | a fill alone: no combobox role, no descendant; `aria-selected` names the run's assignment while the fill is Enter's row |
| Across a search | an index: off the list in 3 of 4 cells (no fill, Enter quiet); in the 4th on the row that took its index (m4 became m3) |
| An assigned run | FIRST open (the lazy list): the cursor on the clear row, and Enter on the field, reached by Tab, CLEARS the assignment; SECOND open: on the current row |
| axe over the panel | zero violations, 90 rules, the list overflowing; `color-contrast` incomplete on the rows the scroller clips |
| The closed trigger | ArrowDown opens nothing |

## 2. The cause

THE LANDING's ORDER. `TorPopover`'s `openNow` emits `update:open` and THEN
queues its own K2 call. The picker's `onOpen` runs inside that emit and
awaits a tick before `searchEl.focus()`: its continuation is chained on
the flush promise FIRST, the engine's callback second; both run after the
flush (the panel is mounted by then: measured), the engine's last. The
house pickers land from a WATCHER on the open, whose callback runs inside
the flush and chains its call after the engine's.

THE ROWS are `button[role=option]` with no `tabindex`: natively in the Tab
order, and the engine's `tabbablesIn` counts them (`button` is its
selector): the field is the first of eleven, so Tab from it is the
browser's own walk. The fill is the cursor's only voice: `onKeydown` rides
the field, so on any other element the keys are dead.

THE CURSOR is an index. The `watch(open)` pre-select reads the options
before the lazy list has answered (the first open: -1, so 0, the clear
row); a search keeps the index though the list under it changes.

## 3. The ruling: the field holds focus, the arrows walk the options, the field names the cursor

- 3.1 THE LANDING is the picker's own, in the house's shape: `onOpen`
  keeps the state reset and the lazy load; the focus call moves to a
  watcher on the open, queued after the engine's K2. THE ENGINE DOES NOT
  MOVE and its contract's clause does not move: K2 moves focus INTO the
  panel; where in the panel is the host's (three house pickers land on
  their search under the same clause). No engine option exists today
  (`focusOnOpen` is the layer stack's, false for every popover).
- 3.2 THE ROWS keep their button and take `tabindex="-1"` and a row id;
  the field is the panel's ONE tabbable control: K3 closes at the field
  (Tab lands after the trigger), K4 at the field (the trigger), K5 enters
  the field. THE LIST carries no `tabindex`: under the contract its
  scroller is never reached (measured with the engine's Tab clauses
  stopped, the platform's own Tab rests on it: the scroller law's domain).
- 3.3 THE FIELD is the combobox (`role`, `aria-autocomplete="list"`,
  `aria-controls` the listbox's id, `aria-expanded` by the list's
  existence, `aria-activedescendant` by the cursor) and the cursor's row
  is the one selected option. Measured under axe 4.14.1: a descendant
  naming an absent id, and `aria-controls` naming an absent list under
  `aria-expanded="true"`, read `aria-valid-attr-value` critical; under
  `aria-expanded="false"` the kept reference passes; the attributes on a
  plain input read `aria-allowed-attr` critical; a combobox without
  `aria-expanded` reads `aria-required-attr` critical: the set is whole.
- 3.4 THE CURSOR is an option or nowhere, its index derived. HOME is the
  run's own row (the current assignment's option where listed), NOWHERE
  for a run that shows no assignment or whose milestone is not listed.
  The settle runs on every change of the options (its option while
  listed; else, under a search, the first milestone matched, else the
  create option; else, at rest, home or nowhere): the clear option is
  never taken by the search's own hand. The arrows wrap; from nowhere
  ArrowDown takes the first listed option, ArrowUp the last (ArrowUp's
  last is the run switcher's and the WAI-ARIA combobox's shape; the
  grouping picker takes both arrows from nowhere to its first row — a
  split this picker does not follow, flagged to the master with it).
  LISTED means RENDERED under the listbox (the run switcher's
  `settleCursor`: with no rows the cursor rests nowhere): the template
  renders the listbox in its last branch alone, so while the list loads and
  on its error the options hold an assigned run's clear option or a typed
  name's create option with no row under the panel, and there the cursor
  rests nowhere, the arrows and Enter are quiet, and the settle runs when
  the listbox appears (the create row of a name typed on the empty note);
  RECORDED: after a failed load Enter is quiet, where the tip's `onKeydown`
  commits `options[cursor]` by index, a typed name's create option blind,
  and a reopen retries the load through `ensureLoaded`.
- 3.5 ENTER commits the cursor's option and closes; nowhere, it is quiet;
  a REPEATED keydown is quiet. WHY THIS IS THIS CHANGE's, not the tip's
  own: the landing makes Enter-at-open ONE key where the tip needed a
  Tab first. Measured on the tip: Enter on the field at an assigned run's
  first open CLEARS the assignment, at an unassigned run's open it
  assigns the first milestone, and a keydown with `repeat` set, dispatched
  on the field as the landing puts it, commits the row under the cursor
  (the key held from the trigger, which fires its click on keydown).
  Under the model an assigned run's Enter-at-open re-writes its own
  milestone (the manual law: a derived assignment becomes manual by a
  pick, and by nothing else; so Enter on the current row stays a pick);
  an unassigned run's is quiet.
- 3.6 THE PRESS: a pointer press on the picker's content but the field keeps
  the field's focus (measured on the tip and under the model alike: a press
  on the gap between two rows rests focus on the engine's panel, where no
  key acts; Tab there returns to the field). The law's zone is the HOST's
  content, `.mst-pop` (its 8 px padding and its 8 px gaps: the space
  between and around the list and the notes); the content root's own press
  is where the default focus move is prevented. The engine panel's 12 px
  ring around the content (`.tor-pop`'s own padding) is the engine's and
  untouched: a press there rests focus on the panel, and one Tab returns to
  the field (the engine's doc: the host never reaches for the card).

## 4. The candidates, measured on the tip's build

| Candidate | Measured | Verdict |
|---|---|---|
| C1, the model (emulated) | the panel's tabbables: the field alone; Tab from the field: closed, no layer, on "Tests"; K5 and K4 hold; nine ArrowDowns: the descendant names "Sprint 43" with the selection, the list scrolled (64 px at 1440, 194 at 390), the tenth wraps; axe ZERO with the overflowing list at both widths, with the create row alone and with the cursor nowhere; a row's click commits and the trigger holds focus after | TAKEN |
| C2, roving tabindex (the cursor's row `tabindex="0"`) | Tab from the field rests on the cursor's row (a stop inside the list); letters typed on the row go nowhere; the arrows dead on the row | NOT taken |
| C3, a bare `li[role=option]` (the run switcher's, the attach picker's row) | by reading: the landed sentence "options ARE the row buttons" and fix-listbox-hosts-kind's cells rewritten; the attach picker's inner button reds `nested-interactive` | NOT taken: C1 is one attribute on the landed shape |
| C4, the engine's K2 landing (the tip) | the keys dead on the panel | the defect |

## 5. Pins and the mutants that red them

| # | Tier | The pin | Red (the mutant) |
|---|---|---|---|
| 1 | journey, 1440 and 390 touch, both themes; the lane at 1440 | the landing by a click (a tap at 390), Enter and Space: focus on the field, the ring after a keyboard open | the landing call moved back into `onOpen` |
| 2 | journey, the list overflowing; unit | Tab from the field closes and lands on the first tabbable after the trigger (a fact read while open); Shift+Tab closes on the trigger; Tab from the trigger enters the field; the engine's reader finds one tabbable in the panel | an option's `tabindex` dropped |
| 3 | journey and unit | the combobox's set; the descendant equals the one selected option's id and moves with the cursor and the hover; absent with the cursor nowhere; axe zero in each state | the descendant dropped; the descendant naming a row that left the list (axe critical); `aria-selected` on the pick's row |
| 4 | journey and unit | an assigned run's FIRST open (a deferred lazy answer in the unit): the cursor on the current row, Enter writes that milestone and closes; an unassigned run's open: nothing named, Enter quiet | the home dropped to the first row (the assigned run is cleared, the unassigned assigned); the settle bound to the open alone (the tip's watcher) |
| 5 | journey and unit | a search typed and cleared a letter at a time: its option at its new place, else the first matched, else the create option (Enter creates and assigns); never the clear option | the settle dropped (the index kept) |
| 6 | journey and unit | from nowhere ArrowDown takes the first, ArrowUp the last; the walk wraps; the cursor's row scrolled into view; a keydown Enter with `repeat` set is quiet | the wrap dropped; the repeat guard dropped; the scroll dropped |
| 7 | journey and unit | a press on the list's own box and on the content's own padding beside it keep the field's focus; a row's press commits and closes | the press's default restored |
| 8 | unit; the journey's empty state | no listbox under the panel (loading, a failed load, an empty project): `aria-expanded="false"`, no descendant, none selected, Enter quiet; the arrows and a typed letter in an assigned run's first load and after a failed one (the clear and the create option held, no row rendered): the cursor nowhere, nothing named, the assignment untouched; the create row raised on the empty note by a typed name: named, the one selected, Enter creates and assigns | `aria-expanded` pinned true; the settle dropped (the create row raised on the empty note stays unnamed: none selected, Enter quiet); the cursor bound to the options alone (ArrowDown in an assigned run's first load rests it on the unrendered clear option and Enter CLEARS the assignment; a letter typed in the load names a row not under the panel: `aria-valid-attr-value` critical) |
| 9 | unit (guards, green on the tip) | the lazy fetch law; pick, create, clear, 409 and 404; the dialog over one named listbox and K5 (fix-listbox-hosts-kind's cell) | none |

A9: the mutants run on the shared caches and are logged, each restored. A4:
the mechanics are the implementer's; eleven hazards to honour. (1) jsdom
walks no Tab: the unit cells dispatch the keydown ON the field and read
`defaultPrevented` and the panel after the fade; the landing cell reads
`document.activeElement` after the click (the outcome, never the order).
(2) The home must run when the lazy answer LANDS (a watcher on the
options' keys): the tip's pre-select ran before the rows existed. (3) The
descendant is ABSENT with the cursor nowhere and `aria-expanded` is false
with the list absent: axe critical otherwise. (4) The cells compare the
descendant's VALUE with the selected option's id (a relation), never a
literal index: the row ids stay by index (the grouping picker's residual).
(5) The journey makes its own world through the public API and removes
it; every cell reads its facts first (the options and their order, the
run's assignment, the list's overflow). (6) Every read settles past Vue's
flush and the exit fade. (7) The gap pressed is read from the first two
rows' boxes (2 px at 1440). (8) The repeated Enter is DISPATCHED with
`repeat: true` (Chromium's auto-repeat cannot be timed). (9) The Enter
cells write on the journey's own run and reset it through the API. (10)
The standing cells of `milestoneCombobox.spec.ts` stay green as they are
(a `tabindex="-1"` button still clicks; ArrowDown then Enter on one
milestone commits it). (11) The listbox's existence is ONE computed, the
template's own condition, read by the settle, the arrows, the descendant
and `aria-expanded`, so no two of them disagree.

## 6. The kin hosts, by reading and by measure

The grouping picker and the filter picker carry the cursor laws this change applies, and their
rows ARE Tab stops (measured: 4 of 10 and 11 of 17 tabbables in their panels are option
buttons); the run switcher's and the attach picker's rows are bare list items (none a stop).
This picker takes the first group's row and the second's Tab order. None of the three is edited.

## 7. Found on the way, flagged to the master, NOT absorbed

(a) THE GROUPING AND FILTER PICKERS' ROWS ARE TAB STOPS (measured): the
same oddity, outside this change's zones. (b) ARROWDOWN ON THE CLOSED
TRIGGER opens nothing here; the run switcher's, the attach picker's and
the grouping default trigger's open by the slot's `pin` (the levels' add
trigger and the filter's add action do not): the house is split, so no
entry is ruled here. (c) THE CLEAR ROW IS FIRST at rest (the tip's list):
one ArrowDown and an Enter from nowhere reaches it; not reordered (a
pixel move). (d) THE RETAKE PATH LANDS ON THE PANEL in every search-first
host (measured: this picker, the grouping picker, the run switcher): a
re-click on the trigger inside the 120 ms exit fade takes the engine's
retake branch, which focuses the panel and emits no `update:open`, so no
host's landing runs: the engine's owner's. (e) A HELD ENTER on the
grouping add picker commits its none row by reading (its open lands on
its search with the cursor on "No grouping"; its Enter reads no repeat
flag): the guard of 3.5 is this picker's alone. (f) THE ENGINE's DOC has
no line on a host's own landing's order (`web/styleguide/TorPopover.md`):
a doc micro. (g) ON A PHONE the field's focus on a pointer open raises
the software keyboard, as every house picker's does; the engine's resize
rule repositions without closing; unmeasurable in emulation. (h) THE
RETAKE PRESUMES AN OPEN HOST (by reading, unmeasured): a close the host
begins by its own model (this picker's `close` after a pick) leaves the
host's `open` false through the fade; a re-click on the trigger inside
it takes the branch of (d), which clears the engine's closing flag and
emits nothing, so the panel hides (`:show` falls with both flags false)
while its layer is retaken, and the trigger's next click pins the hidden
panel until an outside press or Escape runs the exit fade over it and
pops the layer. The engine's owner's, with (d).

## 8. Not taken (with the why)

- **An engine option for the landing.** No host needs one that the house
  shape does not serve; the one path it would serve, the retake (7d), is
  the engine's own change and touches every host's K2 pin.
- **C2 and C3.** A Tab stop in the list and typing dead on the row; the
  landed shape rewritten (design 4).
- **The ArrowDown entry, Home and End.** Not in the finding; the house is
  split (7b); Enter and Space open the trigger (WCAG 2.1.1 met).
- **Enter quiet on the current row (the run switcher's law).** It would
  close the only road by which a derived assignment becomes manual.
- **The home at the first row for an unassigned run (the tip's).** Enter
  at open would assign the newest milestone (measured on the tip).
- **A current-row mark for assistive technology.** The trigger's name
  tells the pick, as in the grouping picker.

## 9. Zones, docs and the landing order

FOUR ZONES. Z1 `web/src/components/milestones/MilestoneCombobox.vue` (the
landing, the row shape, the combobox's attributes, the cursor's state,
home and settle, the keys and the press guard, the comments). Z2
`web/tests/milestoneCombobox.spec.ts` (the unit cells, beside the standing
ones). Z3 `web/tests/journey/milestone-picker-keyboard-model.e2e.ts`
(new: the journey's cells). Z4 the spec block
(`openspec/specs/design-system/spec.md`: this change's MODIFIED block, cut
from the main spec at `d048ecb4`: its 38 lines kept, none removed). NOT
TOUCHED: `TorPopover.vue`, `TorPopover.spec.ts`,
`layers.ts`, the other pickers, `listbox-hosts-kind.e2e.ts` (its milestone
cell holds under the model: the dialog, the one listbox, K5, the scan at
zero), `web/styleguide/*`, `web/STYLEGUIDE.md` (no line names the picker's
keys), `DESIGN.md`, tokens and CSS (no pixel moves: the picker closed is
unchanged; open, the ring moves from nothing to the field). DOCS: the
block is the doc (rule 5). WEB SURFACES for the landing's gates: the run
page's report head, the Milestones page's unassigned lane. THE ORDER: no
change is open at `d048ecb4`; should one open on Z2 or on the block before
this lands, this change lands after it and re-cuts the block there.

## 10. The review tiers

The spec review: opus, round 1 (A6; re-check rounds on sonnet). The code
review: sonnet, a fresh context (product code: a component's keyboard
model), by mutation (A9), with the landing's order read against
`TorPopover`'s `openNow` (the engine-adjacent read the record asks for).
The UI review: opus (rule 2's tier for UX), in parallel on one commit
(A10), on a live server with the journey's world: the open by keyboard at 1440 and at 390 in both
themes (the ring on the field: THE MEASURE's `shots/tip-pointer-open-*` are the BEFORE,
`shots/c1-open-*` the emulated AFTER), the arrows in an overflowing list, Enter on the current
row, a search to the create option.
