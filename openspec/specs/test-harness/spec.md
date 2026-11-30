# test-harness Specification

## Purpose

The test harness: the sandbox pool and memory-bound tests under saturation, fixture waits and build directories, detached passes, pidfile kills

## Requirements

### Requirement: The sandbox pool and memory-bound tests hold under saturation

The sandbox pool and memory-bound tests SHALL pass under the saturated
run: the pool tests (`internal/script`), the serverless flavor's worker
pin (`cmd/testorama-srv`) and the compare memory bound
(`internal/query`), by three shapes and in this order: a clock that is
not the oracle is set wide; the
oracle is an accounting invariant (`Reused + Spawns == Jobs`, `Retired`
at most `Spawns`, `Spawns` at most `Retired + slots`, no death, no
kill) or a breach kind, never a count that depends on the host's speed;
and the workload is sized so that several jobs share one child's life.
A test whose oracle is itself a time SHALL keep that claim as a stated
budget (its margin and its measurement) or take a row in the serial
manifest with that reason.

#### Scenario: The saturated run
- **WHEN** the named tests run under the rig with one busy loop per
  core
- **THEN** every one passes, with no death and no kill, and every spawn
  explained by a lawful retirement

#### Scenario: A reuse count was the oracle
- **WHEN** a soak on a saturated box lawfully retires its child after
  each job of its old size
- **THEN** the sized workload keeps several jobs on one child's life,
  and the soak passes on its accounting invariant while its headroom
  and creep assertions keep their samples

#### Scenario: A breach kind was masked by a clock
- **WHEN** the stack oracle runs a deep recursion on a saturated box
- **THEN** it reads the stack breach, never a spent budget

#### Scenario: The warm path breaks
- **WHEN** a mutant ends the warm child after one job
- **THEN** the invariant fails because a spawn has no retirement to
  explain it

#### Scenario: A memory bound in a parallel test
- **WHEN** the compare memory bound reads the test binary's heap in a
  parallel package (a process-wide read, parallel-unsafe by
  construction)
- **THEN** the test runs serial with a comment naming the shared state
  (the test binary's heap), and a failure alone is routed to the
  compare's owner with the number

### Requirement: The e2e fixture waits on each process once and ends its tree within a stated bound

Every end-to-end test file of `cmd/testorama` that starts a process SHALL
wait on each process exactly once: one goroutine waits and closes a
done channel, and a cleanup only observes that channel and never calls
the wait again (a second concurrent `Wait()` can consume the single
result of the output copier and leave the other call parked for good, a
race between the two callers that is the ten-minute hang, and it races
the first). As defence in depth, it SHALL start every process
that has children in its own process group, end the group in its
cleanup and bound the wait for output after the exit, within a stated
bound, on every exit path (pass, fail, timeout).

#### Scenario: A second wait is made outside the helper
- **WHEN** a `Wait()` is planted in any harness file outside the
  helper's one site (the named mutant)
- **THEN** the fixture's static oracle names its line, and with no such
  call it names none; the race itself is recorded as evidence in the
  change's design, not asserted as a test

#### Scenario: A grandchild holds the pipe (defence in depth)
- **WHEN** a script under test leaves a child that inherited its
  output and ignores the terminate signal
- **THEN** the cleanup returns within the stated bound and no process
  of the test's group remains

#### Scenario: A test fails its own wait
- **WHEN** a test of the package fails its own bounded wait
- **THEN** the package's run ends within that wait plus the cleanup's
  bound, never at the recipe's ten-minute timeout

#### Scenario: The package runs under the race detector
- **WHEN** the e2e package runs at `-race` through a cleanup that
  killed its process
- **THEN** the run reports no data race in the harness

### Requirement: A fixture's build directory is removed on every exit path

A fixture's build directory SHALL be removed on every exit path: a test
fixture that creates a directory before a fallible step (a build)
records the directory before the step, and the package's `TestMain`
removes it on every exit path, a failed build included. A failed
removal SHALL fail the run.

#### Scenario: The build fails
- **WHEN** the e2e binary's build fails
- **THEN** no `testorama-e2e-bin-*` directory remains under `TMPDIR`,
  and the test fails with the build's error

#### Scenario: The removal fails
- **WHEN** the directory cannot be removed after a green run
- **THEN** the package fails, naming the directory

### Requirement: A test waits for a detached pass it starts

A test SHALL wait for a detached pass it starts (a confirmed suggestion
starting the re-triage) until that pass's state leaves `running`
before its next write, through the shared helper, and SHALL NOT rely on
a fixture that happens not to match.

#### Scenario: The test inserts an occurrence the pass attaches
- **WHEN** `TestDefectCaseRuns` confirms the suggestion and then
  inserts its occurrences
- **THEN** the pass has finished before the first insert; the static
  pin on the helper's anchor is the oracle, and 200 repetitions under
  the rig showing no unique-constraint failure are evidence (without
  the wait such a run is green three times in four)

#### Scenario: The wait is anchored on the kick
- **WHEN** the helper's closure compares the state with anything but
  `!= ReTriageRunning` (for example `!= ReTriageIdle`, the kick's
  registration, which the confirm has already written)
- **THEN** the static pin on the helper fails naming the line

#### Scenario: The pass fails
- **WHEN** the pass reports `failed`
- **THEN** the wait fails the test, naming the pass's error

### Requirement: A kill from a pidfile verifies the process first

A kill from a pidfile SHALL be preceded by a check of the process: every
recipe and script that signals a pid read from a pidfile (the eight
sites: `_demo-live` twice, the SSE stop, `_demo-stop`, `_demo-clean`,
`dogfood-clean`, `_journey-stop` and the demo seed's reset mode) reads
`/proc/<pid>/exe` first (the command line of a relatively started
server names no worktree) and signals only when it is the site's own
expected executable under this worktree, with a per-site expected
command (the server binary, the watcher binary with its argument, or
`curl` with the events URL as its argument). An unreadable executable
SHALL mean "leave it alone": no other process attribute (a working
directory, for one) SHALL justify a signal. Another process SHALL be left alone, with a message. A pidfile
alone SHALL never justify a signal. The one exemption is a pidfile the
same invocation wrote into a directory it had just recreated (the
security recipe's trap).

#### Scenario: The pidfile is stale and names a foreign process
- **WHEN** a pidfile names a pid whose executable is not the site's
  own under this worktree (another worktree's server included)
- **THEN** the recipe prints that the pid is not its server, does not
  signal it, and continues by the port-holder check where one exists

#### Scenario: The executable is unreadable, or the process merely shares the directory
- **WHEN** a pidfile's pid has an unreadable executable, or is a
  process started from the worktree root that is not the site's
  expected command (a shell, an editor, any other `curl`)
- **THEN** the recipe does not signal it and says it is not its own

#### Scenario: The pidfile names the recipe's own server
- **WHEN** the executable is this worktree's own server path
- **THEN** the recipe signals that pid and reports the stop

#### Scenario: The verification is removed
- **WHEN** the verification is removed from one site
- **THEN** the mutant run (a pidfile naming an unrelated `sleep`) shows
  the signal sent, and is recorded red before the fix

#### Scenario: A pidfile of the same invocation
- **WHEN** a trap signals the pid its own recipe wrote moments earlier
  into a directory it had just emptied
- **THEN** it is exempt from the check, and the exemption is stated in
  the script's header

### Requirement: The storage view's read-path budget asserts in the build that measures the product

`TestStorageViewReadPathBudget` SHALL assert its four-second guard on the
storage view's read path only in the non-race build, and under the race
detector SHALL record the read path's reading with the build's name and
skip the guard with a skip that names the reading, the budget and the
reason; it SHALL NOT pass on the bar silently in either build. The
zero-pinned pass's gate SHALL stay asserted in both builds.

#### Scenario: The race build reads the guard
- **WHEN** the test runs in a build with the race detector
- **THEN** the test logs the read path's reading with the build's name,
  skips the four-second guard naming that reading, the budget and the
  reason, and still asserts the zero-pinned pass's gate before the skip

#### Scenario: The non-race build asserts the guard
- **WHEN** the test runs in a build without the race detector
- **THEN** the four-second guard is asserted exactly as before this
  requirement, and a read path over the budget fails the test

#### Scenario: The zero-pinned gate keeps its teeth
- **WHEN** the EXISTS gate's budget is set to zero in a scratch copy
- **THEN** the test fails at the zero-pinned pass's gate in both builds

#### Scenario: The non-race guard keeps its teeth
- **WHEN** the four-second budget is set to zero in a scratch copy
- **THEN** the non-race build fails at the guard and the race build still
  skips by name

#### Scenario: The product's margin is spent
- **WHEN** the non-race build's quiet reading of the read path rises above
  two seconds, half the guard
- **THEN** the reading is routed to the storage view's owner with its
  evidence, and a product fix is owed before any bar is widened
