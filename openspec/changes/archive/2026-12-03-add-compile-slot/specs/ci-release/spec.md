## ADDED Requirements

### Requirement: The compile budget

The devtool SHALL cap each command's compile at four workers by
default: `GOMAXPROCS=4` unless GOMAXPROCS is set, and `-p=4` appended
to the caller's GOFLAGS unless it already holds a `-p` entry (the
caller's other flags are kept), on every delegate, `dev check` and
`dev release` included; `--uncapped` SHALL remove GOMAXPROCS from the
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
- **THEN** it prints `GOFLAGS=-p=4 GOMAXPROCS=4 just testf . ./internal/db`;
  with `--uncapped` it prints no GOMAXPROCS and no `-p`

#### Scenario: The quiet window
- **WHEN** the master runs the battery with `TESTORAMA_COMPILE_SLOTS=0`
- **THEN** no gate waits for a compile slot; a run through the devtool
  stays capped unless `--uncapped` is given

## MODIFIED Requirements

### Requirement: The heavy race batteries take a machine-wide slot

The two heavy race batteries, `_test-tier2` and `_test-full`, SHALL
each take a machine-wide slot before any of their work runs, a just
dependency included, and SHALL take whichever slot is released first
when every slot is taken, printing that they wait and the pid of a
holder. A slot SHALL be an exclusive lock held on an open descriptor
for the work's life and inherited by the work's children, so that it
is released when the holder's whole process tree has ended, by any
exit path. The number of slots SHALL come from one variable. Tier 1
and the focused run `just testf` SHALL take no race slot (the focused
run takes a compile slot instead: The compile budget), and a recipe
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
- **THEN** the focused run takes no race slot; it starts at once
  unless both compile slots are held
