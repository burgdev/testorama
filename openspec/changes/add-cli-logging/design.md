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
- CLI colors: minimal hand-rolled ANSI helpers (zero deps) gated on isatty; status
  palette mirrors DESIGN.md tokens (passed/spring, failed/red, broken/amber,
  skipped/gray) — semantic reuse, visually tuned for terminals.
- `--json` on doctor/reconcile/keys: same JSON the API would return.
