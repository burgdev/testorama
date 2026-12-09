# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code, a focus call and a cursor's state; by mutation, A9)
and the UI review (opus, the walk on a live server, A10) run in parallel
on one commit; a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`; the web unit slice
runs by hand in the lane-worker law's form; `dev lint` ONCE, at the end;
never two compile-heavy gates at once in the lane. Symbols, not line
numbers (A4); the test mechanics are the implementer's. Four laws in one
file pair, five zones (design 8); THE ENGINE, THE HOST AND THE OTHER
PICKERS DO NOT MOVE. THE CUT: this change's one MODIFIED block is the main
spec's block at `35ea837f` plus its additions (one law inserted in the
requirement's first paragraph, five scenarios appended; cut by a script
from the main spec's own bytes: its 300 lines kept, one split where the
law is inserted, 131 added, none dropped). THE WORLD every before and
after reads: the lane's own server on its private port, the demo seed, two
saved filters made through the public API (so the Saved pane shows at
open), Test runs, the picker opened by KEYBOARD (the add action focused,
Enter), every row and every match read as a fact before a cell acts, as
the spec lane measured (design, THE MEASURE).

## 1. The before, on the tip

- [x] 1.1 The journey's cells (design 4, pins 1 to 6), written first and
      run on the tip. ORACLE: RED: Enter on the cursor's row leaves focus
      on the body; Shift+Tab from there lands on the page behind the card
      with the card still open; Escape leaves focus on the body with the
      overlay collapsed; the search names no active descendant; the cursor
      keeps its position under a search (the third row under "fail", "e"
      and "a"); `#tor-live` stays empty through every state; the Back
      button's name lacks its key (axe serious). GREEN on the tip and
      staying green: the picks' landings (the input, the overlay open),
      Back's return, the walk out of the picker by K3.
- [x] 1.2 The unit cells (design 4, pin 7) in the NEW file, written first
      and run on the tip. ORACLE: RED on the landing cells (after Enter and
      after a row's click the search is gone and nothing holds focus), the
      descendant cells and the kept-row cell; GREEN on the tip and staying
      green: the group switch's hand, the Saved pane's nothing, the one
      selected option.
- [x] 1.3 The BEFORE pair (design 4, pin 8): the value step at 1440 in
      both themes and at 390 with touch, beside the spec lane's
      `~/.tmp-ci/pcl-shots/tip2/*-F-valuestep.png` (the same look
      expected: no ring anywhere).

## 2. Z1: the picker (`web/src/components/filter/TorFilterPicker.vue`)

- [x] 2.1 THE SEARCH NAMES ITS CURSOR (design 3.1): `aria-activedescendant`
      bound to the cursor's row's id exactly while the cursor rests on a
      row; absent with none. ORACLE: pin 1 green; axe's
      `aria-valid-attr-value` zero in every state.
- [x] 2.2 THE CURSOR BELONGS TO A ROW (design 3.2): its state is the row
      (the `group:field` id), its index derived; one settle on every
      change of `flatRows` (kept while listed at its new place; the FIRST
      listed row once its row has left; nowhere and remembered with no
      rows); the hand in `selectNav` (the group's first row); the keys'
      move and the option's `@mousemove` write the row, never the index.
      ORACLE: pin 2 green; the archived cells green (the Saved pane's
      nothing, PageDown's first row, the row id regex).
- [x] 2.3 THE VALUE STEP LANDS (design 3.3): `openField` asks the step to
      land on the tick after it mounts; the condition popover's host asks
      nothing. ORACLE: pins 3 and 4 green.
- [x] 2.4 THE PICKER SPEAKS (design 3.4): the three words through
      `announce` at their moments ("No matching field."; "<group label>,
      <n> fields"; "Values for <field name>."), no other word. ORACLE:
      pin 5 green.
- [x] 2.5 The header comment gains the four laws' sentences and cites the
      cursor spec and this change; the comments at the bindings name the
      measure (the dangling reference's critical; the same-string case of
      design 6 (g)).
- [x] 2.6 Nothing else moves: the listbox-exists law and its bindings, the
      Saved pane, the keys, Escape, the CSS. ORACLE: `git diff --stat`
      under `web/src` names Z1 and Z2 alone.

## 3. Z2: the value step (`web/src/components/filter/TorFilterValueStep.vue`)

- [x] 3.1 The landing exposed to the host (design 3.3): one exposed method
      or one prop that focuses the Back button; NEVER on mount by itself
      (design 7). ORACLE: the condition popover's landing reads unchanged
      (the engine's panel), the standing cells green.
- [x] 3.2 The Back button's name carries its visible text: "Back to the
      field list: <field key>". ORACLE: axe's `label-content-name-mismatch`
      reads zero on the step (pin 3's scan).
- [x] 3.3 The header comment names the landing and who asks it.

## 4. Z3: the unit cells (`web/tests/torFilterPicker.spec.ts`, new)

- [x] 4.1 Pin 7's cells (design 4): the descendant's relation and its
      absence; the cursor kept, parked on the first row, returned and
      handed; `document.activeElement` after Enter, after a row's click,
      after the landing's own back and after an Escape dispatched on the
      landing; the three words read from `#tor-live` after each moment.
- [x] 4.2 The mount copies the P3 describe's helpers by name
      (`mountFilter`, `openPicker` as `torFilter.spec.ts` writes them),
      cited in the file's header; `torFilter.spec.ts` is not edited.
- [x] 4.3 The mutants of design 4, pin 7, by hand, each applied, run,
      restored and logged (A9): the binding dropped; bound to one row; left
      on with no row; the tip's clamp; every change to the first row; the
      memory dropped; the hand dropped; the landing call dropped; the
      landing moved to the search; the key dropped from the name; each
      word dropped.

## 5. Z4: the journey (`web/tests/journey/filter-picker-combobox-laws.e2e.ts`, new)

- [x] 5.1 Its own saved filters, made through the public API in a
      `beforeAll` and removed after; the rows and the matches of each
      search read as facts before the cell acts (hazard 4); one search
      typed letter by letter (hazard 5).
- [x] 5.2 Pins 1 and 2 at 1440 with a fine pointer in each theme: the
      named cursor (the arrows, the hover, the empty search, the cleared
      search; axe over the panel in each state); the cursor across three
      searches and their clearings, and the group switch's hand.
- [x] 5.3 Pins 3 and 4: the landing (the focus, the name, the ring after
      the keyboard's entry, the word), Tab, Shift+Tab, Escape, the
      landing's own back; the click's landing (the focus and the word
      alone: hazard 6).
- [x] 5.4 Pin 5: the two words.
- [x] 5.5 Pin 6: 390 with touch, each theme.
- [x] 5.6 The guards read and green (design 4): the picks' landings,
      Back's return, the walk out by K3.
- [x] 5.7 The mutants of design 4, pins 1 to 5, by hand, each restored and
      logged.

## 6. Z5 and the block

- [x] 6.1 The styleguide hunk (design 8's sentence), one hunk in "A11y
      floors" after the empty listbox's sentence.
- [ ] 6.2 The ONE MODIFIED block lands as cut (300 lines kept, one split
      where the law is inserted, 131 added, none dropped; the lane's script,
      which verifies the split line's words in order:
      `~/.tmp-ci/pcl-probe/cut-delta.py`): RE-CUT at the
      landing after `fix-named-card-keyboard-walk` archives (this change's
      five scenarios after its four); the master re-verifies it byte-exact
      against the main spec as the landing finds it.

## 7. The lane's gates

- [x] 7.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/torFilterPicker.spec.ts tests/torFilter.spec.ts
      --maxWorkers=2`) green whole.
- [ ] 7.2 `dev build` and `dev check` (the lane gate) green.
- [x] 7.3 `openspec validate fix-pickers-combobox-laws --strict` green.
- [x] 7.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [x] 7.5 `./devtool typos` green.
- [x] 7.6 The AFTER pairs (design 4, pin 8): the cells of 1.3 shot again.
      ORACLE: the house ring on the Back button in each theme at 1440 and
      at 390; every other pixel as before.
- [x] 7.7 `dev lint`, once, at the end.

## 8. Reviews and landing (the master)

- [ ] 8.1 The reviews at design 8's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 8.2 The block re-verified byte-exact against the main spec as the
      landing finds it; landed after the named card's change.
- [ ] 8.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty. The web
      surfaces: the Test runs list's filter bar and its card; the run
      view's results filter.
- [ ] 8.4 The ledger lines (A12): the archived proposal's three Deferred
      items closed by this commit (the value step's focus, the active
      descendant, the no-match word); the master's finding B closed in
      this picker; design 6's findings and the grouping picker's change
      before the master.
- [ ] 8.5 Archive the change.
