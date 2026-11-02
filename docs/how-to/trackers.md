# Connect issue trackers

Wire defects to where the work actually happens: **GitHub Issues** and
**Jira**. When a triaged defect is confirmed, Testorama files the issue
itself (title/body rendered from templates, a defect marker embedded for
round-tripping), links it back on the defect, and keeps both directions in
sync — defect transitions create/comment/close the tracker issue, and
verified tracker webhooks move the defect back (issue closed → defect
fixed, mutes lift).

Tracker failures never break triage: every outbound call runs on an async
queue whose failures are **visible job status**, not failed triage actions.

## 1. Define a tracker

Trackers are layered like link templates: `trackers.yaml` in the config
dir is the **locked layer** owned by the deployment (it may carry
secrets), the API-managed layer is editable at `PUT /api/v1/config/trackers`
(admin `config:write`). A same-named file entry always wins — API writes
naming it refuse with `409`.

```yaml
# config/trackers.yaml
- name: gh-main
  type: github                 # github | jira
  repo: acme/app               # github: owner/repo
  token: ghp_…                 # secret — file/env only, never via API
  webhook_secret: whsec_…      # secret — signs inbound webhooks
  projects: [shop]             # optional allowlist; empty = all projects
  issue_title: "[{defect.category}] {defect.title}"
  issue_body: |
    Defect {defect.id}: {defect.title}

    Latest failing run: {testrun.title|default:-} ({testrun.id|default:-})
    {testrun.url}
  labels: [testorama]
  create_on: known             # defect state that triggers issue creation
  close_map: {fixed: closed, verified: closed, invalid: closed}
  state_map: {closed: fixed, reopened: known}
  timeout_ms: 10000            # per-call timeout
  rate_per_min: 60             # per-tracker call pacing
```

Jira trackers use `project: QA` (the key issues file under) and
`base_url: https://jira.example.com` instead of `repo`; issue states in
`close_map` are Jira **transition names** (`Done`, `Won't Do`), matched
case-insensitively.

**Jira auth**: Testorama sends `Authorization: Bearer <token>`. That is
what current Jira Cloud (2024+) API tokens and Data Center **personal
access tokens** expect; the classic `email:api_token` HTTP Basic scheme
is not used and returns `401` on modern Cloud instances.

**Secrets** never cross the API: `PUT` bodies carrying `token` /
`webhook_secret` (or any secret-shaped field) refuse with `400`. Rotate
without touching the git surface via env — env beats the file:

```sh
TESTORAMA_TRACKER_GH_MAIN_TOKEN=ghp_…
TESTORAMA_TRACKER_GH_MAIN_WEBHOOK_SECRET=whsec_…
```

Listing (`GET /api/v1/config/trackers`) shows every definition with
`has_token` / `has_webhook_secret` flags — never values.

## 2. Templates

Issue bodies, titles and transition comments render through the same
engine as link templates (`docs/how-to/link-templates.md`), in **text
mode** (no percent-encoding) with three namespaces:

| Namespace | Keys |
|---|---|
| `{defect.*}` | `id`, `title`, `state`, `category`, `fingerprint`, `message`, `occurrences`, `from_state`, `to_state`, `url` |
| `{testrun.*}` | `id`, `title`, `external_ref`, `url` — the defect's latest failing run |
| `{var.*}` | template variables (locked wins, as everywhere) |

Filters (`first_line`, `truncate:N`, `default:S`, …) work as usual. The
defect marker `<!-- testorama-defect:{id} -->` is **mandatory** in issue
bodies — it is what matches a human-filed issue back to its defect — and
is appended automatically when a template leaves it out. Preview a
render against a real defect before saving:

```sh
curl -X POST /api/v1/config/trackers/preview -d '{
  "name": "gh-main", "defect_id": "<defect-id>"}'
# → {"title": "[product] …", "body": "…", "missing": []}
```

## 3. The outbound direction (defect → tracker)

An event tailer watches defect state changes and enqueues per-tracker
jobs (create is idempotent; comment/close dedupe on the event id, so
worker replays never double-post):

| Defect transition | Effect |
|---|---|
| reaches `create_on` (default `known`) | **create** the issue, link it back |
| reaches a `close_map` state (`fixed`…) | **close** the issue (Jira: run the mapped transition) |
| any other transition (e.g. reopened) | **comment** on the issue |

The triager can also file on demand:

```sh
curl -X POST /api/v1/projects/shop/defects/{id}/issues \
     -H "Authorization: Bearer $KEY" -d '{"tracker": "gh-main"}'
# 202 {"data": {"job": "…", "status": "pending"}}
```

The link-back is part of the defect surface:

```sh
curl /api/v1/projects/shop/defects/{id}/issues
# {"data": {"issues": [{"tracker": "gh-main", "issueKey": "42",
#                       "issueUrl": "https://github.com/acme/app/issues/42", …}]}}
```

Queue health (any triager with `tracker:read`):

```sh
curl "/api/v1/projects/shop/trackers/gh-main/jobs?state=failed"
# {"data": {"jobs": [{"op": "create_issue", "state": "failed",
#                     "lastError": "tracker gh-main: HTTP 502: …", …}]}}
```

Failed jobs retry with backoff (8 attempts); a tracker outage slows
nothing in triage — confirm/transition/mute all keep working.
**Terminal 4xx errors do not retry**: a 401/403/404 (anything but 408 or
429 — those are transient) fails identically on every attempt, so the
job parks immediately with the HTTP status in `lastError` and stops
consuming attempts.

**Delivery semantics are at-least-once.** Creates are idempotent through
the defect↔issue mapping, and comment/close dedupe on the source event
id — but a crash between the tracker call and the mapping write (a rare
~milliseconds window, after which the stale job requeues) can file a
duplicate issue on the tracker. Queue history is bounded: done jobs are
pruned after 7 days and webhook dedupe rows after 30 days by a periodic
sweep (pending/failed jobs and recent rows are never touched).

## 4. The inbound direction (tracker → defect)

Point the tracker's webhooks at:

```text
POST /api/v1/trackers/{name}/webhook
```

- **GitHub**: native `issues` + `issue_comment` events; the delivery id
  dedupes redeliveries.
- **Jira**: `jira:issue_updated` / comment webhooks. Atlassian does not
  sign webhooks — front it with a proxy (or an automation rule) that
  adds the HMAC header.

Both are verified with the same scheme the GitHub sender uses:

```text
X-Hub-Signature-256: sha256=<hex HMAC-SHA256 of the raw body>
```

No webhook secret configured → the mount refuses unsigned traffic with
`401` (the signature **is** the auth — no API key needed on this route).
Replays answer `200 {"duplicate": true}` and apply nothing. Inbound
delivery is **at-least-once**: the dedupe row is only recorded after an
event applied successfully, so a transient failure mid-apply answers
`5xx` and the tracker's retry re-processes the event (a racing duplicate
may at worst double a note; state transitions stay machine-legal).

The mount is rate-limited **per source IP** (default 60 deliveries/min,
burst-sized) — the flood guard runs before the body is even read.
Beyond the budget deliveries answer `429` with `Retry-After: 60`;
legitimate retries land once capacity refills.

| Webhook event | Effect on the defect |
|---|---|
| comment on a mapped issue | a **note** in the defect's triage log |
| issue state change | mapped through `state_map` (`closed → fixed`, `reopened → known`); illegal hops land as notes |
| issue a human filed through a [prefill link](link-templates.md) | adopted via the defect marker (the **last** marker in the body wins — quoted or forged markers earlier in untrusted text never redirect adoption), then handled like any mapped issue |

## 5. Scopes

| Scope | Grants |
|---|---|
| `tracker:read` (rides `read:*`) | list project trackers, defect issues, job status |
| `tracker:write` | file issues on demand |
| `config:read` / `config:write` | tracker definitions (admin plane) |

State snapshots carry the API-managed definitions and the defect↔issue
mappings (`trackers`, `tracker_issues` sections) — see
[Back up and restore](backup-restore.md).
