## Why

Live updates for distributed CI and zero-install publishing (docs/specs/02 agent protocol,
05 watcher): the standalone agent binary, publish command hardening, shared-volume watcher,
and CI step packaging (GitHub Action + Jenkins docs).

## What Changes

`testorama agent` (dir watch, debounced batched POSTs, heartbeat, explicit finish),
shared-volume watcher mode with dir→(project, external_ref) mapping, GitHub Action
packaging, Jenkins pipeline step docs, retry/backoff semantics.

## Capabilities

### New Capabilities
- `agent-cli`: live agent, volume watcher, CI packaging
