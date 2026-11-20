# scheduling Specification

## Purpose
TBD - created by archiving change add-scheduling. Update Purpose after archive.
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
