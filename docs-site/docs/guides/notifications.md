import Shot from '@site/src/components/Shot'

# Notifications

Route run and defect events to people. The core carries the routing
rules; channels are plugins (the first-party email channel ships as a
plugin), so anything speaking the plugin protocol can deliver.

## The five concepts

| Concept | What it is |
| --- | --- |
| **subscription** | one routing rule: who (`audience`) wants which events (`eventType`), to which channel and recipient, filtered by a `predicate`, batched per `digest` |
| **audience** | `user:<id>`, `group:<name>` or `project:<id>`; the recipient is the delivery address |
| **predicate** | one comparison over the event payload (`verdict != passed`, `newFails > 0`); empty matches all |
| **digest** | `immediate`, `per-run` (fold until the run finishes) or `daily` (one batched mail per day, across runs) |
| **quiet hours** | a window (minutes since local midnight, may wrap) during which deliveries are held and flushed when it ends |

`muted: true` matches nothing: skip without deleting.

## Subscribe (self service)

Any authenticated key manages its own subscriptions
(`/api/v1/me/notifications`); the audience is forced to the caller:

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

The Preferences page (Notifications) edits the same rules: pick the
event type, channel, project scope, recipient, predicate, digest and
quiet hours. Subscribable events: `testrun.finished`, `defect.created`,
`defect.updated`, `defect.state_changed`, or `*` for all. The
`testrun.finished` payload carries the verdict and the counters, so
`newFails > 0` works without a prefix.

<Shot name="preferences-notifications" alt="Notifications in Preferences: subscribe to an event over a channel">
  Notifications in Preferences: the subscribe form — event type, channel, project scope, recipient, predicate, digest.
</Shot>

## Manage for groups (admin)

The admin surface reaches every audience: group inboxes, project teams
(`POST /api/v1/notifications` with `audience: "group:qa"`), plus mute
and unmute during incidents. Muting also drops the subscription's
buffered digest rows.

## Wire a channel

Channels are plugin processes. The email channel needs an SMTP
credential, declared as a named credential in `plugins.yaml` (the
0600 config file; secrets never live in the manifest):

```yaml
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

`GET /api/v1/me/notifications/channels` lists the channels this
deployment offers. Channel setup in general: see
[Plugins](../self-hosting/plugins.md).

## Delivery semantics

The router tails the event outbox behind its own cursor:

- **immediate** delivers on the next routing pass; quiet hours hold
  the delivery until the window ends.
- **per-run** folds run-scoped events until their run finishes.
- **daily** folds the day into one notification and flushes after
  local midnight; a quiet window delays the flush, never skips it.

Delivery is at-least-once: a transport failure holds the cursor and
retries. Terminal refusals (bad address, unconfigured channel) never
retry, are audited, and an unavailable channel raises an ops alarm on
the event stream: a dropped notification is operator-visible, never a
silent black hole. Every sent, refused, held and retried delivery is
audited (`notify.sent`, `notify.refused`, ...) in the admin audit log.
