# metric-history Specification

## Purpose
TBD - created by archiving change add-metric-history. Update Purpose after archive.
## Requirements

### Requirement: Metric extraction from attachments
Metric attachments in the three supported carrier formats SHALL be extracted at ingest
into typed metric rows at result grain, behind a per-project toggle that is off by
default, with detection that never relies on ambiguous content sniffing.

#### Scenario: Long CSV auto-detected
- **WHEN** a test attaches a CSV whose first two header cells are exactly `metric,value`
- **THEN** each row becomes a typed metric row (number/state/categorical) with unit,
  optional t (anchored to result execution time) and allowlisted dim columns, attached
  to the producing result/case/test run

#### Scenario: Wide CSV by declared MIME marker
- **WHEN** a test attaches a CSV declared `text/csv+metrics` whose first column is `t`
  with one value column per metric
- **THEN** each column fans out to series rows for that metric; a structurally identical
  CSV without the declared marker is never extracted

#### Scenario: Viewer sees plain types
- **WHEN** an attachment declared `text/csv+metrics` is served to the embedded viewer or
  downloaded via the raw endpoint
- **THEN** the content type presented is `text/csv` (suffix dropped) and rendering is
  identical to any other CSV attachment

#### Scenario: Quarantine on unit drift
- **WHEN** a metric that has always been reported in `ms` arrives reported in `s`
- **THEN** the rows are stored but flagged (quarantine), never silently merged into the
  existing series, and the metric registry surfaces the conflict


### Requirement: Series identity with dimension model
A metric series SHALL be identified by case x metric name x identity-dims sourced from
an explicit per-project dim allowlist that defaults to empty, where each allowlisted
dimension is classed identity (partitions series) or breakdown (annotates points), and
test parameters already folded into case identity SHALL NOT be double-counted as dims.

#### Scenario: Allowlist gates test run properties
- **WHEN** test run properties include high-cardinality keys (build.order, external_ref)
  and the allowlist is empty
- **THEN** no property becomes a series dim; series stay case-grained

#### Scenario: Breakdown dims annotate, not fragment
- **WHEN** app_version is allowlisted as breakdown and a new release runs
- **THEN** the series continues with version annotating points (color-by/filter), not a
  new one-point series per release


### Requirement: Forever retention with rebuild safety
Scalar metrics and per-run series summaries (min/max/mean/p95/count) SHALL be retained
forever as a case_aggregates sibling, raw dense points SHALL prune with their attachment
blob, and the metrics table SHALL be registered in the rebuild-exclusion and
state-snapshot sets so a rebuild preserves metric history beyond attachment retention.

#### Scenario: History outlives attachments
- **WHEN** an attachment with dense points prunes at 30d and the platform is later
  rebuilt from raw + snapshot
- **THEN** every scalar and per-run summary remains queryable and the case trend is
  unchanged


### Requirement: Query API and chart preferences
The API SHALL expose a metric registry (names, types, units, quarantine flags) and
filtered series queries (time window, dims, breakdown), and each metric SHALL carry an
ECharts option JSON chart preference that is auto-proposed by value type and
user-overridable with defaults when unset, restricted to the JSON-safe subset.

#### Scenario: Default chart by type
- **WHEN** a metric of type state has no user chart preference
- **THEN** the API returns an auto-proposed timeline-lane ECharts option; a user
  override is returned once set and falls back to the default if invalid

#### Scenario: Grouping by point context
- **WHEN** a user chart preference sets query.group_by to env.serial_number (a test run
  property from environment.properties) on a numeric metric
- **THEN** the series query returns one bucket per serial via joins over the result's
  test run properties, and the rendered chart (e.g. histogram) groups per serial without
  any denormalized storage


### Requirement: Viewer integration without forking
The embedded Allure viewer SHALL remain byte-identical (golden fetch-contract guarded)
while metric attachments in the viewer surface a same-origin mini-plot iframe and an
open-series deep link via a shell augmentation script riding the existing nonce
injection, and the plot SHALL render from the metrics table so it survives attachment
pruning.

#### Scenario: Pruned attachment still plots
- **WHEN** a test run's metric attachment has been pruned by retention and its viewer is
  opened
- **THEN** the attachment shows the standard missed placeholder while the injected
  series link and iframe still render the full history from the metrics table
