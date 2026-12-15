# api-query Specification (delta)

## MODIFIED Requirements

### Requirement: Multiplexed SSE stream
GET /api/v1/events SHALL carry all subscribed topics on one stream with canonical event
names (spec 01 registry), view-only progress events, and Last-Event-ID resume from the
event outbox. Every event the stream carries SHALL be reached however or whenever
it was written: the stream's cursor is the greatest identifier it has
seen, so every outbox identifier SHALL carry its writing millisecond as
the prefix (time-ordered, never random) and an ops alarm or a run pin or
unpin event never silences an event written in a later millisecond
(`fix-outbox-random-id-strand`).

#### Scenario: Resume after reconnect
- **WHEN** a client reconnects with Last-Event-ID within the outbox window
- **THEN** missed events for its topics are replayed in order

#### Scenario: Outbox overflow
- **WHEN** the reconnect point is older than the outbox window
- **THEN** the server emits `resume: reset` and the client refetches full state

#### Scenario: An alarm or pin event never silences the stream
- **WHEN** an ops alarm is raised or a run is pinned or unpinned and a later event lands in the outbox
- **THEN** the stream carries the alarm or pin event and the later event, in writing order across milliseconds, and the cursor stays inside the time-ordered identifier range

**Non-goal (this change):** multi-replica T2 fanout — single-node stream; the shared
outbox/Redis constraint lands with T2 (spec 05).
