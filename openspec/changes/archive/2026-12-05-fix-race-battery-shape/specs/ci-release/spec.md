# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: The load contract of a tier

Tier 1 SHALL be green (every test passes, the vitest slice included) on
a saturated box: one busy loop per core for the whole run, on the
shared box only (a CI runner's few cores make one busy loop per core a
different load). Tier 2 and Tier 3 SHALL promise green on the shared
box with a slot held, at the batteries' parallelism `RACE_P`,
alongside at most `race_slots` batteries plus any Tier-1 lanes; they
SHALL make no promise under the rig until a rig run of their own
exists. The time targets of both tiers SHALL hold on a quiet box only,
and Tier 2's target SHALL NOT be read as covering a package named in
the heavy-package manifest, whose ceiling is that package's honest
number until its owner change empties the row. A tier SHALL assume of
the host the 600 s per-package timeout and nothing else. A test that fails
only under saturation SHALL be treated as a load-class defect of the
test (its budget or its oracle) and dispositioned in the change that
finds it. A per-package timeout that fires under saturation SHALL be
filed the same way, and so SHALL a package cut at the sweep's ceiling
in a battery that held a slot under the promise's conditions.

#### Scenario: The saturated run
- **WHEN** `just test` runs under the rig with one busy loop per core
- **THEN** every test of Tier 1 passes, and the report line names the
  load the run produced

#### Scenario: A test fails only under saturation
- **WHEN** a test passes alone and fails under the rig
- **THEN** the change that finds it fixes its budget or its oracle, or
  names it in the serial manifest with the reason once it is green in
  the serial leg under the rig, before it lands

#### Scenario: The box is slow and the tests are right
- **WHEN** a green suite takes longer than its target on a saturated
  box
- **THEN** no per-package timeout fires, and the run is reported green
  with its load line; the target is a quiet-box number (the 600 s
  timeout is the only bound a saturated run is promised)

#### Scenario: A sweep package is cut with the slot held
- **WHEN** a package not named in the heavy-package manifest is cut at
  the sweep's 20 m in a battery that held a slot, at `RACE_P`, on the
  shared box with no load other than the slotted batteries and Tier-1
  lanes
- **THEN** the cut is a budget defect to disposition in the change
  that finds it: never "the box was busy", never a row in the manifest
  and never a wider sweep

#### Scenario: The box carries load outside the promise
- **WHEN** a battery runs beside a load the promise does not name (a
  lane's private soak, a rig, a build)
- **THEN** its reds and cuts are not evidence of anything: the run is
  repeated under the promise's conditions and the load is named in the
  note

#### Scenario: A heavy row runs past its ceiling
- **WHEN** a package named in the heavy-package manifest is cut at its
  ceiling in a battery that held a slot
- **THEN** it fails like any timeout and is a budget defect to
  disposition in the change that finds it, never a higher ceiling

### Requirement: The heavy race batteries take a machine-wide slot

The two heavy race batteries, `_test-tier2` and `_test-full`, SHALL
each take a machine-wide slot before any of their work runs, a just
dependency included, and SHALL take whichever slot is released first
when every slot is taken, printing that they wait and the pid of a
holder. A slot SHALL be an exclusive lock held on an open descriptor
for the work's life and inherited by the work's children, so that it
is released when the holder's whole process tree has ended, by any
exit path. The number of slots SHALL come from one variable. Each
battery SHALL take its parallelism from one variable, `RACE_P`, passed
to `go test` as `-p` for the sweep and the sdk module's run, and
SHALL refuse, before it takes a slot and before any work runs, a
`RACE_P` whose product with the slot count exceeds half the box's core
count, and an empty, non-numeric, zero or negative `RACE_P` the same
way; the recipe SHALL print the rule's numbers at the slot take. Tier
1 and the focused run `just testf` SHALL take no slot, and a recipe
holding a slot SHALL NOT invoke the other slotted battery.

#### Scenario: Every slot is taken
- **WHEN** a heavy battery starts while every slot is held
- **THEN** it prints that it waits and the pid of a holder, writes
  nothing, and takes the slot that is released first, whichever it is

#### Scenario: The other slot frees first
- **WHEN** a waiter has found every slot held and the second slot's
  holder ends
- **THEN** the waiter takes the second slot at once, not waiting for
  the first

#### Scenario: A holder's shell is killed
- **WHEN** a holder's shell ends by `SIGKILL` while its children still
  run
- **THEN** the slot stays taken until those children end and is
  released then, and a waiter is told that the holder's pid has ended
  while its process tree holds the slot

#### Scenario: A dependency of the battery
- **WHEN** `_test-full` runs its server battery
- **THEN** the slot is taken before the server battery starts

#### Scenario: A focused run
- **WHEN** a lane runs `just testf` while every slot is taken
- **THEN** the focused run starts at once

#### Scenario: The product is above the bound
- **WHEN** `RACE_P=6` meets two slots on a box of 20 cores
- **THEN** the recipe refuses with exit 2, printing that 6 times 2 is
  12 against `ncpu/2` equal to 10, opens no slot file and runs no test

#### Scenario: The rule's line
- **WHEN** a battery takes a slot with `RACE_P=4` at two slots on a
  box of 20 cores
- **THEN** the line after the take prints `RACE_P 4 x 2 slot(s) = 8
  <= ncpu/2 = 10 (ncpu 20)`

#### Scenario: An invalid RACE_P
- **WHEN** `RACE_P` is empty, a letter, zero or negative
- **THEN** the recipe refuses with exit 2 as a usage error and runs
  nothing, like an invalid slot count

## ADDED Requirements

### Requirement: The heavy-package manifest

Tier 2 and Tier 3 SHALL run the packages named in
`scripts/test-heavy.txt` alone, each in its own `go test` with its own
`-timeout`, after the parallel sweep and inside the slot the battery
holds, and the sweep's package list SHALL omit them by an exact match
on the whole path (the module-prefixed import path, as the serial
manifest's match), so a row runs once. Every entry SHALL be `<package
path> <ceiling>`: the package's directory from the repository root
exactly as `go list ./...` prints it without the module prefix, and a
ceiling of the shape `<integer><unit>`, the unit one of `s`, `m` or
`h` (a shape `go test -timeout` takes unchanged; a compound Go
duration such as `1h30m` or `20m0s` is refused), above the sweep's
ceiling. Directly above each entry, with
no blank line between, SHALL be a comment naming the measured reading
(alone, at `-race`, on a quiet box), the log that showed it, the
margin the ceiling adds, the slot-held reading that proves the ceiling
and the owner change; the file's header,
everything before its first blank line, is never a reason, and a bare
`#` is not one. An entry naming no directory, an entry without its
reason, an entry the sweep does not run, a duplicate entry, a ceiling
not of that shape and a ceiling at or under the sweep's SHALL
each fail the battery before any test runs, naming the entry. Tier 2
SHALL merge each heavy package's coverage profile into the total. The
batteries SHALL print how many heavy packages are held and SHALL print
that none is named when the manifest is empty. The list SHALL only
shrink: a row is removed by the change that makes the package finish
under the sweep's ceiling at `RACE_P` on a quiet box with the slot
held, a ceiling is never raised, and a row is never added after the
founding (a new cut is a budget defect under the load contract). The
list's owner SHALL be `add-db-template-fixture`, which empties it.

#### Scenario: A row runs once
- **WHEN** a battery runs with a package named in the manifest
- **THEN** the sweep's package list omits it, the heavy step prints
  the row's line before it and its own result line after, and no
  other package runs beside it

#### Scenario: The manifest is empty
- **WHEN** a battery runs with a manifest that names no package
- **THEN** the batteries run as before the step existed and print
  that no heavy package is named

#### Scenario: An entry goes stale
- **WHEN** an entry names a directory that does not exist
- **THEN** the battery fails naming the entry, before any test runs

#### Scenario: An entry has no reason
- **WHEN** an entry has no comment directly above it naming the
  reading, the log, the margin and the owner
- **THEN** the battery fails naming the entry, before any test runs

#### Scenario: An entry the sweep does not run
- **WHEN** an entry names `internal/server`, which has its own slice,
  or a package of another module
- **THEN** the battery fails naming the entry, since the sweep could
  not drop it and the row would run beside another leg

#### Scenario: A duplicate entry
- **WHEN** a package is named twice in the manifest
- **THEN** the battery fails naming the entry, before any test runs

#### Scenario: A ceiling that is not a ceiling
- **WHEN** an entry's ceiling is not a single `<integer><unit>` with
  the unit `s`, `m` or `h` (a compound Go duration such as `1h30m` or
  `20m0s` included), or is at or under the sweep's 20 m
- **THEN** the battery fails naming the entry and the ceiling, before
  any test runs

#### Scenario: The coverage stays the total
- **WHEN** Tier 2 completes with heavy packages named
- **THEN** the merged profile includes each heavy package's own
  profile, and the printed total is the total of every package

#### Scenario: A row is removed
- **WHEN** a change makes a heavy package finish under 20 m at `RACE_P`
  on a quiet box with the slot held
- **THEN** that change removes the row, and the package returns to the
  sweep

#### Scenario: A ceiling is raised
- **WHEN** a change raises a ceiling or adds a row after the founding
- **THEN** the review returns a fix verdict, and the cut is
  dispositioned under the load contract
