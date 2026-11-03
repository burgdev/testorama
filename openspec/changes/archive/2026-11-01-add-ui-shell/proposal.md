# UI shell: Vue 3 + TypeScript + Vite pipeline with Naive UI and vue-echarts, go:embed serving

## Why

An API nobody can see is not a product (Opus, M0 review): a thin own UI with the live
launch grid and query results, carrying the PoC's proven filter UX forward.

## What Changes

Embedded SPA — **Vue 3 + TypeScript + Vite build pipeline** (user decision, supersedes the PoC's no-build approach), dist go:embed'ed into the Go binary:
launches list with RSQL chip filter + group-by, launch detail (properties, results, report
links), live launch grid over SSE with polling fallback, saved filters, dark/light theme.
Design pass per the impeccable skill + web-design guidelines.

## Capabilities

### New Capabilities
- `ui-shell`: embedded dashboard (launches, launch detail, live grid, saved filters)
