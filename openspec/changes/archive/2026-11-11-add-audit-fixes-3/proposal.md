# Proposal: add-audit-fixes-3 (orgs-era audit run-7 findings)

## Why

The post-orgs full security audit (run-7, snapshot `a0a28641`, validator PASS)
revalidated and REJECTED all 19 prior confirmed records (runs 2-6 backlog fully
closed) and confirmed 6 NEW findings on orgs-era code. Read-only artifacts:
`/home/tobias/git/burgdev/audit-runner/out/run-7/` (REPORT.md,
FINDINGS-DETAIL.md, findings.json). The auditor recommends the standard
spec -> tests -> review -> re-audit loop, HIGH first.

## What changes

1. **HIGH — spaces settings and space-role lanes skip org scoping**
   (`spaces-settings-role-lanes-missing-org-scoping`)
   Seven sink lanes in `internal/server/routes_spaces.go`
   (`handleSpaceSettingsGet` :226, `:235`, `:265`, `handleUserSpaceRoleSet`
   :280, `:302`, `handleGroupSpaceRoleSet` :316, `:338`) miss the org
   pre-check their siblings carry (`s.users.GetSpace(s.org(r), id)`). Store
   seams: `internal/query/settings.go:358/:372/:400/:412` (space-keyed only),
   `internal/auth/spaces.go:420/:463/:449/:493`. An org-A `spaces`-scoped key
   reads/writes/deletes org-B space settings and grants/revokes org-B space
   roles (verified: all-lanes 200/204, DB row confirmed; control detail-lane
   correctly 404s). Fix: thread `s.org(r)` through the seven lanes, key the
   stores on `(org, space)`, map misses through `writeSpaceErr` for the
   byte-identical no-leak 404. Regression: cross-org sweep over the seven
   lanes expecting byte-identical 404s (extends `it_spaces_test.go` /
   `it_orgs_tenancy_test.go`). Also check whether the isolation sweep's route
   table misses these lanes (the auditor's sweep-gap hypothesis).

2. **MEDIUM — org-stamped `usage:read` reads whole-instance usage**
   (`server/routes_storage.go:usage-org-blind-projectusageall`)
   `buildUsageView` (`routes_storage.go:161/:165/:169/:177`) leaves
   `usageView.OrgID` nil (:85); the org stamp is enforced only on KindProject
   routes. Org-A `usage:read` key got org-B project cards and blob bytes
   (200s); the identically-minted `testruns:write` key 404s one plane down.
   Fix: resolve the org stamp in `buildUsageView`, filter `projectIDs` /
   `ProjectUsageAll` for org-bound principals. Regression: cross-org usage
   probe in the tenancy sweep.

3. **MEDIUM — remote-import snapshots blob-registered under the default org**
   (`remoteimport-snapshot-default-org-blob-stamp`)
   `registerReportSnapshot` hard-codes `storage.BlobKey(model.DefaultOrgID,
   hash)` (`routes_remoteimport.go:1662`) and omits `org_id` in the
   `upload_batches`/`upload_files` INSERTs (:1671/:1692). Two orgs importing
   byte-identical archives share one default-org blob; deleting one org's run
   purges the shared object and breaks the other's live run (verified
   `ErrArtifactStale`). Fix: resolve the importing project's org
   (`orgOfImport`) and stamp blob key + rows. Regression: two-org
   identical-archive import + purge test asserting no shared blob.

4. **LOW — org root-plane list/create ignore the key's org stamp**
   (`orgs-root-plane-list-create-ignore-key-org-stamp`)
   `handleOrgCreate` (`routes_orgs.go:90`) / `handleOrgList` (:112) skip the
   stamp check their nine {id} siblings carry via `orgScope` (:55). Org-A key
   with `orgs:read` listed every org; with `orgs:write` created an org outside
   its tenant. NOTE owner ruling: "org listing stays metadata-only
   discoverable" — the fix must bind list/create for org-stamped keys without
   narrowing the instance-plane (unstamped admin) behavior. Regression:
   extend `it_orgs_surface_test.go` to the root lanes.

5. **LOW — per-org login bucket consumes successes, never resets**
   (`login-org-hint-limiter-consumes-success-and-never-resets`)
   `routes_users.go:146` consumes the org bucket pre-credential; only
   `accountLimiter` resets on success (:221); no `orgLimiter.Reset` exists.
   Ten failed hinted logins lock out correct-credential hinted login org-wide
   (verified 429 vs hint-less 200). Fix: mirror the failAccountBudget pattern
   (:124-136) for the org bucket (failure-only consumption) and reset beside
   the account reset, preserving the no-enumeration property. Regression:
   correct-hinted-login-survival test.

6. **LOW — virtual resolve error degrades virtual ids to real-project
   treatment** (`virtual-resolve-error-write-through-readonly-view`)
   `virtual.go:104-106` collapses store errors to "real project";
   `middleware.go:275-278` arms virtual enforcement only on resolver-ok, and
   the real-project branch is unconditionally true for OrgRole principals.
   Under a forced virtual-store read failure a write reached the ingest lane
   on a read-only virtual view (control leg 400s). Fix: fail closed (503) on
   resolver errors. Regression: injected store-error resolve test asserting
   the uniform 400 (control) / 503 (resolver failure). The defense-in-depth
   `kind='virtual'` refusal in `internal/ingest/service.go:548`
   (`projectExists`) is DEFERRED: that file is held by the live
   fix-honest-verdicts lane; a follow-up task lands it when that lane does.

## Audit residuals (tracked here, not re-audit blockers for the fixes)

Findings 2 and 3 completed adversarial Phase-3 validation with local
reproduction but not the Phase-5 fresh-record pass before the 5h wall clock;
the final-clean coverage critic did not run. After the fixes land, a short
scoped re-audit closes both Phase-5 verifications, the critic gap, and
re-verifies the six fixes.

## Impact

Security-critical: org tenancy boundaries (1, 2, 3, 4), auth availability (5),
data-plane integrity (6). All regressions are adversarial cross-org probes,
not happy paths (AGENTS.md rule 4).
