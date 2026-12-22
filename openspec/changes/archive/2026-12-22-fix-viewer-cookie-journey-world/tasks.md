# Tasks: fix-viewer-cookie-journey-world

THE LAWS: private clone on branch `fix-viewer-cookie-journey-world` at
`ca0cf880` (`main` at the dispatch); the shared worktree untouched; logs
under `~/.tmp-ci/viewer-cookie-journey-logs/`; never commit (the master
lands by pathspec); `/usr/lib/go-1.27/bin` first on the PATH and
`TMPDIR=$HOME/.tmp-ci` in every shell; the port band 9290 to 9299 (the
viewer-cookie recipe on `VIEWER_COOKIE_PORT=9291
VIEWER_COOKIE_IDP_PORT=9292`, the seeded scratch server on
`JOURNEY_PORT=9290`); never `pnpm install` (`web/node_modules` is the
symlink the brief names); the heavy steps under the compile slot, the
compile capped at four workers. A follow-up of a landed change in the
micros' form: this spec-as-list and its implementation are one pass.
The brief is spec content, carried verbatim in the proposal.

## 1. The reads

- [x] 1.1 Read: the brief; AGENTS.md; the lane-worker skill; the three
  cells and `viewer-cookie-recipe.sh` (its build step, its ports 9221
  and 9222, `VIEWER_COOKIE_PORT` / `VIEWER_COOKIE_IDP_PORT`, its seed
  and the world file); the precedent
  `settings-detection-policy-plugins.e2e.ts` (`function skip(reason):
  never { test.skip(true, reason); throw … }`, its reasons naming the
  world) and every other conditional skip under `web/tests/journey/`
  (`grouping-picker-combobox-laws.e2e.ts`:
  `test.skip(!PAIRS, 'GPL_PAIRS_DIR keeps the shots')`;
  `scale.e2e.ts`: the box-too-busy skip); the `journey`, `_journey-serve`,
  `_journey-stop`, `_web-build` / `_web-build-steps` and
  `_web-guard-modules` recipes; `scripts/compile-slot.sh`,
  `scripts/stop-recorded-pid.sh`; ci.yaml's `release-e2e` job and
  `_ci-release-tail`; the root specs `journey-battery` ("A journey states
  its own preconditions", "The scale family states its precondition") and
  `ci-release` ("Three-tier verify ladder"); the archived P0 and the
  micros' form (`2026-12-21-fix-micro-2026-12-20b-a18`).
- [x] 1.2 What the journey gate counts a skip: Playwright's list reporter
  prints a skipped cell as ` -  n …` and a final `  3 skipped`, exit 0;
  no law over skips exists in `web/tests/designSystemLaw.spec.ts` or the
  runner (`grep -n -i skip`: the law spec's hits are its own base-read
  verdicts; `scripts/ci/pg-skip-guard.sh` is the Go suites' docker-skip
  guard). The list reporter does NOT print a skip's reason — the JSON
  reporter's `annotations` carry it (read back by the recipe's `report`).

## 2. The guard

- [x] 2.1 `web/tests/journey/viewerCookieWorld.ts` (new):
  `viewerCookieWorld()` reads `.journey-viewer/world.json` or ends the
  cell as a skip with the brief's reason, verbatim (the precedent's shape).
- [x] 2.2 `viewerCookie.e2e.ts`: both cells call it FIRST (their own
  `world()` reader removed; the header says when they skip and where
  they run). `viewerCookieLoop.e2e.ts`: the same.

## 3. The cells run in CI

- [x] 3.1 `viewer-cookie-recipe.sh`: `run` adds the JSON reporter
  (`PLAYWRIGHT_JSON_OUTPUT_NAME`, its file under the state dir), keeps
  playwright's exit code, passes extra arguments through, and reads the
  outcomes back (`report <run.json>`, new: one line per cell — PASSED,
  SKIPPED with the reason, FAILED with the first error line — exit 0 only
  when every cell passed and at least one ran; a skip under this recipe
  is a red). The first whole run (the record's 02, superseded) exposed
  the draft's misreading of Playwright's JSON (`status` is
  `expected | unexpected | flaky | skipped`, not `passed | failed`):
  fixed before the handoff; the duplicate skip reason (the annotation
  rides the test AND its result) deduplicated.
- [x] 3.2 `justfile`: `journey-viewer-cookie` → `bash scripts/compile-slot.sh
  just _journey-viewer-cookie-steps`; the steps refuse when
  `web/distembed_gen.go` is absent (exit 2), build
  `.journey-viewer/testorama` with `_web-build-steps`' flags, arm
  `trap 'bash web/tests/journey/viewer-cookie-recipe.sh stop' EXIT`,
  then `serve` and `run`. No `_web-guard-modules` dependency and no
  install: the recipe runs on the `node_modules` it finds.
- [x] 3.3 `.github/workflows/ci.yaml`, job `release-e2e`: ONE step after
  `Run Tier-3 tail …` — `The viewer-cookie cells under their own world (the
  three cells the seeded gate skips)`, `timeout-minutes: 30`, `run: just
  journey-viewer-cookie`. No collision: the job's steps are serial on one
  runner and the tail's servers are stopped (`journey-clean` 8891,
  `dogfood-clean` 18086) before it; 9221 and 9222 appear nowhere else.
  No job-level `shell:` or `env: runner.*` introduced.
- [x] 3.4 `.gitignore`: `/.journey-viewer/` beside `/.journey/` (outside
  the brief's named files; flagged in the handoff).

## 4. The proof (the logs under `~/.tmp-ci/viewer-cookie-journey-logs/`)

- [x] 4.0 `just dev-build` (`00-dev-build.log`); the web built by the
  recipe's own steps by hand, the install left out, under the compile
  slot (`01-web-build.log`: gen-embed 220 files, rc 0).
- [x] 4.a THE SEEDED GATE'S THREE SKIPS (`04-seeded-gate-filtered.log`,
  `04-seeded-skips.json`): `JOURNEY_PORT=9290 just _journey-serve`
  (`03-seeded-serve.log`: auth=none, the demo seed and the journey seed
  done), the world file set aside (CI has no `.journey-viewer/`), then
  the `journey` recipe's own Playwright line with its positional filter
  narrowed to the two files (`… playwright test -c
  tests/journey/playwright.config.ts viewerCookie`): ` -  1 …`, ` -  2 …`,
  ` -  3 …`, `3 skipped`, playwright rc 0; the reasons read from the JSON:
  "this journey needs the viewer-cookie recipe's world (a logged-in
  server and the loopback identity provider): run just
  journey-viewer-cookie first (…)". `./devtool web journey` itself takes
  no filter (`webGates["journey"]` → `just journey`, one argument) and
  `just journey` refuses this clone's symlinked `web/node_modules` by the
  guard's law — so the recipe's lines were run by hand, the skill's
  allowance. The server stopped by its recorded pid
  (`06-seeded-stop.log`: TERM, ended 0.1 s later).
- [x] 4.b THE RECIPE WHOLE (`02-recipe-whole.log`): `just
  journey-viewer-cookie` on 9291/9292 — compile slot 1 taken; the stub
  and the server ready; the project, two users, the run and its
  attachment seeded; the world stated; Playwright `✓ 1 ✓ 2 ✓ 3`,
  `3 passed`; `report`: three PASSED lines and `3 cell(s): 3 passed, 0
  skipped, 0 failed`; `stopped the idp stub (pid 2485442)`, `stopped the
  viewer-cookie server (pid 2485476)`; rc 0; `ss` on the band: no
  listener.
- [x] 4.c THE MUTANT (`05-mutant.log`, `05-mutant-sha.txt`): the guard's
  `if (!existsSync(file))` → `if (false && …)` (the skip removed); under
  the seeded server with the world file set aside: `✘ 1 ✘ 2 ✘ 3`,
  `Error: ENOENT: no such file or directory, open
  '…/.journey-viewer/world.json'` ×3, `3 failed`, playwright rc 1 —
  CI's own red. Restored byte for byte: sha256
  `93a38b2c…e04358` before and after, `cmp` identical.

## 5. The spec and the gates

- [x] 5.1 The deltas assembled from the root text
  (`build-deltas.py`, `--check`: TOTAL lost lines: 0):
  `specs/journey-battery/spec.md` (MODIFIED "A journey states its own
  preconditions": 57 → 83 lines), `specs/ci-release/spec.md` (MODIFIED
  "Three-tier verify ladder": 176 → 195 lines).
- [x] 5.2 The gates: the vocabulary gate (`scripts/check-vocabulary.sh`);
  `./devtool typos`; `openspec validate fix-viewer-cookie-journey-world
  --strict`; `actionlint` over the workflow; shellcheck 0.12.0 (a scratch
  `go install` of the wasilibs build: the box has none) over the recipe
  — one finding, SC2337 at the seed's pre-existing `curl | grep -q`
  line, the same at HEAD — and over the just recipe's body (clean);
  `bash -n`; eslint over the three TypeScript files. Tails in the
  handoff.
