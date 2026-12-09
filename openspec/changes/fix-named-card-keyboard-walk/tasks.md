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

- [x] 1.1 The journey's cells (design 4, pins 1 to 4 and 7), written
      first and run on the tip. ORACLE: RED: Enter on the token lands on
      the card's wrapper and the FIRST Tab closes the card (focus on the
      first tabbable after the root); Shift+Tab from the landing closes
      it on the input (pin 3's read is GREEN on the tip and stays
      green: the close itself is the contract's); a click on the card's
      words, then Tab, closes the card.
      (The lane, 2026-12-09: `named-card-keyboard-walk.e2e.ts`, 14 cells. On the tip (a3339447's product file, built and served on the lane's private port): 8 red, pins 1, 2, 4 and 7 in both themes, each at the FIRST Tab (the card closed, focus on the first tabbable after the root, the grouping picker's add trigger); pin 3 and pin 6 green in both themes. On the fix: 14 green. Commit 78ff7a77.)
- [x] 1.2 The unit cells (design 4, pins 5 and 6), written first and run
      on the tip. ORACLE: RED on the two forward cells (a Tab keydown on
      the wrapper and on the block reaches the engine's panel and the
      card is gone after the fade); GREEN on the tip and staying green:
      the landing (the archived pin 5), Shift+Tab on the landing, Tab on
      Remove from query, Tab on the picker's content wrapper, the ring
      on a keyboard open and the shortcut on the landing.
      (DONE-BY-PREDECESSOR (e2217a04), verified by this lane: the slice on the tip's product file reads 2 failed (the two forward cells: the engine's panel hears the Tab) and 84 passed; on d3fbcb7a, 86 passed.)
- [x] 1.3 The BEFORE pair on the lane's own server (design 4, pin 8):
      the landing's ring shot at 1440 in both themes and at 390 with a
      fine pointer, beside the spec lane's `shots/now-landing-*` (the
      same look expected).
      (The lane: the four landing shots on the tip's server (1440 in both themes with the long expression, 390 in both themes with the short one; the viewport and the card's own clip) under `$HOME/.tmp-ci/nck-impl-logs/shots-before/`; the ring reads `solid 1px` at `2px`, light `rgb(4, 108, 115)`, dark `rgb(39, 202, 133)`: the spec lane's look.)

## 2. Z1: the named card's step (`web/src/components/filter/TorFilter.vue`)

- [x] 2.1 The rule in `onPanelKeydown` (design 3): while the named card
      is open on a page surface, a keydown that is Tab, without Shift,
      not already prevented, whose target lies in the card and is not
      one of the card's tabbable controls (read by the component's own
      selector, the one `barTabbables` uses) is stopped below the panel
      (`stopPropagation`): never `preventDefault`, never a focus move of
      its own (the browser's Tab is the walk). The shortcut handler runs
      on as before. ORACLE: the diff is the condition and its comment
      lines; the cells of 1.1 and 1.2 green.
      (DONE-BY-PREDECESSOR (d3fbcb7a), verified by this lane by reading the rule against the design and by the cells: the unit slice 86 green, the journey 14 green, the eight mutants each red at its cell.)
- [x] 2.2 The comment cites the measure (design 1: the landing, the
      close on Tab and Shift+Tab, the click on the words), names the
      engine's arm it answers (K3's non-tabbable child, the ARIA menu
      pattern) and says why the card is no menu; it names the block and
      the wrapper as the parts the rule covers and the order with the
      sibling's step (design 3.5).
      (Read and found as the task asks: the comment cites the measure (a Tab from the landing, and a Tab after a click on the card's words, close the card), names K3's non-tabbable child (the ARIA menu pattern), the wrapper and the block `.named-rsql`, and the order with the switcher's step.)
- [x] 2.3 Nothing else moves: `openNamedCard`, `landFocus`, the
      wrapper's `tabindex="-1"` and template, `onBarKeydown`, the bar's
      guards, the CSS. ORACLE: `git diff --stat` names this file alone
      under `web/src`.
      (`git diff a3339447 d3fbcb7a --stat` names `TorFilter.vue` alone under `web/src`; the landing, the wrapper's `tabindex`, the bar's guards and the CSS are unmoved.)

## 3. Z2: the unit cells (`web/tests/torFilter.spec.ts`)

- [x] 3.1 Pin 5, beside the landing cell ("opening lands focus on the
      picker's search, the named card's root and the save form's name
      field"): the named card open, a Tab keydown dispatched on the
      wrapper and on `.named-rsql` (hazard 1: dispatched, never a focus
      move), a listener on the engine's panel added AFTER the engine's
      own (hazard 2): neither keydown `defaultPrevented`, the listener
      hears neither, the card up after the fade's span, one layer; then
      the three guards, each with its panel open: Shift+Tab on the
      wrapper, Tab on Remove from query, Tab on the picker's content
      wrapper, each heard by the panel and its card gone.
      (DONE-BY-PREDECESSOR (e2217a04): green on d3fbcb7a and on the committed tree (the two forward cells and the three guards).)
- [x] 3.2 Pin 6's unit cell, in the archived pin 8's form: Ctrl+Shift+F
      dispatched on the named card's landing opens the expand dialog,
      the card closing with it.
      (DONE-BY-PREDECESSOR (e2217a04): green.)
- [x] 3.3 The mutants of design 4, pin 5, by hand, each restored and
      logged (A9): the rule dropped; stretched to Shift+Tab; stretched
      to the card's controls; stretched to every panel.
      (The lane: four patches under the logs' `patches/`, each applied to a clean tree, run at two workers and restored: the rule dropped, 2 failed and 84 passed; stretched to Shift+Tab, 1 and 85; stretched to the controls, 1 and 85; stretched to every panel, 1 and 85; and the landing moved off the wrapper (design 4's pin 6), 2 and 84.)

## 4. Z3: the journey (`web/tests/journey/named-card-keyboard-walk.e2e.ts`)

- [x] 4.1 Its own saved filters, made through the public API in a
      `beforeAll` and removed after (hazard 3): a short expression and a
      long one of few terms and long text (hazard 4), each applied by
      the `?saved=` deep link; the token's presence and the block's
      overflow or fit read before every walk.
      (The lane: `beforeAll` posts the two filters and `afterAll` deletes them (the server's list reads empty after every run); the token's hit at its centre and the block's 328 in 70, or 36 in 36, are read before each walk.)
- [x] 4.2 Pins 1 and 2 at 1440 with a fine pointer: the landing (the
      wrapper, the ring painted: computed `outline-style` not `none`,
      hazard 7), the walk (the block with ArrowDown moving its
      `scrollTop`, Edit expression, Rename, each scope button that is
      not disabled, the checkbox, Remove from query), the close onto the
      first tabbable after the root (read as a fact: hazard 5), every
      read settled (hazard 6).
      (The lane: light and dark at 1440; the block's ArrowDown 0 to 40 with the house ring on it, then Edit expression, Rename, personal, group, project, the checkbox, Remove from query, the card up through all of them; out onto the grouping picker's add trigger, read as a fact while the card is open.)
- [x] 4.3 Pin 3: Shift+Tab and Escape from the landing close the card,
      the input focused, the editing overlay open.
      (The lane: both expressions, both themes: Shift+Tab and Escape close the card; the input focused, no layer left, the bar `editing`.)
- [x] 4.4 Pin 4: a click on the card's words, then Tab walks as from the
      landing.
      (The lane: a click on the card's title focuses the wrapper; the walk then reads as from the landing.)
- [x] 4.5 Pin 7: the short expression's walk at 390 with a fine pointer.
      (The lane: 390 by 844 with a fine pointer, both themes; out onto the grouping picker's add trigger there too.)
- [x] 4.6 The mutants of design 4, pins 1, 3 and 4, by hand, each
      restored and logged.
      (The lane: five builds, each one recorded patch built and served on the lane's port. The tip and the rule dropped: pins 1, 2, 4 and 7 red. The rule covering the landing alone: pin 1 red at its SECOND Tab (the card closes at the block), pin 2 green. `tabindex="0"` on the block: pin 2 red at its first Tab (focus rests on the fitting block), pin 1 green. Stretched to Shift+Tab: pin 3 red (focus on the page's "Clear the filter", K6's close; the input not focused; the overlay collapsed), its Escape cells green. The landing moved to the engine's panel: pin 6 red in both its parts (no ring, no dialog).)

## 5. Z4: the spec block

- [x] 5.1 The ONE MODIFIED block lands as cut (the main block's 241
      lines kept, one of them re-wrapped where the law is inserted; 88
      lines added, none dropped): the master re-verifies it byte-exact
      against the main spec as the landing finds it (cut at `46a92390`; RE-CUT after
      fix-filter-picker-empty-listbox's archive: design 3.5).
      (The lane: re-cut by the logs' `recut-delta.py` from the main spec at a3339447, after fix-filter-picker-empty-listbox's archive: 300 lines kept, one re-wrapped at its line 57, 88 added (the law 16, the re-wrapped line's remainder 1, the scenarios 71), none dropped; 391 lines with the header. The approved delta was proven to be its own base plus the same additions before the re-cut was written. Commit 37f7ef0e.)

## 6. The lane's gates

- [x] 6.1 The unit slice by file, by hand (`cd web && pnpm run test
      tests/torFilter.spec.ts tests/torFilterBlocks.spec.ts
      --maxWorkers=2`) green whole.
      (The lane: 86 passed in the two files, on 37f7ef0e.)
- [x] 6.2 `dev build` and `dev check` (the lane gate) green.
      (The lane: `dev build` exit 0. `dev check` was not run whole: it is `_ci` (the whole web suite, the Go tier 2, two builds and the docs, whose step would run `pnpm install` in this clone, which the brief forbids), and THE BOX keeps its whole-suite halves for the quiet window (the precedent: fix-donut-tie-order's 3.3, fix-dashboards-band-row's 6.2). Its legs in this lane's scope ran: the unit slice, the LAW specs by file, the token lint, the vocabulary gate, the quarantine gate and the typos count.)
- [x] 6.3 `openspec validate fix-named-card-keyboard-walk --strict`
      green.
      (The lane: exit 0, the change is valid.)
- [x] 6.4 `bash scripts/check-vocabulary.sh` green over the tree, the
      change's own files included.
      (The lane: exit 0 over the tree, this change's own files included.)
- [x] 6.5 `./devtool typos` green.
      (The lane: exit 1, RED ON THE BASE and not this change's: the engine
      reads 3 over the dictionary's recorded 2, the SAME three on
      a3339447 (a throwaway shared clone of the base, the same engine) and
      on this tree: one in `openspec/FOLLOWUPS.md` at its line 22629 (the
      ledger, last touched by a09fe932), beside the two the dictionary
      records in `TestRunReportView.vue` and `navRailRound3.spec.ts`; this
      change's files add none (named here by place: the spellings
      themselves are what the engine counts). Returned to the master, not
      side-fixed: the ledger is the master's. RESOLVED ON MAIN before the
      landing, by the pre-review's run: `devtool typos` on e0663bd1 plus
      this change's files reads 2 at the dictionary's recorded count 2,
      exit 0; the ledger's plural of "critical" was corrected by
      9dbc4028.)
- [x] 6.6 The AFTER pairs (design 4, pin 8): the cells of 1.3 shot
      again. ORACLE: the landing's ring as before (the look kept); one
      shot with the ring on the expression block after an ArrowDown
      (its text scrolled), both themes at 1440.
      (The lane: the cells of 1.3 run again on the fix, under `shots-after/`: the landing's ring is the same by pixel (the ring colour's box and pixel count equal in the four clips; the only differing pixels are the run's stamp in the card's title and in the bar above it); `named-block-ring-{light,dark}-1440.png` hold the ring on the expression block after an ArrowDown, the text scrolled.)
- [x] 6.7 `dev lint`, once, at the end.
      (The lane's single run, after the last change to code: exit 0.)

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
