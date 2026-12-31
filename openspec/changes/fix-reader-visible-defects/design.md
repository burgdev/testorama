# Design: fix-reader-visible-defects

Measured on `main` `b46995f5`, 2026-12-31. The binary was not built here (the web slot was held for
ten minutes by another lane): it is the landing check's, built at `0460eac2`, whose tree outside
`openspec/` equals this base (sha256 `693c2ac7…1b7c6a`). One server without sign-in, over a copy of
the journey world; Chromium. An "after" figure is the cure injected as CSS over that build; items 1
to 4, 7 and 9 have no after yet. Tools, logs and shots, all git-ignored:
`_work/shots/fix-reader-visible-defects/` (`tools/*.mjs`, `logs/`, `shots/`, each shot's sha256 in
its log).

**The standing rule of the class**: a page states nothing it has not read (`web-ui-shell`). Items 1
to 4 break it in words, 5 and 6 hide a control, 7 and 9 drop a key.

## Item 1. The tree's root answers

**Mechanism.** `ResultsTree` guards a node that matches nothing with a 404 `tree-node-not-found`, in
two places: the defect grouping's check and the `found` loop of the others. Neither asks whether a
node was named, so the ROOT with no matching row fails too. In `ResultsTreeSidebar`, `load` throws
at `fetchLevel('')`, before anything is cleared: the message goes to `.tree-error`, and the rows of
the former filter stay under it.

**Measured** (`i1.log`). A run of 8 passed results, Flaky pressed, at 1440 and 390: `404`, the alert
`node "" matches no results under group_by=suite with this filter`, and all 8 rows still there. A
run with no result shows the same alert with no filter at all, over "no grouped results for this
testrun". The roads are Flaky, Retry, a status capsule, a typed or saved filter, and a run that has
just started. The record named the Failures verb: it is not drawn on a run with no failure.

- **R1. The root is exempt from both checks.** It answers 200 with what `groupTree` already returns
  for no rows: `children` empty, `results` 0, `levels` named. A named node keeps its 404 (three Go
  tests pin it) and so does an unknown or invisible run, which fails earlier. The route's description
  in the OpenAPI document says it: the root always answers 200, a named node that matches nothing 404.
- **R2. The note's words.** Under a filter, the flat list's own: "No results match: clear a filter or
  the search." With none: "No results in this test run."
- **R3. An empty root under a filter prunes no open group, whoever asked for it**: the filter's
  change, or a live wave behind it. `retainLoadedState` would read "nothing is present" and forget
  every group the reader opened, so one press of Flaky and one back would close the tree. Until now
  the 404 threw before the prune, so no wave did it either. Every other answer prunes as today. A
  reader who had closed every group gets the first load's expansion back: accepted.

Refused: the client reading the 404's code and drawing the note. It leaves a failed request in the
console, breaks the journeys' own guard (`clean` reds on any answer of 400 or more), and leaves the
terminal UI, which reads the same endpoint, with the raw words. With R1 it shows "0 results".

## Item 2. The base menu lists what was read

**Mechanism.** In `CompareModeView` "Set as base" starts a new walk. `allRows` holds that walk's
pages; `readRows` keeps every row any walk read, and names the trigger. The menu reads `allRows`
alone. `readRows` is a plain map, never cleared, not even on another defect.

**Measured** (`i2.log`). 52 matches; page 1 has 51 rows. At rest the menu lists 53 options, the base
marked. After a base from page 2, with the new walk on page 1: the trigger names it, the menu lists
51, none marked, that run absent; the same at 1440 and 390.

- **R4. The menu lists the union** of the loaded matches and the matches of `readRows`, one entry a
  run, newest first, each under its own test name, the base marked. No request is added. The brief
  offered a mark on the gap instead; the rows are already in memory, so the list can be whole.
- **R5. Nothing from memory while the new walk is unread** (`delta` null): J2 of
  `compare-base.e2e.ts` pins it.
- **R6. The memory belongs to one project and one defect** and goes when either changes. Without
  this R4 would list a former defect's runs. A menu computed from the map needs a reactive read of it.

Named residual: a `?base=` link to a run on a page never read stays a bare "Base" and is not listed.
The view has not read it; its walk's next page names it.

## Item 3. The Overview under a search or a filter

**Mechanism.** The feeds behind `DefectsOverview` carry the bar's terms; its totals are whole-set.
It compares the two as if both were whole.

**Measured** (`i34.log`), 4 open defects. A miss, by `?q=` or `?filter=` alike: "No open defects:
confirm a suggestion and it lands here.", "showing the 0 most recent of 4 open defects." and "Oldest
open -", beside "Open 4". One hit: "showing the 1 most recent of 4 open defects.", false too: one
matches. `?cat=` narrows nothing in the Overview.

- **R7. A `narrowed` prop**, true while the bar holds a term, and after it is gone until a read
  without one has painted its rows (the re-read starts 300 ms after the press); R8 and R9 read the
  same prop: "No open defect matches." / "No closed defect matches."
- **R8. No "most recent of" note under a term, hit or miss.** The brief asked for none at 0; the hit
  is the same false sentence.
- **R9. "Oldest open" leaves under a term**, as it already does for `refused`: it would name the
  oldest MATCH. The counts stay: they are the project's.

## Item 4. `?q=` stands in the bar

**Mechanism.** `useDefectsRoute` reads `q` from the address, and the feeds and the client's text pass
narrow by it; no control shows it. Nothing in the app writes it any more: only an old link has it.

**Measured** (`i34.log`, `i4-wire.log`). `?q=journey`: 3 rows, an empty bar with its placeholder, a
head that says "12 defects".

- **R10. The address's `q` is folded into the filter as it is read**: one `title~='…'` term, the
  value kept as one phrase, after the existing filter, which is bracketed when it holds a top-level
  or. A blank `q` adds nothing. The value is quoted by `quoteValue`.
- **R11. No rewrite on arrival; the first write of the filter drops `q`.** Else a reload after
  taking the term off would bring it back.
- **R12. `q`, `setQ` and the `search` pass retire** from `useDefectsRoute` and `DefectsView`.
  `RegistryLane` declares `search` as required, so the view passes it the empty string until the
  prop goes.

**This differs from the record's cure** (a removable search token beside the bar): it is the ruled
fold (Q1). The record held that a fold would narrow more than `q`. Read here it does not: the server
gives `?q=` and `title~=` the same `LIKE`, and the client's text pass reads the same text with the
same case fold (`rowSearchText`, `matchesTitleChains`), so suggestions and mutes stay. On the wire
`journey`, `JOURNEY` and `second group` answer alike in both forms. One difference: `%` and `_` in a
link are wildcards under `q` and letters in a term (`group%pin`: 1 and 0). The fold needs no new
control, and "One bar" (`web-ui-defects`) stands. `?q=` on the API does not change.

## Item 5. The quick filter's key field

**Mechanism.** `.var-row` in `DashboardSettingsPanel` is five columns, `1fr 80px 90px auto auto`, in
a side panel of 300 px from 1024 up. The fixed ones leave the key what is over.

**Measured** (`i56.log`), with a mouse at 1024, 1280 and 1440 alike:

| | Row | Key | Label | Default |
|---|---|---|---|---|
| before | 266 x 34 | 18 x 28 | 80 x 28 | 90 x 28 |
| after | 266 x 70 | 266 x 28 | 91 x 28 | 91 x 28 |

The key's box also lies 7 px over the label's. With the milestone hint the row is 144 tall after. At
1023 the panel is stacked and the key is 642: untouched.

- **R13. The key takes a line of its own from 1024 up, for every pointer.** `fix-touch-floors-rest`
  lot 4 gives this very layout to the coarse pointer (read on its landing train); its layout lines
  move to the width's block, the 8 px between two filters with them, and its 44 px floors stay under
  the pointer's. The cross's column is `auto` there: under a finger the cross's own box makes it 44.

Cost: 36 px of height a quick filter, and 8 between two. Refused: a wider panel, which takes it from the board.

## Item 6. The property keys table follows its room

**Mechanism.** From 1024 the app's rail returns and the card is 512 px. `base.css` already turns a
table into rows in a container named `tbl-room` under 664 px; four hosts wear the name,
`PropertyTypeRegistry`'s card does not.

**Measured** (`i6*.log`) with K14's staged keys. The table needs 651 with touch, 580 with a mouse.

| At 1024 | Past the card | Verbs outside it | The page over |
|---|---|---|---|
| touch, before | 139 | 8 | 115 |
| mouse, before | 68 | 8 | 44 |
| both, after | 0 | 0 | 0 |

So it is cut with a mouse too, which the record did not say. After the cure it is rows from 1024 to
1175 (663 of room) and a table from 1176; 1023, 1176 and 1440 do not move. A row at 1024 goes from
78 to 173 px tall to 114 to 138 with a mouse and 158 to 182 with touch.

- **R14. The card wears the container's name.** No new rule. "Four" becomes "five" in the guide's "A
  cut table follows its own room", in both comments of `base.css` and in the requirement. `pt-labels`, on
  the same page, fits and stays a table.

## Item 7. Space opens a wide grouped run

**Mechanism.** In `TestRunGroupedList` the wide row hands its keys to `onWalkKeydown` alone; a link
answers Enter by itself and Space not at all. The narrow row's `onRunKeydown` takes both.

**Measured** (`i7.log`). Grouped at 1440: Space scrolls the page 333 px and opens nothing; Enter
opens. Flat at 1440 and grouped at 820: both open.

- **R15. After the walk's keys, a plain Space (without Ctrl, Alt, Meta or Shift) on the run's link is
  prevented and presses that link.** The link's own press, not the narrow row's `open` event: its address carries `?show=hidden` for a
  hidden run. Enter stays the link's.
- **R16. The guide's row** "Enter, Space | a row's open control" loses its exception.

## Item 9. The panel road

**Mechanism.** `RegistryLane`'s overlay guard reads `TorFilter`'s `hasKeys`, true while `popKind` is
set. `TorPopover` closes at the pointer's press but tells its host only when its exit fade ends
(`EXIT_MS`, 120), so for that time a closed panel holds the letters.

**Measured** (`i9-*.log`). The picker open, a tap outside, then `j`:

| Pressed after | 0 ms | 60 ms | 200 ms |
|---|---|---|---|
| 1440 | dropped | dropped | row 2 |
| 390 | dropped | row 2 | row 2 |

With no panel open the letter works at once (the cure of `fix-loading-states`' line).

- **R17. The engine says when its close begins** (an event of `TorPopover`: true at the start of a
  close, false when the close is taken back and when it has ended).
- **R18. A closing panel holds the keys only while the focus is still in it.** Escape leaves the
  focus in the panel's field through the fade: a letter then is the field's, as today. `editing`
  does not change, so Test runs' live rows pause as before.

Refused: no fade for these panels (a visible change), and `popKind` cleared at the press (it unmounts
the panel in mid-fade).

## Cells and mutants

Red at the lot's base, green at its tip; a guard is green on both. Homes are proposals (A4).

| Cell | Pins | Mutants that red it |
|---|---|---|
| C1 (Go) | the root: 200, empty, `levels` named; by suite and by defect; a run with no result | M1, M2: the root back under the check, each grouping |
| C2 (journey, 1440 and 390) | Flaky on a clean run: no alert, no row, R2's words, no failed request | M3: the former rows kept |
| C3 (journey) | Flaky off: the opened group stands open with its rows | M4: the prune run on the empty root |
| C4 (unit) | no filter and no result: "No results in this test run."; a wave with rows still prunes (guard); a wave on the empty root under a filter prunes nothing | M5: one note for both; M6: the wave's prune skipped too; M24: the skip kept to the filter's change alone |
| C5 (journey, 1440 and 390) | a base from page 2 is listed once, by date, marked | M7: the loaded rows alone; M8: the union not made unique |
| J2 (stands, guard) | nothing of the former walk while the new one is out | M9: R5's condition dropped |
| C6 (unit) | another defect: no row of the former | M10: the memory kept |
| C7 (journey, 1440 and 390's sheet) | a miss: R7's words, no note, no oldest, "Open 4" | M11: `narrowed` ignored |
| C8 (unit) | a hit: no note; no term: as before; the closed words; the term taken off, the new read held: still R7's words | M12: the note hidden at 0 alone; M25: `narrowed` read from the bar alone |
| C9 (journey, 1440 and 390) | `?q=` with a space: one term in the bar, the address as it was; the defect and the suggestion listed | M13: the fold dropped; M26: the fold written to the address on arrival |
| C10 (journey) | the term taken off, then a reload: the whole list, a clean address | M14: `q` left in the address |
| C11 (unit) | the fold: a phrase, a quote in it, a blank, a filter with an or | M15: the brackets dropped; M16: the phrase split in words |
| C12 (journey, 1440) | Space opens at the link's address, scroll 0; a hidden run keeps `?show=hidden` | M17: the walk alone; M18: the bare `open` event |
| C13 (journey, 1440 and 390) | tap outside an open picker, `j` at once: the walk moves | M19: the close's start ignored |
| C14 (unit) | R18's three states: closing with the focus out, closing with it in, open on dead ground; a close taken back | M20: the focus half dropped; M21: the take-back not told |
| C15 (journey, mouse, 1024, 1280, 1440; 1023 a guard) | the key as wide as its row, no overlap; the next filter further off than a key from its label | M22: the layout under the coarse pointer alone; M27: the margin alone left under it |
| C16 (journey, mouse and touch) | the property keys in C6's list of `settings-defects.e2e.ts`: rows, then a table at 664, never cut | M23: the name dropped from the card |

**Pins that move.** `defectsRoute.spec.ts` and `defectsChipsLaw.spec.ts` where they read `q`;
`switch-answers.e2e.ts` D1, which stages `?q=login`: the request carries `filter` now;
`touch-floors.e2e.ts` D1, which pins the broken row with a mouse (key 18x28, label 80x28, default
90x28; lot 4 of `fix-touch-floors-rest` added a row of 34, landed); K14 of `touch-floors-settings.e2e.ts` at
1024, if it reads the property keys as a table. A pin that moves for another reason goes to the
master.

## Evidence (A18)

One committed recipe a lot, light and dark, each side's log naming its commit and every shot's sha256.

| Lot | Form | Shots, at 1440 and 390 unless named |
|---|---|---|
| 1 | cheap: the data moves the screen | on arrival INSIDE the condition: Flaky on a clean run; an empty run; Flaky off again; the base menu open after a base from page 2 |
| 2 | full: a fact and a note leave, the bar gains a chip | a miss and a hit in the Overview; `?q=` on arrival; the term taken off; light and dark, axe |
| 3 | cheap: the screens reached exist | the run opened by Space at 1440, equal by its sum to the one opened by Enter; the registry after `j` |
| 4 | full: a style moves | the settings panel at 1023, 1024, 1280, 1440, with and without the hint; the property keys at 1023, 1024, 1175, 1176, 1440; mouse and touch |

## The lots

| Lot | Items | Files | Count |
|---|---|---|---|
| 1 | 1, 2 | `internal/query/tree.go`, `tree_defect_test.go`; `ResultsTreeSidebar.vue`, `CompareModeView.vue`; `liveTreeMerge.spec.ts`, `defectCompareGroups.spec.ts`; `filter-and-tree-addresses.e2e.ts`, `compare-base.e2e.ts`; `internal/server/openapi.go`, `api/openapi-v1.json`, `docs-site/static/openapi-specs/2026-11-09.json` | 11 |
| 2 | 3, 4 | `DefectsOverview.vue`, `DefectsView.vue`, `useDefectsRoute.ts`; `defectsRoute.spec.ts`, `defectsFactsFx.spec.ts`, `defectsChipsLaw.spec.ts`; `false-facts.e2e.ts`, `switch-answers.e2e.ts` | 8 |
| 3 | 7, 9 | `TestRunGroupedList.vue`, `TorPopover.vue`, `TorFilter.vue`; `web/STYLEGUIDE.md`, `styleguide/TorPopover.md`; `torFilter.spec.ts`, `ui/TorPopover.spec.ts`; `list-keys.e2e.ts`, `filter-field.e2e.ts` | 9 |
| 4 | 5, 6 | `DashboardSettingsPanel.vue`, `PropertyTypeRegistry.vue`; `base.css` (two comments), `web/STYLEGUIDE.md`; `touch-floors.e2e.ts`, `settings-defects.e2e.ts`, `touch-floors-settings.e2e.ts`; `settingsTableRows.spec.ts` if it counts the hosts | 8 |

**Parallel pairs**: 1 with 2, 3 or 4; 2 with 3 or 4. **Never 3 with 4**: both write
`web/STYLEGUIDE.md`. **Order**: 1 and 2 at once, item 1 first inside lot 1; then 3; then 4. Each lot
is whole without the others.

**Lot 1 is at eleven files**, lawful: the eleventh is a generated copy, the dated OpenAPI document,
which two Go tests require to match `api/openapi-v1.json`.

**Against `fix-touch-floors-rest`** (its lots 3 to 6 landed as ONE train at `c6014314`, so both waits below ended at that landing; the master's zone map decides):

| This change | Shares | With its lot | So |
|---|---|---|---|
| lot 1 | `ResultsTreeSidebar.vue` | 5 (nine lines of CSS) | may run; the second to land merges |
| lot 2 | `DefectsOverview.vue` | 6 (one line) | may run; the second to land merges |
| lot 3 | `TorFilter.vue`, `STYLEGUIDE.md`, `torFilter.spec.ts`, `filter-field.e2e.ts` | 3; the guide 4 too | may run; the second to land merges |
| lot 4 | `DashboardSettingsPanel.vue`, `STYLEGUIDE.md`, `touch-floors.e2e.ts` | 4; the journey 3, 5 and 6 too | may run; the second to land merges |

No open change carries a requirement this one modifies.

**Costs.** One build a lot (A9). Lot 1 alone owes `dev build` and a focused Go run. J1 and J3 of
`compare-base.e2e.ts` took 23.0 s at one width; the other new journeys are not timed. Reviews: a code
review a lot; the cheap UI form for 1 and 3, the full one for 2 and 4. On the page: no request is added
anywhere; the two heights are in items 5 and 6.

## Returned

| To | What | Why |
|---|---|---|
| closed, no change | item 8, the report's tab strip (`ComposedResultDetail`) | no defect on `main`: with touch at 390, 820, 1024 and 1440, at every quarter pixel of offset, each tab is a box of 45 px that answers 45 (44 on a half pixel). `PaneTabStrip` has had its 45 px since `3faf4431`, which names the clip (`i8.log`) |
| the queue, tooling | `RegistryLane`'s `search` prop, fed the empty string after R12, and the report's `defectSearch`, which only ever holds "" | no reader sees them; `fix-touch-floors-rest` lot 6 held the lane's file; it has landed and nothing holds it |
| the queue | a hidden run opened by Enter or Space from the flat table or the narrow rows loses `?show=hidden` (`TestRunsView`'s `open` handlers push no query) | read in the code, not run; a cure of its own, with the row's click |

## Ruled by the reviews

- **Q1. Item 4's fold** in place of the record's token: the fold stands.
- **Q2. Item 1 changes a contract**, accepted with F8 (R1's route description): a script that reads
  the root's 404 as "nothing matches" now reads 200 and an empty list. No reader in this repository
  does.
- **Q3. "Oldest open" leaving** under a term (R9): accepted. It moves the Overview's facts by one
  while a reader types; keeping it needs an unfiltered read, a request more on every load.
- **Q4. Not measured, accepted**: the TUI on an empty run is read in lot 1 (tasks 1.4); no item rests
  on a real finger; a `?filter=` link into a run's report is no item of this change.
- **Q5. The shorter fade seen at 390, accepted unexplained**: R17 ends the hold at the close's start,
  whatever the fade's length, and C13 presses at once at both widths.
