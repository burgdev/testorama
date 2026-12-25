# Tasks: simplify-filter-field

Rulings, pins (P1 to P16) and mutants are in `design.md`. Each cell is written
first and seen red, then the code. Focused cells run through the devtool;
`dev lint` runs once, at the end. The implementer never commits.

## 1. The before side

- [x] 1.1 Write `web/tests/journey/filter-field.e2e.ts`, shots before
      assertions, and run it on a build of the base: every shot of the evidence
      table saved with its sha256, the assertions red.
      Evidence: before-journey.log (base 14bdbdf5: 51 red, 8 green); shots and manifest in _work/shots/simplify-filter-field/before/.
- [x] 1.2 Write the unit cells for P5, P6, P9, P10, P12 and P14 to P16 and see
      them red.
      Evidence: unit-red-base.log (19 red), unit-red-base-refresh.log; P10 is a guard, green at the base; P14 is a journey bound, green at the base (before-p14.log).

## 2. The frame and the height

- [x] 2.1 `TorFilterPicker.vue`: the card's width, the shrinking key, the group
      pane on a phone; the unused `narrow` prop leaves (R1; P1, P2).
      Evidence: after-journey-final.log (P1, P2).
- [x] 2.2 `TorFilter.vue`: no empty conditions row, conditions and input on one
      line, bar and block layouts (R2; P3, P4).
      Evidence: after-journey-final.log (P3, P4).
- [x] 2.3 `base.css` and the input: one ring, with the forced-colours fallback
      (R3; P5).
      Evidence: after-journey-final.log, after-p5-final.log, unit-whole-web.log.

## 3. The refused filter

- [x] 3.1 `errorText.ts`: the `filter` kind and the one helper for its words
      (R4; P6).
      Evidence: unit-whole-web.log (errorText.spec.ts).
- [x] 3.2 `TorErrorState.vue`: the `actions` slot, its chapter and its
      styleguide section (R5).
      Evidence: unit-whole-web.log (torErrorState.spec.ts).
- [x] 3.3 `TestRunsView.vue` and `CasesView.vue`: the state, what leaves with
      it, the two verbs, their focus, the live event (R5; P7 to P10).
      Evidence: unit-whole-web.log (refreshStates.spec.ts), after-journey-final.log (P7, P8).
- [x] 3.4 `TorFilter.vue`: the inline line's words, verbs and place in the flow
      (R6; P11), and the two ends of the sentence it reads (P17).
      Evidence: unit-whole-web.log (torFilter.spec.ts), after-journey-final.log (P11), go-pkg-query.log (P17).

## 4. The icons, help and words

- [x] 4.1 Save and Expand only with a filter; the landing after the dialog (R7;
      P12, P15).
      Evidence: unit-whole-web.log, after-journey-final.log (P12, P15).
- [x] 4.2 "Filter syntax" in the picker's foot, its landing, its coarse floor,
      the list's cap (R7; P13, P14).
      Evidence: after-journey-final.log (P13, P14).
- [x] 4.3 The cases placeholder, the resting field, the accessible name (R8;
      P16).
      Evidence: unit-whole-web.log, after-journey-final.log (P16).
- [x] 4.4 `FilterHelpDialog.vue`: the sentence that names the terminal icon.
      Evidence: unit-whole-web.log.

## 5. The pins that move, and the docs

- [x] 5.1 Re-pin the unit, journey and visual cells the zone names. A cell that
      opened Expand on an empty filter gets a filter first, or the shortcut;
      none is loosened or deleted. The screenshot sweep's two openers follow.
      Evidence: after-journey-others.log, after-repins.log, visual-coarsefloor.log, sweep-chains.log.
- [x] 5.2 `DESIGN.md` (Filter geometry) and `web/STYLEGUIDE.md` (A11y floors:
      which icons the bar has, and when).
      Evidence: land-check.log.

## 6. The checks

- [x] 6.1 The unit cells, the law specs and `scripts/token-lint.sh` green.
      Evidence: unit-whole-web.log (337 files, 5626 tests), land-check.log (design-law, token-lint).
- [x] 6.2 `filter-field.e2e.ts` and every journey file touched in 5.1 green on
      the built tip.
      Evidence: after-journey-final.log (59 of 59), after-journey-others.log, after-repins.log.
- [x] 6.3 Every mutant of the acceptance table run once and seen red.
      Evidence: mutants/final.log (64 of 64 red).
- [x] 6.4 The after side by the same recipe; the pair, the axe readings and the
      measured numbers in the handoff.
      Evidence: _work/shots/simplify-filter-field/{before,after}/manifest.jsonl (87 pairs).
- [x] 6.5 The key-view baselines that red, listed for the landing.
      Evidence: visual-tip.log, visual-base.log (11 of 18 key views red, the same 11 at the base; none retaken).
- [x] 6.6 `dev lint` once, `openspec validate simplify-filter-field --strict`.
      Evidence: dev-lint.log (0 issues), land-check.log (openspec).
