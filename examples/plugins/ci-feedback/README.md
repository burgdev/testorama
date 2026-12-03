# CI feedback plugin

First-party CI feedback plugin ([add-ci-feedback]): closes the
block-the-merge loop. When a test run finishes, its verdict (and the
quality-gate outcome) posts back to the VCS — GitHub check runs
(violated gate rules become annotations; the summary carries the
counters and a deep link to the run view) and GitLab commit statuses.
The host routes the events; this plugin maps and posts. It is
**report-only, always**: it reads the run through the public API with a
read-only key and never writes to Testorama — a failing CI post cannot
mutate the run, structurally.

## The mapping

| Presented verdict | GitHub check run | GitLab status |
| --- | --- | --- |
| `passed` | `success` | `success` |
| `unstable` | `neutral` by default (`unstable: neutral\|success\|failure`, global or per project) | `success`, description discloses the known-fail count (`failure` policy → `failed`) |
| `failed` | `failure` | `failed` |
| *(not finished — reserved)* | `queued` | `pending` |

A run whose policy downgrades a passing verdict (core's opt-in
`downgrade: true`) presents `failed` in the finish payload and maps to
`failure` like any failed run — the block-the-merge decision stays
core's; this plugin only renders it. A report-only violated gate keeps
the verdict's conclusion and adds **warning**-level annotations; when
the conclusion is `failure` the annotations are **failure**-level. One
annotation per violated rule: the "file" is the gate policy itself
(`testorama/gate-policy`, line = rule index + 1), the message is the
violation reason with the observed value. The Checks API caps
annotations at 50 and the event's detail lists at their own cap — both
truncations are disclosed in the summary.

## Commit association — conventional run properties

The plugin resolves the commit from the run's **properties**
(`environment.properties` in the uploaded results dir), first hit wins:

| What | Keys (in order) |
| --- | --- |
| commit sha (full 40/64-hex required) | `git_sha`, `GIT_SHA`, `GITHUB_SHA`, `CI_COMMIT_SHA` |
| GitHub repo (`owner/name` form) | `git_repo`, `GIT_REPO`, `GITHUB_REPOSITORY` |
| GitLab project (path, may nest) | `gitlab_project`, `GITLAB_PROJECT`, `CI_PROJECT_PATH` |

A per-project override pins the target and wins over properties:

```yaml
project.payroll.github_repo: "acme/payroll"    # also locks the target
project.payroll.gitlab_project: "acme/group/payroll"
```

An override value must not be empty — an empty `github_repo` /
`gitlab_project` is rejected at validation (it would silently
disable the lock); unset the key to fall back to run properties.

A run without a resolvable repo or sha **refuses the delivery**
(`accepted: false` — the router audits a failed delivery naming the
reason, which is the operator signal; never a hold, never a run
mutation): CI feedback only posts what it can honestly anchor.
Promoting these fields to first-class run columns is core-plane work
this change deliberately does not do.

## Configuration — a named credential, never the manifest

`plugins.yaml` (0600, config dir) references the credential by name;
the host pushes the values over the private stdio wire at spawn
(`config.deliver`):

```yaml
enabled: true
dir: /var/lib/testorama/plugins
plugins:
  - id: testorama.ci-feedback
    credential: ci-feedback
credentials:
  ci-feedback:
    api_url: http://127.0.0.1:8080   # the Testorama API to read (also the deep-link origin)
    api_key: tor_…                   # dedicated key (scopes below)
    github_token: ghs_…              # absent = GitHub poster off
    github_api_url: https://api.github.com   # GitHub Enterprise override
    github_check_name: testorama
    gitlab_token: glpat-…            # absent = GitLab poster off
    gitlab_api_url: https://gitlab.com/api/v4
    gitlab_status_name: testorama    # posts as testorama/<runId> (run-unique)
    unstable: "neutral"              # neutral | success | failure
    max_transport_attempts: "5"      # per run+target, then honest give-up
    enabled: "true"                  # global kill switch
    # state_path: /var/lib/testorama/ci-feedback-state.json
    #                                  # default: <plugin dir>/state.json
    project.payroll.github_repo: "acme/payroll"   # pin the target
    project.payroll.unstable: "failure"           # unstable blocks
    project.staging.enabled: "false"              # per-project kill switch
```

At least one of `github_token` / `gitlab_token` is required. Tokens
travel only in request headers, never in URLs or log lines.

The key needs **`testruns:read` only** — that is the structural
report-only guarantee (create it admin-issued/unrestricted, or scoped
to the projects it should read):

```sh
curl -X POST "$API/api/v1/admin/keys" -H "Authorization: Bearer $ADMIN" \
  -H "Content-Type: application/json" \
  -d '{"name": "ci-feedback", "scopes": ["testruns:read"]}'
```

Parsing is strict: unknown keys and malformed values reject the whole
credential (health goes `degraded`, deliveries are refused with the
reason) — a typo'd key name must never read as "poster off".

## Wiring the event feed

The plugin receives events through the notification router like any
channel (admin plane; `project:` audiences are always
visibility-allowed broadcasts):

```sh
curl -X POST "$API/api/v1/notifications" \
  -H "Authorization: Bearer $ADMIN_KEY" -H "Content-Type: application/json" \
  -d '{"audience": "project:payroll", "eventType": "*", "channel": "testorama.ci-feedback", "digest": "immediate"}'
```

`eventType: "*"` is safe: the manifest subscribes every routable type
and the plugin acknowledges-and-ignores everything except
`testrun.finished` (which carries the verdict, the counters and the
gate block in one payload — posting on `gate.outcome` too would
double-post every gated run).

## Delivery semantics

Deliveries are **at-least-once**; the plugin is idempotent by event id
AND per (run, target) evidence AND an existence probe against the CI
API (check runs carry `external_id: testorama:<runId>`; GitLab
statuses carry a **run-unique name** — `<status_name>/<runId>` — so a
re-run on the same commit, or a second project posting to the same
repo, always posts its own verdict instead of settling on the earlier
run's entry) — a replay, even across a crash between post and state
save, never double-posts. The probe follows the CI API's Link-header
pagination, bounded at 10 pages (1000 same-name entries per commit):
beyond that pathological bound the probe answers not-found and a
crash-recovery replay may post a duplicate — the honest residual,
disclosed here rather than hidden.

A transport-class CI failure (unreachable, 5xx, throttle) answers as a
protocol error — the router holds its cursor and redelivers; each
redelivery is one more attempt. When the CI API answers with backoff
guidance (a rate-limited 403 or a 429 carrying `Retry-After` /
rate-limit-remaining headers), that guidance is folded into the held
error the router audits — the retry cadence stays the router's, but
the "stop hammering" evidence the CI API sent is not dropped. After
`max_transport_attempts` the
plugin **gives up honestly**: the delivery is answered as a terminal
refusal (audited by the router as failed) naming the last error, and
the give-up is recorded so replays stay no-ops. A terminal CI refusal
(401/403 bad token, 404 unknown repo or sha, 422 bad shape) never
retries — refused at once, audited, recorded. Nothing is ever lost
silently: `notify.sent`, `notify.refused` and the plugin's own `log`
notifications are the operator surface.

Post evidence lives in one JSON file written atomically per delivery
state change. A lost or corrupt file only forgets the shortcut — the
probe re-derives posted runs from the CI API, so correctness never
rests on it.

## Build

```sh
cd examples/plugins/ci-feedback && go build -o ci-feedback .
# place plugin.yaml + the binary in the plugins dir (see plugins.yaml dir:)
```

[add-ci-feedback]: ../../../openspec/changes/add-ci-feedback/proposal.md
