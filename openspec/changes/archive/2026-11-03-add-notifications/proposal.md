# Notifications: run events to people (channels via plugins)

## Why

User-approved gap #2: run finished / new defect / gate violated → email,
Slack/Teams, webhook — routed per user/group. Tracker webhooks exist;
people-facing notification routing does not.

## What changes

- Core: a small notification ROUTER only — event sources (testrun
  finished w/ verdict+counters, defect created/linked/resolved, quality-
  gate outcome) × subscriptions (per user, per group, per project;
  filterable: "only verdict != passed", "newFails > 0"). Digest option
  (immediate | per-run | daily).
- CHANNELS ARE PLUGINS, not core (the user's plugin-first principle):
  the plugin system gains an EVENT hook (run/defect/gate events pushed
  to subscribed plugins); email/Slack/Teams adapters ship as first-party
  plugins calling back via the API. Core carries zero channel logic.
- Quiet hours + per-user mute; every sent notification audited.

## Impact

- Zones: plugin system (event hook — the async-202 worker seam's
  sibling), server (router + subscriptions CRUD), first-party plugin
  examples (email SMTP minimal; Slack webhook). UI later (Settings).
