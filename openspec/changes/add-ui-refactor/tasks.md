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

## Web slice 2 — continuation state (orchestrator handoff, post-429)

DONE and committed:
- [x] PreactIsland bridge + preact pinned 10.29.8 (shared instance) +
      vitest setupFiles matchMedia polyfill (web-components' charts
      config calls it at module load) — bridge spec 4/4
- [x] ReportDialog SPLIT default (docked ~50%, non-modal, no backdrop;
      fullscreen = the overlay w/ modal semantics; trap fullscreen-only;
      Esc both modes; backdrop-close fullscreen-only) — specs pinned,
      125/125 web

REMAINING — the composed test-detail pane (replace ResultViewerPane's
iframe internals; keep its container contract: same props/emits/slots,
mounted twice in TestRunDetailView):
1. Read the synthesized per-result doc shape FIRST: internal/reports/
   synthesize_result.go + a real doc from the demo server
   (/testruns/{id}/report/data/test-results/{rid}.json) — status,
   name, parameters, labels, error fields, testStage steps w/ nested
   steps + per-step attachment refs, retries, the `testorama` metrics
   block (sparkline slot keeps working).
2. Compose from @allurereport/web-components via PreactIsland per
   SECTION: StatusLabel (verdict pill), Tag (property chips — remember:
   Tag renders CHILDREN, not name), CodeViewer (error message + trace),
   Text/Counter where they fit. Steps: Vue-recursive rows using Tag/
   StatusLabel islands per step (Tree-family props are undocumented in
   the .d.ts shims — do NOT guess; islands per atom achieve the
   viewer-consistent look).
3. Attachments: inline open via the served attachment mount (the
   original bug) — plain preview first cut (img/video/text by content
   type); swapping to the package's Attachment component needs
   AttachmentTestStepResult/AttachmentData shapes verified against
   @allurereport/core-api + web-commons — ledgered refinement.
4. ONE fetch per selection (the doc), keep ?r= deep-links + selection
   follows; 'open in full report' = reportUrls.resultReportUrl; TestOps
   toolbar (existing container chrome) unchanged.
5. Specs: fixture render, properties format (chip style), error blocks,
   steps recursion, attachment inline open, one-fetch assertion,
   scroll law still green; lazy chunk per D3.
