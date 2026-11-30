# server-ops Specification (delta)

## ADDED Requirements

### Requirement: Server.Close settles every plane it started

`Server.Close` SHALL end every background plane the server started and
SHALL NOT return, past a stated bound, before the planes that write to
the database have settled: the live manager, the jobs registry, the
triage consumer, the tracker plane, the tus completion pool, the
plugin plane (its audit drainer, its generation drainer, its watchers
and the generation's host and processes) and the analytics forward
loop. A plane whose context the caller supplied (`Options.JobsCtx`,
`TriageCtx`, `TrackerCtx`) SHALL keep ending on that context as
before, and SHALL ALSO end on `Close`: the plane's lifecycle is done
when either the caller's context or the server's own is done. A
server that is never closed keeps its process-exit semantics. `Close`
SHALL wait for the plugin plane's teardown (every buffered lifecycle
audit row written, every reported detector describe booked, the host
stopped) for at most a stated bound, and past it log that the plane
did not settle and proceed, as it does for the tus pool.

#### Scenario: A closed server leaves no plane behind
- **WHEN** a server is built and then closed (with or without a
  caller-supplied `JobsCtx`)
- **THEN** the goroutines of its plugin plane and its tus pool are gone,
  by a goroutine dump, once `Close` has returned (bounded poll for the
  frames' last return), and the count is the count before it was built

#### Scenario: Close settles the plugin plane before the database closes
- **WHEN** the plugin plane has buffered audit rows or an unbooked
  detector describe and `Close` runs
- **THEN** the rows are written and the bookings made before `Close`
  returns, so a database closed right after it loses none

#### Scenario: The caller's context still ends the plane
- **WHEN** a test cancels the `JobsCtx` it supplied and waits on
  `WaitPluginTeardown`
- **THEN** the plane settles as before, and a later `Close` returns
  without waiting on it

#### Scenario: A wedged plane does not hang Close
- **WHEN** the plugin plane cannot settle within the bound
- **THEN** `Close` logs "plugins: plane did not settle at close;
  proceeding" and returns, the tus pool's precedent

#### Scenario: Close is idempotent
- **WHEN** `Close` is called twice, or after the caller cancelled its
  context
- **THEN** the second call returns at once and nothing panics
