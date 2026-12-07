# api-query Specification (delta)

## ADDED Requirements

### Requirement: A filter-only field is refused as a group level

A `group_by` level that names a testRun built-in field which is not a column SHALL answer
400 `bad-group-by`, the key named in the message, on both grouping surfaces (the testruns
list and the widget batch) and on SQLite and on Postgres; it SHALL NOT answer 500. The
groupable built-ins SHALL be the column fields only (a string, number, date, boolean or
vocabulary column: `verdict`, `lifecycle`, `external_ref`, the counters and the dates); a
built-in of any other kind SHALL be filter-only: today `milestone` (a name, alias or
`@current` / `@previous` match), `milestone.status` and `milestone.isnull`. The refusal
SHALL be the same in every level position. In the widget batch it SHALL be that widget's
own error (`error.code` `bad-group-by`), the other widgets' data intact. Every other
level SHALL answer as before: a column level, a run-property level (a key that merely
starts with a refused field's name is a property and groups as one) and a registry label
level. The refused fields SHALL keep filtering, in a grouped request and in an ungrouped
one alike: the refusal is the group level's alone, never the filter's.

#### Scenario: The milestone match is refused, never a 500

- **WHEN** the testruns list is asked `group_by=milestone`, and a runs counts-bar in the
  widget batch is asked `groupBy=milestone`, on SQLite and on Postgres
- **THEN** the list answers 400 `bad-group-by` with `milestone` named in the message, the
  batch answers 200 with that widget's `error.code` `bad-group-by` naming `milestone`, and
  no answer is 500

#### Scenario: The family is refused alike, in any position

- **WHEN** the testruns list is asked `group_by=milestone.status`, `milestone.isnull`,
  `verdict,milestone` and `milestone,verdict`
- **THEN** each answers 400 `bad-group-by` naming the refused key, the last two naming
  `milestone`

#### Scenario: A refused widget spares its neighbours

- **WHEN** a widget batch holds two runs counts-bars, one under `groupBy=verdict` and one
  under `groupBy=milestone`
- **THEN** the batch answers 200: the first widget carries its buckets, the second carries
  `error.code` `bad-group-by` and no data

#### Scenario: The columns and a look-alike property group as before

- **WHEN** four testruns are grouped by `verdict`, by `lifecycle` and by `external_ref`,
  and by the run property `milestone.note`, which only one of them carries
- **THEN** the first three answer the groups and testrun counts they answered before this
  requirement, and the property answers its one carrier under its value and the other
  three in the no value group

#### Scenario: The refused fields keep filtering

- **WHEN** one of the four testruns is assigned to the milestone `v1.0` and the others are
  unassigned, and the testruns list is asked `filter=milestone.isnull==true` with
  `group_by=verdict`, `filter=milestone==v1.0` with `group_by=lifecycle`, and
  `filter=milestone==v1.0` without grouping
- **THEN** each answers 200: the first grouping covers only the three unassigned testruns,
  the second only the assigned one, and the ungrouped list holds only the assigned one
