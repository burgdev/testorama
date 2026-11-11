# live-events Specification

## Purpose
TBD - created by archiving change add-query-live-api. Update Purpose after archive.
## Requirements
### Requirement: Multiplexed SSE stream
GET /api/v1/events SHALL carry all subscribed topics on one stream with canonical event
names (spec 01 registry), view-only progress events, and Last-Event-ID resume from the
event outbox.

#### Scenario: Resume after reconnect
- **WHEN** a client reconnects with Last-Event-ID within the outbox window
- **THEN** missed events for its topics are replayed in order

#### Scenario: Outbox overflow
- **WHEN** the reconnect point is older than the outbox window
- **THEN** the server emits `resume: reset` and the client refetches full state

**Non-goal (this change):** multi-replica T2 fanout — single-node stream; the shared
outbox/Redis constraint lands with T2 (spec 05).

### Requirement: Finish detection

The staleness finisher's activity inputs MUST include the upload lease
refresh timestamp alongside creation, latest batch completion, and
heartbeat; the heartbeat endpoint MUST also refresh an open upload lease
(an open lease is uploader liveness — a heartbeating uploader keeps its
lease warm through long quiet phases).

#### Scenario: A dead uploader lapses

- **WHEN** an uploader dies mid-session and its lease stops refreshing
- **THEN** the staleness finisher fires the timeout inside the grace
  window and the run ends with finish_reason timeout

