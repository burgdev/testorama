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
case-insensitively. `base_url` must be an **absolute http(s) URL** — see
[Security posture](#6-security-posture) — and is validated the same way
at both definition layers.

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

## 6. Security posture

The outbound lane speaks to where your issues live, and `base_url` is
part of that surface — a definition an authenticated `config:write`
caller saves decides which host the server dials. Two gates apply:

**Scheme gate (always on).** `base_url` must be an absolute `http(s)`
URL with a host. `javascript:`, `data:`, `ftp:`, `file:` and
protocol-relative (`//host`) forms are refused **at save time** — at
both definition layers (a `trackers.yaml` entry fails the whole file,
an API body answers `400` naming the tracker). This is the same
http(s)-only family the [link-template](link-templates.md) scheme gate
enforces for rendered URLs.

**Netguard (opt-in).** Private tracker targets are *legitimate by
default*: on-prem Jira Data Center lives at `10.x`/`192.168.x`/loopback
addresses, so Testorama does not deny them out of the box. Deployments
whose trackers are all cloud-hosted can opt into the SSRF netguard —
the same guard remote imports default to — for the tracker lane:

```toml
# testorama.toml
[trackers]
netguard = true
```

With `netguard = true` every outbound tracker fetch routes through the
guard: private destinations (loopback, RFC1918, link-local including
cloud metadata, ULA, CGNAT …) refuse **at dial time**, DNS is resolved
and every address checked before connecting (no rebinding window), and
redirects stay same-host with no https→http downgrade. Refused jobs
fail visibly with a `netguard:` reason in `last_error` and stay
retryable — flip the knob off (restart to apply) and they recover.

> **Choosing it is choosing cloud-only.** The knob deliberately breaks
> on-prem trackers: an operator setting `netguard = true` is asserting
> "every tracker base_url is public" — a private `base_url` (including
> one someone later saves through the API) refuses from then on. Treat
> it as a hardening tripwire against `config:write` holders pointing
> the sync at internal addresses, not as a compatibility setting.

The threat model in one sentence: an authenticated caller with tracker
write access can aim the server's outbound HTTP at a host of their
choosing — the scheme gate keeps that surface HTTP(S)-only, and
`trackers.netguard` lets an operator additionally pin it to public
destinations. Secrets (tokens) never ride `base_url`; they stay in
`trackers.yaml` / `TESTORAMA_TRACKER_*` env.

## 7. Defect state drives the `unstable` verdict

A run's verdict is derived from its failures and their defect knowledge
(the same state this page's two directions keep in sync):

- **`passed`** — zero failing results (`failed` or `broken`); an empty run
  finished honestly is passed, and `skipped` never counts.
- **`unstable`** — failures exist and *every* fail links to an **open**
  defect (`new` or `known`; a result-level attachment or a case-level
  link both count).
- **`failed`** — at least one *unknown* fail: no defect link, or links
  only to resolved/closed defects (`fixed` / `verified` / `invalid`).

`broken` counts as a fail. The verdict and the `knownFails` / `newFails`
counters are **snapshotted at the finish transition** — defect state at
that exact moment, never rewritten afterwards (closing an issue later
does not repaint history). Current reads add a live
`knownFailsResolvedSince` badge (fails whose defects closed after the
snapshot) without touching the stored values — that is this page's
inbound webhook `closed → fixed` mapping becoming visible on old runs.

Field reference — rows, RSQL `verdict==unstable` / `known_fails` /
`new_fails`, SSE `testrun.finished` payloads, report-status JSON — in the
[HTTP API reference](../reference/index.md).
