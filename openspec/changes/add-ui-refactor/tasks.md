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

DONE this session (composed test-detail pane — uncommitted, ready for
pathspec commit; 142/142 web):
- [x] The composed pane body: ComposedResultDetail composes per SECTION
      via PreactIsland — StatusLabel verdict pill (renders children as
      the label text), Tag property chips (CHILDREN — the brief's
      gotcha; one chip per label `name: value` + per parameter),
      Heading for the name, CodeViewer for error message + trace
      (prism "Plain text" toolbar chip is the package's own look).
      Imports go through the package's /core + /CodeViewer export
      subpaths — no chart chunks. Retries + history rows render with
      per-row StatusLabel islands (history rows deep-link prior
      testruns in-app).
- [x] Steps: StepRows.vue — Vue recursion (SFC self-reference), one
      island per atom (StatusLabel + Tag per param), attachment children
      ride the same steps array (type:'attachment'); first-failure-open
      collapse heuristic carried from the retired hand-built pane.
      Tree-family components NOT used on purpose (undocumented .d.ts
      props — the brief's do-not-guess rule).
- [x] Attachments: AttachmentChip.vue inline open via the served
      per-result mount (bare-hash URLs — the viewer-open bug is fixed
      by construction). Plain typed preview per the SERVER's serving
      classification: img for inline-allowed image mimes, video for
      mp4/webm, text via apiBlob→CodeViewer, zip/binary = download
      anchor, missed = inert "pruned" chip. Nothing renders HTML/SVG
      as markup. REFINEMENT LEDGER: swapping to the package's own
      Attachment component needs AttachmentTestStepResult/
      AttachmentData shapes verified against @allurereport/core-api +
      web-commons — next pass.
- [x] ONE fetch per selection: resultDoc.ts — doc URL is the PER-RESULT
      mount (/testruns/{l}/results/{r}/report/data/test-results/
      {rid}.json), NOT the run mount the brief named: the run mount is
      negotiated (D8 artifact takeover 404s its data paths); the
      per-result mount always synthesizes (verified live, same bytes).
      Metric sparkline slot + ?r= deep-links + TestOps toolbar kept;
      'open in full report' = reportUrls.resultReportUrl (expand emit
      src + standalone anchor; externalHref = canonicalReportUrl).
      Container contract unchanged (same props/emits, both mounts in
      TestRunDetailView untouched).
- [x] Scroll law: .pane stays overflow:hidden; new .pane-body is the
      pane's own scrolling surface (overflow-y:auto) — scrollLaw.spec
      pins the new model; live-verified no document scrollbar.
- [x] FINDING (live visual, dark mode): importing the design system
      runs its theme module at load — it WRITES data-theme on <html>
      from its own localStorage key (default light), stomping the app's
      theme (dark-stored app rendered light once the pane chunk
      loaded). Fixed single-writer: useTheme mirrors resolved into the
      package's 'theme' key (pinned 3.22.1; re-verify on upgrades) and
      exports reapplyTheme(); the pane calls it after its imports.
      Pinned by tests/useTheme.spec.ts.
- [x] Lazy chunk per D3: ResultViewerPane chunk 327.9 kB gzip 107 kB
      (design system enters here); main chunk unchanged 445 kB;
      echarts still 609 kB lazy.
- [x] Specs: composedResultDetail.spec (fixture render, chips format,
      error blocks, steps recursion + attachment child, inline open by
      kind incl. text blob fetch, one-fetch + refetch assertions,
      sparkline slot + series call, retries/history, no error block on
      passed), resultViewerPane.spec rewritten (composed contract,
      expand/standalone URLs, link card, honest error state),
      scrollLaw.spec updated, useTheme.spec new. Visual: dark + light
      + narrow-modal verified against the demo server (screenshots in
      _work/pane-*.png).
