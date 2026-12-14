## ADDED Requirements

### Requirement: Upload lease state on the run row

The testRuns list and detail rows MUST expose the derived lease state
without client-side heuristics: `uploading: true` iff the run is live
and its lease was refreshed within the grace window (the heartbeat
timeout), plus the raw `leaseRefreshedAt` timestamp. Client-side
`ended?`-class inconsistency flags stay reserved for genuinely
inconsistent rows (live, no warm lease, stale recorded end time) —
never for leased runs.

#### Scenario: Runs list carries uploading

- **WHEN** a live run's lease was refreshed within the grace window
- **THEN** the runs list and detail rows answer `uploading: true` and
  the lease refresh timestamp

#### Scenario: Cold lease is not uploading

- **WHEN** a live run's lease refresh is older than the grace window
- **THEN** the row answers `uploading: false` (the finisher owns the
  honest lapse)
