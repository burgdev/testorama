# Scheduling: planned jobs (imports, re-imports, planned runs)

## Why

User-approved gap #3: nightly planned runs, scheduled URL re-imports,
maintenance windows — on the existing jobs registry (which already runs
gc/audit-prune/quota on anchors + intervals).

## What changes

- Cron-ish schedule entity (project-scoped): name, cron or
  every-N+anchor, action (URL import {url, format?, ref?} today's UP-ref
  convergence makes re-imports natural; test-plan execution rides the
  future manual-testing change), enabled, last/next run, audit.
- Job registry gains the schedule job type; a scheduler tick enqueues
  the action as the EXISTING job shapes (remote-import job etc.) — no
  new execution paths.
- Failure policy: consecutive-failure alert (rides add-notifications),
  catch-up (missed while down: run once vs skip — config, default skip).

## Impact

- Zones: jobs registry, server (schedules CRUD + UI later), docs.
  Small; rides the notifications wave (alerting synergy).
