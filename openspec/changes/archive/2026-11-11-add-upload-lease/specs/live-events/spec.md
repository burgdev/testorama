## MODIFIED Requirements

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
