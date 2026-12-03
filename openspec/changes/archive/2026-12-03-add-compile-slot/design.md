# Design: add-compile-slot

## 1. The readings (2026-12-03)

- Load 52 on 20 logical cores with five lanes in compile-heavy gates;
  the box reset at 14:45 and 16:18.
- The race battery already takes a machine-wide slot
  (`~/.tmp-ci/testorama-race-slot.{1,2}`, `flock -n`): the shape to copy.
- The devtool delegates to the just recipes (`cmd/devtool/delegates.go`)
  and prints `--quiet` tails or `--json` results.
- `just dev test . ./internal/db --dry-run` prints `just testf
  . ./internal/db` today: no environment is shown (`runRecipePlan.label`
  prints only the just argv).

## 2. Rulings

R-C1. THE SLOT. Two slot files, `testorama-compile-slot.1` and `.2`,
under the slot directory `${TESTORAMA_COMPILE_SLOT_DIR:-$TMPDIR}` (the
justfile's). A script `scripts/compile-slot.sh <cmd> [args...]` takes
whichever slot is free: a `flock -n` over both slots, asked again once
a second (the race slot's loop, justfile:493-525; the wait ends on a
fact, law L2). The holder writes its pid into the slot file. A waiter
prints ONE line when it starts waiting, naming each holder's pid
(`compile-slot: waiting: both slots taken (slot 1: holder N; slot 2:
holder M); taking whichever is released first`), and one line when it
takes a slot. No FIFO order is promised: flock has none.

It takes a slot on a descriptor opened `<>` (never truncated, never
removed: the inode is the slot), exports `TESTORAMA_COMPILE_SLOTS=0`,
and `exec "$@"`. The descriptor is inherited, so the slot frees when
the command's whole tree ends. With `TESTORAMA_COMPILE_SLOTS=0` it
execs at once. Without `flock` on PATH it prints one line and runs
unslotted (`just build` is the cold contributor's first recipe; macOS
has no flock). `testf`, `lint`'s script run, `build` and `_web-build`
run inside it. The call sites, exactly:
- testf (justfile:861): `bash scripts/compile-slot.sh go test -race -count=1 -run '{{ RUN }}' -timeout {{ TIMEOUT }} {{ PKG }}`
  (PKG keeps its deliberate word split).
- lint (justfile:911 and :914): `bash scripts/compile-slot.sh bash scripts/lint-baseline.sh check`;
  the reduced leg `bash scripts/compile-slot.sh go vet ./...`.
- build (justfile:73-76): each `exec just _build-X` becomes
  `exec bash scripts/compile-slot.sh just _build-X`. The `_build-*` recipes stay
  unslotted, so `_ci`'s `_build-thin` dependency takes none.
- _web-build: its body moves verbatim to `_web-build-steps`, and `_web-build` becomes
  `bash scripts/compile-slot.sh just _web-build-steps`. One take covers the pnpm build and
  the go build.

The slot never nests: a recipe already inside the slot calls its
children with the variable set to 0 (the script's export). No recipe
holds a race slot and a compile slot at once (the `_ci` order lint →
_test-tier2 → build is sequential); the two lock families never order
against each other. Today nothing could take the slot twice:
`golangci-lint` (lint-baseline.sh:205) and `go build` are binaries, not
just re-entries; the build dispatcher execs `_build-*`, which are
unslotted; `_ci` (:1173), `_ci-release` (:1226-1238) and
`_check-committed-full` (:2273) call lint, build and _web-build one
after another, never inside each other. The exported `0` is the guard
for the future.

The slot is held for the wrapped command's whole life: a `testf` holds
it while its tests run, not only while it compiles (the owner's ruling
counts the four gates, not their compile phases). The race batteries
(`_test-tier2`, `_test-full`) take no compile slot; they hold a race
slot, and they run in the quiet window. Worst case on the box: two
compile slots plus two race slots.

`TESTORAMA_COMPILE_SLOTS=0` turns it off (the master's quiet window);
CI keeps the slot on, since an ephemeral runner's slots are always
free: every workflow job runs on `ubuntu-latest` (an ephemeral VM, one
job per VM, a fresh `$HOME/.tmp-ci`, util-linux `flock` present) and
the recipes run one after another (`just check`, ci.yaml:75; `just
release`, :91), so no task edits a workflow.

This supersedes add-test-strategy's 'WHAT STAYS UNLOCKED … `just
testf`' by the owner's ruling of 2026-12-03. L6's saturation promise is
about correctness under load; the compile slot bounds the lanes' own
load, which reset the box twice. The archived requirement
(openspec/specs/ci-release/spec.md:709-710, "Tier 1 and the focused run
`just testf` SHALL take no slot") is MODIFIED by this change's delta,
and task 1 rewrites the justfile:389-390 comment.

R-C2. THE CAP IN THE DEVTOOL. `dev <cmd>` exports `GOMAXPROCS=4` unless
GOMAXPROCS is set, and appends `-p=4` to the caller's GOFLAGS unless it
already holds a `-p` entry (the caller's other flags are kept), for the
delegated recipe. `--uncapped` removes GOMAXPROCS from the child's
environment and strips every `-p` entry from GOFLAGS, the caller's own
exports included (`execOpts.Env` only appends, exec.go:114-116, so it
cannot unset today: execOpts gains the removal). The cap applies to
every delegate, `dev check` and `dev release` included; `dev check` IS
the Tier-2 battery (delegates.go:62-63 → `just check` → `_ci` →
`_test-tier2`). On the battery, the command-line `-p "$p"` (justfile:533,
:536) beats GOFLAGS, so RACE_P still sets the package width and only
GOMAXPROCS=4 bites. The master's quiet window runs `just …` directly or
`dev … --uncapped`. The justfile recipes set no cap.

What the cap means:
- `-p 4` bounds the go command's concurrent ACTIONS (compiles, links,
  vets, cgo, and the test binaries `go test` runs) to four. It does NOT
  bound a compile's own threads: each compile gets a `-c` backend width
  from a pool of 2·G + min(4,G)·p tokens, up to G each, where G is the
  go command's GOMAXPROCS. With p=1 the width is G, uncapped (go1.27
  cmd/go/internal/work/gc.go:209-253).
- `GOMAXPROCS=4` is read by every Go process the recipe starts:
  - the go command, so -p defaults to 4 and G is 4;
  - every compile, link and vet child, at four Ps each;
  - the test binaries, at four Ps; -parallel defaults to GOMAXPROCS, so
    `t.Parallel` fans out at four;
  - golangci-lint, which honours a set GOMAXPROCS (through
    automaxprocs: from memory, unverified here; the lane checks
    `golangci-lint run -v`'s maxprocs line once).
- A capped lane peaks near 4 actions × 4 Ps = 16 runnable Go threads,
  not 4. Node (vue-tsc, vite) is bound by neither; the slot is its only
  bound.
- GOMAXPROCS=4 alone already implies -p 4; `-p=4` stays for a caller
  who raised GOMAXPROCS.

The dry run and the `dev: →` line print the environment the plan sets,
before the argv: `GOFLAGS=-p=4 GOMAXPROCS=4 just testf . ./internal/db`.

Observation, not a ruling (the review's closing note): two capped lanes
peak near 32 runnable Go threads on 20 logical cores. Compiles are
mostly serial (gc.go:190-192), so that is a peak, not a steady load. If
the box still resets, the next knob is GOMAXPROCS=2 or one slot. That
is the owner's call.

R-C3. THE WRAPPERS. `dev lint` → `just lint`, with no arguments (extra
ones are refused); the fresh private cache is lint-baseline.sh's own
(:32-39). `dev sqlc` → `just sqlc` (generate); `dev sqlc diff` → `just
_sqlc-check` (orphans, the version pin, `sqlc diff`: justfile:1180-1198;
`just sqlc` takes no argument, :1263, and `just sqlc diff` would fail:
just reads `diff` as a second recipe name). `dev visual [update]` →
`just visual [update]`; it starts `_journey-serve`. `dev audit-sheets
[run] [args...]` → `just audit-sheets` with each argument as its own
argv element (the recipe's `*args` re-splits on spaces: an argument
holding a space is refused). Each is a delegate to its just recipe with
the devtool's common flags. Help: `lint`, `visual` and `audit-sheets`
under `verify`; `sqlc` under `generate` (registry.go:31 has both
groups). help_test.go:30's list gains the four names.

R-C4. THE PIN. `cmd/devtool`'s tests. The slot: A Go test in cmd/devtool
runs `bash scripts/compile-slot.sh` directly. It never goes through
just: justfile:6 exports TMPDIR unconditionally, and the real
`~/.tmp-ci` slots are held by real lanes.
- The slot directory is a private one: `TESTORAMA_COMPILE_SLOT_DIR=t.TempDir()`.
- Holders A and B hold on a fact: their command waits for a release
  file, never `sleep N`.
- Taker C's wait is asserted by its wait line appearing AND its
  command's marker file being absent.
- B is released (not A), and C's marker is polled for within a bound:
  this pins "whichever is released first".
- A fourth run with `TESTORAMA_COMPILE_SLOTS=0` starts at once.
- The test skips, naming the reason, without bash or flock.
There is no "justfile's test form" (just has none). The cap: the
exports present and overridable; the dry run's env line pinned
(`GOFLAGS=-p=4 GOMAXPROCS=4 just testf . ./internal/db`; with
`--uncapped`, no GOMAXPROCS and no `-p`). The wrappers: each delegates
to the right recipe (`--dry-run` names it).

R-C5. THE MASTER'S DISCIPLINE (the master's own rule from the beat of
19:30, taken without a ruling: `FOLLOWUPS.md:4415-4419`; the advisor's
A11 carries it and the owner's ruling on A11 is owed): the master runs
no lint or build of its own while lanes run. No code: the master's own
conduct.

## 3. Out of scope

The race battery's own arithmetic (`fix-race-battery-shape`), the
lint gate's fresh cache (`fix-lint-gate-fresh-cache`, landed).
