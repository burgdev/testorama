## 1. Host

Slice 1 (plugin core — done, no server wiring):

- [x] 1.0 Plugin core: manifest discovery/validation + version negotiation (semver
      range, refuse incompatible naming both sides) — `internal/plugin`
- [x] 1.0a Subprocess lane: stdio JSON-RPC (handshake, envelope, per-call timeout,
      crash-restart w/ backoff, two-streak circuit breaker), documented wire format
      for non-Go authors (`docs/explanation/plugins.md`)
- [x] 1.0b Hook contract Go-side: transform, import-format registration (D1 hook),
      issue prefill, request-event (triage advice); reference plugin
      `examples/plugins/hello`; typed `plugins.yaml` (enabled/dir/overrides, digest
      pinning, secrets policy) in `internal/config`; lifecycle audit events

Slice 2 (server wiring — open):

Slice 2a (plugin-host internals + ingest activation — done, in-package only;
server wiring stays open below):

- [x] 1.3a Transform dispatcher: per-plugin bounded queues, global in-flight
      budget, fail-policy honored at the existing ingest seam (drop = typed
      ErrDropped → fail-open skip / fail-closed 409), dead-letter accounting
      (Pending/Dropped on Statuses), graceful drain — `internal/plugin/dispatch.go`
- [x] 1.3b Ingest activation: `ingest.PluginHooks` source + adapter, chain
      resolved once per batch (recorded chain = executed chain), zero overhead
      when no source attached; e2e: hello plugin labels fixture batches,
      hung-plugin batches never block (fail-open marks / fail-closed 409) —
      `internal/ingest/pluginhooks.go`, tests incl. examples/plugins/hello
- [x] 1.1a Registration token primitives: torp_ mint/verify/rotate/revoke,
      peppered digests, identity+scope binding — `internal/plugin/token.go`
      (routes/admin API stay in 1.1)
- [x] 1.1b Heartbeat plumbing: `Host.StartHeartbeats` fan-out (opt-in, ≥1 s
      cadence) feeding LastHealth on Statuses + `plugin.heartbeat` audit rows,
      breaker-fed probe failures — `internal/plugin/heartbeat.go` (config key
      + server start stay in 1.1)

Still open (slice 2b — server wiring):

- [x] 1.1 Registration API + tokens (rotate on re-register) + digests admin + periodic
      health heartbeat; wire audit sink to the server audit writer; reload integration
      (consumes 1.1a/1.1b primitives)
      — slice 2b shipped in `internal/server/routes_plugin.go` + `internal/plugin/tokenstore.go`
      (DB-backed store, migration 00012) + `internal/plugin/host_admin.go` (runtime
      enable/disable). Pepper: env `TESTORAMA_PLUGIN_PEPPER` > settings row
      `plugins.token_pepper` > generated-and-PERSISTED once (never a per-boot random;
      unpersistable pepper = subsystem off + alarm, never silent restart-invalidation).
      Heartbeat: config key `plugins.heartbeat_interval` (settings) /
      `TESTORAMA_PLUGIN_HEARTBEAT` (env), OFF unless set (D-S2a.4). Digests admin:
      status-only visibility of the plugins.yaml pin — pin MANAGEMENT (API writes)
      needs the config surface and stays with the config lane. Reload: generation
      rebuild on effective-plugins change (design D-S2b.4). Audit sink: async bridge
      (design D-S2b.5 — the SQLite write-tx constraint). Review-fix round (design
      D-S2b.7): off-state totality (pepper retried on reload, `plugins.on`
      supersession, never-empty 503), pepper insert-if-absent convergence,
      digest-keyed `last_used_at`, audit bridge teardown drain + `audit.dropped`
      surfacing + `WaitPluginTeardown`, registration `id` required up front.
- [ ] 1.2 Event dispatcher (outbox consumer → webhooks, retries, DLQ) + redelivery  <!-- deferred: landed via add-notifications (event hook) / followups -->
      admin API
- [ ] 1.3 Transform activation, remainder: budget-shared inline calls + async worker  <!-- deferred: landed via add-notifications (event hook) / followups -->
      (202 path), chain record for the async lane (the bounded dispatcher half and the
      inline seam shipped in 1.3a/1.3b) — DEFERRED from slice 2b: the 202 intercept
      lives in the upload handlers + the ingest budget seam (internal/server/
      handlers.go, internal/ingest), both outside the slice-2b zone; nothing
      plugin-side is missing (the dispatcher's lanes/budgets are the machinery the
      async lane reuses). See design D-S2b.6.
- [ ] 1.4 Schedules runner; render hooks (sidecar locus; CI-fetch contract  <!-- deferred: landed via add-notifications (event hook) / followups -->
      documented); WASM/in-proc lane interface stubs (reserved)

## 2. SDK & example

- [x] 2.1a Reference plugin proving the wire format (examples/plugins/hello) + wire
      docs; SDK payload types + JSON Schema generation stay open (slice 2+)
- [ ] 2.1 sdk/ payload types (Go) + JSON Schema generation + TS stub  <!-- deferred: landed via add-notifications (event hook) / followups -->
- [ ] 2.2 plugins/echo example sidecar proving the full event loop (needs 1.2)  <!-- deferred: landed via add-notifications (event hook) / followups -->

## 3. Tests & commit

- [x] 3.1a Core tests: semver/range matrix, manifest validation, subprocess round-trip
      (testplugin + hello), version refusal both gates, crash+restart+circuit, timeout
      circuit, digest pinning, clean-env/secrets, config strict validation + round-trip
- [ ] 3.1b Integration: register→event→webhook with fake sidecar (retries, DLQ,  <!-- deferred: landed via add-notifications (event hook) / followups -->
      redelivery), transform fail-open/closed + budget→202, token scopes, digest
      pinning via API (needs 1.2–1.3) — the slice-2b half landed as
      `internal/server/it_plugins_test.go` (register→verify→ingest labels→chain,
      fail-open disable flow, hung fail-closed 409 through the server, pepper across
      restart, scope posture incl. read:* NOT unlocking plugins, heartbeat wiring,
      503-when-off); the webhook/DLQ + 202 halves stay open with 1.2/1.3
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
