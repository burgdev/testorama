## ADDED Requirements

### Requirement: Uploading state in the runs list

The runs grid (table + card) SHALL render the live grammar for leased runs:
the pulsing dot + `uploading`, replacing both the bare `live` word and
the `ended?` guess on those rows; the `ended?` inconsistency flag
remains only for live rows with NO warm lease and a stale recorded end
time, and the run's duration keeps ticking while uploading.

#### Scenario: A leased run in the grid

- **WHEN** a live run carries a warm upload lease
- **THEN** its grid row renders the pulsing dot + uploading instead of
  the bare live word, and the ended? flag stays suppressed
