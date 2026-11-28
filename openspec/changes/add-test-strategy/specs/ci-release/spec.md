# ci-release Specification (delta)

## MODIFIED Requirements

### Requirement: Three-tier verify ladder

The repository SHALL expose exactly three verify tiers through `just`:

- `just test` (Tier 1, target <5 minutes on a quiet box): all pure unit
  tests + web vitest + the curated smoke IT manifest, with NO race
  detector, the serial manifest's packages running one at a time after
  the parallel sweep and not in it;
- `just check` (Tier 2, target ~15-20 minutes on a quiet box): Tier 1's
  coverage at -race across every package, the full
  ingest/query/db/auth packages, the security sweeps, with the slowest
  wall-clock server IT families carved out through the slow-family
  manifest, plus a merged coverage profile and its printed total, plus
  the strict docs build;
- `just release` (Tier 3): everything: the full IT battery with no
  carve-outs, e2e, journeys, dogfood, the full web gates, and the docs
  build.

The version-cut flow SHALL be `just release cut [major|minor|patch]
[--pre rc|beta|alpha]` (it tags a release and never runs tests).

#### Scenario: PR and merge gates
- **WHEN** CI runs on a pull request
- **THEN** it runs Tier 2 (`just check`), the strict docs build
  included (the PR job installs pnpm, node and the docs-site
  dependencies, as the push job does), and uploads the merged coverage
  profile as an artifact
- **WHEN** CI runs on a push to main
- **THEN** it runs Tier 3 (`just release`)

#### Scenario: No test is deleted by the ladder
- **WHEN** any test exists in the server package
- **THEN** it runs in Tier 3; Tier 2 excludes at most the manifest-listed
  slow families; Tier 1 includes at least the smoke manifest

#### Scenario: The docs cannot build
- **WHEN** a docs page does not compile as MDX, a link is broken, or a
  dated API spec is out of step with the committed OpenAPI document
- **THEN** `just check` fails naming the page or the check, before the
  change can land

#### Scenario: A package is in the serial manifest
- **WHEN** Tier 1 runs with a package named in `scripts/test-serial.txt`
- **THEN** that package's tests run in full, once, alone (no other
  package at the same time), after the parallel sweep, which does not
  include it; Tier 2 does not read the manifest

## ADDED Requirements

### Requirement: The docs build is serialized across lanes

The `_docs-build` recipe SHALL take an exclusive, descriptor-held lock
on `$TMPDIR/testorama-docs-build.lock` before its first step, whichever
recipe or lane invoked it, and SHALL release it on every exit path, so
that a second build started while the first runs waits for it, and
prints that it waits, instead of writing the same files at the same
time. The build regenerates tracked
reference files and writes `docs-site/.docusaurus` and
`docs-site/build`, and the lanes share the working tree.

#### Scenario: A build started by hand

- **WHEN** a lane runs `just docs build` by hand while another build holds the lock
- **THEN** the by-hand build waits for the lock and runs after it, and writes nothing while it waits

#### Scenario: Two lanes run the gate at once
- **WHEN** a second `just check` reaches the docs build while the
  first holds it
- **THEN** the second waits, prints that it waits, and builds after the
  first finishes; neither run fails from the other's writes

#### Scenario: The lock is released
- **WHEN** the holder of the lock ends by any exit path
- **THEN** the lock is released and a waiting run proceeds

### Requirement: The load contract of a tier

Tier 1 SHALL be green (every test passes, the vitest slice included) on
a saturated box: one busy loop per core for the whole run, on the
shared box only (a CI runner's few cores make one busy loop per core a
different load). Tier 2 SHALL join this promise only once it has a rig
run of its own. The time targets of both tiers SHALL hold on a quiet
box only. A tier SHALL assume of the host the 600 s per-package
timeout and nothing else. A test that fails only under saturation SHALL
be treated as a load-class defect of the test (its budget or its
oracle) and dispositioned in the change that finds it. A per-package
timeout that fires under saturation SHALL be filed the same way.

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

### Requirement: The serial manifest

Tier 1 SHALL run the Go packages named in `scripts/test-serial.txt` one
at a time after its parallel sweep, each in full. Every entry SHALL
carry a comment naming the load sensitivity the package cannot shed and
the saturated run that showed it. An entry naming no directory SHALL
fail the tier. The manifest SHALL start empty, gain a row only from a
change that showed the test red under the rig after the harness shapes
were applied and green in the serial leg under the rig (the rig's busy
loops run through the serial leg too, so the leg only removes the
gate's own parallel sweep), and lose the row in the change that makes
the test hold. A package SHALL run once: the parallel sweep SHALL NOT
include a package the manifest names.

#### Scenario: The manifest is empty
- **WHEN** Tier 1 runs with an empty manifest
- **THEN** the recipe prints that no serial package is named, so an
  empty manifest is told from a broken one

#### Scenario: An entry goes stale
- **WHEN** a manifest entry names a directory that does not exist
- **THEN** Tier 1 fails with a message naming the entry

#### Scenario: An entry has no reason
- **WHEN** a manifest entry has no comment naming the load sensitivity
  and the run that showed it
- **THEN** Tier 1 fails naming the entry

#### Scenario: An entry is not green in the serial leg under the rig
- **WHEN** a package is red under the rig even when it runs alone in
  the serial leg
- **THEN** it is not admitted to the manifest and its budget or oracle
  is fixed instead

#### Scenario: An entry runs once
- **WHEN** Tier 1 runs with a package named in the manifest
- **THEN** the parallel sweep's package list omits it and the serial
  leg runs it exactly once

### Requirement: The saturated run

The repository SHALL expose `just test-saturated`, which runs Tier 1
under `scripts/stress-run.sh` with one busy loop per core. The rig
SHALL record every hog's pid, end the hogs on every exit path, verify
by the recorded pids only (never by command line: other lanes' hogs
share it) that none survives, refuse a run whose recorded hogs are not
alive (on the count of live hogs, never on system-wide CPU), keep the
peak runnable count as a running maximum, make its scratch file with
`mktemp` under `TMPDIR`, and print one line with the CPU busy percent,
the peak runnable count, the load average at both ends and the exit
code. A
change that lands a load-class fix SHALL run the tests it names under
the rig before the fix (red) and after it (green) and record both runs.
A run without the report line SHALL NOT be cited as a saturated run.
No scheduled run of the recipe SHALL exist until the owner lifts the
deferral of 2026-11-28 ("no nightly run (yet)"): the recipe runs when
a change lands a load-class fix, and by hand.

#### Scenario: The recipe runs
- **WHEN** `just test-saturated` finishes
- **THEN** its last line reports the CPU busy percent, the peak runnable
  count, both load averages and the exit code

#### Scenario: An interrupted run
- **WHEN** the recipe is interrupted
- **THEN** none of the rig's recorded hogs survives, and a surviving
  one fails the script, whatever other busy loops share the box

#### Scenario: Another lane's load, and no hog of its own
- **WHEN** a run starts no hog while other lanes load the box
- **THEN** the rig refuses it on its count of live hogs and does not
  call it saturated

#### Scenario: The before and after of a fix
- **WHEN** a change lands a load-class fix
- **THEN** its tasks record the red run before the fix and the green run
  after it, each with its report line

#### Scenario: No schedule
- **WHEN** no change lands a load-class fix
- **THEN** nothing runs the recipe by itself, and a red found by a
  by-hand run is dispositioned like any other load-class red

### Requirement: The heavy race batteries take a machine-wide slot

The two heavy race batteries, `_test-tier2` and `_test-full`, SHALL
each take one of two machine-wide slots before their first step, an
exclusive lock held on an open descriptor for the run's life and
released by the kernel on every exit path, and SHALL print that they
wait, and which process holds the slot, while both are taken. Tier 1
and the focused run `just testf` SHALL take no slot.

#### Scenario: Both slots are taken
- **WHEN** a third heavy battery starts while two hold the slots
- **THEN** it prints that it waits and for which process, writes
  nothing, and starts when a slot is released

#### Scenario: A holder is killed
- **WHEN** a holder ends by `SIGKILL`
- **THEN** its slot is released and a waiting battery proceeds; no
  stale file stops it

#### Scenario: A focused run
- **WHEN** a lane runs `just testf` while both slots are taken
- **THEN** the focused run starts at once

### Requirement: The committed tree is the last gate

After each server-affecting landing the committed tree SHALL be checked
on a pristine copy of the commit (the master's battery), and that
battery SHALL include a docs leg: a local clone of the branch with its
history, the web and docs-site dependencies installed from the
machine's shared store without the network, and the docs build run
there. No pull request SHALL be required for a change during the
initial build (the owner's ruling of 2026-11-28); the battery is what
stands in for the missing pull-request gate until the merge.

#### Scenario: A landing leaves a page that does not build
- **WHEN** a committed page carries a broken link
- **THEN** the battery's docs leg fails naming the page

#### Scenario: The working tree is green and the commit is not
- **WHEN** a lane's working tree holds a regenerated file the landing
  did not include
- **THEN** the battery, built from the commit alone, is what finds it

#### Scenario: The leg leaves nothing behind
- **WHEN** the docs leg ends by any exit path
- **THEN** its clone is removed, or the directory it left is named
