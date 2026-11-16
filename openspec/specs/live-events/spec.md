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
lease warm through long quiet phases). The timeout CLAIM MUST re-prove
staleness at UPDATE time with the same last-activity predicate and the
sweep's own cutoff: a lease or heartbeat refresh landing between the
stale SELECT and the claim MUST leave the run live (RowsAffected 0,
no testrun.finished event, no spurious timeout finish).

#### Scenario: A dead uploader lapses

- **WHEN** an uploader dies mid-session and its lease stops refreshing
- **THEN** the staleness finisher fires the timeout inside the grace
  window and the run ends with finish_reason timeout

#### Scenario: A refresh wins the SELECT-to-claim race

- **WHEN** a run is selected as stale and a lease/heartbeat refresh
  lands after the SELECT but before the claim UPDATE
- **THEN** the claim matches zero rows, the run stays live, and no
  testrun.finished event is emitted; a still-stale run claimed with the
  same cutoff finishes with reason timeout

### Requirement: Per-batch summary event

Every committed ingest batch SHALL emit exactly one `batch.ingested`
outbox event carrying the testrun id, the batch id, the file and
result counts, and the run's post-batch counters — the per-batch
cadence frame. It is additive to the existing per-result
`result.ingested` events (which stay until frame coalescing lands as
its own pass); consumers that do not know the event ignore it, and
the web client's existing debounced true-ups are unaffected.

Rationale (Block 5 B5-06's cheap half): with chunked uploads the
commit cadence becomes per-chunk — a summary frame per batch gives
live consumers (CLI, MCP, agents) chunk-level progress without
parsing one frame per result.

#### Scenario: A committed batch announces itself

- **WHEN** an ingest batch commits (any transport)
- **THEN** the outbox carries one `batch.ingested` event for it with
  the batch id, file/result counts and the run's counters

#### Scenario: Unknown consumers are unaffected

- **WHEN** a consumer that predates the event receives it
- **THEN** the frame is ignored (unknown event types never break the
  stream contract); no per-result event is removed

