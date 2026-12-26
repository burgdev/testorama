# Tasks: improve-build-time

The design names the pins (P1 to P14) and the zone. Each pin is written
first and reds on the base or under its mutant; the evidence line names
the log. ONE type check or web build at a time. Implementers never
commit. Test mechanics are the implementer's. TWO LOTS, each with its
own gates, review and landing (the design's section 11): Go and the web
gate first, then the type check.

By the master's ruling of 2026-12-26 13:40 tasks 4.1, 4.2 and 4.4 and
the recipe and cookie sites of 4.3 are lot 1's: the gate protects the box
now and does not depend on lot 2's cache. Lot 2 keeps the rest of 4.3 (the four
evidence-pair scripts, `_web-types`, `dev web types`); P14 lists those
four scripts until it moves them. Logs: `~/.tmp-ci/buildtime-impl-logs/`.

## 0. Before the implementation

- [x] 0.1 The spec review of record (AGENTS.md rule 2, A5).
      `spec-review-improve-build-time.round1-prereview-glm54.md` and
      `.round2-opus.md` (APPROVED-WITH-FOLDS, folded), under `_work/briefs/`.
- [x] 0.2 The before numbers of the design's section 9 re-read at this
      change's base, each with its load: the type check with nothing
      changed, the full check, a new clone's first `internal/server`
      test. The base's bundle kept: its file list with sha256.
      (Lot 1: the Go row only, 62 s at load 5,
      `before-newclone-server-test.log`. The web rows are lot 2's.)
      (Lot 2: `before-check-nochange.log` 2:10 at load 7 to 9,
      `before-check-force.log` 2:27, 3.54 GB, `before-bundle-files.sha256`,
      217 files, on a base clone of `4d5902d5`, under `~/.tmp-ci/buildtime-impl-lot2-logs/`.)

## 1. Go: the four helpers, then the flag (R2)

- [x] 1.1 The four helpers take their directory from the working
      directory: `TestEveryTestEnvClosesItsServer`,
      `TestRemoteImportBatchFilesNotSetInProduction`, `moduleRoot`,
      `jsSandboxBinary`. Red first: each under `-trimpath`, in a tree
      with a web bundle. `jsSandboxBinary` does not red by itself: show
      its binary holds no web file.
      Red: `red-helpers-server-base.log`, `red-helper-srv-base.log`
      (green without the flag: `green-helper-srv-base-noflag.log`),
      `red-helper-sandbox-base-real.log` (66.8 MB, the bundle's entry
      asset named 7 times; 60.1 MB and 0 without the flag). Green, the
      helper's binary at 60.1 MB and 0 both ways:
      `green-helpers-cured-trimpath.log`, `-noflag.log`.
- [x] 1.2 P9, the static pin. Mutant: one helper reverted.
      `red-p9-base.log` (all four named), `green-p9.log`,
      `mutant-p9-helper-reverted.log`.
- [x] 1.3 THE WHOLE GO SUITE ONCE WITH THE FLAG, in the quiet window the
      master names: `just web build`, then the full suite with
      `-trimpath` in GOFLAGS; the log
      `trimpath-whole-suite.log`, its totals beside the last run without
      the flag. Task 1.4 waits for its green.
      `trimpath-whole-suite.log` and `.json`, no race, 579 s: 78
      packages (66 pass, 11 without tests, 1 fail), 8457 pass, 33 skip,
      3 fail. The 3 are one HUP test under this run's `nohup`; red
      without the flag too and green without `nohup`
      (`hup-attribution.log`). No unflagged whole run of this tree was
      there to set beside it. The bundle was built by the recipe's own
      steps with the install left out (the linked `node_modules`).
- [x] 1.4 `compileCapFor` adds `-trimpath`; P8; the labels in the cap
      tests and the help. Mutants: the early return on a caller's `-p`;
      the flag stripped by `--uncapped`.
      `red-p8-base.log`, `green-p8.log`, `mutant-p8-*.log` (three: the
      two named, and a `-trimpath=false` overridden).
- [x] 1.5 Read: the first fill, then a new clone's first
      `internal/server` test. 151 s, then 8 s, on a private empty
      `GOCACHE`, load 6 to 9 (`after-newclone-server-test.log`).

## 2. The type check (R1)

- [x] 2.1 `web/tests/typeCheckCache.spec.ts`: P1 to P5, red on the base.
      (Lot 2 logs: `~/.tmp-ci/buildtime-impl-lot2-logs/`.) `red-p1-p5-base.log` (no wrapper),
      `red-p1-p5-passthrough.log` (a plain `vue-tsc -b` in its place: every
      behaviour red), `green-p1-p5.log` (24 cells); mutants in
      `mutants/` and `mutants-summary.log`.
- [x] 2.2 `incremental` in the two tsconfigs;
      `web/scripts/type-check.mjs`; `check` and `build` in
      `web/package.json`. Show that an install with nothing to do does
      not reset the cache; if pnpm rewrites its installed lockfile each
      time, compare its content instead of its times.
      `noop-install-keeps-cache.log`; pnpm DOES rewrite its installed
      lockfile at every install (`pnpm-noop-install.log`), so its content is
      compared. The five planted errors each fail the warm check under the
      file's old time: `planted-errors-342.log`.
- [x] 2.3 Both images' web stages still build with the wrapper
      (`Dockerfile`, `docker/Dockerfile.ui`): by the CI image job, or by
      hand in the quiet window.
      By hand, both web stages under the web gate, `node:24-alpine`:
      `image-ui.log`, `image-server.log`.
- [x] 2.4 Read: nothing changed; one leaf edited; the full check.
      `after-check-nochange.log`, `after-check-leaf-2.log`,
      `-leaf-3.log` (and `after-check-leaf.log`, the 44 s run),
      `after-check-force-342.log`.

## 3. vue-tsc (R4)

- [x] 3.1 RE-SCOPED at lot 2's landing (2026-12-26). 3.4.4 measured: full
      check clean, the five errors caught, 2.60 to 2.62 GB
      (`vtsc344-force*.log`, `planted-errors-344.log`,
      `green-p1-p5-vtsc344.log`), above the 2.4 GB bar: not taken. 3.4.5 is
      inside the cooldown until 2026-12-28 09:02 UTC and is OWED to the
      follow-up `upgrade-vue-tsc` (`openspec/FOLLOWUPS.md`).
- [x] 3.2 RE-SCOPED with 3.1: no bump here, 3.4.2 stays. The bump by the
      design's rule, the number in the commit's text and the refresh of the
      shared install go to `upgrade-vue-tsc`.

## 4. The web gate (R3)

- [x] 4.1 `scripts/compile-slot.sh --web`: the three taken together, the
      memory rule, the wait line. P10, P11. The existing slot pins stay
      green unchanged.
      `red-webgate-base.log`, `green-webgate.log`, `mutant-p10-*.log`,
      `mutant-p11-*.log`; two real runs: `webgate-real-build.log`,
      `webgate-real-webjustfile-check.log`.
- [x] 4.2 The score adjustment on every path of the script. P12.
      `mutant-p12-*.log`; 900 read on the real build.
- [x] 4.3 The call sites: `_web-build`, `_web-test`,
      `_check-committed-full` (with `--force`), the four evidence-pair
      scripts and the cookie recipe's `capture-before` (each through its
      own tree's slot script), `web/justfile`'s `build` and `check`, the
      new `_web-types` and `dev web types`. P14.
      (Lot 1 did all but the four evidence-pair scripts, `_web-types`
      and `dev web types`; `--force` stays with lot 2's type check.
      `mutant-p14-*.log`; `capture-before.log`: the build ran under the
      gate in a base clone, then the script refused the pair because
      that base already carries the fix it photographs.)
      (Lot 2: `green-p14.log`, `mutants/p14-*.log`, `dev-web-types.log`,
      the shared install untouched.)
- [x] 4.4 `scripts/web-workers.sh`: the load. P13.
      `TestJustfileWebGatesCarryThePoolCap` stays green unchanged.
      `mutant-p13-*.log`.

## 5. The seed (R1)

- [x] 5.1 `scripts/web-types-seed.sh make` and `apply`. P6, P7.
      `red-p6-p7-base.log`, `green-p6-p7.log`, `mutants/p6-*`, `p7-*`.
- [x] 5.2 Read, after task 3.2: one real `make`, one real clone seeded
      from it, its first check, the second check, and a planted type
      error caught.
      On vue-tsc 3.4.2 (no bump), from a scratch commit of this tree and a
      private seed directory: `seed-make.log`, `seed-apply.log`,
      `after-seeded-first.log` 19 s, `-second.log` 0.4 s, `-planted.log` red.

## 6. The count (R5): a number, no code

- [x] 6.1 RE-SCOPED at lot 2's landing: NOT DONE here (no code, neither
      lot: design section 11). OWED as a ledger item: the four numbers of the
      design's section 7 over the lane logs of 2026-12-23 to 2026-12-26,
      with the script's text, in the advisor's record, before those logs are
      cleared.
      RUN at the fold round (2026-12-26, as the code review asks): builds
      found 225, builds whose tree could be read 198 (the buildinfo stamp's
      commit), builds that repeat a tree first built the same day 98,
      distinct trees 95 (per day: 12-23 11/0/11, 12-24 17/2/15, 12-25
      111/62/49, 12-26 59/34/25). Method: vite's own build output counts
      the builds; the buildinfo stamp names each tree's commit; the logs
      do not say whether a built tree was clean, so a repeat is a rebuilt
      commit, clean or not. Script `build-count.sh`, log `build-count.log`
      (under `buildtime-impl-lot2-logs/fold-review/`). The advisor's-record
      entry stays with the master's ledger item.

## 7. Docs

- [x] 7.1 `DEVELOPMENT.md`, "The lane caches": the one clone layout; the
      seed's two verbs, who runs them and when; what invalidates it; the
      web gate and its two variables; `dev web types`; one fill after a
      Go upgrade.
      (Lot 1 wrote the section: the shared Go cache and the web gate.
      The layout, the seed and `dev web types` are lot 2's.)
      (Lot 2: the layout, the check, the seed, `dev web types`.)
- [x] 7.2 `.agents/skills/lane-worker/SKILL.md`: the export line reads
      `GOFLAGS="-p=4 -trimpath" GOMAXPROCS=4`; the by-hand web build
      goes under `compile-slot.sh --web`; `dev web types` for the type
      check; never `--force` and never `rm -rf node_modules/.tmp` in a
      lane's script.
      (Lot 1: the export line and the by-hand build under `--web`.)
      (Lot 2: `dev web types`, no `--force`, no `rm -rf`.)

- [x] 7.3 `.agents/skills/lane-master/SKILL.md`: the same export line;
      a lane's clone is `$TMPDIR/<name>` itself and gets `apply` at its
      creation; each landing train runs `make`.
      (Lot 1: the export line.)
      (Lot 2: the layout with `apply`, `make` at each train. The master's own
      process texts: a proposed fold in the lane's handoff.)

## 8. Acceptance

- [x] 8.1 The design's section 9 filled in: each row's after number, its
      load and its log.
      The web rows; lot 1 filled the Go rows.
- [x] 8.2 The bundle: the same files with the same sha256 as 0.2, both
      sides built by `vite build` with one hand-written
      `web/.buildstamp.json` (the recipe stamps the commit and the time)
      and compared with the generation date cut from line 4 of
      `third-party-notices.txt`, which every build writes anew. Both
      lists and their `cmp` in `bundle-sha256.log`. `git diff --stat`
      over `web/src` empty.
      `bundle-sha256.log`: identical; `git diff --stat` over `web/src` empty.
- [x] 8.3 The gates: the focused packages, the web suite once, `dev
      lint` once at the end, `openspec validate improve-build-time
      --strict`, the vocabulary, the typos count.
      (Lot 2: `pkg-devtool.log`, `web-vitest.log` (rc 0, quiet),
      `dev-lint.log` (one gosec finding in the new test, fixed:
      `dev-lint-devtool.log`), `openspec-validate.log`, `vocabulary.log`,
      `typos.log`, `land-check.log`.)
- [x] 8.4 The code review (A9, by mutation).
      `code-review-improve-build-time-lot1.sonnet.md` and
      `code-review-improve-build-time-lot2.sonnet.md`, under `_work/briefs/`.

## 9. At the landing (the master's)

- [x] 9.1 MOVED to the ledger item of this landing (it follows the push):
      the first `make` on the landed commit, `apply` added to the way the
      master creates a clone, and to each running clone that has no cache.
- [x] 9.2 BLOCKED, carried to the ledger with the proposal's wording: "may
      reviewers, evidence pairs and journey rebuilds build the web app
      without the type check?" The owner has not answered; it opens its own
      change.
