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



### Requirement: The rows tier moves the run's marker
The quota ladder's rows tier (the final rung: hard-deleting result rows oldest-first, age-blind, live-testRun-guarded, keep-rule-spared) SHALL emit
one run-scoped `result.purged` outbox event per hard-deleted result row, inside the same
transaction as the delete — the affected run's outbox marker (the ETag / tree-cache
invalidation clock) must move exactly when the run's tree shape changes. The earlier tiers
(attachment tombstones, raw prune marks) reshape no tree (the tree query reads neither
deleted_at-tombstoned attachment refs nor raw columns) and emit nothing.

#### Scenario: A rows-tier delete invalidates a cached tree

- **WHEN** quota enforcement hard-deletes a result row of a finished
  run whose grouped tree response is cached
- **THEN** the run's outbox marker advances (one `result.purged` row
  carrying the run's id) and the next tree request recomputes without
  the deleted leaf

#### Scenario: Tiers that reshape no tree emit nothing

- **WHEN** enforcement only tombstones attachment refs or marks raw
  files pruned
- **THEN** no outbox rows are written by those tiers
