## Why

An API nobody can see is not a product (Opus, M0 review): a thin own UI with the live
launch grid and query results, carrying the PoC's proven filter UX forward.

## What Changes

Embedded SPA (no-build Vue, vendored runtime — PoC approach) served by the Go binary:
launches list with RSQL chip filter + group-by, launch detail (properties, results, report
links), live launch grid over SSE with polling fallback, saved filters, dark/light theme.
Design pass per the impeccable skill + web-design guidelines.

## Capabilities

### New Capabilities
- `ui-shell`: embedded dashboard (launches, launch detail, live grid, saved filters)
