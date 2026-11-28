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
- **WHEN** the holder of the lock and its children have ended by any
  exit path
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
at a time after its parallel sweep, each in full. Every entry SHALL be
the package's directory path from the repository root, exactly as
`go list ./...` prints it without the module prefix, SHALL name a
package the parallel sweep runs, and SHALL carry, directly above it
with no blank line between, a comment naming the load sensitivity the
package cannot shed and the saturated run that showed it (the file's
header, everything before its first blank line, is never a reason, and
a bare `#` is not one; the tier checks the reason's presence and its
content is enforced in review). An entry SHALL appear once. An entry
naming no directory SHALL fail the tier. The manifest SHALL start empty, gain a row only from a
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

#### Scenario: An entry the sweep does not run
- **WHEN** a manifest entry names a package the parallel sweep leaves
  out (`internal/server`, which has its own slice)
- **THEN** Tier 1 fails naming the entry, since the sweep could not drop
  it and the row would run beside another leg

#### Scenario: A duplicate entry
- **WHEN** a package is named twice in the manifest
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
SHALL record every hog's pid, end the hogs on every exit path (a hog
also ends itself when the rig is no longer alive, so even a KILL of
the rig leaves none), verify by the recorded pids only (never by
command line: other lanes' hogs share it) that none survives (alive
means the pid exists and is not a zombie), refuse a run whose recorded
hogs are not alive (on the count of live hogs, never on system-wide
CPU), refuse a hog count above the core count, never end a recorded
pid whose parent is no longer the rig (a reused pid is a stranger;
it is named in a line and counted neither as a leak nor as ended),
keep the peak runnable count as a running maximum, make its scratch
file with `mktemp` under `TMPDIR`, and print one line with the CPU busy
percent, the peak runnable count, the load average at both ends and
the exit code. The command SHALL run in the background, in its own
process group, the rig blocking in a wait that a trapped signal
interrupts; a signal sent to the rig's own pid (INT, TERM or HUP)
SHALL be forwarded to that group at once by its recorded leader pid,
the rig SHALL exit 130, 143 or 129 within a stated bound, and a command
that outlives the bound SHALL be killed by that pid, in a line. A
change that lands a load-class fix SHALL run the tests it names under
the rig before the fix (red) and after it (green) and record both runs.
A run without the report line SHALL NOT be cited as a saturated run.
No scheduled run of the recipe SHALL exist until the owner lifts the
deferral of 2026-11-28 ("no nightly run (yet)"): the recipe runs when
a change lands a load-class fix, and by hand.

#### Scenario: The recipe runs
- **WHEN** `just test-saturated` finishes
- **THEN** the rig's last line reports the CPU busy percent, the peak
  runnable count, both load averages and the exit code (on a red run
  `just`'s own one-line trailer follows it)

#### Scenario: An interrupted run
- **WHEN** the rig's pid alone receives INT, TERM or HUP while its
  command runs, or the recipe is interrupted as a group
- **THEN** the command's process group receives the signal at once, the
  rig exits 130, 143 or 129 within its stated bound (a command that
  outlives the bound is killed by its recorded leader pid, in a line),
  and none of the rig's recorded hogs survives; a surviving one fails
  the script, whatever other busy loops share the box

#### Scenario: The rig itself is killed
- **WHEN** the rig's pid is killed with KILL, the one signal no trap
  covers
- **THEN** every hog it recorded ends itself within two seconds, because
  each hog checks once a second that the rig is alive

#### Scenario: A hog count above the core count
- **WHEN** the rig is asked for more hogs than the box has cores
- **THEN** it refuses as a usage error and runs nothing

#### Scenario: A reused pid
- **WHEN** a recorded pid's parent is no longer the rig when the stop
  runs
- **THEN** the rig does not end it, names it in a line, and counts it
  neither as a leak nor as ended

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
- **THEN** no workflow trigger and no committed timer names
  `test-saturated` or `scale` (a grep over `.github/workflows` and the
  repository's timer files, by recipe name), and a red found by a
  by-hand run is dispositioned like any other load-class red

### Requirement: The heavy race batteries take a machine-wide slot

The two heavy race batteries, `_test-tier2` and `_test-full`, SHALL
each take a machine-wide slot before any of their work runs, a just
dependency included, and SHALL take whichever slot is released first
when every slot is taken, printing that they wait and the pid of a
holder. A slot SHALL be an exclusive lock held on an open descriptor
for the work's life and inherited by the work's children, so that it
is released when the holder's whole process tree has ended, by any
exit path. The number of slots SHALL come from one variable. Tier 1
and the focused run `just testf` SHALL take no slot, and a recipe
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

### Requirement: The committed tree is the last gate

After every landing the committed tree at the landed sha SHALL be
checked on a pristine copy of the commit (`just check committed-full`,
the master's battery), and that battery SHALL include a docs leg,
`just battery-docs`: a local clone with its history checked out at
that sha, the web and docs-site dependencies installed from the
machine's shared store without the network, the whole docs build with
its generators, and then a failure on any tracked file the build
changed.

#### Scenario: A landing leaves a page that does not build
- **WHEN** a committed page carries a broken link
- **THEN** the battery's docs leg fails naming the page

#### Scenario: A landing omits a regenerated file
- **WHEN** a commit changes a generator's input and does not include
  the regenerated reference page
- **THEN** the docs leg's build rewrites the page in its clone, and
  the leg fails naming the file

#### Scenario: The install cannot be done offline
- **WHEN** the shared store lacks a package of the lockfile
- **THEN** the leg fails naming the install and does not use the
  network

#### Scenario: The leg leaves nothing behind
- **WHEN** the docs leg ends by any exit path
- **THEN** its clone is removed, or the directory it left is named
