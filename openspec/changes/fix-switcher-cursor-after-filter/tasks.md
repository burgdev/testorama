# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code, a component's state; by mutation, A9) and the UI
review (opus, the cursor's fill on a live server, A10) run in parallel on
one commit; a fix-first verdict gets one fix round to the same
implementer (A7); implementers never commit: the master lands by strict
pathspec, then the committed tree is re-checked. Commands go through the
devtool (`just dev ...`), never raw `npm` or `pnpm`; the web unit slice
runs by hand in the lane-worker law's form; `dev lint` ONCE, at the end;
never two compile-heavy gates at once in the lane. Symbols, not line
numbers (A4); the test mechanics are the implementer's. ONE LAW in the
switcher's zone, four zones (design 3.2 and 7); THE ENGINE DOES NOT MOVE
(design 3.1). THE CUT: this change's one MODIFIED block is the main
spec's block at `9dbc4028` plus its additions (one law after the DIALOG
paragraph, eight scenarios after the block's last scenario; cut by a
script from the main spec's own bytes: its 171 lines kept in order, 138
added, none dropped). THE WORLD every before and after reads: the lane's
own server on its private port, the demo seed, and five testruns of one
project made through the public API (oldest first, one ref each, so
`created:desc` reads newest first): `Kept one`, `Kept two`, `Kept three`
(THE CURRENT, one failed result), `Kept six`, `Dropped seven`. The
current testrun sits at index 2; "kept" keeps four testruns and removes
the newest; "passed" removes the current testrun and keeps four.

## 1. The before, on the tip

- [ ] 1.1 The journey's cells (design 4, pins 1 to 5), written first and
      run on the tip. ORACLE: RED in all five: after "kept" the cursor on
      `Kept two` and Enter opening it (pin 1); the base moved to `Kept
      two` and the Current selector opening `Kept two`'s compare page
      (pin 2); after "passed" the cursor on `Kept two`, the third match
      (pin 3); after the toggle the cursor on `Dropped seven` at index 0
      and Enter opening it (pin 4); the cursor on `Kept one` at index 3
      after the walk onto `Kept two` (the index kept) and back on `Kept
      three` at index 1 after the walk onto `Kept one` (the index past
      the narrowed list's end) (pin 5).
- [ ] 1.2 The unit cells (design 4, pins 6 to 8), written first and run
      on the tip. ORACLE: RED on seven (the kept testrun at once and
      typed, the first match, the walked testrun, the cleared filter
      through its narrowing step, the toggle with the detail, the cold
      open with the detail); GREEN on the tip and staying green on six
      (the empty road, the toggle without the detail, the pointer, the
      invariant, the walk to the first row, the cold open without the
      detail); the 26 standing cells green.
- [ ] 1.3 The BEFORE pair on the lane's own server (design 4, pin 9):
      the report's trail switcher after "kept" at 1440 in both themes and
      at 390, beside the spec lane's `shots/before-*` (the fill on `Kept
      two`).

## 2. Z1: the cursor's state (`web/src/components/report/RunSwitcher.vue`)

- [ ] 2.1 The state by id (design 3.2): `activeRunId`, a ref of the held
      testrun's id, declared after `visible`; `active` DERIVED from it (a
      computed: the held testrun's place in `visible`, -1 while it is not
      listed); the `ref` `active` retired. `activeId`, the options'
      `aria-selected` and `active` class, `scrollActive` and Enter's read
      of `visible[active]` unchanged. ORACLE: no `active.value =` and no
      template `active =` remains in the file (`git grep`).
- [ ] 2.2 The open's hand (design 3.2): `watch(open)` sets `activeRunId`
      to `props.current` and runs the law; the index arithmetic goes.
- [ ] 2.3 The law (design 3.2): `settleCursor`, run by
      `watch(visible, settleCursor)`: no rows, nothing (the id is kept);
      the held testrun listed, nothing (the derived place moved with it);
      otherwise the first listed testrun.
- [ ] 2.4 The writers: `move` (in `onFilterKey`) clamps as before and
      writes the id of the testrun at the clamped place; the option's
      `@mousemove` writes `r.id` (hazard 6: a computed assigned there is
      a silent no-op in a production build).
- [ ] 2.5 `toggleScope`, `loadPage`, the rescope, the project and
      visibility watchers, `retry`, `pick`, `close`, the template's roles
      and names, the CSS: untouched. ORACLE: `git diff --stat` names this
      file alone under `web/src`, and its hunks are 2.1 to 2.4 and the
      comments.
- [ ] 2.6 The comments: the header's KEYBOARD paragraph gains the law's
      sentence; the state's comment cites the measure (design 1) and
      names the shapes healed (the filter, the toggle, the roads).

## 3. Z2: the unit cells (`web/tests/reportV3RunSwitcher.spec.ts`)

- [ ] 3.1 A new describe, after the row semantics': the world (five
      testruns, EVERY ROW ITS OWN REF: hazard 1; the current third and
      failed; the scoped answer the current alone), the road helper (the
      toggle, a close through the engine's exit fade, a reopen: hazard
      2), the reader (the descendant names the cursor's testrun; exactly
      one option under `aria-selected`; the row's `active` class).
- [ ] 3.2 Pin 6's cells: the kept testrun at once (Enter emits nothing)
      and typed a letter at a time; the typo's road (through "kee", which
      matches nothing: the cursor rests nowhere, then finds its testrun
      again); the first match (Enter opens it); the walked testrun (Enter
      opens it); the empty road; the cleared filter (the walked testrun
      back at its old index); the walk to the first row, then dropped
      (the first match, never the page's testrun).
- [ ] 3.3 Pin 7's cells: the toggle with the detail (the cursor on the
      current testrun at its place; Enter quiet) and without it; the cold
      open onto every testrun with the detail (no ref scope); and with
      none and a current testrun named (the compare page's guidance-row
      Base selector).
- [ ] 3.4 Pin 8's cells: the pointer (`mousemove` on a row, then
      ArrowDown from it, End, Home on the FIRST option, Enter); the
      invariant over a road of filters, clears and empty states.
- [ ] 3.5 The 26 standing cells green whole (hazard 7: the file passes
      `vue-tsc -b`).
- [ ] 3.6 The mutants of design 4, by hand, each restored and logged
      (A9): the tip's law put back; every change to the first row; the
      held testrun cleared when the list empties; the page's testrun
      first; the template's index write; the open's hand dropped. ORACLE:
      the counts of design 4 (nine, four, one, one, one; the tip: seven).
      The spec lane's draft of these cells is at
      `~/.tmp-ci/caf-spec-tmp/pins-draft.spec.ts` (its last describe): to
      adopt, adapt or ignore.

## 4. Z3: the journey (`web/tests/journey/run-switcher-cursor-after-filter.e2e.ts`)

- [ ] 4.1 Its own world, made through the public API in a `beforeAll`
      (hazard 10): five testruns of one ref each, oldest first, titles
      as THE WORLD names them, the current with one failed result; the
      rows' order read as a fact before every cell.
- [ ] 4.2 Pin 1 at 1440 with a fine pointer: the report of `Kept three`;
      the scope toggled, an Escape, a reopen: the cursor on `Kept three`
      at index 2; "kept" typed a letter at a time: still on it, at index
      1; Enter: the URL unchanged, the panel closed.
- [ ] 4.3 Pin 2: the compare page of `Kept three` with the base `Kept
      six`; both selectors (found by their accessible names inside
      `.cv-actions`: hazard 9), each after the toggle, a close and a
      reopen: "kept" typed, the cursor on the selector's own testrun at
      index 0; Enter: `?base=` and the page's testrun unchanged.
- [ ] 4.4 Pins 3 and 4 on the report: "passed" typed (the cursor on the
      first match; Enter opens it); the toggle read at once (the cursor
      on the current testrun at index 2), focus back on the quick filter
      (hazard 3), Enter quiet.
- [ ] 4.5 Pin 5, two walks from a reopen: ArrowDown onto `Kept two`
      (index 3), "kept" typed (the cursor on `Kept two` at index 2),
      Enter opening it; ArrowDown twice onto `Kept one` (index 4), "kept"
      typed (the cursor on `Kept one` at index 3), Enter opening it.
- [ ] 4.6 The mutants of design 4, pins 1 to 5, by hand, each restored
      and logged.

## 5. Z4: the spec block

- [ ] 5.1 The ONE MODIFIED block lands as cut (the main block's 171
      lines kept in order, 138 added, none dropped): the master
      re-verifies it byte-exact against the main spec as the landing
      finds it (cut at `9dbc4028`; no change in flight edits it).

## 6. The lane's gates

- [ ] 6.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/reportV3RunSwitcher.spec.ts --maxWorkers=1`) green whole.
- [ ] 6.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 6.3 `openspec validate fix-switcher-cursor-after-filter --strict`
      green.
- [ ] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [ ] 6.5 `./devtool typos` green (the recorded count).
- [ ] 6.6 The AFTER pairs (design 4, pin 9): the cells of 1.3 shot again.
      ORACLE: the fill on `Kept three` (the spec lane's `shots/after-*`
      at 1440), the card otherwise as before.
- [ ] 6.7 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [ ] 7.1 The reviews at design 8's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 7.2 The block re-verified byte-exact against the main spec as the
      landing finds it; no order with a change in flight (design 3.5).
- [ ] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty. The web
      surfaces: the report's trail switcher, the compare page's two
      selectors.
- [ ] 7.4 The ledger lines (A12): the finding closed by this change's
      commit; design 5's findings before the master (the pickers' spec's).
- [ ] 7.5 Archive the change.
