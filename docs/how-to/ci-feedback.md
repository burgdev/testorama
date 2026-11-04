# Post CI feedback from run verdicts

How to close the block-the-merge loop: when a test run finishes, its
verdict (and the [quality-gate](quality-gates.md) outcome) posts back
to the VCS — GitHub check runs with one annotation per violated gate
rule, GitLab commit statuses with the verdict disclosed. The poster is
a first-party plugin (`plugins/examples/ci-feedback`): it rides the
[notification router](notifications.md) for events, reads the run
through the public API with a **read-only** key, and never writes to
Testorama — a failing CI post can never mutate a run, structurally.

| Verdict | GitHub check run | GitLab status |
| --- | --- | --- |
| `passed` | `success` | `success` |
| `unstable` | `neutral` (default) — configurable to `success` or `failure`, globally or per project | `success`, description discloses the known-fail count (`failure` policy → `failed`) |
| `failed` | `failure` | `failed` |
| gate violated | annotations: one per violated rule (`failure` level when the check failed, `warning` when the gate was report-only), anchored at `testorama/gate-policy` line = rule index + 1 | description names the violation count |

A run whose policy **downgrades** a passing verdict (the gate policy's
opt-in `downgrade: true`) presents `failed` in the finish payload and
posts `failure` like any failed run — whether a verdict blocks is
core's recorded decision; this plugin only renders it. The check-run
summary always carries the counters, the gate outcome (with every
truncation disclosed) and a deep link to the run view.

## 1. The plugin's key

Create a dedicated key with **`testruns:read` only** — that single
scope is the report-only guarantee:

```sh
curl -X POST "$API/api/v1/admin/keys" \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
  -d '{"name": "ci-feedback", "scopes": ["testruns:read"]}'
```

The token returns exactly once — it goes straight into the credential
below, never into the manifest or the environment (the [plugins
secrets policy](plugins.md)).

## 2. The credential and the plugin

[Build the plugin](https://github.com/burgdev/testorama/blob/main/plugins/examples/ci-feedback/README.md)
into your plugins dir, then declare it in `plugins.yaml` (config dir,
0600 — the email-channel pattern). At least one CI token arms its
poster:

```yaml
enabled: true
dir: /var/lib/testorama/plugins
plugins:
  - id: testorama.ci-feedback
    credential: ci-feedback
credentials:
  ci-feedback:
    api_url: http://127.0.0.1:8080   # the API to read + the deep-link origin
    api_key: tor_…                   # the dedicated key
    github_token: ghs_…              # GitHub App installation token or PAT (repo scope)
    github_api_url: https://api.github.com   # GitHub Enterprise override
    gitlab_token: glpat-…            # GitLab token (api scope, Developer+)
    gitlab_api_url: https://gitlab.com/api/v4
    unstable: "neutral"              # neutral | success | failure
    max_transport_attempts: "5"      # per run+target, then honest give-up
    project.payroll.github_repo: "acme/payroll"   # pin the target
    project.payroll.unstable: "failure"           # unstable blocks payroll
    project.staging.enabled: "false"              # per-project kill switch
```

Tokens travel only in request headers, never in URLs or log lines.
Unknown keys and malformed values reject the whole credential — the
plugin reports `degraded` health and refuses deliveries with the
reason. A typo'd setting must never read as "poster off".

## 3. The commit association

The plugin anchors every post on the run's commit, resolved from the
run's **properties** — `environment.properties` inside the uploaded
results dir (first hit wins, case-insensitive):

| What | Keys | Shape |
| --- | --- | --- |
| commit sha | `git_sha`, `GIT_SHA`, `GITHUB_SHA`, `CI_COMMIT_SHA` | full 40/64-hex (short shas refuse) |
| GitHub repo | `git_repo`, `GIT_REPO`, `GITHUB_REPOSITORY` | `owner/name` |
| GitLab project | `gitlab_project`, `GITLAB_PROJECT`, `CI_PROJECT_PATH` | project path (may nest) |

For example, in GitHub Actions:

```yaml
- name: Upload test results
  uses: your-org/testorama/.github/actions/upload@main
  env:
    TESTORAMA_API_KEY: ${{ secrets.TESTORAMA_API_KEY }}
  # and write environment.properties with the commit context:
  #   git_sha=$GITHUB_SHA
  #   git_repo=$GITHUB_REPOSITORY
```

A per-project `github_repo` / `gitlab_project` override wins over the
properties and **pins the target** — the lock against a hostile run
property steering posts at an arbitrary repo of the token. Override
values must not be empty (an empty value is rejected at validation —
it would silently disable the lock); unset the key to fall back to
run properties. A run without a resolvable repo or sha **refuses the
delivery** (`accepted: false` — audited as a failed delivery naming
the reason, which is the operator signal; the router is never blocked
and the run is never mutated): CI feedback only posts what it can
honestly anchor.

## 4. The event feed

The plugin receives events through the notification router like any
channel — one admin-plane subscription:

```sh
curl -X POST "$API/api/v1/notifications" \
  -H "Authorization: Bearer $ADMIN_KEY" -H "Content-Type: application/json" \
  -d '{"audience": "project:payroll", "eventType": "*",
       "channel": "testorama.ci-feedback", "digest": "immediate"}'
```

`eventType: "*"` is safe (the manifest subscribes every routable type;
the plugin acts only on `testrun.finished`, which carries the verdict,
the counters and the gate block in one payload).

## Delivery semantics (nothing is lost silently)

Deliveries are at-least-once; the plugin is idempotent three ways: by
event id, by per-(run, target) evidence, and by an **existence probe**
against the CI API (check runs carry `external_id: testorama:<runId>`;
GitLab statuses carry a **run-unique name** —
`<status_name>/<runId>` — so a re-run on the same commit, or a second
project posting to the same repo, always posts its own verdict) — a
replay, even across a crash between post and state save, never
double-posts. The probe follows the CI API's Link-header pagination,
bounded at 10 pages (1000 same-name entries per commit); beyond that
pathological bound a crash-recovery replay may post a duplicate — the
disclosed residual.

- A transport-class CI failure (unreachable, 5xx, rate limit) answers
  as a protocol error: the router **holds its cursor** and redelivers —
  each redelivery is one more attempt. When the CI API sends backoff
  guidance (`Retry-After`, rate-limit counters on a rate-limited 403
  or a 429), it is folded into the held error the router audits — the
  cadence stays the router's, the evidence is not dropped.
- After `max_transport_attempts` the plugin **gives up honestly**: a
  terminal refusal (audited as a failed delivery) naming the last
  error, recorded so replays stay no-ops. The lane never blocks
  forever on a dead CI.
- A terminal CI refusal (401/403 bad token, 404 unknown repo or sha,
  422 bad shape) never retries — refused at once, audited.

## Where things surface

- **Your VCS**: the check run on the commit (name `testorama` by
  default — set it in the branch protection / required checks) and/or
  the GitLab commit status (name `<status_name>/<runId>`, one per
  Testorama run — e.g. `testorama/run-abc123`).
- **Audit log** (`GET /api/v1/admin/audit`): `notify.sent` /
  `notify.refused` / `notify.failed` rows per delivery — the give-up
  and terminal refusals are the operator signals.
- **Plugin status** (`GET /api/v1/plugins/testorama.ci-feedback`):
  state, health, last error; health goes `degraded` when the
  credential is missing, rejected, or carries no CI token.
- **Post evidence**: one JSON file (default `<plugin
  dir>/state.json`), written atomically per delivery. Losing it only
  forgets the shortcut — the probe re-derives posted runs from the CI
  API.
