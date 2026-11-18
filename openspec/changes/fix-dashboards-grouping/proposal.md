# Fix dashboards grouping + grouping favorites/templates + picker hiding

## Why (the owner, 2026-11-18/19, verbatim)

1. "Improve dashboards, grouping does not really work."
2. "In general add grouping favorites and template. In properties
   setting make label hide for filters and grouping. Same for envs and
   executor."

## The reproduced break (named)

Picked on the live demo (Trends board): `Group by lifecycle` → the
control turns green, Reset appears, the widget batch re-fires — and
BOTH widgets render byte-identically. Root causes:

- **B1 (nothing follows)**: the board grouping re-points ONLY
  runs-source `counts-bar` widgets (composeWidgetQuery's guard
  `type === 'counts-bar' && source === 'runs'`). Every shipped demo
  board is verdict-trend / quality-stack / kpi / verdict-pie — not one
  counts-bar — so the control does nothing visible on them, and no
  mark explains why ("grouping does not really work").
- **B2 (label dims silently group to nothing)**: the grouping picker
  offers the Label group (`label.<kind>`) on runs surfaces, but
  `label.*` keys never land in `testrun_properties` (labels live in
  the results/labels tables); the runs list group_by AND the counts-bar
  runs path treat `label.env` as a plain property key → zero groups,
  silently (verified: `GET /testruns?group_by=label.env` → `null`
  data; the dashboards batch returns `buckets: []`).
- **B3 (no feedback)**: when a board grouping is active but a widget
  does not follow, the widget carries NO mark — the authored grouping
  silently steps aside (or the widget silently ignores the board).

## What Changes

1. **THE DASHBOARD GROUPING ACTUALLY GROUPS** — every runs-source
   widget that can re-bucket follows the board dimension:
   - `counts-bar` (existing) — groupBy re-pointed, unchanged.
   - `verdict-trend` / `quality-stack` — NEW grouped mode: when the
     composed query carries a groupBy, the server returns one point
     per GROUP (counters summed over the group's runs, label = group
     value); the same chart builders render it. The time axis becomes
     the group axis — honest, visible, and the natural "verdicts by
     platform" board.
   - `verdict-pie` — grouped mode: run counts per group value (the
     pie of the same buckets a counts-bar would show).
   - `kpi` — scalars never re-bucket; keeps its own numbers.
   - results-source and metrics widgets keep their authored grouping
     (a run dimension does not apply; metric widgets speak dims).
   - **B2 fix**: `label.<kind>` group keys on runs surfaces resolve
     through the labels join (`label_values`/`result_labels`, latest
     results only, mirroring the metrics path) — in the runs list
     group_by AND the widget paths. A label dim now groups runs by
     the label values their results carry.
   - **B3 fix**: every re-pointed widget carries `grouped by <dim>`;
     the filter bar's picker trigger stays the shareable ?group_by=
     state it already is.
2. **GROUPING FAVORITES + TEMPLATES** — the TorFilter saved-filters
   precedent applied to the dimension picker:
   - A new `grouping_presets` store (portable SQL migration, sqlc
     rules): {name, context, groupBy (comma keys), scope personal |
     project, favorite, position}. Personal rows are the viewer's;
     project rows are maintainer-published templates.
   - The TorGroupByPicker popover gains a gallery section above the
     field list: FAVORITES (the viewer's starred presets, one click →
     applies, writes the URL state — deep-linkable exactly like the
     filter favorites) and TEMPLATES (project presets + a small
     built-in gallery derived from the project's live registries —
     "by verdict", "by environment" (the first env.* field), "by
     platform + branch" when both exist, ...). The current grouping
     is starrable from the popover (name it once, one click forever).
   - Same surface on the test runs list picker (context testruns) and
     the dashboard bar picker (context dashboard).
3. **PICKER HIDING FOR PROPERTIES** — "in properties setting make
   label hide for filters and grouping. Same for envs and executor":
   - `property_keys.hidden` (migration): a per-property hide flag,
     preserved across inference scans, managed in the Labels-and-
     properties settings (PropertyTypeRegistry rows — env.*, build.*,
     executor.*, and every other run property key), with the same
     hide/show control added to the label value-types table there
     (the label-kind `hidden` flag already exists server-side; the
     properties settings table stops hiding hidden kinds and manages
     the flag instead).
   - Hidden property keys vanish from the FILTER pickers (registry
     fields in TorFilter/TorFilterPicker, the suggest key feed) and
     the GROUPING pickers (groupDims) — picker visibility only: the
     data stays, queries still compile, saved URLs referencing hidden
     keys still filter and group (graceful, never an error).

## Impact

- web/src: dashboardFilters (compose), dashboardCharts (grouped trend
  + pie builders), TorGroupByPicker (gallery + star), DashboardFilterBar,
  DashboardRuntime (marks), filterContexts (hidden filtering),
  PropertyTypeRegistry (hide controls), TestRunsView (label-dim
  grouping surfaces).
- internal/query: group-key resolution (label.* join) shared by the
  runs list + widget paths, widgetTrend/widgetLatestRun grouped modes,
  property_keys hidden feed + visibility PUT, grouping_presets store.
- internal/server: routes (presets CRUD, property visibility).
- internal/db/migrations: 00047 (property_keys.hidden +
  grouping_presets).
- specs: dashboards (grouping requirement), specs/filtering (hiding),
  new spec section for grouping presets.
