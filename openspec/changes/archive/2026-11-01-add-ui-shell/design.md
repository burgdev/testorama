## Context

PoC Vue components exist as the UX blueprint (chip filter, saved filters, config pages).
Specs: 04 (suggest endpoint drives filter UX), 05 (live contract), 13 (guides reference
the UI). Design: impeccable skill principles, Allure-inspired status colors.

**Stack decision (2026-10, researched):**
- **Vue 3 + TypeScript + Vite** build pipeline (user preference). `web/` workspace:
  `just web-dev` = vite dev server with HMR proxying `/api` to the Go server; `just web-build`
  → `web/dist` → **go:embed** → still one static binary (self-host promise intact).
- **Component framework: Naive UI** (MIT, active, TS-first, tree-shakable; its DataTable —
  multi-sort, tree rows, virtual scrolling, CSV export — is the workhorse of a test
  dashboard; dark theme first-class). PrimeVue eliminated (repo archived, v5 non-MIT
  PrimeUI license). Alternative documented: shadcn-vue (Reka UI + Tailwind + TanStack
  Table) — more ownership, slower to assemble; revisit only if Naive UI chafes. Allure 3's
  own Awesome UI uses Preact+signals+d3+custom web-components (webpack) — we deliberately
  use a mainstream stack instead.
- **Charts**: vue-echarts (MIT wrapper, ECharts Apache-2.0) for trends/flaky/duration.
- **State/router**: Pinia + vue-router (history mode; Go serves the SPA fallback).
- **Live**: EventSource composable with auto-reconnect + ETag polling fallback.
- **Embedded report**: the launch Report tab mounts the vendored Awesome viewer via iframe
  (add-reports owns the viewer + synthesizer; the SPA only routes/embeds).
- Our own design-token/theme layer sits on top (impeccable pass) so the component lib is
  swappable later. **Tokens source: spec 13 brand table** (teal/spring/lime/olive + status
  palette); mono currentColor logo in adaptive chrome, color mark on controlled surfaces.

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
