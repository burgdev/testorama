# Tasks: refine-control-look

Rulings, cells and mutants are in `design.md`. Each cell is written first and
seen red, then the code. The implementer never commits.

Logs are named below; they sit in the lane's log folder, outside the tree.

## 0. The start

- [x] 0.1 `simplify-phone-lists` is on `main`. The lane starts from that tip and
      names it in the log.
      Base `e5f32288`, laid over the spec commit `9d28ac2e` as a patch
      (`main-overlay.patch`); no merge, rebase or commit.

## 1. The before side

- [x] 1.1 `web/tests/journey/control-look.e2e.ts` (J1 to J9), shots before the
      assertions, run on the base build: the shots saved, the cells red.
      `j-red-base.log`: J1, J2, J3, J4, J7, J8 red. J5, J6 and J9 hold on the
      base by nature (their mutants M9, M13, M16 red them); J6:
      `j6-red-base.log`, 12 of 12.
- [x] 1.2 `web/tests/controlLook.spec.ts` (U1 to U3), red on the base.
      `u-red-base.log`: 14 failed. U3 stands in `statusContrast.spec.ts`,
      beside the gate's reader.

## 2. The rules

- [x] 2.1 `base.css`: native controls inherit font and ink (R1).
- [x] 2.2 `brand.css`: the live control's fill, its children's and the pointer's (R2).
- [x] 2.3 `brand.css`: the two off forms, the chosen one and the parts (R3);
      `base.css`: the disabled select's border (R4).
- [x] 2.4 `App.vue`: the select's overrides (R4).
      And the text field's border, from 5.2: `j2-red-input.log` (dark red),
      `j-green-3.log`.
- [x] 2.5 `LabelKindRegistry`: the two house buttons, the icon-only one named, the
      sheet's own rule gone (R5).
      Green for 2.1 to 2.5: `u-green-2.log` 207 of 207, `j-green-3.log` 34 of 34.

## 3. The pins that move

- [x] 3.1 `statusContrast.spec.ts`, the Attach verb's site, and
      `entityIdPrefixOnFill.e2e.ts`, legs (a) and (g) at rest.
      `eid-oldpins-after.log` 6 red on the old pins, `eid-green-after.log` 18 of 18.
- [x] 3.2 The visual baselines, re-shot; each moved shot opened and named with its
      cause (`design.md`, "Evidence").
      44 files (`visual/moved.txt`, `visual/cmp.txt`, `visual/sheets/`).

## 4. The docs

- [x] 4.1 `DESIGN.md`, "Control looks": live, off solid, off dimmed, off chosen, with the
      token pairs; what grey means (R6). `web/STYLEGUIDE.md`: one line to it.

## 5. The proof

- [x] 5.1 The mutants M1 to M16, each red in its cell.
      `mutants/summary.log` (M1 to M7), `mutants/summary-2.log` (M8 to M16,
      M15 as two).
- [x] 5.2 The `NAutoComplete` field measured, live and off (Q2).
      `autocomplete.log`: live it rests on the raised surface; in dark it had
      no border, now it has the default one. Off cannot be reached (no
      `disabled` binding); with Naive's class forced it keeps Naive's colours.
- [x] 5.3 No control's height differs between the two sides at 1440 and 390.
      `walk-before.log`, `walk-after.log`: 0 height changes.
- [x] 5.4 The 28 pairs, both sides by one recipe, each log naming its commit and
      the shots' sums; axe on the seven surfaces.
      `_work/shots/refine-control-look/{before,after}/manifest.jsonl`,
      `pair-before.log`, `pair-after.log`; axe: nothing on either side.
- [x] 5.5 The gates: the token lint, the law specs (`designSystemLaw`, `glyphLaw`,
      `reportTypeFloor`), `buttonLaw` and `auditFixCluster2` unedited, the type
      check, `dev lint` once at the end, `openspec validate --strict`, typos,
      vocabulary.
      `token-lint.log`, `vitest-all.log` (351 files, 7562 passed, 2 skipped),
      `web-types.log`, `build.log`, `lint.log`, `openspec.log`, `typos.log`,
      `vocab.log`, `land-check.log` (green). The whole journey suite,
      `journey-full.log`: 1032 passed, 50 skipped, 1 timeout
      (`test-view-results-first`, over its 30 s on the base build too:
      `ab-before-1.log`, `ab-before-2.log`).

## 6. The review rounds' fix round

Logs are in the lane's `fixround/` log folder.

- [x] 6.1 The cures D1 to D5, F1 and F3 of the code and UI reviews, and their text
      folds. New cells J10 to J13 and J1's "Save icon"; J3 reads the live fill, J4
      the zero digits, U2 reads compounds. Red without the cures: `u-red-tip.log`
      (2 failed), `j-red-tip.log` (24), `j-red-tip-j4-j11.log` (8).
- [x] 6.2 The mutants M17 to M23, each red in its cell. M17: J10 on the unfixed
      source (`j-red-tip.log`). M18 to M20, M22, M23: `j-mutants-m18-m23.log`
      (6 failed). M21: `j-mutant-zindex-final.log` (4 failed, 16 "covered").
- [x] 6.3 The journey file on a fresh world, `j-final.log` (50 of 50). The type
      check, `web-types-final.log`. The law and touched specs,
      `vitest-focused-final.log` (677 passed, 2 skipped); the whole web suite,
      `vitest-all.log` (7562 passed, 2 skipped). ESLint, `eslint-final.log`; the
      token lint, `openspec validate --strict`, vocabulary, typos.
- [x] 6.4 Eight visual baselines retaken for the dimmed opacity,
      `visual-verify.log` (8 passed), causes in `visual/moved.txt`.
- [x] 6.5 The evidence pair, before at `e5f32288`, after with the fix round:
      `_work/shots/refine-control-look/fixround/{before,after}/manifest.jsonl`.
