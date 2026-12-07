# api-query Specification (delta)

## ADDED Requirements

### Requirement: A filter-only field is refused as a group level

The grouping engine SHALL admit a group level by an ALLOW-LIST and refuse every other
built-in. An admitted level is a built-in COLUMN field (one of the column kinds: a
string, number, date, boolean or vocabulary column: `verdict`, `lifecycle`,
`external_ref`, the counters and the dates), a registry label kind (`label.<kind>`), or
a run property: a bare key (one that merely starts with a refused field's name, such as
`milestone.note`, is a property and groups as one), or one of the two registry property
aliases `build_name` and `build_order`, which group as their run properties `build.name`
and `build.order` today and after this requirement. A testRun built-in of any other
kind is FILTER-ONLY: its level SHALL answer 400 `bad-group-by`, the key named in the
message, on both grouping surfaces (the testruns list and the widget batch) and on
SQLite and on Postgres, and SHALL NOT answer 500. Today the filter-only family is
`milestone` (a name, alias or `@current` / `@previous` match), `milestone.status` and
`milestone.isnull`; a kind not on the list, today's or one added later, is refused
alike. The refusal SHALL be the same in every level position. In the widget batch it
SHALL be that widget's own error (`error.code` `bad-group-by`), the other widgets' data
intact. The refused fields SHALL keep filtering, in a grouped request and in an
ungrouped one alike: the refusal is the group level's alone, never the filter's.

#### Scenario: The milestone match is refused, never a 500

- **WHEN** the testruns list is asked `group_by=milestone`, and a runs counts-bar in the
  widget batch is asked `groupBy=milestone`, on SQLite and on Postgres
- **THEN** the list answers 400 `bad-group-by` with `milestone` named in the message, the
  batch answers 200 with that widget's `error.code` `bad-group-by` naming `milestone`, and
  no answer is 500

#### Scenario: The family is refused alike, in any position

- **WHEN** the testruns list is asked `group_by=milestone.status`, `milestone.isnull`,
  `verdict,milestone` and `milestone,verdict`
- **THEN** each answers 400 `bad-group-by` naming the refused key as a whole (a message
  that names only `milestone` does not name `milestone.status`), the last two naming
  `milestone`

#### Scenario: A refused widget spares its neighbours

- **WHEN** a widget batch holds two runs counts-bars, one under `groupBy=verdict` and one
  under `groupBy=milestone`
- **THEN** the batch answers 200: the first widget carries its buckets, the second carries
  `error.code` `bad-group-by` and no data

#### Scenario: The allow-list groups as before: every column kind, the aliases, a look-alike property

- **WHEN** four testruns, three carrying `build.name` and `build.order` (two of them the
  same values), are grouped by the vocabulary columns `verdict` and `lifecycle`, by the
  string column `external_ref`, by the date column `created`, by the counter `total`,
  by the property aliases `build_name` and `build_order`, and by the run property
  `milestone.note`, which only one of them carries
- **THEN** each answers 200 with the groups and testrun counts it answered before this
  requirement (`verdict`: failed 2, passed 2; `lifecycle`: finished 4; `external_ref`
  and `created`: four groups of one; `total`: one group of four; `build_name` (`b1` 2,
  `b2` 1) and `build_order` (`7` 2, `8` 1), each with its no value group of one), and
  the property answers its one carrier under its value and the other three in the no
  value group

#### Scenario: The refused fields keep filtering

- **WHEN** one of the four testruns is assigned to the open milestone `v1.0` and the
  others are unassigned, and the testruns list is asked `filter=milestone.isnull==true`
  with `group_by=verdict`; `filter=milestone==v1.0` with `group_by=lifecycle` and
  without grouping; `filter=milestone==@current` with `group_by=verdict`; and
  `filter=milestone.status==open` and `filter=milestone.status==released` with
  `group_by=lifecycle` (the field's own grammar: `open`, `released`, `archived`)
- **THEN** each answers 200: the first grouping covers only the three unassigned
  testruns; the `v1.0`, `@current` and `status==open` groupings and the ungrouped list
  cover only the assigned one; the `status==released` grouping covers none (no groups)
