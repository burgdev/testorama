# testruns Specification (delta)

## MODIFIED Requirements

### Requirement: Purge rides the retention ladder
The GC pass SHALL treat purge-marked entities as expired for every tier
they occupy — attachments, raw objects, result rows, run rows, and
(last tier) case rows whose results died first — gated on the grace
window anchored at hidden_at. Live runs stay exempt; a case with any
remaining result is never deleted (the FK holds). The GC summary SHALL
report cases deleted.

#### Scenario: The delete completes tier by tier

- **WHEN** a run is hidden with purge intent and the grace window passes
- **THEN** the next GC pass tombstones its attachments, deletes its raw objects
  (a packed file's registry and index rows at that pass; its bytes leave with
  its pack), then its result and run rows — and within the grace window nothing
  is removed

#### Scenario: A purge-marked packed file

- **WHEN** a purge-marked result's raw is a member of a pack that other members
  still hold
- **THEN** the pass deletes its registry row and its member's index row, so no
  read resolves it, and its bytes are gone when the pack's last hold is
  released
