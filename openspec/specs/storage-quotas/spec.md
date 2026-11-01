# storage-quotas Specification

## Purpose
TBD - created by archiving change add-storage-quotas. Update Purpose after archive.
## Requirements
### Requirement: Byte quotas via blob ledger
Storage usage SHALL be accounted exactly through a blob ledger (dedup-aware) and
bounded by global and per-project byte quotas enforced by the retention ladder
oldest-first, with keep rules never violated and usage exposed without storage
backend calls.

#### Scenario: Hard quota enforcement
- **WHEN** a project exceeds its quota and the quota job runs
- **THEN** attachments.large are deleted oldest-first until under limit; results
  and aggregates remain queryable; usage metric reflects the freed bytes

#### Scenario: Keep rules block the quota
- **WHEN** quota cannot be met without deleting keep-rule-protected items
- **THEN** nothing protected is deleted, and the job reports quota-unreachable
  (metric + status flag) instead

