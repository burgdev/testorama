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

#### Scenario: Storage down
- **WHEN** the storage backend is unreachable
- **THEN** /readyz fails with a reason code while /healthz stays green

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
  back (client timeout, lock contention past the retry budget)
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

