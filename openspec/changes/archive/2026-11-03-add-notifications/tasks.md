# Notifications: tasks

## 1. Plugin event hook (slice 1 — completed before continuation)

- [x] 1.1 Manifest `subscriptions:` + `events` capability validation
      (closed subscribable set, loud refusal on unknown types)
- [x] 1.2 `event.deliver` wire request + ack-bearing result
      (`EventDeliverParams`/`EventDeliverResult`, protocol docs)
- [x] 1.3 `EventDispatcher` (per-plugin lanes, bounded admission, drop
      accounting through Host.Statuses) + `Host.EventSubscribers` /
      `EventCapabilityPlugins`
- [x] 1.4 Named credential seam: host `Options.Credential` +
      `config.deliver` at spawn (values never in manifest/env)
- [x] 1.5 Tests: TestPluginEvent suite green

## 2. The notify router (slice 2 — this lane)

- [x] 2.1 Migration 00017: notify_subscription, notify_consumer cursor,
      notify_digest buckets (portable SQL, unix-ms)
- [x] 2.2 internal/notify: model, one-comparison predicate grammar,
      store (CRUD, tail, due/held/daily batches), subscription
      validation
- [x] 2.3 Router: tail → match → immediate/buffer, hold-on-transport-
      error cursor, per-run/daily/held flushes, quiet hours (wrap-
      midnight aware), mute, every decision audited
- [x] 2.4 Server wiring (routes_notify.go): Deliverer bridge to the
      plugin event dispatcher (one dispatcher per host generation),
      `notify.route` + `notify.digest.daily` on the jobs registry
- [x] 2.5 Subscription CRUD API: me-plane (KindSelf, audience forced)
      + admin plane (notify:read/notify:write, read:* never unlocks) +
      channel registry view
- [x] 2.6 plugins.yaml named credentials: per-plugin `credential:` +
      top-level `credentials:` map (imports.yaml pattern), strict
      validation, resolver through OptionsFromSettings
- [x] 2.7 OpenAPI routes + schemas, golden regenerated; auth route
      table + scope vocabulary updated
- [x] 2.8 Tests: notify unit suite (predicate/validate/store/router) +
      IT (CRUD, scopes, ownership, validation refusals)

## 3. First-party email channel (slice 3 — this lane)

- [x] 3.1 plugins/examples/email: stdlib-only plugin (events capability,
      all four subscriptions), config.deliver credential, SMTP send,
      run-finished + defect rendering, render tests
- [x] 3.2 End-to-end IT: stub SMTP sink → upload passed (filtered) +
      failed run → plugin subprocess sends → exactly one mail with
      subject/verdict/counters → notify.sent audited

## 4. Wrap-up

- [x] 4.1 Docs: how-to/notifications.md + zensical nav; openspec
      design/specs/tasks
- [x] 4.2 Review, fix, commit (orchestrator)  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
