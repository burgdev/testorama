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
tus completion pool, the live manager and the detached ingests (the
accepted batches outliving their requests, `add-storage-backpressure`)
and the access recorder's cadence loop (the stamp flush's ticker,
`add-access-aware-retention`).
The planes that end on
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
planes that write to the database are FIVE, and only these five, and
they are the ones `Close` waits for: the tus pool (at most
`tusCloseWait`, 5 s), then the detached ingests (already past their
shutdown grace, below; at most `ingestCloseWait`, 10 s), then the plugin plane's teardown (every buffered
lifecycle audit row written, every reported detector describe booked,
the host stopped) and the analytics forward loop together for at most
10 s, then the access recorder's final flush (at most `accessFlushWait`,
2 s, best-effort: the stamp law's own failure mode covers the loss), so
a `Close` that waits on all of them takes at most 37 s
(the grace's 10 s + 5 s + 10 s + 10 s + 2 s);
past a bound it logs that the plane did not settle and proceeds. The
jobs registry, the triage consumer and the tracker plane end at their
next tick on the ended context, and `Close` does not wait for them (a
pass caught mid-flight returns at its first query; its release is
attempted under a context of its own and `Close` does not wait for it: a
release that lands hands the job over at once, one that does not leaves
the lease to expire and the next boot re-runs it); `Close`
releases every derived lifecycle, so a closed server holds nothing. A
server that is never closed keeps its process-exit semantics. A config
reload that arrives after `Close` has ended the server's lifecycle, or
is in flight when it ends it, SHALL start no plugin host, spawn no
process and attach no generation: the rebuild checks the lifecycle under
its mutex after the previous generation's reap and before anything is
written or spawned. A reload served inside the shutdown grace (below)
acts as before the stop, and the generation it attaches is torn down
with the lifecycle before `Close` returns, under the plane's own bound.

THE SHUTDOWN GRACE: before it ends the server's lifecycle, `Close` SHALL
wait for the detached ingests in flight, at most 10 s (a fixed bound, the
HTTP `Shutdown`'s own; no setting), with every plane an ingest uses still
running. A batch that ends inside the grace ends as it would with no
shutdown. A batch still running when the grace ends is cancelled with the
lifecycle (the `ingest` requirement "An accepted batch outlives its
client's request"), and one Warn line says the grace expired. With no
detached ingest in flight the grace costs nothing.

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
  the 10 s shutdown grace plus the 5 s tus wait plus the 10 s ingest
  wait plus the 10 s plane wait plus the 2 s access-recorder flush, 37 s

#### Scenario: A reload after Close starts nothing
- **WHEN** a config reload that would enable plugins arrives after
  `Close` ended the server's lifecycle, or is blocked reaping the
  previous generation when `Close` ends it
- **THEN** no host is loaded, no process is spawned and no generation
  is attached, and the plane's teardown has not been undone

#### Scenario: Close is idempotent
- **WHEN** `Close` is called twice, or after the caller cancelled its
  context
- **THEN** the second call returns at once and nothing panics

#### Scenario: Close cancels and waits for the detached ingests
- **WHEN** an accepted batch runs on its detached context
  (`add-storage-backpressure`) and `Close` runs while a storage call
  of it is in flight
- **THEN** once the shutdown grace has ended with the batch still
  running, `Close` cancels the batch with the server's lifecycle and
  returns only after the ingest ended (or the bound expired, logged
  as the tus pool's precedent), never with a detached ingest still
  running against the caller's next teardown step; the wait removed
  reds it

#### Scenario: A batch that ends inside the grace is committed
- **WHEN** `Close` runs while an accepted batch is mid-flight and the
  batch needs less than the grace to end
- **THEN** `Close` returns after the batch committed: a connected client
  receives its 200, the results are in the database, no 503 and no
  grace-expired line; the lifecycle ended before the wait reds it with a
  503

#### Scenario: A batch past the grace is cancelled
- **WHEN** `Close` runs while an accepted batch's storage call stalls
  past the grace
- **THEN** `Close` does not cancel it before the grace ended, then does:
  a connected client receives the 503 `shutting-down`, one Warn line
  says the grace expired, and no ingest goroutine remains; no
  cancellation after the grace reds it with the batch still counted at
  `ingestCloseWait`'s end

#### Scenario: Close flushes the access recorder
- **WHEN** a run is read within the last cadence before the server
  closes
- **THEN** the close's final flush lands the stamp (bounded by
  `accessFlushWait`), and a flush that fails past the bound logs and
  proceeds — the lost cadence is the stamp law's stated failure mode,
  and the cadence loop is gone once `Close` has returned

### Requirement: Every production stop path closes its server
Every production stop path SHALL close the `server.Server` it built:
the full server (`internal/commands/full/serve.go`) on EVERY exit path
after the construction (the graceful stop, the worker-only role's
stop, a serve error, a listener or boot failure after the server
exists), the server-only binary (`cmd/testorama-srv`) on its graceful
stop, also when the HTTP `Shutdown` ends at its budget with a request
still waiting, and the offline listener (`internal/offline`) in its `Close`,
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
telemetry flush's bound (2 s, when OTel is on) and `Close`'s 37 s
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

#### Scenario: The server-only binary closes after a late shutdown
- **WHEN** `cmd/testorama-srv` receives the stop signal while a request
  outlasts the HTTP `Shutdown`'s budget
- **THEN** the server's `Close` still runs, before the database closes,
  and the process reports the `Shutdown`'s error as today; a return
  before the close reds it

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
