## Why

Tracker adapters (docs/specs/12) on top of the CORE triage/defect workflows that
add-triage-defects now owns (change-set review split): the adapter contract with bundled
GitLab and GitHub adapters, tracker sync, and the notifier plugin.

## What Changes

Tracker-adapter plugin interfaces (search/create/read/updateState), bundled
tracker-gitlab + tracker-github sidecars, marker round-trip matching, webhook-first/
poll-open-only sync with state mapping into the (existing) defect state machine, and the
notifier plugin (Slack/Teams).

## Capabilities

### New Capabilities
- `issue-tracking`: defect model, triage, adapters, sync, prefill links
