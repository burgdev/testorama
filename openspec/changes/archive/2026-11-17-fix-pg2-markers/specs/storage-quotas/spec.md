# storage-quotas Specification — DELTA for fix-pg2-markers

## ADDED Requirements

### Requirement: The rows tier moves the run's marker

The quota ladder's rows tier (the final rung: hard-deleting result
rows oldest-first, age-blind, live-testRun-guarded, keep-rule-spared)
SHALL emit one run-scoped `result.purged` outbox event per
hard-deleted result row, inside the same transaction as the delete —
the affected run's outbox marker (the ETag / tree-cache invalidation
clock) must move exactly when the run's tree shape changes. The
earlier tiers (attachment tombstones, raw prune marks) reshape no
tree (the tree query reads neither deleted_at-tombstoned attachment
refs nor raw columns) and emit nothing.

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
