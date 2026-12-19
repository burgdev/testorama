# Tasks: fix-docs-copy-button-floor

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `9c0f69d3`); the worktree READ-ONLY (a git read of it passes
`--no-optional-locks`); logs under `~/.tmp-ci/docs-copy-logs/` (the
spec's own are there already: the lane's go under `impl/`);
`TMPDIR=~/.tmp-ci`; the docs site's OWN install under `docs-site/` by the
recipe (`_docs-install` installs it privately; never an install through
the symlinked `web/node_modules` — the pin only READS Playwright from
`web/`); every docs build through `./devtool docs build` (under the
compile slot; the recipe takes the docs-build lock itself); `dev lint`
ONCE, at the very end; THE BOX's caps. The engine: Chromium build 1259
is installed on this machine and the plain browser start works (round 1);
no explicit path is needed. A4: the specs state what a pin pins and
which mutants red; the mechanics are the implementer's. The design is
`design.md` (nine sections, under 400 lines). PIXELS MOVE in one state
(design §2.3: the theme's buttons hovered, a sibling 8.8 px to the
left): a UI review is owed, with the pair of design §6; at rest nothing
moves. Schema: none; `web/` untouched (an empty diff under `web/src`).
The zone map is design §7; the shared files (`justfile`, `cmd/devtool`,
`.github/workflows/docs.yml`, `scripts/check-vocabulary.sh`,
`DEVELOPMENT.md`) are append-only hunks the master sequences.

## 1. The cure — two stylesheets (design §2)

- [x] 1.1 `docs-site/src/pages/index.module.css`: the `.proofCopy` coarse
  block of design §2.1 verbatim (`position: relative`; the `::before`
  band `inset: calc(50% - 22px) 0`), its comment carrying the law in two
  lines (the house `.tor-hit` technique: the control's own width, 44
  tall, the box unchanged). Nothing else in the rule changes: no
  `min-height`, no width line, the hover and focus rules untouched.
  Evidence: the hunk in `git diff -- docs-site/src/pages/index.module.css` (12 insertions, the design's §2.1 block verbatim); the compiled rule in the final stylesheet (`impl/10-final-build.log`).
- [x] 1.2 `docs-site/src/css/custom.css`: the new block of design §2.2
  verbatim after the no-pan law (the square band on `.theme-code-block
  button.clean-btn`; the sibling's `margin-left: max(0.55rem,
  calc(45.4px - 2px - 2.1625rem))`), its comment carrying the law and
  the measurement in three lines (the larger of the theme's scale and
  the floor's). Nothing else: no swizzle, no `min-width`, `min-height` or
  `justify-content`, no breakpoint, no motion rule.

  Evidence: the hunk in `git diff -- docs-site/src/css/custom.css` (21 insertions, the design's §2.2 block verbatim); both files' hashes as cured in `impl/00-cured-css.sha256`.
## 2. The pin — `scripts/docs-hit-check.mjs` (design §3)

- [x] 2.1 The judgement, per rendered button: the four sweeps from the
  centre (the first miss 22 px or farther on every side — the reach is
  read to the first miss, never to the last hit: design §3.1a), the eight
  points of the centred 44 square, the eight taps' targets through a
  capture-phase listener (the witness; the listener stops each event
  there, so no copy, wrap or expand action fires); the fine leg (the same
  boxes, `::before` `none`); a button in a hidden tab item counted, not
  judged, named in the summary; a button in a scrolling ancestor centred
  in it first; a page of the set with no rendered button of its selector
  exits 2 (no vacuous pass).
  Evidence: `impl/g1-hit-check.log`, `impl/g1.json`; the first light on main's build `impl/03-first-light-on-main.log` (71 buttons, 0 whole, 637 reds); the reach is read to the first miss (a 44.0 band reads 21.5 as its last hit).
- [x] 2.2 The contexts: `hasTouch: true` makes the coarse tier (`isMobile`
  at 390 alone), the tier and the root font size READ in each context
  (`matchMedia('(pointer: coarse)')`, the computed root) and a false tier
  or root exit 2; light, reduced motion, device scale 2, the viewport
  390 × 844 and 1440 × 844; Playwright from `web/node_modules` (the
  `docs-mobile-check.mjs` pattern), a missing install printing the remedy
  and exiting 2.
  Evidence: every row of `impl/g1.json` carries `env.coarse` and `env.rootFontSize` (16px; 14px in the second pass).
- [x] 2.3 The set: `/` (`[class*="proofCopy"]`), `/quick-start/` and one
  API operation page (`.theme-code-block button.clean-btn`; the first
  route under `/api/` in byte order (the listing sorted) that is neither
  a dated version directory nor an entry page); the flags `--pages`,
  `--widths`, `--base <url>`, `--json <file>` (the manifest of design
  §3.4), `--quiet`.
  Evidence: the first `/api/` route in byte order is `/api/abort-a-tus-upload/` (`impl/03-first-light-on-main.json`; the dated `2026-11-09` and the entry `testorama-api` excluded).
- [x] 2.4 The server: without `--base` the built tree on a free LOOPBACK
  port under the site's base URL, closed on every exit path (pid
  recorded; `ss -ltnp` after the run shows nothing from it); no build, or
  one older than `docs-site/src` or `docusaurus.config.ts`, exits 2
  naming `just docs build`.
  Evidence: each run's log prints its server's pid (`docs-hit-check: serving … (pid N)`); the stale build refused with exit 2 in `impl/00-first-light-on-main-build.log`; `ss -ltnp` after the runs shows nothing from the pin.
- [x] 2.5 The second coarse pass (design §3.4): the two code-block pages
  at 390 with the root font size at 14 px — a second browser started
  with `--blink-settings=defaultFontSize=14` (Blink's own setting; a
  style tag `html { font-size: 14px }` only if a start argument cannot be
  passed), its root read in the context and its rows marked `root 14px`
  in the manifest and the red lines.
  Evidence: the 14 px rows alone in `impl/g1b.json` and `impl/g1b-final.json` (2 loads, 11 buttons, every first miss 22 or farther, the root read 14px); the second browser started with `--blink-settings=defaultFontSize=14`.
- [x] 2.6 The verdict (design §3.6): exit 0; exit 1 with one line per
  red and a summary; exit 2 for a harness fault; every load judged.

  Evidence: the red lines and the summary in `impl/03-first-light-on-main.log` (exit 1); the OK line in `impl/g1-hit-check.log` (exit 0); exit 2 in `impl/00-first-light-on-main-build.log`.
## 3. The wiring (design §4)

- [x] 3.1 `justfile`: the `docs` dispatcher's `hit-check` case and its
  usage line; `_docs-hit-check *rest` beside `_docs-mobile-check`.
  Evidence: the justfile's hunks (the dispatcher's `hit-check` case and usage line, `_docs-hit-check` beside `_docs-mobile-check`).
- [x] 3.2 `cmd/devtool/delegates.go`: `docsActions` gains `hit-check`,
  the usage line names it; `delegates_test.go`'s `TestDocsActions` lists
  it among the wants.
  Evidence: `cmd/devtool/delegates.go` and `delegates_test.go`'s hunks; `TestDocsActions` ok in `impl/g3-registration.log`.
- [x] 3.3 `.github/workflows/docs.yml`, the `docs` job: the one step of
  design §4.3 (its three-line comment naming the change, as the mobile
  check's step has) after "Check the built docs at phone widths (no page
  pans)", before the stale-artifact step; nothing else in the file beyond
  the two install steps' names, which then serve both checks.
  Evidence: the workflow's diff in `impl/g4-actionlint.log` (the two install steps' names, the step with its comment after the mobile check); F1's grep `the docs checks'` = 2.
- [x] 3.4 `scripts/check-vocabulary.sh`: the pin's allowlist entry (the
  Playwright class, its path, the browser-start call's text, the
  reason), appended after `scripts/docs-mobile-check.mjs`'s entry.
  Evidence: the entry in `scripts/check-vocabulary.sh` after the mobile check's.
- [x] 3.5 The docs: `docs-site/README.md`'s "The hit-area check" section;
  `DEVELOPMENT.md`'s one sentence in the docs-deploy paragraph, after
  the mobile check's.

  Evidence: `docs-site/README.md`'s section 'The hit-area check'; `DEVELOPMENT.md`'s sentence after the mobile check's.
## 4. The pins and the mutants (design §5; the logs under `impl/`)

- [x] 4.1 G1 — `./devtool docs build` then `just docs hit-check` on the
  cured build: exit 0; the landing's three at 53×44, every code block
  button 44×44 at 390 and 1440 under a coarse pointer; the fine leg: no
  band, the same boxes (`impl/g1-hit-check.log`, `impl/g1.json`).
  Evidence: `impl/g1-hit-check.log`, `impl/g1.json`, `impl/g1-summary.log` (exit 0; 71 buttons; every first miss 22 or farther; squares whole; taps 24/24, 96/96, 8/8, 24/24, 72/72, 16/16; boxes 53×32, 34×34, 33×34, 33×33); the same on the final build in `impl/g1-final-hit-check.log`.
- [x] 4.2 G1b — the second pass green: every first miss 22 or farther on
  both code-block pages at the 14 px root (the centres 45.4 apart, the
  earlier sibling whole); the root read 14px in the manifest
  (`impl/g1b.json`).
  Evidence: `impl/g1b.json`, `impl/g1b-final.json` (2 loads, 11 buttons, 0 reds, root read 14px; the centres 45.4 apart by the margin's floor leg).
- [x] 4.3 G2 — nothing moves at rest and nothing reflows: the lane's REST
  captures (task 5.1) sha256-equal to this spec's `pair/before/` (the
  band at 390 within design §2.3's rounding, the difference by
  declaration re-read); the manifest's document heights equal design
  §2.3's at those viewports, or a difference attributed, by name, to a
  landing (`impl/g2-rest-identity.log`).
  Evidence: `impl/13-pair-pixdiff.log`, `impl/14-pair-identity.log` — 16 of 24 captures sha256-equal; the band at 390 differs in 345 (light) and 341 (dark) pixels by at most 19 and 31 of 255; no button's box changed; the manifest's document heights equal design §2.3's (`impl/g1-summary.log`: 5128/4149, 5888/3958, 2696/1324).
- [x] 4.4 M1 — the `.proofCopy` coarse block removed, rebuilt: the pin
  reds on `/` at 390 and 1440 coarse (hit 53×32), `/quick-start/` and
  the API page green, the fine leg green; the restore sha256-equal to
  the cured file (`impl/m1-mutant.log`).
  Evidence: `impl/m1-mutant.log`, `impl/m1-reds.log` — 6 reds under the floor, all on `/` (hit 53×32), 36 square points, the other pages and the fine leg green; the taps still pass on the bare box (touch adjustment): the sweep judges; the restore `OK`.
- [x] 4.5 M2 — the `custom.css` block removed, rebuilt: the pin reds on
  `/quick-start/` (lone and paired Copy buttons) and on the API page at
  both widths, `/` green; the restore sha256-equal (`impl/m2-mutant.log`).
  Evidence: `impl/m2-mutant.log`, `impl/m2-reds.log` — every code-block button red at both widths and at the 14 px root, `/` green; the restore `OK`.
- [x] 4.6 M3 — only the margin removed, rebuilt: the earlier sibling's
  square eaten at the default root on `/quick-start/` (each WordWrap
  button's right first miss about 14) and on the API page (the Copy
  button's); `/` green; the restore sha256-equal (`impl/m3-mutant.log`).
  Evidence: `impl/m3-mutant.log`, `impl/m3-reds.log` — each WordWrap's right first miss 14 (hit 36×44) at the default root, 6 at 390 and 3 at 1440; the API Copy's 13 at 1440; `/` green; the restore `OK`.
- [x] 4.7 M4 — both blocks under `(max-width: 640px)`, rebuilt: red at
  1440 coarse (no floor on the touch plane) and at 390 fine (a band
  where the law says none); the restore sha256-equal (`impl/m4-mutant.log`).
  Evidence: `impl/m4-mutant.log`, `impl/m4-reds.log` — red at 1440 coarse (53×32, 33×33) and at 390 fine (a band on every button), green at 390 coarse; the restore `OK`.
- [x] 4.8 M5 — the margin's floor leg removed (`0.55rem` alone), rebuilt:
  red at the 14 px root on `/quick-start/` (each WordWrap's right first
  miss about 17), green at the default root and on the API page's pin
  rows (its pair renders at 1440 only, judged at the default root; the
  Copy's smaller-root first miss, about 16, is design §1's measurement —
  a cell the pin never runs); the restore sha256-equal
  (`impl/m5-mutant.log`).
  Evidence: `impl/m5-mutant.log`, `impl/m5-reds.log` — green at the default root; at the 14 px root on `/quick-start/` each WordWrap's right first miss 17 (hit 39×44), 4 red; the API page's pin rows green; the restore `OK`.
- [x] 4.9 G3 — `./devtool test TestDocsActions ./cmd/devtool` green with
  `hit-check` among the wants; `just docs` alone prints the usage naming
  it; `./devtool docs hit-check --dry-run` names the recipe
  (`impl/g3-registration.log`).
  Evidence: `impl/g3-registration.log`. NOTE for the master: `just docs` alone does not print a usage — the dispatcher's default case is SERVE (the devtool's own comment says so, and one such call of mine started the dev server until the call timed out; nothing tracked changed); the usage line was read through an unknown action, `just docs no-such-action`, which prints it naming `hit-check`.
- [x] 4.10 G4 — `actionlint -shellcheck='' -pyflakes=''` green on
  `.github/workflows/docs.yml`; the step read: after the mobile check,
  before the upload (`impl/g4-actionlint.log`).
  Evidence: `impl/g4-actionlint.log` (actionlint rc 0; the step order … mobile check, hit check, stale-artifact …).
- [x] 4.11 G5 — `bash scripts/check-vocabulary.sh` green with the entry
  and red without it (`impl/g5-vocab-with-entry.log`,
  `impl/g5-vocab-without-entry.log`); `./devtool typos` at the recorded
  count (`impl/typos.log`).

  Evidence: `impl/g5-vocab-with-entry.log` (green), `impl/g5-vocab-without-entry.log` and `impl/g5-vocab-untracked-proof.log` (red, naming the pin's two browser-start lines) — the pin is untracked until the master's commit and the gate reads tracked files only, so the red leg stages it in a TEMPORARY index (`GIT_INDEX_FILE`), the clone's own index untouched; `impl/typos.log` (2, the recorded count).
## 5. The evidence pair (A18; design §6)

- [x] 5.1 AFTER, on the lane's cured build: the same 24 names as this
  spec's `pair/before/` (the band, the first rendered handbook code
  block, the API page's block × 390 and 1440 × light and dark × at rest
  and hovered) under `impl/after/`, and their annotated twins (the box
  solid, the swept hit area dashed with its size, the centred 44 square
  dotted) under `impl/after-annotated/`, drawn from the pin's `--json`;
  the recipe of design §6 (device scale 2, the viewports it names,
  `hasTouch`, the colour scheme, reduced motion, localStorage empty,
  integer scroll offsets, the pointer moved onto the block after
  its last scroll for the hover state, the manifest recording opacity
  0.4 then). This spec's `shots.mjs` and `measure.mjs` under
  `~/.tmp-ci/docs-copy-logs/` are the model. Read: at rest equal to
  `pair/before/` everywhere but the band at 390's rounding; hovered, one
  button-wide region differs (the sibling 8.8 px to the left). The pair
  and both manifests go to the UI review.

  Evidence: `impl/pair/before/` — main's build in the scratch clone `~/.tmp-ci/docs-copy-before` at `9c0f69d3`, served on a loopback port of its own (`impl/02-before-serve.url`, stopped at the end); `impl/pair/after/` — the lane's final build; `impl/pair/annotated/` — the 48 twins (`-before`, `-after`: the box solid, the swept hit area dashed with its size, the centred 44 square dotted); `impl/pair/manifest-before.json`, `impl/pair/manifest-after.json`; `impl/11-pair-before.log`, `impl/12-pair-after.log`; the read in `impl/13-pair-pixdiff.log`, `impl/14-pair-identity.log`. The spec's own `pair/before/` and this pass's are sha256-equal capture for capture.
## 6. The gates (the lane's)

- [x] 6.1 `./devtool docs build` green (`impl/docs-build.log`: the
  strict build, `check-explorer-assets: OK`); `./devtool test
  TestDocsActions ./cmd/devtool` (`impl/g3-focused.log`); `dev lint` once,
  at the end (`impl/lint.log`).
  Evidence: `impl/07-after-build.log` and `impl/10-final-build.log` (both green, `check-explorer-assets: OK`); the test's tail in `impl/g3-registration.log`; `dev lint` once, at the end: `impl/lint.log` (exit 0, 0 issues).
- [x] 6.2 The handoff: the files-touched list COMPLETE (design §7's
  table: `docs-site/src/pages/index.module.css`, `docs-site/src/css/custom.css`,
  `scripts/docs-hit-check.mjs`, `justfile`, `cmd/devtool/delegates.go`,
  `cmd/devtool/delegates_test.go`, `.github/workflows/docs.yml`,
  `scripts/check-vocabulary.sh`, `docs-site/README.md`, `DEVELOPMENT.md`,
  this `tasks.md`, and the change dir's two deltas — `specs/docs/spec.md`,
  `specs/ci-release/spec.md` — for the master's archive step), the
  gates' green lines, the mutants' red lines, the A18 proof (`git diff
  --stat -- web/` empty), the shared files named with their seams, and
  `ss -ltnp` showing no server left from the pin.

  Evidence: the handoff report carries the list, the gates' lines, the mutants' reds, the A18 proof (`git diff --stat -- web/` empty) and the server check.
## 7. The spec's own gates (this file's author; evidence under `~/.tmp-ci/docs-copy-logs/`)

- [x] 7.1 The diagnosis by measurement, before the cure was written: the
  boxes and hit areas of every Copy button on the landing, a handbook
  page and an API page, at 390 and 1440, fine and coarse, light and dark
  (`10-measure-before.json`); the pointer probe that decides the tier
  (`05-pointer-probe.log`); the buttons identified and the selector's
  reach over the site's page kinds (`11-probe2.log`, `12-probe3-api-page.log`);
  the live site's stylesheet sha256-equal to the clone's, with no
  pointer query (`live-styles.css`); the tap adjustment (`11-probe2.log`,
  `80-probe2-engine1259.log`); the cure previewed with the exact rules,
  the width sweep, the neighbours' clearance and the rejected routes
  (`25-preview-final.*`, `26-sweep-final.*`, `23-neighbours-final.log`,
  `20-preview-cure.log`, `32-ab-band-which-declaration.log`,
  `33-ab-rejected-cures.log`); the before pair captured with its
  annotated twins and the pixel differences located (`pair/`,
  `30-shots.log`, `31-pair-pixdiff.log`).
- [x] 7.2 The rooted assembler: `python3 build-deltas.py --check --root
  <clone>` rc 0, `TOTAL lost words: 0` (two MODIFIED requirements —
  `docs` and `ci-release` — three pure insertion spans; both deltas
  WRITTEN by the same derivation — `40-gate-deltas-write.log`,
  `41-gate-deltas-check.log`).
- [x] 7.3 `openspec validate fix-docs-copy-button-floor --strict`
  (`51-gate-validate.log`).
- [x] 7.4 `bash scripts/check-vocabulary.sh` over the tracked tree
  (`52-gate-vocab.log`) and the banned word's grep over this change's
  untracked files (`53-gate-vocab-untracked.log`): 0 hits.
- [x] 7.5 `./devtool typos` (`54-gate-typos.log`): at the recorded count.
- [x] 7.6 The design 400 lines or fewer (`55-gate-design-lines.log`);
  no line-number citation in the change dir (`57-gate-citations.log`);
  `actionlint` on the workflow sketch of design §4.3
  (`56-gate-actionlint-sketch.log`).
- [x] 7.7 Round 1 (fix-first) cured in this pass, the record's texts
  applied: D2 by the master's ruling — the margin's floor leg, the
  second coarse pass (G1b, M5), the letter's clause, proof and fourth
  scenario — with the cure re-measured at 12, 14 and 16 px roots on the
  pin's engine (`70-engine-smoke.log`, `71-`–`78-root-*.log|json`);
  D1 the sorted listing (design §3.4, task 2.3); D3 the viewport heights and
  the API height's reading conditions (design §2.3, §3.3, §6; tasks 2.2,
  4.3); D4 the proof sentence covering the siblings (the letter's proof
  and its never-deploys scenario); D5 the `ci-release` sentence
  naming both checks
  (the second delta, design §9, tasks 6.2 and 7.2); F1 the two install
  steps' names (design §4.3, task 3.3). The record's greps, each at its
  wanted count — the commands and their outputs in
  `90-round2-greps.log`.
