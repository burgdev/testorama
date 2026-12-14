# server-ops Specification (delta)

## MODIFIED Requirements

### Requirement: Server.Close settles the planes it owns
`Server.Close` SHALL end every background plane the server owns, and
SHALL NOT return, past a stated bound, before the planes that write to
the database have settled. EVERY plane the server starts ends when the
server's own lifecycle is done (`Close`), and a plane that takes a
caller's context (`Options.JobsCtx`, `TriageCtx` or `TrackerCtx`) ALSO
ends when that context is done, whichever comes first. The planes on
the server's own lifecycle ALONE, which take no caller's context: the
tus completion pool and the live manager. The planes that end on
`Close` AND on a caller's context: the plugin plane (its audit drainer,
its generation drainer, its watchers and the generation's host and
processes) and the analytics forward loop (both on `JobsCtx`), the jobs
registry (with the
remote-imports plane and the job lanes it parents; `JobsCtx`), the
triage consumer (`TriageCtx`) and the tracker plane (`TrackerCtx`). NO
plane keeps a caller-owned lifetime past
`Close`; the derivation is ONE helper, the same for every plane that
takes a caller's context, and `Close` never cancels the caller's own
context (a caller that reused it for a second server keeps it). The
planes that write to the database are THREE, and only these three, and
they are the ones `Close` waits for: the tus pool (at most
`tusCloseWait`, 5 s), then the plugin plane's teardown (every buffered
lifecycle audit row written, every reported detector describe booked,
the host stopped) and the analytics forward loop together for at most
10 s, so a `Close` that waits on both takes at most 15 s (5 s + 10 s);
past a bound it logs that the plane did not settle and proceeds. The
jobs registry, the triage consumer and the tracker plane end at their
next tick on the ended context, and `Close` does not wait for them (a
pass caught mid-flight returns at its first query; an interrupted job
leaves its lease to expire and the next boot re-runs it); `Close`
releases every derived lifecycle, so a closed server holds nothing. A
server that is never closed keeps its process-exit semantics. A config
reload that arrives after `Close` has begun, or is in flight when it
begins, SHALL start no plugin host, spawn no process and attach no
generation: the rebuild checks the lifecycle under its mutex after
the previous generation's reap and before anything is written or
spawned.

#### Scenario: A closed server leaves no plane behind
- **WHEN** a server is built and then closed (with or without a
  caller-supplied `JobsCtx`, `TriageCtx` or `TrackerCtx`)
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

#### Scenario: A caller-supplied context ends on Close too
- **WHEN** a server is built with its own `JobsCtx`, `TriageCtx` or
  `TrackerCtx` and `Close` runs while the caller has not cancelled it
- **THEN** the jobs registry, the triage consumer and the tracker plane
  (whichever the context drives) end on the context `Close` derived
  from it, and the caller's context itself is NOT cancelled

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

#### Scenario: Close is idempotent
- **WHEN** `Close` is called twice, or after the caller cancelled its
  context
- **THEN** the second call returns at once and nothing panics

## ADDED Requirements

### Requirement: Every production stop path closes its server
Every production stop path SHALL close the `server.Server` it built:
the full server (`internal/commands/full/serve.go`) on EVERY exit path
after the construction (the graceful stop, the worker-only role's
stop, a serve error, a listener or boot failure after the server
exists), and the offline listener (`internal/offline`) in its `Close`,
its `Listen` leaving no server unclosed on a bind failure either (it
binds before it builds, or closes the server it built before
returning the error). The close SHALL run AFTER the HTTP server's
`Shutdown` on a path that served, and BEFORE the database closes (the
config manager's watcher stopping before it is harmless: no new reload
arrives, and one in flight is made inert by the reload guard), so the
plugin host and its processes are reaped, the plugin plane's buffered
audit rows and describe bookings are written, the analytics
forward loop ends and the tus completion pool drains against an open
database. The mechanism SHALL be total by construction (one deferred
call registered at the construction), never a per-branch discipline.
A stop SHALL stay bounded: the HTTP `Shutdown`'s own budget, the
telemetry flush's bound (2 s, when OTel is on) and `Close`'s 15 s
worst case, each bound logged when crossed; a healthy stop adds
milliseconds.

#### Scenario: The telemetry flush cannot hold the stop
- **WHEN** the full server runs with OTel on and its collector
  unreachable, and receives SIGTERM
- **THEN** the flush waits at most its 2 s bound, `closeServer` runs
  before the process exits, and SIGTERM to exit stays under about 3 s

#### Scenario: The full server's graceful stop tears the plugin plane down
- **WHEN** the full server receives SIGINT or SIGTERM while serving
- **THEN** the HTTP server shuts down, the server's `Close` runs before
  the database closes, the process exits
  0, and a plugin host that ran is stopped with its teardown audit
  row written

#### Scenario: The worker-only role stops its jobs
- **WHEN** a process with `TESTORAMA_ROLES=worker` receives the stop
  signal
- **THEN** its server's `Close` runs before the database closes, ending
  the jobs registry's loops and the planes it owns

#### Scenario: An exit after the construction closes too
- **WHEN** `Serve` returns on any path after the server was built (a
  reconcile-interval parse error, a listener bind failure, a serve
  error)
- **THEN** the server's `Close` ran exactly once before the deferred
  database close

#### Scenario: The offline listener settles its server
- **WHEN** the offline listener's `Close` runs
- **THEN** the Testorama server it built is closed after the
  `http.Server`'s shutdown and before the socket closes, and its
  planes are settled before the scratch database closes

#### Scenario: The offline bind failure leaves no server behind
- **WHEN** the offline `Listen` cannot bind its loopback port
- **THEN** no `server.Server` is left unclosed: `Listen` built none (the
  bind precedes the build) or closed the one it built before returning
  the error
