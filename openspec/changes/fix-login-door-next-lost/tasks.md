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
sections, 277 lines).

## 1. The cure (the handler alone)

- [ ] 1.1 `web/src/App.vue`, `onUnauthorized`: the reader's address read
  from `router.options.history.location` through `router.resolve`,
  synchronously; the login check and the `safeNext` ride read from the
  resolved address; the `/` default dropped as today; the push as today;
  the comment states the law (design §3). No await, no timeout, no latch,
  no cached read.
- [ ] 1.2 `git diff --stat` under `web/src` names `App.vue` alone, and
  its `<template>` and `<style>` blocks are byte-identical (the A18
  proof, with 2.5's pair).
- [ ] 1.3 `grep -rn tor:unauthorized web/tests` after the edit: the mute
  is gone (2.3), the listener spec alone remains (design §9).

## 2. The pins and the mutants

- [ ] 2.1 P1, the unit pin: `web/tests/loginDoorNext.spec.ts`, the six
  legs (design §4) — the real shell, a real router on the real table
  with every chunk held, the real client over a stubbed wire. Green on
  the cure; legs 1–3 red with the cure reverted (the tip's lines
  recorded, or this spec's `01-pin-today-tree.log` cited).
- [ ] 2.2 P2, the journey pin: `web/tests/journey/loginDoorNext.e2e.ts`,
  the three cells (design §4), on the seeded journey recipe — green;
  red on the tip, three runs (recorded, or this spec's
  `15-journey-TODAY-mute-removed.log` cited). The staged 401s retired by
  name; nothing else fails.
- [ ] 2.3 P3, the mute removed: `stageTheLoginDoor` in
  `web/tests/journey/error-copy-by-kind.e2e.ts` drops its capture-phase
  listener; its comment tells the new truth (the handler is live; the
  address is the door's own; nothing bounces). The four login-door cells
  green on the recipe — the keepers, order-dependent on the tip (design
  §4): they are not the race's pin.
- [ ] 2.4 The mutants M1–M7 (design §5): each applied to the cure, each
  red at its named pin, each recorded; M4 once on the journey cells as
  well (the wait the browser makes visible).
- [ ] 2.5 The A18 pair: the four login-door cells' screenshots on the
  tip (the mute in place) and on the cure (the mute removed),
  byte-identical by `cmp`; recorded.

## 3. The docs

- [ ] 3.1 The handler's comment (1.1) and `stageTheLoginDoor`'s comment
  (2.3): the law where the code keeps it. `CHANGELOG.md` takes the PR
  title's line at the landing (cliff); nothing to edit here.

## 4. The gates (the lane's; the spec's own are below, done)

- [ ] 4.1 The focused unit cell through the recipe's workers
  (`loginDoorNext.spec.ts`); `dev build`; `dev check` NOT run in the
  lane (THE BOX: the whole-package battery is the master's quiet-window
  gate); the web gates every web landing runs (`bash
  scripts/token-lint.sh`, `glyphLaw.spec.ts`, `designSystemLaw.spec.ts`,
  `reportTypeFloor.spec.ts`); `dev lint` once, at the end.
- [ ] 4.2 The handoff: the files-touched list COMPLETE (the master's
  pathspec); the tip's red lines and the cure's green lines; the seven
  mutants' red lines; the A18 pair; every server stopped by its recorded
  pid (the exe-checked stop).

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
