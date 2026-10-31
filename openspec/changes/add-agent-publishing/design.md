## Context

Specs: 02 (agent protocol: debounce 500ms, ≤50 files/2s batches, X-Launch-Ref, retries),
05 (watcher hazards: polling fallback, settle delay, half-written tolerance).

## Goals / Non-Goals

**Goals:** one static binary for agent+publish; both live modes (agent, volume) proven
against a real server; GH Action usable from the repo.
**Non-Goals:** gRPC lane, live log streaming (open), rerun orchestration.

## Decisions

- fsnotify + polling fallback auto-detect (like chokidar/allure watch).
- GitHub Action wraps the binary via Docker or direct download with checksum.
