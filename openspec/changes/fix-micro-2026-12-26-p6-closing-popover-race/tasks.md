# Tasks: fix-micro-2026-12-26-p6-closing-popover-race

One lane, spec and code (A20, the small class). Private clone on branch
`fix-micro-2026-12-26-p6-closing-popover-race` at `4d5902d5`; logs under
`~/.tmp-ci/micro-p6-logs/`; never commit (the master pins the tip). The web
app is built by the recipe's steps with no install (`web/node_modules` is a
link).

## The files (one outside `openspec/`)

`web/tests/journey/ds-defects-floors.e2e.ts`, the cell P6 only.

## 1. The cure

- [x] 1.1 The wait for `.tor-pop` to be gone after the Custom patterns section
  closes, before the status chips are measured.
- [x] 1.2 The same wait in place of the 250 ms sleep before the group rows'
  toggles.

## 2. The proof

- [x] 2.1 P6 green on a fresh world and then on the kept world, three times
  over: 6 of 6. EVIDENCE: `20-p6-fresh-1.log` to `20-p6-kept-3.log`.
- [x] 2.2 The forcing variant, each on a fresh world. EVIDENCE:
  `30-forced-both.log` (green), `30-forced-no-hunk1.log` (red: the status chips
  [2] to [5]), `30-forced-no-hunk2.log` (red: the group row, 0x0),
  `30-forced-neither.log` (red: both readings, the pick and the x). The variant
  files stood in the journey folder for their runs only.
- [x] 2.3 The whole file on a fresh world: 14 passed. EVIDENCE:
  `40-file-fresh.log`. The file's two later 250 ms sleeps are not touched.

## 3. The gates

- [ ] 3.1 `openspec validate fix-micro-2026-12-26-p6-closing-popover-race
  --strict`: NOT green. It reports one error, "Change must have at least one
  delta", and this change has none by ruling (`proposal.md`, "The
  requirement"). The master's to rule. EVIDENCE: `50-validate.log`.
- [x] 3.2 The vocabulary. EVIDENCE: `51-vocab.log`.
- [x] 3.3 The typos count. EVIDENCE: `52-typos.log`.
- [x] 3.4 ESLint on the touched file. EVIDENCE: `53-eslint.log`.
- [x] 3.5 No path-and-line citation in the change's files. EVIDENCE:
  `54-citations.log`.
