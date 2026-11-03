# Schedule recurring imports

Planned runs without a cron daemon in your CI (openspec
`add-scheduling`): a **schedule** is a project-scoped entity that fires
a URL re-import on its own cadence — nightly re-imports of a published
report, periodic syncs of an artifact directory, maintenance-window
pulls. The scheduler runs inside `testorama serve` (the worker role) as
one DB-leased registry job (`schedule.tick`, every 30 s): a second
serve against the same database never double-fires, and no external
cron is required.

Every fire goes through the **same remote-import job** the
[`POST /remote-import`](remote-import.md) route enqueues — same formats,
same SSRF guard, same idempotent ingest, same job status route. A
schedule introduces no new execution path; it only decides *when*.

## Create a schedule

```console
$ curl -X POST http://localhost:8080/api/v1/projects/payments/schedules \
    -H "Authorization: Bearer $TOKEN" -d '{
      "name": "nightly-report",
      "every": "24h",
      "anchor": "02:00",
      "action": {
        "type": "import",
        "url": "https://ci.example.test/artifacts/payments/last/"
      }
    }'
```

The cadence is one of:

| Shape | Fields | Meaning |
|---|---|---|
| Cron | `"cron": "*/30 9-17 * * 1-5"` | 5-field cron, **local time** (minute hour day-of-month month day-of-week; `0` and `7` are both Sunday) |
| Every-N | `"every": "6h"` | fires every interval; the first run is one interval after create |
| Every-N anchored | `"every": "24h", "anchor": "02:00"` | the maintenance-window shape: the first run lands on the next `02:00`, later runs every interval after that slot |

The action is today exactly the URL import: `url` (absolute `http(s)`,
no user info), optional `format` (skip classification), optional `ref`
(the testRun identity — resolve-or-create, same as the CLI's
`--testrun-ref`; without one the job derives it from the report's
executor context or assigns `UP-<8hex>` from the URL), optional **Convergence consequence:** a stable URL with re-published content converges every fire onto ONE growing run (the same UP ref). Set ref per build - or publish per-build URLs - when you want distinct runs per fire.
`credential` (a **name** reference into `imports.yaml` — raw secrets in
the request are refused) and optional `finish` (default `true`: a URL
import is a complete snapshot).

Test-plan execution and other action types arrive with the
manual-testing change; the `type` field future-proofs the shape.

## Manage schedules

| Route | What |
|---|---|
| `GET …/schedules` | list with `nextRunAt` (reads ride `read:*`) |
| `GET …/schedules/{id}` | one row: last/next run, `lastOutcome`, failure streak, the in-flight import's status URL |
| `PUT …/schedules/{id}` | update (full replace; next run recomputed, failure streak reset) |
| `DELETE …/schedules/{id}` | delete |
| `POST …/schedules/{id}/enable` \| `/disable` | flip without a full PUT |

Writes need the `schedules:write` scope — the **maintainer** bundle
(a schedule fires server-side fetches with server-held credentials on
its own cadence: the `imports:write` sensitivity class). Viewers read
via `read:*`; an editor cannot arm one.

Enabling recomputes the next slot from *now* — a long-disabled schedule
owes no catch-up for its disabled span — and resets the failure streak.
Disabling keeps an in-flight import settling normally.

## What the scheduler does while you sleep

- **Fires** each due slot (within ~30 s of its time) by enqueueing the
  remote-import job; the row's `pendingJob` (+ `pendingStatusUrl`)
  points at it while it runs. A slow import **blocks its schedule's
  next slot** — never piles a second job behind itself.
- **Settles** the fired import from its durable jobs-table outcome:
  `ok` resets the failure streak, `error` (or an interrupted run, or a
  fire that never started) bumps it. Every fire, skip and settle is
  audited (`schedule.fire` / `schedule.skipped` / `schedule.settle`,
  actor `system`).
- **Alerts** when the streak reaches the threshold (default 3): one
  `schedule.failed` event per failed fire at/beyond it, project-scoped
  — subscribe to it on the
  [notifications](notifications.md) plane (`schedule.failed` in the
  event-type list) and the router carries it to your channel like any
  other event.
- **Catches up honestly**: a slot missed while the server was down
  (more than a whole period stale) follows the deployment policy —
  `skip` (default: wait for the next future slot) or `run-once`
  (exactly one fire at the first tick after boot, never a burst
  replay). Never a queue of missed fires replaying in a stampede.

## Deployment knobs

| Env | Default | Meaning |
|---|---|---|
| `TESTORAMA_SCHEDULE_CATCHUP` | `skip` | `skip` \| `run-once` — the missed-while-down policy |
| `TESTORAMA_SCHEDULE_ALERT_AFTER` | `3` | consecutive-failure threshold for the `schedule.failed` event (`0` disables) |

The tick lane starts with the first schedule you create (a deployment
with none keeps the jobs table untouched) and re-arms at boot when rows
exist.

Cadence notes: */N in the day fields counts as day-restricted (dom-OR-dow per crontab(5), not vixie binary AND); a local-time slot inside a spring-forward gap (e.g. 02:30) never fires that day - fall-back fires once at the first wall-clock occurrence.
