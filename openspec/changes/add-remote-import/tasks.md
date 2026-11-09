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

## Update 2 — total-cap semantics, progress results, fetch retry

Carried requirements from the dispatch brief and addenda, each with its
delivered state — nothing silently dropped:

- [x] Total cap SOFT for attachments: results/perf always land; the
      first non-fitting attachment and every later one skip and are
      recorded in skipped_attachments (never fatal); count + bytes in
      the job summary and CLI output
      → delivered: importfmt budget two-lane accounting + Emitter.
      AddAttachment (stream.go); the three formats' attachment paths
      (results.go, report.go, allure3.go); addSkipTotal + the
      one-time lane warning; job summary skipped_attachment_bytes;
      CLI line "(N skipped (B — the total-byte cap's remaining budget))".
- [x] Total cap HARD for non-attachment streams only (results/perf/
      context bytes crossing = hostile-or-misconfigured refusal)
      → delivered: budget.add hard-fails on core bytes only
      (ErrTooManyBytes naming the non-attachment figure); attachment
      bytes never trip it.
- [x] Preflight OverCap distinguishes projected attachment bytes
      (proceed soft + warning in the preflight event) from projected
      result bytes (refuse, unchanged shape)
      → delivered: Estimate.AttachmentBytes split (zip central
      directory, sized listings, fully streamed tar.gz — unknown splits
      stay conservative); OverCap soft-proceed; OverCapNote warning
      event in runRemoteImport.
- [x] The ErrTooManyBytes failure envelope names imports.max_total_mb
      AND --max-total (the snapshot-path guidance precedent)
      → delivered: fail() attaches the guidance to every
      errors.Is(ErrTooManyBytes) envelope (preflight 413 and mid-stream
      alike); pinned by TestRemoteImportCapExceededGuidance.
- [x] ADDENDUM 1: progress line gains the RESULT dimension — estimate
      result projection, parsed-so-far results as batches land, line
      '↓ N/~F files · R/~R test results (B)', R exact post-parse;
      files+bytes kept
      → delivered: Estimate.Results (+ResultsExact) across all
      transports; importState.ResultsSoFar + batch-event results;
      URLEstimate/URLStreamBatch/URLStreamResult fields; progressLine
      and jobProgressLine result segments.
- [x] ADDENDUM 1: projection accuracy — the owner's ~757 was RESULTS
      projected as FILES; the '~' number must be the right kind
      → delivered: static-report branches carry Results and leave
      Files=-1 when attachment density is unmeasurable (the test-
      results index branch AND the root-summary branch — the owner's
      exact shape); the file total renders only as a file-kind
      projection; pinned by TestEstimateStaticReportNoSamplesResultsOnly
      + TestEstimateStaticReportRootSummary.
- [x] ADDENDUM 2: per-fetch bounded retry for TRANSIENT failures only
      (connection refused/reset, EOF, 429/502/503/504; Retry-After
      honored; 3 attempts default; --retries wires it); non-transient
      (404/403/DNS) fatal immediately; pacing knob noted as an option
      → delivered: retry.go (transientFetchErr, fetchBackoff,
      retryFetchGet) wired into httpOpenURL (listing.go); FetchError.
      RetryAfter; Options.FetchRetries (--retries on the CLI lane);
      pacing noted in retry.go's header and the proposal; pinned by
      retry_test.go (recovers-after-2×503, bounded give-up, 404
      single-hit, class table, backoff bounds).
- [x] Zone discipline: importfmt + tests, routes_remoteimport.go,
      upload.go (+progress.go), the minimal urlsource.go seam
      population (adjacent — FLAGGED), this change dir; config.go
      read-only (512MB default kept, open question recorded in the
      proposal)
      → delivered as listed.

Gates (Update 2, dispatch-mandated):
`export TMPDIR=$HOME/.tmp-ci && go test ./internal/importfmt/ -count=1
-race && go test ./internal/server/ -run 'RemoteImport|StaticReport|
Import' -count=1 && go build ./...` — run at handoff; tails in the
lane report.
