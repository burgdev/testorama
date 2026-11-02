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

- [ ] 1.1 Registration API + tokens (rotate on re-register) + digests admin + periodic
      health heartbeat; wire audit sink to the server audit writer; reload integration
- [ ] 1.2 Event dispatcher (outbox consumer → webhooks, retries, DLQ) + redelivery
      admin API
- [ ] 1.3 Transform activation in ingest: budget, async worker (202 path), fail
      policies, chain record (adapt plugin.Transform → ingest.Transform)
- [ ] 1.4 Schedules runner; render hooks (sidecar locus; CI-fetch contract
      documented); WASM/in-proc lane interface stubs (reserved)

## 2. SDK & example

- [x] 2.1a Reference plugin proving the wire format (examples/plugins/hello) + wire
      docs; SDK payload types + JSON Schema generation stay open (slice 2+)
- [ ] 2.1 sdk/ payload types (Go) + JSON Schema generation + TS stub
- [ ] 2.2 plugins/echo example sidecar proving the full event loop (needs 1.2)

## 3. Tests & commit

- [x] 3.1a Core tests: semver/range matrix, manifest validation, subprocess round-trip
      (testplugin + hello), version refusal both gates, crash+restart+circuit, timeout
      circuit, digest pinning, clean-env/secrets, config strict validation + round-trip
- [ ] 3.1b Integration: register→event→webhook with fake sidecar (retries, DLQ,
      redelivery), transform fail-open/closed + budget→202, token scopes, digest
      pinning via API (needs 1.1–1.3)
- [ ] 3.2 Dual review, fix, commit
