# dashboards Specification

## Purpose
TBD - created by archiving change add-dashboards. Update Purpose after archive.
## Requirements
### Requirement: Dashboards as scoped JSON documents
A dashboard SHALL be one stored document — `{version, name, widgets}` —
where each widget carries a registered `type`, a `title`, a `gridPos`
rectangle on a 12-column grid, a guided `query` (source, RSQL filters,
groupBy, metric, dims, window) and an optional raw ECharts `option`
override. Saves SHALL validate the whole document (version, registry
membership, grid sanity, RSQL parseability at save time, source/type
mapping, kpi vocabulary, size caps) and refuse invalid documents with a
400 — a stored document SHALL always round-trip valid.

#### Scenario: Invalid document refused at save
- **WHEN** a create or update submits a document with an unknown widget type, a grid cell past the 12-column edge, a duplicate widget id, or an unparsable `filters` RSQL
- **THEN** the write answers 400 naming the first broken piece and nothing is stored

#### Scenario: Normalization at save
- **WHEN** a widget omits `query.source` or a kpi widget omits `query.metric`
- **THEN** the stored document carries the defaults for its type (source; `pass_rate`) with free-text fields trimmed

### Requirement: Project|personal scoping on the saved-filter pattern
Dashboards SHALL carry scope `project` or `personal`. Project dashboards
SHALL be readable by every project member and writable (create, edit,
delete, re-scope) by maintainers only; personal dashboards SHALL be
created and edited by their owner alone, and a personal dashboard of
another user SHALL answer 404 (never a leak). Re-scoping SHALL require
the maintainer marker. Mutations SHALL be audited and SHALL write
`dashboard.*` outbox events in the mutation transaction (broadcast on
the project topic).

#### Scenario: Editor saves personal, not project
- **WHEN** an editor creates a personal dashboard and a project dashboard
- **THEN** the personal create succeeds and the project create answers 403 with the maintainer guidance

#### Scenario: Foreign personal dashboard is invisible
- **WHEN** any user reads or lists dashboards and another user's personal dashboard exists
- **THEN** that row appears in neither the list nor a direct read (404), for maintainers and admins-by-role too

### Requirement: Default templates served read-only
Three default templates — Last test runs, Trends, Quality — SHALL ship
as code constants and be served read-only; templates SHALL never be
stored rows, and creating from one SHALL be an ordinary create with the
template's document (the owner's personal copy).

#### Scenario: Templates are always available and never rows
- **WHEN** the templates endpoint is read on any project
- **THEN** the three shipped templates answer with valid documents and the dashboard list stays unchanged

### Requirement: One batched widget-data surface
Every widget type's data SHALL come through one endpoint — a batched
`POST /projects/{p}/dashboards/data` with at most 16 queries, each
answered in order, aligned on the caller's `ref`. A query that is
individually bad (unknown type, unknown or unusable label kind, bad
window) SHALL answer its own 400-class error in its result slot without
failing the batch. The aggregate family SHALL cover verdict-trend
(stacked status counts per run), counts-bar (run counts by a registry
key, or latest-result counts by a label kind), verdict-pie (the latest
run's status mix), metric-line (the metric-history series surface),
quality-stack (known/new/flaky per run) and kpi (one vocabulary metric
over the latest run).

#### Scenario: Mixed batch isolates failures
- **WHEN** a batch contains one query with an unknown widget type and one valid kpi query
- **THEN** the response carries both results: the bad one with its error, the good one with its data

#### Scenario: Unknown label kind is a per-query error
- **WHEN** a counts-bar query groups results by a kind missing from the project's label registry (or hidden, or draft)
- **THEN** that query answers a 400-class group-by error and the batch's other queries still answer

### Requirement: Standing filters apply to every widget query
Every widget-data query SHALL compose the widget's RSQL filter with the
caller's standing-filter boundary through the same composition point
the testRun list uses, before compilation. A bounded viewer's widget
data SHALL never include runs the boundary excludes — trends drop them,
latest-run widgets resolve the newest visible run, and result/label
aggregates count only visible runs' results. A widget filter SHALL NOT
be able to widen the boundary. A boundary that cannot be resolved SHALL
fail the whole batch closed (500), never render unbounded widgets; the
metric-line widget SHALL ride the metrics surface's own run gate wired
through the same seam.

#### Scenario: Bounded viewer's charts exclude invisible runs
- **WHEN** a user bounded to `label.platform == im910` queries a verdict-trend, a kpi, and a counts-bar over platforms
- **THEN** the trend lists only im910 runs, the kpi resolves the newest im910 run, and the buckets contain no other platform

#### Scenario: Widget filter cannot widen the boundary
- **WHEN** the same bounded user's widget carries `filters: label.platform != im910`
- **THEN** the composed query matches nothing — the boundary ANDs on top of the widget filter

#### Scenario: Broken boundary fails closed
- **WHEN** the stored standing predicate no longer parses or the auth store cannot resolve the boundary
- **THEN** the whole widget-data batch refuses with a 500 visibility error and no partial, unbounded results

