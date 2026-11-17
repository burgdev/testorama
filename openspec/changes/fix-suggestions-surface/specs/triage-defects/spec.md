## ADDED Requirements

### Requirement: The triage queue carries a run dimension

The queue endpoint (`GET /triage/queue`) SHALL scope its feed to a test
run on `?testrun=<id>`: a fingerprint-kind suggestion is in the run iff
a failed/broken result of the run carries its fingerprint (computed
under the project's effective config — the matcher's own tier-2 law,
never a stored-hash-only guess), and a scope-kind suggestion iff its
case carries a failed/broken result in the run. Each run-scoped row
SHALL answer `runOccurrences` (how many of the run's failures ride it)
alongside its whole-history occurrence counter, and a run with no
failures SHALL answer the honest empty list. The dimension composes
with the existing state/kind/category filters and the visibility
boundary (an invisible run is the same honest empty list).

#### Scenario: The failing run's pending suggestions

- **WHEN** a run's failures fell to the fingerprint-miss tier and the
  queue is read with `?testrun=<that run>&state=open`
- **THEN** the feed lists exactly the open suggestions whose
  fingerprints the run's failures carry, each with `runOccurrences`
  counting the run's own failures on that suggestion

#### Scenario: The confirmed defect's suggestion never appears

- **WHEN** a run's failure attached to a confirmed defect at ingest
  (tier 1/2 attach, no suggestion minted)
- **THEN** the run-scoped open feed does not list it (attachment
  suppresses re-triage; there is no row to scope)

#### Scenario: A green run answers empty

- **WHEN** the queue is read with `?testrun=` naming a run without
  failed/broken results
- **THEN** the feed is the honest empty list
