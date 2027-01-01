# journey-battery Delta

## MODIFIED Requirements

### Requirement: A clone's journey world can be copied from a snapshot

`just journey-world-seed make` SHALL seed one world with the journey
serve recipe, stop its server, and keep the database, the blobs and a
`seed-info` naming the commit, the key, the clock, the testrun count and
the file count. `just journey-world-seed apply <tree>` SHALL copy that
world into the tree's journey directory (a clone's or a lane
workspace's) and print one seeded line.

The snapshot SHALL be keyed by a hash of the inputs of the tree it is
applied to: the two seed scripts, the fixtures they upload, the
migrations, the test plugin and the journey serve recipe. `apply` SHALL
refuse a snapshot of other inputs, and one older than the age bound (24
hours by default), and SHALL name the cure. `apply` SHALL never replace a
world that is there. `make` SHALL refuse changed product code (the key
cannot see it), a tree that already holds a world, and a port another
process holds, and SHALL write no snapshot when it refuses.

The provisioning of a lane workspace SHALL apply the snapshot and SHALL
go on without a world when it is refused, keeping the line. `just
lane-seeds`, run after a merge (`lane-workspaces`, "A workspace starts
from its base's build"), SHALL remake the snapshot in the base workspace
at the merged commit when the newest is older than half the age bound or
of other inputs, so that a lane on a working day finds one within the
bound: it runs `just journey-clean`, then `just journey-world-seed make`,
since `make` refuses a tree that holds a world.

A lane that needs a fresh world (a migration, a fixture change, a change
to what ingest or triage stores) SHALL seed it itself, as before.

#### Scenario: A stale snapshot is refused

- **WHEN** `apply` runs for a tree whose seed script, fixture,
  migration, test plugin or serve recipe differs from the snapshot's
- **THEN** it ends non-zero, writes no world and names `just
  journey-world-seed make`
- **AND** a change to any other recipe leaves the snapshot applicable

#### Scenario: A current snapshot is applied

- **WHEN** `apply` runs for a tree with the snapshot's inputs and no
  world
- **THEN** the tree holds the database and the blobs, and the line says
  from which commit, when, under which key and how many testruns and
  files

#### Scenario: The snapshot has aged past the bound

- **WHEN** a lane workspace is provisioned and the newest snapshot is
  older than the age bound
- **THEN** the provisioning goes on, the workspace holds no world, and
  the line names the cure

#### Scenario: The snapshot nears the bound

- **WHEN** `just lane-seeds` runs and the newest snapshot is 13 hours old
- **THEN** it runs `just journey-clean`, then remakes it
