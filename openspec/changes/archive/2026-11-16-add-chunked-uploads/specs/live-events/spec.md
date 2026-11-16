## ADDED Requirements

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
