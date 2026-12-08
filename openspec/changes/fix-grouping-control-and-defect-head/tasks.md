# Tasks: fix-grouping-control-and-defect-head

Lane law (AGENTS.md): every command through the devtool (`dev test <Focus> <pkg>` focused, `dev build`, `dev check`; `dev lint` ONCE, at the end). The web unit slice runs by hand, the lane-worker law's form (`cd web && pnpm run test <spec files> --maxWorkers=2`; `test` is `vitest run`; the devtool's `dev test` is Go's `testf`, takes a Go package and runs no vitest: `web` has no Go test files, so `dev test <Focus> web` reads green over nothing). The implementer never commits; the master lands by strict pathspec and re-checks the committed tree. Code by symbol; test mechanics are the implementer's (A4). Five zones (design 7). The change lands AFTER C2 (`improve-dashboards-2`).

## 1. Z1: the primitive, its picker and the styleguide's line (F1, F3, N1, F7)

- [ ] 1.1 F1: in `TorGroupLevels.vue`'s `@media (pointer: coarse)` block, in this order: `.tgl-add { min-width: 44px; min-height: 44px }` (first: `runsFilterBar.spec.ts` R4 pins that text), `.tgl-chip { min-height: 44px }`, the R2 rule (`.tgl-pick.tor-hit`, `.tgl-x.tor-hit`: `min-width` and `min-height` 44, inline-flex centred), then the band rule `.tgl-band .tgl-add { min-height: 0 }` (the add alone: the chip keeps the floor, filling the band host's row); the prop `band` (default off) puts `tgl-band` on the root (design 1, D1).
- [ ] 1.2 N1: `write` answers whether its grammar changes the levels (`serializeLevels(next)` against `serializeLevels(levels.value)`), its clear on entry kept; `refocusChip(i, changed)` arms only on it; `onChipPick`'s three rows pass the answer; the comment above `refocusIdx` names the law and this change (design 3).
- [ ] 1.3 F3: `remove(i)` calls `refocusChip(i, ...)`; `onAdd`'s dimension row, under `hostVocab` at the ceiling, calls `refocusChip(next.length - 1, ...)` (design 3, D3, D4).
- [ ] 1.4 F7: in `TorGroupByPicker.vue` the decorations (`.tgp-type`, `.tgp-key`) yield before `.tgp-name` (design 5, D6), on C2's landed picker.
- [ ] 1.5 Docs (R4): `web/STYLEGUIDE.md`: under "A11y floors" the grouping add trigger leaves the list of the triggers whose height is kept at coarse, and the technique's sentence names the box opt-in (`base.css`'s carve-out); under "The grouping levels" the pick, remove and add buttons' sentence gains the box law with its band exception (design 1, D1).
- [ ] 1.6 Nothing else: the watcher on `levels`, `move`, `applyQuick`, `TorPopover.vue` and `lib/groupDims.ts` untouched.

## 2. Z2 and Z3: the composable and the lane (F2, F1)

- [ ] 2.1 F2: `useWheelSideways.onWheel`: the write, then the read-back (a move under half a pixel the wheel's way is none); a no-move write takes the at-end branch (`forward(e, toEnd)`); `preventDefault` after a move only; the header comment's N1 guardrail gains the sentence (design 2). In `tests/defectsLook.spec.ts` the composable's source pin ("the release forwards...") is re-worded to the new law: a prevent follows a write that moved, the no-move branch never prevents (R6).
- [ ] 2.2 F2: `RegistryLane.vue`'s two snap rules (`.rl-quick`, `.chiprow`) scope to `@media (pointer: coarse)` alone (design D2).
- [ ] 2.3 F1: `RegistryLane.vue`'s R2 block is dropped; its `TorGroupLevels` passes `band`; the control-height rule and the `::before` bands stay (design 1).

## 3. Z4: the head (F4)

- [ ] 3.1 `timelineHead(ticks)` in `overview/defectOverview.ts`; `stripHead` and `leadIn` read from it; the "none" branch and the ten-dot window leave `leadIn`; `DOTS` stays for the dots; the singular "run" at N of 1 stays in the one function (design 4, D5).

## 4. The pins (design 8) and the mutants

- [ ] 4.1 P1 to P4 in `torGroupLevels.spec.ts`: new describes at the file's end, by testid and `data-level`, never chip text; the sentinel placed after the picker's own return has landed.
- [ ] 4.2 P5, five hosts: the floors at 390 touch by `hitBox` on Cases (`ds-cases-grouping`, 390 and 360: the add from flat, then the pick, the x and the chip's height), Test runs (`ds-runs-floors`: under one level, the pick, the x and the chip's height), a board's filter bar and the builder's settings row (`dashboards.e2e.ts`, its create-and-clean seed: the add from flat, then the pick and the x); the registry: its floors P6 as it is, and its quick row measured 44 px tall with its chip at 44 filling it.
- [ ] 4.3 P6, two contexts (`ds-defects-look`): (a) a FINE pointer at 640 and 390: 100 px notches and 4 px steps walk the strip by their own pixels to its end, then the lane's scroller (640) or the container under the pointer (390); (b) a coarse pointer at 390 with a mouse wheel: a step the snap rounds back moves the container under the pointer; never nothing, never swallowed.
- [ ] 4.4 P7: `defectsHeaderFx.spec.ts` (the two "none" pins and the `not.toMatch` line beside them re-worded to "0", the thirty-run pin added) and `defectsFactsFx.spec.ts` (the lead-in equals `stripHead` on one feed).
- [ ] 4.5 P8: the picker's "No grouping" name whole at 390 (`ds-runs-narrow`).
- [ ] 4.6 The mutants, logged (A9): design 8's last column, each restored, green.

## 5. The gates

- [ ] 5.1 The unit slice by file, the by-hand form above: `tests/torGroupLevels.spec.ts`, `tests/defectsHeaderFx.spec.ts`, `tests/defectsFactsFx.spec.ts`, `tests/torGroupByPicker.spec.ts` (C2's file, landed first), `tests/defectsLook.spec.ts`, `tests/runsFilterBar.spec.ts`, green whole; the journeys of 4.2, 4.3 and 4.5 green on the seed.
- [ ] 5.2 `dev build` and `dev check` (the lane gate) green.
- [ ] 5.3 `openspec validate fix-grouping-control-and-defect-head --strict` green.
- [ ] 5.4 `bash scripts/check-vocabulary.sh` green over the tree, the change's own files included.
- [ ] 5.5 `./devtool typos` green.
- [ ] 5.6 The screenshots for the UI review (design 9): Cases, Test runs, a board's filter bar and the registry at 390 and 360 touch, the chip row (the registry's row unmoved); the Test runs add picker at 390; both themes.
- [ ] 5.7 `dev lint`, once, at the end.

## 6. The landing (the master's)

- [ ] 6.1 The reviews at design 9's tiers; a fix round answers a fix-first.
- [ ] 6.2 AFTER C2 (design 7): C2's tip moved past the spec's first reading (`ae6f6e5e`, then `1f693887`; the order stands), so it is re-read at the landing; the two MODIFIED blocks of `web-ui-defects` and the one of `design-system` re-verified byte-exact against the main spec as the landing finds them (C2's delta re-cuts the same requirement; its text in the clone predates the host-vocabulary paragraph, `maxLevels`'s ceiling and the three unify-defects-runs-look scenarios, and C2's design 9 rebases it on the archived block at its landing: the block found here still carries them, or the landing stops and the block is re-cut first), and `web/STYLEGUIDE.md`'s two passages read as C2 left them. `tests/journey/dashboards.e2e.ts` is read as C2 left it (its R6.3 and F-3 legs stay green beside this change's).
- [ ] 6.3 The ledger line (A12) carries F5 and F6 verbatim with their causes (the polish change), N2 (the archived `tasks.md`'s "44 of 44" reads "42 of 42": the A8 fold) and the styleguide line on the focus return queued for the micro-change (A13); none is dropped.
- [ ] 6.4 Archive the change.
