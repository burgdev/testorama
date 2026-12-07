# api-query Specification (delta)

## ADDED Requirements

### Requirement: Label kinds are filter-addressable on testruns

The testruns filter SHALL resolve a `label.<kind>` field whose kind is a chartable
registry label kind (non-hidden, non-draft, the grouping engine's eligibility) through
the labels store, with the membership the grouping speaks: the runs whose latest,
non-hidden results carry a value of the kind. `==` and `=in=` SHALL answer the runs
carrying any of the values; `!=` and `=out=` SHALL answer the complement, so a run
carrying no value of the kind honestly matches "not x"; several values of the kind on
one run's latest results SHALL answer that run once. The empty literal (`==''`) SHALL
be the no-value spelling: it SHALL answer exactly the runs the level's no value group
holds (the runs carrying no value of the kind, a stored empty value included). A
`label.<kind>` key that is not a chartable registry kind (absent, dotted, hidden,
draft) SHALL keep the run-property path byte-for-byte, in the same registry-first
precedence the grouping speaks, so a filter and its grouping over the same key always
read the same store. Ordering by a label field and `label.<kind>=isnull=` SHALL refuse
loudly (400), never the every-run answer the property path returned. The answer SHALL
be the same on SQLite and Postgres (portable SQL).

#### Scenario: The valued compare answers the labels store

- **WHEN** one testrun carries `env=linux` on its three latest results, another carries
  `env=linux` only on a superseded result, and a third carries `env=mac`
- **THEN** `label.env==linux` answers the first testrun once and not the other two,
  and the grouping by `label.env` seats the same runs under the same values

#### Scenario: The empty compare is the no-value spelling

- **WHEN** the filtered set holds a run carrying `env=linux`, a run carrying no `env`
  value at all, and a run whose latest results carry a stored empty `env` value
- **THEN** `label.env==''` answers the last two and not the first, exactly the
  membership of the level's no value group, so the leaf fetch reconciles with its
  header count

#### Scenario: Negation is the complement and predicates compose

- **WHEN** the set of the scenario above is filtered with `label.env!=linux` and
  separately with `verdict==failed;label.env==linux`
- **THEN** the negation answers the no-value runs and the `mac` carrier, and the
  composition ANDs the label predicate with the verdict predicate

#### Scenario: The registry first, the property path otherwise

- **WHEN** a project has a chartable registry kind `env` and, beside it, a confirmed
  run property literally named `label.env`; another project has no `env` kind but a
  dotted run property named `label.ghost`, and a third registry kind is hidden
- **THEN** the first project's filter and grouping both answer the labels store for
  `label.env`, while `label.ghost` and the hidden kind's key filter as the run
  properties they are

#### Scenario: The refusals

- **WHEN** the list is asked `order=label.env:asc` or the filter
  `label.env=isnull=true`
- **THEN** both answer 400 with the refusal named, and no spelling answers every run
