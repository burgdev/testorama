# Email channel plugin

First-party notification channel ([add-notifications]): renders routed
notifications and sends them over SMTP. The host does the routing —
this plugin only renders and sends.

## What it sends

| Event | Subject | Body |
| --- | --- | --- |
| `testrun.finished` | `[Testorama][<project>] testrun finished: <verdict>` | project, run, verdict, reason, full counters |
| `defect.created` / `defect.updated` / `defect.state_changed` | `[Testorama][<project>] defect <type>` | defect id, state transition (`from → to`), title/severity when present |

Digest batches fold: the subject/body carry the digest mode and the
event count (`per-run digest, 4 events`), and the body lists the routing
reason (`quiet hours ended`, `daily digest`).

## Configuration — a named credential, never the manifest

`plugins.yaml` (0600, config dir) references the credential by name and
defines its values; the host pushes them to the plugin over the private
stdio wire at spawn (`config.deliver`) — never through the manifest,
never through the subprocess environment:

```yaml
enabled: true
dir: /var/lib/testorama/plugins
plugins:
  - id: testorama.email
    credential: smtp
credentials:
  smtp:
    host: smtp.example.test
    port: "587"
    username: ci          # optional; set with password → SMTP AUTH PLAIN
    password: hunter2     # optional
    from: testorama@example.test
```

## Wiring a subscription

The `recipient` of a subscription is the email address (the host never
interprets it — it refuses injection carriers at write, this plugin
owns the grammar at send): a strict ASCII `local@domain` shape, no
control characters, no whitespace, no SMTPUTF8. Anything else is a
TERMINAL refusal the router audits (retrying a bad address cannot fix
it):

```sh
curl -X POST "$BASE/api/v1/me/notifications" \
  -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{
        "eventType": "testrun.finished",
        "channel": "testorama.email",
        "recipient": "ops@example.test",
        "predicate": "verdict != passed",
        "digest": "immediate"
      }'
```

## Build

```sh
cd plugins/examples/email && go build -o email .
# place plugin.yaml + the binary in the plugins dir (see plugins.yaml dir:)
```

[add-notifications]: ../../../openspec/changes/add-notifications/proposal.md
