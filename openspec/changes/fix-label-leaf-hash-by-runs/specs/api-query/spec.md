# api-query Specification (delta)

## MODIFIED Requirements

### Requirement: Label kinds are filter-addressable on testruns

On a real project, the testruns filter SHALL resolve a `label.<kind>` field whose kind is
a chartable registry label kind (non-hidden, non-draft, the grouping engine's eligibility)
through the labels store, with the membership the grouping speaks: the runs whose latest,
non-hidden results carry a value of the kind. `==` and `=in=` SHALL answer the runs
carrying any of the values; `!=` and `=out=` SHALL answer the complement, so a run
carrying no value of the kind honestly matches "not x"; several values of the kind on
one run's latest results SHALL answer that run once. A run carrying the kind only on a
superseded or a hidden result SHALL NOT answer the value. The empty literal (`==''`) SHALL
be the no-value spelling: it SHALL answer exactly the runs the level's no value group
holds (the runs carrying no value of the kind, a stored empty value included). Inside an
`=in=` or `=out=` list the empty literal SHALL carry the same meaning: each value's probe
ORed with the no-value union, `=out=` negating the whole. A `label.<kind>` key that is
not a chartable registry kind (absent, dotted, hidden, draft) SHALL keep the run-property
path byte-for-byte, in the same registry-first precedence the grouping speaks, so a
filter and its grouping over the same key read the same store on a real project. On a
virtual project this requirement SHALL NOT promise that reconciliation: the registry
read is the virtual project's own (a kind confirmed in a member alone stays the property
path) and the grouping's label level reads an empty store, while the filter answers the
members' values for a kind the virtual project's registry charts. A quoted field
(`'label.<kind>'`) SHALL resolve as the same field: a registry kind outside the filter's
field-name grammar (a hyphen) is addressable quoted and refused bare, as the grammar
rules every field. The ordering operators and `~=` on a label field, and
`label.<kind>=isnull=`, SHALL refuse loudly (400), never the every-run answer the
property path returned; ordering by a label field (`order=label.<kind>:asc`) SHALL answer
400 as it does today (the static resolver's property refusal). A saved filter's text,
once applied, SHALL be read through the same per-request resolution: its label conditions
SHALL answer as this requirement rules, and a saved refused spelling (`=isnull=`, an
ordering operator, `~=` on a label field) SHALL answer 400 on read, where `=isnull=`
answered every testrun before; the saved-filter validation (`ValidateFilter`, static and
project-less) keeps accepting the spelling at save time in this change. The answer SHALL
be the same on SQLite and Postgres (portable SQL).

The label probe SHALL be evaluated once per statement on each engine. Its subquery SHALL name
each run once (`SELECT DISTINCT tr.testrun_id`), so the planner sizes its set by runs and not by
results and the once-proof SHALL hold past the planner's hash estimate: on Postgres every probe
SHALL stay a hashed SubPlan while the labelled runs in scope fit `hash_mem`; a set sized by
results crossed that budget at about 150k labelled results and turned every probe into a SubPlan
rescanned for every run of the list (its count: runs x results).

#### Scenario: The valued compare answers the labels store

- **WHEN** five testruns are filtered by `label.env`: one carries `env=linux` on its
  three latest results, one carries `env=linux` only on a superseded result, one carries
  `env=linux` only on a hidden latest result, one carries `env=mac`, and one carries
  both `linux` and `mac` on its latest results
- **THEN** `label.env==linux` answers the first and the fifth once each and not the
  second, third or fourth, `label.env==mac` answers the fourth and the fifth, and the
  grouping by `label.env` seats the same runs under the same values

#### Scenario: The empty compare is the no-value spelling

- **WHEN** the same set also holds a testrun carrying no `env` value at all, one whose
  latest results carry a stored empty `env` value alone, and one carrying a stored empty
  `env` beside `env=linux` on its latest results
- **THEN** `label.env==''` answers the superseded-only carrier, the hidden-only carrier,
  the valueless testrun, the stored-empty carrier and the mixed carrier (five), and not
  the three-latest-results `linux` carrier, the `mac` carrier or the two-value carrier of
  the first scenario: exactly the membership of the level's no value group, which seats
  the mixed carrier there and under `linux` alike, so the leaf fetch reconciles with its
  header count

#### Scenario: Negation is the complement, lists OR, and predicates compose

- **WHEN** the set of the scenarios above is filtered with `label.env!=linux`, with
  `label.env=in=(mac,'')`, with `label.env=out=(mac,'')`, and separately with
  `verdict==failed;label.env==linux`
- **THEN** the negation answers the superseded-only, hidden-only, `mac`, valueless and
  stored-empty testruns and none of the three `linux` carriers (the mixed carrier among
  them: it carries `linux`), `=in=` answers every testrun but the three-latest-results
  `linux` carrier (the first of the first scenario), `=out=` answers that carrier alone,
  and the composition ANDs the label predicate with the verdict predicate

#### Scenario: The registry first, the property path otherwise

- **WHEN** a project has a chartable registry kind `env` and, beside it, a confirmed run
  property literally named `label.env` carrying a value no label carries; a hidden and a
  draft registry kind of that project carry label values on a testrun's latest results,
  and a run property is stored under the hidden kind's key on another testrun; and
  another project has no `env` kind but a dotted run property named `label.ghost`
- **THEN** the first project's filter and grouping both answer the labels store for
  `label.env` (the property's own value answers nothing), the hidden and draft kinds'
  keys answer only the run property stored under the hidden key (their label values
  answer nothing), and `label.ghost` answers the run property it is

#### Scenario: A kind outside the field-name grammar is addressable quoted

- **WHEN** a project's registry charts a kind `build-number` and a testrun carries
  `build-number=canary` on its latest results
- **THEN** the filter `'label.build-number'==canary` answers that testrun through the
  labels store, and the bare spelling `label.build-number==canary` is a parser 400, as
  the grammar rules every field

#### Scenario: The refusals

- **WHEN** the list is asked the filter `label.env=isnull=true`, `label.env=gt=a` or
  `label.env~=a`, or the order `label.env:asc`
- **THEN** each answers 400 with the field named, and no spelling answers every testrun

#### Scenario: A saved filter's read is ruled, never silent

- **WHEN** a filter saved before this change carries `label.env=isnull=true` (then
  answering every testrun) and another carries `label.env==linux`, each is applied to the
  list, and the first is submitted again to the saved-filter validation
- **THEN** the first answers 400 with the refusal named on read while the validation
  accepts it unchanged (static and project-less), and the second answers the labels store

#### Scenario: The probe is sized by runs, not by results

- **WHEN** a project on Postgres carries many more labelled results than runs (about 5,000
  latest results carrying `env` over a handful of testruns) and its testruns list is filtered by
  `label.env==linux`, `label.env==''`, `label.env!=linux`, `label.env=in=(linux,'')` or
  `label.env=out=(linux,'')` with the planner's hash budget held small (`work_mem` of `64kB`)
- **THEN** every label probe is still evaluated once per statement (the plan shows a hashed
  SubPlan over the runs and never a plain SubPlan over the results, never a semi join), the
  answers are the ones the scenarios above rule, and the results and history filters answer
  the same membership; a subquery naming a run once per result instead shows the plain SubPlan
  and fails this scenario
