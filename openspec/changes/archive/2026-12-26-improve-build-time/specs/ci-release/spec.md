## MODIFIED Requirements

### Requirement: The compile budget

The devtool SHALL cap each command's compile at four workers by
default: `GOMAXPROCS=4` unless GOMAXPROCS is set, and `-p=4` appended
to the caller's GOFLAGS unless it already holds a `-p` entry (the
caller's other flags are kept), on every delegate, `dev check` and
`dev release` included; it SHALL add `-trimpath` to the child's GOFLAGS
unless the caller's already holds a `-trimpath` entry in any spelling,
whether or not the caller holds a `-p` entry and under `--uncapped`
too, so that every clone on the machine shares one set of compiled
packages; `--uncapped` SHALL remove GOMAXPROCS from the
child's environment and strip every `-p` entry from GOFLAGS, the
caller's own exports included; the dry run and the `dev: →` line SHALL
print the environment the plan sets, before the argv. The recipes
`testf`, `lint`, `build` and `_web-build` SHALL take a machine-wide
compile slot of two before they compile, holding it for the wrapped
command's whole life, taking whichever slot is released first when both
are taken, and printing one line that says it waits and names the
holders' pids; a command already inside the slot SHALL give its
children no slot. `TESTORAMA_COMPILE_SLOTS=0` SHALL turn the slot off
(the master's quiet window); CI keeps the slot on, since an ephemeral
runner's slots are always free.

A type check of the web app and a web bundle SHALL also take the one
machine-wide web slot, and SHALL start only with 6 GB of memory
available, or half the machine's memory when that is less
(`TESTORAMA_WEB_MIN_GB` sets another whole number, `0` turns the memory
rule off, any other value is refused before anything runs). The web
slot, the memory and a compile slot SHALL be taken together or not at
all: a waiter SHALL hold none of them, so a web gate that waits never
keeps a Go gate out. The waiter SHALL print one line naming what is
missing, and another only when the reason changes. The memory rule
SHALL not apply under CI or on a machine that does not report its
available memory. Every recipe and script of the repository that builds
or type-checks the web app SHALL go through this gate, `dev web types`
(the type check alone, with no install) included.

A command run through the slot script SHALL carry an `oom_score_adj` of
at least 900, its children included, so the kernel ends a build before
it ends the session that started it; where the value cannot be set the
command SHALL run all the same.

#### Scenario: Three lanes compile at once
- **WHEN** a third compile-heavy gate starts while both compile slots
  are held
- **THEN** it prints one line that it waits, naming the holders' pids,
  and takes whichever slot is released first

#### Scenario: The second slot frees first
- **WHEN** a waiter waits and slot 2's holder ends
- **THEN** it takes slot 2 at once

#### Scenario: A gate inside the slot
- **WHEN** a slotted command starts a just recipe that is itself slotted
- **THEN** the child takes no slot (`TESTORAMA_COMPILE_SLOTS=0` is
  exported)

#### Scenario: The cap is visible
- **WHEN** `dev test . ./internal/db --dry-run` runs
- **THEN** it prints `'GOFLAGS=-p=4 -trimpath' GOMAXPROCS=4 just testf .
  ./internal/db`; with `--uncapped` it prints no GOMAXPROCS and no
  `-p`, and keeps `-trimpath`

#### Scenario: The quiet window
- **WHEN** the master runs the battery with `TESTORAMA_COMPILE_SLOTS=0`
- **THEN** no gate waits for a compile slot; a run through the devtool
  stays capped unless `--uncapped` is given

#### Scenario: A lane that exports its own width
- **WHEN** a lane exports `GOFLAGS=-p=4` and runs `dev test`
- **THEN** its `-p=4` is kept and `-trimpath` is added beside it

#### Scenario: A new clone's first Go test
- **WHEN** another clone has compiled the same sources through the
  devtool and a new clone runs its first `dev test`
- **THEN** the packages come from the shared cache and are not compiled
  again

#### Scenario: Two web builds at once
- **WHEN** a web build runs and a second lane starts a type check
- **THEN** the second waits, its line naming the web slot's holder, and
  a Go gate started meanwhile takes the free compile slot

#### Scenario: Memory is short
- **WHEN** a type check asks to start with 4 GB available
- **THEN** it waits, its line naming the memory available and the 6 GB
  it needs, holding no slot; it starts once the memory is there

#### Scenario: The box runs out of memory
- **WHEN** a slotted build is running and the kernel must end a process
- **THEN** the build's processes carry a score adjustment of at least
  900 and are preferred over the session that started them

### Requirement: The web gates cap the vitest pool

Every recipe that runs the web unit suite SHALL pass the vitest pool's width
to the engine (`--maxWorkers`) — `just test`'s web slice, `_web-vitest`,
`_web-test` and `_check-committed-full`'s web leg alike — read from one
script: the `TESTORAMA_WEB_WORKERS` value when it is set (a positive
integer, read base ten; any other value refused before any test runs, naming
the variable), else, when the machine's one-minute load is above 12, four or
half the cores, whichever is fewer, else half the machine's cores, never
fewer than one; under CI
with the variable unset, the width SHALL be the engine's own run-mode
default (the cores less one, never fewer than one), since an ephemeral
runner shares nothing, whatever its load. A machine that does not report its
load SHALL count as unloaded. The devtool's `--uncapped` SHALL not lift this cap:
the variable is its only door.

#### Scenario: Two lanes run the web gate at once
- **WHEN** two lanes run `just check web` on a twenty-core box with
  the variable unset and a load of 12 or less
- **THEN** each vitest pool counts ten workers, and the line the lane's
  timing reading rests on is not voided by the other's

#### Scenario: A lane widens the pool by hand
- **WHEN** `TESTORAMA_WEB_WORKERS=3 just check web` runs
- **THEN** the pool counts three workers

#### Scenario: A refused width
- **WHEN** `TESTORAMA_WEB_WORKERS=abc just check web` runs
- **THEN** the recipe exits before any test runs, naming the variable
  and the value

#### Scenario: CI keeps its time
- **WHEN** CI runs `just check` on a four-core runner with the
  variable unset
- **THEN** the pool counts three workers, the engine's own default

#### Scenario: The box is loaded
- **WHEN** `just check web` starts on the twenty-core box at a load of
  15 with the variable unset
- **THEN** the pool counts four workers; with
  `TESTORAMA_WEB_WORKERS=8` it counts eight

## ADDED Requirements

### Requirement: The web type check is incremental and never trusts a timestamp

The web app's type check SHALL reuse the result of the clone's last
check and look again only at what changed, whether it runs alone
(`pnpm run check`) or as the first half of `pnpm run build`. The cache SHALL live in the clone,
never in a `node_modules` that clones share.

A check SHALL never pass on the strength of a timestamp alone. When any
input of any project changed on disk after the last green check started
(edited, added, deleted or replaced, whatever modification time it
carries), or when the lockfile, the installed dependencies or a
TypeScript configuration did, the check SHALL compare contents in every
project, the test project's imports from `src` included, and SHALL
print one line saying why: the first changed file, or, where the caches
themselves cannot be trusted (one is missing, their times differ after
a check that did not end green, or all stand at the epoch), that
instead, naming no source file. After a green check the cache SHALL
count as fresh from the moment that check started, before it looked at
any file, also when the check rewrote it; after a red or an interrupted
one, or a run that checked nothing (`--dry`), it SHALL not.

`--force` SHALL read no cache. The landing train's committed-tree check
SHALL use it; a lane's own checks SHALL not need it.

#### Scenario: Nothing changed
- **WHEN** a lane runs the type check twice with no edit between
- **THEN** the second run reads no source file's contents and is green

#### Scenario: A mutant is restored with its old timestamp
- **WHEN** a file with a type error takes the place of a checked file
  and carries that file's old modification time (`cp -p`)
- **THEN** the next check compares contents and fails naming the error

#### Scenario: A source edit breaks only a spec
- **WHEN** an export under `web/src` that only a spec imports is
  renamed or its file deleted, and no spec is edited
- **THEN** the next check fails naming the spec

#### Scenario: A dependency changed
- **WHEN** the lockfile or the installed dependencies changed after the
  last green check and no source file did
- **THEN** the next check compares contents and reads the new types

#### Scenario: An edit lands while the check runs
- **WHEN** a check that rewrites the cache is running and a file is
  edited after the check has read it and before it ends green
- **THEN** the next check looks at the file

#### Scenario: A check is killed half way
- **WHEN** a clone's first check is killed after it wrote one project's
  cache and before the others, and a file was edited while it ran
- **THEN** the next check compares contents in every project

#### Scenario: The train's check
- **WHEN** `just check committed-full` reaches its web leg
- **THEN** the type check runs with `--force`

### Requirement: A new clone starts from a seeded type check

A landing SHALL refresh a machine-wide seed of the type check's cache,
made by a forced, green check of a tree with no change under `web/`; a
red check or a changed tree SHALL leave the previous seed as it was.
Creating a clone SHALL copy the seed into it with its timestamps at the
epoch, so the clone's first check compares contents with it. A seed
SHALL be offered only to a clone with the same TypeScript, the same
vue-tsc and the same path to its `node_modules`; any other clone, and a
machine with no seed, SHALL get none, with one line saying why and no
failure. A cache already in the clone SHALL never be replaced. The
lanes' clones SHALL have one layout, so one seed serves them all.

#### Scenario: A new clone's first check
- **WHEN** a clone of the settled layout is seeded and its tree differs
  from the seed's commit in a few files
- **THEN** its first check looks again at those files and what imports
  them, and a type error in one of them fails it

#### Scenario: The seed is older than the clone
- **WHEN** the seed was made some landings ago
- **THEN** the first check is slower and its verdict is the same

#### Scenario: Another layout
- **WHEN** a clone with another path to its `node_modules` asks for the
  seed
- **THEN** it gets none, one line says why, the command exits 0, and
  the clone's first check is a full one

#### Scenario: The landing's check is red
- **WHEN** the forced check that makes the seed fails
- **THEN** no seed is written and the previous one stays
