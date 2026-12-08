# Tasks: fix-popover-wrapper-overhang

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf` and runs no vitest). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Four zones (design 5). No in-flight change touches them; FIRST IN THE QUEUE.

## 1. Z1: the engine (`TorPopover.vue`)

- [x] 1.1 (IMPLEMENTER'S NOTE, returned to the master: the read as designed still widened the page for ~200ms at isMobile 390 — vueuc's placement and the read's own forced layout run with the wrapper unshifted, the layout viewport grows and shrinks back late. Landed: the wrapper is parked at `-10000px` for the read (the offset added back) and the read runs at the `v-placement` attribute's MutationObserver microtask, the frame loop as the fallback; the unit stub moves with the wrapper's translate.) `measureShift`: the write lands on THE WRAPPER — the panel's `.v-binder-follower-content` ancestor, the element the `v-placement` wait already reads — as the individual `translate` property (`<shift>px 0`), in the frame callback that read the placed box, the wrapper's `translate` cleared before the box is read (the UN-shifted place: design 2); `panelStyle` carries the width alone (no `translate` on the card); never `transform` (vueuc rewrites it at every placement: design 2). The read, the scale correction and the arithmetic stay as they are.
- [x] 1.2 The `shiftIntoView` prop's doc comment and the section comment above `measureShift` read the wrapper's law (the wrapper shifts, the card rides it, the page never widens); the reset watcher on `panelEl` stays, its unmount branch clearing the held wrapper's translate (the wrapper outlives the card: design 2).
- [x] 1.3 Nothing else: the tab contract, the resize rule, the outside listener, the hover preview and `layers.ts` untouched; no host edited (`TorGroupByPicker.vue`, `TorGroupLevels.vue`, the dashboards' two hosts, `RegistryLane.vue`, `CasesView.vue`, `TestRunsView.vue`).

## 2. Z2: the styleguide line

- [x] 2.1 `web/styleguide/TorPopover.md`, the `shiftIntoView` row: the WRAPPER takes the `translate` (the follower's content element, the one vueuc positions by `transform`; the card rides it and carries none of its own), read on the first placed frame before it paints, kept through the exit fade, cleared from the wrapper when the card unmounts; with the panel open the page never grows wider than its viewport (design 7).

## 3. Z3: the unit pins

- [x] 3.1 P1 to P3 (design 6) in `tests/ui/TorPopover.spec.ts`, the `shiftIntoView` describe re-titled (the wrapper shifts, the card rides it): every `translate` assertion moves to the wrapper's (`card.closest('.v-binder-follower-content')`) and the card's own reads `''` beside it; the fade pin reads the closing wrapper; the stubbed rects stay on the CARD (`stubBox`: the read is the card's, the write the wrapper's).
- [x] 3.2 The mutants, logged (A9): the landed shape (the shift on the card), the shift on both, the translate dropped, the reset moved to the close, the reset dropped; each restored, green.

## 4. Z4: the journeys

- [x] 4.1 `tests/journey/helpers.ts`: `PopoverFrame` gains `docWidth` (`document.documentElement.scrollWidth`), `vw` (`document.documentElement.clientWidth`) and the wrapper's `left` and `right`; `samplePopoverFrames` reads `translate` from the WRAPPER (`.tor-pop`'s `.v-binder-follower-content` ancestor) and the document in the same frame's callback (design 4).
- [x] 4.2 P4 (design 6), the finding's four cells at 390 touch (`isMobile` and `hasTouch`, the finding's recipe): the board bar's chip picker (`dashboards.e2e.ts`), the Test runs chip picker (`ds-runs-filter.e2e.ts`), the Cases add picker (`ds-cases-grouping.e2e.ts`), the registry's add picker (`ds-defects-look.e2e.ts`); 360 on the board bar and Cases. In every frame with a width `docWidth <= page.viewportSize().width` (the CONTEXT's width, never `innerWidth`); the wrapper's box inside at the gutter with the card's inside it; the wrapper's `translate` set, the card's `''`; every closing frame alike; `BottomBar`'s box equals its rest box (read before each open, within half a pixel). Opens by testid.
- [x] 4.3 P5: the scroll leg on Test runs at 390 (`ds-runs-filter.e2e.ts`): with the panel open, a page scroll (the trigger's scroller moves, asserted before the scroll) keeps the wrapper inside (its x and `docWidth`; its y follows the trigger) and `docWidth` at the context's width.
- [x] 4.4 P6: the standing F3 legs (`dashboards.e2e.ts`, `ds-runs-filter.e2e.ts`) green, their assertions unedited.
- [x] 4.5 The journey mutants, logged (A9): the landed shape (P4 reds: 470, 474, 514, 397); the shift written as `transform` (P5 reds: the wrapper back at its edge after the scroll); each restored, green.

## 5. The gates

- [x] 5.1 The unit slice by file, the by-hand form above: `tests/ui/TorPopover.spec.ts` green whole.
- [x] 5.2 The journeys of 4.2 to 4.4 green on the seed (the lane's focused runs; the battery is the master's quiet-window job).
- [x] 5.3 `dev build` and `dev check` (the lane gate) green. (by hand: the lane never runs the installing recipes; the hand build stood in)
- [x] 5.4 `openspec validate fix-popover-wrapper-overhang --strict` green.
- [x] 5.5 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [x] 5.6 `./devtool typos` green.
- [x] 5.7 The screenshots for the UI review (design 8): the Cases add picker and the board bar's chip picker at 390 touch, both themes, `document.documentElement.scrollWidth` and `BottomBar`'s box in the record, beside the finding's two shots.
- [x] 5.8 `dev lint`, once, at the end. (by hand: `just lint`, whose recipe installs nothing)

## 6. The landing (the master's)

- [x] 6.1 The reviews at design 8's tiers; a fix round answers a fix-first.
- [x] 6.2 The MODIFIED block re-verified byte-exact against the main spec as the landing finds it (cut at `f331af12`; the additions are the one paragraph and the one scenario, nothing else).
- [x] 6.3 The ledger line (A12): O-1 of the landed re-confirmation closed by this change's commit; the polish micro (A13) unaffected.
- [x] 6.4 Archive the change.
