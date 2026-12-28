## ADDED Requirements

### Requirement: A clone's journey world can be copied from a snapshot

`just journey-world-seed make` SHALL seed one world with the journey
serve recipe, stop its server, and keep the database, the blobs and a
`seed-info` naming the commit, the key, the clock, the testrun count and
the file count. `just journey-world-seed apply <clone>` SHALL copy that
world into the clone's journey directory and print one seeded line.

The snapshot SHALL be keyed by a hash of the inputs of the clone it is
applied to: the two seed scripts, the fixtures they upload, the
migrations, the test plugin and the journey serve recipe. `apply` SHALL
refuse a snapshot of other inputs, and one older than the age bound (24
hours by default), and SHALL name the cure. `apply` SHALL never replace a
world that is there. `make` SHALL refuse changed product code (the key
cannot see it), a tree that already holds a world, and a port another
process holds, and SHALL write no snapshot when it refuses.

A lane that needs a fresh world (a migration, a fixture change, a change
to what ingest or triage stores) SHALL seed it itself, as before.

#### Scenario: A stale snapshot is refused

- **WHEN** `apply` runs for a clone whose seed script, fixture, migration,
  test plugin or serve recipe differs from the snapshot's
- **THEN** it ends non-zero, writes no world and names `just
  journey-world-seed make`
- **AND** a change to any other recipe leaves the snapshot applicable

#### Scenario: A current snapshot is applied

- **WHEN** `apply` runs for a clone with the snapshot's inputs and no world
- **THEN** the clone holds the database and the blobs, and the line says
  from which commit, when, under which key and how many testruns and files

### Requirement: Journey files run on local shards

`just journey-shards <N> <files...>` SHALL run the files on N shards, each
with its own applied world, server, port, artifacts directory and one
Playwright process with one filter. Each shard's port SHALL be free before
its server starts and held by that server after. N SHALL be lowered, and
the line SHALL say so, when the available memory is under 2 GB a shard.
With fewer files than shards the cells of a file SHALL be split; with at
least as many, whole files, at least one on every shard. A journey file
that reads or writes the world's files SHALL use its own shard's world.

One shard run at a time SHALL go in a clone: a second is refused and
touches nothing of the first. Servers a killed run left SHALL be stopped,
by recorded pid and executable, before the ports are checked. `just
journey-clean` SHALL stop such servers before it removes their worlds, and
SHALL refuse while a shard run is going, whose servers and worlds stand.

The run SHALL end with one summary that adds the counts of all shards and
names the failed cells. A shard that had nothing to run SHALL be reported
as such and is no failure. It SHALL fail when any shard fails, when a shard
ends without a summary, and when no cell ran. Every server the run started
SHALL be stopped when it ends, by its recorded pid and executable.

#### Scenario: One shard fails

- **WHEN** one of N shards ends red, or ends without a closing count
- **THEN** the run ends non-zero and the summary names that shard

#### Scenario: Files of unequal length

- **WHEN** a file of 1 cell and a file of 134 cells run on 2 shards and
  every cell passes
- **THEN** each shard runs one of the files and the run ends green

#### Scenario: A run after a killed one

- **WHEN** a shard run was killed and its servers still hold their ports
- **THEN** the next run stops them and goes on

#### Scenario: A second run during a live one

- **WHEN** `just journey-shards` or `just journey-clean` runs in a clone
  whose shard run is going, on any port range
- **THEN** it ends non-zero, and the live run's servers and worlds stand

#### Scenario: A box short of memory

- **WHEN** 4 shards are asked for and 5 GB are available
- **THEN** 2 shards run and the run says it lowered N
