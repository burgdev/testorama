# Tasks: fix-micro-2026-12-25-toast-law-cell

Private clone on branch `fix-micro-2026-12-25-toast-law-cell` at
`d2d9342c`; logs under `~/.tmp-ci/toastlaw-cure-logs/`; never commit (the
master lands by pathspec); zero `web/src`, zero Go, zero migrations, zero
justfile; the docs build is not run (the owner's word).

## 1. The red

- [x] 1.1 `vitest run tests/toastStoreLaw.spec.ts` on the untouched tree:
  RED. EVIDENCE: `10-law-red.log`, 1 failed, 1 passed; the one offender
  is the refused-save cell of `dashboardShellRoutes.spec.ts`.

## 2. The cure and its pins

- [x] 2.1 The cell reads `toastsOf(w)`; the unused `useToastStore` import
  goes; the assertion's text is unchanged.
- [x] 2.2 The law spec green. EVIDENCE: `20-law-green.log`, 2 passed.
- [x] 2.3 The cell's file green. EVIDENCE: `21-shellroutes-green.log`, 27
  passed.
- [x] 2.4 The mutant (the landing publishes no toast on a refused save;
  restored): the cell reds. EVIDENCE: `22-mutant-no-toast.log`, "expected
  '' to contain 'Not created'".

## 3. The spec

- [x] 3.1 The `test-harness` delta by `build-deltas.py` under the logs:
  the requirement carried whole, one scenario added. EVIDENCE:
  `31-assembler-check.log`, 9 scenarios carried, 1 added, 0 lines lost.

## 4. The gates

- [x] 4.1 `openspec validate fix-micro-2026-12-25-toast-law-cell --strict`
  (`32-validate.log`).
- [x] 4.2 The whole web unit suite once, under the compile slot.
  EVIDENCE: `40-unit-full.log`, 336 files passed, 5668 tests passed, 1
  skipped.
- [x] 4.3 `check-vocabulary.sh` OK (`50-vocab.log`); the typos count 2 of
  2 allowed (`51-typos.log`).
- [x] 4.4 ESLint on the touched file clean (`52-eslint.log`); `vue-tsc`
  over the test files clean (`53-typecheck.log`); no path-and-line
  citation in the change.
