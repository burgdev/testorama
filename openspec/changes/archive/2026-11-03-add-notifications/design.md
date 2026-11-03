# Notifications: design

## Context

[proposal](proposal.md) · user-approved gap #2. People-facing routing of
run events; channels are plugins (the plugin-first principle — core
carries zero channel logic).

## Slices

1. **Plugin event hook** (done before this lane's slice 2): manifest
   `subscriptions:` + the `events` capability, the `event.deliver`
   JSON-RPC request (ack-bearing — a fire-and-forget push cannot prove
   "the channel took it"), the bounded `EventDispatcher` (per-plugin
   lanes, admission drops surfaced in plugin statuses), and the named
   credential seam (`plugins.yaml` `credential:` → `config.deliver` over
   the private stdio wire — never the manifest, never the env).
2. **The router** (`internal/notify` + `routes_notify.go` + migration
   `00017_notifications.sql`): subscriptions × outbox events, digests,
   quiet hours, mute, audit; subscription CRUD with notify:self / admin
   scopes. Daily digest rides the jobs registry.
3. **The email channel** (`plugins/examples/email`): stdlib-only SMTP
   plugin; run-finished + defect rendering; e2e IT against a stub sink.

## Decisions

- **Audience is a label, not a join.** `user:<id> | group:<name> |
  project:<id>` is matched as a string by the router's candidate query —
  no group-membership plane exists yet; when one lands, the router's
  `Matching` is the single expansion point. Group/project audiences are
  admin-created; their `recipient` names the actual address.
- **One-comparison predicates, not an expression language.** The spec's
  examples are single comparisons; a closed un-nestable form is auditable
  and cannot smuggle logic. Compound needs = multiple subscriptions.
  Fields resolve payload-top-level first, then the `counters` sub-map
  (the `testrun.finished` shape). Absent fields never match.
- **At-least-once with a hold-on-transport-error cursor.** A transport
  failure holds the outbox cursor short of the event (the slice-1
  contract); fan-out means a partially-successful event can re-deliver
  to a channel that already got it — duplicates are possible, every send
  is audited. Terminal outcomes (channel refusal `accepted:false`,
  admission drop) advance: retrying them would only block every later
  event. A missing plugin plane/runtime — or a channel that is not a
  running subscriber — is a TERMINAL refusal for the same reason (an
  unconfigured channel must not hold the outbox hostage), and each such
  refusal raises a `notify.channel_unavailable` ops alarm on the event
  stream (the config.reload_rejected precedent): a plugin-plane drop is
  operator-visible, never a silent black hole. A mid-swap generation
  race is a wire failure (transport, retried, heals on the new runtime).
- **The digest buffer is idempotent; the tail is not.** The tail
  replays events after a transport hold (at-least-once), but
  `notify_digest` carries a UNIQUE (subscription_id, event_id, digest)
  with `ON CONFLICT DO NOTHING`: a replay re-buffers nothing, so batch
  counts stay honest and digest content never duplicates. The
  distinction is the design: replay-safe delivery, exactly-once
  buffering.
- **State-based digest flushes, not triggers.** Per-run batches flush on
  any pass whose run is `finished` (the finished event commits atomically
  with the lifecycle update, so the pass that sees it also flushes it);
  run-less rows (the defect set is project-scoped — `testrun_id = ''` —
  and rows whose run was deleted) flush on the next pass: an inner join
  on finished runs would buffer them forever, the silent black hole.
  Quiet-hour holds flush when the window ends. Daily batches flush from
  an hourly jobs-registry lane as ONE notification per subscription per
  day, across runs: only buckets holding a row older than the current
  local day are due, so a day's events fold into that day's single mail
  (a catch-up after downtime is one mail, not one per missed day).
  Quiet-aware throughout — a quiet window delays a digest, never skips
  a day. Self-healing beats event-shaped triggers under every failure
  mode (transport hold, restart, quiet window).
- **Recipients: injection shapes refused, grammar left to channels.**
  The write-time gate is channel-generic — it refuses what no channel
  grammar can carry (C0/C1 controls incl. CRLF, Unicode line/paragraph
  separators, whitespace) because those smuggle envelope structure
  (headers, SMTP/HTTP commands). The address GRAMMAR belongs to the
  channel plugin (the email plugin enforces an ASCII addr-spec at send,
  a terminal audited refusal; a future webhook channel may accept a
  URL). Both ends validate: stored rows can predate the gate, and the
  send path sanitizes header values defensively regardless.
- **Quiet hours are server-local.** Minutes since local midnight, window
  may wrap midnight, `start == end` is empty. Per-user timezones are out
  of scope for v1.
- **`notify` is an admin resource.** The admin manage plane lists other
  people's addresses; `read:*` (viewer) never unlocks it — explicit
  `notify:read` / `notify:write` keys, like plugins/keys. The self plane
  rides KindSelf (the prefs precedent): handlers bind every row to
  `user:<caller>`, foreign rows 404.
- **User ids are principal ids.** `user:admin` / `user:<key id>` — the
  same identity the prefs plane keys on. A person with several keys has
  several subscription rows; consolidation waits for a real user plane.
- **Cursor vs. buffer.** Buffering into `notify_digest` is terminal for
  the tail (cursor advances); only transport failures hold it. Muting or
  deleting a subscription drops its buffered rows (audited) — unmuting
  must not dump a week of stale digests.
- **Router jobs on the registry.** `notify.route` (2 s, RunOnStart) and
  `notify.digest.daily` (1 h) ride the ops registry's DB lease — the outbox
  tail is single-writer across worker processes.

## Migration

`00017_notifications.sql`: `notify_subscription` (the routing rules),
`notify_consumer` (singleton tail cursor — the tracker-consumer
pattern), `notify_digest` (per-run / daily / held buckets). Portable SQL
only (TEXT ids, BIGINT unix-ms).
