# Tasks

- [x] 1. Tracker leak: initTracker lifetime fix (server.go:377) + the
       closed-DB spam regression test
      (Delivered: plane loops stop on closed DB — one Error line each,
      exponential backoff + streak-stop mirroring live/triage
      (internal/tracker/plane.go); Server.Close lifecycle cancels the
      default-context planes (server.go — committed to HEAD with the
      analytics batch); harness stops the server before the DB
      (it_test.go); regression: TestPlaneLoopStopsOnClosedDB +
      TestClosedDBDetect + TestServerCloseLifecycle.)
- [x] 2. CSP-test mystery: root-cause + fix (test or code, not
       suppression)
      (Root cause: unbuilt binaries served the not-built notice with NO
      CSP/Referrer-Policy — real header-contract drift the test
      legitimately caught on clean archives (no node → no embedded
      bundle); the demo (built) served the correct CSP. Fix: the notice
      carries the shell's security-header contract (routes_ui.go
      serveUINotBuilt); verified green in BOTH modes.)
- [x] 3. isShellPath drift-law guard: router-table ⇄ allowlist test
      (Delivered: allowlist is data (shellPathExact/shellPathPrefixes);
      TestShellPathDriftLaw (static ⇄ law, both directions) +
      TestClientRoutesDeepLinkReachable (live probe: every client route
      URL serves the HTML shell). The guard caught real drift on
      landing: the bare-attachment share URL
      /testruns/{id}/attachments/{hash} 404'd on reload — fixed with a
      guarded shell mount (routes_reports.go handleBareAttachmentShell).)
- [x] 4. "launch" gate back to hard 0 (allowlist legitimate uses or
       reword prose)
      (Delivered: scripts/check-vocabulary.sh — the law's grep with 9
      allowlisted legitimate uses, each with reason+owner; in-zone prose
      reworded (docs/explanation/specs/01-core-concepts.md); gate wired
      into _web-test + _check-committed-full (justfile, flagged shared
      wiring); out-of-zone survivors allowlisted with owner notes
      (query.go "browser launcher", justfile demo comment,
      add-security-gates prose).)
- [x] 5. N3 flaky-data: cnt_flaky=1 but no row flagged — fix + test
      (Delivered: recountTx flags the case's latest attempt
      (clear-then-set, replay-deterministic; hide re-derive rides the
      same pass) — internal/ingest/service.go; regression
      TestFlakyRowFlagMatchesCounter incl. the hide-clears-flag path.
      NOTE: the API body drift this fix surfaces
      (testRun-results flaky false→true) is part of the
      TestAPIVersionFixtureGate drift reported to the orchestrator
      (version-bump/golden decision pending).)
- [x] 6. N6 dashboards: exclude hidden runs from aggregates + test
      (Verified landed: every widget query walks compileTestRunWhere's
      hidden seam — pinned by TestDashboardsHiddenRunsExcluded across
      trend/pie/kpi/counts-bar(runs+results) with a live hide.)
- [x] 7. KPI latest-run: empty-run targeting fix + test
      (Delivered: widgetLatestRun skips cnt_total=0 runs — an empty
      (just-opened/abandoned) run never renders pass_rate 0%; all-empty
      windows keep the empty shape (internal/query/dashboards.go);
      regression TestDashboardsKPISkipsEmptyRuns.)
- [x] 8. add-spaces 6.1: space landing page (member projects +
       aggregate health)
      (Delivered: /spaces/:spaceId — SpaceView.vue composed from the
      projects listing (spaceId/spaceName) + newest-run fetches:
      aggregate counters + per-verdict rollup (no-runs never counts as
      passing) + member drill-in; honest empty state for
      unknown/empty spaces; route entry in routes.ts (shared file,
      flagged); /spaces/ prefix in the shell allowlist (drift law
      green); 5-case vitest spec (web/tests/spaceLanding.spec.ts).
      Discoverability follow-up (out of web zone): link the landing
      page from the picker's space groups / projects overview.)
- [x] 9. add-spaces 6.2: space scope for dashboards/metrics/exports
      (RE-SPECIFIED, not dropped: openspec/changes/add-space-scope/
      (proposal + tasks) — verified state (the pscope/virtual seam is
      the right rail and everything already reads through it; spaces
      have no read surface) + the three addressing-shape candidates +
      recommendation. The design decision needs the user before
      implementation.)
- [x] 10. add-import-parallel + add-report-redesign +
        add-integration-hardening remainders: verify, complete or
        re-spec
      (import-parallel 1.1/1.2/1.3: verified fully landed — every
      sub-item was already ticked, the parent boxes had lagged (ticked
      with notes). report-redesign 7.2: verified — the change IS
      archived; the unticked item is the archive-process meta-task
      itself (left as historical record). integration-hardening KNOWN
      GAP: CLOSED — ownership-before-classification in
      HideGlobalRequirementSource (internal/query/requirements.go),
      matrix acceptance removed, adversarial
      TestReqSourceHideForeignNoOracle pins the indistinguishable 404.)
- [ ] 11. Review (sonnet-5-5), fix round, commit, archive; close
        openspec/FOLLOWUPS.md as a pointer
        (ORCHESTRATOR: this lane's work is ready for review+commit; see
        the lane report for the file list, the drift report
        (TestAPIVersionFixtureGate) and the shared-worktree notes.)
- [x] 12. (from storage-tail review) Pin docs one-liner: the pin
        exemption is TTL-only; the DELETE-intent branch is pin-blind —
        one line in docs/how-to/storage-analytics.md pin section
      (Delivered in the Pin semantics paragraph, verified against
      gc.go's TTL-vs-intent branches.)
- [x] 13. (from storage-tail review) Negative test: visibility filter
        (not hidden run) causing empty case history stays SILENT (no
        page.state) — internal/query/service.go:1366
      (Delivered: TestCaseHistoryVisibilityEmptyStaysSilent — the
      bounded caller gets the honest missing-case 404 (never a purged
      claim despite the aggregates row existing); boundary lifted, the
      history returns silent. Distinct from the hidden-carrier test.)
