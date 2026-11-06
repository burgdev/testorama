# Automate defect resolution

How to let Testorama resolve defects on evidence — linked tracker issues
closing, or event-driven reactions — without ever fighting the person
doing triage. The automation is a first-party plugin
(`plugins/examples/defect-automation`): it rides the
[notification router](/how-to/notifications) for events and acts
through the public API with its own key. Core defect semantics never
change — the plugin only calls them.

> **Core owns the greens rule now.** The plugin's
> `auto_resolve_after_runs` (N consecutive green runs) is **deprecated**
> in favor of the core [resolution policy](/how-to/resolution-policies)
> (the `occurrence` mode subsumes it, with the same human-reopen law and
> retry-aware evidence). Keep the plugin for `resolve_on_issue_closed`
> sync and event-driven exotic setups; turn its N-greens rule off and set
> the policy instead.

| Rule | Default | Effect |
| --- | --- | --- |
| `auto_resolve_after_runs` | `0` (off; **deprecated**) | a defect whose linked cases (explicit links ∪ attached occurrence cases) are green in **N consecutive** finished runs of its project resolves to `fixed` — superseded by the core resolution policy |
| `flaky_counts_as_pass` | `false` | a flaky pass is ambiguous — it neither counts toward N nor resets the streak; `true` counts it (the resolution note says so) |
| `resolve_on_issue_closed` | `false` | a linked tracker issue reaching a closed state resolves the defect |
| human override | always on | a defect re-opened by a human is **exempt from auto-resolve for its current lifetime** |

The counter is **consecutive, never cumulative**: any failed, broken or
unknown result of a linked case resets it to zero. A run that exercises
only part of the linked set is not evidence (no increment, no reset),
and a run that finished **before the defect existed** never counts — a
defect cannot resolve on history it never observed. A `new` defect
resolves through the acknowledging hop (`new→known→fixed`, two history
rows, both naming the rule).

Never fights a human: a re-open by any human-in-origin actor — a user,
the admin token, an API key, a tracker acting for the person who moved
the issue — pins the exemption; only the system's own recurrence
re-open (automation, not judgment) starts a fresh, non-exempt lifetime.
The exemption lasts until the defect next reaches a closed state.

Every action leaves evidence: the resolution note names the plugin, the
rule, and the runs (or tracker issue and actor) behind it; the audit
rows land under the plugin key's identity. Give the plugin a
**dedicated key** so `key:<id>` reads as this plugin in the audit log.

## 1. The plugin's key

Create a dedicated admin-issued key (scopes: `defects:read`,
`defects:write`, `tracker:read`, `results:read`, `testruns:read`):

```sh
curl -X POST "$API/api/v1/admin/keys" \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H "Content-Type: application/json" \
  -d '{"name": "defect-automation", "scopes": ["defects:read", "defects:write",
       "tracker:read", "results:read", "testruns:read"]}'
```

The token returns exactly once — it goes straight into the credential
below, never into the manifest or the environment (the [plugins
secrets policy](/how-to/plugins)).

## 2. The credential and the plugin

[Build the plugin](https://github.com/burgdev/testorama/blob/main/plugins/examples/defect-automation/README.md)
into your plugins dir, then declare it in `plugins.yaml` (config dir,
0600 — the email-channel pattern):

```yaml
enabled: true
dir: /var/lib/testorama/plugins
plugins:
  - id: testorama.defect-automation
    credential: defect-automation
credentials:
  defect-automation:
    api_url: http://127.0.0.1:8080   # the API to act on
    api_key: tor_…                   # the dedicated key
    auto_resolve_after_runs: "3"     # N; 0/absent = rule off
    flaky_counts_as_pass: "false"
    resolve_on_issue_closed: "false"
    issue_closed_states: "closed,done,resolved"
    # state_path: /var/lib/testorama/defect-automation-state.json
    #                                  # default: <plugin dir>/state.json
    project.payroll.auto_resolve_after_runs: "5"   # per-project overrides
    project.payroll.flaky_counts_as_pass: "true"
    project.staging.enabled: "false"               # per-project kill switch
```

Unknown keys and malformed values reject the whole credential — the
plugin reports `degraded` health and refuses deliveries with the
reason. A typo'd setting must never read as "rule off".

## 3. The event feed

The plugin receives events through the notification router like any
channel — one admin-plane subscription (a `project:` audience is an
always-visible broadcast; no `projectId` means every project routes):

```sh
curl -X POST "$API/api/v1/notifications" \
  -H "Authorization: Bearer $ADMIN_KEY" -H "Content-Type: application/json" \
  -d '{"audience": "project:payroll", "eventType": "*",
       "channel": "testorama.defect-automation", "digest": "immediate"}'
```

`eventType: "*"` is safe (the manifest subscribes every routable type;
the plugin ignores what it doesn't use). Explicit types
(`testrun.finished`, `defect.updated`, `defect.state_changed`) keep
deliveries lean — every routed type must be in the plugin's manifest
subscriptions or the router refuses it.

Deliveries are at-least-once; the plugin is idempotent by event id and
by per-defect run evidence, so replays never double-count or
double-resolve. An unreachable API holds the router's cursor and
retries; a bad key refuses loudly (refused audit rows + the plugin's
error log) — nothing is lost silently.

## 4. Issue-closed sync (how it detects)

The plugin never polls a tracker — detection rides the tracker plane's
existing [inbound webhook](/how-to/trackers): the webhook updates the
issue link's state and, for issue states the tracker's `state_map`
doesn't map, writes a `defect.updated` note event the plugin reacts to.

Two consequences:

- With the default `state_map` (`closed → fixed`), **core resolves the
  defect itself** (audit actor `tracker:<name>`, note naming the issue)
  and the plugin observes a closed defect and does nothing — the plugin
  adds value where the map doesn't cover the state, or where the direct
  hop is illegal (a `new` defect, which the plugin resolves through the
  acknowledging hop).
- The closed-state vocabulary is the plugin's own
  (`issue_closed_states`, default `closed,done,resolved`), independent
  of any tracker's map.

## Where things surface

- **Defect history** (`GET /api/v1/projects/{p}/defects/{id}`): every
  auto-action's note — the rule, N, and the evidence runs (or tracker
  issue + actor).
- **Audit log** (`GET /api/v1/admin/audit`): `defect.transition` rows
  under the plugin key's actor, plus `notify.sent` / `notify.refused`
  per delivery.
- **Plugin status** (`GET /api/v1/plugins/testorama.defect-automation`):
  state, health, last error; health goes `degraded` when the credential
  is missing, rejected, or has every rule off.
- **Rule state**: one JSON file (default `<plugin dir>/state.json`),
  written atomically per settled event. Losing it only forgets
  in-flight streaks — never correctness.
