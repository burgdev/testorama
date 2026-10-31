## Context

Current: 31 log.Error + 18 slog refs mixed, no SetDefault, 12 fmt prints in cmd/, zero
TESTORAMA_LOG knobs. Status colors exist in DESIGN.md (never used in terminal yet).

## Goals / Non-Goals

**Goals:** one logger, format/level knobs, TTY-aware color everywhere, machine output
where scripting matters. **Non-Goals:** log shipping (OTel covers it in
add-observability), interactive TUI.

## Decisions

- stdlib slog only (no zap; spec 11 keeps OTel as the shipping plane).
- `pretty` = slog TextHandler + colorizer (level + key highlighting), auto on TTY unless
  overridden; `json` default for non-TTY/services. NO_COLOR and `TERM=dumb` respected.
- CLI: **Charm stack (Lip Gloss + Bubbles, no full Bubble Tea runtime)** — Lip Gloss for
  styled/colorized output, Bubbles spinner + table for long operations and data listings;
  auto-degrade on non-TTY/NO_COLOR. Same status palette tokens as DESIGN.md. Full Bubble
  Tea stays reserved for the TUI dashboard (add-tui-dashboard). Binary size bump accepted
  (~5 MB, pure Go MIT deps) since the CLI is the human surface of a systems tool.
- `--json` on doctor/reconcile/keys: same JSON the API would return.
