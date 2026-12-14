# Plugin system: registry, event dispatch with DLQ, transform hooks, scoped tokens, SDK

## Why

The plugin host split (change-set review): sidecar lane + SDK only. Manifest registration,
event webhook delivery with retries/DLQ, sync transform hooks with backpressure, render
hooks, scoped plugin tokens, payload schemas generated to JSON Schema.

## What Changes

Registry (manifests, health, digests), dispatcher consuming the event outbox, DLQ +
redelivery admin API, transform activation in the ingest pipeline (budget, async worker,
fail policies), schedules runner, render hooks (sidecar locus), sdk/ types + JSON Schema
generation, echo example plugin. WASM/in-proc lane interfaces reserved (documented stubs).

## Capabilities

### New Capabilities
- `plugin-system`: registry, dispatch, transforms, render hooks, SDK
