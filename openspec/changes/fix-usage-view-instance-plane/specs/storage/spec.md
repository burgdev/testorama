# storage Specification (delta)

## ADDED Requirements

### Requirement: A test of the usage view's instance plane forces the rollup state it asserts

A test that asserts the instance plane's usage figures (`GET
/api/v1/admin/usage`, read by an instance-plane principal) EQUAL the
ledger SHALL first force the rollup state by calling the refresh verb
after its ledger seeds, SHALL assert the figure on the refresh verb's
own response and on the read after it, each with an `as_of` not
earlier than the wall-clock time (epoch ms) the test took immediately
before the refresh, and SHALL compare `blob_bytes` with `SUM(size)`
over the live `blobs` rows (`refcount > 0`) read after the refresh. It
SHALL NOT depend on whether a boot pass of the job registry has
written a bucket before its read. A test that pins the lag by design (a
snapshot it writes, a ledger it moves) is the archived law's own pin
and is not bound here. The LAW
of the instance plane's figures is the archived requirement `Usage
snapshots and the storage analytics read`
(`openspec/specs/storage/spec.md`, with its scenarios `The view reads
the rollup, not the ledger` and `The manual refresh verb`): this
requirement restates none of it and changes none of it.

#### Scenario: The test forces the rollup state
- **WHEN** a test seeds live blobs into the ledger, calls the refresh
  verb as an instance-plane principal, then reads
  `GET /api/v1/admin/usage?scope=org`
- **THEN** the refresh response and the read after it both carry an
  `as_of` not earlier than the wall-clock time taken immediately
  before the refresh, `org_id` null, and a
  `blob_bytes` equal to `SUM(size)` over the live `blobs` rows read
  after the refresh

#### Scenario: The test does not race the boot passes
- **WHEN** `TestOrgsUsageViewOrgBound` asserts the instance plane's
  `blob_bytes` in a race-built run whose boot takes longer than the
  registry's first boot slot
- **THEN** the assertion does not depend on whether a boot pass wrote a
  bucket before the seeds, because the test forced the rollup state
  first; the one residual window (a boot pass reading the ledger before
  the seeds and writing after the refresh, overwriting the org row)
  is named in the design, not claimed away
