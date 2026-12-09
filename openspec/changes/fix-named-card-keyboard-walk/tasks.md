# Tasks

THE PIPELINE LAW (AGENTS.md rule 2): "Spec, review, apply, check, commit,
review, check, commit". This spec is reviewed by opus (round 1; re-check
rounds on sonnet, A5 and A6) BEFORE any implementation; the code review
(sonnet: product code, a component's keydown; by mutation, A9) and the
UI review (opus, the keyboard walk on a live server, A10) run in
parallel on one commit; a fix-first verdict gets one fix round to the
same implementer (A7); implementers never commit: the master lands by
strict pathspec, then the committed tree is re-checked. Commands go
through the devtool (`just dev ...`), never raw `npm` or `pnpm`; the
web unit slice runs by hand in the lane-worker law's form; `dev lint`
ONCE, at the end; never two compile-heavy gates at once in the lane.
Symbols, not line numbers (A4); the test mechanics are the
implementer's. One finding in the filter's zone, four zones (design 8);
THE ENGINE DOES NOT MOVE (design 3.3). THE CUT: this change's one
MODIFIED block is the main spec's block at `46a92390` plus its
additions (one law after the landings sentence, four scenarios at the
block's end; cut by a script from the main spec's own bytes: its 241
lines kept, one re-wrapped, 88 added, none dropped). THE WORLD every before
and after reads: the lane's own server on its private port, the demo
seed, two saved filters made through the public API (a short expression
and a long one: few terms, long text, so the named token stays visible
at the width used), the card opened by Enter on the token on the Test
runs list, the block's overflow or fit read before every walk
(`scrollHeight` greater than `clientHeight`), as the spec lane measured
(design, THE MEASURE).

## 1. The before, on the tip

- [ ] 1.1 The journey's cells (design 4, pins 1 to 4 and 7), written
      first and run on the tip. ORACLE: RED: Enter on the token lands on
      the card's wrapper and the FIRST Tab closes the card (focus on the
      first tabbable after the root); Shift+Tab from the landing closes
      it on the input (pin 3's read is GREEN on the tip and stays
      green: the close itself is the contract's); a click on the card's
      words, then Tab, closes the card.
- [ ] 1.2 The unit cells (design 4, pins 5 and 6), written first and run
      on the tip. ORACLE: RED on the two forward cells (a Tab keydown on
      the wrapper and on the block reaches the engine's panel and the
      card is gone after the fade); GREEN on the tip and staying green:
      the landing (the archived pin 5), Shift+Tab on the landing, Tab on
      Remove from query, Tab on the picker's content wrapper, the ring
      on a keyboard open and the shortcut on the landing.
- [ ] 1.3 The BEFORE pair on the lane's own server (design 4, pin 8):
      the landing's ring shot at 1440 in both themes and at 390 with a
      fine pointer, beside the spec lane's `shots/now-landing-*` (the
      same look expected).

## 2. Z1: the named card's step (`web/src/components/filter/TorFilter.vue`)

- [ ] 2.1 The rule in `onPanelKeydown` (design 3): while the named card
      is open on a page surface, a keydown that is Tab, without Shift,
      not already prevented, whose target lies in the card and is not
      one of the card's tabbable controls (read by the component's own
      selector, the one `barTabbables` uses) is stopped below the panel
      (`stopPropagation`): never `preventDefault`, never a focus move of
      its own (the browser's Tab is the walk). The shortcut handler runs
      on as before. ORACLE: the diff is the condition and its comment
      lines; the cells of 1.1 and 1.2 green.
- [ ] 2.2 The comment cites the measure (design 1: the landing, the
      close on Tab and Shift+Tab, the click on the words), names the
      engine's arm it answers (K3's non-tabbable child, the ARIA menu
      pattern) and says why the card is no menu; it names the block and
      the wrapper as the parts the rule covers and the order with the
      sibling's step (design 3.5).
- [ ] 2.3 Nothing else moves: `openNamedCard`, `landFocus`, the
      wrapper's `tabindex="-1"` and template, `onBarKeydown`, the bar's
      guards, the CSS. ORACLE: `git diff --stat` names this file alone
      under `web/src`.

## 3. Z2: the unit cells (`web/tests/torFilter.spec.ts`)

- [ ] 3.1 Pin 5, beside the landing cell ("opening lands focus on the
      picker's search, the named card's root and the save form's name
      field"): the named card open, a Tab keydown dispatched on the
      wrapper and on `.named-rsql` (hazard 1: dispatched, never a focus
      move), a listener on the engine's panel added AFTER the engine's
      own (hazard 2): neither keydown `defaultPrevented`, the listener
      hears neither, the card up after the fade's span, one layer; then
      the three guards, each with its panel open: Shift+Tab on the
      wrapper, Tab on Remove from query, Tab on the picker's content
      wrapper, each heard by the panel and its card gone.
- [ ] 3.2 Pin 6's unit cell, in the archived pin 8's form: Ctrl+Shift+F
      dispatched on the named card's landing opens the expand dialog,
      the card closing with it.
- [ ] 3.3 The mutants of design 4, pin 5, by hand, each restored and
      logged (A9): the rule dropped; stretched to Shift+Tab; stretched
      to the card's controls; stretched to every panel.

## 4. Z3: the journey (`web/tests/journey/named-card-keyboard-walk.e2e.ts`)

- [ ] 4.1 Its own saved filters, made through the public API in a
      `beforeAll` and removed after (hazard 3): a short expression and a
      long one of few terms and long text (hazard 4), each applied by
      the `?saved=` deep link; the token's presence and the block's
      overflow or fit read before every walk.
- [ ] 4.2 Pins 1 and 2 at 1440 with a fine pointer: the landing (the
      wrapper, the ring painted: computed `outline-style` not `none`,
      hazard 7), the walk (the block with ArrowDown moving its
      `scrollTop`, Edit expression, Rename, each scope button that is
      not disabled, the checkbox, Remove from query), the close onto the
      first tabbable after the root (read as a fact: hazard 5), every
      read settled (hazard 6).
- [ ] 4.3 Pin 3: Shift+Tab and Escape from the landing close the card,
      the input focused, the editing overlay open.
- [ ] 4.4 Pin 4: a click on the card's words, then Tab walks as from the
      landing.
- [ ] 4.5 Pin 7: the short expression's walk at 390 with a fine pointer.
- [ ] 4.6 The mutants of design 4, pins 1, 3 and 4, by hand, each
      restored and logged.

## 5. Z4: the spec block

- [ ] 5.1 The ONE MODIFIED block lands as cut (the main block's 241
      lines kept, one of them re-wrapped where the law is inserted; 88
      lines added, none dropped): the master re-verifies it byte-exact
      against the main spec as the landing finds it (cut at `46a92390`; RE-CUT after
      fix-filter-picker-empty-listbox's archive: design 3.5).

## 6. The lane's gates

- [ ] 6.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/torFilter.spec.ts tests/torFilterBlocks.spec.ts
      --maxWorkers=2`) green whole.
- [ ] 6.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 6.3 `openspec validate fix-named-card-keyboard-walk --strict`
      green.
- [ ] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
- [ ] 6.5 `./devtool typos` green.
- [ ] 6.6 The AFTER pairs (design 4, pin 8): the cells of 1.3 shot
      again. ORACLE: the landing's ring as before (the look kept); one
      shot with the ring on the expression block after an ArrowDown
      (its text scrolled), both themes at 1440.
- [ ] 6.7 `dev lint`, once, at the end.

## 7. Reviews and landing (the master)

- [ ] 7.1 The reviews at design 9's tiers on one commit; one fix round
      answers both; the verdict text filed under the change.
- [ ] 7.2 The block re-verified byte-exact against the main spec as the
      landing finds it; landed
      after fix-filter-picker-empty-listbox (design 3.5), the block re-cut
      from its archive.
- [ ] 7.3 The web gates at the landing, on the committed tree:
      `bash scripts/token-lint.sh` and the LAW specs by file
      (`glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
      `reportTypeFloor.spec.ts`); the ratchet lists still empty. The web
      surface: the Test runs list's filter bar and its named card.
- [ ] 7.4 The ledger lines (A12): the regression closed by this change's
      commit (the record: the sibling design's 5 (a) and (b)); design
      6's findings before the master.
- [ ] 7.5 Archive the change.
