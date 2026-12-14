# server-ops Specification (delta)

## ADDED Requirements

### Requirement: Server.Close settles the planes it owns

`Server.Close` SHALL end the background planes the server owns and
SHALL NOT return, past a stated bound, before the planes that write to
the database have settled. The planes `Close` ends and waits for are
THREE, and only these three: the tus completion pool, the plugin plane
(its audit drainer, its generation drainer, its watchers and the
generation's host and processes) and the analytics forward loop. The
plugin plane and the analytics loop end when EITHER the caller's
`Options.JobsCtx` or the server's own lifecycle is done (the caller's
context keeps ending them as before). The live manager and the planes
that default to the server's lifecycle (the jobs registry, the triage
consumer, the tracker plane) keep ending on `Close` by default, and the
jobs registry, the triage consumer and the tracker plane KEEP the
caller-owned lifetime of an explicit `Options.JobsCtx`, `TriageCtx` or
`TrackerCtx`, which `Close` does not end; `Close`'s doc comment says
so. A server that is never closed keeps its process-exit semantics.
`Close` SHALL wait for the tus pool (at most `tusCloseWait`, 5 s) and
then for the plugin plane's teardown (every buffered lifecycle audit
row written, every reported detector describe booked, the host stopped)
and the analytics forward loop, together for at most 10 s, so a `Close`
that waits on both takes at most 15 s (5 s + 10 s); past a bound it logs
that the plane did not settle and proceeds, as it does for the tus pool.
A config reload that arrives after `Close` has begun, or is in flight
when it begins, SHALL start no plugin host, spawn no process and attach
no generation: the rebuild checks the lifecycle under its mutex after
the previous generation's reap and before anything is written or
spawned.

#### Scenario: A closed server leaves no plane behind
- **WHEN** a server is built and then closed (with or without a
  caller-supplied `JobsCtx`)
- **THEN** the goroutines of its plugin plane and its tus pool are gone,
  by a goroutine dump, once `Close` has returned (bounded poll for the
  frames' last return), and the count is AT MOST the count before it
  was built (an earlier test's teardown may still be finishing)

#### Scenario: Close settles the plugin plane before the database closes
- **WHEN** the plugin plane has buffered audit rows or an unbooked
  detector describe and `Close` runs
- **THEN** the rows are written and the bookings made before `Close`
  returns, read immediately and without polling, so a database closed
  right after it loses none

#### Scenario: The caller's context still ends the plane
- **WHEN** a test cancels the `JobsCtx` it supplied and waits on
  `WaitPluginTeardown`
- **THEN** the plane settles as before, and a later `Close` returns
  without waiting on it

#### Scenario: A wedged plane does not hang Close
- **WHEN** the plugin plane cannot settle within the bound
- **THEN** `Close` logs "plugins: plane did not settle at close;
  proceeding" and returns, the tus pool's precedent; the worst case is
  the 5 s tus wait plus the 10 s plane wait, 15 s

#### Scenario: A reload after Close starts nothing
- **WHEN** a config reload that would enable plugins arrives after
  `Close` was called, or is blocked reaping the previous generation
  when `Close` begins
- **THEN** no host is loaded, no process is spawned and no generation
  is attached, and the plane's teardown has not been undone

#### Scenario: A caller-supplied jobs context keeps its lifetime
- **WHEN** a server is built with its own `JobsCtx` (or `TriageCtx`,
  `TrackerCtx`) and `Close` runs
- **THEN** the jobs registry (or triage consumer, or tracker plane) on
  that context still ends only when the caller cancels it, as before;
  the plugin plane and the analytics loop end on `Close`

#### Scenario: Close is idempotent
- **WHEN** `Close` is called twice, or after the caller cancelled its
  context
- **THEN** the second call returns at once and nothing panics
