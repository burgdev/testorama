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

## Platforms (Linux, macOS, Windows)

Pure-Go stack (modernc.org/sqlite, no cgo; fsnotify with poll fallback) — the
`testo` binary cross-compiles to all three platforms natively. Split surface:

- **Go CLI (`testo run` / `testo publish` / `testo watch`)**: primary path on ALL
  platforms incl. Windows.
- **`scripts/ci-upload.sh`**: zero-dep convenience for Linux CI + macOS runners
  (BSD-safe constructs or documented GNU-only; review finding F5).
- Windows CI: use `testo publish` / `testo run` (bash script only under
  Git-Bash/WSL — documented, not guaranteed).
