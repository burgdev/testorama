# notifications Specification

## Purpose
TBD - created by archiving change add-notifications. Update Purpose after archive.
## Requirements

### Requirement: Notification router over the canonical outbox
The platform SHALL route subscribable events (`testrun.finished`,
`defect.created`, `defect.updated`, `defect.state_changed`) from the
canonical event outbox to CHANNEL PLUGINS per stored subscriptions, with
the core carrying no channel logic; delivery SHALL push the event plus
routing context to the plugin's `event.deliver` hook and treat its ack
as load-bearing.

#### Scenario: Immediate delivery
- **WHEN** a `testrun.finished` event matches a subscription with digest `immediate`
- **THEN** the router pushes it to the subscription's channel plugin on its next pass and audits the outcome (`notify.sent` on accept)

#### Scenario: Plugin off is terminal, transport failure is not
- **WHEN** the plugin subsystem is off, or the channel is not a running subscriber
- **THEN** the delivery is audited as refused, the cursor advances, and a `notify.channel_unavailable` ops alarm is raised on the event stream (a dropped notification must be operator-visible)
- **WHEN** a running channel fails at the wire
- **THEN** the router holds its cursor short of the event and re-delivers on a later pass (at-least-once; a channel that succeeded on a partial pass may see the event again)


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
