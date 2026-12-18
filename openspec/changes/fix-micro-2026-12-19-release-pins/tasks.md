# Tasks: fix-micro-2026-12-19-release-pins

THE LAWS: private clone on branch `fix-micro-2026-12-19-release-pins` at
`05a579e8` (`main` at the dispatch); the worktree READ-ONLY (reads with
`git --no-optional-locks`); logs under `~/.tmp-ci/release-pins-micro-logs/`;
never commit (the master lands by pathspec); `web/node_modules` is a symlink
to the worktree's: never an install through it; `dev lint` NOT run (no Go file
may change); no design; zero `web/src`, zero Go, zero migrations, zero config;
the box: one heavy gate at a time. The master's brief is spec content,
carried verbatim in the proposal. A13's form: this spec-as-list and its
implementation are one pass.

## 1. The reads and the baselines (before any edit)

- [x] 1.1 Read: the brief, AGENTS.md, the lane-worker skill, the Opus
  confirmation's D1 (read-only), the seven zone files as they stand, the
  client recipes, `.github/workflows/release.yml`'s tag source
  (`type=raw,value=${{ github.ref_name }}`), the upgrade page's history
  (`412289c7`: "the upgrade page shows real tags"; the Dec 18 micro moved the
  migrate Job's "image line and name" together), and the two sibling deltas
  on the requirement the change modifies (both rooted at the main letter,
  both pending archive).
- [x] 1.2 `just dev-build`: "devtool: built ./devtool" (`00-dev-build.log`).
- [x] 1.3 The pins, written once and run on the untouched tree FIRST
  (`release-pins.sh` under the lane's logs: P1, P2, P4, P5 — P3 is the docs
  build): RED at `05a579e8`, rc 1 — P1 the alpha.2 image grep answering
  nine lines and the alpha.3 form zero server images; P2 eight lines off and
  the "from" exception unseen; P4 the Job's name and image on alpha.2; P5 no
  diff (`10-pins-baseline.log`).

## 2. The item (one lane, one zone map — the proposal's "The zone")

- [x] 2.1 The six pages and the compose file — `README.md`,
  `docs-site/docs/quick-start.md`, `docs-site/docs/self-hosting/install.md`,
  `docs-site/docs/self-hosting/serverless.md`,
  `docs-site/docs/self-hosting/kubernetes.md`,
  `examples/config/volume-watch/docker-compose.yml`: the server image's tag
  `v0.1.0-alpha.3`, the token alone (one line each).
- [x] 2.2 The upgrade page — `docs-site/docs/self-hosting/upgrade.md`: the
  illustration FROM alpha.2 TO alpha.3 — the pull line (its "to" twice, its
  illustrated "from" now alpha.2), the run line, the migrate Job's name
  (`testorama-migrate-v0-1-0-alpha-3`) and its `image:`; the UI image's port
  note and the "two tags that exist" sentence untouched.

## 3. The pins and the mutants (red, then green; the mutants in copies)

- [x] 3.1 `release-pins.sh` green on the edited tree: "pins: OK" — P1a
  nothing, P1b the ten lines (9 server + 1 client), P2 seventeen lines all
  N=3 but the two named ones each seen once, P4 the Job on alpha.3 twice, P5
  seven files / ten lines / each only by its alpha token (`11-pins-green.log`;
  the first two runs' P5 red were the guard's own — the diff lines compared
  WITH their `-`/`+` prefixes, then the file list sorted under the locale —
  both fixed in the check, the files untouched).
- [x] 3.2 The mutants, each applied by exact-text replacement to a SCRATCH
  copy of the zone under the lane's logs `mut/` (never the tree) and read
  with `ROOT=<scratch>` (`12-mutants.log`, `mutants.py`): M1 as eight
  mutants (one per server-image line but the pull line), M2, M3, M4, M5, M6
  — "13 of 13 red at their pins" (M3 red at P4 alone: the Job's name is
  invisible to the image grep; M4 red at P2 and P1b; M6 red at P2); the
  scratch copies removed; the clone green again after the run.

## 4. The gates

- [x] 4.1 P3: the strict docs build `./devtool docs build --quiet --json`,
  started in the background (its pid recorded in `20-docs-build.pid`, its
  streams closed, exited by its own — 128.7 s), `"ok": true`,
  `"exit_code": 0`; the versions check and the explorer assets OK;
  `git status --short` after it names only the zone's seven files, the
  change folder's three and the pre-existing `web/node_modules` symlink —
  the generators rewrote nothing tracked. The BUILT site, tags stripped:
  alpha.3 on the quick-start, install, serverless (its `testorama-srv`),
  Kubernetes, upgrade (four references) and volume pages (the compose file
  through the snippet seam); the upgrade page's rendered "from" alpha.2;
  zero alpha.2 image references over the whole built site
  (`20-docs-build.log`; the docs site's private install, the recipe's own
  `_docs-install` step, in `20-docs-install.log`).
- [x] 4.2 `openspec validate fix-micro-2026-12-19-release-pins --strict`:
  "Change 'fix-micro-2026-12-19-release-pins' is valid" (`21-validate.log`).
- [x] 4.3 The rooted assembler, `build-deltas.py --check --root <clone>` rc 0
  (`22-deltas-check.log`): the base letter equals the working tree's (267
  words); the Dec 18 micro's delta equals the base plus its three declared
  spans (497 words); the client-assets change's equals the base plus its two
  (678 words); the union 908 words; this delta 1162 words, four declared
  spans, one replaced word (declared), "TOTAL lost words: 0"; six scenarios.
- [x] 4.4 `bash scripts/check-vocabulary.sh` with the change folder staged:
  "vocab: OK — 3290 files walked" (`23-vocab.log`); the gate's own grep by
  hand over the folder and the zone: no hit.
- [x] 4.5 `./devtool typos`: "typos: OK — 2 at or under the dictionary's
  recorded count 2" (both pre-existing under `web/`; `24-typos.log`).
- [x] 4.6 No `file:line` citation in the change's files (A4: cited by symbol
  or by the line's text) (`25-citations-a18.log`).
- [x] 4.7 A18: `git diff --stat -- web/src` empty; `git status -- '*.go'`
  empty; the files-touched list is the zone map's seven files plus the
  change folder's three (ten files).

## 5. The handoff

- [x] 5.1 The handoff report (the lane-worker skill's format): what landed
  per file; the pins' red and green logs; the mutants' log; the COMPLETE
  files-touched list; what the brief was silent on and the decision; then
  PARK for the one GLM review (A13, A7).
