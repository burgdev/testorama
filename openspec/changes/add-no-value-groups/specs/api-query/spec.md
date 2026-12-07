# api-query Specification (delta)

## MODIFIED Requirements

### Requirement: The order of the grouping levels changes no count

A grouping level SHALL count the testruns its dimension's law names, in every position: a
builtin column level every testrun of the filtered set; a run-property level the testruns
carrying that property; a registry label level the testruns whose latest results carry a
value of the kind. The same unordered levels SHALL answer the same testrun counts in
either order. A testrun without a value at a property or label level SHALL join that
level's no value group (see "The no value group" below) and SHALL NOT vanish from the
answer: the owner's ruling of 2026-12-07 ("yes, runs without a property value should form
a 'no value' group for properties and labels alike"), which replaces the inner-join law
this requirement pinned when the valueless had no group to join.

#### Scenario: The sums are the levels' laws

- **WHEN** four testruns of six results each — three carrying `PLATFORM`, two carrying
  `env.os`, two carrying the label `env` on their latest results, one carrying no
  property — are grouped by `verdict,PLATFORM`, by `verdict,env.os`, by
  `verdict,label.env` and by `verdict,lifecycle`
- **THEN** the valued groups' testrun counts are 3, 2 and 2, each group reporting six
  results per testrun, the column level counts all 4 under its lifecycles, and every
  property or label level also answers the no value group carrying the runs without a
  value, so each level's groups together sum to 4

#### Scenario: Either order, the same sums

- **WHEN** the same testruns are grouped by `PLATFORM,verdict`
- **THEN** the groups answer the same counts as `verdict,PLATFORM`, the no value group
  included

#### Scenario: A deeper level's valueless runs sit in its no value group

- **WHEN** the same testruns are grouped by `PLATFORM,verdict,env.os` and one of the
  three `PLATFORM` testruns carries no `env.os`
- **THEN** the valued `env.os` groups hold 2, the no value group under that testrun's
  `PLATFORM` band holds 1, and the `PLATFORM` band's groups sum to its 3 (2 + 1), the
  no value level-1 band carrying the fourth

## ADDED Requirements

### Requirement: The no value group

A run of the filtered set without a value at a run-property or registry-label level SHALL
join a visible "no value" group at that level, on both grouping surfaces (the testruns
list and the widget batch's buckets). A missing value and a stored empty value SHALL be
ONE group. The group's value on the wire SHALL be the reserved key, the empty string, on
the existing fields (`Group` values, bucket `parts`); no sentinel string, no new field, no
migration. The group SHALL sort after every valued group among its level's siblings,
however many testruns it holds. The counting law for valued runs SHALL be unchanged, and
every grouping's group counts SHALL sum to the filtered set's total. A builtin column
level (`verdict`, `lifecycle`, `external_ref`, …) SHALL NOT gain the group through this
requirement; where a column value is empty the existing empty group keeps its runs and
gains only the same presentation law (last). The label level's no value group SHALL hold
the runs whose latest results carry no value of the kind.

#### Scenario: The demo's platform grouping reconciles

- **WHEN** the demo project (43 testruns, 31 without `PLATFORM`) is grouped by
  `PLATFORM`
- **THEN** the answer carries the valued groups (12 testruns) and one "no value" group
  carrying 31, and the groups' testrun counts sum to 43

#### Scenario: A missing and an empty value are one group

- **WHEN** one testrun carries `PLATFORM=''` and another carries no `PLATFORM`, grouped
  by `PLATFORM`
- **THEN** exactly one "no value" group answers, carrying both testruns

#### Scenario: A stored value never merges into the no value group

- **WHEN** a testrun carries `PLATFORM=linux`, grouped by `PLATFORM`
- **THEN** the `linux` group answers apart from the "no value" group

#### Scenario: The no value group sorts last

- **WHEN** a grouping answers where the no value group holds more testruns than some
  valued group
- **THEN** the "no value" group is still the last group at its level

#### Scenario: Column levels never gain the group

- **WHEN** the set is grouped by `verdict` or by `lifecycle`
- **THEN** no "no value" group answers (every testrun carries both), and the counts sum
  to the filtered set's total

#### Scenario: The widget buckets carry the same group

- **WHEN** a runs counts-bar widget asks the same `groupBy` through the widget batch
- **THEN** the buckets equal the list's groups in number and counts, the "no value"
  bucket included
