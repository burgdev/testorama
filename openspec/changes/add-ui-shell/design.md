## Context

PoC Vue components exist as the UX blueprint (chip filter, saved filters, config pages).
Specs: 04 (suggest endpoint drives filter UX), 05 (live contract), 13 (guides reference
the UI). Design: impeccable skill principles, Allure-inspired status colors, system font
stack, no framework build step (vendored Vue + SFC loader) until it hurts.

## Goals / Non-Goals

**Goals:** launches view (filter/group/sort/columns), launch detail, live grid with
SSE + fallback, saved filters, shareable URL state, accessible + responsive basics.
**Non-Goals:** admin/config UI beyond a settings stub, plugin UI mounts (plugins change),
test-case trees (later), i18n.

## Decisions

- web/ embedded via go:embed; hash routing like the PoC; fetch wrapper with scoped key.
- SSE client with auto-reconnect + ETag polling fallback; pause/resume like the PoC.
- Visual QA: screenshots via headless browser reviewed by a vision-capable reviewer.

## Risks / Trade-offs

- No-build Vue limits component tooling — accepted (PoC-proven), migrate to Vite later.
