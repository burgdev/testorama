# Design: improve-build-time

R1 to R7 are the master's rulings on the advisor's record. "The probe"
is that record; "this lane" marks a number measured while this design
was written (logs under `~/.tmp-ci/buildtime-spec-logs/`, load 2 to 4).

## 1. Facts the design rests on

F1. `vue-tsc -b` compares the cache file's timestamp with the
timestamps of the project's root files and its configuration, and
nothing else. It opens a file only when that file is newer than the
cache (TypeScript 5.9.3, `getUpToDateStatusWorker`). A file a root file
imports is not a root file: the test project reads 406 files of `src`
that it never dates. Five wrong passes follow:

| How | Result |
|---|---|
| a seed copied with a new timestamp over a tree with an error | passed in 0.3 s (the probe) |
| a file with a type error, given back its old timestamp (`cp -p`) | passed in 0.5 s (this lane) |
| a dependency upgraded: its types are not root files | passed (the spec review, on a small project) |
| a plain edit under `src` that breaks only a spec's types | passed in 17.7 s (the spec review, this tree) |
| an edit made while a check that rewrites the cache runs: the cache is written at the END and is the newer one | passed (the spec review, on a small project) |

F2. With the cache's timestamp set to the epoch, the project's tsconfig
counts as newer too, and that is what makes the check build the whole
program and compare every file's contents, imports included. A cache
only older than the root files is not enough: they match by content and
the project counts as up to date (the second review, on a small
project). At the epoch the planted error of the second row was caught in
35 s (this lane), the seeded clone's in 27 s (the probe).

F3. A green check that finds nothing changed does NOT rewrite the cache
file, so its timestamp stays at the epoch and the next check pays
again: 17.0 s, then 19.8 s, on an untouched tree (this lane). The probe
did not see this. Section 2, step 3 answers it.

F4. A file's change time (ctime) cannot be set back by `cp -p`, `touch
-d`, `mv` or `tar`. Asking which files changed after the cache while
carrying an older timestamp took 11 ms over `src` and `tests`, and
named the planted file (this lane).

F5. The cache's version stamp holds the relative path from `web/` to
the real `node_modules`. A cache from another layout is rejected whole:
a cold check, never a wrong one (the probe).

F6. Under `-trimpath` the compiler's file names are module paths, not
directories. `runtime.Caller` then finds no file on disk.

## 2. The type check (R1)

`"incremental": true` goes into `tsconfig.app.json` and
`tsconfig.vitest.json` (`tsconfig.node.json` is `composite`, so it is
incremental already). The caches stay where TypeScript puts them,
`web/tsconfig.*.tsbuildinfo`: git-ignored, one set per clone, never in
the shared `node_modules`.

`web/package.json`'s `check` becomes `node scripts/type-check.mjs`, and
`build` becomes that followed by `vite build`, so no entry point,
by hand or by recipe, misses the guard. The wrapper is Node, not a
shell script: `docker/Dockerfile.ui` builds on an image without bash.
It works on the directory it is run in. The check's START is read
first, before the guard looks at any file: read after it, an edit made
between the two is older than the stamp and is never seen.

1. **Guard.** It sets EVERY cache's timestamp to the epoch when either
   holds: the caches do not all carry the same time, or one is there
   and another is missing (a red or killed check, or `vue-tsc` run past
   the wrapper, wrote only some of them); or
   anything changed after them by its change time: a file OR A DIRECTORY
   under `src`, `tests` or `scripts` (a deleted file shows only in its
   directory; a spec may import from `scripts`),
   another input a tsconfig names, `package.json`, `pnpm-lock.yaml`, the
   installed `node_modules/.pnpm/lock.yaml` (through the link), a
   tsconfig. All caches, never one: an edit under `src` is the test
   project's input too, and only the epoch makes that project look. It
   prints one line saying why: the first such file, or, without looking
   for one, that a cache is missing, differs in time or stands at the
   epoch. Contents then decide.
   The installed lockfile is compared by CONTENT (pnpm 10.28.2 rewrites
   it at every install; its hash at a green check's start is recorded
   beside the caches), and a file a cache lists as read outside those
   directories is looked at too.
2. **Check.** `vue-tsc -b` with the caller's arguments, its output and
   exit code passed through. `--force` reads no cache; the guard is
   skipped.
3. **Stamp.** After a GREEN check, every cache takes the check's START
   time, one that check has just rewritten included. It is sound: every
   file was just compared by content, and a file edited during the check
   is newer than the start, so the next check looks at it. A red check
   stamps nothing: its caches differ in time, and the next check reads
   contents. Nor does a run given any argument but `--force`: `--dry`
   exits 0 and has checked nothing.

The cost of a false alarm (a `chmod`, a clone copied with `cp -a`) is
one content check, about 20 s. No alarm is ever a wrong pass. An edit
costs the content check too, in both projects: more than the probe's
18 s, which had left the test project unchecked (section 9).

## 3. The seed (R1)

`scripts/web-types-seed.sh` has two verbs.

- **`make`**, run by the lander once per landing train, in a clone of
  the settled layout at the landed commit: it refuses a tree with
  changes under `web/`, runs the forced check through the web gate, and
  only when that is green writes one archive of the three caches,
  naming the commit inside, by a rename (a reader never sees half a
  file). `make` IS a forced check, so a lander whose check clone has
  the settled layout pays for one, not two.
- **`apply <clone>`**, run at clone creation, after `web/node_modules`
  is in place: it unpacks the archive for that clone's key and sets the
  three timestamps to the epoch. It never replaces a cache that is
  there. With no archive for the key it prints why and exits 0: the
  first check is cold, as today.

**The key** is the relative path from `web/` to the real `node_modules`,
the TypeScript version and the vue-tsc version. Archives live under
`$TMPDIR/testorama-web-types-seed/`, or
`TESTORAMA_WEB_TYPES_SEED_DIR`.

**One layout, settled:** a lane's clone is `$TMPDIR/<name>` itself, its
`web/node_modules` linked to the worktree's. `$TMPDIR/<name>/repo` is
retired (on the box today: 9 directories of that form, 218 with `web/`
at their root). A clone with its own install has another key and simply gets no
seed.

**What invalidates it:** another TypeScript or vue-tsc, another layout,
changed Vue compiler options (all: a cold check). A changed source file
costs that file and its importers. A stale seed is slower, never wrong.

**What lane scripts stop doing:** `vue-tsc -b --force`, which discards
the cache, and `rm -rf node_modules/.tmp`, which holds no cache of ours
and, through the link, reaches into every lane's install. `--force`
stays in two places: `make`, and the web leg of `_check-committed-full`
(`pnpm run check --force`), the train's check.

## 4. `-trimpath` (R2)

It lives in the devtool, in `compileCapFor` (`cmd/devtool/cap.go`),
beside `-p`: added to the child's GOFLAGS unless the caller's already
holds a `-trimpath` entry in any spelling (`-trimpath=false` is the
caller's word and stands).

- A caller whose GOFLAGS already holds `-p` still gets it. Every lane
  exports `GOFLAGS=-p=4` today, and today's code sets nothing then.
- `--uncapped` keeps it: it is no cap, and dropping it would make the
  quiet window compile a second set of packages.
- The printed line becomes `'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just
  testf . ./internal/db`.
- The recipes and CI are untouched; the release builds pass the flag
  already. A lane that must call `just` directly exports `-p=4
  -trimpath`; the skill's line says so.

**Four helpers, not two, find the tree through the compiler's file
names.** The probe named the first two. The others show only in a tree
that holds a built web bundle, and the probe's tree had none.

| Site | Under the flag |
|---|---|
| `TestEveryTestEnvClosesItsServer` | red |
| `TestRemoteImportBatchFilesNotSetInProduction` | red |
| `moduleRoot` (`cmd/testorama-srv`), read by `overlayJSON` and `TestSrvClosureGuard` | red with a bundle present, green without the flag (this lane, both sides on one tree) |
| `jsSandboxBinary` (`internal/server`) | by reading: its overlay names no real file, so its binary silently embeds the bundle |

Each takes its directory from the working directory, which `go test`
sets to the package's. `askingRoot` (`internal/server`) reads only base
names and stays. A static pin keeps a fifth from arriving, since CI
runs without the flag and would not see it.

**Before the flag is adopted**, the whole Go suite runs once with it,
in a tree with the web bundle built, in the quiet window: a task with
its log named.

**The price:** one fill of the cache, 3:35 for `internal/server`, now
and after each Go upgrade; and panic traces in test logs name
`github.com/burgdev/testorama/...` instead of a clone's path.

## 5. The web gate (R3)

### 5.1 Where it lives

`scripts/compile-slot.sh` gains a leading `--web`. One script keeps one
wait loop, one holder line and one opt-out. A `--web` run needs three
things at once:

1. the one web slot (`testorama-web-slot.1`, beside the compile slots);
2. 6 GB available (`MemAvailable` in `/proc/meminfo`);
3. one of the two compile slots, as a web build takes today.

**All or nothing.** Once a second it tries all three IN THAT ORDER, and
gives back the web slot when the memory or a compile slot is missing.
The compile slot is asked last, so it is never taken and given back. It
holds nothing while it waits, so it cannot deadlock with a Go gate, and
a web build waiting for memory never keeps a Go test out.

Rejected: a web build outside the two compile slots. That would allow
three heavy gates at once, against A11, on a box the probe found short
of CPU.

"Go tests keep the two slots" therefore reads as today: both are open
to them, and a web build takes at most one. Today two web builds can
take both.

### 5.2 The memory rule

- Asked at the start only. The gate does not watch a running build.
- The floor is 6 GB, or half the machine's memory when that is less: a
  small laptop must not wait for ever. `TESTORAMA_WEB_MIN_GB` sets
  another whole number; `0` turns it off; anything else exits 2.
- Not asked under CI (the runner is the job's alone) or where
  `/proc/meminfo` does not exist.
- There is no timeout: the wait ends on a fact, like the slot's. The
  waiter prints one line naming what is missing (the web slot's holder,
  the memory available and needed, or the compile slots' holders), and
  another only when the REASON changes, never for each new number.

`TESTORAMA_COMPILE_SLOTS=0`, the quiet window, turns the whole gate
off, memory included. A `--web` command inside a slot runs at once, as
any nested command does.

### 5.3 Who takes it

| Call site | Today | After |
|---|---|---|
| `_web-build` | compile slot | `--web` |
| the type check in `_web-test` | nothing | `--web` around that step alone; the suite runs outside it |
| the type check in `_check-committed-full` | nothing | the same, with `--force` |
| the four evidence-pair scripts' web build, and `capture-before` of `web/tests/journey/viewer-cookie-recipe.sh` | compile slot | `--web` |
| `build` and `check` in `web/justfile` | nothing | `--web`, with the root justfile's TMPDIR, so the slot is the same one |
| `_web-types`, `dev web types` (new) | `vue-tsc` by hand, no slot | `--web`, no install |

The evidence scripts build in the clone they are given, whose own
`compile-slot.sh` may predate `--web` and refuse it (exit 2). They call
the script of the tree they run from (`$RECIPE_ROOT`, or `$ROOT` in the
cookie recipe), never the clone's.

`dev web types` gives a lane with a linked `node_modules` a gated type
check: `dev web build` refuses such a clone, so those lanes run
`vue-tsc` by hand today.

### 5.4 The kernel's choice

The script writes 900 to its own `oom_score_adj` before it runs the
command, on every path, the quiet window's included; the children
inherit it. A higher value already set stays. Where the file cannot be
written nothing is printed and the command runs. It covers what goes
through the script: focused Go tests, lint, builds, type checks. The
web suite and the race batteries do not, and stay as they are.

### 5.5 The web suite's workers

`scripts/web-workers.sh`, with `TESTORAMA_WEB_WORKERS` unset and no CI:
when the one-minute load is above 12, four (or half the cores, if that
is fewer); else half the cores, ten on this box. The variable still
wins, CI keeps its width, a machine without `/proc/loadavg` counts as
unloaded. `just` reads the number once, when it starts: `just check
web` and `dev web vitest` read it just before the suite; `just check`
reads it before the race battery, and keeps that reading.

## 6. vue-tsc (R4)

| Version | Published | Peak of `-b`, both projects | Note |
|---|---|---|---|
| 3.4.2 (ours) | 2026-12-16 | 3.55 GB | |
| 3.4.4 | 2026-12-20 | not measured | stable Volar 2.4.35; the `-b` memory fix came in 3.4.3 |
| 3.4.5 | 2026-12-26 09:02 UTC | 2.39 GB, clean | on a Volar alpha (2.5.0-alpha.3) |

The rule: measure 3.4.4 first, and take it when its peak is 2.4 GB or
less. Take 3.4.5 instead only if 3.4.4 is above that and a run of 3.4.5
on our tree is as clean and at 2.4 GB or less. A tie goes to 3.4.4, the
one on a stable dependency. When neither gets there, 3.4.2 stays and
the number is recorded.

3.4.5 is inside the repository's 48 hour cooldown
(`minimumReleaseAge`) until 2026-12-28 09:02 UTC. No exclusion is
written for it. This change lands on 3.4.2; the follow-up
`upgrade-vue-tsc` measures 3.4.5 from that date. A bump changes the
seed's key, so until its landing's `make` a new clone's first check is a
full one; the shared install it changes is every running lane's, so the
master picks the moment.

## 7. The count (R5)

A script outside the repository reads the lane logs of the last four
days: for each web build, the git tree hash of `web/` at its commit and
whether the tree was clean. The record gets four numbers: builds,
builds whose tree could be read, builds that repeat an earlier clean
tree, distinct trees. No code follows here.

## 8. Risks

| Risk | Guard |
|---|---|
| a file restored with an old timestamp after a mutant (`cp -p`) passes unread | the wrapper's guard (section 2); the train's `--force` behind it |
| a seed with a wrong state is copied to every clone | `make` runs `--force` on a clean tree and writes only on green |
| someone runs `vue-tsc -b` directly, past the wrapper | the skill names `dev web types`; the train's `--force` behind it |
| a web gate waits long on a box short of memory | the line names the reason and the number; `TESTORAMA_WEB_MIN_GB` |
| a `--web` command nested in a plain slot skips the web gate | the pin on the call sites (section 10); by hand it stays possible |
| memory is taken after the gate opened | not guarded; `oom_score_adj` decides who ends |

## 9. Acceptance: before and after

Wall times are recorded in the change's log with the load beside them,
never asserted by a test (the strategy's L3). "Before" is the probe's
unless marked.

| What | Before | After, to be shown |
|---|---|---|
| type check, warm clone, nothing changed | 3:16, 3.5 GB | 2 s or less, 0.2 GB (0.33 s, 0.15 GB: this lane). Measured: 0.4 to 0.8 s, 0.14 GB; before at this base 2:10 at load 7 to 9 |
| the same, one leaf component edited | 3:16 (a full check) | 30 s or less at load under 5 with no compile beside it, 2.7 GB (20 to 22 s, 2.5 GB; 54 s beside a Go compile: the spec review). Measured: 23 to 30 s at load 5, 2.6 GB, other lanes compiling; one run 44 s at load 4 |
| type check, new clone with the seed | 1:34 to 4:22, 3.5 GB | 30 s or less at load under 8, 2.7 GB (17 to 20 s, 2.4 GB). Measured: 19 s at load 5, 2.5 GB |
| the second check in that clone, nothing edited | 17 to 20 s without the stamp (this lane) | 2 s or less. Measured: 0.4 s |
| full check (`--force`) | 1:00 to 1:34 at load 4 to 14, 3.5 GB | the same time, 2.4 GB or less with R4 (3.5 GB, recorded, when neither version gets there). Measured with 3.4.2: 2:31 at load 9, 3.54 GB (before: 2:27 at load 9, 3.54 GB). 3.4.4: 2.60 to 2.62 GB, not taken; 3.4.5 owed |
| first `internal/server` test in a new clone | 1:48; 62 s at load 5 (lot 1, at the base) | 15 s or less (6 s: the probe). Measured: 8 s at load 9 |
| the first fill, and after a Go upgrade | not applicable | 3:35, once, recorded. Measured: 2:31 at load 6 to 9 |
| type checks and web bundles at once, machine-wide | no limit on checks, two builds | one (lot 1: P10; the evidence scripts' builds join in lot 2: P14) |
| the web bundle | as built at the base | the same files, the same sha256, the build stamp held equal and the notices' generation date left out. Measured: 217 files, identical |

## 10. The pins

Harness: Go tests in `cmd/devtool` that run the shell scripts directly
in a private slot directory (the shape of `compile_slot_test.go`), and
one vitest spec, `web/tests/typeCheckCache.spec.ts`, that runs the real
wrapper and the real vue-tsc on a small project in a temporary
directory: the app and test configurations, two sources, and a spec
that imports one of them. The probes of load and memory read a file named by a
variable the tests set.

| Pin | Reds under the mutant |
|---|---|
| P1 a type error under its old timestamp is caught; so is a plain edit, and a deletion, under `src` or `scripts` that breaks only a spec | the guard dropped; the guard reading timestamps instead of change times; only the older-timestamp case guarded; the directories left out; `scripts` left out |
| P2 a changed lockfile makes the next check read contents | the lockfile left out of the guard |
| P3 the second check after an epoch cache reads no contents | the stamp dropped |
| P4 a red check and a `--dry` run stamp nothing; an edit made during a check that rewrites the cache, or between its guard and its `vue-tsc`, is seen by the next; so is one made during a first check killed after one cache | the stamp on every exit; the stamp at the END time; the stamp only on a cache older than the start; the START read after the guard; a missing cache not counted; `--dry` stamped |
| P5 both tsconfigs are incremental, and `check` and `build` go through the wrapper | either flag or either script reverted |
| P6 `apply` leaves the epoch, keeps an existing cache, exits 0 on an unknown key | a plain copy; an overwrite; a failure on a missing seed |
| P7 `make` refuses a dirty `web/` and writes nothing on a red check | either condition dropped |
| P8 `-trimpath` is there with a caller's `-p`, under `--uncapped`, once, and never over the caller's `-trimpath=false` | the early return on `-p`; the flag stripped with the cap |
| P9 no test outside a named list calls `runtime.Caller` for a path | one of the four helpers reverted |
| P10 two `--web` runs: the second waits, naming the holder, while a Go gate still gets a slot | the web slot dropped; the waiter keeping a compile slot |
| P11 short memory: a `--web` run waits with the number on its line, a plain run starts; memory back, it starts | the memory test dropped; asked of every run |
| P12 the slot's child reads 900 from its own `oom_score_adj`, a higher value kept | the write dropped; an unconditional write |
| P13 load 12.00 gives half the cores, 12.01 gives four, the variable and CI win over both | `>=` for `>`; the load read before the variable |
| P14 every recipe or script line that builds or checks the web app goes through `--web`, read from both justfiles, `scripts/` and `web/tests/journey/`; an evidence script calls its own tree's slot script | one call site back on the plain slot; one back on the clone's script |

## 11. The zone

Every file this change may touch:

- `web/tsconfig.app.json`, `web/tsconfig.vitest.json`,
  `web/package.json`, `web/pnpm-lock.yaml`
- new: `web/scripts/type-check.mjs`, `web/tests/typeCheckCache.spec.ts`,
  `scripts/web-types-seed.sh`
- `scripts/compile-slot.sh`, `scripts/web-workers.sh`
- `scripts/declared-pair.sh`, `scripts/git-link-evidence-pair.sh`,
  `scripts/packs-evidence-pair.sh`, `scripts/projects-repo-key-pair.sh`,
  `web/tests/journey/viewer-cookie-recipe.sh`: the slot's line and its
  comments only
- `web/justfile`: `build` and `check`
- `justfile`: `_web-build`, `_web-test`, `_check-committed-full`'s web
  leg, the new `_web-types`, and the comments on `web_workers` and the
  slot
- `cmd/devtool/`: `cap.go`, `delegates.go`, `registry.go`, `help.go`,
  `exec.go` (the label's comment),
  their tests, `compile_slot_test.go`, `web_workers_test.go`, and new
  test files for the seed and P9
- `internal/server/env_close_law_test.go`, `routes_remoteimport_test.go`
  and `it_detectors_test.go`; `cmd/testorama-srv/srv_test.go`: the four
  helpers only
- `.agents/skills/lane-worker/SKILL.md`: the export line, the by-hand
  build's lines, `dev web types`, the two things lane scripts stop doing
- `.agents/skills/lane-master/SKILL.md`: the export line; the clone's
  one layout with `apply` at its creation; `make` at each landing train
- `DEVELOPMENT.md`: a new section, "The lane caches"

**The size:** about 35 files outside `openspec/`, so the change lands in
two lots, each alone and each with its own review:
- **Lot 1, Go and the web gate** (tasks 1, 4.1, 4.2, 4.4, the recipe
  and cookie-script sites of 4.3, and of 7 the export line, the by-hand
  build under `--web` and the gate's part of `DEVELOPMENT.md`): the four
  helpers, `cap.go`, `compile-slot.sh`, `web-workers.sh`, both
  justfiles' web gates, P8 to P14. 19 files outside `openspec/`.
- **Lot 2, the web type check** (tasks 2, 3, 5, 8.2, the rest of 4.3 and
  of 7): the other files, the four evidence-pair scripts, `_web-types`
  and `dev web types` among them. The tsconfigs, the wrapper and the
  seed share the recipes' lines, so they do not split further.
The gate moved to lot 1 by the master's ruling of 2026-12-26: it protects
the box now and does not depend on lot 2's cache.
Each lot reads its before numbers (0.2), fills its own rows of section 9
(lot 1 the two Go rows and its part of the machine-wide row), and passes
8.3 and 8.4 by itself. The count
(tasks 6) belongs to neither and may run at any time.
The change stays open until lot 2 lands; the deltas apply then.

`AGENTS.md` is not in it: A9 and A11 stay true as written.
