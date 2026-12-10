# Tasks — fix-house-picker-models-2

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by GLM-5.4 (round 1; re-check
rounds on GLM-5.3, A5 and A19) BEFORE any implementation; the code review
(GLM-5.4, PRE-REVIEW for the sonnet tier: product code, components' keyboard
models; by mutation, A9) and the UI review (GLM-5.3, PRE-REVIEW for the opus
tier; A18: interactions and pixels move) run in parallel on one commit (A10);
a fix-first verdict gets one fix round to the same implementer (A7);
implementers never commit: the master lands by strict pathspec, then the
committed tree is re-checked. Commands go through the devtool (`just dev
...`), never raw `npm` or `pnpm`; the web unit slice runs by hand in the
lane-worker law's form; `dev lint` ONCE, at the end; never two
compile-heavy gates at once in the lane. Symbols, not line numbers (A4); the
test mechanics are the implementer's. ONE LANE over ONE zone map (design 9),
six items, each with its own pins and mutants (design 7). THE ENGINE AND THE
STACK DO NOT MOVE (`ui/TorPopover.vue`, `ui/layers.ts`: an engine finding
returns to the popover batch). THE ORDER: this change lands after the phone
batch (in flight) and the contrast batch (landed at `d018752c`); the implementer works on the tip that holds
them. THE WORLD every cell reads (design, THE MEASURE): the lane's own server
on its private port, the demo seed and the journey seed, and the journey's
own world through the public API: milestones enough to overflow the
milestone picker's box (the probe's run assigned the last-listed), defects
under two words with linked rows first, one saved filter.

## 0. The before, on the tip

- [ ] 0.1 The journey's cells (design 7, the product pins 1, 2, 6, 10 to 13,
      16, 17, 20), written first and run on the tip. ORACLE: RED where
      design 1 to 6 measured: Tab stands on option rows (4 of 10 and 11 of
      17 tabbables); the IME's Escape closes four pickers and collapses the
      grouping picker's star form (focus on the body), and closes the expand
      dialog's save form and named card with their typed values (in the
      dialog, focus on the body) and their popovers on the page; the milestone
      picker's home row under the fold (163 and 332 px); the run switcher's
      cursor under the fold after its toggle (900 and 644 px); the defect
      picker's cursor nowhere with pickable rows after a linked one; the
      `group` scope button enabled with no reason; the first Escape on a
      DIRTY expand dialog closes it, no ask (the draft or the typed name
      lost); on the guarded build the typed rename is lost under the ask (the
      rename form collapses). A composition's Escape blurs the bar's input, cancels a chip's
      value edit and clears the text-mode bar (local acts, no layer, unguarded).
      GREEN on the tip and staying green (the guards): the first real
      Escape closes every picker; a CLEAN expand dialog's first Escape
      closes it;
      the arrows' walk and scroll; the hover moves the cursor only; axe zero
      over every panel.
- [ ] 0.2 The unit cells (design 7), written first and run on the tip.
      ORACLE: RED on the IME's Escape (four components, the star-name field,
      `TorFilter.vue`'s save form and rename field), the Escape listener on
      `TorFilter.vue`'s four panel roots, the `tabindex` of the options, the
      stubbed `scrollIntoView` never called on a settle, the park, the
      `group` entry, the expand dialog's `dirty` (never true: under a name,
      a rename, a drift); the bar input's panel-closing branch; its three
      text entries' missing guards; GREEN on the tip and staying green: the
      bar input's blur under a consumed key (a popover open, the input
      focused: no blur; RED with the first branch struck and the blur left
      bare: the round-3 review's measure); the standing cells of the six
      spec files (the emulation's 460 of 462).
- [ ] 0.3 The BEFORE pairs on the lane's own server: the Tab walks, the
      milestone picker's open, the run switcher's widened list, the defect
      picker's fresh answer, the save form's scope row, at 1440 and 390 in
      both themes, beside the spec lane's `shots/item1-*-tip-*`,
      `item4-*-tip-*`, `item5-*`, `item6-*`.

## 1. Z1 and Z2: the options leave the Tab order (item 1)

- [ ] 1.1 `TorGroupByPicker.vue`: each option button (the none row and the
      field rows) takes `tabindex="-1"` and keeps its button, role, id,
      `aria-selected`, inset ring and click; the search stays the combobox
      naming its cursor. ORACLE: pins 1 and 3; the engine's reader finds no
      option among the panel's tabbables; the walk's count reads the
      gallery, the star and the nav alone.
- [ ] 1.2 `TorFilterPicker.vue`: the option button takes `tabindex="-1"`
      alike. ORACLE: pins 2 and 3, on the page surface and inline.
- [ ] 1.3 The comments at the three lists name the measure (design 1) and
      the model carried (the milestone picker's archived change); the
      arrows' comment at each picker names the house's ruled shape for
      ArrowUp from nowhere (design 2) and why the line stands. ORACLE: `git
      diff --stat` names no style block; the token lint green.

## 2. Item 2: the ArrowUp from nowhere (no code)

- [ ] 2.1 Nothing moves beyond 1.3's comment and Z4's one comment fold:
      `MilestoneCombobox.vue`'s `moveCursor` doc still reads "the grouping
      picker takes both arrows from nowhere to its first row, a house split
      this picker does not follow": it names the split closed by measure
      (design 2; A8's class). The ruling stands in design 2.
      ORACLE: no line of either picker's arrow code changes (`git diff`
      read by the reviewer); the spec's review rules on the fold (kept, or
      struck with the line moved: its call, named in design 2).

## 3. Z1, Z2, Z3, Z5 and Z6: Escape is the engine's alone, the dirty ask (item 3)

- [ ] 3.1 The local Escape branches of the four components are struck
      (`TorGroupByPicker.onSearchKeydown`, `TorFilterPicker.onSearchKeydown`,
      the two of `RunSwitcher.onFilterKey`, the two of
      `ResultDefectLinks.onFilterKey`), and the fifth: the star-name field's
      `@keydown.esc.prevent="starOpen = false"` in `TorGroupByPicker.vue`'s
      template (the open watcher already resets `starOpen`: no stale form
      outlives a close); the empty-list arms keep their quiet
      return; and the sixth class: `TorFilter.vue`'s four panel roots'
      `@keydown.esc` and its named card's rename field's
      `@keydown.esc="renaming = false"` are struck (ten sites; a standing cell
      that closed a panel by a root's handler alone is re-pinned to the
      stack's road, its comment naming the old law). ORACLE: pin 6 green in
      both tiers (the IME's Escape leaves every picker, the star form, the
      save form and the named card open);
      pin 7 green (one real Escape closes); pin 9 green (the stack alone in
      jsdom).
- [ ] 3.2 The comments at the ten struck sites cite the contract's letter
      ("never a local Escape handler") and the measure (the CDP composition:
      four pickers, the star form, the save form and the named card collapsed
      on the IME's key). ORACLE:
      pin 8's clean cells green inline (a CLEAN dialog's first Escape closes
      it with its panel; the dialog reopened shows no stale panel).
- [ ] 3.3 Z6, the dirty ask (design 3b, the house's dirty law): the expand
      dialog's `TorDialog` declares `dirty` (the draft drifted from the
      applied filter, compared NORMALIZED as `namedDrifted` does; a nested
      panel's typed value: the save form's name, the named card's rename or
      edited expression, lifted or exposed to the dialog's predicate) under
      a `dirtyLabel` naming what is lost. ORACLE: pin 8 green (the ask over the
      save form with its name kept, and over the rename form with its typed
      rename kept; focus on Keep editing, Keep editing back in the field; the
      Escape again; Discard closing all; the draft's own drift; the clean
      close); pin 9's dialog cells (the predicate under a name, a rename and
      a drift; no Escape listener on a panel root).
- [ ] 3.4 The eleventh site and the text entries (design 3, R1): the bar
      input's `onInputKeydown` loses its first branch (a panel closed by its
      own hand: the stack's or the engine's close stands in both mounts) and
      keeps its blur behind the stack's TWO guards (`isComposing`: an IME's
      Escape is the IME's; `defaultPrevented`: a key the stack consumed
      closes the top layer only, so under an open panel the input is never
      blurred); the chip's value edit's cancel and the text-mode bar's clear
      (`onTextKeydown`) take the composition guard (`isComposing`: an IME's
      Escape is the IME's); the token grip's release stays (a button starts
      no composition); `TorFilterLane.vue` is no zone: its like handler
      returns. ORACLE: pin 7's page cell (a popover open and the input
      focused: the first Escape closes the popover and keeps the input and
      the overlay, the second blurs); pin 22's third clause and its
      eleventh-site cell green for the bar's three text entries (an
      `isComposing` Escape leaves each edit standing); the standing cell
      "Escape clears" (the text mode) stays green.

## 4. Z2 to Z5: the settle's scroll (item 4)

- [ ] 4.1 `MilestoneCombobox.vue`: the cursor's row is scrolled into view
      when the listed options change (the `listed` watcher, after
      `settleCursor`, whatever it returned) and under the arrows as before;
      never on the cursor's state. ORACLE: pin 10 green (the lazy first open
      and the cached second); pin 14 (the hover never scrolls); pin 15.
- [ ] 4.2 `RunSwitcher.vue`: alike in the `visible` watcher, after
      `settleCursor`. ORACLE: pin 11 green (the toggle's cell reds when the
      scroll sits inside `settleCursor`'s late branch alone); pins 14, 15.
- [ ] 4.3 `TorFilterPicker.vue`: alike in the `flatRows` watcher, after the
      settle. ORACLE: pin 12 green at 390; pins 14, 15.
- [ ] 4.4 `TorGroupByPicker.vue`: alike in the `settleKey` watcher, after
      `settle`. ORACLE: pin 13 green at 390; pins 14, 15.
- [ ] 4.5 `ResultDefectLinks.vue`: alike in the `options` watcher, after
      the park (5.1). ORACLE: pin 17 green; pin 15.
- [ ] 4.6 The comments cite the law (design-system "The cursor's row is seen
      wherever the cursor settles") and the measure (the home row under the
      fold in each host). ORACLE: pin 10's page guard (the page's `scrollX`
      and `scrollY` unmoved).

## 5. Z5: the defect picker's park (item 5)

- [ ] 5.1 `watch(options)`: the cursor parks on the FIRST row that is not
      linked, nowhere while every row is linked; the arrows keep walking
      every listed row; the comment's "the first pickable row" made true.
      ORACLE: pin 16 green (the second, then the sixth row; Enter attaches
      it); pin 18 green (every row linked: nowhere, Enter quiet).

## 6. Z6: the group scope waits for its chooser (item 6)

- [ ] 6.1 Z6 (item 6's half; 3.3 is the other): `TorFilter.vue`'s `scopeOptions`: the `group` entry `disabled:
      true` with its reason ("Needs an owning group, which this form cannot
      choose yet"); `personal` and `project` untouched; both surfaces read
      the one list. ORACLE: pins 19 to 21 green; the reason sentence case,
      no em-dash.

## 7. Z7 and Z8: the cells and the re-pins

- [ ] 7.1 The unit cells of design 7 in the six spec files, in the jsdom
      form (design 10: the `tabIndex` read, the stubbed `scrollIntoView`,
      the dispatched `isComposing` Escape); pin 22's two source-law cells:
      the five picker files' source read outside their comments, and an
      `isComposing` Escape dispatched on the root and on every element of
      each open panel of the bar (read past the exit fade).
- [ ] 7.2 The re-pins: `torGroupByPicker.spec.ts` ("a Tab stop
      (focusable)" becomes the no-tab-stop pin, its comment naming the old
      law); `ds-runs-narrow.e2e.ts`'s [P3] cell reaches the Lifecycle row by
      the arrows from the search and Enter on the search (the Tab road
      retired, its comment naming it).
- [ ] 7.3 The journey `house-picker-models-2.e2e.ts`: its own world in a
      `beforeAll` through the public API and removed in an `afterAll`;
      every cell reads its facts first (the registries' counts, the list's
      overflow, the links); the IME cell through the CDP (design 10, hazard
      7); the dirty-ask cells through the expand dialog's save form (an
      applied filter enables the save verb: a fact); axe over every panel in
      each state at zero.
- [ ] 7.4 The mutants of design 7 by hand, each restored and logged (A9): an
      option's `tabindex` dropped (twice); the nav made untabbable; a local
      Escape handler restored (at each of the ten sites); the eleventh
      site's branch restored (its cell reds); the blur's `defaultPrevented`
      guard dropped (pin 7's page cell reds: the input blurred and the
      overlay collapsed under the first key); a guard dropped from each of
      the bar's three text entries; one handler put back for pin 22 (in a
      picker file; on a panel root); the settle's scroll dropped (five
      times); the scroll inside `settleCursor`'s late branch; the scroll
      bound to the cursor's state; the park back to row 0; the park on row 0
      whatever its link; the `dirty` predicate never true; the predicate
      blind to the save form's name or the typed rename; the rename field's
      handler restored; `disabled: false` restored.

## 8. Z9: the deltas

- [ ] 8.1 The three blocks land as derived: design-system MODIFIED "Grouping
      levels are one primitive" (two lost spans) and ADDED "The cursor's row
      is seen wherever the cursor settles"; web-ui-query-builder MODIFIED
      "One filter component, every surface" (two lost words). The master
      re-derives each against the main spec as the landing finds it
      (`deltas.py --check`'s form: RE-CUT after any change that edits a
      block or lands before this one: design 9).

## 9. The lane's gates

- [ ] 9.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/torGroupByPicker.spec.ts tests/torFilterPicker.spec.ts
      tests/torFilter.spec.ts tests/reportV3RunSwitcher.spec.ts
      tests/milestoneCombobox.spec.ts tests/defectsCustomPatterns.spec.ts
      --maxWorkers=2`) green whole.
- [ ] 9.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 9.3 `openspec validate fix-house-picker-models-2 --strict` green.
- [ ] 9.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [ ] 9.5 `./devtool typos` at the dictionary's recorded count.
- [ ] 9.6 The AFTER pairs (design 9): the cells of 0.3 shot again. ORACLE:
      the walks shorter by the options; the home row seen at the open; the
      parked row seen; the `group` button disabled with its reason; the
      pickers closed unchanged.
- [ ] 9.7 `dev lint`, once, at the end.

## 10. Reviews and landing (the master)

- [ ] 10.1 The reviews at design 9's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 10.2 The deltas re-derived against the main specs as the landing
      finds them; landed in their order (design 9).
- [ ] 10.3 The web gates at the landing, on the committed tree: `bash
      scripts/token-lint.sh` and the LAW specs by file (`glyphLaw.spec.ts`,
      `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`); the ratchet
      lists still empty; the journey battery whole (the re-pinned [P3] cell
      and the standing `listbox-hosts-kind` and
      `milestone-picker-keyboard-model` cells green under the model). The
      web surfaces: the Test runs list, the run page's report head, a
      result's Defects tab, the expand dialog.
- [ ] 10.4 The ledger lines (A12): R4, the ArrowUp split, the dead
      first-Escape law and O-1, the settle-scroll candidate, the unparked
      cursor and the group scope closed by this change's commit; design 8's
      returns before the master, each with its measure.
- [ ] 10.5 Archive the change.
