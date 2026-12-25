# server-ops Specification

## Purpose

Running the server: SPA serving and deployment modes, TLS and trusted proxies, health and metrics endpoints, and the durable scheduling tick that fires existing job shapes.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `scheduling` — 5 requirements — the durable schedule tick over existing job shapes — secondary: the schedule.failed alert joins the notify plane (integrations)
- `static-ui` — 4 requirements — runtime-configurable SPA serving, CORS, the UI container image
- `observability` — 3 requirements — health and product-metrics endpoints, honest ingest counters
- `tls` — 1 requirement — trusted-proxy client resolution and optional TLS — secondary: a security-relevant serving law
## Requirements
### Requirement: Project schedules fire existing job shapes on a persisted cadence

A schedule SHALL be a project-scoped entity carrying a name (unique
within its project), exactly one cadence — a 5-field local-time cron
expression OR an every-N interval with an optional `HH:MM` anchor (the
maintenance-window semantics) — and a typed action document. Today the
action type SHALL be exactly `import` (the URL import: `url`, optional
`format`, `ref`, named `credential`, `finish`); unknown action types
SHALL be refused at write time. The next due slot SHALL be persisted,
and firing SHALL enqueue the action as the EXISTING remote-import job
(shape, guard, idempotent ingest, status route, ownership audit row) —
a schedule SHALL NOT introduce a new execution path. Writes SHALL
require the `schedules:write` scope (the maintainer bundle); reads
SHALL ride `schedules:read` (covered by the `read:*` wildcard).

#### Scenario: Cron cadence fires through the existing import job

- **WHEN** a schedule `"*/30 9-17 * * 1-5"` with an import action reaches a due slot
- **THEN** the tick enqueues the same remote-import job the project-scoped import route enqueues, the schedule row records the pending job, and the job is inspectable through the standard project-scoped status route

#### Scenario: Cadence validation

- **WHEN** a create or update carries both cron and every, neither, an interval below one minute, an anchor without every, an unknown action type, a non-absolute or userinfo-carrying URL, or a raw secret value anywhere in the body
- **THEN** the write refuses with a 400 naming the violated rule, and no row is stored

### Requirement: The tick settles every fire from durable state

The scheduler SHALL run as one DB-leased jobs-registry job
(`schedule.tick`), single-writer across worker processes. Per due
schedule it SHALL settle any pending fire from the fired job's durable
outcome before firing again: a successful import SHALL reset the
consecutive-failure streak; a failed import, an interrupted run
(expired lease, no outcome) or a fire that never started (grace 15
minutes) SHALL bump it. Every fire, catch-up skip and settle SHALL
write an audit row (actor `system`). While a fired import is pending,
its schedule SHALL NOT fire again behind it.

#### Scenario: Failed import bumps the streak and alerts at the threshold

- **WHEN** a schedule's fired import fails on three consecutive fires (the default threshold)
- **THEN** each failed settle at or beyond the threshold writes one project-scoped `schedule.failed` event to the outbox carrying the schedule, its action and the streak, matchable by notify subscriptions

#### Scenario: Recovery clears the streak

- **WHEN** a schedule with a failure streak next settles a successful import
- **THEN** the streak resets to zero and no new alert event is emitted

### Requirement: Missed slots SHALL follow the deployment catch-up policy
A due slot more than one whole period stale (the server was down) SHALL be
treated as missed: under the default `skip` policy the tick SHALL advance the slot to the
next future time without firing (audited as a skip); under `run-once` it SHALL fire exactly
once at the first tick after boot and then advance — never a burst replay of the missed
slots. On-time slots SHALL fire and advance a full period from the fired slot (stable
cadence, no drift from tick jitter). The policy SHALL come from `TESTORAMA_SCHEDULE_CATCHUP`
(default `skip`); the alert threshold from `TESTORAMA_SCHEDULE_ALERT_AFTER` (default 3, 0
disables).

#### Scenario: Skip policy after downtime

- **WHEN** a nightly schedule's slot is three days stale at boot under the default policy
- **THEN** the tick advances to the next future slot without firing and audits the skip

#### Scenario: Run-once policy after downtime

- **WHEN** the same stale slot is evaluated under `run-once`
- **THEN** the tick fires exactly one import and advances the slot past now

### Requirement: Enable, disable and update are honest state transitions

Enabling a schedule SHALL recompute the next slot from now (no
catch-up for the disabled span) and reset the failure streak;
disabling SHALL stop firing while still settling an in-flight import.
Updating (full replace) SHALL revalidate, recompute the next slot and
reset the streak, while an in-flight pending fire survives the edit
and settles. Deleting a schedule SHALL leave its fired imports'
durable records intact (they are ordinary remote-import jobs).

#### Scenario: Disabled schedule with an in-flight fire

- **WHEN** a schedule is disabled while its fired import is still running
- **THEN** no new slot fires, and the in-flight import still settles (ok or error) on the tick

### Requirement: The alert event joins the subscribable set

`schedule.failed` SHALL be a subscribable event type in the notify
plane's closed set (both the notify model and the plugin wire
contract), project-scoped, so a subscription naming it (or the
wildcard) receives the alert through the router like any other event.

#### Scenario: Subscription matches the alert

- **WHEN** a subscription on event type `schedule.failed` exists for the project and a schedule's streak reaches the threshold
- **THEN** the router delivers the event through the subscribed channel per its digest mode

### Requirement: Runtime-configurable SPA

The web dist MUST ship a runtime env.js (placeholder values) loaded
before the bundle; empty values MUST mean same-origin (embedded mode
byte-identical to today). The API client MUST route through apiBase()
and report links through reportBase() from that env.

#### Scenario: Same-origin default

- **WHEN** env.js values are empty
- **THEN** all requests and report links are relative — identical to
  the embedded binary's UI

#### Scenario: Split deployment config

- **WHEN** a container sets TESTORAMA_API_URL and rewrites env.js at
  startup
- **THEN** the SPA calls that API origin and links report URLs there
  without any rebuild

### Requirement: UI container image

The repo MUST build an nginx-based UI image: multi-stage (pnpm build →
nginx + startup env.js rewrite), SPA route fallback, env.js served
no-store, hashed assets immutable; a proxy variant proxies /api and
report mounts to the server (same-origin, no config).

#### Scenario: Startup rewrite

- **WHEN** the container starts with env vars set
- **THEN** env.js contains the values and clients see them on next
  visit (no-store)

### Requirement: Server CORS for split mode

The server MUST support an http.cors_origins allowlist (default empty:
no CORS headers) covering the API surface for cross-origin UIs.

#### Scenario: Allowed origin

- **WHEN** the UI origin is allowlisted
- **THEN** preflight and actual API requests from it succeed

#### Scenario: Default denies

- **WHEN** no origins are configured
- **THEN** no CORS headers are emitted

### Requirement: Compressed wire serving with named exclusions
The server SHALL negotiate gzip content-coding on `Accept-Encoding: gzip`
(q-values respected) for responses with compressible content types (JSON,
text, JavaScript, SVG) above a small size threshold, and SHALL stamp
`Vary: Accept-Encoding` on every response eligible for compression —
including identity-served ones — so shared caches never mix encodings.

#### Scenario: A heavy JSON response compresses
- **WHEN** a client sends `Accept-Encoding: gzip` for an API response whose body exceeds 1 KiB (a results page, a tree root, the testruns list)
- **THEN** the response carries `Content-Encoding: gzip` and `Vary: Accept-Encoding`, and the body gunzips to the exact identity payload at a fraction of its size

#### Scenario: Sub-threshold responses stay identity
- **WHEN** an eligible response body is at or below the threshold (~1 KiB, e.g. a health or error envelope)
- **THEN** no `Content-Encoding` is applied (the CPU and framing overhead would exceed the saving)

#### Scenario: The live-update stream is never compressed
- **WHEN** the SSE events stream (`text/event-stream`) is served to a gzip-capable client
- **THEN** the response stays identity — frame flushing must not pass through a compressor

#### Scenario: Attachment and blob bytes are never compressed
- **WHEN** the `/files/` byte plane or a run-artifact body is served
- **THEN** the response stays identity — stored bytes ship in their stored encoding, opaque to the server

#### Scenario: Secret-bearing responses are never compressed
- **WHEN** a token-mint route answers (`/api/v1/auth/*` login/session/OIDC claim, `/api/v1/me/tokens`, `/api/v1/admin/keys`)
- **THEN** the response body is never content-coded (BREACH: no compression oracle may exist next to a minted secret)

#### Scenario: Brotli
- **WHEN** no stdlib brotli implementation exists and the lane does not own go.mod
- **THEN** gzip-only is shipped and brotli is recorded as deferred, not silently dropped

### Requirement: Product metrics endpoint
/metrics SHALL expose ingest/test run/system series with cardinality caps and require a
global scrape token or admin scope — never a project-scoped key.

#### Scenario: Project key denied
- **WHEN** a project-scoped key requests /metrics
- **THEN** the request is denied (cross-project series leak prevented)

### Requirement: Health endpoints
The server SHALL expose /healthz (liveness) and /readyz (readiness: db ping, storage HEAD,
config valid, migrations current); readiness never writes to storage.
Readiness SHALL probe the hot storage root only. The doctor command SHALL report
the cold root, when one is set, as a check of its own.

#### Scenario: Storage down
- **WHEN** the storage backend is unreachable
- **THEN** /readyz fails with a reason code while /healthz stays green

#### Scenario: Cold storage down
- **WHEN** a cold root is configured and unreachable while the hot root answers
- **THEN** /readyz stays green, uploads and hot reads work, and doctor reports
  the cold root as failed

### Requirement: Ingest counters count committed work
The ingest metric series SHALL count committed work, not attempts:
`testorama_ingest_results_total` increments only after a batch's write
transaction commits (a rolled-back attempt adds zero), and
`testorama_ingest_batch_duration_seconds` observes committed batches only.
Every batch attempt — committed, rolled back, or rejected — SHALL be
counted on
`testorama_ingest_batches_total{project, outcome=committed|rolled_back|rejected}`,
and the write-transaction hold window SHALL be observed on
`testorama_ingest_writer_hold_seconds{project}` so instance sizing reads
the writer-occupancy number the performance bar judges (the B5-01
acceptance metric as a scraped series). `testorama_ingest_uploads_total`
keeps its attempt-plane `{ok|rejected}` semantics, disambiguated by the
batches counter.

#### Scenario: A rolled-back batch adds zero results
- **WHEN** a batch parses 2,000 results but its write transaction rolls
  back (client timeout, lock contention past the retry budget) or on
  the storage gate's 429
- **THEN** `ingest_results_total` for the project is unchanged,
  `batch_duration` gains no sample, and `ingest_batches_total` counts
  exactly one `rolled_back`

#### Scenario: A committed batch counts once, after commit
- **WHEN** a batch commits on its second busy-retry attempt
- **THEN** its results are counted exactly once (post-commit), the
  batch counts one `committed`, and `writer_hold_seconds` observed the
  retry seam's wall window

### Requirement: Trusted-proxy client resolution and optional TLS
The server SHALL resolve client IPs from X-Forwarded-For only when the direct
peer matches the configured trusted-proxies list, and SHALL optionally serve
TLS directly from configured cert/key files.

#### Scenario: Rate limiting behind a proxy
- **WHEN** trusted_proxies contains the proxy CIDR and two clients hit the API
- **THEN** each gets an independent rate-limit bucket from their forwarded IP

#### Scenario: Untrusted forwarded header
- **WHEN** a direct (non-proxy) client sends a spoofed X-Forwarded-For
- **THEN** the peer IP is used, as today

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

### Requirement: An audit write is bounded

The audit writer SHALL bound each row write with its own budget on the
caller's context, keeping the context's values. A row the write pool
cannot serve within the budget SHALL be given up: the failure SHALL be
logged with the action named and the action SHALL be counted, as every
failed audit write is, and the audited operation SHALL be neither
failed nor pinned by the wait. The writer stays best-effort.

#### Scenario: A starved write pool

- **WHEN** every connection of the write pool is held elsewhere and an
  audited operation asks for its row
- **THEN** the audit write returns within the budget, the operation's
  answer is not delayed past it, and the log names the lost row's
  action

### Requirement: A cancelled serve refuses every TCP listener bind

An already-cancelled serve context SHALL refuse every TCP listener bind
— numeric address, empty-host redirect address, or named address —
immediately with `ctx.Err()` and a `nil` listener without reaching
`bind(2)` or relying on the standard library resolver's incidental
context check. In `internal/commands/full/serve.go` this law binds all
three listener bind sites (TLS, plain HTTP, and HTTP-to-HTTPS redirect)
and pairs with the deferred `closeServer` stop path on refusal
(`fix-test-mechanics-batch-4`, hardening `fix-lint-context` R-LC-5). The shared guard (`server.ListenTCP` in `internal/server`, imported by
`internal/commands/full`, `internal/offline`, and `cmd/testorama-srv`, and
excluded from `cmd/testo-client`) SHALL enforce this same refusal across
every shipped server TCP listener bind (`fix-guards-complete-legible`),
and SHALL fail closed on a `nil` context before `select` or `bind(2)`
with `(nil, errors.New("server: nil context"))` (never panicking and
never silently substituting `context.Background()`): the full server's
three bind sites (`internal/commands/full/serve.go`), the offline
scratch listener (`(*offline.Scratch).Listen(ctx)` in
`internal/offline/offline.go`, receiving the callers' cancellable
`guard.ctx` from `tui_offline.go` and `report.go`, refusing the bind
before `server.New` and retiring its `//nolint:noctx`), and the
serverless binary's listener bind (`cmd/testorama-srv/serve.go`).

#### Scenario: A cancelled serve refuses a bind to a numeric address
- **WHEN** a serve listener bind runs on an already-cancelled context
  against a free numeric address, an already-occupied loopback address,
  or an empty-host redirect address
- **THEN** the bind is refused immediately with `context.Canceled` and a
  `nil` listener without reaching `bind(2)`, never binding the free
  address and never returning `EADDRINUSE` or `EACCES` on an occupied or
  privileged address

#### Scenario: A nil context fails closed without panicking or binding
- **WHEN** `server.ListenTCP` is called with a `nil` context
- **THEN** it refuses immediately with a non-nil error
  (`server: nil context`) and a `nil` listener without panicking,
  without substituting `context.Background()`, and without reaching
  `bind(2)`

#### Scenario: A cancelled offline guard refuses the scratch listener bind
- **WHEN** `(*offline.Scratch).Listen(ctx)` runs on an already-cancelled
  context (such as `guard.ctx` after a signal in `tuiOffline` or `Report`)
- **THEN** the bind to `127.0.0.1:0` is refused immediately with
  `context.Canceled` and a `nil` listener before reaching `bind(2)` and
  before constructing a `server.Server`

#### Scenario: A cancelled serverless serve refuses its TCP listener bind
- **WHEN** `cmd/testorama-srv`'s serve path reaches its TCP listener bind
  with an already-cancelled signal context against a free numeric or
  already-occupied loopback address
- **THEN** `server.ListenTCP` refuses the bind immediately with
  `context.Canceled` and a `nil` listener without reaching `bind(2)` or
  returning `EADDRINUSE`

### Requirement: The disk checker is a true nil without a filesystem
The serve wiring SHALL derive the disk-cap pair (the checker the server
takes, the checker the ingest service takes) from the storage backend by
ONE function — the full binary's `Serve` and the serverless flavor's
`serve` alike: both set when the backend is, or wraps, a filesystem;
both NIL otherwise (S3 has no local volume to cap-check; the alarm
stays off). The ingest service's checker is an interface value and
SHALL be a true nil there, never a typed nil pointer: a nil pointer
stored in an interface does not compare equal to nil, so the service's
own `Options.Disk != nil` guard is true for it and the next batch
dereferences it. `(*ops.Checker).CheckDisk` on a nil receiver SHALL
answer no cap — the zero `DiskUsage` and no error — and never panic: a
typed nil that reaches the interface is inert, not fatal.

#### Scenario: The wiring built with S3 storage yields no checker
- **WHEN** the disk-cap pair is derived over an S3 storage backend opened
  from an `s3://` URL the way serve opens it (credentials from the
  environment, path style, the compression wrapper on as it is by
  default)
- **THEN** the ingest service's checker compares equal to nil and the
  server's checker is nil; with the typed pointer restored into the
  interface the service's checker does not compare equal to nil and the
  pin reds

#### Scenario: The wiring built with filesystem storage yields one checker for both
- **WHEN** the disk-cap pair is derived over a filesystem backend
- **THEN** both are set, to the same checker, watching the backend's
  root directory

#### Scenario: A nil checker answers no cap
- **WHEN** `CheckDisk` is called on a nil `*ops.Checker` carried in the
  `ingest.DiskChecker` interface
- **THEN** it answers the zero `DiskUsage` — over no positive cap — and
  no error, without panicking; with the nil guard removed the call
  panics and the pin reds

#### Scenario: Both serves take the pair from the one function
- **WHEN** the full binary's `Serve` and the serverless flavor's `serve`
  assemble their ingest options over any storage backend
- **THEN** each takes both checkers from the one function
  (`ops.WireDisk`), so no `*ops.Checker` local of either serve reaches
  `ingest.Options.Disk`; with the pre-change lines restored at either
  call site the pin reds

### Requirement: The boot banner states the real bind address
The full binary's boot banner SHALL state the address the listener bound
as the listener reports it (`testorama: serving on …`, styled on a
terminal and the same greppable line when piped): a wildcard bind reads
`0.0.0.0:8080` or `[::]:8080`, never a loopback substituted for it,
under the scheme it serves; and the banner SHALL carry `base_url=` with
`TESTORAMA_BASE_URL` when that is set (the field absent when it is
not). The db, storage and auth fields stay as they are. The address is
the first token after `serving on`, so the end-to-end reader of the
banner (`serveBannerURL`) keeps extracting it.

#### Scenario: A wildcard bind with a base URL
- **WHEN** serve binds `0.0.0.0:8080` on a host whose listener reports
  the IPv4 wildcard (a dual-stack host's listener reports `[::]:8080`
  for the same bind, and the line then reads that), with
  `TESTORAMA_BASE_URL` set, over a database URL spelled `postgres://…`
  (the `db=` token is the URL's scheme verbatim, as today), S3 storage
  and `auth=keys`
- **THEN** the piped line reads `testorama: serving on http://0.0.0.0:8080
  (db=postgres storage=s3 auth=keys base_url=https://testo.example)` and
  the styled line carries the same fields in the same order; with the
  loopback substitution restored the line reads `http://127.0.0.1:8080`
  and the pin reds; with the `base_url` field dropped the pin reds

#### Scenario: A loopback bind without a base URL
- **WHEN** serve binds a loopback address (a kernel-picked port included)
  with no `TESTORAMA_BASE_URL`
- **THEN** the line reads `testorama: serving on http://127.0.0.1:<port>
  (db=… storage=… auth=…)` with the port the listener bound and no
  `base_url` token — the shape it had before this change — and the
  end-to-end banner reader still extracts the URL

### Requirement: A job lease is measured from its write

A job lease SHALL be measured from its write: the jobs registry's two
lease writers — the claim (`(*db.DB).ClaimJob`) and the renewal
(`(*db.DB).HeartbeatJob`, `internal/db/jobs.go`) — read their clock
INSIDE the write's transaction, after the write has paid the write
pool's connection and, on SQLite, the database's write lock (`BEGIN
IMMEDIATE` on the write pool's DSN, `openSQLite`, `internal/db/db.go`),
and stamp `lease_until` from that reading; a lease is never stamped from
a clock read before the write's waits. The clock stays the injected
seam (`RegistryOptions.Now`, passed through as the function it is): a
test still decides every timestamp, and what changes is only WHEN the
value is read — at the write, never before it. Each writer SHALL return
the stamp it wrote — the value its run's release later compares (the
requirement below). The claim's statement — the `INSERT … ON CONFLICT …
WHERE jobs.lease_until <= ? OR jobs.owner = excluded.owner` steal
predicate — and `db.JobStealMargin` with its cap at a quarter of the TTL
are unchanged. On Postgres `BEGIN` takes no lock: a claim's wait on
another claimant's uncommitted row falls after the reading (one
statement's duration — the stated residual, not a pin); the pool-wait
scenarios below hold on both dialects.

#### Scenario: A claim that waits for the pool writes a live lease

- **WHEN** the write pool's connections are held by the test for longer
  than the TTL while a worker claims with the real clock, and are then
  released — on SQLite its one write connection (`SetMaxOpenConns(1)`,
  `openSQLite`); on Postgres every connection of its pool of eight
  (`startPG`, the standing parity harness)
- **THEN** the claim returns claimed, and the row's `lease_until` read
  after the return is ahead of the real clock by at least half the TTL:
  the lease is live at the commit; the same claim with its clock read
  BEFORE the transaction (the order the product had: sampled at the call,
  before the write paid the pool's lazy first connection) writes a
  `lease_until` in the past by the wait minus the TTL — red; the read
  side is warmed in the pin's setup, so the reading measures the claim's
  residual alone
  (`fix-job-lease-lifetime`, `internal/db` `ClaimJob`, pinned from
  `internal/ops` on both dialects)

#### Scenario: A claim that waits for the write lock writes a live lease

- **WHEN** a second handle over the same SQLite file (the replica shape:
  two serves, or `job run` on cron beside the server) holds the
  database's write lock for longer than the TTL while the first handle
  claims — its own write connection warmed first, so the wait is the
  statement's — and releases it
- **THEN** the claim returns claimed with a `lease_until` live at the
  commit as above; a cure that only TAKES the connection before reading
  the clock and executes without a transaction leaves this lease in the
  past — the lock's wait falls after the reading — while the pool-wait
  scenario stays green under it: the two legs together tell "inside the
  transaction" from "after the connection" — red. This leg is SQLite's:
  `BEGIN IMMEDIATE` is what pays the lock; on Postgres the same
  construction reads the stated residual (measured: a lease 1.8 s in the
  past after a 3 s wait under a 1.2 s TTL, under the cure) and is not a
  pin
  (`fix-job-lease-lifetime`, the same pin's second leg)

#### Scenario: A renewal that waits past the TTL writes a live lease

- **WHEN** a holder renews (`HeartbeatJob`) while the write pool's only
  connection is held for longer than the TTL, and it is then released
- **THEN** the renewed `lease_until` is live at the commit as above — a
  renewal write stalled past the TTL no longer stamps a lease already in
  the past (the first fact's other face: a live holder dispossessed at
  the next tick by its own late renewal); the renewal's clock read before
  its transaction leaves the stamp in the past — red
  (`fix-job-lease-lifetime`, `HeartbeatJob`)

### Requirement: A job's release outlives its loop's cancellation

A job's release SHALL outlive its loop's cancellation: when a job's run
ends — by completing, by the removal's abort (`(*Registry).RemoveJob`,
which cancels the loop's context) or by the serve's shutdown (the
context `(*Registry).Start` was given) — `(*Registry).RunOnce`
(`internal/ops/jobs.go`) releases the lease (`(*db.DB).ReleaseJob`)
under a context DETACHED from the loop's cancellation, so that the
release lands although the loop's context is already cancelled. The
bound SHALL be the write pool's own busy timeout plus five seconds —
`db.SQLiteBusyTimeout`, the constant `openSQLite` puts into its DSN, plus
the family's number, a package variable in `internal/ops` so a test can
shrink it — and it binds EVERY release, a completed run's as much as a
removed one's or a shutdown's: it cuts no wait the pool would itself pay
(SQLite gives up at its busy timeout, and that error is logged), and a
hung pool still cannot pin the goroutine. A release whose write fails
within its bound SHALL be logged at Warn — `job lease release failed:
the expiry covers the handover`, the job, the error — and the expiry
covers that handover. The release SHALL be run-scoped: it zeroes the
lease only while the row still carries the stamp the run last wrote
(`… AND lease_until = ?` — the value the claim returned and each renewal
returned; no migration), so a disposed run's late release never zeroes a
newer run's lease, another worker's or the same instance's own; a
release that matches no row is not a failure. The removal SHALL still
abort the run through the loop's context (the run's context stays the
loop's child). The lease's expiry plus the steal margin SHALL remain what
covers a worker that crashed mid-run, a release that did not land within
its bound, and a shutdown's release that did not land before the pool
closed: wherever the release lands, the handover is its own. The run's
record (`FinishJob`, the `job.finished` event and the `job.run` audit row
of `recordRun`) keeps the loop's context and its best-effort contract:
this change moves the lease's write alone.

#### Scenario: The release lands under a cancelled loop

- **WHEN** a dynamically ensured job's run is in flight on one registry
  (`EnsureJob`), a second registry over the same database ticks for the
  same job, and the holder's `RemoveJob` is called
- **THEN** the run returns at once, and the row's `lease_until` reads `0`
  (released — a state the expiry never writes: an expired lease keeps its
  past stamp until another worker claims) within a wait whose quiet time
  is the release's measured latency, and the second registry's run begins
  at its next tick; the cancelled loop context threaded through the
  release (the product's former line) leaves the stamp in place and the
  handover waits for the expiry plus the margin — red; the release
  dropped altogether reds the same fact
  (`fix-job-lease-lifetime`, `RunOnce`, pinned from `internal/ops`)

#### Scenario: The removal still aborts the run

- **WHEN** the same removal is taken right after a renewal is observed on
  the row (so the next heartbeat tick is a whole beat away) under a TTL
  whose beat is long
- **THEN** the run has returned within a bound shorter than a beat: the
  abort is the removal's own, not the heartbeat's failure at its next
  tick; a cure that detaches the RUN's context with the release's lets
  the run linger until that tick (up to a beat — forty seconds at the
  product's default TTL) — red (`fix-job-lease-lifetime`, `RunOnce`)

#### Scenario: A disposed run's late release does not zero the new run's lease

- **WHEN** the same registry removes a job and re-ensures it while the
  removed run lingers inside a step that does not check its context: the
  re-ensured loop's first `RunOnce` answers skipped while the removed
  run's `RunOnce` is still in flight (the registry's in-flight set), and
  the new claim lands only after that `RunOnce` has returned — the
  disposed run's release attempted first — re-claiming by the owner arm
  when the release did not land, with a stamp of its own
- **THEN** from the new claim on, the row keeps the new run's stamp —
  it never reads `0` while the new run is in flight; the zero-read
  window OPENS at the new claim: when the disposed run's release lands
  (the default, nothing holds the lock), the row lawfully reads `0` in
  the release-to-claim gap — a reader's zero of an unclaimed row — and
  a late release zeroing a live run's lease stays closed by the
  run-scoped compare — pinned by REPLAY, the ordering leaving no late
  release to stage: once the new run is in flight, the test itself
  releases with the disposed run's last stamp (`(*db.DB).ReleaseJob`,
  the same registry's instance) and the row keeps the new run's stamp;
  the compare dropped from `ReleaseJob` (the owner alone) zeroes the
  new lease and the new run aborts at its next beat on a false lease
  lost — red; the new run is still in flight past its next
  beats, its renewals advancing; the job's next pass runs at the loop's
  next tick once the disposed run has left (a delay of at most the old
  run's remaining step plus its bounded release — up to
  `jobReleaseTimeout` — on top of the loop's own cadence); the
  in-flight set removed lets the re-ensured loop's first pass reclaim
  at once by the owner arm while the disposed run lingers — two runs
  of one job on one instance — red (both dialects: SQLite, and
  Postgres through `startPG`)
  (`fix-job-owner-arm-same-instance`, `RunOnce`; the scenario re-cut
  from `fix-job-lease-lifetime`'s at-once reclaim, which the in-flight
  set removes)

#### Scenario: A release that cannot land within its bound is logged, and the expiry covers the handover

- **WHEN** a removed job's release meets the write lock held by another
  handle past the bound — the bound shrunk by the test through its
  package variable (on SQLite the database's write lock; on Postgres the
  job's row)
- **THEN** exactly one Warn is logged — `job lease release failed: the
  expiry covers the handover`, with the job and the error — at the bound,
  and the row's stamp is unchanged: the expiry covers that handover; the
  Warn dropped from the zone leaves the miss silent, an operator unable
  to tell a release from an expiry — red
  (`fix-job-lease-lifetime`, `RunOnce`)

### Requirement: A registry runs one run of a job at a time

The jobs registry SHALL keep a registry-local set of the job names whose
runs are in flight: `(*Registry).RunOnce` (`internal/ops/jobs.go`),
called on a name already running in THIS registry — whatever the caller
(the loop's tick, the remote import's enqueue goroutine beside its
`EnsureJob` loop, the scheduled fire's goroutine, an embedder's manual
`RunOnce`) — SHALL answer the skipped summary (`{"job": name,
"outcome": "skipped"}`, the claim-refused path's own shape, not an
error) and attempt NO claim: the jobs row is untouched (its `runs`
counter unadvanced, its lease not re-stamped), no `job.run` audit row
and no `job.finished` event are written. The check SHALL come BEFORE the
claim, and the check and the entry SHALL be ONE atomic step under the
registry's lock: one critical section — lock, check, mark, unlock — in
which a name either enters the set or the call reports `skipped` (the
name is marked in the same critical section that finds it absent — no
window between finding it absent and marking it), so of two `RunOnce`
calls of one name racing on one registry — a direct goroutine and a
tick within a microsecond, an embedder's manual call beside a tick —
one enters and the other answers the skipped summary. The name SHALL
leave the set when `RunOnce` returns (a deferred removal on every
return path — completion, the lost-lease abort, a failed claim, a
panic's unwind), so the next tick after a run's exit claims and runs
the job as before. The claim's
steal predicate SHALL stay unchanged — the owner arm
(`OR jobs.owner = excluded.owner`, `(*db.DB).ClaimJob`,
`internal/db/jobs.go`) remains LAWFUL for its own case: the registry
re-claiming its own lease once no run of its is in flight (a run that
ended without its release landing — a crashed goroutine's live lease
taken back at the next tick, not waited out the TTL plus the margin).
A dead process's lease SHALL remain the expiry's plus the steal margin
(a restarted process is a NEW instance id; the owner arm never matches
it), and two registries over one database SHALL keep the lease's law
unchanged: a live lease of another worker is refused at the claim (the
skip), an expired one is stolen past the margin. The remote import's
two callers on one instance SHALL never overlap: while the enqueue
goroutine's run is in flight, the loop's ticks answer skipped; a
reader's history shows one run — one `job.run` audit row, one
`job.finished` event, the imported rows of one pass.

#### Scenario: One instance, one run — the tick skips while the direct run is in flight

- **WHEN** a job is ensured with an interval (`EnsureJob`) and a direct
  goroutine's `RunOnce` runs it, the run's steps outlasting the interval
  (the remote import running past its one-hour window), and the loop's
  tick fires its own `RunOnce` while the direct run is inside its step
  with its context live — on SQLite and on Postgres (`startPG`)
- **THEN** the tick's `RunOnce` answers the skipped summary and writes
  nothing: the row's `runs` counter counts ONE claim, exactly one run
  is in flight at any instant (an overlap ledger counts the entries and
  exits), the shared import state's write sequence is one run's, and the
  imported rows a reader counts are one run's; the in-flight set removed
  reds every one of those facts (two runs in flight, `runs=2`, the
  interleaved tear, twice the rows) — red; the check moved AFTER the
  claim reds the row's `runs` counter alone (the claim's write landed on
  a refusal: the counter advanced, the lease re-stamped) — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`, pinned from
  `internal/ops` on both dialects)

#### Scenario: The entry is atomic — two racing callers of one name

- **WHEN** two `RunOnce` calls of one job name on one registry are
  released together at the entry itself (one barrier: the direct
  goroutine and a tick, an embedder's manual call beside a tick — both
  arrive within a microsecond), the job's step slow enough that both
  runs would be in flight if both passed
- **THEN** exactly one call enters the set and runs the job; the other
  answers the skipped summary in the same critical section and writes
  nothing — the row's `runs` counter counts ONE claim, one run in
  flight at any instant; the atomic step split into a check-then-act
  shape — the check in one critical section, the mark in a second, the
  window between them widened (a test-time edit) — lets both racing
  calls pass and both claim (two runs of one job on one instance,
  `runs=2`) — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`, pinned from
  `internal/ops` on SQLite — the set is registry-local, dialect-blind)

#### Scenario: After the run exits, the next tick runs

- **WHEN** the same job's run has returned (its `RunOnce` completed) and
  the loop's next tick fires
- **THEN** the tick's `RunOnce` claims and runs the job — a second,
  sequential run (the skip binds only while a run is in flight), the
  row's `runs` counter advancing by exactly one per run; the deferred
  removal dropped from `RunOnce` leaves the name in the set forever —
  every later tick answers skipped and the job never runs again — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`)

#### Scenario: The owner arm's lawful case — the same registry's self-heal after its own unreleased lease

- **WHEN** a registry's run has ended with its release made to miss
  (the write lock held by another handle past the shrunk bound — the
  logged miss), the row still carrying that registry's LIVE lease
  stamp, and the same registry's next `RunOnce` claims — on SQLite and
  on Postgres (`startPG`); beside it, a second registry over the same
  database ticks against the live lease and, once the lease is past
  expiry plus the margin, claims and runs (the lease's law unchanged)
- **THEN** the same registry's claim re-claims its own lease AT ONCE by
  the owner arm and the job runs again — no TTL-plus-margin of dead
  time — while the second registry's tick against the live lease was
  refused (skipped) and its post-expiry claim lands by the expired arm;
  the owner arm removed from the claim's WHERE (a test-time edit of
  `ClaimJob`'s predicate) leaves the registry's own unreleased lease
  refusing its own next claim until the lease expires past the margin —
  the self-heal waits — red; the second registry's legs stay green
  under it (the expired arm's law)
  (`fix-job-owner-arm-same-instance`, `ClaimJob`, `RunOnce`)

#### Scenario: The remote import's history is single

- **WHEN** the remote import's enqueue path runs — `EnsureJob` with its
  one-hour interval, the off-request goroutine's `RunOnce`, the
  removal — and the import outlasts the interval so the loop's ticks
  fire while the goroutine's run is in flight
- **THEN** exactly one `job.run` audit row and one `job.finished` event
  exist for the job, and the import's state is written by one run (the
  status route reads a coherent state); the in-flight set removed
  doubles the history (two audit rows, two events, twice the imported
  rows, the torn state) — red
  (`fix-job-owner-arm-same-instance`, `RunOnce`, `recordRun`)

