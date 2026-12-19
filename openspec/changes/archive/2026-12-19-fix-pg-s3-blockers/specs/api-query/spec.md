# api-query Specification (delta)

## ADDED Requirements

### Requirement: Grouped reads are valid on every dialect
A read that aggregates SHALL be valid on Postgres as it is on SQLite:
every column it selects or orders by outside an aggregate SHALL be a
grouping column, or belong to a table whose whole primary key is among
the grouping columns (Postgres grants exactly that dependence; SQLite
accepts the loose form and hides the defect until the first Postgres
deployment). The project listing (`(*query.Service).Projects`) and the
single-project read (`(*query.Service).GetProject`) SHALL group by the
project's primary key together with the space's, so the space columns
they select and order by are valid on both dialects, and one Postgres
leg SHALL pin both reads on a database clustered with the C collation.
Every other grouped read that joins a second table SHALL satisfy the
same law; the audit at this change's landing found no other read in
default of it.

#### Scenario: The project listing and the single read answer on Postgres
- **WHEN** `Projects` and `GetProject` run on a Postgres database clustered
  with the C collation over spaces, their member projects, ungrouped
  projects and two runs on one member
- **THEN** the listing answers in bucket order (space position, then
  project id within the bucket; ungrouped projects last), each row
  carrying its space's id, name and slug — empty on an ungrouped row —
  its run count and its last run's stamp; `GetProject` answers the same
  row for one project and the honest 404 for a missed one; with
  `GROUP BY p.id` alone restored on either read that read fails with
  SQLSTATE 42803 and the pin reds
