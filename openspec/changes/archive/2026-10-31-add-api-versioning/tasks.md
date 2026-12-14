## 1. Machinery

- [x] 1.1 apiversion registry + resolution middleware + echo/unsupported headers + floor
      policy on removed pins
- [x] 1.2 Upgrader/shaper interfaces (empty for v1) wired into the request path
- [ ] 1.3 Webhook registration version pins; admin pins-per-key view  <!-- homeless: recorded in openspec/FOLLOWUPS.md -->

## 2. Fixture gate & OpenAPI

- [x] 2.1 Golden fixture harness (canonical compare) over core endpoints; CI wiring
- [x] 2.2 OpenAPI emitter for v1 endpoints (per-version artifacts — consumed by
      add-documentation-site docgen)

## 3. Tests & commit

- [x] 3.1 Integration: resolution order matrix, unknown version 400, floor policy,
      fixture-gate red test on injected shape change
- [x] 3.2 Dual review, fix, commit  <!-- post-hoc: review+fix+commit landed (orchestrator; git history) -->
