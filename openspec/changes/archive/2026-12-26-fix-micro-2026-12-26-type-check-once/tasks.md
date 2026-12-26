# Tasks: fix-micro-2026-12-26-type-check-once

One lane, spec and code (A20, the small class). Private clone on branch
`fix-micro-2026-12-26-type-check-once` at `1e02b29c`; logs under
`~/.tmp-ci/micro-typecheck-logs/`; never commit (the master pins the tip).

## 1. The bundle-only build

- [x] 1.1 `build:bundle` in `web/package.json`.
- [x] 1.2 The recipes `_web-bundle` and `_web-bundle-steps`, `just web
  bundle`, `dev web bundle` and its help.
- [x] 1.3 The four evidence-pair scripts and the viewer-cookie recipe on
  `pnpm exec vite build`, their comments saying why.

## 2. The lane law

- [x] 2.1 The four skills.
- [x] 2.2 A9 in `AGENTS.md`.
- [x] 2.3 `DEVELOPMENT.md`, "The lane caches".

## 3. The proof

- [x] 3.1 The cells green. EVIDENCE: `10-cells-green.log`.
- [x] 3.2 Every mutant of the proposal's table red, the tree restored.
  EVIDENCE: `20-mutants-summary.log`.
- [x] 3.3 A planted type error: `dev web types` red, `dev web bundle` green.
  EVIDENCE: `30-planted-types.log`, `31-planted-bundle.log`.
- [x] 3.4 `pnpm exec vite build`, `build:bundle` and `build` give the same
  files, the notices' time stamp apart. EVIDENCE: `45-bundle-compare.log`.
- [x] 3.5 The four scripts parse, their inner build blocks too. EVIDENCE:
  `43-pair-syntax.log`.

## 4. The gates

- [x] 4.1 `openspec validate fix-micro-2026-12-26-type-check-once --strict`.
  EVIDENCE: `50-validate.log`.
- [x] 4.2 The vocabulary and the typos count. EVIDENCE: `51-vocab.log`,
  `52-typos.log`.
- [x] 4.3 No path-and-line citation and no long dash in a title. EVIDENCE:
  `53-citations.log`.
- [x] 4.4 The skill links, the type check once, `dev lint` once. EVIDENCE:
  `54-skill-links.log`, `55-web-types.log`, `56-lint.log`.
