# web-ui-shell Specification (delta)

## ADDED Requirements

### Requirement: A label leaf expands to its rows

On the Test runs list, the leaf fetch of an expanded label leaf SHALL send the label
predicate the grammar answers (`label.<kind>==value`; the no-value leaf the empty
literal) and SHALL show exactly the leaf's runs: a valued leaf one row per matching
testrun, a run carrying several values of the kind appearing once in each leaf it
belongs to; the no-value leaf exactly the runs its group holds. The leaf's header count
SHALL reconcile with the rows a viewer reaches by expanding and paging (the grouped
list tells whole truths). Beside an active filter, the label predicate SHALL compose
ANDed with the active filter and with the ancestor levels' predicates, the active
filter's top-level OR chains kept intact. No product code change is implied: the leaf
fetch already emits the form; this requirement pins the reconciliation the resolution
fix delivers.

#### Scenario: The valued leaf reconciles

- **WHEN** the list is grouped by `label.env` and the `linux` leaf (header: 3 test
  runs) is expanded, one of the runs carrying `linux` on several latest results
- **THEN** the leaf shows exactly those 3 test runs, the several-value run once

#### Scenario: The no-value leaf reconciles

- **WHEN** the no-value leaf of the `label.env` grouping (header: the runs carrying no
  `env` value) is expanded
- **THEN** the rows are exactly that group's runs and the walk reaches the header's
  count, no empty list under a true count

#### Scenario: The composed walk

- **WHEN** an active filter `verdict==failed` is set and a label leaf at a second
  level is expanded
- **THEN** the fetch ANDs the active filter, the ancestor level's predicate and the
  label predicate, and shows exactly the runs all three hold
