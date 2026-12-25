# server-ops Specification (delta)

## MODIFIED Requirements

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
The handbook's stop commands (the database and storage page's backup
example and stop-bound sentence, and the upgrade page's basic upgrade)
SHALL give `docker stop` more than that worst case of 49 s with room to
spare: `-t 60`.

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

#### Scenario: The handbook's stop timeout
- **WHEN** a reader copies the backup example's stop command, reads the
  stop-bound sentence, or copies the upgrade page's stop command
- **THEN** each reads `docker stop -t 60`, eleven seconds above the 49 s
  a stop can take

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
