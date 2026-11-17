# live-events Specification — MODIFIED for fix-b5-tier3

## MODIFIED Requirements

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
