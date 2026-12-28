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

### Requirement: The engine's golden, shuffled second pass and isolation oracles read their own budget under the race battery

The engine's oracles SHALL keep their assertions whole (the
cross-engine golden, `TestEngineMatchesSpikeGojaGolden`: the 1,000
keys byte for byte with no error and 270 distinct keys; the shuffled
second pass, `TestShuffledSecondPassAgrees`: the two passes' agreement
on every key and the stateless script's `#1` suffix; the isolation
test, `TestOneSlowResultIsolation`: the spinner's `step_budget`
breach, 499 healthy keys, the stats, the batch bound) and SHALL set
every clock that is not their oracle wide enough that the lane gate's
race battery cannot make it the thing that ends a result: the golden's
and the shuffled pass's per-result wall and match timeout beside the
job budget they already widen, the isolation test's per-result wall at
the step oracle's figure. Each widened clock SHALL carry the comment
law L3 asks for (the quiet reading, the multiple, what it proves). The
regex oracle's own test SHALL keep pinning the default match timeout
with its own limits.

#### Scenario: The battery reads a wall where the golden has a key
- **WHEN** the three tests run in the lane gate's race battery, every
  package at `-race` twenty-wide on this box, or in its reproduction:
  the named test's `-race -count=20` run beside the heavy manifest's
  six packages' `-race` runs (triage, auth, ingest, db, ops and query,
  each a `-run` of one cheap test), inside a `race_slots` take or
  inside the gate's own battery, their pids recorded
- **THEN** the golden answers its 1,000 keys with no breach, the
  shuffled pass agrees on every key, and the isolation test reads the
  `step_budget` breach, twenty runs of twenty

#### Scenario: An uncounted loop is planted
- **WHEN** the step statement is dropped from every loop body (the
  instrumentation's one loop case) in a scratch copy, the test
  unmodified
- **THEN** the isolation test fails first at its batch bound (`the
  batch took ...: the spinner sank it`), and with that bound lifted in
  the same copy reads `want breach step_budget, got result_wall`, the
  before red's own line; the golden is not part of this mutant (a
  counter changes no key)

#### Scenario: A batch stops at its first breach
- **WHEN** a scratch edit makes `KeyBatch` return at the first error
- **THEN** the isolation test fails its stats line (`want 499 keys and
  exactly one breach`), recorded

#### Scenario: A product mutant alters one key
- **WHEN** a scratch edit to the engine alters one result's key bytes
- **THEN** the golden fails with `N of 1000 keys differ from the
  spike's goja golden`, naming a result

#### Scenario: State survives a result
- **WHEN** a scratch edit lets one runtime's state survive a result
- **THEN** the shuffled second pass fails its stateful leg with `state
  survived a result`, and the shuffled pass disagrees where the leak
  reaches it

### Requirement: The lease law is driven by the finisher's own sweep

The lease test (`TestLeaseRefreshDelaysTimeoutFinish`) SHALL assert
its two facts through the finisher's own sweep run by the test, never
through a timer that races the finisher's window: the testrun's
creation backdated past the window so the lease is its only activity;
rounds of a lease refresh followed by one run of the finisher's sweep
(`finishTimedOut`), each asserted live with no finish event; then the
lapse, a stamp backdated past the window and one more sweep, asserted
finished with reason `timeout` and exactly one finish event. The
window SHALL be wide enough that no descheduling under the battery's
load can read a fresh stamp as stale between the refresh and the
sweep, with its figure and its reason stated (L3). The background
finisher the harness starts SHALL stay running; the claim's predicate
SHALL make the finish once.

#### Scenario: The battery loads the box
- **WHEN** the test runs in the lane gate's race battery or in its
  reproduction (the named test's `-race -count=20` run beside the
  heavy manifest's six packages' `-race` runs, inside a `race_slots`
  take or inside the gate's own battery, their pids recorded)
- **THEN** every round reads live, the lapse reads finished with
  reason `timeout`, and no timer's wake-up is part of the reading,
  twenty runs of twenty

#### Scenario: The lease leg is removed from the predicate
- **WHEN** a scratch edit drops the lease line from both dialect
  strings of the staleness predicate
- **THEN** the first round's assertion fails with `lifecycle =
  finished`, because the creation is older than the window and nothing
  else is fresh, and the red run is recorded

### Requirement: The search bar is asserted in the build that measures the product

The owner-shape search test SHALL assert its 100 ms latency bar only in
the non-race build, behind its quiet precondition as before
(`TestMessageSearchOwnerShapeEvidence`), and SHALL read the build's
identity from a `//go:build race` pair in its test package (a `race`
file and a `!race` file carrying one constant). Under the race
detector the latency leg SHALL record its five reads with the build's
name and skip naming the reading and the reason; it SHALL NOT assert
the bar and SHALL NOT pass on an unasserted bar. The exactness and the
size legs SHALL assert in both builds.

#### Scenario: Tier 1 runs without the detector
- **WHEN** the test runs in the non-race build on a quiet box
- **THEN** the bar is asserted and the reading is logged with its
  margin (the quiet reading against 100 ms)

#### Scenario: Tier 2 runs under the detector
- **WHEN** the test runs at `-race`
- **THEN** the latency leg logs its reading, skips naming the build
  and the detector's overhead, and the exactness and size legs still
  assert

#### Scenario: The box is loaded in the non-race build
- **WHEN** the non-race build reads the box over its quiet line before
  or after the five reads
- **THEN** the leg skips naming both readings and the search's time,
  and the bar is not asserted

#### Scenario: The product's margin is spent
- **WHEN** the non-race build's quiet reading rises above about 50 ms,
  half the bar
- **THEN** the reading is routed to the search's owner with its
  evidence, and a product fix is owed before any bar is widened

#### Scenario: A slow search is planted
- **WHEN** a scratch slowdown is planted in the query's FTS path (a
  product edit; the test unmodified)
- **THEN** the non-race build fails the bar on a quiet box, and the
  race build skips with the reading (the cost of the ruling, recorded)

### Requirement: Every test env closes its server before its database

Every test env in `internal/server` that constructs a `Server` SHALL
call that server's `Close` in its cleanup, AFTER the test listener
closes and BEFORE the database closes, so no env's planes outlive it.
The constructors are `NewWithOptions` and every function of the
package's non-test files that returns a `*Server` through it,
transitively (`New`, `server.go:224-225`; `NewWithVersions`,
`versioning.go:46-48`), qualified or not.
One shared helper SHALL state the order for the inline
`httptest.NewServer(srv.Handler())` sites; THE ORDER IS THE HELPER'S
CONTRACT, and the code review checks it at every adopted site (the
static law checks that a `Close` is present, not the order). A static
test SHALL refuse a test function that constructs a server without
either (a) a `t.Cleanup` or `defer` calling that variable's `Close` in
the same function, or (b) the variable handed to a helper, the shared
one included, whose own body the law checks closes its parameter by rule
(a);
returning the server to the caller does not count, and a construction
that is not assigned to a variable fails closed. Its ratchet list is
EMPTY and stays empty. A second server over the same database in one
test (a simulated restart) is a second plane and closes like the
first. A test that supplies and cancels its own `JobsCtx` keeps its
cancel and its wait and ALSO calls `Close`.

#### Scenario: A finished env leaves no plane in the shard
- **WHEN** a server shard's 40 minute cut-dump is read after the change
- **THEN** the plugin-plane and tus-pool goroutines number at most the
  running tests' planes (a plane's frames times the tests running at the
  cut), not one per finished env

#### Scenario: An env that skips Close fails the law
- **WHEN** a test constructs a server and its cleanup closes only the
  test listener and the database
- **THEN** the static law fails, naming the file and the function

#### Scenario: A removed Close is a red pin
- **WHEN** the helper's `Close` registration, or `Close`'s plane
  cancel, is removed (the named mutants)
- **THEN** the serial pin (the planes' goroutine count at most its
  baseline, after the envs finished, in its own bounded loop that
  prints the surviving stacks) fails, naming them, and the static law
  fails too for the helper's removal

#### Scenario: A removed wait is a red teardown-rows pin
- **WHEN** `Close`'s bounded wait on the plugin plane is removed (the
  named mutant)
- **THEN** the teardown-rows pin fails, since it reads the booked
  describes (a slowed `p.book`) immediately after `Close` returns
  without polling; the serial pin alone does not catch this mutant

#### Scenario: Helpers that return a server are judged by their own body
- **WHEN** a helper constructs a server and returns it (a boot helper
  that registers its own `Close`)
- **THEN** the law accepts it by its own function's cleanup, never by
  its name, and fails closed on a construction it cannot classify

#### Scenario: A stub server is exempt
- **WHEN** a test serves an upstream double with `httptest.NewServer`
  and no `Server` of ours
- **THEN** the law ignores it; its listener closes by `ts.Close` as
  before

### Requirement: A migrated test database is a copy of a template migrated once per binary

A test that needs a migrated SQLite database SHALL take it as a copy of
a template that the test binary migrated once, through the test-only
package `internal/testutil/dbtemplate`, and SHALL NOT run the embedded
migrations per test. The template SHALL be built by the open-and-migrate
path production uses (`db.Open`, then `(*DB).Migrate`) and by nothing
else: the helper SHALL run no migration logic of its own and no SQL
beyond its one checkpoint. The template SHALL be keyed by a digest of
the migrations set (the name and the bytes of every file the set
shows the SQLite dialect), so that a migration added, renamed or
edited means a new template and never a reused one. The build SHALL
run once per binary under a once, and every test in the binary, the
parallel ones included, SHALL receive a byte-identical copy of the
template in a directory of its own, opened through `db.Open` as the
fresh file was. A copy SHALL be what a fresh `Migrate` leaves a file:
the schema, the migrations' own rows and no row a test wrote; a test
that needs rows SHALL seed them into its copy after the copy, and the
template SHALL NOT be written after its build. The template SHALL
live under a root the binary owns and SHALL NOT be shared across
binaries or runs. A failed build SHALL fail every test that asks,
naming the migration and its error, and SHALL never serve an empty or
a partial template. The build SHALL run under a context of its own,
never the first asking test's, and the copy SHALL be refused when the
file it would write exists: the ask SHALL fail naming the path and
SHALL write nothing over it. A package routed to the template SHALL
open no fresh migration in its tests, except a migration-path test, a
no-schema test, a baseline-copy test or an internal test of the
package the helper imports (a `package db` file, which Go refuses to
wire to the helper), each named in its lane's zone.

#### Scenario: The first test asks

- **WHEN** the first test of a binary asks for a database
- **THEN** the embedded migrations run once into the template through
  `db.Open` and `Migrate`, and the test receives a copy; the next
  test's copy runs no migration

#### Scenario: Parallel tests ask at once

- **WHEN** tests marked `t.Parallel()` ask from many goroutines while
  the build runs
- **THEN** the migrations run once, every test receives a copy whose
  bytes equal the template's, and a run under the race detector
  reports no race

#### Scenario: A migration is added, renamed or edited

- **WHEN** a migration of the embedded set is added, renamed or edited
- **THEN** the digest differs, the template built from the new set is a
  new file, and a copy carries the change (a scratch table added by a
  scratch migration is listed by the copy's `sqlite_master`)

#### Scenario: The key is less than the set

- **WHEN** a key is the largest migration number in the set alone (the
  named mutant), and two migration sets differ in one existing file's
  bytes, then in a file's name
- **THEN** the two keys read equal while the digest's keys differ, in a
  unit test over two in-memory sets (the mutant red, in tree); an
  added file changes both keys, and no copy can go red against the
  mutant, since a binary builds only from the set it embeds

#### Scenario: A copy against a fresh migration

- **WHEN** a copy's `sqlite_master` rows and its `goose_db_version` rows
  (`version_id`, `is_applied`; never `tstamp`, which goose sets to the
  current time at each run) are compared with a file migrated freshly
  through `db.Open` and `Migrate` in the same test
- **THEN** the rows are equal, and the file-level pragmas (`journal_mode`,
  `auto_vacuum`, `page_size`, `encoding`) are equal

#### Scenario: A test needs a database with no test rows

- **WHEN** a test asks for a database to start from
- **THEN** its copy holds the schema and the migrations' own rows, and
  no row any test wrote

#### Scenario: A test seeds rows

- **WHEN** a test inserts rows into its copy
- **THEN** they are in that copy only, and the next copy has none of
  them

#### Scenario: A test opens a second connection on the file

- **WHEN** a test opens a second connection on the path the helper
  returned (a foreign writer holding the lock)
- **THEN** it sees what it saw on its fresh file, and the foreign-writer
  tests pass unchanged

#### Scenario: The build fails

- **WHEN** a migration of the embedded set fails
- **THEN** every test that asks fails naming the migration and its
  error, and no template is served

#### Scenario: The copy's path exists

- **WHEN** a routed helper asks for a copy at a path that already exists
- **THEN** the ask fails naming the path, and the file is left as it was

#### Scenario: A product file imports the helper

- **WHEN** a product file under `cmd/` or `internal/` imports the
  package, or the package enters a product binary's closure
- **THEN** the zone H guard fails naming the file and the package

#### Scenario: A routed package opens a fresh file and migrates it

- **WHEN** a test of a routed package opens a fresh file and migrates
  it, and the test is not named in its lane's zone as a migration-path
  test, a no-schema test, a baseline-copy test or an internal test of
  the package the helper imports (a `package db` file, which Go
  refuses to wire to the helper)
- **THEN** the review returns a fix verdict naming the test

### Requirement: A database fixture's template is removed on every exit path

The template's root SHALL be removed on every exit path of a routed
test binary, by two agents. The helper SHALL record the root in a
package variable before the first fallible step after creating it,
SHALL write the binary's pid into an owner file inside the root and
SHALL hold an exclusive lock on that file for the binary's life, and
the package's `TestMain` SHALL call the helper's removal after the
tests have run and before the exit; a failed removal SHALL turn a green
run into a failed one and name the root. Where the binary cannot run
the removal (a test's timeout ends the run before the tests' runner
returns), the root SHALL be removed by the next build: each build
SHALL remove every root of the helper's naming under the temp root
whose lock it takes, and every root with no owner file past a minute
old, and SHALL leave every root whose lock is held. A package routed to
the template SHALL have a `TestMain` that makes the call, and a package
without one SHALL gain one whose only business is the removal. A
removal before any template was built, and a second removal, SHALL be
no-ops.

#### Scenario: The binary ends

- **WHEN** a routed package's run ends, by passes, by failures or by a
  test's timeout
- **THEN** no `testorama-dbtemplate-*` root of that binary remains under
  the temp root once the run ended by its own exit (no root names the
  run's pid in its owner file), and a root left by the timeout's run,
  which the binary could not remove, is removed by the next build as a
  dead owner's

#### Scenario: A build meets a dead owner's root

- **WHEN** a build finds a root whose lock it takes, or a root with no
  owner file older than a minute
- **THEN** it removes that root before making its own

#### Scenario: A build meets a live owner's root

- **WHEN** a build finds a root whose lock is held by a running binary,
  whatever the root's age
- **THEN** it leaves the root and makes its own beside it

#### Scenario: The removal fails

- **WHEN** the root cannot be removed after a green run
- **THEN** the binary exits non-zero, naming the root

#### Scenario: No test asked

- **WHEN** a run of a routed package asks for no database
- **THEN** the removal is a no-op and the run's exit code is the tests'

#### Scenario: A routed package has no TestMain

- **WHEN** a lane routes a package's helper and leaves the binary with
  no removal
- **THEN** the review returns a fix verdict, and a leaked root under the
  temp root is its evidence

### Requirement: A vitest spec waits on a fact the component publishes

A vitest spec SHALL wait for a fact the mounted component itself
publishes (a toast in the store the mount installed, a mock's call
count after the component's settle, an element's attribute, a route's
query) and SHALL NOT read at an instant after a fixed number of
flushes, nor sleep for a fixed time and then read. The wait SHALL go
through the shared helper (`web/tests/helpers/stableFact.ts`), a poll
with ONE stated bound whose comment names the quiet-host measurement
it is a multiple of and the fact it proves; the clock SHALL bound only
how long the fact is awaited and SHALL never be the oracle, and a
widened bound SHALL NOT be the fix of a red. A fact behind the
component's own timer (a debounce, a cadence) SHALL be reached with
fake timers advanced by that timer's duration once, the product's
constant cited by its source line, and then read once. A store the
mounted component reads SHALL be read back, and written, through the
mount's own Pinia instance, never through a store resolved against
whatever Pinia is active at the moment. This binds positive reads, store actions, and absence assertions
(such as asserting zero toasts after inert key presses) alike across
new and converted mounted-view specs (the nineteen pre-existing
sibling mounted-view specs carrying bare `useToastStore()` calls are
ledgered as returned candidates in `fix-defects-inert-keys-toast`,
not swept here): a bare `useToastStore()` in a mounted-view spec is
the defect class because an orphaned auto-dismissal timer from an
earlier real-timer cell invoking Pinia's wrapped action calls
`setActivePinia` with the earlier cell's Pinia, hijacking the global
active Pinia so bare `useToastStore()` reads another cell's live
toast (or empty store) instead of the mount's own
(`fix-defects-inert-keys-toast`, `web/tests/defectsWorkflows.spec.ts`
and `web/tests/helpers/stableFact.ts`'s `toastsOf` / `piniaOf` /
`drainToasts`). `fix-test-mechanics-batch-5` retires that nineteen-spec grandfathering
whole: EVERY mounted-view spec under `web/tests/` SHALL bind its mount's
own Pinia (`global.plugins`) and resolve toast reads, absence assertions,
and store actions through `toastsOf` / `piniaOf` (zero bare
`useToastStore()` calls), enforced by a static TypeScript AST guard
(`web/tests/toastStoreLaw.spec.ts`) with an EMPTY ratchet list (only the
hijack pin itself, `web/tests/helpers/stableFact.spec.ts`, allowlisted
and floored). Every converted spec SHALL be
proven by a mutant: the product's publication removed in a scratch
copy turns the spec red naming the fact it awaited, and by a second
mutant that proves the WAIT: in a scratch copy the publication is held
back (the push or the resolve moved behind one macrotask, or behind
the component's own timer); the converted spec passes on that copy,
and the same copy with the wait removed (the early read restored) fails
naming the fact; both reds recorded. A green under load after the
conversion is evidence, never the oracle.

#### Scenario: A toast is read at an instant
- **WHEN** a spec asserts a toast after a click whose push sits behind
  a request the component resolves
- **THEN** it awaits the helper on the toast store's text, read
  through the mount's own Pinia, and the assertion follows the wait;
  no fixed number of flushes precedes the read

#### Scenario: A count sits behind a debounce
- **WHEN** a spec asserts a call count that the component's own
  debounce produces
- **THEN** it uses fake timers, advances by the debounce's duration
  (the product's constant, its source line cited), flushes, and reads
  the count once; it never sleeps on the real clock and then reads

#### Scenario: The fact is never published
- **WHEN** the mutant removes the product's publication (the toast's
  push, the settle's refetch) in a scratch copy
- **THEN** the helper times out, the spec fails naming the fact it
  awaited and the last value it read, and the copy is discarded

#### Scenario: The wait is removed
- **WHEN** the publication is held back in a scratch copy (the push or
  the resolve moved behind one macrotask, or behind the component's
  own timer) and the converted spec runs
- **THEN** it passes on that copy (the wait reaches the fact), and the
  same copy with the wait removed (the early read restored) fails
  naming the fact; both reds are recorded before the copy is discarded,
  and the first mutant alone proves nothing about the wait, since it
  reddens the old instant read just the same

#### Scenario: The store is another instance
- **WHEN** a spec writes a store the mounted component reads, or
  reads one back
- **THEN** both go through the mount's own Pinia instance (the
  helper's reader), and a write to another instance, which no wait can
  ever see, is a review finding

#### Scenario: The clock is read as the oracle
- **WHEN** a converted spec is the only bound the helper's timeout
  covers
- **THEN** the bound's comment states the quiet measurement, the
  multiple and the fact proved, and the review refuses a bound widened
  to make a red green

#### Scenario: A global Pinia is proposed for the setup file
- **WHEN** a lane would install a Pinia for every spec file to clear a
  cluster of "no active Pinia" reds
- **THEN** the review refuses it: the shape is a mount helper or the
  spec's own `beforeEach`, because a global instance would mask a
  store read before the app installs one

#### Scenario: A mounted-view toast read or absence assertion uses the mount's own Pinia
- **WHEN** a cell in a new or converted mounted-view spec asserts
  that inert actions emit zero toasts, or reads or invokes any toast
  store action, in a file whose earlier cells pushed toasts on real
  timers
- **THEN** the cell reads and invokes the toast store through the
  mount's own Pinia (`toastsOf` / `piniaOf`), never through bare
  `useToastStore()`, so an active-Pinia switch from another instance
  can neither inject a foreign toast nor hide a real one, while a
  mutant that alters the mounted view's toast publication (such as
  making an inert key push a toast or dropping a positive toast)
  reds immediately

#### Scenario: A bare useToastStore call in any mounted-view spec fails the static guard
- **WHEN** any mounted-view spec under `web/tests/` (any spec importing
  `mount`, `shallowMount`, or `createTrackedMount`, other than the
  allowlisted hijack pin `web/tests/helpers/stableFact.spec.ts`) invokes
  `useToastStore()` with zero arguments (directly or via a static or
  dynamic import alias)
- **THEN** `web/tests/toastStoreLaw.spec.ts` fails naming the file and
  offending call with zero grandfathered ratchet entries, and passes only
  once every mounted-view spec uses the mount's own Pinia

#### Scenario: A mounted-view spec reads toasts through the law's helper
- **WHEN** the dashboards landing's refused-save cell
  (`web/tests/dashboardShellRoutes.spec.ts`, "a refused save says so and
  the read-only board stays") reads the toast it asserts
- **THEN** it reads it through `toastsOf(wrapper)`, the mount's own
  Pinia, and `web/tests/toastStoreLaw.spec.ts` passes with its ratchet
  empty; a bare `useToastStore()` in that cell reds the law naming the
  file, and a landing that publishes no toast on a refused save reds the
  cell

### Requirement: A test finds the repository from its working directory

A test that reads the repository's own files SHALL find them from its
working directory, which `go test` sets to the package's directory, and
SHALL never derive a path from the file name the compiler recorded
(`runtime.Caller`): under `-trimpath` that name is a module path and no
file. A static test SHALL refuse a new use, since a run without the
flag, CI's among them, cannot see the defect.

#### Scenario: The suite under the flag
- **WHEN** the whole Go suite runs with `-trimpath` in a tree that holds
  a built web bundle
- **THEN** it gives the verdicts it gives without the flag, the
  serverless flavor's closure guard still finding no embedded web file

#### Scenario: A new test asks the compiler where it is
- **WHEN** a test file starts to build a path from `runtime.Caller`
- **THEN** the static test fails naming the file

### Requirement: The journey recipe is ready only when its own server answers

The journey server recipe SHALL report ready only when the pid it recorded
holds the listening socket that a connection to its port reaches, that pid runs
the checkout's own journey binary, and `/healthz` answers. Otherwise it SHALL
fail before any seed runs, name the port's holder where the system tells it,
and signal no process. A build stamp SHALL NOT stand for this: two clones at
one commit carry the same one.

#### Scenario: A stranger holds the port
- **WHEN** another server answers `/healthz` on the recipe's port and the
  recipe runs
- **THEN** it fails naming that process, no request of a seed reaches it, and
  it is still running

#### Scenario: A free port
- **WHEN** the recipe runs on a free port
- **THEN** its own server holds the port and the recipe reports ready, and a
  second run finds that server and reports ready again

#### Scenario: The pidfile names another process
- **WHEN** the recorded pid is alive and the port is held by a different one
- **THEN** the recipe refuses

### Requirement: A vitest spec stops what its mounted views started

The report's spec (`web/tests/testRunReport.spec.ts`) SHALL unmount every view
it mounted in its own teardown (`enableAutoUnmount`), so that a cell which
returns or fails early leaves no timer to fire after its environment is gone. A
new spec whose views start intervals or live subscriptions, and an existing one
changed to cure a leaked timer, SHALL do the same (`enableAutoUnmount`,
`onTestFinished` or `afterEach`); the other existing specs, many of which
unmount only at the end of each cell, are not swept here. The teardown SHALL NOT
replace a timer or swallow an error.

#### Scenario: A cell returns without unmounting
- **WHEN** a cell of the report's spec ends with its view mounted
- **THEN** the view is unmounted after it, and at the file's end neither the
  live poll nor the finished run's cadence is pending

### Requirement: A vitest cell reads the same alone and in a whole run

A spec on a fake clock SHALL preload every late part its cells read, because a
first import is real I/O that the clock cannot advance. A cell that claims what
the reader sees while a read hangs SHALL assert that the read was asked.

#### Scenario: The cell runs alone
- **WHEN** the hanging-refetch cell runs as the only cell of its file
- **THEN** it passes as it does in the whole run

#### Scenario: The loading guard is removed
- **WHEN** a mutant shows the Defects placeholder on every read, rows or not
- **THEN** the cell fails

### Requirement: The result view's audit cell states its own time limit

The cell SHALL state its own limit, with the measurement in its comment: the
result view's History, Retries, Defects and external page audit is several
full-page reads in one, and it keeps every one of them.

#### Scenario: Beside another journey file
- **WHEN** the cell runs while a second journey file runs against the same
  server
- **THEN** it passes under its stated limit

