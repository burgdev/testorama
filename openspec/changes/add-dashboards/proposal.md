# Custom dashboards: JSON dashboards, widget grid, builder + defaults

## Why

User ask 2026-11: multiple selectable dashboards (menu on TOP), project
dashboards by maintainers + personal for everyone, ECharts-JSON based,
filters/grouping, a chart-builder helper (advanced = raw JSON), default
templates ("last test runs pass/fail"), multi-plot grid with drag/drop
+ mouse resize, all saved as JSON. Research: the model is proven —
Grafana's dashboard JSON (panels w/ gridPos {x,y,w,h} + query targets),
Superset (react-grid-layout + json_metadata), Allure TestOps (dashboards
from templates/scratch, AQL widgets per project, no default shipped);
ECharts-specific builders exist (datav-vue MIT, Datastripes zero-backend
JSON widgets incl. a Vue entry). We borrow the MODEL, not a dependency.

## What changes

### Entities (DB + API first — the standing pattern)

- `dashboard`: project, scope (`project`|`personal`), owner, name,
  order, one JSON doc = `{ version, name, widgets: [...] }`.
- `widget` = `{ id, type, title, gridPos {x,y,w,h},
  query: { source, filters (RSQL), groupBy, window },
  option?: JSON — raw ECharts override (advanced) }`.
- Scoping follows the saved-filters pattern: project dashboards =
  maintainer edits; personal = everyone creates/edits their own.
  Standing filters (add-user-management) apply to widget queries
  automatically — a bounded user's dashboard never leaks data.

### Widget types (slice 1 — registered, guided config; ECharts native)

- `verdict-trend` (stacked pass/fail/broken/skipped over runs — status
  stacking is NATIVE ECharts, no custom series; "custom pass/fail stuff"
  is our data mapping, not an ECharts extension), `counts-bar` (any
  group-by incl. label kinds), `verdict-pie` (latest run), `metric-line`
  (reuses the metric-history query surface), `quality-stack`
  (known/new/flaky per run), `kpi` (number tile: pass rate, new fails).
- Every widget's guided config = source + filter (the v2 builder's
  semantics) + group-by + window; the JSON tab accepts a raw ECharts
  option override merged over the generated one.

### Builder + runtime (web lane slice)

- Grid: vue-grid-layout (Vue 3 port, serializable layouts, DnD +
  resize — the exact substrate Superset uses); 12-col grid, snap,
  bounds; layout serialized into the dashboard JSON.
- Top menu: project dashboards + personal, plus DEFAULTS shipped as
  one-click templates: "Last test runs" (pass/fail), "Trends",
  "Quality" (known/new/flaky). Selectable without saving (view a
  template), "save as" creates a personal copy.
- Runtime: read-only render for viewers; edit mode for owners/
  maintainers; live data via the existing SSE where applicable.

### Backend (small)

- Dashboard CRUD API (scoped) + a `widget-data` aggregate endpoint
  family (verdict counts over time, counts by group, metric series —
  some exist via metrics/summary endpoints; consolidate here so widgets
  have ONE query surface).

## Impact

- Zones: query/server (aggregate endpoint + dashboard CRUD — migration),
  web (the big slice: grid builder + runtime). Queued behind
  add-project-properties / add-user-management (scoping + standing
  filters integrate there); ECharts already treeshaken in the bundle.
