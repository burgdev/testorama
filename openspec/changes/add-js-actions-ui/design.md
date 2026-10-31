## Context

Specs: 07 (JS lane + UI lane), 09 (actions/*.js config), 12 (scrubber example).

## Goals / Non-Goals

**Goals:** scripts run under guards on every hook; example scrubber action; a plugin tab
mounted via iframe end-to-end. **Non-Goals:** ctx.fetch allowlist, import-map components,
WASM execution.

## Decisions

goja first (pure Go); auto-disable policy details (thresholds) live in config, not spec.
