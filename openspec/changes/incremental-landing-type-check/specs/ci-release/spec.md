## MODIFIED Requirements

### Requirement: The web type check is incremental and never trusts a timestamp

The web app's type check SHALL reuse the result of the clone's last
check and look again only at what changed, whether it runs alone
(`pnpm run check`) or as the first half of `pnpm run build`. The cache SHALL live in the clone,
never in a `node_modules` that clones share.

A check SHALL never pass on the strength of a timestamp alone. When any
input of any project changed on disk after the last green check started
(edited, added, deleted or replaced, whatever modification time it
carries), or when the lockfile or the installed dependencies did, the
caches not being refused, the check SHALL compare contents in every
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

The type check SHALL run once per lane (the lane law). The implementer
SHALL check the types once before the handoff and once after each fix
round, through `dev web types` or `pnpm run check`, the log named in
the handoff. The lane's logged type check is one of the gates read; a
handoff without it SHALL be returned. A reviewer's build, an evidence
pair and a journey rebuild of that commit SHALL bundle only: their
commit is already checked. The lander SHALL check the merged tree in
the landing train from the implementer's caches, without `--force`, and
CI's web job SHALL keep its check, which has no cache and is full.

The web app SHALL have a bundle-only build that runs no type check:
`pnpm run build:bundle` is `vite build` and nothing else, and `pnpm run
build` SHALL stay the type check followed by that bundle. `dev web
bundle` (`just web bundle`) SHALL write the build stamp, bundle, embed
the app and build the binary through the web gate, with no install and
no type check, so it works in a clone whose `node_modules` is a link;
`dev web build` SHALL keep its install and its check. The five
evidence-pair builds (`declared-pair.sh`, `git-link-evidence-pair.sh`,
`packs-evidence-pair.sh` and `projects-repo-key-pair.sh` under
`scripts/`, and `web/tests/journey/viewer-cookie-recipe.sh
capture-before`) SHALL bundle only, calling `vite build` itself, since
the before clone they build may predate the bundle script. The hand
build of the tip that the viewer-cookie recipe's header names SHALL
bundle only too.

The checker SHALL be `vue-tsc` 3.4.5 or later: the floor in
`web/package.json` SHALL NOT fall below it. A version of the checker
SHALL be taken only when the peak memory of a clean full check
(`--force`, no cache in the clone) of this tree is 2.6 GB or less,
counted as `/usr/bin/time -v`'s maximum resident set size in kbytes
over a million.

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

#### Scenario: A bundle runs no check
- **WHEN** a type error stands under `web/src` and `dev web bundle` runs
- **THEN** it succeeds, and `pnpm run check` on the same tree fails
  naming the error (`TestTheBundleScriptRunsNoTypeCheck`,
  `TestWebGates`)

#### Scenario: A rebuild in a clone with a linked install
- **WHEN** `dev web bundle` runs in a clone whose `node_modules` is a
  link
- **THEN** it takes the web gate, installs nothing, checks no types and
  leaves a binary that serves the app
  (`TestTheBundleRecipeInstallsAndChecksNothing`,
  `TestEveryWebBuildAndCheckGoesThroughTheGate`)

#### Scenario: An evidence pair's side
- **WHEN** one of the five evidence-pair builds builds a side, a base
  that predates the bundle script included
- **THEN** it bundles with `vite build` and runs no type check
  (`TestTheEvidencePairScriptsBundleOnly`)

#### Scenario: A handoff with no type check
- **WHEN** a lane hands off and names no log of a type check
- **THEN** the handoff is returned

#### Scenario: A floor below the checker's
- **WHEN** `web/package.json` asks for a `vue-tsc` below 3.4.5
- **THEN** the floor pin in `web/tests/typeCheckCache.spec.ts` reds

#### Scenario: A version over the memory bar
- **WHEN** a version's clean full check peaks above 2.6 GB
- **THEN** it is not taken

### Requirement: A new clone starts from a seeded type check

A landing SHALL refresh a machine-wide seed of the type check's cache,
made by a forced, green check of a tree with no change under `web/`; a
red check or a changed tree SHALL leave the previous seed as it was.
Creating a clone SHALL copy the seed into it with its timestamps at the
epoch, so the clone's first check compares contents with it. A seed
SHALL be offered only to a clone with the same TypeScript, the same
vue-tsc and the same path to its `node_modules`; any other clone, and a
machine with no seed, SHALL get none, with one line saying why and no
failure. The seed SHALL carry the record of what made its caches. A
cache already in the clone SHALL never be replaced. The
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

## ADDED Requirements

### Requirement: A cache is trusted only from the same checker and configuration

Beside its caches a clone SHALL keep a record of what made them: the
path from `web/` to the real `node_modules`, the exact TypeScript and
vue-tsc versions, a hash of the installed lockfile's entries of the
checker (`typescript`, `vue-tsc`, `@vue/language-core`, `@volar/*`) and
a hash of every TypeScript configuration a project reads. A check that
finds caches whose record differs from its own, or that carry none,
SHALL refuse them: it SHALL remove them, print one line naming each
difference (both versions, or the configuration or toolchain that
differs) and run a full check. The record SHALL be written before the
check runs, not after a green one, so a red or killed check's caches
stay reusable.

#### Scenario: A cache from another checker version
- **WHEN** the record beside the caches names another vue-tsc
- **THEN** the line `type-check: cache refused:` names both versions and
  the check is full

#### Scenario: Another build of the checker under one version
- **WHEN** an entry of the installed lockfile that belongs to the checker
  changed
- **THEN** the caches are refused, the line naming the toolchain

#### Scenario: Another configuration
- **WHEN** a TypeScript configuration, or one it extends, changed
- **THEN** the caches are refused, the line naming the file

#### Scenario: Another layout
- **WHEN** the record names another path to `node_modules`
- **THEN** the caches are refused, the line naming both paths

#### Scenario: A cache that does not say what made it
- **WHEN** caches stand with no record beside them
- **THEN** they are refused

#### Scenario: A dependency outside the checker
- **WHEN** the installed lockfile changed in another package's entry
- **THEN** the caches are reused and contents are compared

#### Scenario: A red check's cache
- **WHEN** a clone's first check is red and the check runs again
- **THEN** its caches are reused

### Requirement: A landing's type check starts from the implementer's cache

A landing's type check SHALL run on the merged tree from the caches of
the implementer's clone, copied with their record at the epoch
(`scripts/web-types-seed.sh apply <clone> <from>`), so that it compares
contents and looks again only at what differs from the tested tip and
what imports it. It SHALL be full only when those caches are refused or
there are none. A `<from>` with no cache SHALL fall back to the seed,
with a line saying so; a `<from>` that is no clone SHALL be an error.
Caches SHALL never be added beside caches that another record covers. The seed's `make` SHALL stay a forced check, run
by hand once per landing train.

#### Scenario: The merged tree equals the tested tip
- **WHEN** a fresh clone takes the implementer's caches and its web
  sources equal the implementer's
- **THEN** the check is green and its verdict line says it reused the
  cache

#### Scenario: The merged tree differs
- **WHEN** a file of the merged tree has a type error that the
  implementer's tree did not
- **THEN** the check reusing the caches fails naming it

#### Scenario: The implementer's clone holds no cache
- **WHEN** `<from>` holds no cache
- **THEN** the seed is applied and a line says so

#### Scenario: The clone already holds another check's caches
- **WHEN** the clone's caches carry a record unlike the source's
- **THEN** nothing is added and one line says why

### Requirement: Each type check says what it cost

Every run that checks SHALL end with one line, `type-check: verdict:`,
giving the outcome (green or red), whether it reused the caches (all of
them, or how many of how many) or was full and why (`--force`, no cache,
refused), the wall time in seconds and the checker's peak memory in GB
(maximum resident set size in kbytes over a million).

#### Scenario: A reused check
- **WHEN** a check reads the caches of an earlier one
- **THEN** its verdict line says `reused the cache` with a time and a
  peak

#### Scenario: A full check
- **WHEN** a check reads no cache
- **THEN** its verdict line says `full check` and why
