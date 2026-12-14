# Tasks — add-dashboards

Backend slice 1 landed in this lane; the web builder slice is queued.

## 1. Backend (slice 1) — LANDED

- [x] 1.1 Migration 00020: `dashboards` table (project, scope
      project|personal, owner, name, position, one JSON doc, unix-ms
      timestamps) + list index
- [x] 1.2 `internal/query/dashboards.go`: doc validation (registry
      types, 12-col gridPos sanity, RSQL validated at save, source
      mapping, kpi vocabulary, size caps, normalization), scoped CRUD on
      the saved-filter viewer pattern (project = maintainer, personal =
      owner; foreign personal reads 404; re-scope maintainer-gated),
      outbox events in the mutation tx + handler audit
- [x] 1.3 Default templates as code constants (Last test runs / Trends
      / Quality), served read-only; template docs pinned valid by test
- [x] 1.4 Widget-data aggregate family — ONE batched surface
      `POST …/dashboards/data` (≤16 queries, ref-aligned, per-item
      400s): verdict-trend, counts-bar (runs registry key | results
      label kind), verdict-pie (latest run), metric-line (the metric
      series surface), quality-stack, kpi — every query composed with
      the caller's standing filter through the D5 seam; visibility
      failures fail the batch closed
- [x] 1.5 Routes + auth table (`dashboards:read`/`dashboards:write`;
      editor bundles carry the write next to filters:write) + OpenAPI
      entries, schemas and golden regeneration
- [x] 1.6 Tests: doc-validation matrix, template integrity, CRUD
      scoping matrix (query pkg), HTTP CRUD + roles, batched data with
      per-item errors, and the visibility IT (a bounded user's widget
      data excludes invisible runs on every aggregate shape; a widget
      filter cannot widen the boundary)
- [x] 1.7 Docs: how-to page (`docs/how-to/dashboards.md`) + zensical
      nav; openspec deltas (this change)

## 2. Web builder + runtime (slice 2) — QUEUED

- [ ] 2.1 Grid builder (vue-grid-layout, 12-col, drag/drop + resize)  <!-- deferred: web UI wave M5 -->
      serializing into the dashboard JSON doc; guided config + raw
      ECharts JSON tab
- [ ] 2.2 Top menu: project dashboards + personal + default templates  <!-- deferred: web UI wave M5 -->
      (view without saving; save-as creates a personal copy)
- [ ] 2.3 Runtime: read-only render for viewers, edit mode for  <!-- deferred: web UI wave M5 -->
      owners/maintainers, ECharts treeshaken rendering, SSE-driven
      refresh
