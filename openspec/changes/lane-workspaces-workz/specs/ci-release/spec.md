## MODIFIED Requirements

### Requirement: A new clone starts from a seeded type check

A landing SHALL refresh a machine-wide seed of the type check's cache,
made by a forced, green check of a tree with no change under `web/`; a
red check or a changed tree SHALL leave the previous seed as it was.
Creating a clone, or provisioning a lane workspace
(`scripts/lane-workspace.sh provision`), SHALL copy the seed into it
with its timestamps at the epoch, so the tree's first check compares
contents with it. A seed SHALL be offered only to a tree with the same
TypeScript, the same vue-tsc and the same path to its `node_modules`;
any other tree, and a machine with no seed, SHALL get none, with one
line saying why and no failure. The seed SHALL carry the record of
what made its caches. A cache already in the tree SHALL never be
replaced. The lane workspaces SHALL have one layout (a Paseo worktree
workspace), and the seed SHALL be made in that layout: the landing
train runs `make` in a lane workspace at the landed commit, so one
seed serves them all. A clone of another layout gets none, as before.

#### Scenario: A new tree's first check

- **WHEN** a workspace of the lanes' layout is seeded and its tree
  differs from the seed's commit in a few files
- **THEN** its first check looks again at those files and what imports
  them, and a type error in one of them fails it

#### Scenario: The seed is older than the tree

- **WHEN** the seed was made some landings ago
- **THEN** the first check is slower and its verdict is the same

#### Scenario: Another layout

- **WHEN** a tree with another path to its `node_modules` asks for the
  seed
- **THEN** it gets none, one line says why, the command exits 0, and
  its first check is a full one

#### Scenario: The seed is made where the lanes run

- **WHEN** the landing train makes the seed in a lane workspace at the
  landed commit
- **THEN** a new lane workspace's `apply` seeds its caches, and a clone
  under the scratch root gets none

#### Scenario: The landing's check is red

- **WHEN** the forced check that makes the seed fails
- **THEN** no seed is written and the previous one stays

### Requirement: A landing's type check starts from the implementer's cache

A landing's type check SHALL run on the merged tree from the caches of
the implementer's tree (its lane workspace, or a clone), copied with
their record at the epoch (`scripts/web-types-seed.sh apply <tree>
<from>`), so that it compares contents and looks again only at what
differs from the tested tip and what imports it. It SHALL be full only
when those caches are refused or there are none. A `<from>` with no
cache SHALL fall back to the seed, with a line saying so; a `<from>`
that is no tree SHALL be an error. Caches SHALL never be added beside
caches that another record covers. The seed's `make` SHALL stay a
forced check, run once per landing train in a lane workspace at the
landed commit.

#### Scenario: The merged tree equals the tested tip

- **WHEN** a fresh landing workspace takes the implementer's caches
  and its web sources equal the implementer's
- **THEN** the check is green and its verdict line says it reused the
  cache

#### Scenario: The merged tree differs

- **WHEN** a file of the merged tree has a type error that the
  implementer's tree did not
- **THEN** the check reusing the caches fails naming it

#### Scenario: The implementer's tree holds no cache

- **WHEN** `<from>` holds no cache
- **THEN** the seed is applied and a line says so

#### Scenario: The landing workspace already holds another check's caches

- **WHEN** its caches carry a record unlike the source's
- **THEN** nothing is added and one line says why
