# lane-workspaces Specification

## Purpose
Lanes work in Paseo worktree workspaces that one command makes and provisions: a port block from workz, the shared install link, the type check's seed, the journey world's snapshot, a record of the change; the master alone makes them, lands from them, archives and releases them; a lane inside one never commits, stashes, fetches, prunes, deletes or checks out a branch, or creates a worktree (the owner's order of Dec 30: "Do workz").
## Requirements
### Requirement: A lane workspace is created and provisioned by one command

A lane workspace SHALL be made by one command, `just lane-new
<change> [<base>] [<box>]` (`dev lane new <change> [<base>] [<box>]`,
`scripts/lane-workspace.sh new`): it asks Paseo for a worktree
workspace on branch `<change>` cut from `<base>` (`origin/main` by
default), the change as its slug, and provisions it through
`provision`, from the repository's main checkout or any of its
worktrees.

`scripts/lane-workspace.sh provision <path>` SHALL run these steps, in
this order and each once: allocate the workspace's port block with
`workz sync --isolated --no-install` (a port of the block that already
has a listener is named in one line; nothing is signalled); link
`web/node_modules` to the shared install where the workspace has none (a
real directory is a private install and is left alone; a link is left as
it is); copy the type check's seed in (`scripts/web-types-seed.sh
apply`); copy the journey world's snapshot in
(`scripts/journey-world-seed.sh apply`), where a refusal is one line and
no failure; copy the base's build in (`scripts/lane-base-seed.sh apply`),
where a refusal is one line and no failure; make `_work/logs` and write `_work/lane.json` naming the
change, the workspace id (read from Paseo by the path), the path, the
first and the last port of the block, the shared install's path, the
moment of provisioning, and the lane's time box and its end.

`new` SHALL check, before it asks Paseo for anything: that workz, the
Paseo CLI and git are on PATH; the shared install
(`TESTORAMA_SHARED_WEB_MODULES`, else the first tree in `git worktree
list` whose `web/node_modules` is a real directory holding a type
check); and an `.workz.toml` with an `[isolation]` section at the
repository's main checkout (the parent of the common directory). A
missing one SHALL end the command non-zero, name the cure, and make
nothing. It SHALL also refuse when a local branch `<change>` or a
worktree of that name exists, naming both cures (`just lane-provision
<path>` for a live workspace, the branch's removal for a dead one).
After the create it SHALL read the workspace's branch and its HEAD, and
end non-zero, naming the workspace, when the branch is not `<change>` or
HEAD is not the base's commit (the base resolved after the create, which
fetches it). That line names the cure: `paseo workspace archive <id>`,
then the removal of the branch Paseo made; nothing is provisioned.
When the Paseo CLI itself fails, `new` SHALL end non-zero with its line
and run no step of `provision`.

A step of `provision` that fails (the port block, the link, the record)
SHALL end the command non-zero, naming the step, the workspace id, its
path and `just lane-provision <path>`; the workspace is left as it is
and no success line is printed. Only the three seeds may be refused
without failing it.

The shared install SHALL be linked, never installed into, and nothing in
the flow SHALL install or build. `new` aims at ten seconds on the
development box and SHALL end within thirty; past thirty it still
succeeds, and one line names its slowest step. Its line
SHALL name the base's commit, since Paseo falls back to the cached ref
when its fetch fails.

#### Scenario: A new workspace

- **WHEN** `just lane-new add-x` runs with everything in place
- **THEN** one line names the workspace id, its path, a block of ten
  ports and the base's commit
- **AND** `web/node_modules` resolves to the shared install, `.env.local`
  holds `PORT` and `PORT_END`, `_work/lane.json` names the change, the
  id, the path, both ports and the install
- **AND** `git status --short` in the workspace prints nothing

#### Scenario: A name already in use

- **WHEN** `just lane-new add-x` runs while a local branch `add-x` or a
  worktree of that name exists
- **THEN** it ends non-zero and names both cures
- **AND** the Paseo CLI was not called

#### Scenario: Paseo made another branch

- **WHEN** the create answers with a tree on `add-x-1`, or at a commit
  that is not the base's
- **THEN** the command ends non-zero, names the workspace and its cure,
  and provisions nothing

#### Scenario: A step fails after the create

- **WHEN** the port block, the link or the record fails in a workspace
  that Paseo made
- **THEN** the command ends non-zero and names the step, the workspace
  id, its path and `just lane-provision <path>`
- **AND** the workspace is left as it is and no success line is printed

#### Scenario: A prerequisite is missing

- **WHEN** the main checkout carries no `.workz.toml` with an
  `[isolation]` section
- **THEN** the command ends non-zero and names the fast-forward that
  cures it
- **AND** the Paseo CLI was not called and no workspace exists

#### Scenario: The snapshot is stale

- **WHEN** the newest snapshot is older than its age bound
- **THEN** the workspace is provisioned with no world
- **AND** one line names `just journey-world-seed make` and the command
  ends zero

#### Scenario: Provisioned twice

- **WHEN** `provision` runs again on a provisioned workspace
- **THEN** it ends zero and says so
- **AND** the time box and its end are the same
- **AND** the world's database, the caches and the link are the same
  files as before, and the port block is the same

### Requirement: A lane workspace owns a block of ports and the recipes use it

workz SHALL give each workspace a block of ten ports from the
repository's base port (8960), recorded in the managed block of the
workspace's `.env.local` (`PORT` and `PORT_END`) and in workz's
registry. `scripts/lane-port.sh` SHALL print the block's first port
(`--end`: its last; `--next`: its second), reading the managed block
alone; outside a workspace, or with no block, it SHALL print nothing
and end non-zero.

The justfile's `journey_port` SHALL default to the block's first port
where there is one and to 8891 elsewhere, `JOURNEY_PORT` overriding
both. `just journey-world-seed` SHALL hand that port to its script.
`scripts/journey-shards.sh`'s base SHALL default to the block's second
port where there is one and to 8901 elsewhere, `JOURNEY_SHARD_PORT`
overriding both. In a workspace N SHALL be lowered to the ports left in
the block, and the line SHALL say so. `scripts/wait-own-server.sh`'s
check SHALL stay before every seed, whatever the port. `provision` SHALL
fail on a block that ends above 9129.

#### Scenario: In a workspace

- **WHEN** `just --evaluate journey_port` runs in a workspace whose
  block is 8960 to 8969
- **THEN** it prints 8960
- **AND** with `JOURNEY_PORT=8951` in the environment it prints 8951

#### Scenario: Outside a workspace

- **WHEN** `just --evaluate journey_port` runs in a clone or in a
  worktree without a managed block
- **THEN** it prints 8891

#### Scenario: A line outside the managed block

- **WHEN** `.env.local` holds `PORT=1` above the markers and `PORT=8960`
  between them
- **THEN** `scripts/lane-port.sh` prints 8960

#### Scenario: The shards

- **WHEN** `just journey-shards 2 <files>` runs in a workspace whose
  block is 8960 to 8969
- **THEN** the shards bind 8961 and 8962

#### Scenario: More shards than the block holds

- **WHEN** `just journey-shards 12 <files>` runs in that workspace
- **THEN** it runs nine shards at most, on 8961 to 8969, and one line
  says so

#### Scenario: The world's snapshot in a workspace

- **WHEN** `just journey-world-seed make` runs in that workspace
- **THEN** its script is handed 8960

#### Scenario: A block above the ceiling

- **WHEN** `provision` is given a block that ends above 9129
- **THEN** it ends non-zero and names `just lane-release`

### Requirement: A lane workspace is released at its landing and never reaped

A workspace's block SHALL be released at its landing by `just
lane-release <change>` (`scripts/lane-workspace.sh release`): it reads
the workspace's path from workz's registry, from this repository's entry
whose branch is `<change>`. With no such entry it ends non-zero and says
so. While that path exists it refuses and touches nothing. It refuses
the same way while a worktree on disk has `<change>` checked out. After
Paseo archived the workspace it runs `workz done --no-reap
--no-compose-down --force <change>` from the main checkout, then reads
workz's registry, and ends non-zero while this repository still holds an
entry of that branch. It then deletes the local branch when its tip is
an ancestor of `origin/main`, or when GitHub names a merged pull request
whose head is that tip (a squash leaves the tip outside `origin/main`),
and otherwise, a GitHub that does not answer included, leaves it and
names it in its line.

Nothing in the repository's scripts and recipes SHALL call `workz
reap`, `workz doctor`, `workz run` or `workz start`, or `workz sync`
without `--no-install`.

#### Scenario: A name the registry does not hold

- **WHEN** `release` runs for a change with no entry
- **THEN** it ends non-zero, names the change, and `workz done` was not
  called

#### Scenario: A live workspace on another branch

- **WHEN** the registry's path exists and its tree was switched to
  another branch, or another worktree on disk has `<change>` checked out
- **THEN** `release` is refused and the registry entry stands

#### Scenario: The branch after the release

- **WHEN** `release` has released the entry
- **THEN** a branch whose tip is an ancestor of `origin/main`, or the
  head of a merged pull request, is deleted
- **AND** any other branch stays and the line names it

#### Scenario: Before the archive

- **WHEN** the workspace's path exists
- **THEN** `release` is refused and the registry entry stands

#### Scenario: After the archive

- **WHEN** the workspace's path is gone
- **THEN** `release` ends zero and the registry no longer names the
  change
- **AND** one line says so

#### Scenario: A listener in the block

- **WHEN** a process listens on a port of the block and `release` runs
  after the archive
- **THEN** that process is alive afterwards

### Requirement: A lane workspace keeps the lot's build until it lands

A lane workspace SHALL keep the lot's build until it lands: its logs,
its evidence pair's manifest and shots and its mutants' records live
under the workspace's `_work/`, which git ignores. The workspace is
Paseo's to remove, once the pull request has merged, by the master,
after the master has copied out the evidence that the ledger or the pull
request names; no sweep of the scratch root reaches it. A
lane works in its own workspace alone: it does not commit, stash, fetch,
prune, delete a branch, check out another branch, or create another
worktree.

#### Scenario: A clean workspace

- **WHEN** a lot is provisioned and has run its gates
- **THEN** `git status --short` in the workspace prints nothing

#### Scenario: A review reads the lot

- **WHEN** a reviewer reads a lot
- **THEN** it reads the workspace's `_work` and its tree through
  `git --no-optional-locks -C <workspace>`, and builds nothing

### Requirement: A workspace starts from its base's build

`scripts/lane-base-seed.sh make` SHALL store one clean commit's devtool,
server binary, web bundle and embed file, named by the commit. `apply`
SHALL copy them into a workspace when no path outside `openspec/`,
`_work/`, `docs/` and the root's `*.md` differs between that commit and the workspace's
HEAD, and SHALL otherwise copy nothing and name the cure in one line. It
SHALL never replace a build that is there.

`just lane-seeds`, run by the master after a merge, and at any beat that
finds the newest journey world older than 12 hours, in the standing
workspace on branch `lane-base`, SHALL bring that branch to `origin/main`
and make the base's build, the type check's seed and, when the newest is
older than 12 hours or its inputs moved, the journey world. No lane and
no merge SHALL wait for it.

#### Scenario: A lane starts behind a fresh seed

- **WHEN** `just lane-new` runs and the stored build is of the base's
  commit
- **THEN** `./devtool` and `bin/testorama` run in the workspace with no
  build before them, and the binary serves the web app

#### Scenario: The base moved on

- **WHEN** a product file differs between the stored commit and the
  workspace's HEAD
- **THEN** nothing is copied, one line names `just lane-seeds`, and the
  command ends zero

### Requirement: The workspace's record holds the time box

`new` SHALL take a time box in whole minutes, from 1 to 180, 60 when none
is given, and write it with its end into `_work/lane.json`. `just
lane-box <change> <minutes>` SHALL start the next lane's box in the same
workspace and keep the earlier ones in the record. A value outside the
range SHALL be refused and change nothing. Nothing SHALL be stopped when
a box ends.

#### Scenario: A fix round after the handoff

- **WHEN** `just lane-box add-x 30` runs in a workspace whose first box
  has ended
- **THEN** the record names a new end 30 minutes from now and still holds
  the first box

#### Scenario: A box over the limit

- **WHEN** `just lane-new add-x origin/main 181` runs
- **THEN** it ends non-zero, names the range and makes nothing

