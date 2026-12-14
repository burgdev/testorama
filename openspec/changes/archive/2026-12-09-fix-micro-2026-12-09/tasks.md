# Tasks: fix-micro-2026-12-09

THE LAWS: the devtool only, its compile capped at four workers. The
lane's `web/node_modules` is the worktree's, symlinked: NO install and
no recipe that runs one (`dev web build`, `dev demo rebuild`, `dev check
--tier full`, `dev web journey`, `dev visual`), and no whole gate either
(`dev build`, `dev check`, `dev web test`: their legs are the landing's):
the web lint runs as `./devtool web lint`
(native: `pnpm run lint`, no recipe) and vitest by hand with
`--maxWorkers=2`; `dev typos` is the spelling count gate (run once at
the end: the count stays 2); `dev lint` ONCE at the very end (no Go
file rides: its leg is the landing's); never the whole web suite (the
master's committed-tree check runs it); nothing under bare `/tmp`. An
item that turns to logic STOPS and RETURNS to the master, named.

## 1. The list (A13: one lane, in this order; the exact texts in the proposal)

- [x] 1.1 CFG-1 (M-h): `web/eslint.config.js`'s `.vue` block gains the
      `rules` entry with its comment, `'no-undef': 'off'`; nothing else.
- [x] 1.2 CFG-2: `web/scripts/demo-seed.sh`: the shebang line to line 1,
      the guard's twenty-one lines after it byte for byte.
- [x] 1.3 CIT-1: the delta `specs/web-ui-defects/spec.md` as written (the
      MODIFIED block: the main block with the two spans changed, nothing
      else). No edit to the main spec: the archive carries it.
- [x] 1.4 CIT-2: `DESIGN.md`'s dark `--color-nav-item-text-active` line
      reads `var(--tor-spring-400)`.
- [x] 1.5 DOC-1 (M-f): `DESIGN.md`'s no value passage gains its one
      sentence after "membership is never colour alone."
- [x] 1.6 DOC-2: `web/STYLEGUIDE.md`'s "The grouping levels" gains THE
      FOCUS RETURNS WITH THE WRITE after "(…, F1).", before "THE HOST
      VOCABULARY".
- [x] 1.7 DOC-3: `lane-worker/SKILL.md` gains the symlinked
      `node_modules` bullet.
- [x] 1.8 DOC-4: the same file gains the journeys bullet.
- [x] 1.9 DOC-5: the same file gains the servers bullet;
      `lane-master/SKILL.md` its sweep sentence; `lane-code-reviewer` and
      `lane-ui-reviewer` their port-and-stop bullet.
- [x] 1.10 CM-1 (VT8): the two comments above `TorFilter.vue`'s inline
      rules, both copies.
- [x] 1.11 CM-2 (M-i): `TestRunGroupedList.vue`'s `canNarrow` comment.
- [x] 1.12 MSG-1 (M-e): the P14 title in `testRunsGroupedLevels.spec.ts`
      (the title string alone).
- [x] 1.13 CIT-3 (F-1, ruled in): `DESIGN.md`'s light `--color-bg-overlay`
      reads `#fbfefe` on line 79 and in the table's line 108.
- [x] 1.14 DOC-6 (the master's sixth lesson): `lane-worker/SKILL.md`
      gains the no-lock read bullet after DOC-5's.

## 2. The gates (the lane's, each exit code read, the logs under
`$TMPDIR/<lane>-logs/`)

- [x] 2.1 THE WEB GATE'S LINT LEG (CFG-1's oracle): `./devtool web lint`
      exits 0 with 0 errors (the 102 warnings the tip's own; the tip
      read 1 error and exit 1). The three spec files that import the
      config (`tests/eslint-safe-url-binding.spec.ts`,
      `tests/eslintNoRawFontSize.spec.ts`, `tests/radiusLint.spec.ts`)
      by hand: green (34 at the spec lane's dry run).
- [x] 2.2 THE SEED PIN (CFG-2 reads green through it):
      `./devtool test SeedScratch ./cmd/devtool` ok; `head -1
      web/scripts/demo-seed.sh` is `#!/usr/bin/env bash`; `bash -n`
      clean; `git diff --stat` one line added, one removed.
- [x] 2.3 THE READ GATES: `bash scripts/token-lint.sh` OK; `bash
      scripts/check-vocabulary.sh` OK; `./devtool typos` 2 at the
      recorded 2; the LAW specs by file (`designSystemLaw.spec.ts`,
      `glyphLaw.spec.ts`, `reportTypeFloor.spec.ts`) and the two unit
      files that pin the commented laws (`testRunsGroupedLevels.spec.ts`,
      `torFilter.spec.ts`), by hand at two workers; eslint on the three
      changed source files (`TorFilter.vue`, `TestRunGroupedList.vue`,
      `testRunsGroupedLevels.spec.ts`): no finding.
- [x] 2.4 THE ORACLES: each item's grep in the proposal, OLD 0 and NEW
      present, in the lane's record; CIT-1's three symbols found at
      their files.
- [x] 2.5 `openspec validate fix-micro-2026-12-09 --strict` valid;
      CIT-1's block against the main block by a word-level diff: the
      three citations differ by their numbers alone, the tokens `to`
      and `:287` are lost, and nothing is gained.

## 3. The review and the landing

- [x] 3.1 THE ONE REVIEW (A13: GLM's routine tier): the list and the
      implementation together, by mutation on the oracles (CFG-1 with
      the rule back on: 1 error, exit 1; CFG-2 with the shebang back
      below the guard: `head -1` names the guard; each grep oracle with
      its old text restored; CIT-1's symbols renamed in a scratch); the
      held and found items read as NOT implemented; its record
      `_work/briefs/review-fix-micro-2026-12-09.round1.md`.
- [x] 3.2 THE MASTER LANDS by strict pathspec (the eleven edited files
      and the change's directory), then re-checks the committed tree:
      `just check web`, the token lint, the LAW specs by file, the seed
      pin, `dev lint`; CIT-1's block carried into
      `openspec/specs/web-ui-defects/spec.md` at the archive (simulated
      first: one requirement modified, no word lost beyond the
      four stale numbers and the joining `to`).

NOT TASKS: H-1 to H-5 (held), F-2 (found on the way: not a mechanical
re-citation, ruled at the spec review) and F-3 (held for a reading). A
ruling in adds its task line here in the master's words before the lane
opens (F-1 and DOC-6: tasks 1.13 and 1.14).
