# storage Specification (delta)

## ADDED Requirements

### Requirement: The usage view's instance plane serves a complete rollup, and its test forces the state it reads

The usage view SHALL answer an instance-plane principal's
`GET /api/v1/admin/usage` figures (`blob_bytes`, `pinned_blob_bytes`,
`db_bytes`, `result_rows`, `attachment_count`) from the org-total row
(the `project_id = ''` row) of the latest `usage_snapshots` bucket, and
SHALL NOT aggregate the ledger live at open; those figures MAY lag the
ledger by design, stamped by `as_of`. A rollup pass SHALL write the
bucket complete (every project's row and the org-total row, the org
row's `blob_bytes` the distinct-hash live union of the ledger at that
pass), so that after a recompute (the refresh verb, or a direct rollup
recompute) the instance plane's `blob_bytes` equals the ledger's live
union at that pass. A test that asserts the instance plane's usage
figures SHALL force the rollup state it asserts (the refresh verb after
its ledger seeds, or a snapshot written by the test) and SHALL NOT
depend on whether a boot pass of the job registry has written a bucket
before its read.

#### Scenario: The instance plane after a forced recompute
- **WHEN** an instance-plane principal refreshes the usage rollup after
  live blobs were added to the ledger, then reads
  `GET /api/v1/admin/usage?scope=org`
- **THEN** `blob_bytes` equals the ledger's live union at the refresh,
  `org_id` is null, and `as_of` is the refresh's stamp

#### Scenario: The ledger moves after the pass
- **WHEN** a live blob is added to the ledger after the last rollup pass
  and the instance plane reads the view without refreshing
- **THEN** `blob_bytes` is the bucket's figure, not the ledger's live
  union, and the figure moves only after the next scheduled pass or the
  refresh verb

#### Scenario: The test does not race the boot passes
- **WHEN** `TestOrgsUsageViewOrgBound` asserts the instance plane's
  `blob_bytes` in a race-built run whose boot takes longer than the
  registry's first boot slot
- **THEN** the assertion holds in every run, because the test forced the
  rollup state before its read, whether or not a boot pass wrote a
  bucket first
