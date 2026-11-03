# Notifications: run events to people

Testorama routes people-facing events (testrun finished, defect changes)
to CHANNEL PLUGINS — email today, anything speaking the plugin protocol
tomorrow. The core carries the routing rules only; channels are plugins
(the first-party email channel ships in `plugins/examples/email`).

| Concept | What it is |
| --- | --- |
| **subscription** | one routing rule: WHO (`audience`) wants WHICH events (`eventType`), to WHICH channel (`channel` + `recipient`), filtered by a `predicate`, batched per `digest` |
| **audience** | `user:<id>`, `group:<name>` or `project:<id>` — a label the router matches; `recipient` is the delivery address |
| **predicate** | one comparison `field op value` over the event payload (`verdict != passed`, `newFails > 0`); empty = match all |
| **digest** | `immediate`, `per-run` (fold until the run finishes) or `daily` (one batched notification per day, across runs) |
| **quiet hours** | `quietStart`/`quietEnd` in minutes since local midnight (a window may wrap midnight); deliveries inside the window are held and flushed when it ends |
| **mute** | `muted: true` matches nothing — skip without deleting |

Every sent, refused, dropped, held and retried notification is audited
(`notify.sent`, `notify.refused`, …) in the admin audit log. A recipient
is an envelope address (an email `To:`, a webhook target): control
characters and whitespace are refused at subscription write — CRLF
header/command injection has no channel grammar — and the channel
plugin re-validates the address shape at send, so a hostile recipient is
refused loudly at both ends, never interpolated raw.

## Subscribe (self service)

Any authenticated key manages its own subscriptions — the audience is
forced to the caller (`notify:self` semantics, like `/api/v1/me/prefs`):

```sh
curl -X POST "$API/api/v1/me/notifications" \
  -H "Authorization: Bearer $KEY" -H "Content-Type: application/json" \
  -d '{
        "eventType": "testrun.finished",
        "channel": "testorama.email",
        "recipient": "ops@example.test",
        "predicate": "verdict != passed",
        "digest": "immediate",
        "quietStart": 1320, "quietEnd": 420
      }'
```

`GET /api/v1/me/notifications` lists your rules,
`GET /api/v1/me/notifications/channels` the channels this deployment
offers (running events-capable plugins), `PUT`/`DELETE …/{id}` edit and
remove. Foreign rows 404 — the id space is shared, existence is not
leakable.

Subscribable event types: `testrun.finished`, `defect.created`,
`defect.updated`, `defect.state_changed`, or `*` for all. The
`testrun.finished` payload carries `verdict`, `reason` and the `counters`
object — predicates resolve fields against the top level first, then
`counters` (`newFails > 0` works without a prefix).

## Manage subscriptions (admin)

The admin plane reaches every audience — group inboxes, project teams:

```sh
# notify:write key required (read:* never unlocks this plane)
curl -X POST "$API/api/v1/notifications" \
  -H "Authorization: Bearer $ADMIN_KEY" -H "Content-Type: application/json" \
  -d '{"audience": "group:qa", "eventType": "*", "channel": "testorama.email",
       "recipient": "qa@example.test", "digest": "daily"}'

# mute during an incident, then unmute
curl -X PUT "$API/api/v1/notifications/$ID" \
  -H "Authorization: Bearer $ADMIN_KEY" -H "Content-Type: application/json" \
  -d '{"muted": true}'
```

Scopes: `notify:read` for the lists, `notify:write` for create/update/
delete — mint them explicitly; no default role carries them.

## Wire a channel: plugins.yaml

Channels are plugin processes. The email channel needs an SMTP
credential — declared as a NAMED credential in `plugins.yaml` (the
imports.yaml pattern: values live in the 0600 config file, never in the
manifest, never in the subprocess environment; the host hands them to
the plugin over its private stdio wire):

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
    username: ci
    password: hunter2
    from: testorama@example.test
```

Build and place the channel like any plugin (`plugins/examples/email`;
the plugin's README has the full walk-through).

## Delivery semantics

The router tails the event outbox behind its own cursor:

- **immediate** — delivered on the next routing pass (2 s cadence on the
  jobs registry; quiet hours hold the delivery until the window ends).
- **per-run** — run-scoped events fold; the batch flushes when its run
  finishes (the run's own finished event is in the batch). Run-less
  events (the defect set is project-scoped, not run-scoped) flush on
  the next pass — there is no run to wait for.
- **daily** — the day's events fold into ONE notification per
  subscription, across runs; it flushes on the first hourly attempt
  after local midnight (a quiet window delays the flush, never skips
  it — and no event flushes on the day it landed).

Delivery is **at-least-once**: a transport failure holds the cursor and
retries the event — a subscription whose channel succeeded on the
previous pass can see the retried event again. The digest buffer is
idempotent (re-buffering a replayed event is a no-op — batch counts
stay honest). Terminal refusals (bad address, unconfigured channel) do
not retry; both outcomes are audited, and an unavailable channel also
raises a `notify.channel_unavailable` ops alarm on the event stream —
a dropped notification must be operator-visible, not a silent black
hole. Muting (or deleting) a subscription also drops its buffered
digest rows.
