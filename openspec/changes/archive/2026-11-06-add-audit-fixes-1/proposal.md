# Add audit fixes wave 1 (run-3/run-4 confirmed findings)

## Why

audit-runner run-4 (post-fix source e9430b9, full audit mode, schema
validators PASS) confirmed 4 findings on current source; run-3
(pre-fix coverage) independently confirmed the two HIGH families
(cross-run agreement = high confidence) plus 4 more MEDs to re-check.
The run-2 HIGH (files namespace) is CLOSED - a125f34 verified by a
fresh verifier, no oracle.

Artifacts (READ-ONLY): /home/tobias/git/burgdev/audit-runner/out/
run-4/{REPORT.md,FINDINGS-DETAIL.md,findings.json} (current source)
and run-3/... (pre-fix). Each finding record carries demonstrated
repro + regression cases + a remediation sketch.

## The findings (fix in this order)

1. **HIGH auth-pat-ceiling-project-wildcard-mints-global-plane-scopes**
   (internal/auth/pat.go + routes_users.go:318): the PAT mint ceiling
   flattens a project-admin WILDCARD into explicit global-plane
   scopes, so a delegated project/space admin self-mints admin-plane
   tokens. Impact: full instance takeover (create is_admin users,
   mint unrestricted keys, rotate the bootstrap admin token).
   FIX (the audit's sketch): a role-sourced wildcard covers PROJECT
   routes ONLY - it never certifies admin-plane (KindGlobal)
   resources for a PAT; only an explicit admin-issued grant or the
   global-admin flag does. grantsInEvery must check the source of
   the wildcard, not just its shape.

2. **HIGH notify-self-subscription-unbounded-project-and-machine-audience-delivery**
   (internal/server/routes_notify.go:452): self-service notification
   subscriptions have NO project authorization at create, and
   delivery bypasses the visibility gate for machine audiences and
   run-less events. Cross-project leak of gate outcomes with result
   payloads, run-finish events, defect/comment streams to an
   attacker-chosen recipient. FIX: project authorization at create
   (the subscription's project scope must be within the principal's)
   AND the delivery-time visibility gate must cover machine
   audiences + run-less events (no audience-class exemption).

3. **MED prefill-testrun-param-cross-project-run-disclosure**
   (routes_triage.go:596): ?testrun= reads foreign-project run
   metadata + properties. FIX: bind the query `WHERE id = ? AND
   project_id = ? AND hidden = 0`; properties load joins via
   testruns.project_id; ErrNoRows keeps today's minimal shape.

4. **LOW tracker-preview-config-read-cross-project-defect-disclosure**
   (routes_tracker.go:165): config/trackers/preview renders ANY
   project's defect under a config:read global route. FIX: after
   LoadDefect, non-AllProjects principals need GrantsIn(defect.
   ProjectID, defects:read); refuse with the same 404 shape.

5. **Re-check against current source** (run-3 families, possibly
   moot): ipratelimiter unbounded bucket cardinality (auth/
   middleware.go:136); async export standing-boundary drop
   (routes_query.go:374); SSE replay hidden-run frames
   (routes_live.go:136); triage write-plane standing-boundary bypass
   (routes_triage.go:222). Each: verify current source; if still
   present, fix with the same adversarial-test discipline; if moot,
   record why (commit message + spec tick).

## Discipline (the security law)

Per finding: adversarial regression tests (the audit records carry
the cases), the byte-identical no-leak refusal shapes (404s, never
distinct errors), and cross-project assertions on BYTES not just
status. Read each FINDINGS-DETAIL record fully before fixing - the
demonstrated repro paths are the test blueprints.

## Zone

internal/auth/pat.go (+tests), internal/server/{routes_users,
routes_notify,routes_triage,routes_tracker,routes_query,routes_live}
.go (+tests). NOT: internal/plugin, plugins/, internal/importfmt
(the platform lane's uncommitted WIP sits there - hands off).

## Re-audit

After review + commit, audit-runner re-runs the scoped audit.
