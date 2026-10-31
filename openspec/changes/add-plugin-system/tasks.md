## 1. Host

- [ ] 1.1 Manifest + registration API + tokens (rotate on re-register) + health + digests
- [ ] 1.2 Event dispatcher (outbox consumer → webhooks, retries, DLQ) + redelivery admin API
- [ ] 1.3 Transform activation: budget, async worker (202 path), fail policies, chain record
- [ ] 1.4 Schedules runner; render hooks (sidecar locus; CI-fetch contract documented);
      WASM/in-proc lane interface stubs (reserved)

## 2. SDK & example

- [ ] 2.1 sdk/ payload types (Go) + JSON Schema generation + TS stub
- [ ] 2.2 plugins/echo example sidecar proving the full loop

## 3. Tests & commit

- [ ] 3.1 Integration: register→event→webhook with fake sidecar (retries, DLQ, redelivery),
      transform fail-open/closed + budget→202, token scopes, digest pinning
- [ ] 3.2 Dual review, fix, commit
