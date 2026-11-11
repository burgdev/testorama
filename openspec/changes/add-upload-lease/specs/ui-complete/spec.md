## ADDED Requirements

### Requirement: Uploading state in the runs list

The runs grid (table + card) renders the live grammar for leased runs:
the pulsing dot + `uploading`, replacing both the bare `live` word and
the `ended?` guess on those rows; the `ended?` inconsistency flag
remains only for live rows with NO warm lease and a stale recorded end
time, and the run's duration keeps ticking while uploading.
