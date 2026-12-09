# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6; until Dec 13 a fallback's PRE-REVIEW stands in,
opus re-confirming at the wake) BEFORE any implementation; the code review
(sonnet: product code, a cursor's state and two bindings; by mutation, A9)
and the UI review (opus, the cursor's fill on a live server, A10) run in
parallel on one commit; a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`; the web unit slice
runs by hand in the lane-worker law's form; `dev lint` ONCE, at the end;
never two compile-heavy gates at once in the lane. Symbols, not line
numbers (A4); the test mechanics are the implementer's. Four laws in ONE
component, three zones and the block (design 8); THE ENGINE, THE HOSTS,
THE LIST's SHAPE AND THE OTHER PICKERS DO NOT MOVE. THE CUT: this change's
one MODIFIED block is the main spec's block at `e98d8976` (byte-identical
at `81badbb9`) plus its additions (one law inserted in the requirement's
text at one split line, five scenarios appended; cut by a script from the
main spec's own bytes: its 333 lines kept in order, 155 added, none
dropped; `~/.tmp-ci/gpl-probe/cut-delta.py <repo root>`). THE WORLD every
before and after reads: the lane's own server on its private port, the
demo seed and the journey seed (`web/tests/journey/seed-journey.sh`: the
registries' rows), Test runs, the add-level picker opened by KEYBOARD (the
add trigger focused, Enter), every row and every match read as a fact
before a cell acts, as the spec lane measured (design, THE MEASURE).

## 1. The before, on the tip

- [x] 1.1 The journey's cells (design 4, pins 1 to 7), written first and
      run on the tip. ORACLE: RED: after "ver" the selected option is "No
      grouping" and Enter applies no grouping; at `verdict › env` "life"
      and Enter lose both levels ("Group by: None"); the first chip's picker
      removes its level ("Group by: env"); the
      search names no active descendant; the cursor keeps its position
      under a search ("Verdict", "env" and `requirement` under the three
      placed cursors); Enter on a search matching nothing removes the
      grouping; `#tor-live` stays empty through every state. GREEN on the
      tip and staying green: the picked row's fill beside the cursor's
      `aria-selected` (pin 6), the home on a group switch, the engine's
      focus return after a pick, Escape closing the picker whole.
- [x] 1.2 The unit cells (design 4, pin 8) in the NEW describe, written
      first and run on the tip. ORACLE: RED on the hand, the kept, the
      quiet and the word cells; GREEN on the tip and staying green: the
      open's home, the group switch's home, the hover, Enter's `apply`
      with a row under the cursor.
- [x] 1.3 The BEFORE pair (design 4, pin 9): the add picker after "ver"
      at 1440 in both themes and at 390 with touch, beside the spec
      lane's `~/.tmp-ci/gpl-shots/tip/*-B-search.png` (the same look
      expected: the fill on "No grouping").

## 2. Z1: the picker (`web/src/components/filter/TorGroupByPicker.vue`)

- [x] 2.1 THE CURSOR's STATE IS ITS ROW (design 3.3): the none row, a
      field's id, or nowhere; `activeIdx` derived, never written; the row
      remembered while the cursor rests nowhere; one settle on every
      change of the listed rows (kept while listed at its new place; the
      first field row matched once its field row has left, and from
      nowhere once a field row is). ORACLE: pin 4's kept and re-parked
      cells green; the standing cells green (the row id regex, the one
      selected option).
- [x] 2.2 THE SETTLE's ELSE (design 3.3): while a search is typed, a
      cursor on the none row (home, or walked there before this change of
      the search), on an unlisted field row or nowhere rests on the first
      field row matched, and nowhere when none is; the arrows and the
      hover rest it on any listed row, the none row included, until the
      search changes again. ORACLE: pins 1 and 2 green, pin 4's walk cell
      green; THE FINDING's cell red on the tip and green here.
- [x] 2.3 NOWHERE (design 3.3): no option selected, no descendant; Enter
      emits nothing and leaves the picker open (the tip's
      `pick(flatRows.value[activeIdx.value] ?? null)` road goes); an arrow
      from nowhere rests the cursor on the list's first row. ORACLE: pin
      3's nowhere read and pin 4's quiet cell green.
- [x] 2.4 THE HOME stays (design 3.3): at open and on a group switch
      (`selectNav`, PageDown, PageUp) the cursor rests on the none row;
      the search cleared rests it on its row where the shown group lists
      it, else home. ORACLE: pin 4's cleared and PageDown cells green.
- [x] 2.5 THE SEARCH NAMES ITS CURSOR (design 3.1): `aria-activedescendant`
      bound to the cursor's row's id exactly while the cursor rests on a
      row, absent with it nowhere; `aria-selected` stays the cursor's
      alone (design 3.2). ORACLE: pins 3 and 6 green; axe's
      `aria-valid-attr-value` zero in every state.
- [x] 2.6 THE PICKER SPEAKS (design 3.4): "No matching field." when a
      search comes to match nothing; "<group label>, <n> fields" (singular
      at one) when the keyboard switches group; through `layers.ts`'s
      `announce`; no other word. ORACLE: pin 5 green.
- [x] 2.7 The header comment gains the four laws' sentences and cites the
      cursor spec and this change; the comments at the state and the
      binding name the measure (the dangling reference's critical; the
      none row's place against the cursor's law).
- [x] 2.8 Nothing else moves: the listbox's shape, the none row's place
      first in every view, `aria-expanded` and `aria-controls`, the row
      ids, Enter with a row under the cursor, Escape, the close paths,
      `TorGroupLevels.vue`'s contract (`apply` and its sources), the CSS.
      The micro's H-3 line (the section head's id binding) is ITS hunk:
      untouched here while the micro is in flight (design 3.7). ORACLE:
      `git diff --stat` under `web/src` names Z1 alone.

## 3. Z2: the unit cells (`web/tests/torGroupByPicker.spec.ts`, a new describe)

- [x] 3.1 Pin 8's cells (design 4): the descendant's relation and its
      absence; the cursor handed by the settle (from home, from a walk
      to the none row), kept,
      re-parked on the first match, rested nowhere, returned by a cleared
      search and homed by a group switch; `emitted('apply')` after Enter in
      each state and NO emission with the cursor nowhere; the two words
      read from `#tor-live` after their moments; the picked row
      unselected beside the cursor's at a `replace` mount.
- [x] 3.2 The describe reuses `mountPicker` and its mocked registries by
      name (hazard 10); the typed road is a `setValue` per letter (hazard
      2); the standing describes (pins 20 and 21, P4) are not edited and
      stay green.
- [x] 3.3 The mutants of design 4, pin 8, by hand, each applied, run,
      restored and logged (A9): the binding dropped; bound to one row;
      left on with the cursor nowhere; the settle leaving the cursor on
      the none row; the hand to the LAST field row matched; a walk kept
      across the search's next letter; the tip's clamp; every change to
      the first row;
      the memory dropped; the home dropped; the tip's Enter with the cursor
      nowhere; `aria-selected` bound to the pick; each word dropped.

## 4. Z3: the journey (`web/tests/journey/grouping-picker-combobox-laws.e2e.ts`, new)

- [x] 4.1 The world stated as its own preconditions (journey-battery "A
      journey states its own preconditions"): the journey seed's
      registries (the nav row "Label" with its count), the Run group's
      three built-ins; the rows and the matches of each search read as
      facts before the cell acts (hazard 3); every search typed a letter
      at a time (`keyboard.type`, hazard 2).
- [x] 4.2 Pins 1 and 2 at 1440 with a fine pointer in each theme: the
      finding on the add picker (zero levels) and its harm (two levels:
      the add picker appends the third, the first chip's picker replaces
      its slot), Enter's results read from the control's name and the URL.
- [x] 4.3 Pin 3: the named cursor (at open, the arrows, the hover with the
      pointer parked away, the no-match search, the arrow from nowhere,
      the cleared search; axe over the panel in each state; the tree read
      once and logged).
- [x] 4.4 Pin 4: the three placed cursors and their searches ("e", "v",
      "r"), the nowhere road (Enter quiet), the return and the home.
- [x] 4.5 Pin 5: the two words. Pin 6: `aria-selected` the cursor's beside
      the picked fill, on both hosts.
- [x] 4.6 Pin 7: 390 with touch, each theme.
- [x] 4.7 The guards read and green (design 4): the Tab trap's journey pin 7
      and `ds-runs-narrow.e2e.ts`'s picker cells, run by the lane on its
      own server.
- [x] 4.8 The mutants of design 4, pins 1 to 6, by hand, each restored and
      logged.

## 5. Z4: the block

- [ ] 5.1 The ONE MODIFIED block lands as cut (333 lines kept, one split
      where the law is inserted, 155 added, none dropped; the cut script
      verifies the split line's words in order and the 22 base scenarios
      as a prefix): RE-CUT at the landing after `fix-micro-2026-12-09`
      archives (its H-5 rewords one parenthetical of this block); the
      master re-verifies it byte-exact against the main spec as the
      landing finds it.
- [x] 5.2 No styleguide hunk: no line of `web/STYLEGUIDE.md` states a
      cursor law (nothing falsified), and the file is the micro's alone in
      flight (the pickers' hunk landed); the sentence for "The grouping
      levels" queues to the next micro (A13).

## 6. The lane's gates

- [x] 6.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/torGroupByPicker.spec.ts tests/torGroupLevels.spec.ts
      tests/resultGrouping.spec.ts tests/groupingPresets.spec.ts
      tests/auditFixCluster2.spec.ts --maxWorkers=2`) green whole: the
      picker's file, and the four files that mount it as guards (design 4).
- [x] 6.2 The journey file and the two guards by hand against the lane's
      own server (`cd web && TOR_JOURNEY_BASE=http://127.0.0.1:<port>
      pnpm exec playwright test -c tests/journey/playwright.config.ts
      grouping-picker-combobox-laws switcher-overflow-tab ds-runs-narrow`:
      one worker, the config's) green.
- [ ] 6.3 `dev build` and `dev check` (the lane gate) green.
- [x] 6.4 `openspec validate fix-grouping-picker-combobox-laws --strict`
      green.
- [x] 6.5 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [x] 6.6 `./devtool typos` green.
- [x] 6.7 The AFTER pairs (design 4, pin 9): the cells of 1.3 shot again.
      ORACLE: the cursor's fill on "Verdict" in each theme at 1440 and at
      390; every other pixel as before.
- [x] 6.8 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [ ] 7.1 The reviews at design 8's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 7.2 The block re-verified byte-exact against the main spec as the
      landing finds it; landed after the daily micro.
- [ ] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty. The web
      surface: the Test runs list's grouping control (the add picker and a
      chip's).
- [ ] 7.4 The ledger lines (A12): the pickers' proposal's Deferred closed
      by this commit (the grouping picker's named cursor, its cursor's law
      with the none row's place, `aria-selected` ruled, its words); the
      archived empty-listbox proposal's OBS-1 closed; design 6's findings
      (a), (b) and (d) before the master.
- [ ] 7.5 Archive the change.
