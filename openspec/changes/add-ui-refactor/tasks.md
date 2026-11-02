# Tasks

## 1. Server slice (dispatched)

- [x] 1.1 Results tree API: `GET …/testruns/{id}/results/tree` —
  suite/behaviors/package/file/any-label groupers, lazy one-level
  expansion (`?node=`), per-node counts + verdict mix, RSQL filter
  interplay, capped children + truncated flag
  (`internal/query/tree.go`, `internal/server/routes_query.go`)
- [x] 1.2 Auth spec for the tree route (results:read, project-isolated)
  (`internal/auth/routes.go`)
- [x] 1.3 OpenAPI route + schemas, golden regen
  (`internal/server/openapi.go`, `api/openapi-v1.json`)
- [x] 1.4 Tree e2e against a seeded multi-suite fixture (suite +
  behaviors + custom label + file groupings, lazy expansion, filter
  interplay, caps, path escaping) (`internal/server/it_results_tree_test.go`)
- [x] 1.5 Standalone `/report/` negotiation: report-snapshot artifact
  served as-is when the run carries one (zip download — decision D8),
  vendored synthesized mount otherwise, single seam function
  (`internal/reports/artifact.go`, `internal/server/routes_reports.go`)
- [x] 1.6 Negotiation e2e: artifact present → zip served; absent →
  vendored shell with the metric-s2 augmentation hook intact; ownership
  adversarial cases (cross-run link, pruned blob) 
  (`internal/server/it_report_negotiation_test.go`)
- [x] 1.7 Filtered synthesis: `?dims=` over the label/env/param
  vocabulary, unfiltered default byte-identical, per-filter ETags
  (`internal/reports/dims.go` + tests)
- [x] 1.8 Docs: how-to page + nav (`docs/how-to/results-tree.md`,
  `docs/zensical.toml`, `docs/how-to/index.md`)

## 2. Web slice (ui-refactor web lane, `web/**`)

- [x] 2.1 Navigation spine: Dashboard · Test runs · Test cases · Defects
  · Settings (Reports entry removed)
- [x] 2.2 Report dialog (in-place viewer, fullscreen toggle, external
  link)
- [x] 2.3 One wrapped viewer at both zoom levels (spike → fallback
  `?embed=1` iframe)
- [x] 2.4 Viewer brand theming via layer-2 CSS variables
- [x] 2.5 Results pane tree view driven by the tree API, flat mode
  toggle, filter chips → server-side node filters
- [x] 2.6 Per-pane scroll regression test (no document-level scrollbar)

## Follow-ups (web-slice review, recorded)

- [ ] Esc relay: keydown inside the iframe never reaches the parent —
      serve-side shell hook posts an Escape message; wrapper closes on it
      (needs shell.go — server-slice zone)
- [ ] Per-row viewer reboot: ?r= swaps the iframe src (new document) vs
      one API fetch; future = run-level mount + in-frame hash navigation
- [ ] Theme flash: frame paints shell-indigo until load-event applies
      inline tokens (cosmetic)
