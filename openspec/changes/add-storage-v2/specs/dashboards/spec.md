# dashboards spec delta: group-by-value under the labels dictionary (add-storage-v2)

## MODIFIED Requirements

### Requirement: Label-value widget queries are project-scoped seeks

The group-by-label-value widget query SHALL resolve the label
dictionary under (project_id, groupBy kind) first and reach results
through the integer pair index — an unscoped label-name seek that
visits same-named labels of OTHER projects is a defect.

#### Scenario: cross-project isolation

- **WHEN** two projects carry the same label name with different
  values and a dashboard groups by that label in one project
- **THEN** only that project's values appear, with counts over that
  project's results only

#### Scenario: plan shape

- **WHEN** EXPLAIN QUERY PLAN runs the widget query on SQLite
- **THEN** no label-side SCAN appears and no name=? seek without a
  project-bound index prefix appears
