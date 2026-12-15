# integrations Specification

## Purpose

The external-systems plane: CI check-run feedback, issue trackers with their security laws, notification channels, and the defect-automation plugin on the event hook.

## Source capabilities

Merged from the named capability specs (the 2026-11 topic
reorganization); requirement wording is unchanged.

- `ci-feedback` — 6 requirements — the CI check-run feedback plugin on the event hook
- `defect-automation` — 5 requirements — the defect auto-resolution plugin — secondary: its policies belong to the defects domain
- `notifications` — 5 requirements — the notification router, subscriptions, quiet hours, channels
- `issue-tracking` — 4 requirements — tracker definitions, per-defect issue creation, adapter sync
- `tracker-security` — 1 requirement — tracker tokens resolve only on the declared host

## Requirements

### Requirement: CI feedback is a report-only plugin on the event hook

Check-run / commit-status posting SHALL be delivered as a
first-party plugin (testorama.ci-feedback) riding the notification
router's event deliveries and reading the run through the public API;
core run semantics, verdicts and gate outcomes SHALL NOT change. The
plugin SHALL authenticate with a dedicated API key carrying exactly
`testruns:read` (the structural report-only guarantee) delivered as a
named credential — never the manifest, never the environment. A CI
post SHALL NEVER mutate the run.

#### Scenario: Zero core footprint

- **WHEN** a finished run's verdict posts to GitHub and GitLab
- **THEN** the run's stored verdict, counters and gate outcome are byte-identical before and after, and the plugin made only read-scoped API calls

#### Scenario: Credential validation is loud

- **WHEN** the named credential carries an unknown key, a malformed value, or no CI token at all
- **THEN** the whole credential is rejected: health reports degraded with the reason, and event deliveries are refused (terminal) with that reason — a typo never reads as "poster off"

### Requirement: The verdict mapping is the proposal's table

The presented verdict SHALL map: passed → GitHub `success` / GitLab
`success`; failed → `failure` / `failed`; unstable → the per-project
configurable policy (`neutral` default, `success`, or `failure`),
with GitLab's neutral rendered as `success` + a description
disclosing the known-fail count. A downgraded run (core's opt-in
gate downgrade) presents `failed` and maps like any failed run. A
payload without a supported verdict SHALL be refused, never guessed
at.

#### Scenario: Unstable blocks only when configured

- **WHEN** an unstable run finishes for a project with `unstable: failure` and the default project side by side
- **THEN** the configured project's check run concludes `failure` (GitLab `failed`) while the default project's concludes `neutral` (GitLab `success`, disclosed)

#### Scenario: Verdict-less payloads refuse

- **WHEN** a testrun.finished delivery carries no verdict the mapping knows
- **THEN** the delivery is refused terminally with the unsupported verdict named — no post, no guess

### Requirement: Violated gates become check-run annotations

Every violated quality-gate rule SHALL map to one check-run
annotation anchored at `testorama/gate-policy` line = rule index + 1
— `failure` level when the check conclusion failed, `warning` when
the gate was report-only — with the violation reason and observed
value in the message. The check-run summary SHALL carry the counters,
the gate outcome and a deep link to the run view, disclosing every
truncation (the event's detail cap, the 50-annotation Checks API
cap). The check run SHALL carry `external_id = testorama:<runId>`.

#### Scenario: Report-only violation annotates without blocking

- **WHEN** a passing run finishes with a violated report-only gate
- **THEN** the check run concludes `success` with warning-level annotations (one per violated rule) and a summary that says the policy was report-only — the verdict itself is untouched

#### Scenario: Truncated violation lists disclose

- **WHEN** a violated gate's detail list exceeds the Checks API annotation cap or the event's detail cap
- **THEN** the first 50 rules annotate and the summary states how many rules were dropped by which cap

### Requirement: The commit association is conventional and pinned

The commit SHALL be resolved from the run's properties
(`git_sha`/`GIT_SHA`/`GITHUB_SHA`/`CI_COMMIT_SHA`, full 40/64-hex
only) and the target from per-project overrides
(`project.<pid>.github_repo` / `gitlab_project`) or the conventional
repo properties (`git_repo`/`GITHUB_REPOSITORY`;
`gitlab_project`/`CI_PROJECT_PATH`), the override always winning. A
run without a resolvable repo or sha SHALL be a recorded no-op settle
naming the missing piece — never an error state, never a post, never
a run mutation.

#### Scenario: Overrides win over properties

- **WHEN** a run carries `git_repo=attacker/evil` but the project pins `project.<pid>.github_repo: acme/payroll`
- **THEN** the check run posts to acme/payroll — run properties never steer the target past the operator's pin

#### Scenario: No commit is a no-op, not a failure

- **WHEN** a finished run carries no sha property
- **THEN** the delivery settles with a "no commit sha" detail the audit shows, no CI call is made, and later runs are unaffected

### Requirement: Delivery is idempotent and honestly bounded

Deliveries are at-least-once; the plugin SHALL be idempotent by
event id, by per-(run, target) evidence, AND by an existence probe
against the CI API (check runs by external_id, GitLab statuses by
name) — a replay across a crash between post and state save never
double-posts. A transport-class CI failure (network, 5xx, 429, a
rate-limited 403) SHALL answer as a protocol error (the router holds
its cursor; each redelivery is one attempt); after
`max_transport_attempts` the plugin SHALL give up honestly — a
terminal, audited refusal naming the last error, recorded so replays
stay no-ops. A terminal CI refusal (401/403, 404, 422) SHALL refuse
at once without retries.

#### Scenario: The crash window never double-posts

- **WHEN** a check-run create succeeds but the plugin crashes before saving evidence, and the event is redelivered
- **THEN** the existence probe matches the created check run by external_id and the replay settles without a second create

#### Scenario: A dead CI never blocks the lane

- **WHEN** a CI surface 500s for every attempt of a run up to the configured budget
- **THEN** the router's cursor held throughout (audited transport failures), and the next delivery after the budget is a terminal refusal naming the last error — no post was made, no run was mutated, and subsequent runs' deliveries are unaffected

#### Scenario: A bad token refuses at once

- **WHEN** the CI API answers 401
- **THEN** the delivery refuses terminally (audited once), no transport retries are attempted, and no post exists

### Requirement: Only the proposal's named CI systems ride

The posters SHALL be exactly GitHub Checks API and GitLab commit
status — no generic status-API abstraction, no additional VCS
integrations. Each SHALL arm independently by credential token; at
least one SHALL be configured (a token-less credential rejects).
Tokens SHALL travel only in request headers, never in URLs or logs.

#### Scenario: Independent arming

- **WHEN** the credential carries only `gitlab_token`
- **THEN** finished runs post GitLab statuses only, GitHub is not called, and health stays ok

#### Scenario: Secrets never leak

- **WHEN** any request, probe, error or log line is produced
- **THEN** the CI tokens appear in none of them (headers only; error bodies never echo Authorization)

### Requirement: Defect automation is a plugin on the event hook
Defect auto-resolution SHALL be delivered as a first-party plugin
(testorama.defect-automation) riding the notification router's event
deliveries and acting through the public API; core defect semantics,
the state machine, and the tracker plane SHALL NOT change. The plugin
SHALL authenticate with a dedicated API key delivered as a named
credential (never the manifest, never the environment), and every
auto-action's resolution note SHALL name the plugin, the rule, and its
evidence.

#### Scenario: Zero core footprint

- **WHEN** the plugin resolves a defect
- **THEN** it does so through the public transition API under its key's audit identity, and the resolution note names the plugin, the rule (N or issue-closed), and the evidence runs (or tracker issue and actor)

#### Scenario: Credential validation is loud

- **WHEN** the named credential carries an unknown key or a malformed value
- **THEN** the whole credential is rejected: health reports degraded with the reason, and event deliveries are refused (terminal) with that reason — a typo never reads as "rule off"

### Requirement: N consecutive green runs resolve a defect
The plugin SHALL resolve a defect to `fixed` when its linked cases
(explicit links ∪ attached occurrence cases) are green in N consecutive
finished runs of the defect's project (N per project via
`auto_resolve_after_runs`, 0 = off). The counter SHALL reset to zero on
any failed, broken, or unknown result of a linked case (consecutive,
never cumulative). A run SHALL count only when every linked case is
green in it; partial coverage, skipped cases, and (by default) flaky
passes SHALL be neither increment nor reset (`flaky_counts_as_pass`
opt-in, disclosed in the note). A run that finished before the defect's
creation SHALL never count. A defect in state `new` SHALL resolve via
the acknowledging hop (new→known→fixed).

#### Scenario: Reset on failure

- **WHEN** a defect's streak is N−1 and a finished run carries a failed result for a linked case
- **THEN** the streak resets to zero and the defect does not resolve; N further consecutive green runs are required

#### Scenario: Pre-creation runs are not evidence

- **WHEN** a defect is created after a green run finished but before the router delivers that run's event
- **THEN** the delivery does not count toward the defect's streak

#### Scenario: Project scope is structural

- **WHEN** N green runs finish in a different project than the one holding the defect (same stable test key or not)
- **THEN** the defect is untouched — the plugin only ever consults the event's own project, and per-project settings (N, flags, enabled) resolve per the event's project

### Requirement: Human re-open exempts from auto-resolve
A defect re-opened (fixed/verified → known) by a human-in-origin actor (any actor other than `system` and `plugin:*`) SHALL be
exempt from auto-resolve for its current lifetime: greens keep being evaluated but never
fire. The exemption SHALL end when the defect next reaches any closed state
(fixed/verified/invalid). The system's recurrence re-open SHALL NOT exempt.

#### Scenario: Human re-open wins

- **WHEN** a defect resolved by the plugin is re-opened by a user, an admin key, or a tracker state map, and further runs go green
- **THEN** the defect stays open until a human acts, and the audit trail shows no further plugin transitions on it

#### Scenario: Recurrence re-open does not exempt

- **WHEN** a defect re-opens via the system's recurrence rule (or another plugin) and then passes N consecutive green runs
- **THEN** the plugin resolves it again

### Requirement: Issue-closed resolution rides the tracker plane
With `resolve_on_issue_closed` enabled for the project, the plugin SHALL
resolve an open, non-exempt defect when a linked tracker issue's last known state is in the
configured closed set (default `closed,done,resolved`), with the note naming the tracker,
issue, and the actor of the triggering event. Detection SHALL ride the tracker plane's
existing inbound webhook artifacts (issue-link state updates and the defect.updated note
events it writes for unmapped states); the plugin SHALL NOT poll trackers. When the
tracker's own state map already resolves the defect, the plugin SHALL observe a closed
defect and do nothing.

#### Scenario: Unmapped closed state

- **WHEN** a tracker webhook delivers an issue state the tracker's state_map does not map and that state is in the plugin's closed set
- **THEN** the plugin resolves the defect with evidence naming tracker, issue and actor

#### Scenario: Core resolves first

- **WHEN** the tracker's state_map maps the closed state to a defect transition
- **THEN** core applies it and the plugin takes no action

### Requirement: Delivery idempotency and failure posture
The plugin SHALL be idempotent under at-least-once delivery: by event
id AND by per-defect run evidence (a replayed run never counts twice,
including across a crash between acting and persisting). Transport-class
API failures (unreachable, 5xx, throttle) SHALL answer the delivery as
a protocol error so the router holds its cursor and retries; terminal
states (bad key, raced transition, gone defect) SHALL answer as
audited refusals. Rule state SHALL persist in one atomically-written
file whose loss only forgets in-flight streaks, never correctness.

#### Scenario: Crash window redelivery

- **WHEN** the plugin resolves a defect but crashes before persisting its state, and the router redelivers the event
- **THEN** the redelivery neither double-counts the run nor re-transitions the defect

#### Scenario: Terminal refusal is visible

- **WHEN** the plugin's key loses its scopes
- **THEN** deliveries are refused terminally with the API error in the detail, the router audits the refusals, and no event is silently dropped

### Requirement: Notification router over the canonical outbox
The platform SHALL route subscribable events (`testrun.finished`,
`defect.created`, `defect.updated`, `defect.state_changed`) from the
canonical event outbox to CHANNEL PLUGINS per stored subscriptions, with
the core carrying no channel logic; delivery SHALL push the event plus
routing context to the plugin's `event.deliver` hook and treat its ack
as load-bearing. Within a process, one router instance SHALL serialize its routing
pass and digest-flush entrypoints (`Pass`, `FlushPerRun`, `FlushHeld`,
and `FlushDaily`) so concurrent callers — including the background
`notify.route` and `notify.digest.daily` jobs and direct pass or flush
callers — execute one at a time without double-routing,
double-delivering, or double-auditing the same outbox event or digest
batch, and without self-deadlocking when a routing pass performs its
internal per-run and held flushes (`fix-notify-router-pass-serialize`). Every event a subscription can receive, and every event the live event
stream carries, SHALL be reached however or whenever it was written: every
event written to the canonical outbox SHALL carry a time-ordered identifier
(its writing millisecond as the prefix), never a random one, so that an
identifier-ordered reading never leaves behind an event written in a later
millisecond — neither the routing pass, whose cursor is the last routed
identifier, nor the live event stream, whose cursor is the greatest
identifier it has seen. A tracker note (`defect.updated`), an ops alarm and
a run pin or unpin event are written with such identifiers
(`fix-outbox-random-id-strand`). Events written within one millisecond of
each other, or across a backward clock step, may still invert, and an event
made visible after a reader's cursor has passed its millisecond may still be
left behind; closing those windows is a separate ruling. An installation
that already holds events written with a random identifier SHALL be
repaired when its schema is next migrated (at start by default; where
start-up migration is off, by the out-of-band migration, after which the
live event stream resumes at the server's next start): every such event
whose identifier sorts more
than a day above the moment it was written is removed (one that sorts below
that may stay and cannot hold a reader's position for more than a day), and
the routing pass's reading position is set to the newest remaining event (a
genuine event a clock wrote ahead stays the newest and holds the pass until
the clock passes it — it is never removed); the owner's call, so
that no flood of stale notifications follows: the events left behind before
the repair are not sent later.

#### Scenario: Immediate delivery
- **WHEN** a `testrun.finished` event matches a subscription with digest `immediate`
- **THEN** the router pushes it to the subscription's channel plugin on its next pass and audits the outcome (`notify.sent` on accept)

#### Scenario: Plugin off is terminal, transport failure is not
- **WHEN** the plugin subsystem is off, or the channel is not a running subscriber
- **THEN** the delivery is audited as refused, the cursor advances, and a `notify.channel_unavailable` ops alarm is raised on the event stream (a dropped notification must be operator-visible)
- **WHEN** a running channel fails at the wire
- **THEN** the router holds its cursor short of the event and re-delivers on a later pass (at-least-once; a channel that succeeded on a partial pass may see the event again)

#### Scenario: Concurrent routing passes serialize without double delivery or audit
- **WHEN** two callers invoke a routing pass concurrently on the same router instance while an unrouted event sits in the outbox (for example, the background `notify.route` job overlapping a direct pass call)
- **THEN** the passes serialize so the event is routed, delivered (or visibility-skipped), and audited exactly once, and the second pass observes the advanced cursor

#### Scenario: Concurrent digest flushes and routing passes serialize without deadlock
- **WHEN** `Pass` runs with due per-run or held batches, or runs concurrently with `FlushDaily`, `FlushPerRun`, or `FlushHeld` (or two `FlushDaily`, `FlushPerRun`, or `FlushHeld` calls overlap)
- **THEN** the router never self-deadlocks on its internal per-run and held flushes, and overlapping flush or pass entrypoints serialize so each due digest batch is delivered and audited once and no two entrypoints overlap inside the deliverer

#### Scenario: Every written event is reached however or whenever it was written
- **WHEN** an inbound tracker webhook writes a `defect.updated` note, an ops alarm is raised, or a run is pinned or unpinned, and an event is written to the outbox in a later millisecond
- **THEN** the earlier event's identifier orders before the later one's, the routing pass routes every subscribable one of the two on its next passes, the live event stream carries both, and neither cursor comes to rest on an identifier that no later-written event can exceed

#### Scenario: An installation that already holds randomly identified events is repaired at its next start
- **WHEN** an installation holding events written with a random identifier starts after the repair
- **THEN** every such event whose identifier sorts more than a day above the moment it was written is removed, the routing pass's reading position is the newest remaining event, the next subscribable event whose identifier sorts above it is routed, and the events left behind before the repair are not sent

### Requirement: Subscriptions with predicates and digest modes
A subscription SHALL name an audience (`user:<id>` | `group:<name>` |
`project:<id>`), an optional project scope, an event type (or `*`), a
channel plugin id with a channel-defined recipient, an optional
one-comparison predicate over the event payload, and a digest mode
(`immediate` | `per-run` | `daily`); write-time validation SHALL refuse
silent-never-fires shapes (unknown event types, unparsable predicates,
malformed audiences).

#### Scenario: Predicate filter
- **WHEN** a subscription carries `verdict != passed` and a run finishes with verdict `passed`
- **THEN** the event is filtered (no delivery, no audit row) and the cursor advances

#### Scenario: Per-run and daily digests
- **WHEN** a per-run subscription matches run-scoped events
- **THEN** they fold until the run's lifecycle is `finished`, then flush as one batched notification (the finished event included)
- **WHEN** a per-run subscription matches run-less events (the defect set carries no testrun)
- **THEN** they flush on the next routing pass — there is no run whose finish could release them, and buffering forever would be a silent black hole
- **WHEN** a daily subscription matches events
- **THEN** they fold into one notification per subscription per day, across runs — only buckets holding a row older than the current local day are due, so no event flushes on the day it landed, flushed outside quiet hours from the jobs-registry lane (a quiet window delays, never skips)

#### Scenario: The digest buffer is idempotent under replay
- **WHEN** a held-cursor replay re-routes an event a subscription already buffered
- **THEN** the digest buffer keeps exactly one row for it (same subscription, event, and bucket) — batch counts never inflate and content never duplicates

#### Scenario: Recipients refuse injection carriers
- **WHEN** a subscription write carries a recipient with control characters (CRLF among them), Unicode line separators, or whitespace
- **THEN** the write is refused — no channel grammar has room for header/command smugglers — and the channel plugin re-validates the address shape at send (a terminal, audited refusal)

### Requirement: Quiet hours, mute, and audit
Subscriptions SHALL support quiet hours (minutes since local midnight, a
window may wrap midnight) and a mute flag; every routing decision SHALL
be audited — sent, refused, dropped, transport-failed-with-retry, held
by quiet hours, and muted skips.

#### Scenario: Quiet hours hold
- **WHEN** an immediate delivery's moment falls inside the subscription's quiet window
- **THEN** the event is buffered (audited as held) and flushed as a batch when the window ends

#### Scenario: Mute drops buffers
- **WHEN** a muted subscription has buffered digest rows at flush time
- **THEN** the rows are dropped (audited as skipped) — unmuting never replays stale digests

### Requirement: Self-service and admin-managed subscription API
Any authenticated principal SHALL manage subscriptions for itself
(audience forced to `user:<me>`, foreign rows 404) through
`/api/v1/me/notifications`; an admin plane (`/api/v1/notifications`,
explicit `notify:read` / `notify:write` scopes that the viewer wildcard
never unlocks) SHALL manage subscriptions for any audience; the surface
SHALL expose the available channel plugins with their event
subscriptions.

#### Scenario: Viewer wildcard cannot read other people's subscriptions
- **WHEN** a key carrying `read:*` calls the admin list
- **THEN** it is refused with 403 naming `notify:read`

### Requirement: Channels are plugins with named credentials
Channel adapters SHALL be plugin processes declaring the `events`
capability and their event subscriptions in the manifest; channel
secrets (SMTP credentials, webhook tokens) SHALL be resolved from named
credentials declared in `plugins.yaml` and delivered over the plugin's
private stdio wire at spawn — never through the manifest and never
through the subprocess environment.

#### Scenario: Email channel end-to-end
- **WHEN** a subscription names the first-party email channel and a run finishes with a non-passed verdict
- **THEN** the plugin renders the notification (verdict, reason, counters) and sends it over SMTP to the subscription's recipient, and the send is audited

### Requirement: Defect triage workflow
Failures SHALL fingerprint-match existing defects (attach, stop re-triage) or create triage
suggestions; scope-based defects suggest links by label/RSQL-query match and never
silently mute.

#### Scenario: Recurring failure auto-attached
- **WHEN** the same failure signature arrives in a later test run
- **THEN** the result attaches to the existing defect and appears as a known failure

### Requirement: Tracker definition layering

Tracker definitions layer a SHALL deployment-owned file layer over per-org
API rows; by-name resolution MUST walk the CALLER's effective layer
(the file layer plus the caller org's API rows). A tracker name owned
by another org MUST be indistinguishable from a nonexistent one on
every org-scoped surface (no cross-org existence oracle). The
deployment's file layer remains visible to every org by design, and
the operator's instance scope ("") sees all rows.

#### Scenario: Foreign tracker name on the issue-create route

- **WHEN** a tenant names a tracker that exists only in another org's
  API layer
- **THEN** the response is the same no-leak 404 (tracker-not-found,
  name-normalized byte-identity with a nonexistent name) while a
  same-org def that exists but does not serve the project keeps the
  honest 409

### Requirement: Per-defect issue creation
Confirmed defects SHALL file issues on configured trackers with title/body rendered
through the shared template engine ({defect.*}/{testrun.*}/{var.*}) and the defect marker
embedded; the issue URL links back on the defect's API surface. Outbound calls run on an
async queue with per-call timeouts and per-tracker rate pacing — tracker failures are
visible job status and never fail or slow a triage action.

#### Scenario: Defect confirmed files the issue
- **WHEN** a defect reaches the tracker's create-on state (default known)
- **THEN** the tracker issue is created with the rendered body + marker and linked back

#### Scenario: Tracker outage is visible, not fatal
- **WHEN** the tracker returns errors while a triager works the queue
- **THEN** the job row shows the failure and retries with backoff while confirm,
  transition and mute keep succeeding

#### Scenario: Terminal tracker errors park instead of retrying
- **WHEN** a tracker call fails with a 4xx other than 408/429 (e.g. 401 bad credentials)
- **THEN** the job parks after the first attempt with the HTTP status in its last error
  and is not retried, while 5xx/408/429 keep retrying with backoff

#### Scenario: Queue history is bounded
- **WHEN** done jobs age past 7 days or webhook dedupe rows past 30 days
- **THEN** the periodic sweep removes them while pending/failed jobs and recent rows stay

### Requirement: Tracker adapter sync

The tracker plane reacts SHALL to defect events and inbound webhooks through
the applicable definitions; adoption of an unlinked issue is by the
body marker. Effect-bearing resolution MUST be org-bounded: the
webhook lane's name resolution stays instance-wide (the public mount
has no caller org; trackers.name is a global primary key and the HMAC
signature over the def's own secret is the auth), but MARKER ADOPTION
MUST be gated to the def's owning org — an API-layer tracker adopts
only defects in its own org; file-layer defs (the deployment-wide
operator layer) adopt across orgs. The job lane (create/comment/close)
MUST resolve the def inside the DEFECT's org (defect → project → org):
a foreign def — including a name freed by delete and re-created by
another org — MUST refuse as if the definition was removed, never act
with the foreign def's credentials.

#### Scenario: Forged marker cannot hijack adoption

- **WHEN** untrusted defect text (title, failure message) embeds a defect marker
- **THEN** the rendered issue body still carries this defect's exact appended marker
  and adoption resolves to the last marker in the body — never the forged one

#### Scenario: Foreign-org marker is not adopted

- **WHEN** a validly-signed webhook from an API-layer tracker carries a
  body marker naming a defect in another org
- **THEN** the event is acknowledged as not-ours (applied=false, no
  link row, no state drive); the same marker naming a defect in the
  tracker's own org is adopted

#### Scenario: Freed tracker name cannot pick up a queued job

- **WHEN** a queued tracker job's named definition is deleted and the
  name is re-created by another org before the job runs
- **THEN** the job fails closed with the removal refusal and the
  foreign tracker endpoint is never called

### Requirement: Tracker tokens resolve only on the declared host

The system SHALL resolve a provisioned tracker token only when the
destination host equals the operator-declared host
(TESTORAMA_TRACKER_<NAME>_HOST, or the file-layer host beside the token);
an undeclared token binds the type's public default host and nothing
else, across process restarts.

#### Scenario: Recreate after restart at a foreign host

- **WHEN** a tracker name with a provisioned token is deleted and, after
  a fresh server start on the same database, recreated at a host other
  than the declared one
- **THEN** the request carries no token

#### Scenario: Downgrade on the same host

- **WHEN** the declared host is reached over http and is not on
  allow_private_hosts
- **THEN** the request is refused

#### Scenario: No host in the refusal

- **WHEN** a token-bearing request is refused
- **THEN** the refusal message names no host

