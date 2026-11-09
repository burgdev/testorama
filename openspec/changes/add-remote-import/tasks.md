# Remote-import static-host fixes — tasks

Carried requirements from the dispatch brief, each with its delivered
state — nothing silently dropped:

- [x] BUG 1a: make parseA3IndexBody tolerant — accept {byId:{}} (current),
      {results:[{id}…]}, a bare array of {id} objects, and {testResults:…}
      variants, always charset-validating ids
      → delivered: allure3.go parseA3IndexBody (byId map, results wrapper,
      bare array, testResults entry-array / byId map / wrapped-byId;
      selective hostile-id drops; no-valid-id ⇒ not an index).
- [x] BUG 1b: add root summary.json as an additional static-report marker
      probe in openLocation — complements, never replaces, the
      widgets/summary.json probe
      → delivered: location.go probe 3a (marker + probe record);
      estimate.go estimateStaticReport learns the same marker with a
      ~stats.total projection.
- [x] BUG 1c: pin with fixtures for each accepted shape + refusals
      (empty, junk shapes, no valid ids); the classify-error probe list
      still names what was tried
      → delivered: TestParseA3IndexShapeTolerance (17 cases + selective
      hostile drop), TestAllure3OwnerShapeStaticHostClassifies
      (results-wrapper index, no root summary — classifies AND imports
      the genuine fixture set), TestStaticHostRootSummaryMarker,
      TestClassificationFailureNamesProbes extended to the full marker
      chain, TestEstimateStaticReportRootSummary.
- [x] BUG 2: extend the static-host path set to fetch
      widgets/executor.json, widgets/environment.json (allure2),
      widgets/allure_environment.json (allure3), and the executors.json
      variant named in report.go's header comment
      → delivered: listing.go staticFetcher known-path set
      (staticWidgetPaths + staticRootPaths, existence-checked per List;
      List(widgets) + List(root) + Walk-from-root cover it).
- [x] BUG 2 pin: a stub static-host e2e test asserting
      environment.properties + executor.json land in the ingested batch
      (existing report-import harness style)
      → delivered: e2e_ingest_test.go
      TestStaticReportEnvironmentExecutorLandInRun — batch contents +
      IngestBatch through the REAL ingest service + run property rows
      (executor-source build.*, file-source environment keys) +
      ExternalRef from the executor widget.
- [x] Verify whether the static fetcher's known-path set includes the
      widgets files; on listing hosts the walk finds them, on static
      hosts it likely does not
      → verified DISPROVEN as the bug mechanism (see proposal.md
      "Verification result"): static fetcher reads widgets by exact path
      on every transport; ImportURL + StreamURL + real ingest already
      carried executor/environment before this change (pinned now so it
      stays true). Residual owner-side causes documented in the
      proposal; none fixable in this zone.
- [x] Zone discipline: internal/importfmt/* + tests +
      openspec/changes/add-remote-import/ only
      → delivered: no file outside the zone touched.

Gates (dispatch-mandated):
`export TMPDIR=$HOME/.tmp-ci && go test ./internal/importfmt/ -count=1
-race && go build ./...` — run at handoff; tails in the lane report.
