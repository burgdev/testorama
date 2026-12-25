# Tasks: simplify-filter-field

Rulings, pins (P1 to P16) and mutants are in `design.md`. Each cell is written
first and seen red, then the code. Focused cells run through the devtool;
`dev lint` runs once, at the end. The implementer never commits.

## 1. The before side

- [ ] 1.1 Write `web/tests/journey/filter-field.e2e.ts`, shots before
      assertions, and run it on a build of the base: every shot of the evidence
      table saved with its sha256, the assertions red.
- [ ] 1.2 Write the unit cells for P5, P6, P9, P10, P12 and P14 to P16 and see
      them red.

## 2. The frame and the height

- [ ] 2.1 `TorFilterPicker.vue`: the card's width, the shrinking key, the group
      pane on a phone; the unused `narrow` prop leaves (R1; P1, P2).
- [ ] 2.2 `TorFilter.vue`: no empty conditions row, conditions and input on one
      line, bar and block layouts (R2; P3, P4).
- [ ] 2.3 `base.css` and the input: one ring, with the forced-colours fallback
      (R3; P5).

## 3. The refused filter

- [ ] 3.1 `errorText.ts`: the `filter` kind and the one helper for its words
      (R4; P6).
- [ ] 3.2 `TorErrorState.vue`: the `actions` slot, its chapter and its
      styleguide section (R5).
- [ ] 3.3 `TestRunsView.vue` and `CasesView.vue`: the state, what leaves with
      it, the two verbs, their focus, the live event (R5; P7 to P10).
- [ ] 3.4 `TorFilter.vue`: the inline line's words, verbs and place in the flow
      (R6; P11), and the two ends of the sentence it reads (P17).

## 4. The icons, help and words

- [ ] 4.1 Save and Expand only with a filter; the landing after the dialog (R7;
      P12, P15).
- [ ] 4.2 "Filter syntax" in the picker's foot, its landing, its coarse floor,
      the list's cap (R7; P13, P14).
- [ ] 4.3 The cases placeholder, the resting field, the accessible name (R8;
      P16).
- [ ] 4.4 `FilterHelpDialog.vue`: the sentence that names the terminal icon.

## 5. The pins that move, and the docs

- [ ] 5.1 Re-pin the unit, journey and visual cells the zone names. A cell that
      opened Expand on an empty filter gets a filter first, or the shortcut;
      none is loosened or deleted. The screenshot sweep's two openers follow.
- [ ] 5.2 `DESIGN.md` (Filter geometry) and `web/STYLEGUIDE.md` (A11y floors:
      which icons the bar has, and when).

## 6. The checks

- [ ] 6.1 The unit cells, the law specs and `scripts/token-lint.sh` green.
- [ ] 6.2 `filter-field.e2e.ts` and every journey file touched in 5.1 green on
      the built tip.
- [ ] 6.3 Every mutant of the acceptance table run once and seen red.
- [ ] 6.4 The after side by the same recipe; the pair, the axe readings and the
      measured numbers in the handoff.
- [ ] 6.5 The key-view baselines that red, listed for the landing.
- [ ] 6.6 `dev lint` once, `openspec validate simplify-filter-field --strict`.
