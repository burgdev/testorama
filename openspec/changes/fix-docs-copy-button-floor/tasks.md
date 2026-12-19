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

- [ ] 1.1 `docs-site/src/pages/index.module.css`: the `.proofCopy` coarse
  block of design §2.1 verbatim (`position: relative`; the `::before`
  band `inset: calc(50% - 22px) 0`), its comment carrying the law in two
  lines (the house `.tor-hit` technique: the control's own width, 44
  tall, the box unchanged). Nothing else in the rule changes: no
  `min-height`, no width line, the hover and focus rules untouched.
- [ ] 1.2 `docs-site/src/css/custom.css`: the new block of design §2.2
  verbatim after the no-pan law (the square band on `.theme-code-block
  button.clean-btn`; the sibling's `margin-left: max(0.55rem,
  calc(45.4px - 2px - 2.1625rem))`), its comment carrying the law and
  the measurement in three lines (the larger of the theme's scale and
  the floor's). Nothing else: no swizzle, no `min-width`, `min-height` or
  `justify-content`, no breakpoint, no motion rule.

## 2. The pin — `scripts/docs-hit-check.mjs` (design §3)

- [ ] 2.1 The judgement, per rendered button: the four sweeps from the
  centre (the first miss 22 px or farther on every side — the reach is
  read to the first miss, never to the last hit: design §3.1a), the eight
  points of the centred 44 square, the eight taps' targets through a
  capture-phase listener (the witness; the listener stops each event
  there, so no copy, wrap or expand action fires); the fine leg (the same
  boxes, `::before` `none`); a button in a hidden tab item counted, not
  judged, named in the summary; a button in a scrolling ancestor centred
  in it first; a page of the set with no rendered button of its selector
  exits 2 (no vacuous pass).
- [ ] 2.2 The contexts: `hasTouch: true` makes the coarse tier (`isMobile`
  at 390 alone), the tier and the root font size READ in each context
  (`matchMedia('(pointer: coarse)')`, the computed root) and a false tier
  or root exit 2; light, reduced motion, device scale 2, the viewport
  390 × 844 and 1440 × 844; Playwright from `web/node_modules` (the
  `docs-mobile-check.mjs` pattern), a missing install printing the remedy
  and exiting 2.
- [ ] 2.3 The set: `/` (`[class*="proofCopy"]`), `/quick-start/` and one
  API operation page (`.theme-code-block button.clean-btn`; the first
  route under `/api/` in byte order (the listing sorted) that is neither
  a dated version directory nor an entry page); the flags `--pages`,
  `--widths`, `--base <url>`, `--json <file>` (the manifest of design
  §3.4), `--quiet`.
- [ ] 2.4 The server: without `--base` the built tree on a free LOOPBACK
  port under the site's base URL, closed on every exit path (pid
  recorded; `ss -ltnp` after the run shows nothing from it); no build, or
  one older than `docs-site/src` or `docusaurus.config.ts`, exits 2
  naming `just docs build`.
- [ ] 2.5 The second coarse pass (design §3.4): the two code-block pages
  at 390 with the root font size at 14 px — a second browser started
  with `--blink-settings=defaultFontSize=14` (Blink's own setting; a
  style tag `html { font-size: 14px }` only if a start argument cannot be
  passed), its root read in the context and its rows marked `root 14px`
  in the manifest and the red lines.
- [ ] 2.6 The verdict (design §3.6): exit 0; exit 1 with one line per
  red and a summary; exit 2 for a harness fault; every load judged.

## 3. The wiring (design §4)

- [ ] 3.1 `justfile`: the `docs` dispatcher's `hit-check` case and its
  usage line; `_docs-hit-check *rest` beside `_docs-mobile-check`.
- [ ] 3.2 `cmd/devtool/delegates.go`: `docsActions` gains `hit-check`,
  the usage line names it; `delegates_test.go`'s `TestDocsActions` lists
  it among the wants.
- [ ] 3.3 `.github/workflows/docs.yml`, the `docs` job: the one step of
  design §4.3 (its three-line comment naming the change, as the mobile
  check's step has) after "Check the built docs at phone widths (no page
  pans)", before the stale-artifact step; nothing else in the file beyond
  the two install steps' names, which then serve both checks.
- [ ] 3.4 `scripts/check-vocabulary.sh`: the pin's allowlist entry (the
  Playwright class, its path, the browser-start call's text, the
  reason), appended after `scripts/docs-mobile-check.mjs`'s entry.
- [ ] 3.5 The docs: `docs-site/README.md`'s "The hit-area check" section;
  `DEVELOPMENT.md`'s one sentence in the docs-deploy paragraph, after
  the mobile check's.

## 4. The pins and the mutants (design §5; the logs under `impl/`)

- [ ] 4.1 G1 — `./devtool docs build` then `just docs hit-check` on the
  cured build: exit 0; the landing's three at 53×44, every code block
  button 44×44 at 390 and 1440 under a coarse pointer; the fine leg: no
  band, the same boxes (`impl/g1-hit-check.log`, `impl/g1.json`).
- [ ] 4.2 G1b — the second pass green: every first miss 22 or farther on
  both code-block pages at the 14 px root (the centres 45.4 apart, the
  earlier sibling whole); the root read 14px in the manifest
  (`impl/g1b.json`).
- [ ] 4.3 G2 — nothing moves at rest and nothing reflows: the lane's REST
  captures (task 5.1) sha256-equal to this spec's `pair/before/` (the
  band at 390 within design §2.3's rounding, the difference by
  declaration re-read); the manifest's document heights equal design
  §2.3's at those viewports, or a difference attributed, by name, to a
  landing (`impl/g2-rest-identity.log`).
- [ ] 4.4 M1 — the `.proofCopy` coarse block removed, rebuilt: the pin
  reds on `/` at 390 and 1440 coarse (hit 53×32), `/quick-start/` and
  the API page green, the fine leg green; the restore sha256-equal to
  the cured file (`impl/m1-mutant.log`).
- [ ] 4.5 M2 — the `custom.css` block removed, rebuilt: the pin reds on
  `/quick-start/` (lone and paired Copy buttons) and on the API page at
  both widths, `/` green; the restore sha256-equal (`impl/m2-mutant.log`).
- [ ] 4.6 M3 — only the margin removed, rebuilt: the earlier sibling's
  square eaten at the default root on `/quick-start/` (each WordWrap
  button's right first miss about 14) and on the API page (the Copy
  button's); `/` green; the restore sha256-equal (`impl/m3-mutant.log`).
- [ ] 4.7 M4 — both blocks under `(max-width: 640px)`, rebuilt: red at
  1440 coarse (no floor on the touch plane) and at 390 fine (a band
  where the law says none); the restore sha256-equal (`impl/m4-mutant.log`).
- [ ] 4.8 M5 — the margin's floor leg removed (`0.55rem` alone), rebuilt:
  red at the 14 px root on `/quick-start/` (each WordWrap's right first
  miss about 17), green at the default root and on the API page's pin
  rows (its pair renders at 1440 only, judged at the default root; the
  Copy's smaller-root first miss, about 16, is design §1's measurement —
  a cell the pin never runs); the restore sha256-equal
  (`impl/m5-mutant.log`).
- [ ] 4.9 G3 — `./devtool test TestDocsActions ./cmd/devtool` green with
  `hit-check` among the wants; `just docs` alone prints the usage naming
  it; `./devtool docs hit-check --dry-run` names the recipe
  (`impl/g3-registration.log`).
- [ ] 4.10 G4 — `actionlint -shellcheck='' -pyflakes=''` green on
  `.github/workflows/docs.yml`; the step read: after the mobile check,
  before the upload (`impl/g4-actionlint.log`).
- [ ] 4.11 G5 — `bash scripts/check-vocabulary.sh` green with the entry
  and red without it (`impl/g5-vocab-with-entry.log`,
  `impl/g5-vocab-without-entry.log`); `./devtool typos` at the recorded
  count (`impl/typos.log`).

## 5. The evidence pair (A18; design §6)

- [ ] 5.1 AFTER, on the lane's cured build: the same 24 names as this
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

## 6. The gates (the lane's)

- [ ] 6.1 `./devtool docs build` green (`impl/docs-build.log`: the
  strict build, `check-explorer-assets: OK`); `./devtool test
  TestDocsActions ./cmd/devtool` (`impl/g3-focused.log`); `dev lint` once,
  at the end (`impl/lint.log`).
- [ ] 6.2 The handoff: the files-touched list COMPLETE (design §7's
  table: `docs-site/src/pages/index.module.css`, `docs-site/src/css/custom.css`,
  `scripts/docs-hit-check.mjs`, `justfile`, `cmd/devtool/delegates.go`,
  `cmd/devtool/delegates_test.go`, `.github/workflows/docs.yml`,
  `scripts/check-vocabulary.sh`, `docs-site/README.md`, `DEVELOPMENT.md`,
  this `tasks.md`, and the change dir's two deltas — `specs/docs/spec.md`,
  `specs/ci-release/spec.md` — for the master's archive step), the
  gates' green lines, the mutants' red lines, the A18 proof (`git diff
  --stat -- web/` empty), the shared files named with their seams, and
  `ss -ltnp` showing no server left from the pin.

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
