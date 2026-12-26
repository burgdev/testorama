# Tasks: improve-build-time

The design names the pins (P1 to P14) and the zone. Each pin is written
first and reds on the base or under its mutant; the evidence line names
the log. ONE type check or web build at a time. Implementers never
commit. Test mechanics are the implementer's. TWO LOTS, each with its
own gates, review and landing (the design's section 11): tasks 1 with
the export line of 7.2 and 7.3 first, then the rest.

## 0. Before the implementation

- [ ] 0.1 The spec review of record (AGENTS.md rule 2, A5).
- [ ] 0.2 The before numbers of the design's section 9 re-read at this
      change's base, each with its load: the type check with nothing
      changed, the full check, a new clone's first `internal/server`
      test. The base's bundle kept: its file list with sha256.

## 1. Go: the four helpers, then the flag (R2)

- [ ] 1.1 The four helpers take their directory from the working
      directory: `TestEveryTestEnvClosesItsServer`,
      `TestRemoteImportBatchFilesNotSetInProduction`, `moduleRoot`,
      `jsSandboxBinary`. Red first: each under `-trimpath`, in a tree
      with a web bundle. `jsSandboxBinary` does not red by itself: show
      its binary holds no web file.
- [ ] 1.2 P9, the static pin. Mutant: one helper reverted.
- [ ] 1.3 THE WHOLE GO SUITE ONCE WITH THE FLAG, in the quiet window the
      master names: `just web build`, then the full suite with
      `-trimpath` in GOFLAGS; the log
      `trimpath-whole-suite.log`, its totals beside the last run without
      the flag. Task 1.4 waits for its green.
- [ ] 1.4 `compileCapFor` adds `-trimpath`; P8; the labels in the cap
      tests and the help. Mutants: the early return on a caller's `-p`;
      the flag stripped by `--uncapped`.
- [ ] 1.5 Read: the first fill, then a new clone's first
      `internal/server` test.

## 2. The type check (R1)

- [ ] 2.1 `web/tests/typeCheckCache.spec.ts`: P1 to P5, red on the base.
- [ ] 2.2 `incremental` in the two tsconfigs;
      `web/scripts/type-check.mjs`; `check` and `build` in
      `web/package.json`. Show that an install with nothing to do does
      not reset the cache; if pnpm rewrites its installed lockfile each
      time, compare its content instead of its times.
- [ ] 2.3 Both images' web stages still build with the wrapper
      (`Dockerfile`, `docker/Dockerfile.ui`): by the CI image job, or by
      hand in the quiet window.
- [ ] 2.4 Read: nothing changed; one leaf edited; the full check.

## 3. vue-tsc (R4)

- [ ] 3.1 Measure 3.4.4 on our tree: a clean full check, the five
      planted errors of the advisor's record, the peak memory beside
      3.4.2's. 3.4.5 the same way, from 2026-12-28 09:02 UTC, only if
      3.4.4 is above 2.4 GB.
- [ ] 3.2 The bump by the design's rule, with pnpm, the lockfile's diff
      read. The number named in the commit's text. The master refreshes
      the shared install at a moment it picks.

## 4. The web gate (R3)

- [ ] 4.1 `scripts/compile-slot.sh --web`: the three taken together, the
      memory rule, the wait line. P10, P11. The existing slot pins stay
      green unchanged.
- [ ] 4.2 The score adjustment on every path of the script. P12.
- [ ] 4.3 The call sites: `_web-build`, `_web-test`,
      `_check-committed-full` (with `--force`), the four evidence-pair
      scripts and the cookie recipe's `capture-before` (each through its
      own tree's slot script), `web/justfile`'s `build` and `check`, the
      new `_web-types` and `dev web types`. P14.
- [ ] 4.4 `scripts/web-workers.sh`: the load. P13.
      `TestJustfileWebGatesCarryThePoolCap` stays green unchanged.

## 5. The seed (R1)

- [ ] 5.1 `scripts/web-types-seed.sh make` and `apply`. P6, P7.
- [ ] 5.2 Read, after task 3.2: one real `make`, one real clone seeded
      from it, its first check, the second check, and a planted type
      error caught.

## 6. The count (R5): a number, no code

- [ ] 6.1 The four numbers of the design's section 7, with the script's
      text, in the advisor's record.

## 7. Docs

- [ ] 7.1 `DEVELOPMENT.md`, "The lane caches": the one clone layout; the
      seed's two verbs, who runs them and when; what invalidates it; the
      web gate and its two variables; `dev web types`; one fill after a
      Go upgrade.
- [ ] 7.2 `.agents/skills/lane-worker/SKILL.md`: the export line reads
      `GOFLAGS="-p=4 -trimpath" GOMAXPROCS=4`; the by-hand web build
      goes under `compile-slot.sh --web`; `dev web types` for the type
      check; never `--force` and never `rm -rf node_modules/.tmp` in a
      lane's script.

- [ ] 7.3 `.agents/skills/lane-master/SKILL.md`: the same export line;
      a lane's clone is `$TMPDIR/<name>` itself and gets `apply` at its
      creation; each landing train runs `make`.

## 8. Acceptance

- [ ] 8.1 The design's section 9 filled in: each row's after number, its
      load and its log.
- [ ] 8.2 The bundle: the same files with the same sha256 as 0.2, both
      sides built by `vite build` with one hand-written
      `web/.buildstamp.json` (the recipe stamps the commit and the time)
      and compared with the generation date cut from line 4 of
      `third-party-notices.txt`, which every build writes anew. Both
      lists and their `cmp` in `bundle-sha256.log`. `git diff --stat`
      over `web/src` empty.
- [ ] 8.3 The gates: the focused packages, the web suite once, `dev
      lint` once at the end, `openspec validate improve-build-time
      --strict`, the vocabulary, the typos count.
- [ ] 8.4 The code review (A9, by mutation).

## 9. At the landing (the master's)

- [ ] 9.1 The first `make` on the landed commit, `apply` added to the
      way the master creates a clone, and to each running clone that has
      no cache.
- [ ] 9.2 The owner's answer on the proposal's optional section: BLOCKED
      until given; it opens its own change.
