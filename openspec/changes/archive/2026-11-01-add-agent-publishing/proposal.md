# Agent publishing: watch CLI, volume watcher, CI step packaging

## Why

Live updates for distributed CI and zero-install publishing (docs/specs/02 agent protocol,
05 watcher): the standalone watch CLI, publish command hardening, shared-volume watcher,
and CI step packaging (GitHub Action + Jenkins docs).

## What Changes

**`scripts/ci-upload.sh` — a tiny zero-dependency watch+upload script (bash + curl + zip,
~200 lines) as the DEFAULT CI path** (the full Go watch CLI stays the advanced option),
shared-volume watcher mode with dir→(project, external_ref) mapping, GitHub Action
packaging, Jenkins pipeline step docs, retry/backoff semantics.

## Capabilities

### New Capabilities
- `watch-cli`: live agent, volume watcher, CI packaging
