# query-api Specification delta

## ADDED Requirements

### Requirement: latest_per_group query parameter

The testruns list (and its CSV export) SHALL accept
`latest_per_group=1` together with `group_by=<kind>`: each group
collapses to its newest row server-side. The parameter is composable
with `filter` and `order`.

#### Scenario: CSV respects the collapse

- **WHEN** exporting with `group_by=branch&latest_per_group=1`
- **THEN** the CSV contains one row per group (its newest)

> Note: this delta is the seam the web lane sends today; the
> server-side implementation belongs to the query-plane lane
> (add-query-builder-v2 task 5.1, BLOCKED there).
