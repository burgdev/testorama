# Settings overhaul: three planes (global / project / user), export/import, unified project properties

## Why

Settings exist fragmented today: server admin settings (`/api/v1/config/vars`
template vars — SERVER-global, not per-project), per-project metrics +
requirements extraction config (the settings plane born with 00014), user
theme prefs (client-side), saved filters (query plane). User decision
2026-11: improve settings in general — global, per-project, and user
planes — with export/import in the UI; unify project properties (label
registry, filter groups, vars) on one surface (DB + API first, GUI after
— the standing pattern).

## What changes

### Planes + resolution

- `global` (admin): what exists today (server settings) + template vars.
- `project`: requirements extraction, metrics settings, label-kind
  registry, filter groups, project vars (NEW — see below).
- `user`: per-user prefs stored server-side (default project, theme,
  density, table columns) — currently client localStorage only.
- Resolution order for overlapping keys: user > project > global (the
  AI-credential pattern). Every effective-settings read states its
  source (the config exporter precedent).

### Variables: move to project-scope with global fallback

- Template vars become per-project with global fallback (project > global);
  migration copies existing global vars; the link-template engine resolves
  through the same order. UI CRUD (the long-pending link-templates 2.1)
  lands with the Settings page slice.

### Label-kind registry (per project)

- Each kind: display name, order, usage toggles — tree grouping option /
  metadata display / filter facet / hidden. Defaults preseeded
  (suite/feature/story/epic/package…); unknown kinds auto-discovered at
  ingest as draft entries (visible to admins, hidden by default from
  facets until confirmed — noise control).

### Filter groups (saved filters)

- SavedFilter gains `group` + `group_order`; suggestions group by it;
  groups editable on the fly in the builder (session-local by default —
  the builder proposal) and persistable via the settings surface.

### Export / import (UI)

- Per plane: Settings page "Export" = one JSON doc (schema-versioned —
  exported documents carry a version; import validates and refuses
  unknown shapes — alpha, no cross-version ceremony but honest refusal);
  "Import" = paste/upload + preview diff (what changes/what stays) +
  apply. Per-project export scoped to the project; global = admin only;
  user = self only.

## Impact

- Zones: settings surface (server), query (saved-filter groups), web
  Settings page (big — the web lane's slice), ingest (label discovery).
- Queued behind add-requirements-traceability (shares the settings-plane
  mechanism/table).
