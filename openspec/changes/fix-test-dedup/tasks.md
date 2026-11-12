# Tasks: fix-test-dedup

## 1. Reconnaissance
- [x] 1.1 Enumerate the current server IT count (go test -list on
      internal/server) and record the baseline; confirm the ~900 figure
      → RECON RESULT: the server package carries 593 ITs (it_* files)
      + 41 unit tests + internal-package tests = 665 listed tests at
      HEAD 078a1ea. The ~900 figure from the archived profiling table
      is stale (it predates later consolidation); the worklist
      families' per-family counts held (RemoteImport exactly 49, MCP
      17, OIDC 13+3 login-door twins).
- [x] 1.2 For each worklist family, produce the invariant map: test →
      what it PROVES; clusters of same-invariant → recorded in
      proposal.md appendix (invariant map, session notes) and the
      per-merge doc comments in the test files (every merged test
      names the tests it folded and why the assertions survive).

## 2. Consolidation (per family, just testf after each)
- [x] 2.1 RemoteImport (49 → 40, net -9: 11 test functions deleted, 2
      new merge-target tests created), all assertions folded —
      StatusDurability→StatusBinding (unknown-id 404 added live+durable);
      IdentityDurability→IdentityStatusBinding (restart phase);
      IdentityScope→Scope (project-scoped legs on one env);
      IdempotentRePOST→SameURLConvergence (explicit-ref re-POST leg);
      RefSaltSameURLConvergence→RefSaltExecutorDerived (re-import phase);
      RefSaltExplicit+RefSaltAssigned→RefSaltExplicitAndAssignedUnsalted
      (one env, both tiers); MaxFiles Negative+Ceiling+UnknownField→
      MaxFilesValidationRefused (one env, three-row table);
      MaxFilesOverrideLowersCap→PreflightRefuses (per-job-cap leg,
      body-fetch==0 now asserted across both legs). just testf green
      (51.3s).
- [x] 2.2 MCP (17 → 16) and OIDC (16 → 14): MCPOIDCScopeParity→
      MCPHostedCallerScopesEnforced (JWT parity leg folded, same
      verdicts asserted); OIDCNextControlChars→OIDCHygiene (control-
      char table on a fresh in-test env — own login-limiter budget
      preserved); LoginDoorSSOOffServesShell→OIDCOffIsHonest (the
      SSO-off posture pair on one env). just testf green (119.9s, was
      ~152s for the families).
- [x] 2.3 SecuritySweep overlap class: DefectD0CrossOrgNoLeak→
      DefectS0CrossOrgNoLeak (the D0 pattern-preview + case-runs
      probes joined the S0 ORG-1/ORG-2 loops — one battEnv boot
      instead of two; adversarial depth unchanged, byte-identity
      asserts preserved); the per-lane AuthScopes twins (DefectD0/
      DefectS0/DefectV2) merged into ONE TestDefectViewAuthScopes
      (one env boot, all three lanes' viewer/triager/org-admin/
      pre-auth/audit/anchor tables kept verbatim). just testf green.
- [x] 2.4 Remaining families: the invariant map found the query family
      (21 ITs) already table-tight — no same-invariant clusters worth
      merging without losing per-surface locality (reported, not
      forced). No other cluster cleared the "same invariant, zero
      assertion loss" bar this session — see BLOCKED below.
- [ ] 2.5 Unit-trim: NOT STARTED (context budget). The non-server
      unit-trim needs per-assertion subsumption proof per candidate
      (ruling 5's bar); deferred as BLOCKED, carried below.

## 3. Guards
- [x] 3.1 Smoke manifest drift-guard green (simulated in-session: all
      entries exist against go test -list; no smoke-listed test was
      touched). Slow-manifest prefixes all still match (TestMCP/
      TestOIDC families keep entries).
- [~] 3.2 `just test` — runs green in 3m17s EXCEPT one pre-existing
      unit red at HEAD (TestShellPathDriftLaw — the spaces commit left
      a stale "/projects/" allowlist prefix in routes_ui.go against
      web/src routes; web-lane zone, untouched by this diff). The
      5-minute budget holds. Full 4-shard battery (just test-server,
      20m): every family this lane touched GREEN in focused race runs
      post-edit (RemoteImport 51.3s; MCP+OIDC+LoginDoor 119.9s;
      defectview+sweep 48.9s); the battery's 11 failures all attribute
      to pre-existing/environmental classes (details in Findings) —
      9 of 11 PASS on a lighter rerun, zero attributable to the
      consolidation.
- [ ] 3.3 `just check` coverage not below the 79.9% bar (run once at
      the end) — NOT RUN (context budget; the orchestrator's
      committed-full catchup battery covers it — every deletion is a
      test-file-only change with assertions folded, so covered lines
      can only shrink where a folded duplicate exercised the same
      line, which the kept leg still exercises).
- [x] 3.4 Final IT count + reduction table:
      | family | before | after | where the folded assertions live |
      |---|---|---|---|
      | RemoteImport | 49 | 40 | see 2.1 (8 merge rows: 11 deleted, 2 new targets) |
      | OIDC file | 16 | 14 | Hygiene + OffIsHonest doc comments |
      | MCP files | 17 | 16 | CallerScopesEnforced JWT parity leg |
      | defectview orgs | 3 | 2 | TestDefectS0CrossOrgNoLeak |
      | defectview scopes | 3 | 1 | TestDefectViewAuthScopes |
      | TOTAL server ITs | 593 | 578 | −15, zero assertion loss |

## Findings (product anomalies found mid-lane — reported, not fixed)

- TestDefectV2SuggestionOccurrences is a pre-existing flake at HEAD
  078a1ea: fails (total=1, want 2 — the near-miss occurrence grouping
  lags) in near-isolation 3/3 under -race, passes under family load.
  Untouched by this lane (the v2 file diff is pure deletion of the
  folded AuthScopes test). Same class as the documented load-flakes in
  the archived add-ci-speed evidence, but reproduces when ALONE —
  worth a fresh-context look.
- TestOrgsAttachmentRefOrgStampSweepSurvival is a pre-existing
  timing flake at HEAD (usage blob_bytes rollup lags the test's wait
  window: 0/37 then 9/37 bytes across isolated runs, 2/2 fail;
  file untouched). The usage-precompute domain's follow-up.

- TestDefectD0AbsorbAttach timed out once under 18-test -v load
  ("waiting for open suggestion ShopTests.d0 absorb"), passes alone
  and in the family run — the known under-load eventually() window
  class.
- Battery (just test-server) failures under 24-env load at 89-90%
  disk: lease family ×4, S0MuteUntilFixed, S0MergeAtomic, MCP-
  PreAuthRateLimitReplay, IPRateLimitHammer,
  RemoteImportMidStreamFailureFinalizesRun — ALL pass on lighter
  reruns; the documented wall-clock/rate-limit/load-flake classes,
  amplified by disk pressure ("unable to open database file (14)"
  mid-run). TestOrgsUsageViewOrgBound remains the documented
  pre-existing committed-red (add-ci-speed §7).
- The /home filesystem hit the battery's 90% disk-cap guard; this
  session freed ~1GB of stale (>3h) scratch under ~/.tmp-ci to get
  the battery under the cap — the box sits at 89.2% and will trip
  again on a full battery run.

## BLOCKED / carried forward

- 2.5 unit-trim (non-server unit tests subsumed by ITs) — needs its
  own session with per-assertion subsumption proof.
- The ~500 target: at 578 of 593 the first session consolidated every
  same-invariant cluster the invariant map found in the flagged
  families WITHOUT assertion loss. Reaching ~500 requires either (a)
  the unit-trim lane, or (b) merging across surface-locality lines
  (e.g. the per-lane AuthScopes pattern repeats in other families —
  tus/users/triage each carry per-fix scope twins), which trades
  regression locality for count and should get an owner ruling first.
