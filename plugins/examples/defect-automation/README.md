# Defect automation plugin

First-party automation plugin ([add-defect-automation]): resolves
defects on evidence — N consecutive green runs of the linked cases, or
a linked tracker issue closing. The host routes the events; this plugin
holds the rules and acts through the public API. Core defect semantics
are untouched: it only ever CALLS the state machine.

## The rules

| Rule | Config | Effect |
| --- | --- | --- |
| **N green runs** | `auto_resolve_after_runs: N` (0 = off) | a defect whose linked cases (explicit links ∪ attached occurrence cases) are green in N **consecutive** finished runs of its project resolves to `fixed`. Any failed/broken/unknown result of a linked case **resets** the counter. A run that exercises only part of the linked set is not evidence (no increment, no reset). A `new` defect resolves through the acknowledging hop (`new→known→fixed`, two history rows). |
| **flaky** | `flaky_counts_as_pass: false` (default) | a flaky pass (retries disagreed, or the parser flagged it) is ambiguous: it neither counts nor resets. Set `true` to count flaky passes as green — the resolution note then says so. |
| **issue closed** | `resolve_on_issue_closed: false` (default) | when a linked tracker issue reaches a closed state (`closed,done,resolved` by default; `issue_closed_states` overrides), the defect resolves with a note naming the tracker, issue and actor. Detection rides the tracker plane's existing inbound webhook — this plugin never polls a tracker. When the tracker's `state_map` already maps `closed→fixed`, core resolves the defect itself and this plugin sees a closed defect and does nothing; the plugin adds value exactly where the map doesn't cover the state (or the hop is illegal from `new`). |
| **human override** | always on | a defect re-opened by a human (any actor that isn't `system` or another plugin — a user, the admin token, an API key, a tracker acting for the person who moved the issue) is **exempt from auto-resolve for its current lifetime**: greens keep counting but never fire, until the defect next reaches a closed state. The system's own recurrence re-open never exempts. |

Every action leaves evidence: the resolution note names the plugin, the
rule, and the runs (or tracker issue) behind it, and the audit rows land
under the identity of the API key the plugin authenticates with — give
it a **dedicated key** so `key:<id>` reads as this plugin in the audit
log.

## Configuration — a named credential, never the manifest

`plugins.yaml` (0600, config dir) references the credential by name; the
host pushes the values over the private stdio wire at spawn
(`config.deliver`):

```yaml
enabled: true
dir: /var/lib/testorama/plugins
plugins:
  - id: testorama.defect-automation
    credential: defect-automation
credentials:
  defect-automation:
    api_url: http://127.0.0.1:8080   # the Testorama API to act on
    api_key: tor_…                   # dedicated key (scopes below)
    auto_resolve_after_runs: "3"     # N; 0/absent = rule off
    flaky_counts_as_pass: "false"
    resolve_on_issue_closed: "false"
    issue_closed_states: "closed,done,resolved"
    enabled: "true"                  # global kill switch
    # state_path: /var/lib/testorama/defect-automation-state.json
    #                                    # default: <plugin dir>/state.json
    project.payroll.auto_resolve_after_runs: "5"   # per-project overrides
    project.payroll.flaky_counts_as_pass: "true"
    project.staging.enabled: "false"               # per-project kill switch
```

The key needs `defects:read`, `defects:write`, `tracker:read`,
`results:read`, `testruns:read` (create it admin-issued/unrestricted, or
scoped to the projects the rules cover):

```sh
curl -X POST "$API/api/v1/admin/keys" -H "Authorization: Bearer $ADMIN" \
  -H "Content-Type: application/json" \
  -d '{"id": "plugin-defect-automation", "scopes": ["defects:read", "defects:write", "tracker:read", "results:read", "testruns:read"]}'
```

Parsing is strict: unknown keys and malformed values reject the whole
credential (health goes `degraded`, deliveries are refused with the
reason) — a typo'd key name must never read as "rule off".

## Wiring the event feed

The plugin receives events through the notification router like any
channel: one subscription per project (admin plane; `project:` audiences
are always visibility-allowed broadcasts):

```sh
curl -X POST "$API/api/v1/notifications" \
  -H "Authorization: Bearer $ADMIN_KEY" -H "Content-Type: application/json" \
  -d '{"audience": "project:payroll", "eventType": "*", "channel": "testorama.defect-automation", "digest": "immediate"}'
```

`eventType: "*"` is safe: the manifest subscribes every routable type
and the plugin acknowledges-and-ignores the ones it doesn't use. Prefer
explicit types (`testrun.finished`, `defect.updated`,
`defect.state_changed`) to keep deliveries lean — every routed type must
be in the plugin's manifest subscriptions or the router refuses it.

## Delivery semantics

Deliveries are **at-least-once**; the plugin is idempotent by event id
AND by per-defect run evidence (a replayed run never counts twice, even
across a crash between acting and persisting). A transport-class API
failure (unreachable, 5xx, throttle) answers as a protocol error — the
router holds its cursor and retries. A terminal state (bad key, raced
transition, gone defect) answers as a refusal the router audits —
retrying cannot fix it. Nothing is ever lost silently: `notify.sent`,
`notify.refused` and the plugin's own `log` notifications are the
operator surface.

Rule state (streaks, evidence run ids, exemptions, seen events) lives in
one JSON file written atomically after each settled event. A lost or
corrupt file only forgets in-flight streaks — never correctness
(resolved defects are closed, and closed defects are never re-resolved).

## Build

```sh
cd plugins/examples/defect-automation && go build -o defect-automation .
# place plugin.yaml + the binary in the plugins dir (see plugins.yaml dir:)
```

[add-defect-automation]: ../../../openspec/changes/add-defect-automation/proposal.md
