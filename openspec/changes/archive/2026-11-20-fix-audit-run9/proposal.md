# The run-9 audit findings: one MED org gate, three LOW edges

## Why (the audit runner, RUN-9, 2026-11-20; all 13 run-8 records
## verified FIXED; the convergence trend holds — 0 HIGH this wave)

1. MED — the tracker webhook's mapped-link lane is org-blind after
   tracker-name reuse (routes_tracker.go:374 -> tracker/webhook.go:258
   -> store.go:392): LinkByIssue matches (tracker, issue_key) only; a
   foreign org reusing a released name can drive TouchLinkState,
   triage.Transition, and defectNote on the FIRST org's defects. The
   org gate exists only in the link==nil adoption branch
   (webhook.go:277-293). Also the opener: DeleteAPI releases the
   global name PK but leaves tracker_issues rows behind.
2. LOW — denyAudit drops the tenant stamp (auth/middleware.go:334).
3. LOW — the SSE testrun topic seam is org-blind
   (auth/middleware.go:606; the run-3 replay finding's sibling).
4. LOW — the messages/traces dictionary carries no GC quota
   (migrations 00044 + ingest/service.go:1858; the unbounded-dictionary
   class).

## What Changes

The org gate extended into the webhook's mapped lane (+ the
name-reuse opener closed or gated), the tenant stamp on the deny
path, the SSE topic org scope, and the dictionary quota — each
red-first with adversarial tests (the security-critical law).
