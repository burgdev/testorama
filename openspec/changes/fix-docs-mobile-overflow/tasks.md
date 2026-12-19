# Tasks: fix-docs-mobile-overflow

THE LAWS: a private clone on a lane branch from `main` (this spec was
written at `ffdb38b2`); the worktree READ-ONLY; logs under
`~/.tmp-ci/docs-mobile-logs/` (the spec's own are there already:
`impl/` for the lane's); `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink; never an install through a symlinked
one — the pin READS Playwright from `web/`, it installs nothing); the
docs site's own install under `docs-site/` by the recipe (`just docs
build` installs it; never raw `pnpm install` through `web/`); every
build through the devtool (`./devtool docs build`), `dev lint` ONCE at
the end; THE BOX's caps. A4: the specs state what a pin pins and which
mutants red; the mechanics (setups, legs, the harness) are the
implementer's. The design is `design.md` (nine sections, under 400
lines). PIXELS MOVE on the landing (the comment wraps): a UI review is
owed, with the pair of design §6; the handbook pages move none (design
§2.3's injected A/B is the proof). Schema: none; `web/` untouched (an
empty diff under `web/src`). The zone map is design §7: `justfile` and `DEVELOPMENT.md` are shared with `add-docs-screenshots-ci` in disjoint hunks (its capture is its own workflow file) — the master sequences the landings.

## 1. The cure — two CSS edits (design §2)

- [ ] 1.1 `docs-site/src/pages/index.module.css`, `.proofComment`:
  `white-space: pre` → `pre-wrap`, plus `overflow-wrap: anywhere`; the
  rule's comment says the law in one line (a comment is prose and wraps;
  a command is code and keeps `.proofCode`'s sideways scroll).
  `.proofCode` untouched (`white-space: pre`, `overflow-x: auto`,
  `flex: 1`, `min-width: 0`).
- [ ] 1.2 `docs-site/src/css/custom.css`: the "no-pan law" block (design
  §2.2's three rules verbatim, their comment carrying the law and the
  measurement); nothing else in the file changes; no rule on
  `figure.shot` or its trigger (the site's 720px cap stays), no
  breakpoint, no `anywhere` on the handbook's inline code, no
  `min-width: 0` added.

## 2. The pin — `scripts/docs-mobile-check.mjs` (design §3)

- [ ] 2.1 The script: judges every load by `scrollWidth ===
  window.innerWidth === the viewport's width` after `load` and
  `document.fonts.ready`; names the element at the END of the overflow
  chain (design §3.2: `position: fixed` followers and off-canvas parked
  boxes skipped; up to three ancestors with `display`, `overflow-x`,
  `min-width`, `white-space`); Chromium, device scale 2, mobile, no
  touch, light, reduced motion; the set walked from `docs-site/build`
  (every `index.html` a route, `404.html` probed as a missing route,
  the API sample per version: the entry, the tag pages, the first
  operation of each tag); the flags `--all`, `--pages`, `--widths`,
  `--base`, `--json`, `--shots` with `--themes`, `--quiet`; exit 0 when
  every load fits, 1 when any pans (one line per pan, a summary line
  both ways, every load judged), 2 when `build/` is missing (naming
  `just docs build`).
- [ ] 2.2 The server: without `--base`, the built tree served on a free
  LOOPBACK port under the site's base URL, torn down on every exit path
  (pid recorded; `ss -ltnp` after the run shows nothing from it); with
  `--base`, nothing started.
- [ ] 2.3 Playwright resolves from `web/node_modules` (the
  `docs-screenshots.mjs` pattern); a missing install prints the remedy
  (`just web install`, then `cd web && pnpm exec playwright install
  chromium`) and exits 2.

## 3. The wiring (design §4)

- [ ] 3.1 `justfile`: the `docs` dispatcher's `mobile-check` case and
  its usage line; the recipe `_docs-mobile-check` (the flags through;
  the build-staleness refusal of design §3.5: a `build/` older than
  `docs-site/src` or `docusaurus.config.ts` exits naming `just docs
  build`).
- [ ] 3.2 `cmd/devtool/delegates.go`: `docsActions` gains
  `mobile-check`, the usage line names it; `delegates_test.go`'s
  `TestDocsActions` lists it among the wants.
- [ ] 3.3 `.github/workflows/docs.yml`, the `docs` job: the three steps
  of design §4.3 after "Build docs (strict Docusaurus build)", before
  the artifact work; nothing else in the file changes (the sibling change's capture is its own workflow file).
- [ ] 3.4 `scripts/check-vocabulary.sh`: the pin's allowlist entry (the
  Playwright class, its path, the browser-start call's text, the
  reason), appended after `scripts/docs-screenshots.mjs`'s entry.
- [ ] 3.5 The docs: `docs-site/README.md`'s "The mobile check" section;
  `DEVELOPMENT.md`'s one sentence in the docs-deploy paragraph.

## 4. The pins and the mutants (design §5; the logs under `impl/`)

- [ ] 4.1 G1 — `./devtool docs build` then `just docs mobile-check` on
  the cured build: exit 0, the summary's OK line, and the landing at
  412, 390, 360, 320 reading 412, 390, 360, 320 for all three numbers
  (`impl/g1-mobile-check.log`, the manifest `impl/g1-mobile-check.json`).
- [ ] 4.2 G2 — the belt's injected A/B with its final text (design
  §2.3, the stable capture of §2.3): sha256-equal captures on the
  five pages of design §1 (`/self-hosting/configuration/`,
  `/guides/js-detectors/`, `/reference/cli/`, `/guides/testruns/`,
  `/quick-start/`) at 390 and 360, light and dark, and
  `/guides/testruns/` at 1440, light and dark (the column is 823 px
  there: the site's 720 px figure cap binds and nothing at 390 or 360
  can see a figure rule move) (`impl/g2-belt-pair.log`).
- [ ] 4.3 M1 — `.proofComment` back to `white-space: pre`, rebuilt: the
  pin reds on `/` at 390 (and 412, 360, 320) naming `span.proofComment`
  and its ancestors; every other page of the default set green; the
  restore sha256-equal to the cured file (`impl/m1-mutant.log`,
  `impl/m1.summary`).
- [ ] 4.4 M2 — the theme's `pre, table { overflow: auto }` and the
  table's `display: block` deleted at load: with the belt the five
  pages of G2 and `/reference/query-language/` read the screen's width
  at 390 (`impl/m2-with-belt.log`);
  with the belt's `pre, table` rule removed (rebuilt) the pin reds on
  `/reference/cli/` at 390 naming the element at the end of the chain
  (a Prism token inside the `pre`), the `pre` among its ancestors; with
  the belt's `.markdown table { display: block }` removed (rebuilt)
  under the same deletion the pin reds on `/self-hosting/configuration/`
  at 390, the `table` among its ancestors (1064 without, 390 with)
  (`impl/m2-mutant.log`, `impl/m2.summary`); the restore sha256-equal.
- [ ] 4.5 G3 — `TestDocsActions` green (`./devtool test TestDocsActions
  ./cmd/devtool`); `just docs` alone prints the usage naming
  `mobile-check`; `./devtool docs mobile-check --dry-run` names the
  recipe (`impl/g3-registration.log`).
- [ ] 4.6 G4 — `actionlint -shellcheck='' -pyflakes=''` on
  `.github/workflows/docs.yml` green (`impl/g4-actionlint.log`).
- [ ] 4.7 G5 — `bash scripts/check-vocabulary.sh` green with the entry
  and red without it (the entry's own pin: the hit is the pin's
  browser-start call — `impl/g5-vocab-with-entry.log`,
  `impl/g5-vocab-without-entry.log`); `./devtool typos` at the recorded
  count (`impl/typos.log`).

## 5. The evidence pair (A18; design §6)

- [ ] 5.1 `just docs mobile-check --shots ~/.tmp-ci/docs-mobile-logs/impl/after --themes light,dark --pages /,/guides/,/reference/cli/,/reference/query-language/ --widths 390,360 --json ~/.tmp-ci/docs-mobile-logs/impl/after-manifest.json`
  on the cured build: the 32 PNGs under the same names as the spec's
  `before/`; the landing's full-page captures 780 and 720 device pixels
  wide (the before's were 1040); the quick-start band in the viewport at
  412 captured beside them (the comment wrapped, the commands scrolling
  in their boxes); `/guides/testruns/` at 1440, light and dark, captured
  too (its figures 720 wide: the cap the belt must not lift; the before
  is the spec's `before/guides-testruns-*` or a fresh capture if
  `add-docs-screenshots-ci` lands first).
- [ ] 5.2 THE OWNER'S PATH, by hand (design §6; `--shots` cannot pan — a
  ~40-line script: CDP `Emulation.setPageScaleFactor` 1.3 is the
  reader's pinch, one wheel of the overflow is the pan, `scrollTo` is
  not; the spec's is `r2-owners-path.mjs`): BEFORE (the spec's
  `owners-path/before-412-*.png`) and AFTER on the cured build — the
  walk at zoom 1 with nothing of the page's own to pan (every step
  `pageLeft` 0, the guides page whole after the route) and at 1.3
  labelled as the browser's own zoom (a deliberate pinch pans 95 on any
  page); plus a fresh load of `/guides/` at 412 before and after,
  labelled "fits both times: the handbook was never the panner"
  (`impl/owners-path-after/`, `impl/owners-path-after.log`). The pair
  and both manifests go to the UI review.

## 6. The gates (the lane's)

- [ ] 6.1 `./devtool docs build` green (`impl/docs-build.log`: the
  strict build, `check-explorer-assets: OK`); `dev build` (`impl/build.log`);
  `./devtool test TestDocsActions ./cmd/devtool` (`impl/g3-focused.log`);
  `dev lint` once, at the end (`impl/lint.log`).
- [ ] 6.2 The handoff: the files-touched list COMPLETE (design §7's
  table: `docs-site/src/pages/index.module.css`, `docs-site/src/css/custom.css`,
  `scripts/docs-mobile-check.mjs`, `justfile`, `cmd/devtool/delegates.go`,
  `cmd/devtool/delegates_test.go`, `.github/workflows/docs.yml`,
  `scripts/check-vocabulary.sh`, `docs-site/README.md`, `DEVELOPMENT.md`,
  this `tasks.md`), the gates' green lines, the mutants' red lines, the
  A18 proof (`git diff --stat -- web/` empty), the shared files named
  with their seams (`add-docs-screenshots-ci`), and `ss -ltnp` showing
  no server left from the pin.

## 7. The spec's own gates (this file's author; evidence under `~/.tmp-ci/docs-mobile-logs/`)

- [x] 7.1 The diagnosis by measurement, before the cure was written:
  the landing pans (520 at 412, 390, 360, 320; light and dark), the
  cause `span.proofComment` by the overflow chain and by two removals
  (`03-…`, `04-…`, `05-…`); the live site the same (`12-…`); the 54 pages
  outside `api/` and the two API entries × 4 widths swept (228 loads),
  zero panners outside the landing (`06-…`, `06b-…`); the API sample (ten
  operation pages, the tag pages, both versions: `06c-…`) fits; the theme's
  three defaults and their escapes (`09-…`); the states and the desktop
  tiers fit (`11-…`, `08-…`, `10-…`); the two rules rejected by pixel
  A/B (`15-…`, `17-…`); the before pair captured (`before/`, 32 PNGs +
  the band at 412).
- [x] 7.2 The rooted assembler: `python3 build-deltas.py --check --root
  <clone>` rc 0, `TOTAL lost words: 0` (two MODIFIED requirements, four
  pure insertion spans; the deltas WRITTEN by the same derivation —
  `gate-deltas-write.log`, `gate-deltas-check.log`).
- [x] 7.3 `openspec validate fix-docs-mobile-overflow --strict`
  (`gate-validate.log`).
- [x] 7.4 `bash scripts/check-vocabulary.sh` over the tracked tree
  (`gate-vocab.log`) and the banned word's grep over this change's
  untracked files (`gate-vocab-untracked.log`): 0 hits.
- [x] 7.5 `./devtool typos` (`gate-typos.log`): at the recorded count.
- [x] 7.6 The design 400 lines or fewer (`gate-design-lines.log`);
  `actionlint` on the workflow sketch of design §4.3
  (`gate-actionlint-sketch.log`).
- [x] 7.7 Round 1 (fix-first) cured in this pass, the record's texts
  applied: D1 the three-rule belt (design §2.2, §5 M2, task 1.2, the
  proposal's cure sentence 2; measured `r2-02-belt-M2-deletion.log`,
  `r2-03-belt-T1-pixel-identity.log`, `r2-06-settle-viewport-height.log`);
  D2 `figure.shot` out of the belt and the 1440 measurement in G2 and
  the pair (task 4.2, 5.1, design §2.2, §6); D3 the owner's second
  screenshot measured and written (the proposal's item 7, design §1,
  the owner's path in design §6 and task 5.2; `r2-07-owners-path-*.log`,
  `owners-path/`); D4 the letter's token sentence (the assembler's
  string, both deltas regenerated); F1–F8 as given. The review's eight
  greps over the change dir, each at its wanted count — the commands
  and their outputs in `r2-gate-folds.log` (this file names none of the
  patterns, so it cannot count itself). The gates re-run (`r2-gate-*.log`): the assembler `--check --root`
  rc 0, 0 lost words; `openspec validate --strict`; the design's line
  count; the vocabulary gate and the banned word over the change's
  files; `./devtool typos`; actionlint on the sketch with the step
  bounded at twenty.
