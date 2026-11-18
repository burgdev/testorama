# dashboards Specification

## MODIFIED Requirements

### Requirement: The board grouping re-points every groupable widget

The dashboard filter bar SHALL carry the grouping dimension picker
(the same TorGroupByPicker the test runs list carries) writing
`?group_by=`; the picked dimension SHALL re-point EVERY runs-source
widget that can re-bucket:

- counts-bar (runs): `query.groupBy` re-pointed (existing law).
- verdict-trend / quality-stack: when the composed query carries the
  board dimension, the widget-data answer SHALL be one point per
  GROUP — the group's runs' counters summed, the point's label the
  group value — rendered by the same chart builders (the time axis
  becomes the group axis).
- verdict-pie (runs): grouped mode answers run counts per group value.
- kpi: scalars never re-bucket.
- results-source counts-bars and metric widgets keep their authored
  grouping (a run dimension does not apply; metric widgets speak
  dims).

Every widget that follows the board dimension SHALL carry a
`grouped by <dim>` mark in its header; the mark vocabulary joins the
existing `Ignores …` marks. The `label.<kind>` dimension SHALL be
groupable on runs surfaces through the labels join (a run joins the
group of each label value its latest results carry) — never a silent
empty.

#### Scenario: A trend board visibly re-buckets

- **WHEN** the viewer picks "platform" on a board whose widgets are a
  verdict-trend and a quality-stack
- **THEN** both widgets re-fetch with the composed groupBy and render
  one stacked bar per platform value, each carrying the "grouped by
  platform" mark

#### Scenario: A label dimension groups runs

- **WHEN** the board dimension is `label.env` and the project's
  results carry env labels
- **THEN** the grouped widgets answer one group per env value (runs
  whose latest results carry that value), not an empty answer

#### Scenario: A kpi board honestly ignores grouping

- **WHEN** the board dimension is picked on a board of kpi widgets
- **THEN** the kpis keep their own numbers and no "grouped by" mark
  appears on them
