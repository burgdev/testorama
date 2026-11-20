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
result counts, and the run's post-batch counters — and the SSE plane
(the live tail AND the Last-Event-ID replay) SHALL broadcast exactly
that one summary frame per committed batch, never one frame per
result: `result.ingested` outbox rows stay in the outbox (direct
outbox tailers — triage, notify, tracker — keep consuming them) but
never ride the SSE wire. The subscriber buffer behavior (1,024 frames,
drop-and-reconnect on overflow) and the replay window (4,096 rows) are
unchanged; a batch of N results must not overflow a healthy
subscriber, whatever N.

Rationale (Block 5 B5-06): a committed 50k batch used to fan out 50k
per-result frames in one burst — instant overflow of the 1,024-frame
subscriber buffer and a guaranteed `resume: reset` against the
4,096-row replay window. With chunked uploads the commit cadence is
per-chunk; one summary frame per batch carries the same information
(counts + counters) at O(1) frames.

#### Scenario: A committed batch announces itself

- **WHEN** an ingest batch commits (any transport)
- **THEN** the outbox carries one `batch.ingested` event for it with
  the batch id, file/result counts and the run's counters

#### Scenario: One frame per batch on the wire

- **WHEN** a batch of N results commits while a subscriber watches the
  run's or project's topic
- **THEN** the subscriber receives exactly ONE `batch.ingested` frame
  for it and ZERO `result.ingested` frames, whatever N

#### Scenario: Replay coalesces identically

- **WHEN** a client reconnects with a Last-Event-ID inside the window
  and the missed window contains per-result rows
- **THEN** the replayed stream carries the coalesced frames (one per
  batch), never the per-result flood; frame ids still advance past
  every skipped row

#### Scenario: Direct outbox tailers are unaffected

- **WHEN** the triage consumer, notify router or tracker plane tails
  `event_outbox`
- **THEN** per-result `result.ingested` rows are still there, in id
  order, unchanged

#### Scenario: Unknown consumers are unaffected

- **WHEN** a consumer that predates `batch.ingested` receives it
- **THEN** the frame is ignored (unknown event types never break the
  stream contract)



### Requirement: The shared live transport defaults to the platform fetch
The web client's shared live connection (the fetch-based SSE transport) SHALL use
the platform `fetch` when no test fetcher is injected: a healthy deployment MUST reach the
SSE stream on first connect, and the polling fallback MUST engage only after genuine
transport failures (proxy-stripped streams, server down), never because no fetcher was
provided. Injected fetchers keep precedence (tests and sandboxed environments).

Rationale (fix-list-performance F1): the store required an injected
fetcher but no production caller passed one — every live page's
`connect()` threw synchronously, four instant "failures" tripped the
poll fallback within ~2s, and every open tab refetched the full runs
list every 3s forever (38 identical list GETs measured in 64s on an
idle page; at the review's bar scale each poll costs 347–625ms of DB
time — PG-3).


#### Scenario: SSE-first with no injected fetcher

- **WHEN** a consumer subscribes without a fetcher and the events
  endpoint is reachable
- **THEN** the connection uses the platform fetch, reaches conn=live,
  and no poll timer is created

#### Scenario: The poll fallback still guards broken streams

- **WHEN** the events endpoint genuinely fails repeatedly
- **THEN** the fallback poll engages exactly as before (re-probing
  SSE every 5th tick), and recovers to SSE when the stream returns
