# test-harness Specification (delta)

## ADDED Requirements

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
