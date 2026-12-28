## MODIFIED Requirements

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

The type check SHALL run once per lane (the lane law). The implementer
SHALL check the types once before the handoff and once after each fix
round, through `dev web types` or `pnpm run check`, the log named in
the handoff. The lane's logged type check is one of the gates read; a
handoff without it SHALL be returned. A reviewer's build, an evidence
pair and a journey rebuild of that commit SHALL bundle only: their
commit is already checked. The lander SHALL run the full check, with
`--force`, in the landing train, and CI's web job SHALL keep its check.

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
