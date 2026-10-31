## Context

Split from the former omnibus (JS Actions + UI mounts → add-js-actions-ui). Specs: 07
(trust tiers, envelopes, backpressure, schedules), 01 (canonical registry), 10 (payload
versions), 09 (secret tokens).

## Goals / Non-Goals

**Goals:** one echo sidecar proves the full loop (register → events → transform → DLQ
redelivery); SDK types are the single payload source. **Non-Goals:** JS Actions, iframe
mounts, gRPC, WASM execution (interfaces only), marketplace.

## Decisions

Dispatcher = second consumer of event_outbox; budget/async-worker per spec 07; tokens
rotated on re-register; digests pinned in config.
