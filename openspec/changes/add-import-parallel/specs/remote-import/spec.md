# remote-import

## ADDED Requirements

### Requirement: Bounded concurrent walk fetches

The import's walk-based fetches (directory listing walks and the
report formats' per-file fetch passes) MUST fetch files through a
bounded worker pool — default 6 workers, operator-tunable via
`TESTORAMA_IMPORT_CONCURRENCY` (validated at boot, bounds 1..16; 1
restores the serial path) — while preserving every serial-path
contract: results are emitted strictly in WALK order (the resume
journal's keys, batch composition and report counters never see
completion order), every worker fetch passes the same fetch boundary
(per-request timeout, path safety checks, SSRF netguard), and a
cancelled import drains in-flight fetches promptly without emitting.

#### Scenario: Thousands of small files import in parallel

- **WHEN** a listing location holds thousands of result files on a
  high-latency host
- **THEN** the import fetches up to the configured worker count
  concurrently and emits every file in the same order a serial import
  would have produced

#### Scenario: A mis-tuned concurrency knob fails at boot

- **WHEN** the server boots with `TESTORAMA_IMPORT_CONCURRENCY` set
  outside 1..16 or not an integer
- **THEN** startup fails with an error naming the knob and its bounds

#### Scenario: Cancellation mid-walk

- **WHEN** the import's context is cancelled while workers are
  mid-fetch
- **THEN** in-flight fetches abort through their request contexts and
  the import returns the context error without hanging or leaking

#### Scenario: Big bodies do not multiply unbounded

- **WHEN** the walked files are large relative to the batch budget
- **THEN** a byte-claim damper degrades the pool toward fewer
  in-flight fetches (the streaming lane's batch-bounded memory story
  holds; the per-file fetch cap remains absolute)
