# test-harness Specification (delta)

## ADDED Requirements

### Requirement: Every test env closes its server before its database

Every test env in `internal/server` that constructs a `Server` SHALL
call that server's `Close` in its cleanup, AFTER the test listener
closes and BEFORE the database closes, so no env's planes outlive it.
One shared helper SHALL state the order for the inline
`httptest.NewServer(srv.Handler())` sites, and a static test SHALL
refuse a test function that constructs a server without a `Close` of
that server in the same function, against a ratchet list that is EMPTY
and stays empty. A second server over the same database in one test
(a simulated restart) is a second plane and closes like the first. A
test that supplies and cancels its own `JobsCtx` keeps its cancel and
its wait and ALSO calls `Close`.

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
- **THEN** the serial pin (the planes' goroutine count against its
  baseline, after the envs finished) fails, naming the surviving
  stacks

#### Scenario: A stub server is exempt
- **WHEN** a test serves an upstream double with `httptest.NewServer`
  and no `Server` of ours
- **THEN** the law ignores it; its listener closes by `ts.Close` as
  before
