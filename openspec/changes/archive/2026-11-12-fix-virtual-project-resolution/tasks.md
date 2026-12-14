# Tasks: fix-virtual-project-resolution

## 1. Scope helper

- [x] `pscope.projectIDs()` in `internal/query/virtual.go` — `[project]`
  for real, the effective member set for virtual (the dispatch's
  ScopeProjectIDs; lives on pscope beside projectWhere/scopeBoundary,
  the resolve-once seam every consumer already holds).
- [x] `internal/query/compare.go` `runPurgeTombstoned` — the pre-existing
  INLINE member expansion replaced by the shared helper (behavior
  identical, one seam).

## 2. Query consumers

- [x] `internal/query/failures.go` `FailureGroups` — the since/sinceRun
  probe walks the member set (`project_id IN (members)`); non-member
  occurrences never answer.
- [x] `internal/query/tree.go` `defectLinksForRun` — confirmed defect
  links scope to the member set; defect grouping works through virtual
  URLs.
- [x] `internal/query/milestones.go` `typedPropDefs` — the RSQL
  typed-property registry unions every scope project's confirmed keys,
  first-wins in stored member order; resolver chain
  (testRun/result/history) carries the id set.
- [x] Verified already-resolved surfaces stay resolved (no double
  threading): runs list/groups/counts/CSV/facets/suggest (compileTestRunWhere),
  results list/counts (resultsWhere), report tree classic mode, cases
  family (virtualCaseFragment), properties CTE, compare family, SSE
  (expandVirtualTopics + per-member frame gate), dashboards run-derived
  widgets (widgetWhere → compileTestRunWhere).

## 3. Report endpoints

- [x] `internal/server/routes_reports.go` `synthesisProject` — for a
  virtual URL project resolves the run's REAL member project after the
  visibility gate; store failures fail closed 503.
- [x] `handleReportStatus` and `handleResultAttachments` build/snapshot
  on the resolved project (were 404 under virtual URLs).

## 4. Adversarial gates (owner's expectations)

- [x] Query tests `internal/query/virtual_resolution_test.go`:
  since-probe member boundary (gamma's earlier occurrence loses),
  defect tree through vp + foreign-defect exclusion, typed-props
  numeric semantics + union + first-wins determinism, purge tombstone
  parity.
- [x] Server ITs `internal/server/it_virtual_resolution_test.go`:
  report status 200 through vp (was 404) + outsider 404, attachments
  honest empty through vp, THREE-member union end-to-end, non-member
  invisible, member removal drops runs IMMEDIATELY (list, detail,
  report, census 404; re-add restores).

## 5. Gates

- [x] `go build ./...` clean.
- [x] `go test ./internal/query/ -count=1` ok (7.2s).
- [x] `go test ./internal/server/ -count=1` — all lane-relevant tests
  green; the failures observed in shared-worktree full runs are
  foreign: TestUIPathsSubsetOfGolden + TestSecurityUserContentCSPExtras
  + TestOrgsAttachmentRefOrgStampSweepSurvival + TestOrgsUsageViewOrgBound
  fail on PRISTINE HEAD (pre-existing, compare/orgs lane drift),
  TestClientRoutesDeepLinkReachable fails only with the compare lane's
  uncommitted routes.ts (`:mode` route), and the TUS/triage/schedule
  stragglers are machine-load flakes (this host runs several agents;
  each passes isolated, proven on a HEAD+patch-only control tree).
- [x] `just build`, `just lint` clean (all lint findings pre-existing
  lines).
- [x] `just check fast` — repo green except internal/server's foreign
  failures above (same classification).

## Out of scope (documented decisions)

- Dashboards/label-registry/metrics/snapshots/milestones stay
  real-project planes under virtual ids (the existing spec posture:
  honestly empty lists / 400 with guidance; dashboards never exist
  under a virtual id, so the label-kind widget is unreachable through
  the UI there).
- `RunBoundary` keeps refusing virtual ids (metrics/snapshot seams are
  per-real-project by spec).
