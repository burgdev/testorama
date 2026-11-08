# Straggler fixes: the four run-artifacts-window server-test failures

## Why

Four internal/server tests fail on pristine HEAD (bisected: introduced
in the run-artifacts window f69a8ee..d8c57d7; dashboards-D 77ca724 and
defect-S2 e09f87e are clean). They were missed because catchup battery
outputs were head-truncated and lane gates were focused.

## What changes

1. **TestShellPathDriftLaw + TestClientRoutesDeepLinkReachable** —
   dashboard client routes (`manage`, `:dashboardId`, `:dashboardId/edit`)
   missing from the shell allowlist (routes_ui.go shellPathExact /
   shellPathPrefixes): deep links and reloads 404. Add the entries.
   ALSO: the deep-link test itself has a URL-join bug
   (`http://127.0.0.1:43611manage` — no slash between port and path,
   it_shell_drift_test.go:68) that masks the real 404s — fix the join.
2. **TestUIPathsSubsetOfGolden** — four UI call sites report method-
   mismatch (GET vs the golden's POST) or missing shapes:
   defects/{id}/transition, /links, /links/{case}, triage/queue/bulk
   (DefectDetail.vue:259,336,365; DefectsView.vue:448). Determine
   whether the extractor's method inference is wrong (fix the
   extractor) or the UI really sends GET (fix the UI call).
3. **TestVisibilitySnapshotIT** — `maintainer store=1: 403`: a
   maintainer is refused on the store surface where the snapshot
   expects success. Determine whether the run-artifacts store-scope
   tightening over-reached (fix the scope wiring) or the snapshot is
   stale (update the snapshot with the ruling rationale).

## Verification law (process fix, recorded)

Full-suite catchups must capture ALL `--- FAIL` lines (grep across full
output), never head-truncate; a green claim requires the complete list.

## Tasks

- [x] 1. Shell allowlist entries for manage/:dashboardId(/edit) + the
      URL-join fix in it_shell_drift_test.go; pin reload 200s
      (DELIVERED — diagnosis corrected en route: no allowlist entries
      were needed. The three "missing routes" are RELATIVE CHILD paths
      of /projects/:project/dashboards (the first `children:` array in
      routes.ts); the flat `path:'…'` regex in BOTH drift-law tests
      misread them as top-level routes. Both parsers now compose
      children with their parent (token walk, mirrored in
      shell_drift_law_test.go + it_shell_drift_test.go); real deep
      links were already covered by the /projects/ prefix. The URL-join
      bug (host+path concat on a relative segment → unparseable URL)
      is guarded by a root-anchoring assertion; reload 200s are pinned
      by the deep-link walk itself (composed URLs GET → 200 text/html).
      Also extended subs with :wid/:defectId the composed table exposed.)
- [x] 2. UI-paths extractor or UI-call fix for the 4 sites; the
      inflight allowlist may only shrink
      (DELIVERED — extractor fix: verb resolution gained a BACKWARD
      sibling scan. deferred.defer's request object declares `method:`
      BEFORE `path:` — invisible to the forward-only scan, so all five
      deferred sites (4 flagged + defects/bulk masked by golden
      wildcard absorption) misread as GET. siblingMethodBefore resolves
      the sibling key; UI calls and golden were already correct. The
      inflight allowlist stays empty.)
- [x] 3. Visibility snapshot ruling: store scope for maintainer
      (wiring fix or snapshot update, with rationale)
      (DELIVERED — ruling: the wiring is LEGITIMATE, the expectation
      stale. Empirically introduced by 2736094 (audit wave 2), NOT the
      run-artifacts window: ?store=1 persists the COMPLETE document
      (instance-global config sections included) and config/plugins
      are admin-plane resources no project role bundles (read:* never
      unlocks them — since the first auth commit). Test updated:
      maintainer store=1 → 403 snapshot-global-sections; the instance
      admin persists the version (200 + X-Testorama-Snapshot-Version).
      ALSO fixed the family's sweeper time-bomb: itVisRun seeded
      created_at=1000 (epoch) so the heartbeat sweeper auto-finished
      the live run mid-test ("bounded snapshot defects: []" etc.) —
      stamps are now current-time.)
- [x] 4. The four tests green in `go test ./internal/server/ -run
      'TestShellPathDriftLaw|TestClientRoutesDeepLinkReachable|TestUIPathsSubsetOfGolden|TestVisibilitySnapshotIT'`
      (green on clean-HEAD overlay + lane files: `ok … 12.896s`; see
      handoff for the load caveat — the wider TestVisibility*IT family
      flakes under box load ≥~15 on PRISTINE HEAD too, pre-existing)
- [x] 5. Review (sonnet-5-5), fix round, commit, archive
      (orchestrator; commit pathspecs must include the 30 untracked
      plugins/xcresult/testdata/**/database.sqlite3 files — see item 5
      ledger below)

## Ledger — items 4+5 from the dispatch (carried requirements)

- Item 4 (TestGatesFinishReportOnlyOverWire timing flake): DELIVERED —
  the two SSE waits (gate.outcome, testrun.finished) widened 5s → 30s
  (it_gates_test.go). finishViaAPI is synchronous; the only async hop
  is poll-based SSE delivery, which under -race full-suite load can
  exceed 5s. The test pins ORDER and CONTENT, not latency. Green:
  `ok … 2.719s`.
- Item 5 (plugins/xcresult 31 wholesale failures at 0.00s,
  "bundle: map[confidence:0 detected:false]"): ROOT CAUSE — .gitignore's
  `*.sqlite3` (line 11) excluded the oracle fixtures' database.sqlite3
  relational stores from the repo (111 tracked files vs 141 on disk);
  every pristine checkout/clone (and `just check committed`'s git
  archive) lacks them and the whole conformance suite fails instantly
  (reproduced: 33 FAIL lines on pristine c8f5db8; green once the 30
  stores are present). FIX — .gitignore negation
  `!plugins/xcresult/testdata/**/*.sqlite3` added; the 30 files now
  surface as untracked and MUST be committed by the orchestrator
  (`git add plugins/xcresult/testdata` — 2.0 MB total) or the suite
  stays red on every clean tree.
