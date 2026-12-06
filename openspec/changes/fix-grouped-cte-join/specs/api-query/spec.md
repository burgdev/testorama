# api-query Specification (delta)

## ADDED Requirements

### Requirement: The runs grouping joins each declared CTE by its own name

The runs grouping behind `group_by` and `groupBy` SHALL join every CTE it
declares exactly once, by the name it was declared with. The testruns
list (`GET /projects/{p}/testruns`) and the widget batch
(`POST /projects/{p}/dashboards/data`) answer through one grouping engine
whose `WITH` clause names each CTE by its KEY's index; a builtin
column level (`verdict`, `lifecycle`, `external_ref`, …) declares no CTE
and SHALL NOT shift the names of the CTEs declared after it. Every ordered
grouping of one to three levels over the supported dimensions (builtin
columns, run properties, registry label kinds) SHALL answer 200 within the
guard rails (a group-by over 10k distinct keys stays the 400 of RSQL filtering's Guard rails) with its
groups on both surfaces; no order SHALL answer 500 that differs from a
working order only in the order of its levels, on SQLite or on Postgres.

Rationale (fix-grouped-cte-join, the dashboards' UI review F1): the
engine named its CTEs by the KEY's index but joined them by the CTE
slice's position — a builtin key at level 1 declared no CTE, so the first
join named `g0`, a table the `WITH` never declared (`no such table: g0`;
`relation "g0" does not exist`); a column in the middle of three levels
named `g1`. Fourteen ordered pairs were tried on the demo: six refused.

#### Scenario: A column then a property answers (the review's six)

- **WHEN** `group_by` is one of `verdict,PLATFORM`, `verdict,env.os`,
  `lifecycle,PLATFORM`, `external_ref,PLATFORM`, `verdict,RUN_INDEX`,
  `external_ref,build.name`
- **THEN** the testruns list and a runs counts-bar under the same
  `groupBy` both answer 200, and every group carries both levels' values

#### Scenario: A column then a label answers

- **WHEN** `group_by` is `verdict,label.env` and `label.env` is a
  confirmed registry kind
- **THEN** both surfaces answer 200 with the groups of the label join,
  as `label.env,verdict` already did

#### Scenario: A column in the middle of three levels answers

- **WHEN** `group_by` is `PLATFORM,verdict,env.os` (or
  `verdict,PLATFORM,env.os`)
- **THEN** both surfaces answer 200 and every level constrains the
  groups: a testrun carrying `PLATFORM` but not `env.os` is in no group

#### Scenario: The working orders keep answering

- **WHEN** `group_by` is the reverse of any order above, or a
  column-only order (`verdict,lifecycle`, `lifecycle,external_ref`)
- **THEN** both surfaces answer 200 as before the fix

#### Scenario: Both surfaces, one answer

- **WHEN** the same `group_by` is asked of the testruns list and of a
  runs counts-bar in the widget batch
- **THEN** the buckets equal the list's groups in number and in testrun
  counts

### Requirement: The order of the grouping levels changes no count

A grouping level SHALL count the testruns its dimension's law names, in
every position: a builtin column level every testrun of the filtered set;
a run-property level the testruns carrying that property; a registry
label level the testruns whose latest results carry a value of the kind.
The same unordered levels SHALL answer the same testrun counts in either
order. A testrun without a property's value SHALL NOT be counted under
that property's level (a `no value` group is a ruling yet to be made —
not this change's; the fix adds no group and removes none).

#### Scenario: The sums are the levels' laws

- **WHEN** four testruns of six results each — three carrying
  `PLATFORM`, two carrying `env.os`, two carrying the label `env` on
  their latest results, one carrying no property — are grouped by
  `verdict,PLATFORM`, by `verdict,env.os`, by `verdict,label.env` and by
  `verdict,lifecycle`
- **THEN** the groups' testrun counts sum to 3, to 2, to 2 and to 4,
  each group reporting six results per testrun

#### Scenario: Either order, the same sums

- **WHEN** the same testruns are grouped by `PLATFORM,verdict`
- **THEN** the groups sum to 3, the same testruns as `verdict,PLATFORM`

#### Scenario: A dropped level shows in the sum

- **WHEN** the same testruns are grouped by `PLATFORM,verdict,env.os`
  and one of the three `PLATFORM` testruns carries no `env.os`
- **THEN** the groups sum to 2 — a join that let a testrun without `env.os`
  through at that level (a LEFT JOIN there) would sum to 3
