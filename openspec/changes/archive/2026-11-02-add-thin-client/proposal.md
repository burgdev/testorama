# Thin client — testo-client for CI

## Why

The fat `testorama` binary is right for self-hosting (server + full CLI +
TUI polish), but CI jobs only need `run`/`watch`/`upload` — and they pull
47.6 MB (sqlite, tusd, prometheus, report synthesizer, vendored viewer,
web SPA embed, charm, mcp-go) to zip a results dir and POST it. A thin
client at ~4–6 MB (measured probe: 3.85 MB / 210 packages for the
dependency shape) cuts CI artifact size ~90% and keeps the same flags.

One thin binary only: a server-only variant saves just 5–8 MB (sqlite
and friends are irreducible) — the fat binary remains the server.

## What Changes

- **Commands become importable**: the command implementations move from
  `package main` (cmd/testorama/*.go) into an internal package (e.g.
  `internal/commands`) — pure move, no behavior change; `cmd/testorama`
  becomes the wiring shell registering everything (surface identical).
- **`cmd/testo-client`** — thin main registering only
  `run · watch · upload · version · help` (+ the hidden aliases for the
  same three). Same flags, same exit codes, same `--` semantics.
- **Plain output by construction**: `internal/cli` splits into a plain
  core (fmt-based) and the styled overlay (lipgloss/charm) behind a
  build tag (`nostyle`) — command code is unchanged; the thin build
  compiles without charm, dropping bubbles/bubbletea/lipgloss entirely.
- **Not in the client**: serve, mcp, admin, config/init, set, query
  family, triage/defects, test — the fat binary covers those.
- **Release matrix**: goreleaser gains the testo-client target(s)
  (same OS/arch set); `BUILD:cli` artifacts include both; changelog
  domain stays `cli`.

## Capabilities

| Capability | Effect |
|---|---|
| CI-sized client | ~4–6 MB vs 47.6 MB, same flags for run/watch/upload |
| Zero duplication | one commands package; fat and thin mains are wiring |
| Plain-mode by build | charm drops out via build tag, not code forks |

Measured: probe main (apiclient + tusgo + stdlib) = 3.85 MB / 210 pkgs;
fat = 47.6 MB / 718 pkgs (release flags both).
