# Tasks — fix-compare-shell-contrast

Per item, cells BEFORE fixes in every section, and item 1 (`.cmv-setbase`
step-up) BEFORE item 3 (7a turns on) so L21 stays at 0 violations on the
tree (hard rule 9). Lane law (AGENTS.md): commands through the devtool;
vitest slice by hand at `--maxWorkers=2`; NEVER `pnpm install` while
`web/node_modules` is a symlink (build by hand under
`scripts/compile-slot.sh`, or private install in a self-contained
clone); `dev lint` ONCE at the end; implementer never commits (master
lands by strict pathspec, A17). Code by symbol; test mechanics are the
implementer's (A4). Logs under `~/.tmp-ci/csc-impl-logs/`.

## 0. Baseline and red oracle

- [x] 0.1 Verify the tip reads as design 0 states: `.cmv-hist-row:hover`
      paints `--color-control-bg-hover` before `.cmv-hist-row.target` in
      `CompareModeView.vue`, `.cmv-setbase` has no target-row step-up,
      `CompareShell.vue` `.csh-rail` paints `--color-bg-raised`, and
      `scan.ts` carries the blanket own-background skip in per-file L21.
- [x] 0.2 Run the tip-green unit baseline by hand (`--maxWorkers=2`):
      `tests/statusContrast.spec.ts`, `tests/designSystemLaw.spec.ts`,
      `tests/designSystemLaw.fixtures.spec.ts`,
      `tests/compareAnatomy.spec.ts` (all green before the first edit).

## 1. Z3 & Z1: contrast gate cells first, then items 1 & 2 (`CompareModeView.vue`)

- [x] 1.1 In `web/tests/statusContrast.spec.ts` (Z3), add `'row-hover'`
      -> `'--color-row-bg-hover'` to `FillKind` / `FILL_SLOT`, and add
      an explicit `kind === 'row-hover'` branch in `compositeFill`
      reading `alphaHexLiteral` ALONE (mirroring `diff-subtle`'s
      per-kind guard so token-hued and two-token `color-mix()` drifts on
      `--color-row-bg-hover` skip instead of falling through `fillMix` /
      `fillTwoMix`; leave `'pressed'` untouched).
- [x] 1.2 In `web/tests/statusContrast.spec.ts` (Z3), add the sibling
      describe block pinning `H-fill`, `H-shape`, and `H1` to `H5` (5
      sites, 10 pairs; `H3`–`H5` each derive their row-hover fill layer
      from `.cmv-hist-row:hover`'s own `background` declaration and
      skip/red on any unknown token or literal; `SITES_3` and
      `CLASS_FILL_QUIET_WORDS` untouched). Confirm `H1`, `H2`'s
      source-law pin, `H3`, `H4`, `H5`, `H-shape`, and `H-fill` RED on
      the unedited `CompareModeView.vue` (while `H2`'s ratio pin passes
      until `m-H2` once `H1` lands).
- [x] 1.3 In `web/src/views/CompareModeView.vue` (Z1, style block alone;
      item 1): declare `.cmv-hist-row.target .cmv-setbase`
      (`--color-text-secondary`) and `.cmv-hist-row.target
      .cmv-setbase:hover` (`--color-text-primary`) after
      `.cmv-setbase:hover`, with a comment naming L21, this change,
      `ParamVariantTable.vue`'s precedent, and the measured ratios.
      Keep `.cmv-setbase` on `--color-text-muted` and `background: none`.
- [x] 1.4 In `web/src/views/CompareModeView.vue` (Z1, style block alone;
      item 2): change `.cmv-hist-row:hover` to `background:
      var(--color-row-bg-hover)` (kept BEFORE `.cmv-hist-row.target`),
      and update the stale hover-ratio line in the 8-line grouped
      step-up rule's comment (leaving all 8 selector lines untouched).
      `CompareShell.vue` stays untouched.
- [x] 1.5 Re-run `tests/statusContrast.spec.ts` and
      `tests/compareAnatomy.spec.ts`: all green (`H1`–`H5`, `H-shape`,
      `H-fill`, and all standing cells pass).

## 2. Z2: L21's narrowed own-background exemption (item 3: cut 7a)

- [x] 2.1 In `web/tests/designSystemLaw.fixtures.spec.ts` (Z2), add the
      `O1` fixture block covering both arm 3 (template arm) and arm 2
      (compound-descendant arm), `background` and `background-color`,
      all surface vs non-surface values, last-declaration precedence,
      optional trailing semicolon, and same-element withdrawal without
      hiding a companion ancestor placement (design 5 `O1`). Confirm
      `O1` REDS against the landed blanket skip.
- [x] 2.2 In `web/tests/designSystemLaw.spec.ts` (Z2), add the `O3`
      block pinning L21 at 0 violations, all 12 `known/*.json` slices
      empty with 0 waivers, and the two in-memory self-checks dropping
      `.cmv-hist-row.target .cmv-setbase` and `.pvt-row.target
      .pvt-setbase`. Confirm `O3`'s self-checks RED against the landed
      blanket skip.
- [x] 2.3 In `web/tests/designLaw/scan.ts` (Z2), narrow per-file L21's
      own-background exemption (arms 2 and 3) per design 3: only a
      surface declaration (`var(--color-bg-…)` or an opaque 3-/6-digit
      hex or non-keyword named colour; last `background` /
      `background-color` declaration in the block, ending on `;` or
      block close) withdraws ancestor placements; any own `background` /
      `background-color` keeps withdrawing same-element placements in
      arm 3 without hiding ancestor placements. Leave G7
      (`l21CrossFilePlacements`), G1–G6, 7b, `FILL_BG`, and all other
      laws untouched.
- [x] 2.4 Re-run `tests/designSystemLaw.spec.ts` and
      `tests/designSystemLaw.fixtures.spec.ts`: all green, L21 reads 0,
      all 12 `known/*.json` slices empty.

## 3. Z4: Journey cells (`compare-matrix-contrast.e2e.ts`)

- [x] 3.1 Extend `web/tests/journey/compare-matrix-contrast.e2e.ts` with
      `J1` (design 5): dedicated self-seeded `csc-hist` fixture (3
      testruns of one testcase, idempotent by `external_ref`), both
      themes, 1440 and 390, asserting target-row `.cmv-setbase` hidden
      at rest / secondary >= 4.5:1 on row hover & focus / primary >=
      4.5:1 on verb box hover, plain-row hover `.cmv-setbase` muted >=
      4.5:1 / `.cmv-hist-run` >= 4.5:1 / `.cmv-setbase:hover` primary >=
      4.5:1, and axe `color-contrast` 0 violations & 0 incomplete across
      target, plain, and base hovered rows (wait on stable facts, no
      unjustified fixed sleeps).
- [x] 3.2 Run `compare-matrix-contrast.e2e.ts` against a fresh build on
      a private port (server pid recorded, streams closed, stopped via
      `scripts/stop-recorded-pid.sh`): all cells green.

## 4. Z5: Docs and mutants (A9: reviewer re-runs them)

- [x] 4.1 Update `web/STYLEGUIDE.md` (the L21 grammar-lines list: add
      the narrowed own-background line beside 7b) and
      `web/styleguide/audit.md` (add the 7a own-background sentence
      beside G7 and 7b; leave the stale "custom-surface licence"
      paragraph untouched).
- [x] 4.2 Replay and log every mutant of design 5 (`m-H1`, `m-H2`,
      `m-H3`, `m-order`, `m-row-hover`, `m-O1a` to `m-O1e`): each reds
      at its named pin(s), each restored green; record tails in the
      handoff.

## 5. Deltas and gates

- [x] 5.1 Run `python3 ~/.tmp-ci/csc-spec-logs/build-deltas.py --check`
      on the landing tip: all three MODIFIED blocks match derivation,
      `TOTAL lost words: 0`.
- [x] 5.2 Run the focused unit slice by hand (`--maxWorkers=2`):
      `statusContrast.spec.ts`, `designSystemLaw.spec.ts`,
      `designSystemLaw.fixtures.spec.ts`, `compareAnatomy.spec.ts`.
- [x] 5.3 Run the web gates required at every landing (named in handoff
      for the master's committed-tree check): `bash scripts/token-lint.sh`,
      `glyphLaw.spec.ts`, `designSystemLaw.spec.ts` (all 12 known lists
      empty), `reportTypeFloor.spec.ts`; web surfaces moved:
      `CompareModeView.vue` (history rail hover/focus states only; 0
      visual baselines moved).
- [x] 5.4 Run `openspec validate fix-compare-shell-contrast --strict`,
      `bash scripts/check-vocabulary.sh`, `./devtool typos`, and
      `dev lint` (once, at the end).

## 6. Landing (the master's)

- [x] 6.1 Parallel reviews on the same commit (A10, A18, A19): GLM-5.4
      code review and GLM-5.3 UI review (before/after pairs at 1440 and
      390 in both themes, proving at-rest 0-px identical and hovered /
      focused axe 0 violations); any re-check on GLM-5.3; Claude
      reserved for the train's batched confirmation.
- [x] 6.2 Re-verify the three MODIFIED delta blocks against the main
      specs at landing (`TOTAL lost words: 0`), run the train's
      committed-tree check (A17), append the ledger beat carrying design
      8's returned items verbatim, and archive the change.
