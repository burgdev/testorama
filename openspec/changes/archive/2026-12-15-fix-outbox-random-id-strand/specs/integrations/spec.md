# integrations Specification (delta)

## MODIFIED Requirements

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
