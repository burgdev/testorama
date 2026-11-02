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
Test run finish SHALL occur via explicit finish (primary), implicit batch finish, or heartbeat
timeout; executor.json is a hint only.

#### Scenario: Abandoned live test run
- **WHEN** no heartbeat or upload arrives for HEARTBEAT_TIMEOUT
- **THEN** the test run finishes with reason `timeout` and a testrun.finished event is emitted

