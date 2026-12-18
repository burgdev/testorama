# Tasks: fix-licence-notice-hardening

THE LAWS: a private self-contained clone on a lane branch from `main` (this
spec was written at `c9f19c48`); the worktree READ-ONLY; logs under
`~/.tmp-ci/<lane>-logs/`; `TMPDIR=~/.tmp-ci`; a PRIVATE `web/node_modules`
(a real directory, never a symlink; never an install through a symlinked
one); every test through the devtool (`dev test <Focus> <pkg>` focused,
`dev build`, `dev check`, `dev web …`), `dev lint` ONCE at the end; THE
BOX's caps. A4: the specs state what a test pins and which mutants red;
the mechanics (setups, fixtures, legs) are the implementer's. The owner's
standing word is in the proposal, verbatim, with its reading. The design is
`design.md` (nine sections, under 400 lines). No pixel moves: `web/src`
stays byte-identical (the A18 proof in 5.2).

## 1. The gate — the exception names the licence it admits (design §2)

- [x] 1.1 `justfile`, `_sec-licenses`'s pnpm leg: each `PKG_EXCEPTIONS`
  entry becomes `{"licence": <the string pnpm groups the package under>,
  "reason": <the committed reason>}` — `elkjs`: `EPL-2.0 OR
  GPL-3.0-or-later`; `khroma`: `Unknown` — and the check reds on an
  excepted package under any other string; the red line names the
  versions (`versions`, joined); the block's comment says both classes
  name their string. The Python stays in the justfile (one home).
- [x] 1.2 `ALLOWED` is byte-identical to the committed literal (fifteen
  strings; neither `EPL-2.0 OR GPL-3.0-or-later` nor `Unknown` in it) —
  the diff shows the literal untouched.
- [x] 1.3 `just _sec-licenses` green on the real tree ("web dependency
  licenses within the allowlist"); the by-hand control recorded in the
  handoff: a copy of the real `pnpm-licenses.json` with `elkjs` moved
  under a `GPL-3.0-or-later` key and its `license` rewritten reds naming
  `elkjs@0.12.2`.

## 2. The plugin — the banner inside the rollup (design §3, §4)

- [x] 2.1 The plugin is exported beside the generator
  (`web/scripts/third-party-notices.ts`, or a sibling there), taking the
  banner's URL as its option, and `web/vite.config.ts` installs it: the
  post-ordered `renderChunk` (banner prepended, `map: null`); the
  `generateBundle` (the notice file emitted under its fixed name; each
  stylesheet re-emitted with the banner, the old entry deleted, every
  chunk's `viteMetadata.importedCss` re-pointed); the `configResolved`
  guard (a build with `build.sourcemap` on refused by name).
- [x] 2.2 Retired: `bannerAssets` and the banner half of `generate` (its
  result: `file`, `packages`, `bytes`); the by-hand entry writes the
  file only; the plugin's log line names chunks bannered and stylesheets
  re-emitted beside the versions and bytes.
- [x] 2.3 `dev web build` green; the plugin's line read back (117 chunks
  and 85 stylesheets at the last build — any difference named with its
  file); a grep over the built `dist/assets`: every `.js`/`.css` carries
  the banner exactly once (202 files), the five chunks that dynamically
  import chunks (the entry among them) begin with Vite's helper and carry
  the banner second, every other script and stylesheet begins with it,
  the fonts and `index.html` carry
  none, no `.map` written.
- [x] 2.4 The landing's own consequence, recorded: every asset's hashed
  name differs from the previous build's (three before/after names in
  the handoff), and `web/dist/third-party-notices.txt` is served as
  before (`TestUIThirdPartyNotices` green on the built binary — P5).

## 3. The pins and the mutants (design §5)

- [x] 3.1 G1, the gate's pin (a Go test; its package per the zone map —
  `cmd/devtool` recommended): the pnpm leg read AS SHIPPED from the
  justfile text; the real shape greens; M-G1 `elkjs` under
  `GPL-3.0-or-later`, M-G2 `elkjs` under `Unknown`, M-G3 another package
  under the EPL string each red with the line naming `elkjs`, the string
  and the version; the allowlist literal is the committed fifteen; the
  counted skip by name where python3 is absent.
- [x] 3.2 P1–P4, the build's pin (`web/tests/thirdPartyNotices.spec.ts`):
  the small project built through the real plugin — the banner once,
  ahead of the application's code (P1); names stable across two builds
  with one text and moved by an edited one, scripts and stylesheets and
  the page's link (P2); every named asset exists (P3); source maps on
  (`true` and `'inline'`) refused by name, nothing written (P4). The
  three cells that carry the post-build rewrite — the two `bannerAssets`
  cells and the `generate` cell's banner half (`bannered`, `skipped`, the
  bannered `x.js`) — are replaced by these or re-pointed to `file`,
  `packages` and `bytes`; every other cell stands.
- [x] 3.3 The mutants by mutation (M1–M6, design §5), each reds the pins
  design §5 names for it and no other — M1 and M2 red P1 AND P2, M3 P3
  AND P2, M4 P1, M5 P4, M6 P2 alone; the six mutants' red lines recorded
  in the handoff (A9: the reviewer re-runs them).

## 4. The docs (they ship with the change)

- [x] 4.1 `DEVELOPMENT.md`, the "Web third-party notices" paragraph: the
  banner is added by the build before the asset names are hashed (the
  entry chunk's helper line named); the by-hand command writes the file
  only, never a built asset.
- [x] 4.2 `web/vite.config.ts`'s plugin comment and the generator's
  header: the same two facts where the code keeps them.

## 5. The gates (the lane's)

- [x] 5.1 `dev test <Focus> <pkg>` for G1 and its file; `dev web test`
  for P1–P4; `dev web build` (2.3); the web gates every web landing runs
  (`bash scripts/token-lint.sh`, `designSystemLaw.spec.ts`,
  `glyphLaw.spec.ts`, `reportTypeFloor.spec.ts`); `./devtool typos`;
  `dev lint` once, at the end. `just _sec-licenses` (1.3) — through the
  devtool where it wraps it, by the recipe's own step otherwise.
- [x] 5.2 The handoff: the files-touched list COMPLETE (the master's
  pathspec); the gate's green line and the control's red line; the
  build's plugin line and the dist grep's counts; the six mutants' red
  lines; the A18 proof (`git diff --stat -- web/src` empty).

## 6. The spec's own gates (this file's author; evidence under
`/home/tobias/.tmp-ci/licence-hardening-spec-logs/`)

- [x] 6.1 The rooted assembler: `python3 build-deltas.py --check --root
  <clone>` rc 0, `TOTAL lost words: 0` (`gate-deltas-check.log`).
- [x] 6.2 `openspec validate fix-licence-notice-hardening --strict`
  (`gate-validate.log`).
- [x] 6.3 `bash scripts/check-vocabulary.sh` (`gate-vocab.log`).
- [x] 6.4 `./devtool typos` (`gate-typos.log`), the count at or under the
  dictionary's recorded one.
- [x] 6.5 The measures recorded: `probe/probe.mjs`, `probe/probe-result.json`
  (`probe-run.log`), `pnpm-licenses-prod.json`.

## 7. The implementation lane's evidence (2026-12-18; logs under
`/home/tobias/.tmp-ci/licence-hardening-impl-logs/`, the record
`_work/briefs/impl-fix-licence-notice-hardening.report.md`)

- G1 `TestLicenceGateLegAdmitsTheNamedLicence` + `TestLicenceGateAllowlistIsTheCommittedFifteen`
  (`cmd/devtool/licence_gate_test.go`), `-race -count=1`, every subtest PASS
  (`g1-focused-v.json`); the real gate `security: web dependency licenses within the
  allowlist` (`sec-licenses.log`); the control reds `elkjs@0.12.2: GPL-3.0-or-later`
  (`control-GPL.log`). Two gate mutants red the pin by name: the name-only check
  (`mutant-G-a.json`), a widened `ALLOWED` (`mutant-G-b.json`).
- P1–P4 `web/tests/thirdPartyNotices.spec.ts`, 23 cells; the mutants M1–M6
  (`mutants-result.json`): M1, M2 → P1 AND P2; M3 → P3 AND P2 (see the record: the
  page's link names the deleted pre-banner stylesheet, the same for every banner
  text — P2's own law, necessarily); M4 → P1; M5 → P4; M6 → P2 alone.
- The build: `bannered 117 chunk(s); re-emitted 85 stylesheet(s) with the banner`;
  202 files bannered once, 197 first-line, the five helper-carrying chunks
  second-line (`dist-grep-final.json`); same text → identical names with the build
  stamp frozen (`names-frozen-A.txt` = `names-build2.txt`), an edited banner → all
  202 move, the page's link included (`names-frozen-A-vs-C.txt`); P5
  `--- PASS: TestUIThirdPartyNotices` on the built bundle (`p5-go-pin-v.json`).
- `dev web test` rc 0: token-lint OK, vocab OK (3220 files), quarantine OK, 327
  files / 5423 passed, eslint 0 errors; the visual suite 38 of 38 pixel cells
  green, 0 baselines changed (the frame-rate probe `perf.vis.ts` red on this box
  under load, as the ledger records it at the base); `git diff --stat -- web/src`
  empty (A18).
