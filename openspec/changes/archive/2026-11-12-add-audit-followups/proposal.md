# Proposal: add-audit-followups (the deferred hardening residuals)

## Why (owner ruling, verbatim)

> "Yrs, also do all other follow ups and improvements.."

The landed reviews recorded residuals as non-blocking; the owner has now
approved clearing them.

## What changes

1. **Audit noise**: the state-snapshot scheduler audits job.run every
   ~15s (~5.6k rows/day, clock-driven) — stop auditing no-op scheduler
   passes (due=0/fired=0), or upsert a per-job last-run status row and
   keep job.run audits for failures and manual runs only. Confirm
   audit-prune bounds the rest.
2. **The finisher claim race** (the upload-lease review's note): the
   staleness finisher guards on lifecycle='live' but not on staleness —
   repeat the staleness predicate in the claim UPDATE so a lease/heartbeat
   refresh landing between the stale SELECT and the claim cannot produce
   a spurious timeout finish (the same race exists for heartbeats today).
3. **The other Def(name) instance-wide lookups** (the audit-4 round-2
   residual): routes_defect_issues.go:329, tracker/webhook.go:203,
   tracker/plane.go:703 — scope each to the caller's org (the landed
   Effective(s.org(r)) pattern) or prove it safe per site.
4. **Rebind sweep repo-wide**: the extended sweep covers triage, orgs,
   query, auth, reports, db — extend the AST probe pattern to every
   package executing raw SQL (the class stays closed for future files).

## Impact

internal/ops/audit paths, internal/live/finisher.go, the tracker/defect
routes, the sweep test. All adversarial regressions (the no-op audit
count law; the claim-race window pinned with a interleaved refresh; the
scoped lookups byte-identical to ghost twins).
