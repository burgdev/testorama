# Tasks: fix-login-door-next-lost

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `183ff157`); the shared worktree READ-ONLY; logs under
`~/.tmp-ci/login-next-logs/`; `TMPDIR=~/.tmp-ci`; `web/node_modules` is a
symlink to an installed lane's — NEVER an install through it (the web
build by the recipe's own steps with the install left out: design §10's
`build-web-by-hand.sh`); every test through the devtool (`dev test
<Focus> <pkg>` focused; a single vitest spec by hand passes
`--maxWorkers`; `dev build`, `dev check`, `dev web …`), `dev lint` ONCE
at the end; `/usr/lib/go-1.27/bin` first on the PATH (the inherited go
is Debian's 1.18); a server of the lane's own on the private band
9030–9039, never 8670, never 49231, never the journey recipe's 8891,
started in the background with its pid recorded and stopped by the
exe-checked stop. A4: the specs state what a test pins and which mutants
red; the mechanics (setups, legs, holds) are the implementer's — the
seeds under the logs dir are the shortest road, not a ruling. The owner's
ask is in the proposal, verbatim. The design is `design.md` (ten
sections, 288 lines).

## 1. The cure (the handler alone)

- [x] 1.1 `web/src/App.vue`, `onUnauthorized`: the reader's address read
  from `router.options.history.location` through `router.resolve`,
  synchronously; the login check and the `safeNext` ride read from the
  resolved address; the `/` default dropped as today; the push as today;
  the comment states the law (design §3). No await, no timeout, no latch,
  no cached read. — DONE (lane impl): `impl/07-cure.diff` (13 lines
  under `web/src`, the handler alone); App.vue cured sha256 `a7473b4f…`.
- [x] 1.2 `git diff --stat` under `web/src` names `App.vue` alone, and
  its `<template>` and `<style>` blocks are byte-identical (the A18
  proof, with 2.5's pair). — `impl/07b-tasks-1.2-1.3-evidence.log`
  (App.vue alone; template 526 lines and style 721 lines byte-identical
  to HEAD by `cmp`); the pair: `impl/14-a18-pair.log`.
- [x] 1.3 `grep -rn tor:unauthorized web/tests` after the edit: the mute
  is gone (2.3), the listener spec alone remains (design §9). —
  `impl/07b-tasks-1.2-1.3-evidence.log`: `stopImmediatePropagation`
  gone from `web/tests`; the remaining lines are the listener spec
  (`jsDetectorsApi.spec.ts`, mounts no shell), the rewritten comment that
  names the removed mute, and the unit pin's own two dispatches (the
  seed's — P1's sixth leg).

## 2. The pins and the mutants

- [x] 2.1 P1, the unit pin: `web/tests/loginDoorNext.spec.ts`, the six
  legs (design §4) — the real shell, a real router on the real table
  with every chunk held, the real client over a stubbed wire. Green on
  the cure; legs 1–3 red with the cure reverted (the tip's lines
  recorded, or this spec's `01-pin-today-tree.log` cited). — ADOPTED,
  VERIFIED (byte-identical to the seed): RED on the tip
  `impl/01-pin-today-tree.log` (3 failed | 3 passed: legs 1–3 red, the
  landing the login route with `next` undefined / `push` called once on
  the door's own addresses); GREEN on the cure `impl/06-pin-CURED.log`
  (6 passed); typechecked by the recipe's `vue-tsc -b` in every build
  (`impl/02-build-BEFORE.log`, `impl/11-build-AFTER.log`).
- [x] 2.2 P2, the journey pin: `web/tests/journey/loginDoorNext.e2e.ts`,
  the three cells (design §4), on the seeded journey recipe — green;
  red on the tip, three runs (recorded, or this spec's
  `15-journey-TODAY-mute-removed.log` cited). The staged 401s retired by
  name; nothing else fails. — ADOPTED WITH TWO MECHANICS CHANGES,
  VERIFIED (A4; HANDOFF §"silent on"): red on the tip 7 failed × 3
  runs `impl/05-journey-TODAY-mute-removed-run{1,2,3}.log` (cells 1–2
  land on `/login` with `next: null`; cell 3's sentence never renders);
  green on the cure 7 passed × 3 `impl/15-journey-CURED-mute-removed-
  run{1,2,3}.log`. On the lane's own server (port 9061, the recipe's
  steps by hand: `impl/server.sh`, the seed `impl/03-seed-BEFORE.log`);
  the recipe itself refuses the symlinked `web/node_modules` at its
  guard — `impl/17-journey-recipe-refusal.log` (rc 2; no install ran).
- [x] 2.3 P3, the mute removed: `stageTheLoginDoor` in
  `web/tests/journey/error-copy-by-kind.e2e.ts` drops its capture-phase
  listener; its comment tells the new truth (the handler is live; the
  address is the door's own; nothing bounces). The four login-door cells
  green on the recipe — the keepers, order-dependent on the tip (design
  §4): they are not the race's pin. — ADOPTED, VERIFIED (`tracked-
  seeds.patch` applied; `cmp` identical to the seed): red on the tip
  4 of 4 in each `impl/05-…run{1,2,3}.log` (the bounce, then the staged
  loop: `navigated to "…/login"` twice); green on the cure 4 of 4 in each
  `impl/15-…run{1,2,3}.log`, and the WHOLE file on the seeded server
  `impl/16-journey-error-copy-whole-file-CURED-MUTE-REMOVED.log`: 44
  passed (the 28 seed-needing cells included).
- [x] 2.4 The mutants M1–M7 (design §5): each applied to the cure, each
  red at its named pin, each recorded; M4 once on the journey cells as
  well (the wait the browser makes visible). — `impl/08-mutant-M{0..7}-
  *.log`, `impl/08-mutants-summary.log`: M1 legs 1–3, M2 legs 2, 3, 6,
  M3 legs 2, 3, M4 legs 1, 4, 5, M5 leg 5, M6 leg 4, M7 leg 6 — each
  red; App.vue reverted byte for byte after each (sha256 `a7473b4f…`
  recorded per revert). M4 on the journey: `impl/10-journey-M4-mutant.log`
  (2 failed, 5 passed: cells 1–2 red — `waitForURL` 30 s, the
  pass-through poll 8 s), on its own build `impl/09-build-M4.log`.
- [x] 2.5 The A18 pair: the four login-door cells' screenshots on the
  tip (the mute in place) and on the cure (the mute removed),
  byte-identical by `cmp`; recorded. — `impl/14-a18-pair.log` (four of
  four BYTE-IDENTICAL), `impl/04-a18-before-run.log` (the tip's build
  `impl/02-build-BEFORE.log`, the mute in place), `impl/13-a18-after-run.log`
  (the cure's build `impl/11-build-AFTER.log`, the mute removed), the
  files `impl/a18-before/` and `impl/a18-after/`.

## 3. The docs

- [x] 3.1 The handler's comment (1.1) and `stageTheLoginDoor`'s comment
  (2.3): the law where the code keeps it. `CHANGELOG.md` takes the PR
  title's line at the landing (cliff); nothing to edit here. — DONE:
  `impl/07-cure.diff` (the handler's comment) and the applied
  `tracked-seeds.patch` (`stageTheLoginDoor`'s comment; the file sha256
  `a28af6c3…` == the seed's).

## 4. The gates (the lane's; the spec's own are below, done)

- [x] 4.1 The focused unit cell through the recipe's workers
  (`loginDoorNext.spec.ts`); `dev build`; `dev check` NOT run in the
  lane (THE BOX: the whole-package battery is the master's quiet-window
  gate); the web gates every web landing runs (`bash
  scripts/token-lint.sh`, `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); `dev lint` once, at the end. — DONE: the
  focused cell `impl/06-pin-CURED.log`; THE WHOLE WEB UNIT SUITE ONCE
  through `./devtool web test` under `scripts/compile-slot.sh`:
  `impl/18-web-test-whole-suite.log` (token-lint OK, vocab OK over
  3290 files, quarantine OK, `vue-tsc -b`, vitest 331 files / 5,529
  passed / 2 skipped / 0 failed, eslint 0 errors — `DEVTOOL_RC=0`;
  the result lines in `impl/18-web-test-whole-suite.tail.log`); the law
  specs BY FILE `impl/18b-web-gates-by-file.log` (glyphLaw,
  designSystemLaw, reportTypeFloor, loginDoorNext, loginDoor,
  jsDetectorsApi: 158 passed); `dev build` under the slot
  `impl/20-dev-build.log` (rc 0); `dev lint` NOT run — no Go file
  changed (`impl/21-final-state.log`); `./devtool typos`
  `impl/19-typos.log` (OK, 2 at the recorded count, both pre-existing
  in files this change did not touch); the vocabulary gate over the
  lane's files `impl/19-vocab-my-files.log` (0); `openspec validate
  fix-login-door-next-lost --strict`: valid.
- [x] 4.2 The handoff: the files-touched list COMPLETE (the master's
  pathspec); the tip's red lines and the cure's green lines; the seven
  mutants' red lines; the A18 pair; every server stopped by its recorded
  pid (the exe-checked stop). — DONE: `impl/HANDOFF.md` (and the lane's
  final message); `impl/21-final-state.log` (the pathspec, the sha256s,
  the band 9060–9069 free, no server of this clone running); the
  starts/stops in `impl/03-server-start-BEFORE.log`,
  `impl/10-server-start-M4.log`, `impl/12-server-start-AFTER.log` (four
  starts, four stops, each by the recorded pid with cwd and exe read).

## 5. The spec's own gates (this file's author; done; evidence under
`~/.tmp-ci/login-next-logs/`)

- [x] 5.1 The rooted assembler: `python3 build-deltas.py --check --root
  <clone>` rc 0, `TOTAL lost words: 0`, `CHECK OK`
  (`18-gate-deltas-check.log`); an independent `cmp` of the 61 carried
  lines against the main spec's block: byte-identical. (The brief's
  "assembler's check if the lane helper exists": none existed in this
  lane's logs dir — the batch assemblers' shape was re-cut here as
  `build-deltas.py`.)
- [x] 5.2 `openspec validate fix-login-door-next-lost --strict`
  (`gate-validate.log`).
- [x] 5.3 `bash scripts/check-vocabulary.sh` over the files this spec
  wrote — the change folder, the two seeds and the mute removal, staged
  over the tracked tree (`gate-vocab.log`).
- [x] 5.4 `./devtool typos` (`gate-typos.log`).
- [x] 5.5 The reproduction recorded: the unit pin on the tip (3 red, 3
  green: `01-pin-today-tree.log`), under the cure (6 green:
  `03-pin-scratch-cure-B.log`), under the refused shape (3 red:
  `04-pin-refused-shape-A.log`); the mutants (`05-mutants-summary.log`);
  the builds (`06-`, `10-`, `14-`, `20-`); the journey live — the
  login-door cells with the mute (`07-`) and without (`08-`), the deep
  link and the callback landing on the tip and under the cure (`09-`,
  `11-`, `12-`, `15-`), the whole error-copy file under the cure
  (`12-journey-error-copy-whole-file-CURED-MUTE-REMOVED.log`: the 16
  seed-free cells pass, the 28 seed-needing cells fail for the missing
  seed alone); the A18 pair (`19-`, `21-`, `22-a18-pair.log`,
  `a18-before/`, `a18-after/`); the natural rates (`16-`, `17-`, `23-`).
  Every server stopped by its recorded pid (cwd and exe read); the band
  9030–9039 free at the handoff.
