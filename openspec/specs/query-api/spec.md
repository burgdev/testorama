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

### Requirement: Case-history rows carry their labels

Every item of a case's result history
(`GET /projects/{p}/testcases/{case}/results`) SHALL carry the
entry's label pairs as `labels: [{name, value}]` (name = the label
kind), deterministically ordered by (name, value) — the same shape the
result document carries, so kind-based badge display (the
user-scoped badge selection) renders without a second fetch. Entries
without labels SHALL carry an empty array, never null. The pairs add
no new surface: the rows they attach to already passed the caller's
visibility boundary.

#### Scenario: The wire shape is pinned

- **WHEN** a case's history lists one entry uploaded with labels `platform=Elara900` and `requirement=REQ-1` beside a label-free retry
- **THEN** the labeled entry carries exactly those two pairs (kind-ordered) and the label-free entry carries `[]`

