# API versioning from the start: dated registry, resolution middleware, floor policy, fixture gate

## Why

**Sequencing (change-set review):** land right after the first endpoints so they are
born versioned — not last.

Stripe-style API versioning (docs/specs/10) built in from the start: registry skeleton,
resolution middleware (header > key pin > project default > latest), canonical model
discipline, version echo, floor policy, and the canonical-comparison fixture gate.

## What Changes

apiversion package (dated registry + changelog), resolution middleware + echo header,
request-upgrader/response-shaper interfaces (empty v1), golden fixture harness comparing
canonically per version, floor policy on removed pins, webhook registration version pins.

## Capabilities

### New Capabilities
- `api-versioning`: resolution, shaper interfaces, fixture gate, floor policy
