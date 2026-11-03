# Tasks — add-scheduling

## 1. Entity + cadence engine (internal/schedule)

- [x] 1.1 Migration 00022: `schedules` (project-scoped, UNIQUE
      (project_id, name), cron/every_ms+anchor, JSON action, enabled,
      last/next run, last_outcome, consecutive_failures, pending_job +
      pending_since, timestamps) + due/list indexes
- [x] 1.2 5-field cron engine: parse (steps/ranges/lists, vixie
      dom-or-dow, 0/7 Sunday) + field-wise Next (Feb-29 walk, degenerate
      → zero time) — no new dependency
- [x] 1.3 Validation (cadence XOR, every floor 1 m, anchor shape,
      action type/url/ref rules) + NextRun (cron / every /
      anchored-every) + Period (catch-up distance)
- [x] 1.4 Env knobs: TESTORAMA_SCHEDULE_CATCHUP (skip | run-once,
      default skip), TESTORAMA_SCHEDULE_ALERT_AFTER (default 3, 0
      disables)

## 2. Store + tick (internal/schedule)

- [x] 2.1 Store: CRUD (unique-name → ErrNameExists), SetEnabled
      (enable recomputes slot + resets streak), Due (pending rows
      settle even when disabled), RecordFire/RecordSettle,
      ImportOutcome (the durable jobs-table read)
- [x] 2.2 Scheduler tick: settle-first (ok resets / error+interrupted+
      never-claimed bump, 15 min grace), fire-second (no fire behind a
      pending job, stable slot advance, catch-up skip/run-once),
      schedule.fire/skipped/settle audit rows, schedule.failed outbox
      event at/beyond the threshold

## 3. Server + auth (internal/server, internal/auth)

- [x] 3.1 routes_schedules.go: CRUD + enable/disable handlers, the
      fire hook reusing the remote-import enqueue (fire-time view/cred
      re-resolution, cheap SSRF pre-check, accepted-audit ownership
      row, RunOnce goroutine) — NO new execution path
- [x] 3.2 Registry lane: schedule.tick (30 s, RunOnStart) — lazy start
      on first create, boot re-arm when rows exist (the notifyPlane
      pattern); RunScheduleTick drives the leased lane for tests
- [x] 3.3 Auth specs: schedules:read|write on the 7 routes;
      schedules:write in the maintainer bundle (decision: the
      imports:write sensitivity class)
- [x] 3.4 schedule.failed joins the notify subscribable set
      (notify/model.go + plugin/manifest.go — the two-declaration wire
      contract)
- [x] 3.5 OpenAPI: 7 route entries + ScheduleBody/ScheduleAction/
      Schedule/ScheduleList schemas; artifact regenerated

## 4. Tests + docs

- [x] 4.1 internal/schedule: cron matrix (vixie, Sunday 0/7, Feb-29,
      degenerate), validation, next-run (every/anchored/cron), env
      knobs; tick suite against a stub enqueue — on-time fire, settle
      ok/error/interrupted/running-waits, catch-up skip + run-once,
      disabled-not-fired-but-settles, enqueue-refused counts
- [x] 4.2 internal/server IT: CRUD matrix over the wire (validation
      400s, 409 duplicate, list next-run, update/enable/disable/
      delete), scope posture (viewer read key, editor 403, maintainer
      201, explicit-scope key), the REAL fire path against the stub
      report host through the leased tick lane (import done → settle
      ok, slot advanced, audit rows), failure streak to threshold +
      schedule.failed outbox payload, enqueue refused (SSRF default
      deny) counts immediately
- [x] 4.3 Docs: how-to page (cadence table, scope posture, scheduler
      behavior, env knobs) + zensical nav entry
