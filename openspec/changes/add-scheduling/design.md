# Design — add-scheduling

## S1 — The entity: one row, two cadence shapes, a typed action doc

`schedules` (migration 00022) is project-scoped with a
`(project_id, name)` uniqueness. Cadence is **cron OR every-N(+anchor)**
— exactly one is set (`cron` text vs `every_ms` bigint; `anchor` is the
optional `HH:MM` local wall-clock with every-N, the spec-09
maintenance-window semantics the gc anchor already uses). The action is
a JSON doc `{type, url, format?, ref?, credential?, finish?}` with
exactly one type today: `import` — the same fields the project-scoped
remote-import enqueue accepts. `next_run_at` is PERSISTED, which is
what makes downtime detectable (a stale slot) rather than invisible.

Cron is a self-contained 5-field engine (`internal/schedule/cron.go`,
local time, vixie day semantics — dom-or-dow when both restricted, `0`
and `7` both Sunday, steps/ranges/lists, Feb-29 walks, degenerate
expressions yield zero-time not a hang). No new dependency.

## S2 — The tick: settle-first, fire-second, never pile up

The scheduler pass is one jobs-registry job (`schedule.tick`, 30 s
cadence, DB-leased single writer — it joins gc / audit-prune / quota /
notify.route / notify.digest.daily). Per due row:

1. **Settle** the pending fire from the DURABLE jobs-table row (never
   in-memory state — cross-process by construction): `ok` resets the
   streak; `error`, an expired lease with no outcome (interrupted), or
   a fire never claimed (grace: 15 min) bump it. The alert threshold
   (default 3, env) emits a `schedule.failed` outbox event per failed
   fire at/beyond it — project-scoped, payload carries the schedule,
   action and streak; it joined the notify subscribable set, so
   subscriptions match it like any other event.
2. **Fire** the due slot — only when nothing is pending (a slow import
   blocks its schedule's next slot; it never double-fires behind
   itself). Catch-up: a slot more than a whole period stale was missed
   while down; the policy (skip | run-once, default skip) decides, and
   either way the slot advances past now — no burst replay.

The fire path enqueues the EXISTING remote-import job shape
(`fireScheduleImport` in routes_schedules.go reuses importsPlane +
`runRemoteImport` + the off-request RunOnce goroutine + the
`remote-import.accepted` ownership audit row that binds the status
route). No new execution path exists; the schedule only decides when.

## S3 — Concurrency: the lease is the only writer

Ticks run exclusively through the registry's DB lease; the background
loop and any manual `RunScheduleTick` (the exported test/embedder
drive) serialize on it. The enqueue's own goroutine is the
remote-import lane's existing pattern (lease + heartbeat + RemoveJob).

## S4 — API surface and scopes

CRUD + enable/disable under `/api/v1/projects/{p}/schedules`, list
carrying next-run. Reads ride `schedules:read` (covered by `read:*`);
writes carry `schedules:write`, placed in the **maintainer** bundle: a
schedule arms server-side fetches with server-held credentials on its
own cadence — the imports:write sensitivity class, not an editor-plane
save. Enable recomputes the slot from now (no catch-up for the disabled
span) and resets the streak; disable keeps an in-flight import
settling (the Due read includes pending rows regardless of enabled).

## Decisions where the proposal was silent

- **Failure accounting is settle-time**: a fire "succeeds" when the
  import finishes ok; the enqueue itself failing (SSRF refusal,
  removed credential) counts immediately with no pending job.
- **Alert cadence**: one event per failed fire at/beyond the threshold
  (not only at the crossing) — a nightly import failing for a week
  emits one event per failed night, not one total.
- **Update semantics**: PUT is a full replace; next-run recomputes from
  now, the streak resets (the operator changed something), an in-flight
  pending fire survives the edit and still settles.
- **A slow import delays its schedule** rather than stacking a second
  job — the honest trade for never stampeding a wedged source.
- **Duration rendering**: whole hours/minutes render compactly
  (`24h`, `90m`), not Go's `24h0m0s`.
