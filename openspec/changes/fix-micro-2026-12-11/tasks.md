# Tasks: fix-micro-2026-12-11

THE LAWS: the lane's clone `~/.tmp-ci/micro11` on the branch `micro11`,
off the worktree's HEAD `35d3c604`; the worktree READ ONLY (its git
read with `--no-optional-locks`); no server; nothing under bare `/tmp`
(the logs under `~/.tmp-ci/micro11-logs/`); `web/node_modules` is the
worktree's, symlinked: NO install and no recipe that runs one; vitest by
hand with `--maxWorkers=2 --cache=false` (the shared `node_modules/.vite`
stays unwritten); `./devtool` the clone's own build (`just dev-build`).
No design, no delta: an item that turns into a requirement or into
logic STOPS and RETURNS to the master, named (the lane-worker's law).

## 1. The list (A13: one lane, one spec-as-list; the exact texts in the proposal)

- [x] 1.1 PIN-1: `web/tests/auditFixCluster2.spec.ts`: the step-up row
      leaves `STEPS_TO_SECONDARY` (a pointer comment in its place); the
      reader `styleRules` with `commaMembers` and `declarations`; the
      cell re-cut under its own name after the loop.
- [x] 1.2 DOC-2a: `web/STYLEGUIDE.md`'s "A11y floors" gains the
      fine-pointer inset sentence after "…inset on 18px chips);".
- [x] 1.3 DOC-2b: the same file's L8 line gains the pointer-query
      sentence.
- [x] 1.4 DOC-2c: `web/src/styles/base.css`'s `.tor-hit` comment
      credits the component's own inset (the primitives' law, untrue).
- [x] 1.5 DOC-3: `AGENTS.md`'s lane-laws block gains the A11 bullet
      between A10 and A12.
- [x] 1.6 CM-4: `web/src/components/detectors/DetectorsSection.vue`'s
      chip comment, R2's text word for word.
- [x] 1.7 DOC-5a to 5d: the server bullet in `lane-worker`,
      `lane-code-reviewer`, `lane-ui-reviewer` and `lane-spec-reviewer`.
- [x] 1.8 DOC-5e: `lane-master`'s four bullets, (a) to (d); (e) is
      present already (the hand's rule (i)): no edit.
- [x] 1.9 DELTA-2 (the master's ruling of 2026-12-11: a change that
      codifies a law owes a delta):
      `specs/design-system/spec.md`: the floors requirement as a
      MODIFIED block cut by a script from the main spec's own bytes,
      one sentence added (the fine-pointer 24 by 24 clause), one
      scenario appended; lost words 0, the block otherwise verbatim.

## 2. The gates (the lane's, each exit code read; the logs under
`~/.tmp-ci/micro11-logs/`)

- [x] 2.1 THE CLUSTER AUDIT SPEC green: `cd web && pnpm exec vitest run
      tests/auditFixCluster2.spec.ts --maxWorkers=2` (29 of 29).
- [x] 2.2 THE MUTANTS, on `ParamVariantTable.vue`, each restored after:
      M1 a part dropped and M2 the token swapped RED at the cell's own
      messages; M3 the rule under a media RED; a comment grown GREEN.
- [x] 2.3 THE WHOLE UNIT SUITE green: `cd web && pnpm exec vitest run
      --maxWorkers=2` (0 failed).
- [x] 2.4 THE LAW SPECS by file green: `glyphLaw.spec.ts`,
      `designSystemLaw.spec.ts`, `reportTypeFloor.spec.ts`.
- [x] 2.5 `openspec validate fix-micro-2026-12-11 --strict` valid (the
      first round's delta-less change was refused: "Change must have at
      least one delta"; the delta is the master's ruling); the delta's
      two mutants red at the F-unit cell of `filterGroupsEditor.spec.ts`.
- [x] 2.6 `bash scripts/check-vocabulary.sh` OK.
- [x] 2.7 `./devtool typos` at the recorded count 2.
- [x] 2.8 THE ORACLES: every OLD text 0 and every NEW text 1; the
      letters A1 to A19 one bullet each; the hard rules nine; each
      splice proven by a word count, the neighbours read before and
      after.
- [x] 2.9 eslint on the spec file; `bash scripts/token-lint.sh` OK.

## 3. The review and the landing

- [x] 3.1 THE ONE REVIEW (A13: GLM's routine tier): the list and the
      implementation together, by mutation on the oracles (PIN-1's two
      mutants; DELTA-2's two; the greps of items 2 to 5).
- [x] 3.2 THE MASTER LANDS by strict pathspec (the ten files and the
      change's directory), then re-checks the committed tree; the
      validate gate by the master's ruling.
