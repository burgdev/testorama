# Design — add-dashboards

Backend slice 1 landed here (entity + CRUD + templates + the widget-data
aggregate family + visibility). The web slice (grid builder + runtime)
is a queued lane.

## Decisions

### The document model is Grafana-shaped, not a relational widget table (D1)

One JSON `doc` column per dashboard row — `{version, name, widgets:[{id,
type, title, gridPos, query, option?}]}` — proven by Grafana/Superset
research. Widgets are never rows: they render or they don't, they have
no lifecycle of their own, and the UI's drag/drop serializes the whole
grid in one write. Doc version is `1`; other versions are refused at
save (alpha honesty, the settings-planes export rule). Bounds: ≤24
widgets, ≤16 KB raw ECharts `option` override per widget, ≤256 KB doc —
big enough for a dense grid, small enough that rows stay trivial.

### Scoping reuses the saved-filters pattern, minus the group lane (D2)

`scope` is `project | personal` only (the user ask had nothing between
"maintainers' shared board" and "my own"). The rules are the saved-filter
rules verbatim: project = maintainer-curated (`project-settings:write`,
the `DashboardViewer.SharedWrite` marker), personal = the owner's own;
reads of a foreign personal row are honest 404s. Re-scoping is a
management act — and because a maintainer cannot even READ another
user's personal row (same as personal saved filters), the only re-scope
path is an owner who is also a maintainer; that is coherent, not a gap.
Auth scopes: a dedicated `dashboards:read` / `dashboards:write` resource
(read:* covers reads for viewers; `dashboards:write` rides the editor
bundles next to `filters:write` — personal dashboards for everyone who
can save a filter).

### ONE widget-data surface, batched (D3)

`POST /api/v1/projects/{p}/dashboards/data {queries:[…]}` (≤16) is the
only data plane — the proposal's "consolidate so widgets have ONE query
surface". The batch takes the widget's type + guided query directly (no
dashboard id: a template view or an unsaved draft queries the same way a
stored widget does). Results align on `ref`; a bad query answers its own
400-class error inside its result slot and never fails its neighbors.
Visibility failures are the exception — they fail the WHOLE request
fail-closed (500), the same refusal the list seam makes: a partially
unbounded dashboard is worse than no dashboard.

### Every aggregate composes through the D5 seam (D4)

Run-sourced widgets build their WHERE with `filterAST` — the exact
composition point the testRun list uses: widget RSQL parsed, ANDed with
the caller's standing-filter AST, compiled once. The results-source
(label-kind counts) gates through `testrun_id IN (SELECT l.id FROM
testruns l WHERE <same WHERE>)` — the boundary grammar is testRun RSQL,
so it compiles inside the subquery. metric-line rides the metrics
service's own run gate, with its `StandingFilter` resolver wired through
THIS service's seam (`RunBoundary`) so the batch shares one resolution
shape. A widget filter can never widen the boundary (AND composition,
pinned by test).

### Sources map the populations, not the chart types (D5)

`query.source` ∈ `runs | results | metric`: runs (RSQL + window over
testRuns), results (latest results of the visible runs, grouped by a
label kind from the project's registry — the same registry the tree
offers; hidden and draft kinds are not chartable), metric (the
metric-history series surface). Chart TYPES then constrain sources:
trend/pie/quality/kpi are runs-only, counts-bar takes runs|results,
metric-line is metric-only. Save-time validation enforces the mapping;
data-time re-validates (a hand-written batch meets the same rules).

### kpi resolves over the latest VISIBLE run (D6)

A number tile answers "what is the state NOW": `pass_rate` (ratio 0–1,
the default), `new_fails`, `known_fails`, `flaky`, `total`, `passed`,
`failed` — computed over the newest run inside the composed filter +
boundary (empty window → zero-value tile, unit stated, never an error).

### Templates are code constants, never rows (D7)

Three shipped defaults (Last test runs / Trends / Quality) served
read-only from `internal/query` constants; "save as" is an ordinary
personal-scope create with the template's doc. A template is validated
by test with the same validator as saved docs — the registry of
starting points can never drift invalid.

### Events + audit follow the requirements discipline (D8)

Mutations write `dashboard.created|updated|deleted` outbox rows inside
the mutation transaction (broadcast on the project topic, zero extra
wiring) and audit rows from the handlers (`dashboard.create|update|
delete`). Event types are defined in `internal/query/dashboards.go`, not
a shared registry file — the add-requirements-traceability precedent.

## What slice 1 does NOT include

The web builder (vue-grid-layout grid, ECharts rendering, the top-menu
selection, save-as flow) is the web lane. The API surface above is
complete for it: menu list, CRUD, templates, batched data.
