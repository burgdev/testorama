# Tracker integrations: GitHub/Jira issue sync with webhooks, zero new dependencies

## Why

Tracker integrations (docs/specs/12) on top of the landed triage/defect
workflows (add-triage-defects): file confirmed defects as issues on GitHub
or Jira, keep both directions in sync, and never let a tracker outage
disturb triage.

## What Changes

Server-side tracker adapters (internal/tracker, stdlib net/http — no new
dependencies, no sidecar binaries): layered tracker definitions
(trackers.yaml locked layer + API-managed rows, mirrors links.yaml),
per-defect issue creation rendered through the shared template engine
({defect.*}/{testrun.*}/{var.*}, marker round-trip), a two-way sync
(create-on-transition, comment/close on transition; signature-verified,
replay-deduped webhooks IN), the defect↔issue link-back, an async job
queue with visible failure status, server-held secrets, audit rows, and
state-snapshot sections for definitions + mappings.

## Capabilities

### New Capabilities
- `issue-tracking`: defect model, triage, adapters, sync, prefill links
