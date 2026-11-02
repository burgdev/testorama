# query-api Specification

## Purpose
TBD - created by archiving change add-query-live-api. Update Purpose after archive.
## Requirements
### Requirement: RSQL filtering
List endpoints SHALL accept an RSQL `filter` with standard FIQL operators over built-in
fields (lifecycle/verdict vocabulary) and test run properties; key-scoped predicates are
inner-join for every operator; malformed filters return 400 with token/position detail.

#### Scenario: Negation on absent property
- **WHEN** filtering `branch!=main`
- **THEN** test runs without a branch property are excluded (documented semantics)

#### Scenario: Guard rails
- **WHEN** a group-by exceeds 10k distinct keys, an `=in=` list exceeds 1000 values, or
  offset exceeds 100k
- **THEN** the API returns 400/413/400 respectively with guidance (use facet / cursor)

### Requirement: Export
`&format=csv` SHALL bypass paging and stream the full filtered result (server cap 100k rows).

#### Scenario: Export large result
- **WHEN** a filter matches 5 000 test runs and CSV is requested
- **THEN** the response streams 5 000 rows ignoring limit/offset

